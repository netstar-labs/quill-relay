package keys

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// T2: the bindings file decoder (what OpenStore reads: decode, then check).
// Whatever the bytes are, OpenStore never panics; a file it cannot use is
// ErrUnavailable and no Store, never an empty one; and a file it accepts means
// what it says (every key a key of large order, every name a name, every token
// hash 64 bytes, no key twice), is one JSON value with no name given twice, and
// is a fixpoint of the store's own writer: a change that changes nothing writes
// a file that decodes to an equal value, and writes the same bytes again.

// wellFormedJSON reports whether b is exactly one JSON value, with no name given
// twice in any object and nothing after it: the decoder's own claim, derived
// again from jsontext, which shares no code with the struct decode.
func wellFormedJSON(b []byte) bool {
	d := jsontext.NewDecoder(bytes.NewReader(b))
	if _, err := d.ReadValue(); err != nil {
		return false
	}
	_, err := d.ReadToken()
	return errors.Is(err, io.EOF)
}

// nonNil gives an empty list for a nil one, the form the store writes.
func nonNil(d stored) stored {
	if d.Bindings == nil {
		d.Bindings = []Binding{}
	}
	if d.Tokens == nil {
		d.Tokens = []Pending{}
	}
	return d
}

func FuzzOpenStore(f *testing.F) {
	f.Add([]byte(goldenBindings))
	f.Add([]byte(goldenEmptyBindings))
	f.Add([]byte(`{"version":1,"bindings":null,"tokens":null}`))
	f.Add([]byte(`{"version":1}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"bindings":[],"tokens":[]}`))
	f.Add([]byte(`{"version":2,"bindings":[],"tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[],"tokens":[],"extra":1}`))
	f.Add([]byte(`{"version":1,"version":1,"bindings":[],"tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[],"tokens":[]} {}`))
	f.Add([]byte(`{"Version":1,"Bindings":[],"Tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[{"key":"` + goldenPin + `","principal":"a","at":1,"by":"x"},{"key":"` + goldenPin + `","principal":"b","at":1,"by":"x"}],"tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[{"key":"` + goldenPin + `","principal":"_a","at":1,"by":"x"}],"tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[{"key":"0000000000000000000000000000000000000000000000000000000000000000","principal":"a","at":1,"by":"x"}],"tokens":[]}`))
	f.Add([]byte(`{"version":1,"bindings":[],"tokens":[{"hash":"short","principal":"a","at":1,"by":"x","expires":2}]}`))
	f.Add([]byte(`{"version":1,"bindings":[{"key":"` + goldenPin + `","principal":"a","at":1,"by":"x","expires":-5}],"tokens":[]}`))
	f.Add([]byte{})
	f.Add([]byte("\x00"))

	dir := f.TempDir()
	path := filepath.Join(dir, "bindings")
	f.Fuzz(func(t *testing.T, b []byte) {
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		// A clock at Unix second 1: only a binding or token whose expiry is 1 or less is
		// pruned by a change, so a file without one must come back whole.
		clock := func() time.Time { return time.Unix(1, 0) }
		s, err := OpenStore(dir, time.Hour, clock)
		if err != nil {
			if s != nil || !errors.Is(err, ErrUnavailable) {
				t.Fatalf("a refused file gave store %v, error %v", s, err)
			}
			return
		}
		defer s.Close()
		if !wellFormedJSON(b) {
			t.Fatalf("accepted %q, which is not one JSON value with distinct names", b)
		}
		d := s.snap.Load().data
		if d.Version != FileVersion {
			t.Fatalf("accepted %q with version %d", b, d.Version)
		}
		prunes := false
		keysSeen := map[ID]bool{}
		for _, bd := range d.Bindings {
			if keysSeen[bd.Key] || smallOrder(bd.Key) || !codec.ValidName(bd.Principal) {
				t.Fatalf("accepted %q with binding %+v", b, bd)
			}
			keysSeen[bd.Key] = true
			if p, ok, err := s.Lookup(bd.Key); err != nil || (bd.Expires == 0 || bd.Expires > 1) && (!ok || p != bd.Principal) {
				t.Fatalf("accepted %q but Lookup(%s) = %q, %v, %v", b, bd.Key, p, ok, err)
			}
			prunes = prunes || bd.Expires != 0 && bd.Expires <= 1
		}
		for _, tk := range d.Tokens {
			if !codec.ValidName(tk.Principal) || len(tk.Hash) != 64 {
				t.Fatalf("accepted %q with token %+v", b, tk)
			}
			prunes = prunes || tk.Expires != 0 && tk.Expires <= 1
		}
		noop := func(*stored, time.Time) error { return nil }
		if err := s.change(noop); err != nil {
			t.Fatalf("accepted %q but a change that changes nothing failed: %v", b, err)
		}
		got := s.snap.Load().data
		if !prunes && !reflect.DeepEqual(got, nonNil(d)) {
			t.Fatalf("accepted %+v, written back and read as %+v", d, got)
		}
		first, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.change(noop); err != nil {
			t.Fatal(err)
		}
		if second, _ := os.ReadFile(path); !bytes.Equal(first, second) {
			t.Fatalf("the store's writer is not a fixpoint:\n%s\nthen\n%s", first, second)
		}
	})
}
