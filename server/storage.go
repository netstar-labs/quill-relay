package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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

// syncNewestSegment fsyncs the newest segment file of the quill log in dir.
// quill's Open adopts the intact frames it finds past its marker without
// fsyncing them, and from then on counts them durable: a Sync of one of their
// sequences returns at once, and quill has no call that flushes an adopted
// tail. The relay folds those records into its stream table, so it fsyncs them
// itself, before the log serves, or a duplicate ack and a checkpoint would
// claim records that no fsync has covered (decisions 6, 17, 42).
//
// What this proves, and what it does not: after a restart or a crash it makes
// the adopted frames durable. After an fsync failure it proves only that the
// kernel reports no error to this new descriptor. A descriptor opened after a
// writeback error may not be told of it, and the failed pages may have been
// marked clean, so on Linux the fsync can succeed on data that never reached
// the disk. The relay cannot tell, and quill has no call to cut or rewrite the
// adopted tail (limit stated in docs/design/scope.md, A1-15).
// Segment files are named by quill: ten decimal digits and ".log".
func syncNewestSegment(dir string) error {
	names, err := filepath.Glob(filepath.Join(dir, "[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9].log"))
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return fmt.Errorf("no segment file in %s", dir)
	}
	f, err := os.Open(names[len(names)-1]) // Glob sorts, and ten digits make that numeric order
	if err != nil {
		return err
	}
	err = f.Sync()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
