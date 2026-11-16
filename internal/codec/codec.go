// Package codec holds what every encoding in the module shares: the canonical
// varints, a bounds-checked reader, the name rule, and fixed-size hex.
package codec

import (
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"strconv"
)

// Uvarint decodes the varint binary.AppendUvarint writes and nothing else: a
// truncated, overflowing or non-minimal encoding (0x80 0x00 for zero) returns
// n == 0. Every format here has one encoding per value, so a decoder that
// accepts some bytes can re-encode them to the same bytes.
func Uvarint(b []byte) (v uint64, n int) {
	v, n = binary.Uvarint(b)
	if n <= 0 || n != (bits.Len64(v|1)+6)/7 {
		return 0, 0
	}
	return v, n
}

// Reader consumes a buffer front to back. The first read that does not fit
// makes it fail, and every later read returns zero; the caller checks OK once.
// It never allocates and never reads past the buffer.
type Reader struct {
	b   []byte
	bad bool
}

// NewReader returns a Reader over b. The Reader aliases b.
func NewReader(b []byte) Reader { return Reader{b: b} }

// OK reports whether every read so far fitted.
func (r *Reader) OK() bool { return !r.bad }

// Len is the number of unread bytes, 0 once the Reader has failed.
func (r *Reader) Len() int { return len(r.b) }

func (r *Reader) fail() {
	r.bad = true
	r.b = nil
}

// Uvarint reads one canonical unsigned varint.
func (r *Reader) Uvarint() uint64 {
	v, n := Uvarint(r.b)
	if n == 0 {
		r.fail()
		return 0
	}
	r.b = r.b[n:]
	return v
}

// Varint reads one canonical signed (zigzag) varint, as binary.AppendVarint writes.
func (r *Reader) Varint() int64 {
	ux := r.Uvarint()
	x := int64(ux >> 1)
	if ux&1 != 0 {
		x = ^x
	}
	return x
}

// Bytes reads n bytes, aliasing the buffer. n comes from the input, so it is
// compared with what is left before anything is sliced.
func (r *Reader) Bytes(n uint64) []byte {
	if n > uint64(len(r.b)) {
		r.fail()
		return nil
	}
	p := r.b[:n:n]
	r.b = r.b[n:]
	return p
}

// MaxName is the longest name.
const MaxName = 200

// NameRule is the name rule in words, for the message that refuses a name.
func NameRule() string {
	return "1 to " + strconv.Itoa(MaxName) + " characters of [a-z0-9_-], no leading underscore"
}

// ValidName reports whether s is a legal principal, topic or consumer name:
// 1 to 200 characters of [a-z0-9_-] with no leading underscore. It is quill's
// consumer-name rule, so a name is always a safe path component and log field.
func ValidName(s string) bool {
	if len(s) == 0 || len(s) > MaxName || s[0] == '_' {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// DecodeHex fills dst from s, which must be exactly 2*len(dst) hex digits. It
// reports whether it did; on false dst is unspecified. The length is checked
// first because hex.Decode panics on a source longer than its room.
func DecodeHex(dst []byte, s string) bool {
	if len(s) != hex.EncodedLen(len(dst)) {
		return false
	}
	_, err := hex.Decode(dst, []byte(s))
	return err == nil
}
