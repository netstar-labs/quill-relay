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

// The lease's length is the relay's word. One of 0, a negative number or a number
// too big for a Duration must not make the Consumer renew in a loop.
func TestAConsumerDoesNotRenewInALoopForAnAbsurdLeaseLength(t *testing.T) {
	for _, ttl := range []int64{0, -5, 1, 999, 1 << 62} {
		var requests atomic.Int64
		ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.Copy(io.Discard, r.Body)
			requests.Add(1)
			fmt.Fprintf(w, `{"token":"t","ttl_ms":%d,"offset":1,"lag":0,"protected":false}`, ttl)
		}))
		c := dial(t, ts, nil)
		cons, err := c.Reader(testTopic).Consumer("x", quill.ConsumerOptions{})
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(500 * time.Millisecond)
		if err := cons.Close(); err != nil {
			t.Fatal(err)
		}
		// The lease, the release, and at most a renewal every minRenew: five in half a second (it was hundreds).
		if n := requests.Load(); n > 8 {
			t.Errorf("ttl_ms=%d: %d lease requests in half a second", ttl, n)
		}
	}
}

func TestLeaseTTL(t *testing.T) {
	for ms, want := range map[int64]time.Duration{
		-1 << 63: defaultLeaseTTL, -1: defaultLeaseTTL, 0: defaultLeaseTTL,
		1: time.Millisecond, 300: 300 * time.Millisecond, 30000: 30 * time.Second,
		int64(maxLeaseTTL / time.Millisecond): maxLeaseTTL, 1<<62 - 1: maxLeaseTTL, 1<<63 - 1: maxLeaseTTL,
	} {
		if got := leaseTTL(ms); got != want {
			t.Errorf("leaseTTL(%d) = %v, want %v", ms, got, want)
		}
	}
}
