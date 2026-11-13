// Package streams is the relay's stream table for one topic: a high-water mark
// and the recorded gaps per (principal, stream ID), bounded per principal, with
// idle eviction. It is checkpointed to a file that is only a lower bound, and is
// rebuilt by scanning the topic's log forward from that checkpoint.
package streams
