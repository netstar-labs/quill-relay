//go:build unix

package keys

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// within runs f and fails if it does not return in time. A FIFO with no writer
// that is opened for reading waits, so the writer end is opened non-blocking to
// let a stuck open return and nothing outlive the test.
func within(t *testing.T, fifo, what string, f func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		return err
	case <-time.After(3 * time.Second):
		if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		t.Fatalf("%s did not return within 3s", what)
		return nil
	}
}

// A bindings file that is a FIFO with no writer is refused as unreadable (503,
// decision 66), and the refusal comes back: the open must not wait for a writer
// that never comes. At the start, and when a regular file is swapped for one.
func TestAStoreWhoseBindingsAreAFIFOIsRefusedWithoutBlocking(t *testing.T) {
	t.Run("OpenStore", func(t *testing.T) {
		dir := t.TempDir()
		fifo := filepath.Join(dir, "bindings")
		if err := syscall.Mkfifo(fifo, 0o600); err != nil {
			t.Skipf("no FIFO here: %v", err)
		}
		err := within(t, fifo, "OpenStore of a FIFO", func() error {
			s, err := OpenStore(dir, 0, nil)
			if err == nil {
				s.Close()
			}
			return err
		})
		if !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("OpenStore of a FIFO = %v, want ErrUnavailable naming a regular file", err)
		}
	})
	t.Run("reload", func(t *testing.T) {
		dir := t.TempDir()
		s, err := OpenStore(dir, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		if _, err := s.Issue("edge", "test", time.Hour, nil); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "bindings")
		fifo := filepath.Join(dir, "fifo")
		if err := syscall.Mkfifo(fifo, 0o600); err != nil {
			t.Skipf("no FIFO here: %v", err)
		}
		if err := os.Rename(fifo, path); err != nil {
			t.Fatal(err)
		}
		err = within(t, path, "Lookup after the bindings became a FIFO", func() error {
			_, _, err := s.Lookup(ID{1})
			return err
		})
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf("Lookup with a FIFO as the bindings = %v, want ErrUnavailable", err)
		}
	})
}
