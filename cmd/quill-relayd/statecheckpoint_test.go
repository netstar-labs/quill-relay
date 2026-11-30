package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic says how old its checkpoint is, always, and
// whether the last write of it failed, so that a relay that cannot write
// checkpoints does not read as one that can (decisions 42 and 44).
func TestTheStateLineOfATopicSaysWhetherItsCheckpointIsFailing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	// A directory where the checkpoint's temporary file goes: every write fails.
	if err := os.MkdirAll(filepath.Join(root, ".relay", "broken.checkpoint.tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	var logged keystest.Buffer
	s, err := server.New(server.Config{
		Root: root, Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		CheckpointInterval: 5 * time.Millisecond, Logger: slog.New(slog.NewTextHandler(&logged, nil)),
		Topics: []server.Topic{
			{Name: "broken", Log: quill.Config{Retention: -1}},
			{Name: "fine", Log: quill.Config{Retention: -1}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	keystest.WaitFor(t, "the checkpoint of the broken topic to fail", 10*time.Second, 5*time.Millisecond, func() bool {
		return strings.Contains(logged.String(), "checkpoint not written")
	})
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"broken", "fine"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	age := regexp.MustCompile(` checkpoint_age=\S+ `)
	for name, want := range map[string]string{"broken": "checkpoint_failing=true", "fine": "checkpoint_failing=false"} {
		if !strings.Contains(lines[name], want) {
			t.Errorf("the state line of topic %s has no %q:\n%s", name, want, lines[name])
		}
		if !age.MatchString(lines[name]) {
			t.Errorf("the state line of topic %s has no checkpoint_age:\n%s", name, lines[name])
		}
	}
}
