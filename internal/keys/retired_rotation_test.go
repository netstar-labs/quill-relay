package keys

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A key that is already on its way out, by a rotation that retired it, may not
// start another: it would bind a successor with no end, and the retirement
// would not retire anything (decision 68).
func TestARetiringKeyCannotStartARotation(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	if err := s.Bind(k1, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Issue("edge-07", "rotation", time.Minute, &k1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redeem(k2, secret); err != nil {
		t.Fatal(err)
	}
	c.advance(30 * time.Minute) // k1 is in its grace
	wantBound(t, s, k1, "edge-07")
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &k1); !errors.Is(err, ErrRefused) {
		t.Fatalf("a key in its grace starting a rotation: %v", err)
	}
	if _, tokens, _ := s.List(); len(tokens) != 0 {
		t.Fatalf("a refused rotation left %d tokens", len(tokens))
	}
	// The key that replaced it can.
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &k2); err != nil {
		t.Fatalf("the successor starting a rotation: %v", err)
	}
	// A key that is not bound at all cannot either.
	_, stranger := newKey(t)
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &stranger); !errors.Is(err, ErrRefused) {
		t.Fatalf("an unbound key starting a rotation: %v", err)
	}
}

// A rotation secret issued before the key was retired is no use once the key
// has expired: redeeming it would bind a successor to a retired key, with no end.
func TestARotationSecretIsRefusedOnceItsKeyHasExpired(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
	_, k1 := newKey(t)
	_, k2 := newKey(t)
	if err := s.Bind(k1, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Issue("edge-07", "rotation", 3*time.Hour, &k1)
	if err != nil {
		t.Fatal(err)
	}
	retireIn(t, s, k1, time.Hour)
	c.advance(time.Hour + time.Minute) // k1 has expired, the secret has not
	if _, err := s.Redeem(k2, secret); !errors.Is(err, ErrRefused) {
		t.Fatalf("a rotation of an expired key: %v", err)
	}
	wantBound(t, s, k2, "")
	wantBound(t, s, k1, "")
}

// A rotation secret whose key is already in its grace is refused, and is not
// spent: a relay that wrote it before a key in its grace was refused a
// rotation (a secret issued by an earlier version, simulated here by retiring
// the key after the secret was issued) must not bind a successor with no end.
func TestARotationSecretOfAKeyInItsGraceIsRefused(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	s := openStore(t, dir, c) // grace: one hour
	_, k1 := newKey(t)
	_, k3 := newKey(t)
	if err := s.Bind(k1, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Issue("edge-07", "rotation", time.Hour, &k1)
	if err != nil {
		t.Fatal(err)
	}
	retireIn(t, s, k1, time.Hour)
	c.advance(30 * time.Minute) // k1 is in its grace, the secret is live
	path := filepath.Join(dir, "bindings")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Redeem(k3, secret); !errors.Is(err, ErrRefused) {
		t.Fatalf("a rotation of a key in its grace: %v", err)
	}
	wantBound(t, s, k3, "")
	bindings, tokens, _ := s.List()
	if len(bindings) != 1 || len(tokens) != 1 {
		t.Fatalf("a refused redemption left %d bindings and %d tokens; want 1 and 1", len(bindings), len(tokens))
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a refused redemption changed the file")
	}
}

// A key cannot redeem the secret of its own rotation, even after it has
// expired: it would bind itself again with no end.
func TestAKeyCannotRedeemItsOwnRotation(t *testing.T) {
	c := newClock()
	s := openStore(t, t.TempDir(), c) // grace: one hour
	_, k1 := newKey(t)
	if err := s.Bind(k1, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Issue("edge-07", "rotation", 3*time.Hour, &k1)
	if err != nil {
		t.Fatal(err)
	}
	retireIn(t, s, k1, time.Hour)
	c.advance(time.Hour + time.Minute)
	if _, err := s.Redeem(k1, secret); !errors.Is(err, ErrRefused) {
		t.Fatalf("an expired key redeeming its own rotation: %v", err)
	}
	wantBound(t, s, k1, "")
}

// retireIn sets key to expire after d, as redeeming a rotation does.
func retireIn(t *testing.T, s *Store, key ID, d time.Duration) {
	t.Helper()
	err := s.change(func(st *stored, now time.Time) error {
		for i := range st.Bindings {
			if st.Bindings[i].Key == key {
				st.Bindings[i].Expires = now.Add(d).Unix()
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
