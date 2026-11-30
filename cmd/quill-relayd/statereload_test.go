package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// stateLines asks the daemon for its state and returns the lines of the dump
// that begin with prefix, once the dump has reached the line of the topic events.
func stateLines(d *daemon, prefix string) []string {
	d.t.Helper()
	d.log.Reset()
	d.signals <- syscall.SIGUSR1
	d.wait("topic=events ")
	var out []string
	for _, l := range strings.Split(d.log.String(), "\n") {
		if strings.Contains(l, "msg=state "+prefix) {
			out = append(out, l)
		}
	}
	return out
}

// A reload that could not apply the access rules leaves the old ones in force
// and logs it once; the dump says, for as long as the relay runs, which part
// failed, when, why, and what is in force (decisions 72 and 79).
func TestTheDumpSaysWhichPartTheLastReloadCouldNotApply(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("serving")

	// Before any reload the three parts are as the start applied them.
	if lines := stateLines(d, "part="); len(lines) != 3 {
		t.Errorf("the dump has %d reload lines at start, want one for each of access, keys and topics:\n%s", len(lines), strings.Join(lines, "\n"))
	} else {
		for _, l := range lines {
			if !strings.Contains(l, "ok=true") || !strings.Contains(l, "err=none") {
				t.Errorf("a part that was applied at start does not say so: %s", l)
			}
		}
	}

	if err := os.WriteFile(s.access, []byte(`{not json`), 0o600); err != nil {
		t.Fatal(err)
	}
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=false")

	lines := stateLines(d, "part=")
	if len(lines) != 3 {
		t.Fatalf("the dump has %d reload lines, want one for each of access, keys and topics:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	part := func(name string) string {
		for _, l := range lines {
			if strings.Contains(l, "part="+name+" ") {
				return l
			}
		}
		t.Errorf("the dump has no reload line for part %s", name)
		return ""
	}
	access := part("access")
	for _, want := range []string{"ok=false", "applied_at=", "last_attempt=", "access file"} {
		if !strings.Contains(access, want) {
			t.Errorf("the access line does not say %q: %s", want, access)
		}
	}
	for _, name := range []string{"keys", "topics"} {
		if l := part(name); !strings.Contains(l, "ok=true") || !strings.Contains(l, "err=none") {
			t.Errorf("the %s line says the part failed when only the access rules did: %s", name, l)
		}
	}
	// The topics line says what is served and the limits in force.
	if l := part("topics"); !strings.Contains(l, "topics=events") || !strings.Contains(l, "limits=") {
		t.Errorf("the topics line does not name the served topics and the limits: %s", l)
	}

	// A reload that succeeds ends the failure, and the dump says so.
	keystest.WriteAccess(s.access, `{"edge":{"append":["events"],"read":["events"]}}`)
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=true")
	if l := stateLines(d, "part=access "); len(l) != 1 || !strings.Contains(l[0], "ok=true") || !strings.Contains(l[0], "err=none") {
		t.Errorf("after a reload that applied the access rules the dump still says they failed: %v", l)
	}
}

// A configuration that cannot be read stops the reload before any part is
// tried: the last attempt of every part failed with that error.
func TestTheDumpSaysThatAConfigurationThatCannotBeReadFailedEveryPart(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("serving")
	if err := os.WriteFile(s.config, []byte(`{not json`), 0o600); err != nil {
		t.Fatal(err)
	}
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.wait("the configuration cannot be used")
	lines := stateLines(d, "part=")
	if len(lines) != 3 {
		t.Fatalf("the dump has %d reload lines, want 3:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	for _, l := range lines {
		if !strings.Contains(l, "ok=false") || strings.Contains(l, "err=none") {
			t.Errorf("a part whose reload never began reads as applied: %s", l)
		}
	}
}

// A server that nobody has told of a reload has no record, and the dump has no
// reload line for it: it does not say a part was applied that nobody applied.
func TestTheDumpOfAServerWithNoReloadRecordHasNoReloadLine(t *testing.T) {
	s, err := server.New(server.Config{
		Root: filepath.Join(t.TempDir(), "root"), Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{{Name: "events"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	if strings.Contains(out.String(), "part=") {
		t.Fatalf("a reload line for a server with no record:\n%s", out.String())
	}
}

// The limits the dump prints are the ones the relay runs on. The four timeouts
// belong to the listener, which a reload does not change (decision 76): after a
// reload that changes one, the dump says the one still running, and the rest of
// the limits say what the reload set.
func TestTheDumpSaysTheTimeoutsTheListenerRunsOn(t *testing.T) {
	s := newSite(t)
	s.write(`"topics":{"events":{"retention":"-1s"}},"limits":{"write_timeout":"1m","body_bytes":1048576}`)
	d := s.start()
	d.wait("serving")
	s.write(`"topics":{"events":{"retention":"-1s"}},"limits":{"write_timeout":"2m30s","body_bytes":2097152}`)
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=true")

	lines := stateLines(d, "part=topics ")
	if len(lines) != 1 {
		t.Fatalf("the dump has %d topics lines, want 1:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	l := lines[0]
	if !strings.Contains(l, "ok=true") {
		t.Errorf("the reload applied the topics and limits, and the line does not say so: %s", l)
	}
	if !strings.Contains(l, "WriteTimeout:1m0s") || strings.Contains(l, "2m30s") {
		t.Errorf("the line does not say the write timeout the listener runs on (1m0s), which a reload does not change: %s", l)
	}
	if !strings.Contains(l, "BodyBytes:2097152") {
		t.Errorf("the line does not say the body limit the reload set: %s", l)
	}
}

// The dump says what the last reload did before it waits for any topic: a topic
// whose log call is stuck holds the lock that Stat waits for, and the lines of
// the reload are what an operator asks the dump for in that very state.
func TestTheDumpSaysWhatTheLastReloadDidWhileATopicIsStuck(t *testing.T) {
	held, release := make(chan struct{}), make(chan struct{})
	oldStat := statServer
	statServer = func(s *server.Server) server.Stat {
		close(held)
		<-release
		return s.Stat()
	}
	t.Cleanup(func() { statServer = oldStat })

	s := newSite(t)
	d := s.start()
	t.Cleanup(func() { close(release) }) // runs before the daemon closes: lets the stuck dump end
	d.wait("serving")
	d.log.Reset()
	d.signals <- syscall.SIGUSR1
	select {
	case <-held:
	case <-time.After(5 * time.Second):
		t.Fatalf("the dump never reached the topics:\n%s", d.log.String())
	}
	// The topics are not answering: the three lines of the reload are already
	// written (the log is asynchronous, so they are waited for, in order), and the
	// line that needs the topics is not.
	d.wait("msg=state part=topics ")
	log := d.log.String()
	if strings.Contains(log, "msg=state connections=") {
		t.Errorf("the connections line is written while the topics do not answer:\n%s", log)
	}
	for _, part := range []string{"part=access ", "part=keys ", "part=topics "} {
		if !strings.Contains(log, "msg=state "+part) {
			t.Errorf("the dump waits for a topic before it says %q:\n%s", part, log)
		}
	}
	if !strings.Contains(log, "topics=events ") {
		t.Errorf("the topics line does not name the topic served while it is stuck:\n%s", log)
	}
}
