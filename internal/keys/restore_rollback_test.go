package keys

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The bindings file is the only record of who is enrolled and of which tokens
// are unspent (decision 66), and the store reads whatever file is there. So a
// restore of an older copy of it undoes every revocation and every redemption
// made since the copy: the revoked key is bound again, the spent token can be
// redeemed again, and a key bound since is no longer bound. The user guide
// ("Backing up and restoring a relay", "Revoking") and the protocol's
// bindings-file section say so; this test pins what they say. A change that
// makes an assertion here fail must change that text.
func TestARestoredBindingsFileUndoesRevocationAndRedemption(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	path := filepath.Join(dir, "bindings")

	_, k1 := newKey(t)
	_, k2 := newKey(t)
	_, k3 := newKey(t)
	if err := s.Bind(k1, "bob", "op"); err != nil {
		t.Fatal(err)
	}
	secret := issue(t, s, "dave", time.Hour)

	// The backup: the file as it is now.
	older, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	// After the backup: bob's key is revoked and the token is redeemed.
	if n, err := s.Revoke("bob"); err != nil || n != 1 {
		t.Fatalf("Revoke(bob) = %d, %v; want 1, nil", n, err)
	}
	if _, err := s.Redeem(k2, secret); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, k1, "")
	wantBound(t, s, k2, "dave")
	if _, err := s.Redeem(k3, secret); err == nil {
		t.Fatal("a spent token was redeemed a second time before any restore")
	}

	// The restore: the old bytes in a new file renamed over the bindings, so
	// the file has a new inode, as a copy back from a backup has.
	tmp := filepath.Join(dir, "bindings.restore")
	if err := os.WriteFile(tmp, older, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) {
		t.Fatal("the restored file has the inode of the one it replaced; the store's change check would be tested on size and mtime alone")
	}

	// The revoked key is bound again, the key bound since the backup is not,
	// and the spent token redeems again, with no error and no mark of it.
	wantBound(t, s, k1, "bob")
	wantBound(t, s, k2, "")
	b, err := s.Redeem(k3, secret)
	if err != nil || b.Principal != "dave" || b.Key != k3 {
		t.Fatalf("Redeem of the restored token = %+v, %v; want dave bound to the new key", b, err)
	}
	wantBound(t, s, k3, "dave")
}
