package wire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
}

// StreamsResponse answers GET …/streams.
type StreamsResponse struct {
	Streams []StreamInfo `json:"streams"`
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
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return v, fmt.Errorf("%w: bytes after the body", ErrMalformed)
	}
	return v, nil
}
