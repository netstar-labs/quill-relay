// Package server is the relay: the single writer of one quill log per declared
// topic. It deduplicates appends per stream, acknowledges only what is durable,
// serves remote reads by central sequence, and keeps named consumers for remote
// clients under an exclusive lease. Handler returns the HTTP API for embedding.
//
// Identity and access come through two seams, an Authenticator and an Authorizer.
// New refuses a nil value for either, and the package exports no implementation
// that trusts a header, an address or nothing at all.
package server

// The module's one dependency. Nothing here uses it before the ingest core
// exists; this import keeps `go mod tidy` from dropping the pinned requirement
// until then (decision 30).
import _ "github.com/netstar-labs/quill"
