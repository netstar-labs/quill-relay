package client

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay that asks to be left alone for a time (a 429 or a 503 with Retry-After)
// is left alone for that long by a Stream, and not for the shorter backoff the
// client would have chosen: the wait handed to OnRetry is the longer of the two.
// The test ends the wait by cancelling the context in OnRetry, so that it
// takes no time, and checks the wait the Stream chose.
func TestStreamAppendWaitsAsLongAsTheRelayAsksToBeLeftAlone(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		header string
		want   time.Duration
	}{
		{"429 with seconds", http.StatusTooManyRequests, "1", time.Second},
		{"503 with seconds", http.StatusServiceUnavailable, "3", 3 * time.Second},
		{"no Retry-After: the backoff alone", http.StatusServiceUnavailable, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) {
				if tc.header == "" {
					return tc.status, nil
				}
				return tc.status, map[string]string{"Retry-After": tc.header}
			}}
			c := dial(t, serveTLS(t, s), func(o *Options) { o.backoff = time.Millisecond })
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			st := c.Stream(testTopic, [16]byte{1})
			var waits []time.Duration
			st.OnRetry = func(err error, wait time.Duration) {
				var se *StatusError
				if !errors.As(err, &se) || se.Status != tc.status {
					t.Errorf("OnRetry was given %v, want the %d", err, tc.status)
				}
				waits = append(waits, wait)
				cancel()
			}
			_, err := st.Append(ctx, 1, []StreamRecord{{Payload: []byte("x")}})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Append = %v, want the context's error", err)
			}
			if len(waits) != 1 {
				t.Fatalf("OnRetry was called %d times, want 1", len(waits))
			}
			if tc.want == 0 {
				if waits[0] <= 0 || waits[0] >= time.Second {
					t.Errorf("the wait was %v: want the short backoff", waits[0])
				}
			} else if waits[0] != tc.want {
				t.Errorf("the wait was %v, want the %v the relay asked for (the backoff is 1 ms)", waits[0], tc.want)
			}
		})
	}
}
