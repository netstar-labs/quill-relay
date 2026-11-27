package client

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// After an acknowledgement the delay of the next failure starts from the first
// again: a relay that failed several times and then took a batch is not the
// relay that has been failing for ever, and a later failure does not wait the
// long delay that those had earned.
func TestBackoffStartsAgainAfterAnAcknowledgement(t *testing.T) {
	const failures = 6
	// Requests 1 to 6 fail, 7 is acknowledged, 8 fails and 9 is acknowledged.
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n <= failures || n == failures+2 {
			return http.StatusServiceUnavailable, nil
		}
		return http.StatusOK, nil
	}}
	c := dial(t, serveTLS(t, s), func(o *Options) {
		o.backoff, o.backoffTo = 30*time.Millisecond, 2*time.Second
		o.FlushInterval = time.Hour
		o.MaxBatchBytes = len(payloadFor(1)) + recordOverhead // one record to a request
	})
	p := c.Topic(testTopic)
	if _, err := p.AppendBatch([][]byte{payloadFor(1), payloadFor(2)}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := p.Sync(ctx, 2); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	seen := s.seen()
	if len(seen) != failures+3 {
		t.Fatalf("%d requests, want %d", len(seen), failures+3)
	}
	// As the seventh failure in a line it would wait 1.44 to 1.92 s; as the first, 22 to 30 ms.
	if gap := seen[failures+2].at.Sub(seen[failures+1].at); gap > 500*time.Millisecond {
		t.Fatalf("the first failure after an acknowledgement was retried after %v: the delay did not start again", gap)
	}
}
