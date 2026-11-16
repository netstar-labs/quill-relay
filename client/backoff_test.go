package client

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A Producer asleep in a backoff longer than CloseTimeout, whose relay has come
// back, must make one more attempt when Close is called: waiting the backoff out
// would outlast CloseTimeout and lose what is buffered.
func TestCloseWakesABackoffSleep(t *testing.T) {
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n == 1 {
			return http.StatusServiceUnavailable, nil
		}
		return http.StatusOK, nil
	}}
	c := dial(t, serveTLS(t, s), func(o *Options) {
		o.backoff, o.backoffTo = 3*time.Second, 3*time.Second // at least 2.25 s of sleep after the first failure
		o.CloseTimeout = time.Second
	})
	p := c.Topic(testTopic)
	if _, err := p.Append([]byte("x")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the first, failed request", func() bool { return len(s.seen()) == 1 })
	waitFor(t, "the producer to be failing", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.failing })
	begun := time.Now()
	if err := p.Close(); err != nil {
		t.Fatalf("Close = %v after %v: the record was not delivered by the relay that had come back", err, time.Since(begun))
	}
	if took := time.Since(begun); took > 900*time.Millisecond {
		t.Fatalf("Close took %v", took)
	}
	if seen := s.seen(); len(seen) != 2 || seen[1].first != 1 || seen[1].count != 1 {
		t.Fatalf("requests %+v", seen)
	}
}

// After a request timed out the batch is halved and sent again at once (decision
// 92): the link is slow, not down, so no backoff stands between the halvings, and
// they do not count as attempts that make the next backoff longer.
func TestAProducerSendsAHalvedBatchAtOnceAfterATimeout(t *testing.T) {
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, carrying(s, 20*time.Millisecond)), func(o *Options) {
		o.RequestTimeout = 500 * time.Millisecond
		o.FlushInterval = time.Hour
		o.backoff, o.backoffTo = 4*time.Second, 4*time.Second
	})
	p := c.Topic(testTopic)
	payloads := make([][]byte, 64)
	for i := range payloads {
		payloads[i] = payloadFor(uint64(i + 1))
	}
	if _, err := p.AppendBatch(payloads); err != nil {
		t.Fatal(err)
	}
	begun := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := p.Sync(ctx, 64); err != nil {
		t.Fatal(err)
	}
	// 64 and 32 records time out (500 ms each), then four requests of 16 take 320 ms each:
	// about 2.3 s. With a backoff of 3 to 4 s before each halving it was about 9 s.
	took := time.Since(begun)
	t.Logf("two halvings took %v", took)
	if took > 5*time.Second {
		t.Fatalf("two halvings took %v: the Producer waited out a backoff between them", took)
	}
	for _, r := range s.seen() {
		if r.count > 16 {
			t.Fatalf("a request of %d records got through a link that carries 16 in the timeout: %+v", r.count, s.seen())
		}
	}
}

// Close wakes a sleeping backoff once: a relay that is still down is then retried
// at the backoff's pace again, not in a loop.
func TestCloseWakesABackoffSleepOnce(t *testing.T) {
	s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) { return http.StatusServiceUnavailable, nil }}
	c := dial(t, serveTLS(t, s), func(o *Options) {
		o.backoff, o.backoffTo = 200*time.Millisecond, 200*time.Millisecond
		o.CloseTimeout = 600 * time.Millisecond
	})
	p := c.Topic(testTopic)
	p.Append([]byte("x"))
	waitFor(t, "the first request", func() bool { return len(s.seen()) == 1 })
	if err := p.Close(); !errors.Is(err, ErrUndelivered) {
		t.Fatalf("Close = %v", err)
	}
	// The first attempt, the one Close woke, and at most one per backoff of 150 to 200 ms in the 600 ms left.
	if n := len(s.seen()); n > 7 {
		t.Fatalf("%d requests: a woken backoff must not become a busy loop", n)
	}
}
