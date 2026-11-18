//go:build unix

package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A configuration file that is a FIFO with no writer is refused, and the
// refusal comes back: opening it for reading must not wait for a writer that
// never comes. The start, -check and a reload on SIGHUP all read it here.
func TestLoadRefusesAFIFOWithoutBlocking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.json")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := Load(path)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("Load of a FIFO = %v, want ErrConfig naming a regular file", err)
		}
	case <-time.After(3 * time.Second):
		// Let the blocked open return, so the goroutine does not outlive the test.
		if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		t.Fatal("Load of a FIFO with no writer did not return within 3s")
	}
}
