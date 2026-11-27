package keys

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"testing"
)

// openFiles counts the descriptors the process holds, or skips the test.
func openFiles(t *testing.T) int {
	t.Helper()
	es, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Skip("no /dev/fd to count descriptors with")
	}
	return len(es)
}

// The collector closes a file that nobody closed, and so hides a leak for as long
// as it does not run: each of these tests stops it, as the one for OpenStore does.

// A caller that gives up waiting for the lock closes the lock file, so that a
// process that keeps asking while the lock is held does not pile descriptors up.
func TestUpdateContextThatGivesUpLeavesNoDescriptorOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.key")
	if _, err := Create(path, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	held, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	// A context that is done tries the lock once and gives up, without a wait.
	done, stop := context.WithCancel(context.Background())
	stop()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	before := openFiles(t)
	for range 300 {
		if err := UpdateContext(done, path, func(*File) (bool, error) { return false, nil }); !errors.Is(err, context.Canceled) {
			t.Fatalf("under a held lock: %v", err)
		}
	}
	if after := openFiles(t); after > before+10 {
		t.Fatalf("%d descriptors open before 300 given-up waits and %d after: the lock file is left open", before, after)
	}
}

// UpdateContext lets go of the lock when it returns: the next call takes it. A
// context that is done takes a free lock and gives up on a held one, so that a
// lock that was not released fails the call at once, and not when the collector
// closes the file.
func TestUpdateContextReleasesTheLockWhenItReturns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.key")
	if _, err := Create(path, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	_, a := newKey(t)
	done, stop := context.WithCancel(context.Background())
	stop()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	for i := range 3 {
		if err := UpdateContext(done, path, func(f *File) (bool, error) { f.Pins = []ID{a}; return i == 0, nil }); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	// Also when fn refuses or the file cannot be read.
	if err := UpdateContext(done, path, func(*File) (bool, error) { return false, os.ErrInvalid }); !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("fn's error: %v", err)
	}
	if err := UpdateContext(done, path, func(*File) (bool, error) { return false, nil }); err != nil {
		t.Fatalf("after fn's error: %v", err)
	}
}

// A lock file is the owner's alone: nobody else is to hold a lock on the
// neighbour of a key file or of the bindings.
func TestTheLockFileIsPrivate(t *testing.T) {
	defer syscall.Umask(syscall.Umask(0)) // so that the umask does not hide a mode that is too wide
	path := filepath.Join(t.TempDir(), "client.key")
	if _, err := Create(path, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	if err := Update(path, func(*File) (bool, error) { return false, nil }); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("the lock file has mode %v, want 0600", fi.Mode().Perm())
	}
	// The bindings file's is the same.
	dir := t.TempDir()
	s := openStore(t, dir, newClock())
	_, k := newKey(t)
	if err := s.Bind(k, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "bindings.lock")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the bindings' lock file: %v, %v", fi, err)
	}
}

// Reading the bindings file again, because another process replaced it, closes
// the file of the snapshot that is replaced.
func TestAReloadClosesTheSnapshotItReplaces(t *testing.T) {
	dir := t.TempDir()
	s := openStore(t, dir, newClock())
	_, k := newKey(t)
	if err := s.Bind(k, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bindings")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	before := openFiles(t)
	for range 300 {
		// A new file in the old one's place, as another process's change is.
		if err := os.WriteFile(path+".new", content, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".new", path); err != nil {
			t.Fatal(err)
		}
		wantBound(t, s, k, "edge-07")
	}
	if after := openFiles(t); after > before+10 {
		t.Fatalf("%d descriptors open before 300 reloads and %d after: a reload leaves the file it replaced open", before, after)
	}
}
