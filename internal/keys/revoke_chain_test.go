package keys

import (
	"sync/atomic"
	"testing"
	"time"
)

// rotationChain binds A to edge-07 by hand and rotates it to B and B to C.
func rotationChain(t *testing.T) (s *Store, c *clock, a, b, cc ID) {
	t.Helper()
	c = newClock()
	s = openStore(t, t.TempDir(), c) // a grace of one hour
	_, a = newKey(t)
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
	b = rotate(a)
	cc = rotate(b)
	return s, c, a, b, cc
}

// Revoking a key revokes every key it was rotated to (userguide: someone who
// stole a key and rotated it keeps nothing). That held for the first key of a
// chain after the keys behind it were reaped, and not for a key in the middle:
// once B had expired and been reaped, C pointed at A, Revoke(B) found nothing
// bound to B, removed 0, and C kept authenticating.
func TestRevokingARetiredMiddleKeyRevokesTheKeyItWasRotatedTo(t *testing.T) {
	for name, between := range map[string]func(*Store){
		"nothing written between the expiry and the revoke": func(*Store) {},
		"another write reaps B first": func(s *Store) {
			_, other := newKey(t)
			if err := s.Bind(other, "edge-08", "op"); err != nil {
				t.Fatal(err)
			}
		},
	} {
		s, c, _, b, cc := rotationChain(t)
		c.advance(2 * time.Hour) // A and B are past their grace
		between(s)
		n, err := s.Revoke(b.String())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, ok, _ := s.Lookup(cc); ok {
			t.Fatalf("%s: Revoke(B) removed %d and C, the key B was rotated to, still authenticates", name, n)
		}
		if n == 0 {
			t.Errorf("%s: Revoke(B) reported 0 removed though it revoked C", name)
		}
	}
}

// The ways that always worked still do, after the reap.
func TestRevokingTheChainsOtherEndsAfterTheReap(t *testing.T) {
	for _, who := range []string{"A", "C", "principal"} {
		s, c, a, _, cc := rotationChain(t)
		c.advance(2 * time.Hour)
		arg := map[string]string{"A": a.String(), "C": cc.String(), "principal": "edge-07"}[who]
		if n, err := s.Revoke(arg); err != nil || n == 0 {
			t.Fatalf("Revoke(%s) removed %d: %v", who, n, err)
		}
		if _, ok, _ := s.Lookup(cc); ok {
			t.Errorf("Revoke(%s): C still authenticates", who)
		}
	}
}

// Issue promises a token lasts at least a second; it was floored to whole
// seconds, so a token issued late in a second could be dead on arrival.
func TestATokenOfOneSecondLivesAtLeastASecond(t *testing.T) {
	var clock atomic.Int64 // nanoseconds
	clock.Store(1_700_000_000*1e9 + 900_000_000)
	s, err := OpenStore(t.TempDir(), time.Hour, func() time.Time { return time.Unix(0, clock.Load()) })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	secret, err := s.Issue("edge", "op", time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock.Add(100_000_000 + 1) // 0.1 s later
	var k ID
	k[0], k[1] = 2, 9
	if _, err := s.Redeem(k, secret); err != nil {
		t.Fatalf("a token issued for 1 s, redeemed 0.1 s later: %v", err)
	}
}
