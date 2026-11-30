package main

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

type anyoneHere struct{}

func (anyoneHere) Authenticate(*http.Request) (string, error) { return "anyone", nil }
func (anyoneHere) Authorize(server.Access) bool               { return true }

// The state line of a topic carries what quill reports of its storage, always,
// so that a topic that cannot store what it is sent does not read as a healthy
// one in the dump (decision 79).
func TestTheStateLineOfATopicSaysWhetherItsStorageIsFailing(t *testing.T) {
	s, err := server.New(server.Config{
		Root: filepath.Join(t.TempDir(), "root"), Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{
			{Name: "healthy", Log: quill.Config{Retention: -1}},
			{Name: "full", Log: quill.Config{Retention: -1, MinFreeBytes: 1 << 60, PruneInterval: time.Second}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	keystest.WaitFor(t, "the log to find its disk full", 10*time.Second, 5*time.Millisecond, func() bool {
		return s.Stat().Topics["full"].Log.DiskFull
	})
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"healthy", "full"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	for name, want := range map[string][]string{
		"healthy": {"disk_full=false", "flush_failing=false", "buffered_records=0", "last_flush_ok="},
		"full":    {"disk_full=true", "flush_failing=false", "buffered_records=0", "last_flush_ok="},
	} {
		for _, w := range want {
			if !strings.Contains(lines[name], w) {
				t.Errorf("the state line of topic %s has no %q:\n%s", name, w, lines[name])
			}
		}
	}
}
