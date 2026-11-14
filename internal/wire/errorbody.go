package wire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// MaxErrorBody is the largest error body a client reads.
const MaxErrorBody = 4096

// maxErrorMessage keeps an encoded body under MaxErrorBody whatever the message:
// JSON escaping can grow a byte to six.
const maxErrorMessage = 512

// The error codes. A client decides whether to retry from the HTTP status; the
// code says which row of the status table (docs/protocol.md) produced it.
const (
	CodeMalformed        = "malformed"          // 400
	CodeUnauthenticated  = "unauthenticated"    // 401
	CodeForbidden        = "forbidden"          // 403
	CodeEnrolRefused     = "enrol_refused"      // 403: every token that cannot be redeemed, whatever the reason
	CodeUnknownTopic     = "unknown_topic"      // 404
	CodeUnknownConsumer  = "unknown_consumer"   // 404
	CodeUnknownRoute     = "unknown_route"      // 404
	CodeMethodNotAllowed = "method_not_allowed" // 405
	CodeLeaseHeld        = "lease_held"         // 409, with Expires
	CodeLeaseLost        = "lease_lost"         // 409
	CodeConsumerAhead    = "consumer_ahead"     // 409
	CodeNotRewound       = "not_rewound"        // 409
	CodeTooLarge         = "too_large"          // 413
	CodeGap              = "gap"                // 416, with From and To
	CodePrincipalBusy    = "principal_busy"     // 429
	CodeRateLimited      = "rate_limited"       // 429, with Retry-After
	CodeStorage          = "storage"            // 500
	CodeBusy             = "busy"               // 503
	CodeStreamsFull      = "streams_full"       // 503
	CodeConsumersFull    = "consumers_full"     // 503
	CodeReopening        = "reopening"          // 503
)

// ErrorBody is the JSON body of every response that is not a success.
type ErrorBody struct {
	Version int    `json:"version"`
	Code    string `json:"code"`
	Message string `json:"message"`
	From    uint64 `json:"from,omitempty"`    // CodeGap: the first unavailable central sequence
	To      uint64 `json:"to,omitempty"`      // CodeGap: the last unavailable central sequence
	Expires int64  `json:"expires,omitempty"` // CodeLeaseHeld: when the lease ends, Unix seconds
}

// EncodeError returns the body for e, with Version set and the message cut to
// a length that keeps the body under MaxErrorBody.
func EncodeError(e ErrorBody) []byte {
	e.Version = Version
	if len(e.Message) > maxErrorMessage {
		e.Message = e.Message[:maxErrorMessage]
	}
	b, _ := json.Marshal(e) // a struct of strings and integers always marshals
	return b
}

// DecodeError decodes an error body strictly: one JSON object of the known
// fields, version 1, a code, and nothing after it. A client that cannot decode
// the body still has the status, which is what decides a retry.
func DecodeError(b []byte) (ErrorBody, error) {
	if len(b) > MaxErrorBody {
		return ErrorBody{}, fmt.Errorf("%w: error body of %d bytes", ErrMalformed, len(b))
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var e ErrorBody
	if err := dec.Decode(&e); err != nil {
		return ErrorBody{}, fmt.Errorf("%w: error body: %v", ErrMalformed, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrorBody{}, fmt.Errorf("%w: bytes after the error body", ErrMalformed)
	}
	if e.Version != Version {
		return ErrorBody{}, fmt.Errorf("%w: error body version %d", ErrVersion, e.Version)
	}
	if e.Code == "" {
		return ErrorBody{}, fmt.Errorf("%w: error body without a code", ErrMalformed)
	}
	return e, nil
}
