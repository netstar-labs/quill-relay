package server

import (
	"context"

	"github.com/netstar-labs/quill"
)

// topicLog is the storage seam: the part of *quill.Log the relay uses. The relay
// reaches a topic's log only through it, so a test can fail any call at any point.
type topicLog interface {
	AppendBatch(payloads [][]byte) (uint64, error)
	Sync(ctx context.Context, seq uint64) error
	Read(offset uint64, limit int) ([]quill.Record, error)
	Stat() (quill.Stats, error)
	Err() error
	ID() string
	Close() error
}

// openQuill is the seam's real implementation.
func openQuill(cfg quill.Config) (topicLog, error) {
	l, err := quill.Open(cfg)
	if err != nil {
		return nil, err
	}
	return l, nil
}
