package server

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/atomicfile"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/streams"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// foldBatch is how many records one scan of a rebuild asks for.
const foldBatch = 4096

// load opens the topic's log and rebuilds its stream table: the checkpoint, if
// it is this log's and not ahead of it, then every record after it (decision 6).
// The log is the source of truth for what was stored and the checkpoint only a
// lower bound on it, so the table that results holds exactly what is durable,
// plus what only the checkpoint keeps: the marks of use, the progress of expiry
// and a reset no record has followed (decisions 42, 44). On success the topic
// is in service with the new log.
func (t *topic) load() error {
	log, err := t.s.cfg.open(t.cfg)
	if err != nil {
		return err
	}
	// quill counts the intact frames it adopts past its marker as durable
	// without an fsync, and the rebuild folds them into the table: fsync them
	// before anything is acknowledged on the strength of them.
	if err := t.s.cfg.syncTail(t.cfg.Dir); err != nil {
		return errors.Join(fmt.Errorf("making the log's newest segment durable: %w", err), log.Close())
	}
	table, id, head, err := t.rebuild(log)
	if err != nil {
		return errors.Join(err, log.Close())
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return errors.Join(errClosed, log.Close())
	}
	t.log, t.logID, t.table, t.tail, t.dirty = log, id, table, head, true
	t.unknown = false // the new log lists the holes of the directory as it is now
	t.mu.Unlock()
	return nil
}

func (t *topic) rebuild(log topicLog) (table *streams.Table, id [16]byte, head uint64, err error) {
	st, err := log.Stat()
	if err != nil {
		return nil, id, 0, err
	}
	head = st.Head
	for _, h := range st.Holes {
		// One line for each hole, at each open of the log: a restart is where a hole
		// that appeared under a running relay is first listed.
		t.s.log.Warn("the topic's log has a hole: a read of it is refused 416 gap", "topic", t.name, "from", h.From, "to", h.To)
	}
	if !codec.DecodeHex(id[:], log.ID()) {
		return nil, id, 0, fmt.Errorf("log id %q is not 32 hex digits", log.ID())
	}
	table = streams.New(t.s.cfg.StreamsPerPrincipal, int64(t.s.cfg.StreamIdle.Seconds()))
	from := uint64(1)
	ck, err := readCheckpoint(t.ckPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		t.s.log.Warn("checkpoint ignored", "topic", t.name, "err", err)
	case ck.LogID != id:
		t.s.log.Warn("checkpoint ignored: it belongs to another log", "topic", t.name)
	case ck.CentralSeq > head:
		// Never trusted beyond the log: a checkpoint cannot know of records the log does not hold.
		// It is removed, not only skipped: once the log grew past it, it would look valid.
		t.s.log.Warn("checkpoint ignored and removed: it is ahead of the log", "topic", t.name, "checkpoint", ck.CentralSeq, "head", head)
		if err := os.Remove(t.ckPath); err != nil {
			return nil, id, 0, fmt.Errorf("removing a checkpoint that is ahead of the log: %w", err)
		}
		// And the removal made durable: after a power loss an unsynced removal
		// can be undone, and the checkpoint, valid-looking once the log has grown
		// past it, would then make the retries of records it never saw be
		// dropped as duplicates (F25).
		if err := t.s.cfg.syncDir(filepath.Dir(t.ckPath)); err != nil {
			return nil, id, 0, fmt.Errorf("making the removal of a checkpoint that is ahead of the log durable: %w", err)
		}
	default:
		table.Load(&ck, t.s.streamNow())
		from = ck.CentralSeq + 1
	}
	for from <= head {
		// The fold keeps of a record only its envelope's principal, stream and
		// sequence, and Decode copies the principal, so the scan's payload, valid
		// during the callback only, is never kept and need not be copied.
		next, n := from, 0
		var decodeErr error
		err := log.Scan(from, foldBatch, func(r quill.Record) bool {
			e, err := envelope.Decode(r.Payload)
			if err != nil {
				decodeErr = fmt.Errorf("rebuild: record %d is not an envelope this relay can read: %w", r.Seq, err)
				return false
			}
			table.Advance(e.Principal, e.StreamID, e.StreamSeq, 1, r.Seq, r.At)
			next, n = r.Seq+1, n+1
			return true
		})
		if decodeErr != nil {
			return nil, id, 0, decodeErr
		}
		var gap *quill.GapError
		if errors.As(err, &gap) {
			// Records the table never saw are gone: a stream whose last record
			// was among them is unknown, and its retry will be stored again.
			table.IncompleteAt = t.s.streamNow()
			t.s.log.Warn("deduplication state is incomplete: the rebuild met a gap in the log",
				"topic", t.name, "from", gap.From, "to", gap.To)
			from = gap.To + 1
			continue
		}
		if err != nil && n == 0 {
			return nil, id, 0, fmt.Errorf("rebuild: read at %d: %w", from, err)
		}
		// An error met after records is met again by the scan that starts where
		// they end, as Read leaves it, unless it was a fault of the moment.
		if n == 0 {
			return nil, id, 0, fmt.Errorf("rebuild: no record at %d, below the head %d", from, head)
		}
		from = next
	}
	if table.Evicted > 0 {
		// One line for the whole fold, written before the table is in service, so
		// no lock is held.
		t.s.log.Warn("the rebuild dropped streams to make room for newer ones; a retry for one is stored again",
			"topic", t.name, "evicted", table.Evicted, "streams_per_principal", t.s.cfg.StreamsPerPrincipal)
	}
	return table, id, head, nil
}

func readCheckpoint(path string) (wire.Checkpoint, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return wire.Checkpoint{}, err
	}
	return wire.DecodeCheckpoint(b)
}

// writeCheckpoint replaces the file at path: a temporary file, synced, renamed
// over it, and the directory synced.
func writeCheckpoint(path string, ck *wire.Checkpoint) error {
	b, err := wire.AppendCheckpoint(nil, ck)
	if err != nil {
		return err
	}
	// The topic's ckmu lets one writer at a time in, so one temporary name is
	// enough, and a crash leaves at most that one file behind.
	return atomicfile.WriteFile(path, b, path+".tmp")
}
