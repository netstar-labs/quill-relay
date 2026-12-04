package wire

import (
	"encoding/binary"
	"fmt"
	"iter"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
)

// The append request (docs/protocol.md, "Append request"):
//
//	request = version(1) | stream_id(16) | uvarint(first) | uvarint(count) | record*count
//	record  = varint(source_at) | uvarint(len) | payload
//
// The records' stream sequences are first, first+1, …: they are not on the wire.

// Record is one record of an append request.
type Record struct {
	SourceAt int64  // whole Unix seconds
	Payload  []byte // aliases the request body
}

// AppendRequest is a decoded, fully validated append request.
type AppendRequest struct {
	StreamID envelope.StreamID
	First    uint64 // the stream sequence of the first record
	Count    int    // at least 1

	records []byte // the validated record region of the body
}

// AppendRequestHeader appends the fixed part of an append request; count calls
// of AppendRequestRecord follow it.
func AppendRequestHeader(dst []byte, id envelope.StreamID, first uint64, count int) []byte {
	dst = append(dst, Version)
	dst = append(dst, id[:]...)
	dst = binary.AppendUvarint(dst, first)
	return binary.AppendUvarint(dst, uint64(count))
}

// AppendRequestRecord appends one record of an append request.
func AppendRequestRecord(dst []byte, sourceAt int64, payload []byte) []byte {
	dst = binary.AppendVarint(dst, sourceAt)
	dst = binary.AppendUvarint(dst, uint64(len(payload)))
	return append(dst, payload...)
}

// DecodeAppendRequest validates a whole request body before anything is done
// with any of it. It refuses a request with no records (its own message), a
// first sequence of 0, and a range that would pass MaxStreamSeq; the last two
// share one message, which for a first sequence of 0 is looser than the reason
// (sequences start at 1). The no-records check is kept for its message: a count
// of 0 would also be refused by the range check, as count-1 wraps.
// It allocates nothing: the request aliases b, and Records walks it again.
func DecodeAppendRequest(b []byte) (AppendRequest, error) {
	if len(b) == 0 {
		return AppendRequest{}, fmt.Errorf("%w: empty append request", ErrMalformed)
	}
	if b[0] != Version {
		return AppendRequest{}, fmt.Errorf("%w: append request version %d", ErrVersion, b[0])
	}
	r := codec.NewReader(b[1:])
	var q AppendRequest
	copy(q.StreamID[:], r.Bytes(uint64(len(q.StreamID))))
	q.First = r.Uvarint()
	count := r.Uvarint()
	if !r.OK() {
		return AppendRequest{}, fmt.Errorf("%w: append request header", ErrMalformed)
	}
	if count == 0 {
		return AppendRequest{}, fmt.Errorf("%w: append request with no records", ErrMalformed)
	}
	if q.First == 0 {
		return AppendRequest{}, fmt.Errorf("%w: stream sequences start at 1", ErrMalformed)
	}
	if q.First > MaxStreamSeq || count-1 > MaxStreamSeq-q.First {
		return AppendRequest{}, fmt.Errorf("%w: stream sequences %d + %d records pass the largest sequence", ErrMalformed, q.First, count)
	}
	q.records = r.Bytes(uint64(r.Len()))
	// A record is at least two bytes, so this loop is bounded by the body, not by count.
	body := codec.NewReader(q.records)
	var n uint64
	for ; n < count && body.Len() > 0; n++ {
		body.Varint()
		body.Bytes(body.Uvarint())
	}
	if !body.OK() || n != count || body.Len() != 0 {
		return AppendRequest{}, fmt.Errorf("%w: append request does not hold exactly %d records", ErrMalformed, count)
	}
	q.Count = int(count)
	return q, nil
}

// RecordBytes is the size of the request's record region: the bytes of its
// records as sent, which bounds what the records weigh once enveloped, to within
// a fixed overhead per record.
func (q *AppendRequest) RecordBytes() int { return len(q.records) }

// Records yields each record with its stream sequence: First, First+1, ….
func (q *AppendRequest) Records() iter.Seq2[uint64, Record] {
	return func(yield func(uint64, Record) bool) {
		r := codec.NewReader(q.records)
		for seq := q.First; r.Len() > 0; seq++ {
			at := r.Varint()
			if !yield(seq, Record{SourceAt: at, Payload: r.Bytes(r.Uvarint())}) {
				return
			}
		}
	}
}

// The ack (docs/protocol.md, "Ack"):
//
//	ack = version(1) | uvarint(accepted) | uvarint(duplicates) | uvarint(gap)
//	      | uvarint(first_central) | uvarint(last_central) | uvarint(hwm)

// Ack answers an append request. It is sent only when every record of the
// request is durable.
type Ack struct {
	Accepted     uint64 // records of the request stored by it
	Duplicates   uint64 // records of the request that were already stored
	Gap          uint64 // stream sequences skipped just before the first accepted record
	FirstCentral uint64 // central sequence of the first accepted record; 0 if none
	LastCentral  uint64 // central sequence of the last accepted record; 0 if none
	HWM          uint64 // the stream's high-water mark after the request
}

func (a *Ack) valid() bool {
	if a.HWM > MaxStreamSeq {
		return false
	}
	if a.Accepted == 0 {
		return a.FirstCentral == 0 && a.LastCentral == 0 && a.Gap == 0
	}
	return a.FirstCentral >= 1 && a.LastCentral >= a.FirstCentral && a.LastCentral-a.FirstCentral == a.Accepted-1
}

// AppendAck encodes a and appends it to dst.
func AppendAck(dst []byte, a *Ack) ([]byte, error) {
	if !a.valid() {
		return dst, fmt.Errorf("%w: inconsistent ack %+v", ErrMalformed, *a)
	}
	dst = append(dst, Version)
	for _, v := range [...]uint64{a.Accepted, a.Duplicates, a.Gap, a.FirstCentral, a.LastCentral, a.HWM} {
		dst = binary.AppendUvarint(dst, v)
	}
	return dst, nil
}

// DecodeAck decodes an ack and checks that its fields agree with each other.
func DecodeAck(b []byte) (Ack, error) {
	if len(b) == 0 {
		return Ack{}, fmt.Errorf("%w: empty ack", ErrMalformed)
	}
	if b[0] != Version {
		return Ack{}, fmt.Errorf("%w: ack version %d", ErrVersion, b[0])
	}
	r := codec.NewReader(b[1:])
	a := Ack{r.Uvarint(), r.Uvarint(), r.Uvarint(), r.Uvarint(), r.Uvarint(), r.Uvarint()}
	if !r.OK() || r.Len() != 0 || !a.valid() {
		return Ack{}, fmt.Errorf("%w: ack", ErrMalformed)
	}
	return a, nil
}
