package server

import (
	"context"
	"time"

	"github.com/netstar-labs/quill"
)

// topicLog is the storage seam: the part of *quill.Log the relay uses. The relay
// reaches a topic's log only through it, so a test can fail any call at any point.
type topicLog interface {
	AppendBatch(payloads [][]byte) (uint64, error)
	Sync(ctx context.Context, seq uint64) error
	Read(offset uint64, limit int) ([]quill.Record, error)
	Scan(offset uint64, limit int, fn func(quill.Record) bool) error
	ReadWait(ctx context.Context, offset uint64, limit int) ([]quill.Record, error)
	OffsetForTime(t time.Time) (uint64, error)
	Consumer(name string, opts quill.ConsumerOptions) (topicConsumer, error)
	DeleteConsumer(name string) error
	Consumers() ([]quill.ConsumerInfo, error)
	Stat() (quill.Stats, error)
	Err() error
	ID() string
	Close() error
}

// topicConsumer is the part of *quill.Consumer a lease holds.
type topicConsumer interface {
	Offset() uint64
	Protected() bool
	Lag() (uint64, error)
	Commit(next uint64) error
	SeekToTime(t time.Time) error
	Close() error
}

// quillLog is the seam's real implementation: a *quill.Log whose Consumer
// returns the interface.
type quillLog struct{ *quill.Log }

func (l quillLog) Consumer(name string, opts quill.ConsumerOptions) (topicConsumer, error) {
	c, err := l.Log.Consumer(name, opts)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func openQuill(cfg quill.Config) (topicLog, error) {
	l, err := quill.Open(cfg)
	if err != nil {
		return nil, err
	}
	return quillLog{l}, nil
}
