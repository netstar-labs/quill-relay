package server

import (
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// linesWith is the lines of a text log that contain every one of parts.
func linesWith(log string, parts ...string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		ok := l != ""
		for _, p := range parts {
			ok = ok && strings.Contains(l, p)
		}
		if ok {
			out = append(out, l)
		}
	}
	return out
}

// A5-8: a checkpoint that forgets streams says so, once, with how many and how
// long the oldest had been idle: until then a retry of one is stored again and
// nothing in the relay's output explains it. A checkpoint that forgets none
// says nothing.
func TestACheckpointThatExpiresStreamsSaysSoOnce(t *testing.T) {
	clock := newFakeClock()
	var logged keystest.Buffer
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.StreamTTL = 100 * 1e9
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	clock.Advance(10)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	clock.Advance(89)
	mustAppend(t, s, "edge", sid(3), 1, 1)

	s.topics[testTopic].checkpoint() // 99 s in: stream 1 has been idle for 99, stream 2 for 89
	if got := linesWith(logged.String(), "expired"); len(got) != 0 {
		t.Fatalf("a checkpoint that forgot nothing logged:\n%s", strings.Join(got, "\n"))
	}
	clock.Advance(11) // 110 s: streams 1 and 2 have been idle for 110 and 100 s
	mustAppend(t, s, "edge", sid(3), 2, 1)
	s.topics[testTopic].checkpoint()
	got := linesWith(logged.String(), "level=WARN", "topic="+testTopic, "expired")
	if len(got) != 1 {
		t.Fatalf("a checkpoint that forgot two streams logged %d lines about it:\n%s", len(got), logged.String())
	}
	for _, want := range []string{"expired=2", "oldest_idle=1m50s"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("the line has no %q:\n%s", want, got[0])
		}
	}
}

// A5-8: a rebuild that has to evict (the log holds more streams of a principal
// than the table's limit, as when the limit was lowered) says how many, once.
func TestARebuildThatEvictsStreamsSaysSoOnce(t *testing.T) {
	cfg := testConfig(t)
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := byte(1); i <= 3; i++ {
		mustAppend(t, s, "edge", sid(i), 1, 1)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checkpointPath(cfg)); err != nil { // the whole log is folded
		t.Fatal(err)
	}
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	cfg.StreamsPerPrincipal = 2
	s = start(t, cfg)
	if st := s.Stat().Topics[testTopic]; st.Streams != 2 || st.Evicted != 1 {
		t.Fatalf("after the rebuild: %+v", st)
	}
	got := linesWith(logged.String(), "level=WARN", "topic="+testTopic, "evicted")
	if len(got) != 1 {
		t.Fatalf("a rebuild that evicted one stream logged %d lines about it:\n%s", len(got), logged.String())
	}
	if !strings.Contains(got[0], "evicted=1") {
		t.Errorf("the line has no evicted=1:\n%s", got[0])
	}
}
