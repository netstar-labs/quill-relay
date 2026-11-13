// Package wire holds the encodings that cross the network or are written by the
// relay: the append request and its acknowledgement, the record frames of a read,
// the error body, and the stream checkpoint file. Each is versioned, specified in
// docs/protocol.md and frozen by golden-byte tests.
package wire
