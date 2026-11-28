package server

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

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
	tp := s.topic(testTopic)

	// Queue every request behind the topic's lock, then let them go together.
	tp.mu.Lock()
	var wg sync.WaitGroup
	for i := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mustAppend(t, s, fmt.Sprintf("edge%d", i), sid(byte(i)), 1, 1)
		}()
	}
	waitFor(t, "every request to queue for the topic", func() bool { return tp.arriving.Load() == senders })
	tp.mu.Unlock()
	wg.Wait()

	if got := spy.atFirst.Load(); got < senders/2 {
		t.Fatalf("the first Sync found %d of %d queued requests appended, want at least %d: "+
			"the requests no longer wait for each other before they ask for the flush", got, senders, senders/2)
	}
}
