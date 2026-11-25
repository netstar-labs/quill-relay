package server

import "net/http"

// Authenticator names the principal behind a request. The relay calls it once
// per request, before anything else, and takes identity from nothing but its
// answer: never from a header or a body it reads itself.
//
// Keys is the implementation, and the only one New accepts outside a test.
// The interface is the seam at which another could be added to this module
// (docs/design/auth-options.md).
type Authenticator interface {
	// Authenticate returns the request's principal, a name of 1 to 200
	// characters of [a-z0-9_-] with no leading underscore, or an error if the
	// request carries no accepted credential. The error is logged, not sent:
	// the answer is 401, or 503 if the error wraps ErrUnavailable. When the
	// Authenticator is this module's *Keys, one exception: a well-formed request
	// to /v1/enrol whose error does not wrap ErrUnavailable goes on to the enrol
	// handler with the principal "" (decision 27).
	Authenticate(r *http.Request) (principal string, err error)
}

// Operation is what a principal asks to do.
type Operation int

// The operations an Authorizer is asked about.
const (
	OpAppend  Operation = iota + 1 // append to a topic, and list the caller's own streams in it
	OpRead                         // read a topic: records, head, stat, offset by time
	OpConsume                      // take, use, register or delete the named consumer of a topic
	OpReset                        // lower the mark of one of the caller's own streams after a rewind
)

// Access is one question to an Authorizer: Principal is the name Authenticate
// returned, Topic the topic asked about, Op what is asked. For OpConsume the
// relay also asks with Consumer "" to learn whether the principal holds a grant
// of "*"; an Authorizer answers that question and does not fail on the empty name.
type Access struct {
	Principal string
	Topic     string
	Op        Operation
	Consumer  string // OpConsume: the consumer's name
	Protect   bool   // OpConsume: the request sets or clears the consumer's protection, or deletes a protected or damaged consumer
}

// Authorizer says whether a principal may do something. It is asked before the
// relay looks at the topic, so a principal learns nothing about topics it may
// not use.
type Authorizer interface {
	Authorize(a Access) bool
}
