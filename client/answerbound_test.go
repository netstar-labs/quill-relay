package client

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// An answer that is cut short, its connection lost after a part of the body
// and before the length it promised, is a failure of the transport, not an
// answer that does not make sense: do returns the read's error, and the callers
// that classify errors (a retry of an append, for one) see a cut link.
func TestAnAnswerCutShortIsATransportFailure(t *testing.T) {
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"topics":["a"`))
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))
	c := dial(t, ts, nil)
	topics, err := c.Topics()
	if err == nil {
		t.Fatalf("Topics = %v, nil: a cut answer was taken for a whole one", topics)
	}
	if strings.Contains(err.Error(), "unusable answer") {
		t.Fatalf("Topics error = %q: the cut answer was decoded as if it were whole, and the error of the read was dropped", err)
	}
	var se *StatusError
	if errors.As(err, &se) {
		t.Fatalf("Topics error = %v: a 200 whose body was cut is not a refusal", err)
	}
}

// A refusal is read from at most wire.MaxErrorBody bytes: a relay, or something
// in front of it, that answers a call with an error and an endless body is not
// followed to the end of it. The control calls allow an answer of 128 MiB when
// all goes well, and that allowance is not for a refusal.
func TestAnErrorBodyIsReadToItsBoundAndNoFurther(t *testing.T) {
	const total = 64 << 20
	var written atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		chunk := make([]byte, 64<<10)
		for written.Load() < total {
			if r.Context().Err() != nil {
				return
			}
			n, err := w.Write(chunk)
			written.Add(int64(n))
			if err != nil {
				return // the client has stopped reading
			}
		}
	}))
	c := dial(t, ts, nil)
	_, err := c.Topics()
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusInternalServerError {
		t.Fatalf("Topics = %v, want a *StatusError of 500", err)
	}
	if n := written.Load(); n >= total/2 {
		t.Fatalf("the relay wrote %d bytes of an error body before the client stopped reading: the read of a refusal is not bounded", n)
	}
}
