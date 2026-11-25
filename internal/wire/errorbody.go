package wire

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

// MaxErrorBody is the largest error body a client reads.
const MaxErrorBody = 4096

// maxErrorMessage keeps an encoded body under MaxErrorBody whatever the message:
// JSON escaping can grow a byte to six.
const maxErrorMessage = 512

// maxErrorCode is the longest code a body may carry. The codes are short tokens
// (below); a longer one is not a code, and the encoded body of one that
// escaping grows sixfold would pass MaxErrorBody with the message at its largest.
const maxErrorCode = 64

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
	CodeRequestTimeout   = "request_timeout"    // 408: the body did not arrive before the relay's read timeout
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
// a length that keeps the body under MaxErrorBody. The cut is on a rune
// boundary: a rune cut in two would be written as U+FFFD, three bytes, and the
// message would be longer than its bound.
func EncodeError(e ErrorBody) []byte {
	e.Version = Version
	if len(e.Message) > maxErrorMessage {
		e.Message = cutRunes(e.Message, maxErrorMessage)
	}
	if len(e.Code) > maxErrorCode {
		e.Code = cutRunes(e.Code, maxErrorCode)
	}
	b, _ := json.Marshal(e) // a struct of strings and integers always marshals
	return b
}

// cutRunes returns the first n bytes of s, less any part of a rune; s is longer than n.
func cutRunes(s string, n int) string {
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// DecodeError decodes an error body strictly: one JSON object of the known
// fields, version 1, a code, and nothing after it. A client that cannot decode
// the body still has the status, which is what decides a retry.
func DecodeError(b []byte) (ErrorBody, error) {
	if len(b) > MaxErrorBody {
		return ErrorBody{}, fmt.Errorf("%w: error body of %d bytes", ErrMalformed, len(b))
	}
	e, err := DecodeControl[ErrorBody](b)
	if err != nil {
		return ErrorBody{}, err
	}
	if e.Version != Version {
		return ErrorBody{}, fmt.Errorf("%w: error body version %d", ErrVersion, e.Version)
	}
	if e.Code == "" {
		return ErrorBody{}, fmt.Errorf("%w: error body without a code", ErrMalformed)
	}
	if len(e.Code) > maxErrorCode {
		return ErrorBody{}, fmt.Errorf("%w: error body with a code of %d bytes", ErrMalformed, len(e.Code))
	}
	return e, nil
}
