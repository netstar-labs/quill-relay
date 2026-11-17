package wire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
)

// The stream checkpoint file, one per topic (docs/protocol.md, "Checkpoint file"):
//
//	file   = "QRCK" | version(1) | log_id(16) | uvarint(central_seq) | varint(incomplete_at)
//	         | uvarint(streams) | stream*streams | crc32c(4, big-endian, of all before it)
//	stream = uvarint(len) | principal | stream_id(16) | uvarint(hwm) | uvarint(last_central)
//	         | varint(last_seen) | uvarint(gaps_total) | uvarint(gaps) | (uvarint(from) | uvarint(to))*gaps
//	         | uvarint(resets) | varint(last_reset_at) | varint(last_used)
//
// Streams are in ascending (principal, stream_id) order, each once. Version 1,
// which this package still reads, has no last_used: a stream's last use is then
// its last_seen.

// CheckpointVersion is the checkpoint file version this package writes. Version 1
// is also read.
const CheckpointVersion = 2

// checkpointV1 is the version before last_used was added.
const checkpointV1 = 1

// MaxGaps is how many of a stream's most recent gaps a checkpoint keeps; the
// total is kept as a count.
const MaxGaps = 16

const checkpointMagic = "QRCK"

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// Gap is a run of stream sequences the relay never received.
type Gap struct {
	From uint64 `json:"from"` // inclusive
	To   uint64 `json:"to"`   // inclusive
}

// Stream is one stream's state in a checkpoint.
type Stream struct {
	Principal   string
	ID          envelope.StreamID
	HWM         uint64 // the highest stream sequence stored; lower only after a reset
	LastCentral uint64 // the central sequence of the stream's last stored record
	LastSeen    int64  // the central time of that record, Unix seconds
	LastUsed    int64  // when a request last named the stream, even one that stored nothing, Unix seconds
	GapsTotal   uint64 // every gap ever recorded for the stream
	Gaps        []Gap  // the most recent, oldest first, at most MaxGaps
	Resets      uint64 // how many times the stream's sequence fell in the log: a reset, or a forgotten stream's records stored again
	LastResetAt int64  // when it last fell, Unix seconds; 0 if never
}

// Checkpoint is the stream table of one topic as of CentralSeq. It is a lower
// bound: the relay folds the log from CentralSeq+1 over it.
type Checkpoint struct {
	LogID        [16]byte // the topic log's quill ID; a checkpoint for another log is not used
	CentralSeq   uint64   // every record up to here is reflected in Streams
	IncompleteAt int64    // when a rebuild last met a retention gap, Unix seconds; 0 if never
	Streams      []Stream // ascending by (Principal, ID)
}

func (s *Stream) valid(centralSeq uint64) bool {
	if !codec.ValidName(s.Principal) || s.HWM > MaxStreamSeq || s.LastCentral == 0 || s.LastCentral > centralSeq {
		return false
	}
	if len(s.Gaps) > MaxGaps || s.GapsTotal < uint64(len(s.Gaps)) {
		return false
	}
	for _, g := range s.Gaps {
		if g.From == 0 || g.From > g.To || g.To > MaxStreamSeq {
			return false
		}
	}
	return true
}

// after reports whether s sorts strictly after the stream (principal, id).
func (s *Stream) after(principal string, id *envelope.StreamID) bool {
	if s.Principal != principal {
		return s.Principal > principal
	}
	return bytes.Compare(s.ID[:], id[:]) > 0
}

// AppendCheckpoint encodes c and appends it to dst. It refuses, with an error
// wrapping ErrMalformed, anything DecodeCheckpoint would refuse.
func AppendCheckpoint(dst []byte, c *Checkpoint) ([]byte, error) {
	start := len(dst)
	dst = append(dst, checkpointMagic...)
	dst = append(dst, CheckpointVersion)
	dst = append(dst, c.LogID[:]...)
	dst = binary.AppendUvarint(dst, c.CentralSeq)
	dst = binary.AppendVarint(dst, c.IncompleteAt)
	dst = binary.AppendUvarint(dst, uint64(len(c.Streams)))
	for i := range c.Streams {
		s := &c.Streams[i]
		if !s.valid(c.CentralSeq) || (i > 0 && !s.after(c.Streams[i-1].Principal, &c.Streams[i-1].ID)) {
			return dst[:start], fmt.Errorf("%w: checkpoint stream %d (%s) is invalid or out of order", ErrMalformed, i, s.Principal)
		}
		dst = binary.AppendUvarint(dst, uint64(len(s.Principal)))
		dst = append(dst, s.Principal...)
		dst = append(dst, s.ID[:]...)
		dst = binary.AppendUvarint(dst, s.HWM)
		dst = binary.AppendUvarint(dst, s.LastCentral)
		dst = binary.AppendVarint(dst, s.LastSeen)
		dst = binary.AppendUvarint(dst, s.GapsTotal)
		dst = binary.AppendUvarint(dst, uint64(len(s.Gaps)))
		for _, g := range s.Gaps {
			dst = binary.AppendUvarint(dst, g.From)
			dst = binary.AppendUvarint(dst, g.To)
		}
		dst = binary.AppendUvarint(dst, s.Resets)
		dst = binary.AppendVarint(dst, s.LastResetAt)
		dst = binary.AppendVarint(dst, s.LastUsed)
	}
	return binary.BigEndian.AppendUint32(dst, crc32.Checksum(dst[start:], castagnoli)), nil
}

// DecodeCheckpoint decodes a whole checkpoint file of version 1 or 2; a stream of
// a version 1 file has LastUsed equal to LastSeen. An unknown version is
// ErrVersion; a bad magic, a CRC mismatch or anything else is ErrMalformed.
// Either way the caller drops the file and rebuilds from the log.
func DecodeCheckpoint(b []byte) (Checkpoint, error) {
	const head = len(checkpointMagic) + 1
	if len(b) < head+4 || string(b[:len(checkpointMagic)]) != checkpointMagic {
		return Checkpoint{}, fmt.Errorf("%w: not a checkpoint file", ErrMalformed)
	}
	version := b[head-1]
	if version != CheckpointVersion && version != checkpointV1 {
		return Checkpoint{}, fmt.Errorf("%w: checkpoint version %d", ErrVersion, version)
	}
	end := len(b) - 4
	if crc32.Checksum(b[:end], castagnoli) != binary.BigEndian.Uint32(b[end:]) {
		return Checkpoint{}, fmt.Errorf("%w: checkpoint checksum", ErrMalformed)
	}
	r := codec.NewReader(b[head:end])
	var c Checkpoint
	copy(c.LogID[:], r.Bytes(uint64(len(c.LogID))))
	c.CentralSeq = r.Uvarint()
	c.IncompleteAt = r.Varint()
	count := r.Uvarint()
	// Streams grows as streams are decoded, never from count.
	var n uint64
	for ; n < count && r.Len() > 0; n++ {
		var s Stream
		s.Principal = string(r.Bytes(r.Uvarint()))
		copy(s.ID[:], r.Bytes(uint64(len(s.ID))))
		s.HWM = r.Uvarint()
		s.LastCentral = r.Uvarint()
		s.LastSeen = r.Varint()
		s.GapsTotal = r.Uvarint()
		gaps := r.Uvarint()
		if gaps > MaxGaps {
			return Checkpoint{}, fmt.Errorf("%w: checkpoint stream with %d gaps", ErrMalformed, gaps)
		}
		for ; gaps > 0; gaps-- {
			s.Gaps = append(s.Gaps, Gap{From: r.Uvarint(), To: r.Uvarint()})
		}
		s.Resets = r.Uvarint()
		s.LastResetAt = r.Varint()
		if version == checkpointV1 {
			s.LastUsed = s.LastSeen
		} else {
			s.LastUsed = r.Varint()
		}
		if !r.OK() || !s.valid(c.CentralSeq) || (n > 0 && !s.after(c.Streams[n-1].Principal, &c.Streams[n-1].ID)) {
			return Checkpoint{}, fmt.Errorf("%w: checkpoint stream %d is invalid or out of order", ErrMalformed, n)
		}
		c.Streams = append(c.Streams, s)
	}
	if !r.OK() || n != count || r.Len() != 0 {
		return Checkpoint{}, fmt.Errorf("%w: checkpoint does not hold exactly %d streams", ErrMalformed, count)
	}
	return c, nil
}
