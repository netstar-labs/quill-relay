package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
)

func TestUsageAndStartupErrors(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "edge")
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	l.Append([]byte("x"))
	l.Close()
	base := []string{"-dir", dir, "-relay", "https://127.0.0.1:1", "-topic", "events"}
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
		"a plaintext relay": {[]string{"run", "-dir", dir, "-relay", "http://127.0.0.1:1", "-topic", "events"}, exitError, "must be https"},
		"no log there":      {[]string{"run", "-dir", filepath.Join(dir, "nope"), "-relay", "https://127.0.0.1:1", "-topic", "events"}, exitError, "not a log"},
	} {
		var stderr bytes.Buffer
		if got := run(context.Background(), c.args, &stderr); got != c.exit || !strings.Contains(stderr.String(), c.says) {
			t.Errorf("%s: exit %d, stderr %q; want exit %d and %q", name, got, stderr.String(), c.exit, c.says)
		}
	}
	// run with a cancelled context and no relay to reach: it stops cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	if got := run(ctx, append([]string{"run"}, base...), &stderr); got != exitOK {
		t.Errorf("run, interrupted: exit %d, stderr %q", got, stderr.String())
	}
	// reset when the relay cannot be asked is an error, not a reset.
	stderr.Reset()
	if got := run(ctx, append([]string{"reset", "-reason", "test"}, base...), &stderr); got != exitError {
		t.Errorf("reset with no relay: exit %d, stderr %q", got, stderr.String())
	}
}
