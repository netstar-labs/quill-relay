package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic whose log is being reopened says reopening=true and
// leaves out head, first and bytes: the log is absent, and the zeros it would
// print read as an empty topic (A5-11). A topic in service prints them.
func TestTheStateLineOfATopicBeingReopenedLeavesOutWhatTheAbsentLogCannotSay(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	s, err := server.New(server.Config{
		Root: root, Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		CheckpointInterval: 5 * time.Millisecond,
		Topics: []server.Topic{
			{Name: "stuck", Log: quill.Config{Retention: 24 * time.Hour, PruneInterval: time.Second}},
			{Name: "fine", Log: quill.Config{Retention: -1}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// The writer's lock file replaced by a directory: the log fails at its next
	// pass, and every reopen after that fails too, so the topic stays absent.
	lock := filepath.Join(root, "stuck", "quill.lock")
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	keystest.WaitFor(t, "the log to fail and its reopen to be under way", 10*time.Second, 5*time.Millisecond, func() bool {
		st := s.Stat().Topics["stuck"]
		return st.Reopening && st.Reopens > 0
	})
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"stuck", "fine"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	for _, w := range []string{" reopening=true ", " reopens=", " holes_unknown=false "} {
		if !strings.Contains(lines["stuck"], w) {
			t.Errorf("the state line of the reopening topic has no %q:\n%s", w, lines["stuck"])
		}
	}
	for _, key := range []string{" head=", " first=", " bytes=", " records=", " holes="} {
		if strings.Contains(lines["stuck"], key) {
			t.Errorf("the state line of a topic whose log is absent has %q, a zero standing for the absent log:\n%s", key, lines["stuck"])
		}
		if !strings.Contains(lines["fine"], key) {
			t.Errorf("the state line of a topic in service has no %q:\n%s", key, lines["fine"])
		}
	}
	if !strings.Contains(lines["fine"], " reopening=false ") {
		t.Errorf("the state line of a topic in service has no reopening=false:\n%s", lines["fine"])
	}
}
