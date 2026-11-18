//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
)

// The verbs that open the bindings, given a FIFO with no writer named bindings,
// say so and exit 1: they used to wait in the open.
func TestAVerbRefusesABindingsFileThatIsAFIFO(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, keys.StateDir)
	if err := os.Mkdir(state, 0o700); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(state, "bindings")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	type result struct {
		exit        int
		out, stderr string
	}
	done := make(chan result, 1)
	go func() {
		exit, out, stderr := cmd(t, "", "enrol", "list", "-root", root)
		done <- result{exit, out, stderr}
	}()
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" || !strings.Contains(r.stderr, "regular file") {
			t.Errorf("enrol list: exit %d, stdout %q, stderr %q; want exit %d naming a regular file", r.exit, r.out, r.stderr, exitError)
		}
	case <-time.After(3 * time.Second):
		if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		t.Fatal("enrol list with a FIFO as the bindings did not return within 3s")
	}
}
