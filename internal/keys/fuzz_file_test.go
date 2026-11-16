package keys

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// T2: the key file loader and the hex parsers. Load never panics on any bytes;
// a file it accepts is one JSON value with no name given twice, its key is the
// one derived from the seed the file names (read again here with encoding/json,
// not the loader's decoder), its pins are at most MaxPins keys of large order,
// and it re-encodes to a file that loads to the same value. A file that anyone
// but its owner can read is refused whatever it holds.

func FuzzLoadKeyFile(f *testing.F) {
	f.Add([]byte(goldenKeyFile))
	f.Add([]byte(goldenRelayKeyFile))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","pins":[]}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("AB", 32) + `"}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","pins":["` + goldenPin + `","` + goldenOther + `","` + goldenPin + `"]}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","pins":["` + strings.Repeat("00", 32) + `"]}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","relay":"https://r.example:1"}  {}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","key":"` + strings.Repeat("cd", 32) + `"}`))
	f.Add([]byte(`{"version":1,"key":"` + strings.Repeat("ab", 32) + `","extra":true}`))
	f.Add([]byte(`{"version":2,"key":"` + strings.Repeat("ab", 32) + `"}`))
	f.Add([]byte(`{"version":1,"key":"abcd"}`))
	f.Add([]byte(`{"version":1}`))
	f.Add([]byte(`null`))
	f.Add([]byte{})

	dir := f.TempDir()
	path := filepath.Join(dir, "key")
	f.Fuzz(func(t *testing.T, b []byte) {
		// A fresh file each time: the mode of the last run's file would outlive its content.
		os.Remove(path)
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err != nil {
			return
		}
		if !wellFormedJSON(b) {
			t.Fatalf("accepted %q, which is not one JSON value with distinct names", b)
		}
		// The seed and the relay, read by a second decoder.
		var raw struct {
			Version int
			Key     string
			Relay   string
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatalf("accepted %q, which encoding/json cannot read: %v", b, err)
		}
		seed, err := hex.DecodeString(raw.Key)
		if err != nil || len(seed) != ed25519.SeedSize || raw.Version != FileVersion {
			t.Fatalf("accepted %q whose key %q is not a 32-byte seed in hex (%v)", b, raw.Key, err)
		}
		if want := ed25519.NewKeyFromSeed(seed); !got.Key.Equal(want) || IDOf(got.Key) != ID(want.Public().(ed25519.PublicKey)) {
			t.Fatalf("accepted %q but the key is not the one derived from its seed", b)
		}
		if got.Relay != raw.Relay {
			t.Fatalf("accepted %q with relay %q, the file says %q", b, got.Relay, raw.Relay)
		}
		if len(got.Pins) > MaxPins {
			t.Fatalf("accepted %q with %d pins", b, len(got.Pins))
		}
		for _, p := range got.Pins {
			if again, err := ParseID(p.String()); err != nil || again != p || smallOrder(p) {
				t.Fatalf("accepted %q with pin %s: %v", b, p, err)
			}
		}
		// What it writes, it reads back: the same value, and the same bytes again.
		out := got.encode()
		if err := os.WriteFile(path, out, 0o600); err != nil {
			t.Fatal(err)
		}
		again, err := Load(path)
		if err != nil || !again.Key.Equal(got.Key) || again.Relay != got.Relay || !slices.Equal(again.Pins, got.Pins) {
			t.Fatalf("accepted %q, wrote %q, which loads as %+v, %v", b, out, again, err)
		}
		if !bytes.Equal(again.encode(), out) {
			t.Fatalf("the writer is not a fixpoint on %q", out)
		}
		// Readable by others, it is refused whatever it holds.
		if err := os.Chmod(path, 0o640); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("a key file that its group can read was loaded")
		}
	})
}

// A hex ID is exactly 64 digits of a key of large order, and whatever ParseID
// accepts prints as those digits, lowercased: the pin a client takes from the
// Relay-Next-Pin header and the keys in the bindings and key files are read by it.
func FuzzParseID(f *testing.F) {
	f.Add(goldenPin)
	f.Add(strings.ToUpper(goldenPin))
	f.Add(strings.Repeat("00", 32))
	f.Add("ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f")
	f.Add("ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff") // the sign bit set: still of small order
	f.Add(goldenPin + "0")
	f.Add(" " + goldenPin[1:])
	f.Add("0x" + goldenPin[2:])
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		id, err := ParseID(s)
		if err != nil {
			if id != (ID{}) {
				t.Fatalf("ParseID(%q) failed but returned %s", s, id)
			}
			return
		}
		if len(s) != 64 || !strings.EqualFold(id.String(), s) || smallOrder(id) {
			t.Fatalf("ParseID(%q) = %s", s, id)
		}
		// The text form of the JSON decoder agrees.
		var viaText ID
		if err := viaText.UnmarshalText([]byte(s)); err != nil || viaText != id {
			t.Fatalf("UnmarshalText(%q) = %s, %v", s, viaText, err)
		}
	})
}

func FuzzParseSecret(f *testing.F) {
	f.Add(goldenSecret)
	f.Add(strings.ToUpper(goldenSecret))
	f.Add(goldenSecret + "00")
	f.Add(goldenSecret[:63])
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		sec, err := ParseSecret(s)
		if err != nil {
			if sec != (Secret{}) {
				t.Fatalf("ParseSecret(%q) failed but returned %s", s, sec)
			}
			return
		}
		if len(s) != 64 || !strings.EqualFold(sec.String(), s) {
			t.Fatalf("ParseSecret(%q) = %s", s, sec)
		}
		if h := sec.Hash(); len(h) != 64 || h == sec.String() {
			t.Fatalf("the hash of %s is %q", sec, h)
		}
	})
}
