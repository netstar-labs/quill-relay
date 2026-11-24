package main

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic says how many streams the relay has forgotten since
// it opened the log, always, so that the dump of a relay that forgets is not
// the dump of one that never did (decision 14).
func TestTheStateLineOfATopicCountsTheStreamsItForgot(t *testing.T) {
	s, err := server.New(server.Config{
		Root: filepath.Join(t.TempDir(), "root"), Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{{Name: "events", Log: quill.Config{Retention: -1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s)
	for _, w := range []string{"evicted=0", "expired=0"} {
		if l := out.String(); !strings.Contains(l, w) {
			t.Errorf("the state line of a topic has no %q:\n%s", w, l)
		}
	}
}
