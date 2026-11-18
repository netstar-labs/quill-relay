package keys

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/atomicfile"
)

// clock is a clock a test moves.
type clock struct{ at atomic.Int64 }

func newClock() *clock {
	c := &clock{}
	c.at.Store(1_700_000_000)
	return c
}

func (c *clock) now() time.Time          { return time.Unix(c.at.Load(), 0) }
func (c *clock) advance(d time.Duration) { c.at.Add(int64(d / time.Second)) }

func openStore(t testing.TB, dir string, c *clock) *Store {
	t.Helper()
	s, err := OpenStore(dir, time.Hour, c.now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func issue(t testing.TB, s *Store, principal string, ttl time.Duration) Secret {
	t.Helper()
	secret, err := s.Issue(principal, "op", ttl, nil)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

func wantBound(t testing.TB, s *Store, key ID, principal string) {
	t.Helper()
	got, ok, err := s.Lookup(key)
	if err != nil || ok != (principal != "") || got != principal {
		t.Fatalf("Lookup(%s…) = %q, %v, %v; want %q", key.String()[:8], got, ok, err, principal)
	}
}

// T26: a token is single-use and expires, and the secret is stored nowhere.
func TestATokenIsSingleUseAndExpires(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	wantBound(t, s, k1, "")

	secret := issue(t, s, "edge-07", time.Hour)
	file, _ := os.ReadFile(filepath.Join(dir, "bindings"))
	if strings.Contains(string(file), secret.String()) || !strings.Contains(string(file), secret.Hash()) {
		t.Fatalf("the bindings file holds the secret, or not its hash:\n%s", file)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "bindings")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the bindings file has mode %v", fi.Mode())
	}
	b, err := s.Redeem(k1, secret)
	if err != nil || b.Principal != "edge-07" || b.Key != k1 || b.By != "op" || b.At != c.now().Unix() {
		t.Fatalf("Redeem = %+v, %v", b, err)
	}
	wantBound(t, s, k1, "edge-07")
	// Spent: not for another key, and not for the same one.
	for _, k := range []ID{k2, k1} {
		if _, err := s.Redeem(k, secret); !errors.Is(err, ErrRefused) {
			t.Fatalf("a spent token: %v", err)
		}
	}
	wantBound(t, s, k2, "")

	// Expired: at the second it expires, not after.
	secret = issue(t, s, "edge-08", time.Hour)
	c.advance(time.Hour - time.Second)
	later := issue(t, s, "edge-09", time.Hour) // still good when the other has gone
	c.advance(time.Second)
	if _, err := s.Redeem(k2, secret); !errors.Is(err, ErrRefused) {
		t.Fatalf("an expired token: %v", err)
	}
	if _, err := s.Redeem(k2, later); err != nil {
		t.Fatalf("a token that has not expired: %v", err)
	}
	wantBound(t, s, k2, "edge-09")
	// The expired token was dropped from the file by that change.
	if _, tokens, _ := s.List(); len(tokens) != 0 {
		t.Fatalf("tokens left: %+v", tokens)
	}
	// A secret that was never issued.
	never, _ := NewSecret()
	_, k3 := newKey(t)
	if _, err := s.Redeem(k3, never); !errors.Is(err, ErrRefused) {
		t.Fatalf("a secret never issued: %v", err)
	}
	// A key that is already bound cannot take a second principal.
	if _, err := s.Redeem(k1, issue(t, s, "admin", time.Hour)); !errors.Is(err, ErrRefused) {
		t.Fatalf("a bound key redeemed a token: %v", err)
	}
	wantBound(t, s, k1, "edge-07")
	for _, bad := range []string{"", "_x", "Edge", "a b", strings.Repeat("a", 201)} {
		if _, err := s.Issue(bad, "op", time.Hour, nil); err == nil {
			t.Errorf("a token was issued for the principal %q", bad)
		}
	}
	if _, err := s.Issue("edge", "op", 0, nil); err == nil {
		t.Error("a token that lasts no time was issued")
	}
}

// T26: every token that cannot be redeemed gets the same error, and a refusal
// writes nothing. The control: a redemption that succeeds does change the
// file, so "unchanged" is something this test can see.
func TestARefusalIsUniformAndWritesNothing(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	path := filepath.Join(dir, "bindings")
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	spent := issue(t, s, "edge-01", time.Hour)
	expiring := issue(t, s, "edge-02", time.Minute)
	good := issue(t, s, "edge-03", 24*time.Hour)
	before, _ := os.ReadFile(path)
	if _, err := s.Redeem(k1, spent); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if string(before) == string(after) {
		t.Fatal("control: a redemption did not change the file")
	}
	c.advance(time.Hour)
	never, _ := NewSecret()
	var first error
	for name, secret := range map[string]Secret{"spent": spent, "expired": expiring, "never issued": never} {
		_, err := s.Redeem(k2, secret)
		if !errors.Is(err, ErrRefused) {
			t.Fatalf("%s: %v", name, err)
		}
		if first == nil {
			first = err
		}
		if err.Error() != first.Error() {
			t.Fatalf("%s is refused with %q, another with %q", name, err, first)
		}
		if now, _ := os.ReadFile(path); string(now) != string(after) {
			t.Fatalf("%s: the refusal changed the file", name)
		}
	}
	// Control: the store was not simply refusing everything.
	if _, err := s.Redeem(k2, good); err != nil {
		t.Fatalf("control: a good token after the refusals: %v", err)
	}
}

// T26: two redemptions of one token at the same moment bind exactly one key,
// whether they come through one Store or through two processes' Stores.
func TestConcurrentRedemptionsBindExactlyOneKey(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	stores := []*Store{openStore(t, dir, c), openStore(t, dir, c), openStore(t, dir, c)}
	for round := range 20 {
		secret := issue(t, stores[round%3], "edge-07", time.Hour)
		const racers = 12
		var (
			wg   sync.WaitGroup
			won  atomic.Int32
			keys [racers]ID
		)
		for i := range racers {
			_, keys[i] = newKey(t)
			wg.Add(1)
			go func() {
				defer wg.Done()
				switch _, err := stores[i%3].Redeem(keys[i], secret); {
				case err == nil:
					won.Add(1)
				case !errors.Is(err, ErrRefused):
					t.Errorf("Redeem: %v", err)
				}
			}()
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Fatalf("round %d: %d redemptions succeeded", round, won.Load())
		}
		bound := 0
		for _, k := range keys {
			if _, ok, _ := stores[0].Lookup(k); ok {
				bound++
			}
		}
		if bound != 1 {
			t.Fatalf("round %d: %d keys bound", round, bound)
		}
	}
	if bindings, tokens, err := stores[1].List(); err != nil || len(bindings) != 20 || len(tokens) != 0 {
		t.Fatalf("at the end: %d bindings, %d tokens, %v", len(bindings), len(tokens), err)
	}
}

// T26: revocation takes effect at once, in a Store that another process's
// Store changed, with no reload.
func TestRevocationIsSeenAtOnceByEveryStore(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	relay, operator := openStore(t, dir, c), openStore(t, dir, c)
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	_, k3 := newKey(t)
	for _, k := range []ID{k1, k2} {
		if _, err := relay.Redeem(k, issue(t, operator, "edge-07", time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if err := operator.Bind(k3, "billing", "op"); err != nil {
		t.Fatal(err)
	}
	wantBound(t, relay, k3, "billing")
	pending := issue(t, operator, "edge-07", time.Hour)
	other := issue(t, operator, "billing", time.Hour)

	// One key.
	if n, err := operator.Revoke(k1.String()); err != nil || n != 1 {
		t.Fatalf("Revoke of a key = %d, %v", n, err)
	}
	wantBound(t, relay, k1, "")
	wantBound(t, relay, k2, "edge-07")
	// A principal: its keys and its unredeemed tokens.
	if n, err := operator.Revoke("edge-07"); err != nil || n != 2 {
		t.Fatalf("Revoke of a principal = %d, %v", n, err)
	}
	wantBound(t, relay, k2, "")
	wantBound(t, relay, k3, "billing")
	_, k4 := newKey(t)
	if _, err := relay.Redeem(k4, pending); !errors.Is(err, ErrRefused) {
		t.Fatalf("a revoked principal's token: %v", err)
	}
	if _, err := relay.Redeem(k4, other); err != nil {
		t.Fatalf("another principal's token: %v", err)
	}
	// Nothing to revoke is not an error; nonsense is.
	if n, err := operator.Revoke("nobody"); err != nil || n != 0 {
		t.Fatalf("Revoke of nobody = %d, %v", n, err)
	}
	if _, err := operator.Revoke("Not A Name"); err == nil {
		t.Fatal("Revoke took nonsense")
	}
	// Binding by hand: not a key twice, not a bad name.
	if err := operator.Bind(k3, "edge-09", "op"); err == nil || !strings.Contains(err.Error(), "billing") {
		t.Fatalf("a key bound twice: %v", err)
	}
	if err := operator.Bind(k1, "Edge", "op"); err == nil {
		t.Fatal("a bad principal was bound")
	}
}

// A rotation token belongs to the key that asked for it: a sibling key of the
// same principal asking for its own rotation does not cancel it, while the same
// key asking again still replaces its own.
func TestRotationTokenBelongsToTheKeyThatAskedForIt(t *testing.T) {
	s := openStore(t, t.TempDir(), newClock())
	_, a := newKey(t)
	_, b := newKey(t)
	_, nextA := newKey(t)
	_, nextB := newKey(t)
	for _, k := range []ID{a, b} {
		if err := s.Bind(k, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.Issue("edge-07", "rotation", time.Minute, &a)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Issue("edge-07", "rotation", time.Minute, &a)
	if err != nil {
		t.Fatal(err)
	}
	secretB, err := s.Issue("edge-07", "rotation", time.Minute, &b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redeem(nextA, first); !errors.Is(err, ErrRefused) {
		t.Fatalf("the secret the same key replaced still redeems: %v", err)
	}
	if _, err := s.Redeem(nextA, again); err != nil {
		t.Fatalf("a sibling's rotation cancelled this key's: %v", err)
	}
	if _, err := s.Redeem(nextB, secretB); err != nil {
		t.Fatalf("a rotation was cancelled: %v", err)
	}
}

// Rotation cannot take a principal past MaxKeysPerPrincipal, retired keys and
// the rotations still waiting to be redeemed included: with one fewer than the
// bound held, only one key at a time can be on its way to a successor, and
// redeeming every secret handed out leaves the principal within the bound.
func TestPendingRotationsCountAgainstTheBound(t *testing.T) {
	s := openStore(t, t.TempDir(), newClock())
	var held []ID
	for range MaxKeysPerPrincipal - 1 {
		_, k := newKey(t)
		if err := s.Bind(k, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
		held = append(held, k)
	}
	var secrets []Secret
	for i := range held {
		secret, err := s.Issue("edge-07", "rotation", time.Minute, &held[i])
		switch {
		case i == 0 && err != nil:
			t.Fatalf("the first rotation: %v", err)
		case i > 0 && !errors.Is(err, ErrFull):
			t.Fatalf("rotation %d with %d keys held and one waiting: %v", i, len(held), err)
		case err == nil:
			secrets = append(secrets, secret)
		}
	}
	// The key that asks again replaces its own token and takes no second place.
	again, err := s.Issue("edge-07", "rotation", time.Minute, &held[0])
	if err != nil {
		t.Fatalf("the same key asking again: %v", err)
	}
	secrets = append(secrets[1:], again)
	for _, secret := range secrets {
		_, k := newKey(t)
		if _, err := s.Redeem(k, secret); err != nil {
			t.Fatal(err)
		}
	}
	if bindings, _, _ := s.List(); len(bindings) > MaxKeysPerPrincipal {
		t.Fatalf("%d keys for one principal, bound %d", len(bindings), MaxKeysPerPrincipal)
	}
}

// T26: a rotation binds the new key and retires the old one after the grace
// period, to the second.
func TestRotationRetiresTheOldKeyAfterTheGrace(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
	_, old := newKey(t)
	_, next := newKey(t)
	_, other := newKey(t)
	if err := s.Bind(old, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	if err := s.Bind(other, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	first, err := s.Issue("edge-07", "rotation", time.Minute, &old)
	if err != nil {
		t.Fatal(err)
	}
	// A second rotation replaces the first's token.
	second, err := s.Issue("edge-07", "rotation", time.Minute, &old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redeem(next, first); !errors.Is(err, ErrRefused) {
		t.Fatalf("a replaced rotation token: %v", err)
	}
	wantBound(t, s, next, "")
	if _, err := s.Redeem(next, second); err != nil {
		t.Fatal(err)
	}
	for _, k := range []ID{old, next, other} {
		wantBound(t, s, k, "edge-07")
	}
	c.advance(time.Hour - time.Second)
	wantBound(t, s, old, "edge-07")
	c.advance(time.Second)
	wantBound(t, s, old, "")
	// Still in the file, which nothing has written since, and no longer listed.
	if bindings, _, _ := s.List(); len(bindings) != 2 || bindings[0].Key == old || bindings[1].Key == old {
		t.Fatalf("the expired key is listed: %+v", bindings)
	}
	if file, _ := os.ReadFile(s.path); !strings.Contains(string(file), old.String()) {
		t.Fatal("the test's premise is wrong: the expired key has left the file")
	}
	wantBound(t, s, next, "edge-07")
	wantBound(t, s, other, "edge-07") // a key the rotation did not name is untouched
	// The retired key leaves the file with the next change, and can then enrol afresh.
	if _, err := s.Redeem(old, issue(t, s, "edge-08", time.Hour)); err != nil {
		t.Fatalf("a retired key enrolling again: %v", err)
	}
	wantBound(t, s, old, "edge-08")

	// Revoking a key kills the rotation it asked for.
	rot, _ := s.Issue("edge-07", "rotation", time.Minute, &next)
	if n, err := s.Revoke(next.String()); err != nil || n != 2 {
		t.Fatalf("Revoke = %d, %v", n, err)
	}
	_, k := newKey(t)
	if _, err := s.Redeem(k, rot); !errors.Is(err, ErrRefused) {
		t.Fatalf("the rotation of a revoked key: %v", err)
	}
}

// A principal's name may be 64 characters of [a-f0-9], and Revoke takes 64 hex digits for a
// key, so such a principal could be issued tokens and never revoked by name. Issue and Bind
// refuse it; a principal that is already in a store under such a name is left alone, and
// still rotates.
func TestAPrincipalNamedLikeAKeyIsRefused(t *testing.T) {
	s := openStore(t, t.TempDir(), newClock())
	_, k := newKey(t)
	like := strings.Repeat("ab", 32)
	if _, err := s.Issue(like, "op", time.Hour, nil); err == nil || !strings.Contains(err.Error(), "64 hex digits") {
		t.Errorf("Issue(%s) = %v", like, err)
	}
	if err := s.Bind(k, like, "op"); err == nil || !strings.Contains(err.Error(), "64 hex digits") {
		t.Errorf("Bind(%s) = %v", like, err)
	}
	if b, tok, _ := s.List(); len(b)+len(tok) != 0 {
		t.Errorf("a refused name left %v %v", b, tok)
	}
	// All zeros is 64 hex digits too, but not a key ParseID accepts, so Revoke reads it as a name.
	zeros := strings.Repeat("0", 64)
	issue(t, s, zeros, time.Hour)
	if n, err := s.Revoke(zeros); err != nil || n != 1 {
		t.Errorf("Revoke(%s) = %d, %v", zeros, n, err)
	}
	// A store from before: the principal is there, and its holder can still rotate.
	err := s.change(func(d *stored, now time.Time) error {
		d.Bindings = append(d.Bindings, Binding{Key: k, Principal: like, At: now.Unix(), By: "old"})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Issue(like, "rotation", time.Minute, &k); err != nil {
		t.Errorf("a rotation of the principal that is already bound: %v", err)
	}
}

// Revoking a key revokes what its holder made of it. A thief who rotates a
// stolen key, and rotates again, holds nothing once the stolen key is
// revoked: even when that key itself has long expired out of the file.
func TestRevokingAKeyRevokesTheKeysItWasRotatedTo(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
	_, stolen := newKey(t)
	_, bystander := newKey(t)
	for _, k := range []ID{stolen, bystander} {
		if err := s.Bind(k, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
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
	second := rotate(stolen)
	c.advance(2 * time.Hour) // the stolen key has expired
	third := rotate(second)
	pending, _ := s.Issue("edge-07", "rotation", time.Minute, &third)
	wantBound(t, s, stolen, "")
	if bindings, _, _ := s.List(); len(bindings) != 3 {
		t.Fatalf("%d keys in the file, want the bystander's and the thief's two", len(bindings))
	}
	// The two keys and the token; the stolen key itself was already gone.
	if n, err := s.Revoke(stolen.String()); err != nil || n != 3 {
		t.Fatalf("Revoke of the stolen key = %d, %v", n, err)
	}
	wantBound(t, s, second, "")
	wantBound(t, s, third, "")
	wantBound(t, s, bystander, "edge-07")
	_, k := newKey(t)
	if _, err := s.Redeem(k, pending); !errors.Is(err, ErrRefused) {
		t.Fatalf("the thief's pending rotation: %v", err)
	}
}

// The chain from a stolen key to what a thief made of it must survive the
// pruning of a key in the middle: A is rotated to B, B to C, and both A and B
// expire out of the file before A is revoked.
func TestRevokingAKeyReachesTheKeysBeyondAPrunedMiddleKey(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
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
	c.advance(2 * time.Hour) // A has expired
	third := rotate(b)       // and this write prunes it
	c.advance(2 * time.Hour) // B has expired
	_, other := newKey(t)
	if err := s.Bind(other, "edge-08", "op"); err != nil { // and this write prunes it
		t.Fatal(err)
	}
	if bindings, _, _ := s.List(); len(bindings) != 2 {
		t.Fatalf("%d keys in the file, want the thief's last and the bystander's", len(bindings))
	}
	wantBound(t, s, third, "edge-07")
	if n, err := s.Revoke(a.String()); err != nil || n != 1 {
		t.Fatalf("Revoke of the stolen key = %d, %v; want the one key beyond the pruned two", n, err)
	}
	wantBound(t, s, third, "")
	wantBound(t, s, other, "edge-08")
}

func TestTheStateDirectoryMustBelongToTheCaller(t *testing.T) {
	dir := t.TempDir()
	if err := ownedBy(dir, os.Geteuid()); err != nil {
		t.Fatalf("our own directory: %v", err)
	}
	if err := ownedBy(dir, os.Geteuid()+1); err == nil || !strings.Contains(err.Error(), "run this as that user") {
		t.Fatalf("another user's directory: %v", err)
	}
	if err := ownedBy(filepath.Join(dir, "none"), os.Geteuid()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a missing directory: %v", err)
	}
}

// G9: the file is bounded, and so is what one principal can add by rotating.
func TestTheBindingsAreBounded(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c)
	_, first := newKey(t)
	if err := s.Bind(first, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	retiring := first
	for i := 1; i < MaxKeysPerPrincipal; i++ {
		secret, err := s.Issue("edge-07", "rotation", time.Minute, &retiring)
		if err != nil {
			t.Fatalf("rotation %d: %v", i, err)
		}
		_, k := newKey(t)
		if _, err := s.Redeem(k, secret); err != nil {
			t.Fatal(err)
		}
		retiring = k
	}
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &retiring); !errors.Is(err, ErrFull) {
		t.Fatalf("a rotation with %d keys held: %v", MaxKeysPerPrincipal, err)
	}
	// When the retired keys have expired there is room again.
	c.advance(time.Hour)
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &retiring); err != nil {
		t.Fatalf("a rotation after the grace: %v", err)
	}
	if bindings, _, _ := s.List(); len(bindings) != 1 {
		t.Fatalf("%d keys left for the principal", len(bindings))
	}
}

func TestTheFileIsFullAtMaxEntries(t *testing.T) {
	if testing.Short() {
		t.Skip("writes the bindings file a few thousand times")
	}
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c)
	// Filled by hand: a file of MaxEntries − 1 bindings.
	var b strings.Builder
	b.WriteString(`{"version":1,"bindings":[`)
	for i := range MaxEntries - 1 {
		_, k := newKey(t)
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"key":"` + k.String() + `","principal":"edge","at":1,"by":"op"}`)
	}
	b.WriteString(`],"tokens":[]}`)
	if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	last := issue(t, s, "edge", time.Hour) // the last entry
	if _, err := s.Issue("edge", "op", time.Hour, nil); !errors.Is(err, ErrFull) {
		t.Fatalf("a token in a full file: %v", err)
	}
	_, k := newKey(t)
	if err := s.Bind(k, "edge", "op"); !errors.Is(err, ErrFull) {
		t.Fatalf("a binding in a full file: %v", err)
	}
	// A token that exists can always be redeemed.
	if _, err := s.Redeem(k, last); err != nil {
		t.Fatalf("the last token: %v", err)
	}
}

// A bindings file that cannot be used is an error for every key, never a
// reason to treat the file as empty: with ErrUnavailable, so that the relay
// answers "try again" and not "you are nobody".
func TestABindingsFileThatCannotBeUsedIsNeverAnEmptyOne(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	path := filepath.Join(dir, "bindings")
	s := openStore(t, dir, c)
	_, k := newKey(t)
	if err := s.Bind(k, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(path)
	twice := strings.Replace(string(good), `"bindings": [`, `"bindings": [{"key":"`+k.String()+`","principal":"admin","at":1,"by":"x"},`, 1)
	for name, content := range map[string]string{
		"not JSON":          "bindings",
		"another version":   strings.Replace(string(good), `"version": 1`, `"version": 2`, 1),
		"no version":        "{}",
		"no version, kept":  strings.Replace(string(good), "  \"version\": 1,\n", "", 1),
		"an unknown field":  strings.Replace(string(good), `"version": 1`, `"version": 1, "admin": true`, 1),
		"a key bound twice": twice,
		"a bad principal":   strings.Replace(string(good), "edge-07", "Edge 07", 1),
		"truncated":         string(good[:len(good)/2]),
	} {
		// Replaced as a writer would: a new file, renamed over the old.
		if err := atomicfile.WriteFile(path, []byte(content), ""); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := s.Lookup(k); ok || !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: Lookup = %v, %v", name, ok, err)
		}
		if _, err := s.Issue("edge-08", "op", time.Hour, nil); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: Issue = %v", name, err)
		}
		if after, _ := os.ReadFile(path); string(after) != content {
			t.Errorf("%s: the file was rewritten", name)
		}
		if _, err := OpenStore(dir, 0, nil); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: OpenStore = %v", name, err)
		}
	}
	// Put right, it is used again with no reopening.
	if err := atomicfile.WriteFile(path, good, ""); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, k, "edge-07")
	// Removed altogether, it cannot be read either: the file was there, so its
	// absence is a fault and not a fresh start (A1-13).
	os.Remove(path)
	if _, ok, err := s.Lookup(k); ok || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("removed: Lookup = %v, %v", ok, err)
	}
	if _, err := s.Issue("edge-08", "op", time.Hour, nil); !errors.Is(err, ErrUnavailable) {
		t.Errorf("removed: Issue = %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("removed: the file was written back: %v", err)
	}
	// Put back, it is used again with no reopening.
	if err := atomicfile.WriteFile(path, good, ""); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, k, "edge-07")
}

// A store that has never seen a bindings file starts empty: there is nothing
// bound and nothing wrong. Only a file that was there and is gone is a fault.
func TestAStoreThatNeverSawAFileIsEmpty(t *testing.T) {
	dir := t.TempDir()
	s := openStore(t, dir, newClock())
	_, k := newKey(t)
	for range 2 {
		wantBound(t, s, k, "")
	}
	if b, p, err := s.List(); err != nil || len(b) != 0 || len(p) != 0 {
		t.Fatalf("List = %v, %v, %v", b, p, err)
	}
	if err := s.Bind(k, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, k, "edge-07")
}

// The cap on the bindings file is 4 MiB: it is refused for its size, as a file
// that cannot be used, and never taken for an empty one.
func TestABindingsFileOverFourMiBIsUnavailable(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	path := filepath.Join(dir, "bindings")
	s := openStore(t, dir, c)
	_, k := newKey(t)
	const limit = 4 << 20
	for _, tc := range []struct {
		size     int
		tooLarge bool
	}{{limit, false}, {limit + 1, true}} {
		if err := atomicfile.WriteFile(path, bytes.Repeat([]byte(" "), tc.size), ""); err != nil {
			t.Fatal(err)
		}
		_, ok, err := s.Lookup(k)
		if ok || !errors.Is(err, ErrUnavailable) {
			t.Fatalf("a bindings file of %d bytes: Lookup = %v, %v", tc.size, ok, err)
		}
		if got := strings.HasSuffix(err.Error(), ": too large"); got != tc.tooLarge {
			t.Errorf("a bindings file of %d bytes: error %q", tc.size, err)
		}
	}
}

// who issued a token, or bound a key by hand, is for the record, and bounded: a
// by of any length would let a few operator calls fill the file past what the
// reader accepts.
func TestTheByOfATokenOrABindingIsBounded(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c)
	_, k := newKey(t)
	for _, by := range []string{strings.Repeat("x", 201), "a\nb", "a\x00b", "\xff"} {
		if _, err := s.Issue("p", by, time.Hour, nil); err == nil {
			t.Errorf("Issue with by %q: no error", by)
		}
		if err := s.Bind(k, "p", by); err == nil {
			t.Errorf("Bind with by %q: no error", by)
		}
	}
	if _, tokens, err := s.List(); err != nil || len(tokens) != 0 {
		t.Fatalf("after the refusals: %d tokens, %v", len(tokens), err)
	}
	for _, by := range []string{strings.Repeat("x", 200), "uid 1000", "Émile.O'Neil", "root"} {
		if _, err := s.Issue("p", by, time.Hour, nil); err != nil {
			t.Errorf("Issue with by %q: %v", by, err)
		}
	}
	if err := s.Bind(k, "p", strings.Repeat("x", 200)); err != nil {
		t.Errorf("Bind with a by of 200 bytes: %v", err)
	}
}

// A change that would leave a file the reader refuses is not made: the file
// stays as it was, and the store can still be used, to revoke among the rest.
func TestAChangeThatWouldOverflowTheFileIsRefusedAndWritesNothing(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	path := filepath.Join(dir, "bindings")
	// A file an earlier version could have written: one token whose by brings it to
	// 100 bytes under the limit.
	seed := stored{Version: FileVersion, Bindings: []Binding{}, Tokens: []Pending{{
		Hash: strings.Repeat("0", 64), Principal: "old", At: c.now().Unix(), Expires: c.now().Add(time.Hour).Unix(),
	}}}
	base, err := json.MarshalIndent(&seed, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	seed.Tokens[0].By = strings.Repeat("x", 4<<20-100-len(base)-1)
	out, err := json.MarshalIndent(&seed, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, '\n')
	if len(out) != 4<<20-100 {
		t.Fatalf("seed is %d bytes", len(out))
	}
	if err := atomicfile.WriteFile(path, out, ""); err != nil {
		t.Fatal(err)
	}
	s := openStore(t, dir, c)
	if _, err := s.Issue("new", "op", time.Hour, nil); err == nil {
		t.Fatal("Issue that overflows the file: no error")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, out) {
		t.Fatalf("the file changed: %d bytes, %v", len(got), err)
	}
	if _, tokens, err := s.List(); err != nil || len(tokens) != 1 {
		t.Fatalf("List after the refusal: %d tokens, %v", len(tokens), err)
	}
	if n, err := s.Revoke("old"); err != nil || n != 1 {
		t.Fatalf("Revoke after the refusal: %d, %v", n, err)
	}
	if _, err := s.Issue("new", "op", time.Hour, nil); err != nil {
		t.Fatalf("Issue once there is room: %v", err)
	}
}
