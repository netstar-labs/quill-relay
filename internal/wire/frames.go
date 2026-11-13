package wire

import (
	"encoding/binary"
	"fmt"
	"iter"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// The record frames of a read (docs/protocol.md, "Record frames"):
//
//	response = version(1) | uvarint(count) | frame*count
//	frame    = uvarint(seq) | varint(at) | uvarint(len) | envelope
//
// seq and at are the central log's. The envelope is carried as stored; this
// package does not look inside it.

// Frame is one record of a read.
type Frame struct {
	Seq      uint64 // central sequence
	At       int64  // central time, whole Unix seconds
	Envelope []byte // the stored envelope; aliases the response body
}

// Frames is a decoded, fully validated read response.
type Frames struct {
	Count int

	frames []byte
}

// AppendFramesHeader appends the fixed part of a read response; count calls of
// AppendFrame follow it, with ascending sequences.
func AppendFramesHeader(dst []byte, count int) []byte {
	return binary.AppendUvarint(append(dst, Version), uint64(count))
}

// AppendFrame appends one frame of a read response.
func AppendFrame(dst []byte, seq uint64, at int64, env []byte) []byte {
	dst = binary.AppendUvarint(dst, seq)
	dst = binary.AppendVarint(dst, at)
	dst = binary.AppendUvarint(dst, uint64(len(env)))
	return append(dst, env...)
}

// DecodeFrames validates a whole read response: exactly count frames, sequences
// from 1 and strictly ascending. It allocates nothing; All walks b again.
func DecodeFrames(b []byte) (Frames, error) {
	if len(b) == 0 {
		return Frames{}, fmt.Errorf("%w: empty read response", ErrMalformed)
	}
	if b[0] != Version {
		return Frames{}, fmt.Errorf("%w: read response version %d", ErrVersion, b[0])
	}
	r := codec.NewReader(b[1:])
	count := r.Uvarint()
	f := Frames{frames: r.Bytes(uint64(r.Len()))}
	body := codec.NewReader(f.frames)
	var n, last uint64
	for ; n < count && body.Len() > 0; n++ {
		seq := body.Uvarint()
		body.Varint()
		body.Bytes(body.Uvarint())
		if seq <= last {
			return Frames{}, fmt.Errorf("%w: read response sequences are not ascending from 1", ErrMalformed)
		}
		last = seq
	}
	if !r.OK() || !body.OK() || n != count || body.Len() != 0 {
		return Frames{}, fmt.Errorf("%w: read response does not hold exactly %d frames", ErrMalformed, count)
	}
	f.Count = int(count)
	return f, nil
}

// All yields each frame in order.
func (f *Frames) All() iter.Seq[Frame] {
	return func(yield func(Frame) bool) {
		r := codec.NewReader(f.frames)
		for r.Len() > 0 {
			fr := Frame{Seq: r.Uvarint(), At: r.Varint()}
			fr.Envelope = r.Bytes(r.Uvarint())
			if !yield(fr) {
				return
			}
		}
	}
}
