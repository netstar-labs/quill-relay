package keys

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// T1: the formats this package writes, byte for byte (docs/protocol.md, "Keys
// and enrolment"). The expected bytes were derived from that text by hand and
// with a few lines of Python, not from this code: a changed byte is a format
// change, which needs a new version.

// changed is the end of every failure here. The constants are the format, and
// they are not re-recorded: there is no flag that rewrites them, and a failure
// is never cured by pasting what the code printed in place of what it should.
const changed = "\nA changed byte is a format change, which needs a new version and a recorded decision (docs/protocol.md, docs/design/decisions.md). Do not edit the expected bytes to make this pass; fix the code."

func seq(from byte) (b [32]byte) {
	for i := range b {
		b[i] = from + byte(i)
	}
	return b
}

const (
	goldenPin    = "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"
	goldenOther  = "2122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f40"
	goldenSecret = "a0a1a2a3a4a5a6a7a8a9aaabacadaeafb0b1b2b3b4b5b6b7b8b9babbbcbdbebf"
	goldenHash   = "00e988677eecf94c0bb9233371c7c0d6f4db8ebdcdecb7c5ebaa666f17249227" // SHA-256 of the secret's 32 bytes
	goldenToken  = "qre1_AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyCgoaKjpKWmp6ipqqusra6vsLGys7S1tre4ubq7vL2-v3JlbGF5LmV4YW1wbGU6NzQ0Mw"

	goldenKeyFile = `{
  "version": 1,
  "key": "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f",
  "relay": "https://relay.example:7443",
  "pins": [
    "` + goldenPin + `"
  ]
}
`
	goldenRelayKeyFile = `{
  "version": 1,
  "key": "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
}
`
	goldenBindings = `{
  "version": 1,
  "bindings": [
    {
      "key": "` + goldenPin + `",
      "principal": "edge-07",
      "at": 1700000000,
      "by": "operator",
      "expires": 1700090000,
      "rotated_from": "` + goldenOther + `"
    },
    {
      "key": "` + goldenOther + `",
      "principal": "edge-07",
      "at": 1699990000,
      "by": "operator"
    }
  ],
  "tokens": [
    {
      "hash": "` + goldenHash + `",
      "principal": "edge-08",
      "at": 1700000000,
      "by": "operator",
      "expires": 1700003600,
      "retires": "` + goldenOther + `"
    }
  ]
}
`
	goldenEmptyBindings = `{
  "version": 1,
  "bindings": [],
  "tokens": []
}
`
)

func TestGoldenToken(t *testing.T) {
	tok := Token{Addr: "relay.example:7443", Pin: seq(1), Secret: seq(0xa0)}
	if tok.Pin.String() != goldenPin || tok.Secret.String() != goldenSecret {
		t.Fatal("the test's own inputs are not the documented ones")
	}
	if got := tok.String(); got != goldenToken {
		t.Fatalf("the token is\n%s\nwant\n%s"+changed, got, goldenToken)
	}
	if got, err := ParseToken(goldenToken); err != nil || got != tok {
		t.Fatalf("ParseToken of the golden token: %+v, %v"+changed, got, err)
	}
	if got := tok.Secret.Hash(); got != goldenHash {
		t.Fatalf("the secret's hash is %s"+changed, got)
	}
}

func TestGoldenKeyFile(t *testing.T) {
	seed := seq(0)
	f := File{Key: ed25519.NewKeyFromSeed(seed[:]), Relay: "https://relay.example:7443", Pins: []ID{seq(1)}}
	if got := string(f.encode()); got != goldenKeyFile {
		t.Fatalf("a client's key file is\n%s\nwant\n%s"+changed, got, goldenKeyFile)
	}
	if got := string(File{Key: f.Key}.encode()); got != goldenRelayKeyFile {
		t.Fatalf("a relay's key file is\n%s\nwant\n%s"+changed, got, goldenRelayKeyFile)
	}
	path := filepath.Join(t.TempDir(), "k")
	for _, golden := range []string{goldenKeyFile, goldenRelayKeyFile} {
		if err := os.WriteFile(path, []byte(golden), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err != nil || !got.Key.Equal(f.Key) || string(got.encode()) != golden {
			t.Fatalf("Load of a golden key file: %v"+changed, err)
		}
	}
}

func TestGoldenBindingsFile(t *testing.T) {
	c := newClock() // 1700000000
	dir := t.TempDir()
	path := filepath.Join(dir, "bindings")
	// Written by the code: an empty file, then the golden one entry by entry.
	s := openStore(t, dir, c)
	if _, err := s.Revoke("nobody"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != goldenEmptyBindings {
		t.Fatalf("an empty bindings file is\n%s\nwant\n%s"+changed, got, goldenEmptyBindings)
	}
	// Read by the code: the golden file loads, means what it says, and a change
	// that changes nothing writes it back byte for byte. It is written here
	// into the file that is there, as an editor might: the Store must see
	// that too, though the file is still the same file.
	if err := os.WriteFile(path, []byte(goldenBindings), 0o600); err != nil {
		t.Fatal(err)
	}
	wantBound(t, s, seq(1), "edge-07")
	wantBound(t, s, seq(0x21), "edge-07")
	bindings, tokens, err := s.List()
	other := ID(seq(0x21))
	if err != nil || len(bindings) != 2 || len(tokens) != 1 ||
		bindings[0].Expires != 1700090000 || *bindings[0].RotatedFrom != other || bindings[0].By != "operator" || bindings[1].At != 1699990000 ||
		tokens[0].Hash != goldenHash || tokens[0].Principal != "edge-08" || *tokens[0].Retires != other || tokens[0].Expires != 1700003600 {
		t.Fatalf("the golden bindings file was read as %+v %+v, %v"+changed, bindings, tokens, err)
	}
	if _, err := s.Revoke("nobody"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != goldenBindings {
		t.Fatalf("the golden bindings file was written back as\n%s"+changed, got)
	}
	// The token in it is the golden token's, and it names the key that has no
	// end (a rotation of a key already in its grace is refused): redeeming it
	// binds the redeemer as edge-08 and retires that key an hour on (the grace
	// of this store).
	_, k := newKey(t)
	if b, err := s.Redeem(k, Secret(seq(0xa0))); err != nil || b.Principal != "edge-08" || *b.RotatedFrom != other {
		t.Fatalf("redeeming the golden token: %+v, %v", b, err)
	}
	bindings, _, _ = s.List()
	at := slices.IndexFunc(bindings, func(b Binding) bool { return b.Key == other })
	if at < 0 || bindings[at].Expires != c.now().Add(time.Hour).Unix() {
		t.Fatalf("the retired key is listed as %+v", bindings)
	}
}
