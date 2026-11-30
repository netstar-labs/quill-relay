package main

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic whose locked figures Stat could not read says so, and gives
// the figures that need no lock, the appends in flight and the time Sync has waited,
// instead of the zeros of a log nobody asked: during a stalled fsync that is all the
// dump can know (A5-26). A topic that was read says so and carries the same two figures.
func TestTheStateLineOfATopicWhoseLockedFiguresWereNotReadSaysSo(t *testing.T) {
	s, err := server.New(server.Config{
		Root: filepath.Join(t.TempDir(), "root"), Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{{Name: "slow", Log: quill.Config{Retention: -1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	oldStat := statServer
	statServer = func(*server.Server) server.Stat {
		return server.Stat{Topics: map[string]server.TopicStat{
			"slow": {LogUnread: true, InFlight: 8, SyncWait: 12 * time.Second},
			"fine": {InFlight: 1, SyncWait: 3 * time.Millisecond},
		}}
	}
	t.Cleanup(func() { statServer = oldStat })

	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"slow", "fine"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	for _, w := range []string{" locked_figures=not_read", " in_flight=8", " sync_wait=12s"} {
		if !strings.Contains(lines["slow"], w) {
			t.Errorf("the state line of the topic that was not read has no %q:\n%s", w, lines["slow"])
		}
	}
	for _, key := range []string{" head=", " records=", " streams=", " reopening=", " buffered_records=", " last_flush_ok=", " checkpoint_age="} {
		if strings.Contains(lines["slow"], key) {
			t.Errorf("the state line of the topic that was not read has %q, a zero standing for a figure nobody read:\n%s", key, lines["slow"])
		}
	}
	for _, w := range []string{" locked_figures=read", " in_flight=1", " sync_wait=3ms", " head=", " reopening=false"} {
		if !strings.Contains(lines["fine"], w) {
			t.Errorf("the state line of the topic that was read has no %q:\n%s", w, lines["fine"])
		}
	}
}
