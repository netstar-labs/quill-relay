package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// bounded is a context for a run that is expected to return on its own: a run
// that does not ends with the context, which is a failed expectation of the exit
// status, where it would otherwise hold the test until go test's alarm.
func bounded(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestUsageAndStartupErrors(t *testing.T) {
	withEdgeLogWait(t, 50*time.Millisecond) // "no log there" waits for the log before it fails
	dir := filepath.Join(t.TempDir(), "edge")
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	l.Append([]byte("x"))
	l.Close()
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	base := []string{"-dir", dir, "-identity", identity, "-topic", "events"}
	for name, c := range map[string]struct {
		args []string
		exit int
		says string
	}{
		"no verb":                {nil, exitUsage, "usage:"},
		"an unknown verb":        {[]string{"ship"}, exitUsage, "usage:"},
		"no flags":               {[]string{"run"}, exitUsage, "usage:"},
		"an unknown flag":        {append([]string{"run", "-fast"}, base...), exitUsage, "usage:"},
		"a stray argument":       {append(append([]string{"run"}, base...), "now"), exitUsage, "usage:"},
		"reset without a reason": {append([]string{"reset"}, base...), exitUsage, "usage:"},
		// No plaintext, from the command line too (decision 16).
		"a plaintext relay": {append([]string{"run", "-relay", "http://127.0.0.1:1"}, base...), exitError, "must be https"},
		"no log there":      {[]string{"run", "-dir", filepath.Join(dir, "nope"), "-identity", identity, "-topic", "events"}, exitError, "not a log"},
		// A key file that is not there is an error, never a new key (decision 27).
		"no key file": {[]string{"run", "-dir", dir, "-identity", filepath.Join(dir, "no.key"), "-topic", "events"}, exitError, "no such file"},
		"no identity": {[]string{"run", "-dir", dir, "-topic", "events"}, exitUsage, "usage:"},
	} {
		var stderr bytes.Buffer
		if got := run(bounded(t), c.args, nil, &stderr); got != c.exit || !strings.Contains(stderr.String(), c.says) {
			t.Errorf("%s: exit %d, stderr %q; want exit %d and %q", name, got, stderr.String(), c.exit, c.says)
		}
	}
	// run with a cancelled context and no relay to reach: it stops cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	if got := run(ctx, append([]string{"run"}, base...), nil, &stderr); got != exitOK {
		t.Errorf("run, interrupted: exit %d, stderr %q", got, stderr.String())
	}
	// reset when the relay cannot be asked is an error, not a reset.
	stderr.Reset()
	if got := run(ctx, append([]string{"reset", "-reason", "test"}, base...), nil, &stderr); got != exitError {
		t.Errorf("reset with no relay: exit %d, stderr %q", got, stderr.String())
	}
}

// A consumer offset ahead of the edge log (a copy of a live directory, its consumer
// file taken after the segments) stops run, which says reset recovers it, and reset
// opens the consumer anyway: it gets as far as asking the relay.
func TestResetOpensAConsumerAheadOfTheLog(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "edge")
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		l.Append([]byte("x"))
	}
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	r, err := quill.OpenReader(dir, quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := r.Consumer("relay", quill.ConsumerOptions{Protect: quill.ProtectOn})
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	r.Close()
	l.Close()
	path := filepath.Join(dir, "consumers", "relay")
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(old))
	if len(fields) != 3 {
		t.Fatalf("consumer file %q", old)
	}
	if err := os.WriteFile(path, []byte(fields[0]+" 99 "+fields[2]+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	base := []string{"-dir", dir, "-identity", identity, "-topic", "events"}

	var stderr bytes.Buffer
	if got := run(bounded(t), append([]string{"run"}, base...), nil, &stderr); got != exitError ||
		!strings.Contains(stderr.String(), "ahead of the log") || !strings.Contains(stderr.String(), "quill-ship reset") {
		t.Errorf("run: exit %d, stderr %q; want exit %d, the consumer ahead of the log, and reset as the way out", got, stderr.String(), exitError)
	}
	stderr.Reset()
	if got := run(bounded(t), append([]string{"reset", "-reason", "test"}, base...), nil, &stderr); got != exitError ||
		strings.Contains(stderr.String(), "ahead of the log") || !strings.Contains(stderr.String(), "reset failed") {
		t.Errorf("reset: exit %d, stderr %q; want it past Open, failing at the relay", got, stderr.String())
	}
}

// The build stamps main.version into every command; quill-ship reports it as
// quill-relay does: a version verb, and a version attribute on the first line
// run logs.
func TestTheVersionIsReported(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	version = "v9.9.9"
	var stdout, stderr bytes.Buffer
	if got := run(context.Background(), []string{"version"}, &stdout, &stderr); got != exitOK || stdout.String() != "v9.9.9\n" {
		t.Errorf("version: exit %d, stdout %q, stderr %q; want exit 0 and v9.9.9", got, stdout.String(), stderr.String())
	}
	if got := run(context.Background(), []string{"version", "now"}, nil, &stderr); got != exitUsage {
		t.Errorf("version with a word: exit %d", got)
	}
	dir := filepath.Join(t.TempDir(), "edge")
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	l.Append([]byte("x"))
	l.Close()
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stderr.Reset()
	run(ctx, []string{"run", "-dir", dir, "-identity", identity, "-topic", "events"}, nil, &stderr)
	first, _, _ := strings.Cut(stderr.String(), "\n")
	if !strings.Contains(first, "version=v9.9.9") {
		t.Errorf("the first line of run is %q; want it to carry version=v9.9.9", first)
	}
}
