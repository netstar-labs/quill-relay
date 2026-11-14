package wire

import (
	"encoding/binary"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"hash/crc32"
	"strconv"
)

// The JSON bodies of the routes that carry no records (docs/protocol.md,
// "Reading" and "Consumers"). They are versioned by the path, /v1.

// MaxControlBody is the largest JSON request body the relay reads.
const MaxControlBody = 4096

// LeaseHeader carries a lease token on every request made under a lease.
const LeaseHeader = "Relay-Lease"

// The values of LeaseRequest.Protect.
const (
	ProtectOn  = "on"
	ProtectOff = "off"
)

// LeaseRequest is the body of POST …/consumers/{name}/lease. With the lease's
// token in LeaseHeader it renews, or releases; without, it takes the lease.
type LeaseRequest struct {
	Protect string `json:"protect,omitempty"` // "on" or "off" to set the consumer's protection when taking; absent to leave it
	Rewind  bool   `json:"rewind,omitempty"`  // take a consumer whose offset is ahead of the log, to commit it back
	Release bool   `json:"release,omitempty"` // give the lease up
}

// LeaseResponse answers a lease that was taken or renewed.
type LeaseResponse struct {
	Token     string `json:"token"`
	TTLMillis int64  `json:"ttl_ms"` // the lease ends this long after the last request made under it
	Offset    uint64 `json:"offset"` // the consumer's committed offset: the next sequence to read
	Lag       uint64 `json:"lag"`    // head + 1 − offset
	Protected bool   `json:"protected"`
}

// CommitRequest is the body of PUT …/consumers/{name}/offset: exactly one of
// Next, the offset to commit, and Time, to commit the first sequence at or
// after that Unix time.
type CommitRequest struct {
	Next uint64 `json:"next,omitempty"`
	Time *int64 `json:"time,omitempty"`
}

// OffsetResponse answers a commit, and GET …/offset?time=, where Lag is absent.
type OffsetResponse struct {
	Offset uint64 `json:"offset"`
	Lag    uint64 `json:"lag,omitempty"`
}

// RegisterRequest is the body of POST …/consumers/{name}.
type RegisterRequest struct {
	Protect bool `json:"protect"`
}

// ConsumerResponse answers a registration.
type ConsumerResponse struct {
	Offset    uint64 `json:"offset"`
	Protected bool   `json:"protected"`
}

// ConsumerInfo is one consumer of a topic.
type ConsumerInfo struct {
	Name      string `json:"name"`
	Offset    uint64 `json:"offset"` // the next sequence it will read
	Lag       uint64 `json:"lag"`    // head + 1 − offset, 0 if the offset is ahead
	Protected bool   `json:"protected,omitempty"`
	Leased    bool   `json:"leased,omitempty"`  // a remote client holds it now
	Damaged   bool   `json:"damaged,omitempty"` // its file cannot be read; quill treats it as protecting everything
}

// ConsumersResponse answers GET …/consumers.
type ConsumersResponse struct {
	Consumers []ConsumerInfo `json:"consumers"`
}

// HeadResponse answers GET …/head.
type HeadResponse struct {
	Head uint64 `json:"head"`
}

// StatResponse answers GET …/stat.
type StatResponse struct {
	Head            uint64 `json:"head"`    // the last durable central sequence
	First           uint64 `json:"first"`   // the first retained one; head + 1 when nothing is retained
	Records         uint64 `json:"records"` // retained records, holes excluded
	Bytes           int64  `json:"bytes"`
	Segments        int    `json:"segments"`
	Holes           []Gap  `json:"holes,omitempty"` // runs of central sequences missing from the middle
	DedupIncomplete bool   `json:"dedup_incomplete,omitempty"`
}

// TopicsResponse answers GET /v1/topics.
type TopicsResponse struct {
	Topics []string `json:"topics"`
}

// StreamInfo is one of the caller's streams.
type StreamInfo struct {
	ID          string `json:"id"` // 32 hex digits
	HWM         uint64 `json:"hwm"`
	LastCentral uint64 `json:"last_central"`
	LastSeen    int64  `json:"last_seen"`
	GapsTotal   uint64 `json:"gaps_total,omitempty"`
	Gaps        []Gap  `json:"gaps,omitempty"`
	Resets      uint64 `json:"resets,omitempty"`
	LastResetAt int64  `json:"last_reset_at,omitempty"`
	// LastSum is RecordSum of the stream's record at HWM, as eight hex digits. It
	// is present only when one stream was asked for by id and that record is
	// still in the topic's log.
	LastSum string `json:"last_sum,omitempty"`
}

// RecordSum is the check a shipper and the relay each compute over a record,
// to tell whether the record the relay stored last on a stream is the one the
// edge log holds at that sequence: CRC-32C of the source time as eight
// big-endian bytes followed by the payload.
func RecordSum(sourceAt int64, payload []byte) uint32 {
	var at [8]byte
	binary.BigEndian.PutUint64(at[:], uint64(sourceAt))
	return crc32.Update(crc32.Checksum(at[:], castagnoli), castagnoli, payload)
}

// FormatSum is RecordSum as StreamInfo.LastSum carries it: eight lowercase hex
// digits.
func FormatSum(sum uint32) string { return fmt.Sprintf("%08x", sum) }

// ParseSum is the inverse of FormatSum. It reports false, and returns zero, for
// anything that is not exactly eight hex digits, a sign or a prefix included.
func ParseSum(s string) (uint32, bool) {
	if len(s) != 8 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return uint32(v), true
}

// ResetRequest is the body of POST …/streams/{id}/reset.
type ResetRequest struct {
	To     *uint64 `json:"to"`     // the stream's new high-water mark, below the present one; required, so that a body without it is not a reset to 0
	Reason string  `json:"reason"` // why, for the relay's log; 1 to 200 bytes
}

// ResetResponse answers a reset.
type ResetResponse struct {
	HWM uint64 `json:"hwm"` // the mark now
	Was uint64 `json:"was"` // the mark before
}

// StreamsResponse answers GET …/streams.
type StreamsResponse struct {
	Streams []StreamInfo `json:"streams"`
}

// NextPinHeader is on every answer to an authenticated request while the
// relay has a next key: that key, as 64 hex digits. A client then accepts the
// key the relay just proved and this one, and no other.
const NextPinHeader = "Relay-Next-Pin"

// EnrolRequest is the body of POST /v1/enrol. The key that is bound is the
// one the caller's TLS handshake proved; the body cannot name one.
type EnrolRequest struct {
	Secret string `json:"secret"` // the token's secret, 64 hex digits
}

// EnrolResponse answers an enrolment.
type EnrolResponse struct {
	Principal string `json:"principal"` // who the caller's key now is
}

// RotateResponse answers POST /v1/keys/rotate: a secret to redeem at
// /v1/enrol over a connection made with the new key.
type RotateResponse struct {
	Secret       string `json:"secret"`
	Expires      int64  `json:"expires"` // when the secret stops working, Unix seconds
	GraceSeconds int64  `json:"grace_s"` // how long the old key works after the new one is bound
}

// EncodeControl returns the JSON body for one of the types above.
func EncodeControl(v any) []byte {
	b, _ := json.Marshal(v) // structs of strings, integers and booleans always marshal
	return b
}

// DecodeControl decodes a JSON body strictly: one object of the known fields
// and nothing after it.
func DecodeControl[T any](b []byte) (T, error) {
	var v T
	// The strict decoder: an unknown field, a name given twice, a name in
	// another case and anything after the object are all refused.
	if err := jsonv2.Unmarshal(b, &v, jsonv2.RejectUnknownMembers(true)); err != nil {
		return v, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return v, nil
}
