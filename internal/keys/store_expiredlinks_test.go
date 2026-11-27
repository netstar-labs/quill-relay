package keys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// An expired key is kept in the file while a later key was rotated from it, as a
// link of its chain. Binding such a key again replaces the link: it is not "already
// bound", and the key is not in the file twice (which the reader refuses).
func TestBindTakesAKeyWhoseGraceIsOver(t *testing.T) {
	s, c, _, b, cc := rotationChain(t)
	c.advance(2 * time.Hour) // A and B are past their grace and kept as links
	if err := s.Bind(b, "edge-09", "op"); err != nil {
		t.Fatalf("Bind of a key whose grace is over: %v", err)
	}
	wantBound(t, s, b, "edge-09")
	wantBound(t, s, cc, "edge-07")
	bindings, _, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range bindings {
		if x.Key == b {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the key is bound %d times in %v", n, bindings)
	}
}

// What has expired is dropped by the next change, and dropping a link can free the
// key before it, so that one change leaves no expired link that nothing needs.
func TestOneChangeLeavesNoExpiredLinkThatNothingNeeds(t *testing.T) {
	dir := t.TempDir()
	c := newClock()
	s := openStore(t, dir, c)
	_, a := newKey(t)
	if err := s.Bind(a, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	rotate := func(from ID) ID {
		t.Helper()
		secret, err := s.Issue("edge-07", "rotation", time.Minute, &from)
		if err != nil {
			t.Fatal(err)
		}
		_, to := newKey(t)
		if _, err := s.Redeem(to, secret); err != nil {
			t.Fatal(err)
		}
		return to
	}
	b := rotate(a)
	cc := rotate(b)
	c.advance(2 * time.Hour)
	if _, err := s.Revoke(cc.String()); err != nil { // A and B are links to nothing now
		t.Fatal(err)
	}
	_, other := newKey(t)
	if err := s.Bind(other, "edge-08", "op"); err != nil { // one more change
		t.Fatal(err)
	}
	file, err := os.ReadFile(filepath.Join(dir, "bindings"))
	if err != nil {
		t.Fatal(err)
	}
	for name, k := range map[string]ID{"A": a, "B": b, "C": cc} {
		if strings.Contains(string(file), k.String()) {
			t.Errorf("%s is still in the file after one change:\n%s", name, file)
		}
	}
}

// A key that is rotated again moves behind the keys that were rotated from it, so
// that a chain is not in the file's order, and Revoke must follow it to the end
// all the same: the key a thief rotated to does not keep authenticating.
func TestRevokeFollowsAChainThatIsNotInTheFilesOrder(t *testing.T) {
	s, c, a, b, cc := rotationChain(t)
	_, d := newKey(t)
	if err := s.Bind(d, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	c.advance(2 * time.Hour) // A and B are links, C and D are live
	// B enrols again, rotated from D: it is put at the end of the file, behind C,
	// which was rotated from B.
	secret, err := s.Issue("edge-07", "rotation", time.Minute, &d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redeem(b, secret); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, b, "edge-07")
	wantBound(t, s, cc, "edge-07")
	n, err := s.Revoke(d.String())
	if err != nil || n != 3 { // D, B and C (A has expired)
		t.Fatalf("Revoke(D) = %d, %v; want D, B and C", n, err)
	}
	for _, k := range []ID{a, b, cc, d} {
		wantBound(t, s, k, "")
	}
}
