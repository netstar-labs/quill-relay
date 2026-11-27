package keys

import (
	"errors"
	"os"
	"testing"
	"time"
)

// A change that cannot be written is an error, and the file is as it was: Redeem
// that reported success with nothing bound would answer 200 to a client whose key
// the relay then refuses, and Issue would hand out a secret that redeems nothing.
// The error is not ErrRefused, which is the uniform answer of a token that cannot
// be redeemed and would make a failing disk look like a bad token.
func TestAFailedWriteOfTheBindingsFileIsAnErrorAndChangesNothing(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only directory")
	}
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	_, bound := newKey(t)
	if err := s.Bind(bound, "edge-07", "op"); err != nil { // also leaves the lock file
		t.Fatal(err)
	}
	secret := issue(t, s, "edge-07", time.Hour)
	rotation, err := s.Issue("edge-07", "op", time.Hour, &bound)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	restore := func() {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(restore)
	if f, err := os.CreateTemp(dir, "probe"); err == nil {
		f.Close()
		os.Remove(f.Name())
		restore()
		t.Skip("a read-only directory can still be written here")
	}

	notRefused := func(what string, err error) {
		t.Helper()
		if err == nil || errors.Is(err, ErrRefused) || errors.Is(err, ErrFull) {
			t.Errorf("%s with the bindings file unwritable: %v; want an error that is not a refusal", what, err)
		}
	}
	_, err = s.Redeem(k1, secret)
	notRefused("Redeem", err)
	_, err = s.Redeem(k2, rotation)
	notRefused("Redeem of a rotation", err)
	_, err = s.Issue("edge-08", "op", time.Hour, nil)
	notRefused("Issue", err)
	_, err = s.Issue("edge-07", "op", time.Hour, &bound)
	notRefused("Issue of a rotation", err)
	notRefused("Bind", s.Bind(k2, "edge-09", "op"))
	_, err = s.Revoke("edge-07")
	notRefused("Revoke", err)

	restore()
	wantBound(t, s, k1, "")
	wantBound(t, s, k2, "")
	wantBound(t, s, bound, "edge-07") // not retired, not revoked
	if bs, ts, err := s.List(); err != nil || len(bs) != 1 || len(ts) != 2 {
		t.Fatalf("after the failures: %d bindings, %d tokens, %v; want 1 and 2", len(bs), len(ts), err)
	}
	// The tokens were not spent: both redeem now.
	if _, err := s.Redeem(k1, secret); err != nil {
		t.Fatalf("Redeem once the file can be written: %v", err)
	}
	if _, err := s.Redeem(k2, rotation); err != nil {
		t.Fatalf("Redeem of the rotation once the file can be written: %v", err)
	}
	wantBound(t, s, k1, "edge-07")
	wantBound(t, s, k2, "edge-07")
}
