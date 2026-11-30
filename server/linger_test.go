package server

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/netstar-labs/quill"
)

// syncSpy records how many batches had been appended when the first Sync was
// asked for.
type syncSpy struct {
	topicLog
	appended atomic.Int64
	atFirst  atomic.Int64 // 0 until the first Sync; then the appended count it found
}

func (l *syncSpy) AppendBatch(payloads [][]byte) (uint64, error) {
	seq, err := l.topicLog.AppendBatch(payloads)
	l.appended.Add(1)
	return seq, err
}

func (l *syncSpy) Sync(ctx context.Context, seq uint64) error {
	l.atFirst.CompareAndSwap(0, l.appended.Load())
	return l.topicLog.Sync(ctx, seq)
}

// The sync linger (topic.go, syncLinger) is what lets concurrent requests share
// one flush (decision 75): a request that has appended waits, a moment, for the
// requests queued behind it to append before it asks for the flush. Without it
// the first request asks at once and every request behind it waits out another
// flush, which divides ingest throughput under many concurrent senders on
// macOS, where an fsync takes about 10 ms, and changes it by no more than the
// run-to-run spread on a 2-vCPU Linux virtual machine with a flush of about 1.2 ms. A
// throughput ratio would be a timing that a loaded machine blurs, so this pins
// the mechanism instead: with requests queued behind the topic's lock, the first
// Sync is asked for after all of them but the one still appending have appended.
//
// The test runs in a synctest bubble, on its fake clock. The linger is ten timer
// sleeps, about a millisecond of the wall clock, and on a machine loaded enough
// that the queued requests are not scheduled within it (an append stalled for
// milliseconds holding the topic's lock) the first request leaves the wait early
// and asks for the flush after only some of the 16 appends (one to seven were
// seen): the test failed between one run in a hundred and one in twenty under
// eight to sixteen parallel copies of it. On the fake clock a sleep ends only
// when every goroutine of the bubble is blocked for good, and a request waiting
// for the topic's lock is not, so the wait cannot run out while a queued request
// can still append: it ends when the last of them has taken the lock. What the
// test pins is that the wait exists and ends on the arrivals, not how long it is
// or how many sleeps it takes (one sleep passes as well as ten): the length of
// the linger is decision 75's measurement, and no test here can check it
// without a wall clock.
func TestTheSyncLingerLetsQueuedRequestsShareTheFlush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const senders = 16
		spy := &syncSpy{}
		cfg := testConfig(t)
		cfg.open = func(c quill.Config) (topicLog, error) {
			l, err := openQuill(c)
			spy.topicLog = l
			return spy, err
		}
		s := start(t, cfg)
		closeWithin(t, s, 10*time.Second)
		// The appends carry a context that a cleanup cancels before the relay's Close.
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		tp := s.topic(testTopic)

		// Queue every request behind the topic's lock, then let them go together. The
		// lock is given back whatever becomes of the test: the requests wait for it,
		// and the relay's Close, which runs after the test, waits for them.
		tp.mu.Lock()
		locked := true
		unlock := func() {
			if locked {
				locked = false
				tp.mu.Unlock()
			}
		}
		t.Cleanup(unlock)
		var wg sync.WaitGroup
		for i := range senders {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := s.append(ctx, fmt.Sprintf("edge%d", i), noAddr, testTopic, request(t, sid(byte(i)), 1, 1)); err != nil {
					t.Errorf("append %d: %v", i, err)
				}
			}()
		}
		// Not a waitFor: its sleeps are on the fake clock, which does not advance
		// while requests wait for the lock, so the loop yields instead.
		for n := 0; tp.arriving.Load() != senders; n++ {
			if n > 10_000_000 {
				t.Fatalf("%d of %d requests are queued for the topic", tp.arriving.Load(), senders)
			}
			runtime.Gosched()
		}
		unlock()
		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("%d requests that were queued behind the topic's lock were not all answered within 10 s of its release", senders)
		}

		// A request asks for the flush once no request is left to take the lock,
		// and the last to take it may still be appending.
		if got := spy.atFirst.Load(); got < senders-1 {
			t.Fatalf("the first Sync found %d of %d queued requests appended, want at least %d: "+
				"the requests no longer wait for each other before they ask for the flush", got, senders, senders-1)
		}
	})
}
