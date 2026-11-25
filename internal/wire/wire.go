// Package wire holds the encodings that cross the network or are written by the
// relay: the append request and its acknowledgement, the record frames of a read,
// the error body, and the stream checkpoint file. Each is versioned, specified in
// docs/protocol.md and frozen by golden-byte tests.
//
// Every binary format here is canonical: a decoder accepts exactly the bytes its
// encoder writes (except that DecodeCheckpoint also reads a version 1 file,
// which is never written again), so it refuses a non-minimal varint and any
// trailing byte. No decoder allocates from a count or a length it read; a
// declared size is only ever compared with the bytes that are there.
package wire

import (
	"errors"

	"github.com/netstar-labs/quill-relay/envelope"
)

// Version is the version byte of the append request, the ack and the record
// frames, and the "version" field of the error body. The checkpoint file has
// its own, CheckpointVersion.
const Version = 1

// MaxStreamSeq is the largest stream sequence.
const MaxStreamSeq = envelope.MaxStreamSeq

var (
	// ErrMalformed reports bytes that are not the format being decoded, or a value
	// that cannot be encoded.
	ErrMalformed = errors.New("wire: malformed")
	// ErrVersion reports a version this package does not know.
	ErrVersion = errors.New("wire: unknown version")
)
