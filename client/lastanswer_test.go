package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay that answers a request with a 5xx or a 429 is retried (the status alone
// decides, decision 50), and when the caller's context ends or Close gives up, the error
// says what the relay last answered, as it does for an answer of an unknown version. The
// *StatusError is found by errors.As, and the context's error and ErrUndelivered by
// errors.Is.
func TestTheRelaysLastAnswerIsNamedWhenAProducerIsNotAcknowledged(t *testing.T) {
	for _, tc := range []struct {
		status        int
		code, message string
	}{
		{http.StatusInternalServerError, "storage", "the log could not be written"},
		{http.StatusServiceUnavailable, "reopening", "the topic's log is being reopened"},
		{http.StatusServiceUnavailable, "busy", "the relay is at its limit"},
		{http.StatusTooManyRequests, "rate_limited", "too many requests"},
	} {
		t.Run(fmt.Sprintf("%d %s", tc.status, tc.code), func(t *testing.T) {
			var asked atomic.Int64
			ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked.Add(1)
				w.WriteHeader(tc.status)
				w.Write(wire.EncodeError(wire.ErrorBody{Code: tc.code, Message: tc.message}))
			}))
			c := dial(t, ts, func(o *Options) { o.CloseTimeout = 200 * time.Millisecond })
			p := c.Topic(testTopic)
			seq, err := p.Append([]byte("x"))
			if err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("(the relay's last answer: relay: %d %s: %s)", tc.status, tc.code, tc.message)
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			err = p.Sync(ctx, seq)
			t.Log("Sync:", err)
			var se *StatusError
			if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &se) || se.Status != tc.status || se.Code != tc.code {
				t.Fatalf("Sync = %v, want the context's error and the relay's %d %s as a *StatusError", err, tc.status, tc.code)
			}
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("Sync = %q, want it to contain %q", err, want)
			}
			if asked.Load() < 2 {
				t.Fatalf("%d requests: the answer is retried, not given up on", asked.Load())
			}
			err = p.Close()
			t.Log("Close:", err)
			se = nil
			if !errors.Is(err, ErrUndelivered) || !errors.As(err, &se) || se.Status != tc.status || se.Code != tc.code {
				t.Fatalf("Close = %v, want ErrUndelivered and the relay's %d %s as a *StatusError", err, tc.status, tc.code)
			}
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("Close = %q, want it to contain %q", err, want)
			}
		})
	}
}

// One acknowledgement ends what was kept: a producer that the relay has since failed to
// answer in another way (here, a request that dies) names no stale 500.
func TestTheRelaysLastAnswerIsForgottenWhenARecordIsAcknowledged(t *testing.T) {
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n == 1 {
			return http.StatusInternalServerError, nil
		}
		return http.StatusOK, nil
	}}
	var asked atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if asked.Add(1) > 2 {
			panic(http.ErrAbortHandler) // the stream is reset: no answer at all
		}
		s.ServeHTTP(w, r)
	}))
	c := dial(t, ts, func(o *Options) { o.CloseTimeout = 200 * time.Millisecond })
	p := c.Topic(testTopic)
	first, err := p.Append([]byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Sync(context.Background(), first); err != nil {
		t.Fatalf("Sync of the first record = %v, want it acknowledged after the 500", err)
	}
	second, err := p.Append([]byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err = p.Sync(ctx, second)
	t.Log("Sync:", err)
	var se *StatusError
	if !errors.Is(err, context.DeadlineExceeded) || errors.As(err, &se) || strings.Contains(err.Error(), "last answer") {
		t.Fatalf("Sync = %v, want the context's error alone: the 500 was before an acknowledgement", err)
	}
	err = p.Close()
	t.Log("Close:", err)
	if !errors.Is(err, ErrUndelivered) || errors.As(err, &se) || strings.Contains(err.Error(), "last answer") {
		t.Fatalf("Close = %v, want ErrUndelivered alone", err)
	}
}
