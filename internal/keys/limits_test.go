package keys

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// T1: the limits and the shape of an operator's token that docs/protocol.md
// states, pinned by the numbers it states. The tests that fill the file or a
// principal loop to the constants, so they follow whatever value the constants
// have: these do not, and a changed limit is a change of a default, which needs
// a recorded decision (docs/design/decisions.md).

// A principal can hold eight keys: with seven bound, one rotation is
// accepted, and the next, a sibling key's, is refused with ErrFull.
func TestAPrincipalHoldsEightKeys(t *testing.T) {
	if MaxKeysPerPrincipal != 8 {
		t.Errorf("MaxKeysPerPrincipal is %d; docs/protocol.md says a principal gets 429 at eight keys", MaxKeysPerPrincipal)
	}
	s := openStore(t, t.TempDir(), newClock())
	var held []ID
	for range 7 {
		_, k := newKey(t)
		if err := s.Bind(k, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
		held = append(held, k)
	}
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &held[0]); err != nil {
		t.Fatalf("a rotation with seven keys held: %v", err)
	}
	if _, err := s.Issue("edge-07", "rotation", time.Minute, &held[1]); !errors.Is(err, ErrFull) {
		t.Fatalf("a rotation with seven keys held and one waiting, which is eight: %v", err)
	}
}

// The bindings file holds 4096 bindings and tokens together: a file of 4095
// takes one more token and no more.
func TestTheFileHoldsFourThousandNinetySixEntries(t *testing.T) {
	if MaxEntries != 4096 {
		t.Errorf("MaxEntries is %d; docs/protocol.md says the file holds at most 4096 bindings and tokens together", MaxEntries)
	}
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString(`{"version":1,"bindings":[`)
	for i := range 4095 {
		if i > 0 {
			b.WriteString(",")
		}
		_, k := newKey(t)
		b.WriteString(`{"key":"` + k.String() + `","principal":"edge","at":1,"by":"op"}`)
	}
	b.WriteString(`],"tokens":[]}`)
	if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	s := openStore(t, dir, newClock())
	if _, err := s.Issue("edge-08", "op", time.Hour, nil); err != nil {
		t.Fatalf("a token in a file of 4095 entries: %v", err)
	}
	if _, err := s.Issue("edge-09", "op", time.Hour, nil); !errors.Is(err, ErrFull) {
		t.Fatalf("a token in a file of 4096 entries: %v", err)
	}
}

// An operator's token is written without `retires`, not with a null: the
// golden bindings file holds a rotation's token only, so this is the one
// place its bytes are pinned.
func TestAnOperatorTokenIsWrittenWithoutRetires(t *testing.T) {
	dir := t.TempDir()
	s := openStore(t, dir, newClock()) // 1700000000
	secret, err := s.Issue("edge-08", "operator", time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "version": 1,
  "bindings": [],
  "tokens": [
    {
      "hash": "` + secret.Hash() + `",
      "principal": "edge-08",
      "at": 1700000000,
      "by": "operator",
      "expires": 1700003600
    }
  ]
}
`
	if got, _ := os.ReadFile(filepath.Join(dir, "bindings")); string(got) != want {
		t.Fatalf("an operator's token was written as\n%s\nwant\n%s"+changed, got, want)
	}
}
