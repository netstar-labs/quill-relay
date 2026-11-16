package client

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
)

// blackholed makes every dial of c's transport take d and then fail as a dial to a
// host that never answers fails: with the net package's own timeout error, which
// is a context.DeadlineExceeded as far as errors.Is can tell. It counts the dials.
func blackholed(t *testing.T, c *Client, d time.Duration) *atomic.Int64 {
	t.Helper()
	var dials atomic.Int64
	c.http.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		dials.Add(1)
		expired, cancel := context.WithTimeout(ctx, d)
		defer cancel()
		<-expired.Done()
		return (&net.Dialer{}).DialContext(expired, network, addr)
	}
	return &dials
}

func TestADialTimeoutIsNotALinkTooSlowForTheBatch(t *testing.T) {
	// The control: the error of the test's dial is what the transport gives for a
	// dial timeout, and it passes for a timed-out request.
	ts := serveTLS(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	probe := dial(t, ts, nil)
	blackholed(t, probe, time.Millisecond)
	_, err := probe.Topics()
	var op *net.OpError
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &op) || op.Op != "dial" {
		t.Fatalf("the simulated dial timeout is %T %v, not the transport's", err, err)
	}

	t.Run("Producer", func(t *testing.T) {
		c := dial(t, ts, func(o *Options) { o.RequestTimeout = time.Minute; o.FlushInterval = time.Hour })
		dials := blackholed(t, c, 20*time.Millisecond)
		p := c.Topic(testTopic)
		payloads := make([][]byte, 64)
		for i := range payloads {
			payloads[i] = []byte("x")
		}
		p.AppendBatch(payloads)
		p.Flush()
		waitFor(t, "four failed dials", func() bool { return dials.Load() >= 4 })
		p.mu.Lock()
		slow := p.slow
		p.mu.Unlock()
		if slow.records != 0 {
			t.Fatalf("a relay that cannot be connected to has set the batch limit to %d records", slow.records)
		}
	})

	t.Run("Stream", func(t *testing.T) {
		c := dial(t, ts, func(o *Options) { o.RequestTimeout = time.Minute })
		dials := blackholed(t, c, 20*time.Millisecond)
		st := c.Stream(testTopic, envelope.StreamID{13})
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		if _, err := st.Append(ctx, 1, streamRecords(1, 64)); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Append = %v", err)
		}
		if dials.Load() < 2 || st.slow.records != 0 {
			t.Fatalf("after %d failed dials the batch limit is %d records", dials.Load(), st.slow.records)
		}
	})
}
