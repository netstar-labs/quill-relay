package server

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// syncGate holds the first Sync until release is closed, and counts the batches
// appended.
type syncGate struct {
	topicLog
	appended        atomic.Int64
	parked, release chan struct{}
	once            sync.Once
}

func (l *syncGate) AppendBatch(payloads [][]byte) (uint64, error) {
	seq, err := l.topicLog.AppendBatch(payloads)
	l.appended.Add(1)
	return seq, err
}

func (l *syncGate) Sync(ctx context.Context, seq uint64) error {
	first := false
	l.once.Do(func() { first = true; close(l.parked) })
	if first {
		<-l.release
	}
	return l.topicLog.Sync(ctx, seq)
}

// A request waits for its records to be durable outside the topic's lock: while one
// request is held in its flush, another request on the topic still appends. With the
// flush taken under the lock, every request on the topic would queue behind one
// fsync. Before this test only TestConcurrencyBounds caught that, by its timing, as a
// side effect (A7 second reader, Y-58: "durable ack outside the lock").
func TestARequestWaitingForItsFlushDoesNotHoldTheTopic(t *testing.T) {
	gate := &syncGate{parked: make(chan struct{}), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		gate.topicLog = l
		return gate, err
	}
	s := start(t, cfg)
	// The held flush is let go whatever becomes of the test, before the relay's
	// Close, which waits for the requests.
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(gate.release) }) }
	t.Cleanup(release)
	ctx := testCtx(t)

	first := make(chan error, 1)
	go func() {
		_, err := s.append(ctx, "edge1", noAddr, testTopic, request(t, sid(1), 1, 1))
		first <- err
	}()
	select {
	case <-gate.parked:
	case <-time.After(5 * time.Second):
		t.Fatal("the first request did not ask for its flush within 5 s")
	}
	second := make(chan error, 1)
	go func() {
		_, err := s.append(ctx, "edge2", noAddr, testTopic, request(t, sid(2), 1, 1))
		second <- err
	}()
	for deadline := time.Now().Add(5 * time.Second); gate.appended.Load() < 2; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("a second request did not append within 5 s while the first waited for its flush: the flush holds the topic's lock")
		}
	}
	release()
	for i, ch := range []chan error{first, second} {
		if err := <-ch; err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
}
