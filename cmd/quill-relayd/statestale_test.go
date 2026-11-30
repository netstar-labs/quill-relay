package main

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic names the consumers that consumer_ttl has stopped
// protecting, and counts the segments deleted past a consumer, always, so that
// a topic whose retention is deleting what a consumer has not read does not
// read as a healthy one in the dump (decision 79).
func TestTheStateLineOfATopicNamesItsStaleConsumers(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	// Records that are already old when the relay opens the topic.
	l, err := quill.Open(quill.Config{Dir: filepath.Join(root, "held"), Retention: -1})
	if err != nil {
		t.Fatal(err)
	}
	for seq := uint64(1); seq <= 3; seq++ {
		b, err := envelope.Append(nil, &envelope.Envelope{Principal: "edge", StreamID: envelope.StreamID{1}, StreamSeq: seq, SourceAt: 1700000000, Payload: []byte("p")})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := l.Append(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)

	s, err := server.New(server.Config{
		Root: root, Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{
			{Name: "held", Log: quill.Config{Retention: -1, ProtectedConsumers: []string{"keeper"}, ConsumerTTL: time.Second, PruneInterval: time.Second}},
			{Name: "quiet", Log: quill.Config{Retention: -1}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	keystest.WaitFor(t, "consumer_ttl to find keeper stale", 15*time.Second, 10*time.Millisecond, func() bool {
		return len(s.Stat().Topics["held"].Log.StaleConsumers) > 0
	})
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"held", "quiet"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	for name, want := range map[string][]string{
		"held":  {"stale_consumers=keeper", "dropped_segments=0"},
		"quiet": {"stale_consumers=none", "dropped_segments=0"},
	} {
		for _, w := range want {
			if !strings.Contains(lines[name], w) {
				t.Errorf("the state line of topic %s has no %q:\n%s", name, w, lines[name])
			}
		}
	}
}
