package wire

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"strconv"

	"github.com/netstar-labs/quill-relay/internal/codec"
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

// LeaseResponse answers a lease that was taken or renewed, or released, in
// which case every member is empty.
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
	Next *uint64 `json:"next,omitempty"`
	Time *int64  `json:"time,omitempty"`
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

	// The members below say that the consumer has lost, or is losing, records
	// it has not read. Each is omitted when false, so the entry of a consumer
	// that has lost nothing is the bytes it was, and a client that does not
	// know them ignores them (decision 56). Neither changes what lag and
	// protected mean.

	// BehindFirst: the offset is below the log's first retained sequence, so
	// the records between were deleted before the consumer read them. It is
	// never set for a damaged consumer, whose offset is not known.
	BehindFirst bool `json:"behind_first,omitempty"`
	// Stale: the consumer is protected and behind, and quill's consumer_ttl
	// has found it stale at its last retention pass, so it no longer holds
	// segments back: protected is still the stored flag.
	Stale bool `json:"stale,omitempty"`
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

	// The members below say that the topic's log cannot store what it is sent.
	// Each is omitted when false or zero, so the answer of a healthy topic is
	// the bytes it was before they were added, and a client that does not know
	// them ignores them (decision 56).

	// FlushFailing: the log's last flush that tried to write failed, and the
	// records it holds in memory stay unwritten until one succeeds.
	FlushFailing bool `json:"flush_failing,omitempty"`
	// DiskFull: the filesystem's free space is below the topic's
	// min_free_bytes with nothing left to delete, and every append is refused
	// 500 storage until room is found.
	DiskFull bool `json:"disk_full,omitempty"`
	// BufferedRecords is the number of records acknowledged to the log and not
	// yet durable. A healthy topic holds some for up to a flush interval after
	// an append, so a value is a fault only with FlushFailing.
	BufferedRecords int `json:"buffered_records,omitempty"`
	// LastFlushOK is when the log last wrote or published successfully, in Unix
	// seconds. It is sent only with FlushFailing or DiskFull, to say how long
	// the log has been unable to write; on a healthy topic it is omitted, for a
	// healthy log with nothing to write keeps an old one.
	LastFlushOK int64 `json:"last_flush_ok,omitempty"`

	// The members below say that retention is deleting records a consumer has
	// not read. Each is omitted when empty or zero.

	// StaleConsumers names the protected consumers that quill's consumer_ttl
	// found stale at its last retention pass and that the caller may take (as
	// in GET …/consumers, a consumer it may not take is not named). Their
	// protection has ended: retention deletes what they have not read.
	StaleConsumers []string `json:"stale_consumers,omitempty"`
	// DroppedSegments counts the segments deleted while some consumer's offset
	// was below them, since the relay opened the topic's log (it is not
	// stored, so a restart or a reopen of the log starts it again at 0).
	DroppedSegments uint64 `json:"dropped_segments,omitempty"`

	// The members below count the streams the relay has forgotten: a retry for
	// one is stored again (decision 14). Each is omitted when zero.

	// Evicted counts the streams dropped to make room for a new stream of a
	// principal whose table was full, since the relay opened the topic's log
	// (a rebuild's evictions are in it; it is not stored, so a restart or a
	// reopen of the log starts it again at 0).
	Evicted uint64 `json:"evicted,omitempty"`
	// Expired counts the streams dropped as unused for stream_ttl at a
	// checkpoint, over the same period as Evicted.
	Expired uint64 `json:"expired,omitempty"`

	// The members below say that the topic's checkpoint cannot be written, so
	// that a crash or a restart now loses what it keeps beyond the log (the
	// marks of use, the progress of expiry, a reset no record has followed).
	// Each is omitted when false or zero.

	// CheckpointFailing: the last attempt to write the topic's checkpoint
	// failed. A write that succeeds ends it.
	CheckpointFailing bool `json:"checkpoint_failing,omitempty"`
	// CheckpointAge is how long it is since the checkpoint file was last known
	// to hold the topic's stream table, in seconds. It is sent only with
	// CheckpointFailing: on a topic that writes, it is at most about a
	// checkpoint_interval and says nothing.
	CheckpointAge int64 `json:"checkpoint_age,omitempty"`

	// Reopens counts the times the topic's log failed and was taken out of
	// service to be reopened, since the relay began serving the topic. Each one
	// is a few seconds of 503 reopening to every client of the topic and no
	// lasting error, so a log that fails again and again looks like a healthy
	// one to a client that retries. Omitted when zero, and so on a relay that
	// does not report it. The answer carries no flag for a reopen under way: a
	// topic whose log is absent answers 503 reopening, not this.
	Reopens uint64 `json:"reopens,omitempty"`

	// HolesUnknown says that a read met a gap that Holes does not list, since
	// the relay opened the topic's log: a segment vanished or was damaged under
	// the running relay. The log lists its holes when it is opened, so until
	// the relay restarts Holes, Records and Bytes are out of date, and a hole is
	// refused 416 gap to every read of it all the same. Omitted when false, and
	// so on a relay that does not report it.
	HolesUnknown bool `json:"holes_unknown,omitempty"`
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

// NextPinHeader is on an answer to an authenticated request when the relay has
// a key to announce: its next key while it has one or, on a connection made
// before the relay moved to its present key, the present key. Either is 64 hex
// digits. A client then accepts the key the relay just proved and this one, and
// no other.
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
// (or the JSON value null, which reads as an empty one) and nothing after it.
func DecodeControl[T any](b []byte) (T, error) {
	var v T
	// The strict decoder: an unknown field, a name given twice, a name in
	// another case and anything after the object are all refused.
	if err := codec.DecodeStrict(b, &v); err != nil {
		return v, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return v, nil
}
