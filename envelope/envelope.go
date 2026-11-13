// Package envelope encodes and decodes the envelope the relay wraps around every
// record it stores in a topic's quill log: the principal, the stream ID, the stream
// sequence, the source time and the payload.
//
// It is exported so that a process on the relay host can read a topic directly with
// quill.OpenReader and decode the records itself. The format carries a version byte
// and is specified in docs/protocol.md.
package envelope

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// Version is the envelope version this package writes, the first byte of every envelope.
const Version = 1

// MaxStreamSeq is the largest stream sequence: 2^63 − 2, so that the sequence
// after a stream's last possible record still fits in an int64.
const MaxStreamSeq = 1<<63 - 2

// MaxPrincipal is the longest principal, in bytes.
const MaxPrincipal = codec.MaxName

var (
	// ErrInvalid reports bytes that are not an envelope, or an Envelope that cannot be encoded.
	ErrInvalid = errors.New("envelope: invalid")
	// ErrVersion reports an envelope of a version this package does not know. The record
	// is not damaged: it was written by a newer relay.
	ErrVersion = errors.New("envelope: unknown version")
)

// StreamID identifies a stream within a principal. A direct client draws it at
// random; a shipper uses the edge log's quill ID.
type StreamID [16]byte

// Envelope is one stored record, as its producer sent it.
type Envelope struct {
	Principal string   // the authenticated identity that sent the record
	StreamID  StreamID // the stream, within the principal
	StreamSeq uint64   // the record's sequence in its stream, 1 to MaxStreamSeq
	SourceAt  int64    // the producer's time for the record, whole Unix seconds
	Payload   []byte   // the producer's bytes, opaque
}

// ValidPrincipal reports whether s can be a principal: 1 to MaxPrincipal
// characters of [a-z0-9_-], with no leading underscore.
func ValidPrincipal(s string) bool { return codec.ValidName(s) }

// Append encodes e and appends it to dst. It returns dst unchanged, with an
// error wrapping ErrInvalid, when the principal or the stream sequence is out
// of range.
func Append(dst []byte, e *Envelope) ([]byte, error) {
	if !ValidPrincipal(e.Principal) {
		return dst, fmt.Errorf("%w: principal %q", ErrInvalid, e.Principal)
	}
	if e.StreamSeq == 0 || e.StreamSeq > MaxStreamSeq {
		return dst, fmt.Errorf("%w: stream sequence %d", ErrInvalid, e.StreamSeq)
	}
	dst = append(dst, Version)
	dst = binary.AppendUvarint(dst, uint64(len(e.Principal)))
	dst = append(dst, e.Principal...)
	dst = append(dst, e.StreamID[:]...)
	dst = binary.AppendUvarint(dst, e.StreamSeq)
	dst = binary.AppendVarint(dst, e.SourceAt)
	return append(dst, e.Payload...), nil
}

// Decode decodes one envelope: the whole payload of a record in a topic's log.
// The returned Payload aliases b. An unknown version byte is ErrVersion;
// anything else that does not decode is ErrInvalid.
func Decode(b []byte) (Envelope, error) {
	if len(b) == 0 {
		return Envelope{}, fmt.Errorf("%w: empty", ErrInvalid)
	}
	if b[0] != Version {
		return Envelope{}, fmt.Errorf("%w: %d", ErrVersion, b[0])
	}
	r := codec.NewReader(b[1:])
	principal := r.Bytes(r.Uvarint())
	var e Envelope
	copy(e.StreamID[:], r.Bytes(uint64(len(e.StreamID))))
	e.StreamSeq = r.Uvarint()
	e.SourceAt = r.Varint()
	if !r.OK() {
		return Envelope{}, fmt.Errorf("%w: truncated or a bad varint", ErrInvalid)
	}
	if !codec.ValidName(string(principal)) {
		return Envelope{}, fmt.Errorf("%w: principal of %d bytes is not a legal name", ErrInvalid, len(principal))
	}
	if e.StreamSeq == 0 || e.StreamSeq > MaxStreamSeq {
		return Envelope{}, fmt.Errorf("%w: stream sequence %d", ErrInvalid, e.StreamSeq)
	}
	e.Principal = string(principal)
	e.Payload = r.Bytes(uint64(r.Len()))
	return e, nil
}
