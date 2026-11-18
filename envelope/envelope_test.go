package envelope

import (
	"bytes"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func unhex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var id1 = StreamID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

// The golden envelopes. The bytes were derived by hand from docs/protocol.md,
// not produced by this package, and are the worked examples there.
var golden = []struct {
	name string
	hex  string
	env  Envelope
}{
	{
		"typical",
		"0107656467652d3037000102030405060708090a0b0c0d0e0fac0280c49fd50c68656c6c6f",
		Envelope{Principal: "edge-07", StreamID: id1, StreamSeq: 300, SourceAt: 1700000000, Payload: []byte("hello")},
	},
	{
		"smallest: a negative time and an empty payload",
		"010161ffffffffffffffffffffffffffffffff0101",
		Envelope{Principal: "a", StreamID: StreamID(bytes.Repeat([]byte{0xff}, 16)), StreamSeq: 1, SourceAt: -1, Payload: []byte{}},
	},
}

// T1 (decision 4): the envelope's bytes are frozen. A changed byte fails here.
func TestGoldenEnvelope(t *testing.T) {
	for _, g := range golden {
		want := unhex(t, g.hex)
		got, err := Append(nil, &g.env)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: Append = %x, %v\nwant     %x", g.name, got, err, want)
		}
		dec, err := Decode(want)
		if err != nil || !reflect.DeepEqual(dec, g.env) {
			t.Errorf("%s: Decode = %+v, %v\nwant     %+v", g.name, dec, err, g.env)
		}
	}
}

// The principal's length is a uvarint, so a principal of 128 bytes or more has a
// length of two bytes. The expected bytes are built here from the rule in
// docs/protocol.md (127 is 7f, 128 is 8001, 200 is c801), not by Append.
func TestGoldenEnvelopeLongPrincipal(t *testing.T) {
	for _, c := range []struct {
		n      int
		prefix string
	}{{127, "7f"}, {128, "8001"}, {200, "c801"}} {
		principal := strings.Repeat("a", c.n)
		want := unhex(t, "01"+c.prefix+strings.Repeat("61", c.n)+"000102030405060708090a0b0c0d0e0f"+"2a"+"00"+"68656c6c6f")
		env := Envelope{Principal: principal, StreamID: id1, StreamSeq: 42, SourceAt: 0, Payload: []byte("hello")}
		got, err := Append(nil, &env)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%d-byte principal: Append = %x, %v\nwant %x", c.n, got, err, want)
		}
		dec, err := Decode(want)
		if err != nil || !reflect.DeepEqual(dec, env) {
			t.Errorf("%d-byte principal: Decode = %+v, %v", c.n, dec, err)
		}
	}
}

func TestAppendKeepsWhatIsAlreadyInDst(t *testing.T) {
	got, err := Append([]byte("xy"), &golden[0].env)
	if err != nil || !bytes.Equal(got, append([]byte("xy"), unhex(t, golden[0].hex)...)) {
		t.Fatalf("Append = %x, %v", got, err)
	}
}

func TestAppendRefusesWhatDecodeWouldRefuse(t *testing.T) {
	for name, e := range map[string]Envelope{
		"no principal":       {StreamSeq: 1},
		"bad principal":      {Principal: "Edge", StreamSeq: 1},
		"reserved principal": {Principal: "_x", StreamSeq: 1},
		"long principal":     {Principal: strings.Repeat("a", MaxPrincipal+1), StreamSeq: 1},
		"sequence 0":         {Principal: "a"},
		"sequence past max":  {Principal: "a", StreamSeq: MaxStreamSeq + 1},
	} {
		got, err := Append([]byte("keep"), &e)
		if !errors.Is(err, ErrInvalid) || string(got) != "keep" {
			t.Errorf("%s: Append = %q, %v", name, got, err)
		}
	}
	if _, err := Append(nil, &Envelope{Principal: "a", StreamSeq: MaxStreamSeq}); err != nil {
		t.Errorf("the largest sequence was refused: %v", err)
	}
}

func TestDecodeRefusals(t *testing.T) {
	good := unhex(t, golden[0].hex)
	header := len(good) - len("hello")
	// Every prefix shorter than the header is refused; from the header on, a
	// prefix is the same envelope with a shorter payload.
	for n := 0; n < len(good); n++ {
		_, err := Decode(good[:n])
		if n < header && !errors.Is(err, ErrInvalid) {
			t.Errorf("a %d-byte prefix: %v", n, err)
		}
		if n >= header && err != nil {
			t.Errorf("a %d-byte prefix with a whole header: %v", n, err)
		}
	}
	mutate := func(at int, to ...byte) []byte {
		b := bytes.Clone(good[:at])
		b = append(b, to...)
		return append(b, good[at+1:]...)
	}
	for name, c := range map[string]struct {
		b    []byte
		want error
	}{
		"version 0":                  {mutate(0, 0), ErrVersion},
		"version 2":                  {mutate(0, 2), ErrVersion},
		"principal length 0":         {append([]byte{1, 0}, good[9:]...), ErrInvalid},
		"principal upper case":       {mutate(2, 'E'), ErrInvalid},
		"principal length padded":    {mutate(1, 0x87, 0x00), ErrInvalid},
		"principal length past end":  {mutate(1, 0xff, 0xff, 0x03), ErrInvalid},
		"sequence 0":                 {append(bytes.Clone(good[:25]), 0, 0), ErrInvalid},
		"sequence 2^63-1":            {append(bytes.Clone(good[:25]), 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f, 0), ErrInvalid},
		"sequence padded":            {append(bytes.Clone(good[:25]), 0x81, 0x00, 0), ErrInvalid},
		"source time padded":         {append(bytes.Clone(good[:27]), 0x80, 0x00), ErrInvalid},
		"source time over 64 bits":   {append(bytes.Clone(good[:27]), bytes.Repeat([]byte{0xff}, 10)...), ErrInvalid},
		"a huge principal, in error": {append([]byte{1, 0xff, 0x7f}, make([]byte, 20000)...), ErrInvalid},
	} {
		_, err := Decode(c.b)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: Decode(%x…) = %v, want %v", name, c.b[:min(len(c.b), 40)], err, c.want)
		}
		if err != nil && len(err.Error()) > 200 {
			t.Errorf("%s: the error carries %d bytes of input", name, len(err.Error()))
		}
	}
	if e, err := Decode(append(bytes.Clone(good[:25]), 0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f, 0)); err != nil || e.StreamSeq != MaxStreamSeq {
		t.Errorf("the largest sequence: %+v, %v", e, err)
	}
}

// T2 (G9): Decode never panics on any bytes, and whatever it accepts encodes
// back to exactly those bytes, so there is one encoding per envelope.
func FuzzDecode(f *testing.F) {
	for _, g := range golden {
		f.Add(unhex(f, g.hex))
	}
	f.Add([]byte{})
	f.Add([]byte{1, 0xff, 0xff, 0xff, 0xff, 0x0f})
	f.Fuzz(func(t *testing.T, b []byte) {
		e, err := Decode(b)
		if err != nil {
			if !errors.Is(err, ErrInvalid) && !errors.Is(err, ErrVersion) {
				t.Fatalf("an untyped error: %v", err)
			}
			return
		}
		again, err := Append(nil, &e)
		if err != nil || !bytes.Equal(again, b) {
			t.Fatalf("Decode accepted %x but Append gives %x, %v", b, again, err)
		}
	})
}
