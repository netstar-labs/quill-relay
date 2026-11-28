package server

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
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
// Sync is asked for after most of them have appended.
func TestTheSyncLingerLetsQueuedRequestsShareTheFlush(t *testing.T) {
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
	waitFor(t, "every request to queue for the topic", func() bool { return tp.arriving.Load() == senders })
	unlock()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%d requests that were queued behind the topic's lock were not all answered within 10 s of its release", senders)
	}

	if got := spy.atFirst.Load(); got < senders/2 {
		t.Fatalf("the first Sync found %d of %d queued requests appended, want at least %d: "+
			"the requests no longer wait for each other before they ask for the flush", got, senders, senders/2)
	}
}
