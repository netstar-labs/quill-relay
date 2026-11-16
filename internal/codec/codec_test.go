package codec

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestUvarintAcceptsOnlyTheMinimalEncoding(t *testing.T) {
	for _, v := range []uint64{0, 1, 127, 128, 300, 1 << 32, math.MaxUint64} {
		enc := binary.AppendUvarint(nil, v)
		got, n := Uvarint(enc)
		if got != v || n != len(enc) {
			t.Errorf("Uvarint(%x) = %d, %d; want %d, %d", enc, got, n, v, len(enc))
		}
		// The same value, padded with a continuation byte, is refused.
		padded := append(bytes.Clone(enc[:len(enc)-1]), enc[len(enc)-1]|0x80, 0x00)
		if _, n := Uvarint(padded); n != 0 && len(padded) <= binary.MaxVarintLen64 {
			t.Errorf("Uvarint accepted the padded encoding %x of %d", padded, v)
		}
	}
	for name, enc := range map[string][]byte{
		"empty":     {},
		"truncated": {0x80},
		"overflow":  bytes.Repeat([]byte{0xff}, 11),
		"too big":   {0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02},
	} {
		if _, n := Uvarint(enc); n != 0 {
			t.Errorf("%s: Uvarint(%x) accepted %d bytes", name, enc, n)
		}
	}
}

func TestReaderVarintMatchesTheStandardEncoding(t *testing.T) {
	for _, v := range []int64{0, -1, 1, 1700000000, math.MinInt64, math.MaxInt64} {
		r := NewReader(binary.AppendVarint(nil, v))
		if got := r.Varint(); got != v || !r.OK() || r.Len() != 0 {
			t.Errorf("Varint of %d = %d, ok %v, left %d", v, got, r.OK(), r.Len())
		}
	}
}

func TestReaderFailsOnceAndStaysFailed(t *testing.T) {
	r := NewReader([]byte{2, 'a', 'b', 7})
	if got := r.Bytes(r.Uvarint()); string(got) != "ab" || !r.OK() {
		t.Fatalf("Bytes = %q, ok %v", got, r.OK())
	}
	if got := r.Bytes(r.Uvarint()); got != nil || r.OK() {
		t.Fatalf("a length of 7 with nothing left: Bytes = %q, ok %v", got, r.OK())
	}
	if r.Uvarint() != 0 || r.Varint() != 0 || r.Bytes(0) == nil && r.OK() || r.Len() != 0 {
		t.Fatal("a failed Reader returned something")
	}
	// A length near 2^64 must not wrap into a small slice.
	r = NewReader([]byte{1, 2, 3})
	if r.Bytes(math.MaxUint64) != nil || r.OK() {
		t.Fatal("Bytes(MaxUint64) did not fail")
	}
}

// The refusal text is the rule, with the limit from MaxName.
func TestNameRule(t *testing.T) {
	const want = "1 to 200 characters of [a-z0-9_-], no leading underscore"
	if got := NameRule(); got != want || MaxName != 200 {
		t.Errorf("NameRule() = %q with MaxName %d, want %q", got, MaxName, want)
	}
}

func TestValidName(t *testing.T) {
	for _, ok := range []string{"a", "edge-07", "0", "a_b", "x-", strings.Repeat("z", MaxName)} {
		if !ValidName(ok) {
			t.Errorf("ValidName(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "_a", "A", "a.b", "a/b", "a b", "é", "a\x00", ".relay", strings.Repeat("z", MaxName+1)} {
		if ValidName(bad) {
			t.Errorf("ValidName(%q) = true", bad)
		}
	}
}

// DecodeHex takes exactly 2*len(dst) hex digits, of either case, and nothing
// else: a longer source must not reach hex.Decode, which would panic.
func TestDecodeHex(t *testing.T) {
	for _, c := range []struct {
		name string
		n    int
		in   string
		ok   bool
		want string
	}{
		{"exact", 4, "00ff10ab", true, "\x00\xff\x10\xab"},
		{"upper case", 4, "00FF10AB", true, "\x00\xff\x10\xab"},
		{"mixed", 2, "aB09", true, "\xab\x09"},
		{"nothing for nothing", 0, "", true, ""},
		{"too short", 4, "00ff10a", false, ""},
		{"one digit short of a byte", 4, "00ff10", false, ""},
		{"too long", 4, "00ff10ab00", false, ""},
		{"far too long", 4, strings.Repeat("a", 1<<16), false, ""},
		{"empty for a byte", 1, "", false, ""},
		{"not hex", 4, "00ff10zz", false, ""},
		{"a sign", 4, "+0ff10ab", false, ""},
		{"a space", 4, "00ff 0ab", false, ""},
		{"multibyte", 4, "00ff10é", false, ""},
	} {
		dst := make([]byte, c.n)
		if got := DecodeHex(dst, c.in); got != c.ok || (c.ok && string(dst) != c.want) {
			t.Errorf("%s: DecodeHex(%d bytes, %q) = %v, %x; want %v, %x", c.name, c.n, c.in, got, dst, c.ok, c.want)
		}
	}
}
