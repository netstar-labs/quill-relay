package client

import (
	"testing"
	"time"
)

// The client's defaults are stated in the documents as figures, and the tests of each default
// name its constant, so a constant that moved alone would pass them all. The literals here are
// the documents': docs/userguide.md (the producer's buffer, 16 MiB, "Sending records"; the
// request timeout, 30 seconds; the wait of the append command, 10 s; the lease, 30 seconds, and
// "three times in the length ... no oftener than every 100 ms ... 10 minutes at most"; the ping of
// a silent connection, after 10 seconds, answered within another 10),
// docs/reference.md (`limits.read_records`: "The Go client asks for at most 262,144 when its
// caller names no limit") and docs/protocol.md (the same, and the Changes row of 2026-11-18).
func TestTheDefaultsTheDocsStateAreTheClientsConstants(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want int64
	}{
		{"maxAnswerRecords", maxAnswerRecords, 262144},
		{"DefaultMaxBufferBytes", DefaultMaxBufferBytes, 16777216},
		{"DefaultRequestTimeout", int64(DefaultRequestTimeout), int64(30 * time.Second)},
		{"DefaultCloseTimeout", int64(DefaultCloseTimeout), int64(10 * time.Second)},
		{"defaultLeaseTTL", int64(defaultLeaseTTL), int64(30 * time.Second)},
		{"maxLeaseTTL", int64(maxLeaseTTL), int64(10 * time.Minute)},
		{"minRenew", int64(minRenew), int64(100 * time.Millisecond)},
		{"defaultPingAfter", int64(defaultPingAfter), int64(10 * time.Second)},
		{"defaultPingWait", int64(defaultPingWait), int64(10 * time.Second)},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d, the documents say %d", c.name, c.got, c.want)
		}
	}
	// A lease the relay does not state is the default; one it states beyond the cap is held to it.
	if got := leaseTTL(0); got != 30*time.Second {
		t.Errorf("a lease with no length is %v, the documents say 30 s", got)
	}
	if got := leaseTTL(24 * 60 * 60 * 1000); got != 10*time.Minute {
		t.Errorf("a lease of a day is taken as %v, the documents say 10 minutes at most", got)
	}
}
