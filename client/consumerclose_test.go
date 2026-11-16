package client

import (
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// Close of a Consumer must not wait for the renewal in flight. A relay that hangs on
// it would otherwise hold Close for RequestTimeout, and then the release, which has
// to be sent, for another.
func TestConsumerCloseDoesNotWaitForARenewalInFlight(t *testing.T) {
	var calls atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if calls.Add(1) == 2 { // the first renewal: the relay hangs on it until the client gives up
			<-r.Context().Done()
			return
		}
		fmt.Fprint(w, `{"token":"t","ttl_ms":1000,"offset":1,"lag":0,"protected":false}`)
	}))
	const requestTimeout = 3 * time.Second
	c := dial(t, ts, func(o *Options) { o.RequestTimeout = requestTimeout })
	cons, err := c.Reader(testTopic).Consumer("x", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// The lease is renewed three times in a second: wait for the renewal that hangs to be sent.
	waitFor(t, "the renewal in flight", func() bool { return calls.Load() >= 2 })
	begun := time.Now()
	if err := cons.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if took := time.Since(begun); took > requestTimeout/3 {
		t.Fatalf("Close took %v with a renewal hanging and RequestTimeout %v", took, requestTimeout)
	}
	if calls.Load() != 3 {
		t.Fatalf("%d requests: the lease, the renewal that hung and the release make three", calls.Load())
	}
}
