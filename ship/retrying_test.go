package ship

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// A retry is logged at most once a minute, and the line says how many were not
// logged since the one before (decision 60). Every retry is counted.
func TestRetriesAreLoggedOnceAMinuteWithTheCountHeldBack(t *testing.T) {
	var logged bytes.Buffer
	now := time.Unix(1_000_000, 0)
	s := &Shipper{
		cfg: Config{now: func() time.Time { return now }},
		log: slog.New(slog.NewTextHandler(&logged, nil)),
	}
	retry := func() { s.retrying(errors.New("down"), time.Second) }
	lines := func() []string {
		if logged.Len() == 0 {
			return nil
		}
		return strings.Split(strings.TrimSpace(logged.String()), "\n")
	}

	retry() // the first one is logged, with nothing held back
	if l := lines(); len(l) != 1 || !strings.Contains(l[0], "held_back=0") {
		t.Fatalf("the first retry logged as %q", l)
	}
	for range 5 {
		now = now.Add(10 * time.Second)
		retry() // 10s..50s: held
	}
	now = now.Add(9*time.Second + 999*time.Millisecond) // 59.999s after the line
	retry()
	if l := lines(); len(l) != 1 {
		t.Fatalf("retries inside the minute were logged: %q", l)
	}
	now = now.Add(time.Millisecond) // a minute after the line
	retry()
	l := lines()
	if len(l) != 2 || !strings.Contains(l[1], "held_back=6") {
		t.Fatalf("after a minute: %q, want a second line with held_back=6", l)
	}
	if got := s.Stat().Retries; got != 8 {
		t.Fatalf("%d retries counted, want 8", got)
	}
	// The count starts again after the line.
	now = now.Add(time.Minute)
	retry()
	if l := lines(); len(l) != 3 || !strings.Contains(l[2], "held_back=0") {
		t.Fatalf("a minute later: %q", l)
	}
}
