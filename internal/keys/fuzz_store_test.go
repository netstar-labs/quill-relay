package keys

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// T2 (G6, decision 27): the bindings store agrees with a plain model after every
// step of any sequence of Issue, Redeem, Bind, Revoke, a clock that moves and a
// restart. The model is two lists and the rules of the store's own documentation
// and of the protocol: a secret is redeemed once, and only before it expires; a
// key that is bound and has not run out is never bound again; a rotation retires
// a key that is bound with no end, which stays valid for the grace and then
// stops, and a principal holds at most MaxKeysPerPrincipal keys counting the
// rotations waiting; revoking a key takes the keys rotated from it with it,
// whether or not it is still bound, and revoking a principal takes its keys and
// tokens. The model never prunes what has expired (the store does, at its next
// change, except a key another was rotated from): what it prunes is never seen,
// and the model sees through it. After each step Find of every test key, List,
// Status and Ended answer as the model does, and after a restart (the file read
// again by a new Store) the same.

type modelToken struct {
	secret    Secret
	principal string
	expires   int64
	retires   *ID
}

type storeModel struct {
	grace    int64
	bindings []Binding
	tokens   []modelToken
}

func (m *storeModel) live(b Binding, now int64) bool { return b.Expires == 0 || now < b.Expires }

func (m *storeModel) bound(key ID, now int64) bool {
	return slices.ContainsFunc(m.bindings, func(b Binding) bool { return b.Key == key && m.live(b, now) })
}

func (m *storeModel) noEnd(key ID) bool {
	return slices.ContainsFunc(m.bindings, func(b Binding) bool { return b.Key == key && b.Expires == 0 })
}

func (m *storeModel) liveTokens(now int64) (out []modelToken) {
	for _, t := range m.tokens {
		if now < t.expires {
			out = append(out, t)
		}
	}
	return out
}

func (m *storeModel) count(now int64) (n int) {
	for _, b := range m.bindings {
		if m.live(b, now) {
			n++
		}
	}
	return n + len(m.liveTokens(now))
}

// outcome is what an operation answered: nil, or the sentinel it must be, or
// errOther for a refusal that has no sentinel.
var errOther = errors.New("some other error")

func (m *storeModel) issue(principal string, ttl int64, retires *ID, secret Secret, now int64) error {
	if retires != nil {
		if !m.noEnd(*retires) {
			return ErrRefused
		}
		m.tokens = slices.DeleteFunc(m.tokens, func(t modelToken) bool {
			return t.retires != nil && t.principal == principal && *t.retires == *retires
		})
		held := 0
		for _, b := range m.bindings {
			if b.Principal == principal && m.live(b, now) {
				held++
			}
		}
		for _, t := range m.tokens {
			if t.retires != nil && t.principal == principal && now < t.expires {
				held++
			}
		}
		if held >= MaxKeysPerPrincipal {
			return ErrFull
		}
	}
	m.tokens = append(m.tokens, modelToken{secret: secret, principal: principal, expires: now + ttl, retires: retires})
	return nil
}

func (m *storeModel) redeem(key ID, secret Secret, now int64) (Binding, error) {
	at := slices.IndexFunc(m.tokens, func(t modelToken) bool { return t.secret == secret && now < t.expires })
	if at < 0 || m.bound(key, now) {
		return Binding{}, ErrRefused
	}
	t := m.tokens[at]
	if t.retires != nil && (key == *t.retires || !m.noEnd(*t.retires)) {
		return Binding{}, ErrRefused
	}
	m.bindings = slices.DeleteFunc(m.bindings, func(b Binding) bool { return b.Key == key })
	m.tokens = slices.Delete(m.tokens, at, at+1)
	if t.retires != nil {
		for i := range m.bindings {
			if m.bindings[i].Key == *t.retires {
				m.bindings[i].Expires = now + m.grace
			}
		}
	}
	b := Binding{Key: key, Principal: t.principal, At: now, By: "fuzz", RotatedFrom: t.retires}
	m.bindings = append(m.bindings, b)
	return b, nil
}

func (m *storeModel) bind(key ID, principal string, now int64) error {
	if m.bound(key, now) {
		return errOther
	}
	m.bindings = slices.DeleteFunc(m.bindings, func(b Binding) bool { return b.Key == key })
	m.bindings = append(m.bindings, Binding{Key: key, Principal: principal, At: now, By: "fuzz"})
	return nil
}

// revokeKey takes key and every key rotated from it, directly or not, and the
// rotations waiting for any of them; it returns what it took that was live.
func (m *storeModel) revokeKey(key ID, now int64) int {
	before := m.count(now)
	gone := map[ID]bool{key: true}
	for grew := true; grew; {
		grew = false
		for _, b := range m.bindings {
			if b.RotatedFrom != nil && gone[*b.RotatedFrom] && !gone[b.Key] {
				gone[b.Key], grew = true, true
			}
		}
	}
	m.bindings = slices.DeleteFunc(m.bindings, func(b Binding) bool { return gone[b.Key] })
	m.tokens = slices.DeleteFunc(m.tokens, func(t modelToken) bool { return t.retires != nil && gone[*t.retires] })
	return before - m.count(now)
}

func (m *storeModel) revokePrincipal(who string, now int64) int {
	before := m.count(now)
	m.bindings = slices.DeleteFunc(m.bindings, func(b Binding) bool { return b.Principal == who })
	m.tokens = slices.DeleteFunc(m.tokens, func(t modelToken) bool { return t.principal == who })
	return before - m.count(now)
}

func sameOutcome(got, want error) bool {
	switch want {
	case nil:
		return got == nil
	case errOther:
		return got != nil && !errors.Is(got, ErrRefused) && !errors.Is(got, ErrFull)
	}
	return errors.Is(got, want)
}

func FuzzStoreOps(f *testing.F) {
	// A step is five bytes: operation, principal, key, and two parameters. The operations are
	// issue (ttl-1 seconds, 1 for a rotation of the key), redeem (the index of an issued
	// secret), bind, revoke (an odd second parameter names the key, else the principal),
	// the clock moving (by the first parameter) and a restart. The principal is 0 for a and 1
	// for b.
	const issue, redeem, bind, revoke, tick, restart = 0, 1, 2, 3, 4, 6
	step := func(op, who, key, a, b byte) []byte { return []byte{op, who, key, a, b} }
	join := func(steps ...[]byte) []byte { return slices.Concat(steps...) }
	// A token is redeemed once: again by its own key and by another, and it is gone from the list.
	f.Add(join(step(issue, 0, 0, 10, 0), step(redeem, 0, 0, 0, 0), step(redeem, 0, 0, 0, 0), step(redeem, 0, 1, 0, 0), step(restart, 0, 0, 0, 0), step(redeem, 0, 1, 0, 0)))
	// A key that is bound is not bound again by a second token, before or after a restart.
	f.Add(join(step(issue, 0, 0, 50, 0), step(issue, 1, 0, 50, 0), step(redeem, 0, 0, 0, 0), step(restart, 0, 0, 0, 0), step(redeem, 0, 0, 1, 0), step(bind, 1, 0, 0, 0)))
	// A token is refused from the second it expires, not before; so is a key at the end of its grace.
	f.Add(join(step(issue, 0, 0, 9, 0), step(tick, 0, 0, 9, 0), step(redeem, 0, 0, 0, 0), step(tick, 0, 0, 1, 0), step(redeem, 0, 0, 0, 0)))
	// A rotation: a key bound by hand, a rotation token, the new key redeems it, the old key is
	// retired for the grace and then ends; a retired key starts no rotation; revoking the old key,
	// even after it ended, takes the new one with it.
	f.Add(join(step(bind, 0, 0, 0, 0), step(issue, 0, 0, 50, 1), step(redeem, 0, 1, 0, 0), step(issue, 0, 0, 50, 1), step(tick, 0, 0, 29, 0), step(tick, 0, 0, 1, 0), step(revoke, 0, 0, 0, 1)))
	f.Add(join(step(bind, 0, 0, 0, 0), step(issue, 0, 0, 50, 1), step(redeem, 0, 1, 0, 0), step(revoke, 0, 0, 0, 1), step(revoke, 0, 0, 0, 1)))
	// A key's rotation token is replaced by another for the same key.
	f.Add(join(step(bind, 0, 0, 0, 0), step(issue, 0, 0, 50, 1), step(issue, 0, 0, 50, 1), step(redeem, 0, 1, 0, 0), step(redeem, 0, 1, 1, 0)))
	// A principal holds at most MaxKeysPerPrincipal keys, rotations still waiting counted: five
	// keys bound, rotations for three of them wait, and one for a fourth is refused.
	f.Add(join(step(bind, 0, 0, 0, 0), step(bind, 0, 1, 0, 0), step(bind, 0, 2, 0, 0), step(bind, 0, 3, 0, 0), step(bind, 0, 4, 0, 0),
		step(issue, 0, 0, 50, 1), step(issue, 0, 1, 50, 1), step(issue, 0, 2, 50, 1), step(issue, 0, 3, 50, 1), step(issue, 0, 0, 50, 1)))
	// A principal goes with its keys and its tokens, and another's stays.
	f.Add(join(step(bind, 1, 3, 0, 0), step(issue, 1, 0, 50, 0), step(issue, 0, 0, 50, 0), step(revoke, 1, 0, 0, 0), step(redeem, 0, 1, 1, 0), step(redeem, 0, 2, 0, 0)))
	// An unissued secret and an expired one.
	f.Add(join(step(issue, 0, 0, 1, 0), step(tick, 0, 0, 5, 0), step(redeem, 0, 0, 0, 0), step(redeem, 0, 0, 200, 0)))

	var keys [6]ID
	for i := range keys {
		priv := ed25519.NewKeyFromSeed(slices.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
		keys[i] = IDOf(priv)
	}
	dir := f.TempDir()
	path := filepath.Join(dir, "bindings")

	f.Fuzz(func(t *testing.T, script []byte) {
		if len(script) > 5*40 {
			script = script[:5*40]
		}
		os.Remove(path)
		var clock int64 = 1000
		now := func() time.Time { return time.Unix(clock, 0) }
		const grace = 30
		open := func() *Store {
			s, err := OpenStore(dir, grace*time.Second, now)
			if err != nil {
				t.Fatalf("OpenStore: %v", err)
			}
			return s
		}
		s := open()
		defer func() { s.Close() }()
		m := &storeModel{grace: grace}
		var issued []Secret

		for pc := 0; len(script)-pc >= 5; pc += 5 {
			op, who := script[pc]%8, string('a'+script[pc+1]%2)
			key, a, b := keys[script[pc+2]%6], script[pc+3], script[pc+4]
			where := fmt.Sprintf("step %d (op %d, %s, key %d, %d, %d, clock +%d)", pc/5, op, who, script[pc+2]%6, a, b, clock-1000)
			switch op {
			case 0: // issue a token, or a rotation of a key
				var retires *ID
				if b%2 == 1 {
					retires = &key
				}
				ttl := 1 + int64(a%60)
				secret, err := s.Issue(who, "fuzz", time.Duration(ttl)*time.Second, retires)
				want := m.issue(who, ttl, retires, secret, clock)
				if !sameOutcome(err, want) {
					t.Fatalf("%s: Issue = %v, want %v", where, err, want)
				}
				if err == nil {
					issued = append(issued, secret)
				}
			case 1: // redeem an issued secret, or one never issued
				secret, err := NewSecret()
				if err != nil {
					t.Fatal(err)
				}
				if int(a) < len(issued) {
					secret = issued[a]
				}
				got, err := s.Redeem(key, secret)
				want, werr := m.redeem(key, secret, clock)
				if !sameOutcome(err, werr) || (err == nil && (got.Key != want.Key || got.Principal != want.Principal || got.At != want.At || got.By != "fuzz" || !equalID(got.RotatedFrom, want.RotatedFrom))) {
					t.Fatalf("%s: Redeem = %+v, %v; want %+v, %v", where, got, err, want, werr)
				}
			case 2: // bind by hand
				err := s.Bind(key, who, "fuzz")
				if want := m.bind(key, who, clock); !sameOutcome(err, want) {
					t.Fatalf("%s: Bind = %v, want %v", where, err, want)
				}
			case 3: // revoke a principal, or a key
				var removed int
				var err error
				if b%2 == 0 {
					removed, err = s.Revoke(who)
					if want := m.revokePrincipal(who, clock); err != nil || removed != want {
						t.Fatalf("%s: Revoke(%s) = %d, %v; want %d", where, who, removed, err, want)
					}
				} else {
					removed, err = s.Revoke(key.String())
					if want := m.revokeKey(key, clock); err != nil || removed != want {
						t.Fatalf("%s: Revoke(key) = %d, %v; want %d", where, removed, err, want)
					}
				}
			case 4, 5: // time passes
				clock += int64(a%50) + int64(op-4)*int64(b%50)
			case 6, 7: // a restart: the file is read again by a new store
				s.Close()
				s = open()
			}

			// What a request would find, and what the operator would list.
			for i, k := range keys {
				var want Binding
				var wantOK bool
				for _, mb := range m.bindings {
					if mb.Key == k && m.live(mb, clock) {
						want, wantOK = mb, true
					}
				}
				got, ok, err := s.Find(k)
				if err != nil || ok != wantOK || got.Principal != want.Principal || got.Expires != want.Expires || got.At != want.At || !equalID(got.RotatedFrom, want.RotatedFrom) {
					t.Fatalf("%s: Find(key %d) = %+v, %v, %v; want %+v, %v", where, i, got, ok, err, want, wantOK)
				}
				// A key that has ended and that the file still holds is the former client's.
				ended := slices.ContainsFunc(m.bindings, func(mb Binding) bool { return mb.Key == k && !m.live(mb, clock) })
				if principal, ok := s.Ended(k); ok && !ended {
					t.Fatalf("%s: Ended(key %d) = %q, but the model has no ended binding", where, i, principal)
				}
			}
			bs, ts, err := s.List()
			if err != nil {
				t.Fatalf("%s: List: %v", where, err)
			}
			var wantB int
			for _, mb := range m.bindings {
				if m.live(mb, clock) {
					wantB++
				}
			}
			if len(bs) != wantB || len(ts) != len(m.liveTokens(clock)) {
				t.Fatalf("%s: List holds %d keys and %d tokens, model %d and %d", where, len(bs), len(ts), wantB, len(m.liveTokens(clock)))
			}
			if _, bound, pending, err := s.Status(); err != nil || bound != wantB || pending != len(ts) {
				t.Fatalf("%s: Status = %d keys, %d tokens, %v", where, bound, pending, err)
			}
			// A token that is listed is one a secret of ours hashes to.
			for _, tk := range ts {
				if !slices.ContainsFunc(issued, func(sec Secret) bool { return sec.Hash() == tk.Hash }) {
					t.Fatalf("%s: a listed token matches no secret that was issued", where)
				}
			}
		}
	})
}

func equalID(a, b *ID) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
