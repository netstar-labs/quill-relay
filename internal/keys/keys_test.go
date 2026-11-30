package keys

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// lockFile takes the lock file beside path and waits for it, as a holder that
// is not the code under test.
func lockFile(path string) (*os.File, error) {
	return lockFileWithin(context.Background(), path)
}

// Lookup returns the principal a key is bound to, if it is bound and has not
// expired: Find without the rest of the binding.
func (s *Store) Lookup(key ID) (principal string, ok bool, err error) {
	b, ok, err := s.Find(key)
	return b.Principal, ok, err
}

func newKey(t testing.TB) (ed25519.PrivateKey, ID) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv, IDOf(priv)
}

// A key of small order identifies nobody: a signature under it can be made
// without a private key. The check is a list of encodings; this test derives
// the eight torsion points of the curve again with big integers and requires
// every encoding of each, with either sign bit and in the non-canonical form
// y + p where that fits, to be refused. A missing or mistyped entry fails.
var (
	edP = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))
	edD = func() *big.Int { // −121665/121666 mod p
		d := new(big.Int).Mul(big.NewInt(-121665), new(big.Int).ModInverse(big.NewInt(121666), edP))
		return d.Mod(d, edP)
	}()
	// edL is the order of the prime-order subgroup: [L]P is P's torsion part.
	edL, _ = new(big.Int).SetString("7237005577332262213973186563042994240857116359379907606001950938285454250989", 10)
)

type edPoint struct{ x, y *big.Int }

func edMod(v *big.Int) *big.Int { return v.Mod(v, edP) }

func edAdd(a, b edPoint) edPoint {
	t := edMod(new(big.Int).Mul(edD, edMod(new(big.Int).Mul(new(big.Int).Mul(a.x, b.x), new(big.Int).Mul(a.y, b.y)))))
	nx := edMod(new(big.Int).Add(new(big.Int).Mul(a.x, b.y), new(big.Int).Mul(a.y, b.x)))
	ny := edMod(new(big.Int).Add(new(big.Int).Mul(a.y, b.y), new(big.Int).Mul(a.x, b.x)))
	dx := new(big.Int).ModInverse(edMod(new(big.Int).Add(big.NewInt(1), t)), edP)
	dy := new(big.Int).ModInverse(edMod(new(big.Int).Sub(big.NewInt(1), t)), edP)
	return edPoint{edMod(nx.Mul(nx, dx)), edMod(ny.Mul(ny, dy))}
}

func edMul(p edPoint, k *big.Int) edPoint {
	r := edPoint{big.NewInt(0), big.NewInt(1)}
	for i := k.BitLen() - 1; i >= 0; i-- {
		r = edAdd(r, r)
		if k.Bit(i) == 1 {
			r = edAdd(r, p)
		}
	}
	return r
}

// edPointAt returns a curve point with that y, if there is one.
func edPointAt(y int64) (edPoint, bool) {
	yy := big.NewInt(y)
	y2 := new(big.Int).Mul(yy, yy)
	num := edMod(new(big.Int).Sub(y2, big.NewInt(1)))
	den := edMod(new(big.Int).Add(new(big.Int).Mul(edD, y2), big.NewInt(1)))
	x := new(big.Int).ModSqrt(edMod(num.Mul(num, new(big.Int).ModInverse(den, edP))), edP)
	return edPoint{x, yy}, x != nil
}

func edEncode(p edPoint, sign, plusP bool) (id ID, ok bool) {
	y := new(big.Int).Set(p.y)
	if plusP {
		if y.Add(y, edP); y.BitLen() > 255 {
			return ID{}, false
		}
	}
	be := y.FillBytes(make([]byte, 32))
	for i := range be {
		id[31-i] = be[i]
	}
	if sign {
		id[31] |= 0x80
	}
	return id, true
}

func TestKeysOfSmallOrderAreRefused(t *testing.T) {
	torsion := map[string]edPoint{}
	for y := int64(2); y < 400 && len(torsion) < 8; y++ {
		p, ok := edPointAt(y)
		if !ok {
			continue
		}
		q := edMul(p, edL)
		if eight := edMul(q, big.NewInt(8)); eight.x.Sign() != 0 || eight.y.Cmp(big.NewInt(1)) != 0 {
			t.Fatal("[L]P has order above 8: the model of the curve is wrong")
		}
		torsion[q.x.String()+","+q.y.String()] = q
	}
	if len(torsion) != 8 {
		t.Fatalf("found %d torsion points, want 8", len(torsion))
	}
	checked := 0
	for _, p := range torsion {
		for _, sign := range []bool{false, true} {
			for _, plusP := range []bool{false, true} {
				id, ok := edEncode(p, sign, plusP)
				if !ok {
					continue
				}
				checked++
				if !smallOrder(id) {
					t.Errorf("the small-order key %s is not on the list", id)
				}
				if _, err := ParseID(id.String()); !errors.Is(err, ErrBadKey) {
					t.Errorf("ParseID(%s) = %v", id, err)
				}
				// In a certificate, whoever holds it.
				forged := certWith(t, ed25519.PublicKey(id[:]))
				if _, err := PeerKey([][]byte{forged}); !errors.Is(err, ErrBadKey) {
					t.Errorf("PeerKey accepted the small-order key %s: %v", id, err)
				}
				leaf, _ := x509.ParseCertificate(forged)
				if _, err := State(&tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}}); !errors.Is(err, ErrBadKey) {
					t.Errorf("State accepted the small-order key %s: %v", id, err)
				}
			}
		}
	}
	if checked < 16+4 {
		t.Fatalf("only %d encodings checked", checked)
	}
	if len(smallOrderY) != 7 {
		t.Fatalf("the list has %d entries", len(smallOrderY))
	}
	// An ordinary key is not refused.
	_, id := newKey(t)
	if got, err := ParseID(id.String()); err != nil || got != id {
		t.Fatalf("ParseID of an ordinary key: %v", err)
	}
}

// certWith returns a certificate that carries pub, signed by some other key.
func certWith(t testing.TB, pub any) []byte {
	t.Helper()
	signer, _ := newKey(t)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, signer)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestIDsAreSixtyFourHexDigits(t *testing.T) {
	_, id := newKey(t)
	for _, bad := range []string{"", "00", id.String()[:63], id.String() + "0", id.String() + "00", id.String() + id.String(), "zz" + id.String()[2:], " " + id.String()[1:]} {
		if _, err := ParseID(bad); !errors.Is(err, ErrBadKey) {
			t.Errorf("ParseID(%q) = %v", bad, err)
		}
	}
	if got, err := ParseID(strings.ToUpper(id.String())); err != nil || got != id {
		t.Errorf("upper-case hex: %v", err)
	}
}

// The peer check judges shape only: one certificate, an Ed25519 key. It
// accepts any two different keys, so it cannot be a membership test.
func TestThePeerCheckJudgesShapeOnly(t *testing.T) {
	priv, id := newKey(t)
	cert, err := Certificate(priv)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := PeerKey(cert.Certificate); err != nil || got != id {
		t.Fatalf("PeerKey = %v, %v", got, err)
	}
	if got, err := State(&tls.ConnectionState{PeerCertificates: []*x509.Certificate{cert.Leaf}}); err != nil || got != id {
		t.Fatalf("State = %v, %v", got, err)
	}
	other, _ := newKey(t)
	otherCert, _ := Certificate(other)
	if WellFormed(cert.Certificate, nil) != nil || WellFormed(otherCert.Certificate, nil) != nil {
		t.Fatal("WellFormed refused a well-formed certificate")
	}
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][][]byte{
		"no certificate":    nil,
		"two certificates":  {cert.Certificate[0], otherCert.Certificate[0]},
		"not a certificate": {[]byte("certificate")},
		"an ECDSA key":      {certWith(t, &ec.PublicKey)},
	} {
		if err := WellFormed(raw, nil); !errors.Is(err, ErrBadKey) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, cs := range map[string]*tls.ConnectionState{
		"no state":         nil,
		"no certificate":   {},
		"two certificates": {PeerCertificates: []*x509.Certificate{cert.Leaf, otherCert.Leaf}},
	} {
		if _, err := State(cs); !errors.Is(err, ErrBadKey) {
			t.Errorf("State with %s: %v", name, err)
		}
	}
	if _, err := Certificate(priv[:10]); !errors.Is(err, ErrBadKey) {
		t.Errorf("a short private key: %v", err)
	}
}

// T26: a key file is made once and never again. A missing file and a file
// others can read are errors; neither is a reason to make a key.
func TestAKeyFileIsNeverMadeByAccident(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.key")
	if _, err := Load(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load of a missing file = %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("Load of a missing file left %v", entries)
	}
	_, pin := newKey(t)
	made, err := Create(path, "https://relay.example:7443", []ID{pin})
	if err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the key file has mode %v", fi.Mode())
	}
	got, err := Load(path)
	if err != nil || !got.Key.Equal(made.Key) || got.Relay != made.Relay || len(got.Pins) != 1 || got.Pins[0] != pin {
		t.Fatalf("Load = %+v, %v", got, err)
	}
	// Never overwritten.
	if _, err := Create(path, "", nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("Create over a key file = %v", err)
	}
	if again, _ := Load(path); !again.Key.Equal(made.Key) {
		t.Fatal("Create replaced the key")
	}
	// Readable by others: refused, at every bit.
	for _, mode := range []os.FileMode{0o640, 0o604, 0o660, 0o606, 0o610, 0o601} {
		os.Chmod(path, mode)
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "chmod 600") {
			t.Errorf("mode %v: %v", mode, err)
		}
	}
	os.Chmod(path, 0o600)
	// A directory is not a key file.
	if _, err := Load(dir); err == nil {
		t.Error("a directory was read as a key file")
	}
	seed := strings.Repeat("ab", 32)
	for name, content := range map[string]string{
		"not JSON":             "key",
		"another version":      `{"version":2,"key":"` + seed + `"}`,
		"no version":           `{"key":"` + seed + `"}`,
		"a short key":          `{"version":1,"key":"abab"}`,
		"a long key":           `{"version":1,"key":"` + seed + `ab"}`,
		"no key":               `{"version":1,"key":""}`,
		"an unknown field":     `{"version":1,"key":"` + seed + `","principal":"admin"}`,
		"a field twice":        `{"version":1,"key":"` + seed + `","key":"` + seed + `"}`,
		"bytes after":          `{"version":1,"key":"` + seed + `"} {}`,
		"three pins":           `{"version":1,"key":"` + seed + `","pins":["` + pin.String() + `","` + pin.String() + `","` + pin.String() + `"]}`,
		"a pin that is no key": `{"version":1,"key":"` + seed + `","pins":["` + strings.Repeat("00", 32) + `"]}`,
	} {
		os.WriteFile(path, []byte(content), 0o600)
		if _, err := Load(path); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// The cap on a key file is 4 MiB: a file of exactly that size is read (and then
// refused as no key file), one byte more is refused for its size.
func TestAKeyFileIsReadUpToFourMiBAndNoFurther(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.key")
	const limit = 4 << 20
	for _, size := range []int{limit, limit + 1} {
		if err := os.WriteFile(path, bytes.Repeat([]byte(" "), size), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Load(path)
		tooLarge := err != nil && strings.Contains(err.Error(), "is larger than 4194304 bytes")
		if tooLarge != (size > limit) {
			t.Errorf("a key file of %d bytes: Load = %v", size, err)
		}
		if err == nil {
			t.Errorf("a key file of %d blank bytes loaded", size)
		}
	}
}

func TestUpdateChangesAKeyFileInOneStep(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.key")
	made, err := Create(path, "https://relay.example:1", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, a := newKey(t)
	_, b := newKey(t)
	if err := Update(path, func(f *File) (bool, error) { f.Pins = []ID{a, b}; return true, nil }); err != nil {
		t.Fatal(err)
	}
	got, _ := Load(path)
	if !got.Key.Equal(made.Key) || len(got.Pins) != 2 || got.Pins[1] != b || got.Relay != made.Relay {
		t.Fatalf("after Update: %+v", got)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the key file has mode %v", fi.Mode())
	}
	before, _ := os.ReadFile(path)
	stop := errors.New("stop")
	for name, fn := range map[string]func(*File) (bool, error){
		"no change":     func(f *File) (bool, error) { f.Pins = nil; return false, nil },
		"an error":      func(f *File) (bool, error) { f.Pins = nil; return true, stop },
		"too many pins": func(f *File) (bool, error) { f.Pins = []ID{a, b, a}; return true, nil },
	} {
		err := Update(path, fn)
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Errorf("%s: the file changed (%v)", name, err)
		}
	}
	if err := Update(filepath.Join(t.TempDir(), "none.key"), func(*File) (bool, error) { return true, nil }); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Update of a missing file = %v", err)
	}
	// Nothing but the key file and its lock is left behind.
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 2 {
		t.Errorf("left behind: %v", entries)
	}
}

// A key file that is a symlink, as one placed by a deployment tool is, is changed where it
// really is: the link stays a link, the file it points to takes the change, and a program
// that reads the real path sees the new key. A link that leads nowhere is an error.
func TestUpdateChangesTheFileASymlinkPointsTo(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.key")
	if _, err := Create(target, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	_, pin := newKey(t)
	if err := Update(link, func(f *File) (bool, error) { f.Pins = []ID{pin}; return true, nil }); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v, %v", fi, err)
	}
	got, err := Load(target)
	if err != nil || len(got.Pins) != 1 || got.Pins[0] != pin {
		t.Errorf("the target after Update: %+v, %v", got, err)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o600 {
		t.Errorf("the target has mode %v", fi.Mode())
	}

	change := func(*File) (bool, error) { return true, nil }
	dangling := filepath.Join(dir, "dangling.key")
	os.Symlink(filepath.Join(dir, "nowhere.key"), dangling)
	if err := Update(dangling, change); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Update of a dangling link = %v", err)
	}
	loopA, loopB := filepath.Join(dir, "a.key"), filepath.Join(dir, "b.key")
	os.Symlink(loopB, loopA)
	os.Symlink(loopA, loopB)
	if err := Update(loopA, change); err == nil {
		t.Error("Update of a link loop succeeded")
	}
	for _, l := range []string{dangling, loopA, loopB} {
		if fi, err := os.Lstat(l); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s was replaced by %v, %v", l, fi, err)
		}
	}
}

// A lock that is held does not hold UpdateContext past its context, and a lock
// that is free is taken even by a context that is done.
func TestUpdateContextStopsWaitingForTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.key")
	if _, err := Create(path, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	_, a := newKey(t)
	set := func(f *File) (bool, error) { f.Pins = []ID{a}; return true, nil }
	held, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := UpdateContext(ctx, path, set); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("under a held lock: %v", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("waited %v for a lock with a 50ms deadline", d)
	}
	if got, _ := Load(path); len(got.Pins) != 0 {
		t.Fatalf("the file changed without the lock: %v", got.Pins)
	}
	held.Close()
	done, stop := context.WithCancel(context.Background())
	stop()
	if err := UpdateContext(done, path, set); err != nil {
		t.Fatalf("a free lock, a done context: %v", err)
	}
	if got, _ := Load(path); len(got.Pins) != 1 {
		t.Fatalf("after the update: %v", got.Pins)
	}
}

func TestTokensRoundTripAndRefuseEverythingElse(t *testing.T) {
	_, pin := newKey(t)
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	for _, addr := range []string{"relay.example:7443", "10.0.0.7:1", "[2001:db8::1]:443"} {
		tok := Token{Addr: addr, Pin: pin, Secret: secret}
		got, err := ParseToken(tok.String())
		if err != nil || got != tok {
			t.Fatalf("ParseToken(%q) = %+v, %v", tok.String(), got, err)
		}
		if strings.ContainsAny(tok.String(), " +/=\n") {
			t.Fatalf("the token %q is not safe to paste", tok.String())
		}
	}
	good := Token{Addr: "relay.example:7443", Pin: pin, Secret: secret}.String()
	var small ID
	small[0] = 1
	for name, s := range map[string]string{
		"empty":               "",
		"no prefix":           good[5:],
		"another version":     "qre2_" + good[5:],
		"not base64":          "qre1_!!!!",
		"padded":              good + "=",
		"a line break inside": good[:20] + "\n" + good[20:],
		"a line break after":  good + "\r\n",
		"too short":           good[:40],
		"no address":          Token{Pin: pin, Secret: secret}.String(),
		"no port":             Token{Addr: "relay.example", Pin: pin, Secret: secret}.String(),
		"no host":             Token{Addr: ":7443", Pin: pin, Secret: secret}.String(),
		"a small-order pin":   Token{Addr: "relay.example:7443", Pin: small, Secret: secret}.String(),
		"too long":            Token{Addr: strings.Repeat("a", 2000) + ":1", Pin: pin, Secret: secret}.String(),
	} {
		if _, err := ParseToken(s); !errors.Is(err, ErrToken) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for addr, want := range map[string]bool{
		"relay.example:7443": true, "10.0.0.7:1": true, "[2001:db8::1]:443": true, "Relay-1.example:65535": true, "localhost:8443": true,
		"relay.example": false, ":7443": false, "relay.example:": false, "relay.example:0": false, "relay.example:65536": false,
		"relay.example:1/x": false, "relay.example:07443": false, "relay.example:https": false, "relay.example:-1": false,
		"user@relay.example:1": false, "relay.example/x:1": false, "relay example:1": false, "relay.example:1:2": false,
		"[2001:db8::1%eth0]:443": false, "[not an address]:1": false, "": false, "a:1?b": false, "a#b:1": false,
		// The characters between Z and a in ASCII, and the ends of the letters' ranges.
		"a_b:1": false, "a\\b:1": false, "a^b:1": false, "a`b:1": false, "a[b:1": false, "a]b:1": false, "a@b:1": false, "a{b:1": false, "a/b:1": false, "a:b:1": false,
		"A.Z-az09:1": true,
		// The longest address is 300 bytes.
		strings.Repeat("a", 296) + ":443": true, strings.Repeat("a", 297) + ":443": false,
	} {
		if ValidAddr(addr) != want {
			t.Errorf("ValidAddr(%q) = %v", addr, !want)
		}
	}
	if got, err := ParseSecret(secret.String()); err != nil || got != secret {
		t.Errorf("ParseSecret = %v", err)
	}
	for _, bad := range []string{"", "abcd", secret.String() + "00", "zz" + secret.String()[2:]} {
		if _, err := ParseSecret(bad); err == nil {
			t.Errorf("ParseSecret(%q) succeeded", bad)
		}
	}
	if len(secret.Hash()) != 64 || secret.Hash() == secret.String() {
		t.Error("the hash of a secret is not a hash")
	}
}

// A token whose prefix names a version other than 1 is refused with the
// version, as a key file of another version is; anything else that is not a
// token gets the plain refusal. Only the digits are ever echoed.
func TestTokenOfAnotherVersion(t *testing.T) {
	_, pin := newKey(t)
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	good := Token{Addr: "relay.example:7443", Pin: pin, Secret: secret}.String()
	body := good[len(tokenPrefix):]
	plain := ErrToken.Error()
	for _, c := range []struct{ in, want string }{
		{"qre2_" + body, plain + ": version 2, want 1"},
		{"qre2_", plain + ": version 2, want 1"},
		{"qre2_!!!!", plain + ": version 2, want 1"},
		{"qre10_" + body, plain + ": version 10, want 1"},
		{"qre9999_x", plain + ": version 9999, want 1"},
		{"qre0_x", plain},
		{"qre2", plain},
		{"qre_x", plain},
		{"qre01_" + body, plain},
		{"qre12345_x", plain},
		{"qre2x_x", plain},
		{"QRE2_x", plain},
		{"qre2_" + strings.Repeat("a", 1100), plain},
		{"qre1_!!!!", plain},
		{"garbage", plain},
	} {
		_, err := ParseToken(c.in)
		if !errors.Is(err, ErrToken) {
			t.Errorf("ParseToken(%.12q): %v, want ErrToken", c.in, err)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("ParseToken(%.12q): %q, want %q", c.in, err.Error(), c.want)
		}
	}
}

// T2: the token decoder never panics, and what it accepts encodes back to
// the same string, with an address that is a URL host as it stands.
func FuzzParseToken(f *testing.F) {
	var tok Token
	tok.Pin[0], tok.Addr = 9, "relay.example:7443"
	f.Add(tok.String())
	for _, addr := range []string{"[::1]:80", "[0]:1", "[1.2.3.4]:80", "[relay.example]:443"} {
		tok.Addr = addr
		f.Add(tok.String())
	}
	f.Add("qre1_")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		got, err := ParseToken(s)
		if err != nil {
			return
		}
		if got.String() != s {
			t.Fatalf("%q decoded and encoded is %q", s, got.String())
		}
		if !ValidAddr(got.Addr) || smallOrder(got.Pin) {
			t.Fatalf("%q was accepted with %+v", s, got)
		}
		// Enrol dials "https://"+Addr, so the address must be a URL host as it stands.
		if err := addrIsOneHost(got.Addr); err != nil {
			t.Fatalf("%q was accepted with the address %q, which cannot be dialled: %v", s, got.Addr, err)
		}
	})
}
