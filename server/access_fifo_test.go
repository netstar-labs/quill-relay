//go:build unix

package server

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// An access file that is a FIFO with no writer is refused, at the start and at
// a reload, and the refusal comes back: the open must not wait for a writer
// that never comes. A reload that waits holds up the daemon's stop.
func TestAccessFileThatIsAFIFOIsRefusedWithoutBlocking(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.json")
	keystest.WriteAccess(path, `{}`)
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	if err := os.Rename(fifo, path); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		load func() error
	}{
		{"Reload", rules.Reload},
		{"LoadRules", func() error { _, err := LoadRules(path); return err }},
	} {
		name, load := c.name, c.load
		done := make(chan error, 1)
		go func() { done <- load() }()
		select {
		case err := <-done:
			if !errors.Is(err, ErrConfig) {
				t.Errorf("%s of a FIFO = %v, want ErrConfig", name, err)
			}
		case <-time.After(3 * time.Second):
			if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				w.Close()
			}
			t.Errorf("%s of a FIFO with no writer did not return within 3s", name)
		}
	}
}
