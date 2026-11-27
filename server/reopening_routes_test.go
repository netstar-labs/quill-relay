package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Every route that uses the topic's log answers 503 reopening, with Retry-After 1,
// while the log is out of service, and not 500 storage: the handler returns the
// refusal c.log gave before it touches the log or the topic it did not get.
// Register, delete and the consumers listing had no such test.
func TestEveryRouteThatUsesTheLogAnswersReopeningWhileItIsOutOfService(t *testing.T) {
	s := start(t, testConfig(t))
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	tp := s.topics[testTopic]
	tp.mu.Lock()
	log := tp.log
	tp.log = nil
	tp.mu.Unlock()
	// Put the log back so the server closes it.
	t.Cleanup(func() {
		tp.mu.Lock()
		tp.log = log
		tp.mu.Unlock()
	})

	zero := uint64(1)
	for _, r := range []struct {
		name, method, path string
		body               any
	}{
		{"records", "GET", base + "/records?from=1", nil},
		{"head", "GET", base + "/head", nil},
		{"stat", "GET", base + "/stat", nil},
		{"offset", "GET", base + "/offset?time=1", nil},
		{"streams", "GET", base + "/streams", nil},
		{"reset", "POST", fmt.Sprintf("%s/streams/%x/reset", base, sid(1)), wire.ResetRequest{To: &zero, Reason: "r"}},
		{"consumers", "GET", base + "/consumers", nil},
		{"register", "POST", base + "/consumers/billing", wire.RegisterRequest{}},
		{"delete", "DELETE", base + "/consumers/billing", nil},
		{"lease", "POST", leasePath("billing"), wire.LeaseRequest{}},
		{"commit", "PUT", offsetPath("billing"), wire.CommitRequest{Next: &zero}},
	} {
		t.Run(r.name, func(t *testing.T) {
			status, h, out := rawCall(t, ts, r.method, r.path, "alice", "", r.body)
			e, err := wire.DecodeError(out)
			if status != 503 || err != nil || e.Code != wire.CodeReopening || h.Get("Retry-After") != "1" {
				t.Fatalf("%s %s: %d %s, Retry-After %q, want 503 %s with Retry-After 1", r.method, strings.TrimPrefix(r.path, base), status, out, h.Get("Retry-After"), wire.CodeReopening)
			}
		})
	}
}
