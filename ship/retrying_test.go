package ship

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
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

// The relay chooses the Gap of every acknowledgement, so the line that says it
// recorded one is let through once a minute, like a retry, with the count held back.
func TestARelaysGapReportsAreLoggedOnceAMinuteWithTheCountHeldBack(t *testing.T) {
	var logged bytes.Buffer
	now := time.Unix(1_000_000, 0)
	s := &Shipper{
		cfg: Config{now: func() time.Time { return now }},
		log: slog.New(slog.NewTextHandler(&logged, nil)),
	}
	for range 20 {
		s.relayGap(7, 100)
		now = now.Add(time.Second)
	}
	if l := strings.Split(strings.TrimSpace(logged.String()), "\n"); len(l) != 1 || !strings.Contains(l[0], "held_back=0") {
		t.Fatalf("20 reports within a minute logged as %q, want one line", l)
	}
	now = now.Add(time.Minute)
	s.relayGap(7, 100)
	if l := strings.Split(strings.TrimSpace(logged.String()), "\n"); len(l) != 2 || !strings.Contains(l[1], "held_back=19") {
		t.Fatalf("after a minute: %q, want a second line with held_back=19", l)
	}
}

// While the relay's certificate is refused before the pin is looked at, the
// text of the refusal is the peer's: crypto/tls quotes a URI that does not parse,
// in full and more than once, so a peer on the path with no key sends 60 KB and
// the shipper's one line a minute would be 120 KB, at the default level.
func TestARetryLineDoesNotCarryAStrangersCertificateWhole(t *testing.T) {
	endpoint := keystest.ServeUnparseable(t, 60000)
	dir := edgeDir(t)
	openEdge(t, dir, quill.Config{})
	logged := &keystest.Buffer{}
	c, err := client.Dial(client.Options{Identity: identity(endpoint), RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	s, err := Open(Config{Dir: dir, Client: c, Topic: testTopic, Logger: slog.New(slog.NewTextHandler(logged, nil))})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	keystest.WaitFor(t, "the retry line", 10*time.Second, 5*time.Millisecond, func() bool {
		return strings.Contains(logged.String(), "retrying")
	})
	stop()
	<-done
	got := logged.String()
	if !strings.Contains(got, "failed to parse certificate") {
		t.Fatalf("the failure is not the one under test:\n%.500s", got)
	}
	if len(got) > 4<<10 {
		t.Errorf("one stranger's certificate made %d bytes of log; it starts %.200s", len(got), got)
	}
}
