package client

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// busyFirst answers the first n GETs whose path ends in suffix with the relay's
// 503 busy and a Retry-After of one second, as a relay whose log did not answer
// in time does (A1d-S3), and passes everything else to the relay.
func busyFirst(n int32, suffix string, seen *atomic.Int32) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, suffix) && seen.Add(1) <= n {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusServiceUnavailable)
				w.Write([]byte(`{"version":1,"code":"` + wire.CodeBusy + `","message":"the topic's log did not answer in time"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// A relay answers a read of a topic's figures 503 busy with a Retry-After when its
// log is in a stalled fsync for longer than it waits: it did not process the
// request, and asks for it again. The client asks again, within RequestTimeout,
// so that a disk slower than the relay's wait is not a failed Head, and a tail
// that begins at the head does not end on it.
func TestAReadOfFiguresAnswered503BusyIsAskedAgainWithinTheRequestTimeout(t *testing.T) {
	var seen atomic.Int32
	r := startRelay(t, busyFirst(1, "/head", &seen))
	c := dial(t, r.ts, nil)
	began := time.Now()
	head, err := c.Reader(testTopic).Head()
	if err != nil {
		t.Fatalf("Head after one 503 busy: %v, want the head", err)
	}
	if head != 0 || seen.Load() != 2 {
		t.Errorf("Head = %d after %d requests, want 0 after 2", head, seen.Load())
	}
	if d := time.Since(began); d < time.Second {
		t.Errorf("Head returned after %v: the Retry-After of 1 s was not waited", d)
	}
}

// The retry ends with RequestTimeout: a relay that answers busy every time is
// a failed Head with the relay's answer, not a wait without end.
func TestAReadOfFiguresThatStaysBusyFailsWithTheRelaysAnswer(t *testing.T) {
	var seen atomic.Int32
	r := startRelay(t, busyFirst(1<<30, "/head", &seen))
	c := dial(t, r.ts, func(o *Options) { o.RequestTimeout = 2500 * time.Millisecond })
	began := time.Now()
	_, err := c.Reader(testTopic).Head()
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusServiceUnavailable || se.Code != wire.CodeBusy {
		t.Fatalf("Head against a relay that stays busy: %v, want its 503 busy", err)
	}
	if d := time.Since(began); d > 4*time.Second {
		t.Errorf("Head returned after %v, want about RequestTimeout (2.5 s)", d)
	}
	if n := seen.Load(); n < 2 {
		t.Errorf("%d requests, want it asked again at least once", n)
	}
}
