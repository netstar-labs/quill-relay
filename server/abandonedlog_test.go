package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// abandonedAt starts a relay that logs at level, over a log whose Sync gives
// up at once on a cancelled request, and returns a function that makes one
// authenticated append from 192.0.2.7 whose client has already gone.
func abandonedAt(t *testing.T, level slog.Level) (abandon func(), logged *keystest.Buffer, clock *fakeClock) {
	t.Helper()
	logged, clock = &keystest.Buffer{}, newFakeClock()
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: level}))
	cfg.now = clock.Now
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := (&faults{}).open(c)
		return &cancelOnSync{topicLog: l}, err
	}
	s := start(t, cfg)
	h := s.Handler()
	return func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequest(http.MethodPost, appendPath(testTopic), bytes.NewReader(encoded(sid(1), 1, 1))).WithContext(ctx)
		req.RemoteAddr = "192.0.2.7:4433"
		req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
		req.Header.Set("Test-Principal", "edge")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}, logged, clock
}

// A principal whose client gives up as it sends is authenticated, but it can
// do so as often as it likes, and at debug each one was a line of its own with
// no address: the same flood the refusal budget closes for a stranger. They go
// under the budget, one line a minute with the count held back, and carry
// where the request came from.
func TestAbandonedRequestsAtDebugAreLoggedUnderABudgetWithTheirAddress(t *testing.T) {
	const attempts = 30
	abandon, logged, clock := abandonedAt(t, slog.LevelDebug)
	for range attempts {
		abandon()
	}
	lines := func() int { return strings.Count(logged.String(), "request abandoned") }
	if n := lines(); n != 1 {
		t.Fatalf("%d abandoned requests logged as %d lines:\n%s", attempts, n, logged.String())
	}
	if got := logged.String(); !strings.Contains(got, "addr=192.0.2.7") || !strings.Contains(got, "principal=edge") {
		t.Errorf("the line does not say who and from where:\n%s", got)
	}
	logged.Reset()
	clock.Advance(60)
	abandon()
	if got := logged.String(); lines() != 1 || !strings.Contains(got, "held_back=29") {
		t.Fatalf("after a minute:\n%s", got)
	}
}

// At the default level the line is not written at all, and nothing is counted
// under the budget for it: it is not asked for.
func TestAbandonedRequestsAtInfoAreNotLogged(t *testing.T) {
	abandon, logged, _ := abandonedAt(t, slog.LevelInfo)
	for range 5 {
		abandon()
	}
	if got := logged.String(); strings.Contains(got, "abandoned") {
		t.Fatalf("logged at info:\n%s", got)
	}
}
