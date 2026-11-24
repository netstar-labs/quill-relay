package keys

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func wantStatus(t testing.TB, s *Store, found bool, bound, pending int, wantErr bool) {
	t.Helper()
	f, b, p, err := s.Status()
	if f != found || b != bound || p != pending || (err != nil) != wantErr {
		t.Fatalf("Status = found %v, bound %d, pending %d, err %v; want found %v, bound %d, pending %d, error %v", f, b, p, err, found, bound, pending, wantErr)
	}
}

// Status says whether a file was found, counts what has not expired, and
// reports a file that was read and is gone as unreadable, never as not found.
func TestStatusReportsTheFileTheStoreReadsAndNothingElse(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	path := filepath.Join(dir, "bindings")

	// Never seen: not found, nothing counted, and no error; Status creates nothing.
	wantStatus(t, s, false, 0, 0, false)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Status made the bindings file: %v", err)
	}

	// A file made by another writer is found, as a request would find it.
	other := openStore(t, dir, c)
	_, k1 := newKey(t)
	secret := issue(t, other, "edge-07", time.Hour)
	issue(t, other, "edge-08", time.Minute)
	wantStatus(t, s, true, 0, 2, false)
	if _, err := other.Redeem(k1, secret); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, s, true, 1, 1, false)

	// What has expired is not counted.
	c.advance(2 * time.Minute)
	wantStatus(t, s, true, 1, 0, false)

	// The file was read and is gone: unreadable, not "not found".
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, s, false, 0, 0, true)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Status made the bindings file: %v", err)
	}
}

// A file that cannot be decoded is unreadable, and found: it is there.
func TestStatusOfAFileThatCannotBeDecodedIsAnError(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, _, _, err := s.Status()
	if !f || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Status = found %v, err %v; want found, ErrUnavailable", f, err)
	}
}
