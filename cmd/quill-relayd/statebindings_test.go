package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// logLine returns the line of out that contains what, "" if none.
func logLine(out, what string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, what) {
			return l
		}
	}
	return ""
}

// claimsRefusal reports whether out makes the claim that clients are refused
// with 401 or are unauthenticated. It looks for the claim itself: a bare "401"
// also matches a key pin, a timestamp ("03.401-07:00") and a temp-dir number.
func claimsRefusal(out string) bool {
	for _, claim := range []string{"status=401", "refused with 401", "unauthenticated"} {
		if strings.Contains(out, claim) {
			return true
		}
	}
	return false
}

// reloadAndWait sends SIGHUP and waits for the line that ends the reload.
func reloadAndWait(d *daemon) string {
	d.t.Helper()
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.wait("msg=reloaded ")
	return d.log.String()
}

// A relay that starts on a root with no bindings file says so once, at Info
// (a first start is legitimate and must not alarm), says nothing about who is
// refused, and carries the counts on the line that says it is serving.
func TestAStartWithNoBindingsFileSaysSoAtInfoAndCountsNone(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("msg=serving ")
	out := d.log.String()
	note := logLine(out, "no bindings file found")
	if note == "" {
		t.Fatalf("the relay started on a root with no bindings file and did not say so:\n%s", out)
	}
	if !strings.Contains(note, "level=INFO") {
		t.Errorf("a first start is legitimate and must not alarm; the note is not at Info: %s", note)
	}
	if claimsRefusal(out) || strings.Contains(out, "bindings cannot be read") {
		t.Errorf("the log of a start with no file makes a claim it cannot know:\n%s", out)
	}
	if l := logLine(out, "msg=serving "); !strings.Contains(l, "bound_keys=0") || !strings.Contains(l, "pending_tokens=0") {
		t.Errorf("the serving line does not carry the counts: %s", l)
	}
}

// A relay that starts on a root with a bindings file counts what is in it and
// does not say it found none.
func TestAStartWithABindingsFileCountsItsKeysAndTokens(t *testing.T) {
	s := newSite(t)
	_, id := s.relay.Client(s.dir, "https://127.0.0.1:1")
	keystest.Bind(s.root, id, "edge")
	st, err := keys.OpenStore(filepath.Join(s.root, keys.StateDir), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Issue("edge-2", "test", time.Hour, nil); err != nil {
		t.Fatal(err)
	}
	st.Close()

	d := s.start()
	d.wait("msg=serving ")
	out := d.log.String()
	if strings.Contains(out, "no bindings file found") {
		t.Errorf("the relay says it found no bindings file, and there is one:\n%s", out)
	}
	if l := logLine(out, "msg=serving "); !strings.Contains(l, "bound_keys=1") || !strings.Contains(l, "pending_tokens=1") {
		t.Errorf("the serving line does not count the key and the token: %s", l)
	}
	if l := reloadAndWait(d); !strings.Contains(logLine(l, "msg=reloaded "), "bound_keys=1") {
		t.Errorf("the reloaded line does not count the key:\n%s", l)
	}
}

// A bindings file that the relay read and that is gone is unreadable: every
// request is a 503. The reload that finds it so must say it cannot read the
// bindings, and must not say there is no file (a first start) nor that clients
// are refused with 401, which is the one thing it is not (decision 66).
func TestAReloadAfterTheBindingsFileWasLostSaysItCannotReadThem(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("msg=serving ")
	if !strings.Contains(d.log.String(), "no bindings file found") {
		t.Fatalf("the start with no file did not say so:\n%s", d.log.String())
	}

	// A client is enrolled while the relay runs, and the relay reads the file.
	c, _ := s.client(d, "edge")
	if _, err := appendTo(c, "events", 1, 1); err != nil {
		t.Fatal(err)
	}
	if l := logLine(reloadAndWait(d), "msg=reloaded "); !strings.Contains(l, "bound_keys=1") || !strings.Contains(l, "pending_tokens=0") {
		t.Errorf("the reload after an enrolment does not count the key: %s", l)
	}

	if err := os.Remove(filepath.Join(s.root, keys.StateDir, "bindings")); err != nil {
		t.Fatal(err)
	}
	out := reloadAndWait(d)
	if strings.Contains(out, "no bindings file found") || claimsRefusal(out) {
		t.Errorf("a file the relay read and lost is reported as a start with no file, or as a 401:\n%s", out)
	}
	warn := logLine(out, "the bindings cannot be read")
	if warn == "" || !strings.Contains(warn, "level=WARN") || !strings.Contains(warn, "err=") {
		t.Errorf("no Warn with the error says the bindings cannot be read: %q\n%s", warn, out)
	}
	if l := logLine(out, "msg=reloaded "); !strings.Contains(l, "bindings_err=") || strings.Contains(l, "bound_keys=") {
		t.Errorf("the reloaded line does not carry bindings_err instead of counts: %s", l)
	}
}

// A reload reads the relay's own bindings: it opens nothing and makes nothing,
// not in the root in force and not in a root the file now names.
func TestAReloadOpensAndCreatesNothingForTheBindings(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("msg=serving ")
	c, _ := s.client(d, "edge")
	if _, err := appendTo(c, "events", 1, 1); err != nil {
		t.Fatal(err)
	}
	list := func(dir string) string {
		es, err := os.ReadDir(dir)
		if err != nil {
			return err.Error()
		}
		var names []string
		for _, e := range es {
			names = append(names, e.Name())
		}
		return strings.Join(names, ",")
	}
	state := filepath.Join(s.root, keys.StateDir)
	before := list(state)

	other := filepath.Join(s.dir, "elsewhere")
	s.root = other
	s.write(`"topics":{"events":{"retention":"-1s"}}`)
	out := reloadAndWait(d)
	if _, err := os.Stat(other); err == nil {
		t.Errorf("a reload made the root the file now names")
	}
	if after := list(state); after != before {
		t.Errorf("a reload changed the state directory: %q, was %q", after, before)
	}
	// The counts are of the store the relay authenticates against: the one in the root in force.
	if l := logLine(out, "msg=reloaded "); !strings.Contains(l, "bound_keys=1") {
		t.Errorf("the reload did not count the bindings of the root in force: %s", l)
	}
}
