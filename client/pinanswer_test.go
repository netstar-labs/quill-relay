package client

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A producer facing a relay whose key it does not pin retries, since a relay can
// come back with the right key, and gave up with only the context's error: the
// operator was not told why nothing was acknowledged (A7-O8). The pin mismatch of
// the last attempt is named in what Sync and Close return, as stat names it.
func TestProducerNamesARelayWhoseKeyIsNotPinnedWhenItGivesUp(t *testing.T) {
	other := keystest.NewRelay(t.TempDir())
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("a request reached a relay whose key is not pinned")
	}))
	ts.Config.ErrorLog = log.New(io.Discard, "", 0) // one failed handshake a retry
	ts.EnableHTTP2 = true
	ts.TLS = other.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	c := dial(t, ts, func(o *Options) { o.CloseTimeout = 200 * time.Millisecond })
	p := c.Topic(testTopic)
	seq, err := p.Append(payloadFor(1))
	if err != nil {
		t.Fatal(err)
	}
	p.Flush()
	waitFor(t, "a failed attempt", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.failing
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	want := "the relay's key is not pinned: it showed " + other.Pin.String()
	err = p.Sync(ctx, seq)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrPin) || !strings.Contains(err.Error(), want) {
		t.Errorf("Sync = %v; want context.Canceled and ErrPin, saying %q", err, want)
	}
	err = p.Close()
	if !errors.Is(err, ErrUndelivered) || !errors.Is(err, ErrPin) || !strings.Contains(err.Error(), want) {
		t.Errorf("Close = %v; want ErrUndelivered and ErrPin, saying %q", err, want)
	}
}
