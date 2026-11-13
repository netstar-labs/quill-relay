// Package envelope encodes and decodes the envelope the relay wraps around every
// record it stores in a topic's quill log: the principal, the stream ID, the stream
// sequence, the source time and the payload.
//
// It is exported so that a process on the relay host can read a topic directly with
// quill.OpenReader and decode the records itself. The format carries a version byte
// and is specified in docs/protocol.md.
package envelope
