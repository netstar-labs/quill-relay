package client

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A long poll that comes back empty long before it was to must not be asked again at
// once: a relay that answers instantly would be asked in a loop.
func TestReadWaitPacesItselfAgainstARelayThatAnswersAnEmptyPollAtOnce(t *testing.T) {
	var reads atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		w.Write(wire.AppendFramesHeader(nil, 0))
	}))
	c := dial(t, ts, func(o *Options) { o.backoff = 50 * time.Millisecond })
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if _, err := c.Reader(testTopic).ReadWait(ctx, 1, 0); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ReadWait = %v", err)
	}
	// A pause of 37 to 50 ms between polls: at most about 14 in 500 ms. It was over a thousand.
	if n := reads.Load(); n > 20 {
		t.Fatalf("%d reads in 500 ms", n)
	}
}
