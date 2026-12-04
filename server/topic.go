package server

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/streams"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// envelopeOverhead bounds what an envelope adds to a payload, beside the
// principal: the version, the principal's length, the stream ID and two varints.
const envelopeOverhead = 1 + 2 + 16 + 10 + 10

// syncLinger is the nominal wait of a request, after it has appended, for the
// requests queued behind it to append too, before it asks for the flush. The
// wait is up to ten sleeps of a tenth of syncLinger, ending early when nothing
// is queued, and each sleep overshoots, so syncLinger is not a bound on the
// elapsed time: in a bare loop on idle machines the ten sleeps took about
// 1.2 to 1.3 ms on darwin and about 11 ms on the Linux hosts measured.
// Without the wait every request behind the first waits out a flush of its own:
// no test result changes, and ingest under many concurrent senders slows
// several-fold on macOS, where an fsync takes about 10 ms, and by no more than
// the run-to-run spread on a 2-vCPU Linux virtual machine with a flush of about 1.2 ms
// (decision 75). The wait is pinned by
// TestTheSyncLingerLetsQueuedRequestsShareTheFlush.
const syncLinger = time.Millisecond

// relayFlushBytes is the topic logs' FlushBytes unless the topic sets one, and
// never above a MaxBufferBytes the topic sets. When the topic sets neither,
// MaxBufferBytes is set to the same value (quill's default would be 16 times it).
// quill flushes inline, fsync included, when its buffer reaches FlushBytes,
// and the relay would be holding the topic's lock: every request flushes by
// asking (Sync), so the inline flush is set out of the way of a request of
// the largest size.
const relayFlushBytes = 2 * DefaultBodyBytes

// quillBatchOverhead is what quill's MaxBatchBytes check charges per record.
const quillBatchOverhead = 34

// topic is one declared topic: its quill log and its stream table.
type topic struct {
	s          *Server
	name       string
	declared   quill.Config // as the topic was declared, to tell a changed declaration
	cfg        quill.Config
	maxPayload int // the largest envelope the log takes
	maxBatch   int // the largest AppendBatch the log takes, as quill counts it
	ckPath     string

	// mu covers compare, append and advance (decision 7). The durable wait,
	// Sync, runs outside it, so concurrent requests share one fsync.
	mu       sync.Mutex
	arriving atomic.Int32   // requests waiting for mu, to append
	inflight atomic.Int32   // requests inside append, from its first line to its return: those waiting for mu or the log's lock, and those waiting for Sync
	syncs    syncClock      // how long the requests that wait for Sync have waited; never under mu or the log's lock
	probe    statProbe      // the one read of the figures that need mu and the log's lock that is in progress, if any
	stuck    atomic.Int32   // reads of the reporting routes (figures) that their request stopped waiting for, and that still wait
	log      topicLog       // nil while the log is being reopened, and after close
	logID    [16]byte       // the log's quill ID
	table    *streams.Table // rebuilt from the log whenever log is replaced
	tail     uint64         // the last central sequence assigned
	dirty    bool           // the table changed since the last checkpoint
	reopens  uint64
	unknown  bool   // a read met a gap the log's list of holes lacks: set by noteGap, cleared when the log is opened; under mu
	gaps     uint64 // gaps recorded by appends, since the topic was started; under mu
	ckAt     int64  // when the checkpoint file was last known to hold the table (streamNow seconds): written, or found with nothing to write; the start of serving until then; under mu
	ckFail   bool   // the last attempt to write the checkpoint failed; under mu
	closed   bool   // close was called: a reopen in progress must not put a log back

	lmu    sync.Mutex // the lease table; a lease's own lock covers its consumer (lease.use)
	leases map[string]*lease

	ckmu   sync.Mutex  // one checkpoint is written at a time
	resets []ResetStat // under mu

	ckStop chan struct{} // closed by the reload that removes the topic: its checkpointer returns
	ckDone chan struct{} // closed by the topic's checkpointer as it returns
}

func newTopic(s *Server, tc Topic) *topic {
	t := &topic{s: s, name: tc.Name, declared: tc.Log, cfg: tc.Log, ckAt: s.streamNow()}
	t.cfg.Dir = filepath.Join(s.cfg.Root, tc.Name)
	t.ckPath = filepath.Join(s.cfg.Root, stateDir, tc.Name+".checkpoint")
	if t.cfg.FlushBytes == 0 {
		t.cfg.FlushBytes = relayFlushBytes
		if t.cfg.MaxBufferBytes == 0 {
			t.cfg.MaxBufferBytes = relayFlushBytes
		} else if t.cfg.MaxBufferBytes > 0 {
			// A buffer bound the topic set below the default stays the
			// operator's: the flush yields to it rather than quill refusing a
			// FlushBytes the topic never set.
			t.cfg.FlushBytes = min(relayFlushBytes, t.cfg.MaxBufferBytes)
		}
	}
	t.maxPayload, t.maxBatch = t.cfg.MaxPayloadBytes, t.cfg.MaxBatchBytes
	if t.maxPayload == 0 {
		t.maxPayload = quill.MaxPayloadBytes
	}
	if t.maxBatch == 0 {
		t.maxBatch = quill.DefaultMaxBatchBytes
	}
	return t
}

// failed reports whether err, or the log's own state, says the log must be
// closed and reopened.
func failed(log topicLog, err error) bool {
	return errors.Is(err, quill.ErrFailed) || errors.Is(log.Err(), quill.ErrFailed)
}

// append is the ingest path for one request (docs/protocol.md, "What the relay
// does with it").
func (t *topic) append(ctx context.Context, principal string, src netip.Addr, req *wire.AppendRequest) (wire.Ack, error) {
	now := t.s.streamNow()
	last := req.First + uint64(req.Count) - 1

	t.inflight.Add(1)
	defer t.inflight.Add(-1)
	t.arriving.Add(1)
	t.mu.Lock()
	t.arriving.Add(-1)
	log := t.log
	if log == nil {
		t.mu.Unlock()
		return wire.Ack{}, errReopening
	}
	var hwm uint64
	if st := t.table.Get(principal, req.StreamID); st != nil {
		hwm = st.HWM
		if st.Touch(now) {
			t.dirty = true // a retry that stores nothing is still use, and a checkpoint keeps it
		}
	} else if !t.table.Room(principal, now) {
		t.mu.Unlock()
		return wire.Ack{}, errStreamsFull
	}
	ack := wire.Ack{HWM: hwm}
	if hwm >= req.First {
		ack.Duplicates = min(uint64(req.Count), hwm-req.First+1)
	}
	var appendErr error
	reopen, evicted := false, false
	if hwm < last {
		// Nothing is stored unless every record to store fits the log.
		for seq, rec := range req.Records() {
			if seq > hwm && len(rec.Payload)+len(principal)+envelopeOverhead > t.maxPayload {
				t.mu.Unlock()
				return wire.Ack{}, fmt.Errorf("%w: stream sequence %d, %d bytes", errTooLarge, seq, len(rec.Payload))
			}
		}
		evictedBefore := t.table.Evicted
		reopen, appendErr = t.store(log, principal, req, hwm, now, &ack)
		evicted = t.table.Evicted != evictedBefore
		if ack.Gap > 0 {
			t.gaps++
		}
	}
	// Every record of the request is at or below the stream's last central
	// sequence now, whichever request stored it.
	var wait uint64
	if st := t.table.Get(principal, req.StreamID); st != nil {
		wait = st.LastCentral
	}
	t.mu.Unlock()

	if evicted {
		// A principal that fills its table is usually a client that starts a new
		// stream at every restart (decision 14). The line is written outside t.mu:
		// a stalled log sink must stop this request, not the topic (decision 79).
		t.s.notice(principal, "stream_evicted", "a full stream table dropped its least recently used stream", "topic", t.name)
	}
	if ack.Gap > 0 {
		// The records the stream skipped are the ones just below this request's
		// first. The line does not name the stream: the relay's views of streams
		// are the principal's own (decisions 3 and 14), and the topic's count is
		// in Stat. It is written whatever became of the request, since the gap is
		// in the table either way.
		t.s.notice(principal, "stream_gap", "stream gap recorded",
			"topic", t.name, "range", fmt.Sprintf("%d-%d", req.First-ack.Gap, req.First-1), "addr", src)
	}
	if appendErr != nil {
		if reopen {
			t.fail(log, appendErr)
		}
		return wire.Ack{}, appendErr
	}
	// One fsync should carry every request that is here. quill starts a flush
	// the moment the first Sync asks, and holds its lock through the fsync, so
	// that a request a few microseconds behind would miss this flush and wait
	// out the next. So a request lets those already queued behind it append
	// first, for up to ten sleeps of a tenth of syncLinger (ending early when
	// none is queued), and they all ask for the same flush. The loop adds the
	// nominal tenth, not the time slept, so the elapsed wait is ten timer
	// sleeps, longer than syncLinger (see its doc). Making it a deadline with a
	// clamped sleep would shorten it, and needs decision 75's measurement
	// repeated first.
	// Removing this wait changes no result and divides ingest throughput under
	// many concurrent senders on macOS, where an fsync takes about 10 ms, and
	// changes it by no more than the run-to-run spread on a 2-vCPU Linux virtual
	// machine with a flush of about 1.2 ms (decision 75);
	// TestTheSyncLingerLetsQueuedRequestsShareTheFlush fails if it is removed.
	for waited := time.Duration(0); t.arriving.Load() > 0 && waited < syncLinger; waited += syncLinger / 10 {
		time.Sleep(syncLinger / 10)
	}
	// Sync is called on the log the records were appended to, never on a log
	// opened since: a sequence means something only on the log that assigned it.
	if err := t.timedSync(ctx, log, wait); err != nil {
		if failed(log, err) {
			t.fail(log, err)
		}
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			// The client is gone, not the disk. The records stay in the log and the
			// retry is deduplicated.
			return wire.Ack{}, fmt.Errorf("%w: sync: %w", errAbandoned, err)
		}
		return wire.Ack{}, fmt.Errorf("%w: sync: %w", errStorage, err)
	}
	return ack, nil
}

// store appends the records of req above hwm as envelopes, in as many batches
// as the log's batch limit needs, and advances the table by exactly what the
// log took. The caller holds t.mu. reopen is true when the log must be reopened.
func (t *topic) store(log topicLog, principal string, req *wire.AppendRequest, hwm uint64, now int64, ack *wire.Ack) (reopen bool, err error) {
	var (
		buf      []byte
		ends     []int
		payloads [][]byte
		size     int
		first    uint64 // the stream sequence of the batch's first record
	)
	flush := func() error {
		payloads = payloads[:0]
		start := 0
		for _, end := range ends {
			payloads = append(payloads, buf[start:end:end])
			start = end
		}
		central, err := log.AppendBatch(payloads)
		if err != nil {
			// A sequence beside the error means the records may be on disk: the
			// table can no longer be trusted, and only the log can say.
			reopen = central != 0 || failed(log, err)
			if errors.Is(err, quill.ErrPayloadTooLarge) && !reopen {
				return fmt.Errorf("%w: %w", errTooLarge, err)
			}
			return fmt.Errorf("%w: append: %w", errStorage, err)
		}
		if central != t.tail+1 {
			reopen = true
			return fmt.Errorf("%w: the log assigned %d after %d: the relay is not its only writer", errStorage, central, t.tail)
		}
		st, gap := t.table.Advance(principal, req.StreamID, first, len(payloads), central, now)
		t.tail = st.LastCentral
		t.dirty = true
		if ack.Accepted == 0 {
			ack.FirstCentral, ack.Gap = central, gap
		}
		ack.Accepted += uint64(len(payloads))
		ack.LastCentral, ack.HWM = st.LastCentral, st.HWM
		buf, ends, size = buf[:0], ends[:0], 0
		return nil
	}
	for seq, rec := range req.Records() {
		if seq <= hwm {
			continue
		}
		cost := len(rec.Payload) + len(principal) + envelopeOverhead + quillBatchOverhead
		if len(ends) > 0 && size+cost > t.maxBatch {
			if err := flush(); err != nil {
				return reopen, err
			}
		}
		if len(ends) == 0 {
			first = seq
		}
		if buf == nil {
			// One allocation for the envelopes of a batch, rather than append's
			// doubling and copying for every record: what the request's records
			// weigh enveloped, never more than a batch the log takes.
			buf = make([]byte, 0, min(req.RecordBytes()+req.Count*(len(principal)+envelopeOverhead), t.maxBatch))
		}
		buf, err = envelope.Append(buf, &envelope.Envelope{
			Principal: principal, StreamID: req.StreamID, StreamSeq: seq, SourceAt: rec.SourceAt, Payload: rec.Payload,
		})
		if err != nil { // the principal is not a name: the caller's bug, not the client's
			return false, fmt.Errorf("%w: %w", errStorage, err)
		}
		ends = append(ends, len(buf))
		size += cost
	}
	err = flush()
	return reopen, err
}

// fail takes a failed log out of service and starts reopening it. Requests get
// errReopening until the reopen has rebuilt the stream table from the log.
func (t *topic) fail(log topicLog, cause error) {
	t.mu.Lock()
	if t.log != log { // another request saw the same failure first
		t.mu.Unlock()
		return
	}
	t.log = nil
	t.reopens++
	t.mu.Unlock()
	t.dropLeases()
	t.s.log.Error("topic log failed; reopening", "topic", t.name, "cause", cause)
	t.s.bg.Add(1)
	go func() {
		defer t.s.bg.Done()
		if err := log.Close(); err != nil {
			t.s.log.Warn("closing the failed topic log", "topic", t.name, "err", err)
		}
		for wait := 50 * time.Millisecond; ; wait = min(2*wait, 5*time.Second) {
			err := t.load()
			if err == nil {
				t.s.log.Info("topic log reopened", "topic", t.name)
				return
			}
			if errors.Is(err, errClosed) {
				return // the topic was removed, or the relay closed, meanwhile
			}
			t.s.log.Warn("reopening the topic log", "topic", t.name, "err", err, "retry_in", wait)
			select {
			case <-t.s.ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}()
}

// startCheckpointer starts the topic's checkpointer, once the topic is
// registered. It runs until the relay closes or a reload removes the topic, in
// s.bg, so that Close waits for it.
func (t *topic) startCheckpointer() {
	t.ckStop, t.ckDone = make(chan struct{}), make(chan struct{})
	t.s.bg.Add(1)
	go t.checkpointer()
}

// checkpointer writes the topic's checkpoint once per interval if its table
// changed, and takes its log out of service if the log failed while idle. Each
// topic has its own, so a topic whose log is in a stalled fsync holds up only
// its own checkpoint and watch.
func (t *topic) checkpointer() {
	defer t.s.bg.Done()
	defer close(t.ckDone)
	tick := time.NewTicker(t.s.cfg.CheckpointInterval)
	defer tick.Stop()
	for {
		select {
		case <-t.s.ctx.Done():
			return
		case <-t.ckStop:
			return
		case <-tick.C:
			t.checkpoint()
			t.watch()
		}
	}
}

// checkpoint writes the topic's checkpoint if its table changed, and logs a
// failure. The log alone decides what was stored; the checkpoint also keeps
// the marks of use, the progress of expiry and a reset no record has followed,
// so a failed write is a cost the topic reports (CheckpointFailing, decision 42).
func (t *topic) checkpoint() {
	if err := t.checkpointNow(); err != nil {
		t.s.log.Warn("checkpoint not written", "topic", t.name, "err", err)
	}
}

// noteExpired says that a checkpoint forgot streams, which a retry of is stored
// again and which nothing else in the relay's output accounts for. There is no
// budget: a checkpoint that expires anything is rare, and each is one line.
// The caller does not hold t.mu: a stalled log sink must not stop the topic
// (decision 79).
func (t *topic) noteExpired(e streams.Expiry) {
	if e.N == 0 {
		return
	}
	t.s.log.Warn("a checkpoint forgot streams unused for stream_ttl; a retry for one is stored again",
		"topic", t.name, "expired", e.N, "oldest_idle", time.Duration(e.OldestIdle)*time.Second)
}

// watch takes the topic's log out of service if quill has failed it with no
// request in flight: its own maintenance can (a lost lock found by the
// retention pass), and until something looks, Stat and head would report the
// topic healthy. Err waits on quill's lock, so it is called outside t.mu.
func (t *topic) watch() {
	t.mu.Lock()
	log := t.log
	t.mu.Unlock()
	if log == nil {
		return
	}
	if err := log.Err(); errors.Is(err, quill.ErrFailed) {
		t.fail(log, err)
	}
}

// checkpointNow writes the topic's checkpoint if its table changed. The
// snapshot is taken under the lock as of the last sequence assigned, and
// written only once that sequence is durable, so the file never says more than
// the log.
func (t *topic) checkpointNow() error {
	t.ckmu.Lock()
	defer t.ckmu.Unlock()
	t.mu.Lock()
	log := t.log
	if log == nil || !t.dirty {
		if log != nil {
			t.ckAt = t.s.streamNow() // nothing changed since the last write: the file is current
		}
		t.mu.Unlock()
		if log == nil {
			return errReopening
		}
		return nil
	}
	now := t.s.streamNow()
	ck, expiry := t.table.Snapshot(t.logID, t.tail, now, int64(t.s.cfg.StreamTTL/time.Second))
	t.dirty = false
	t.mu.Unlock()
	t.noteExpired(expiry)

	err := log.Sync(t.s.ctx, ck.CentralSeq)
	if err == nil {
		err = writeCheckpoint(t.ckPath, &ck)
	} else if failed(log, err) {
		t.fail(log, err)
	}
	t.mu.Lock()
	if err != nil {
		t.dirty = true
	} else {
		t.ckAt = now
	}
	t.ckFail = err != nil
	t.mu.Unlock()
	return err
}

// checkpointState says whether the last attempt to write the topic's
// checkpoint failed, and how long it is since the file was known to hold the
// table.
func (t *topic) checkpointState() (age time.Duration, failing bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.checkpointStateLocked()
}

func (t *topic) checkpointStateLocked() (age time.Duration, failing bool) {
	return time.Duration(max(t.s.streamNow()-t.ckAt, 0)) * time.Second, t.ckFail
}

// close writes the final checkpoint and closes the log. The checkpoint is
// written only if the log's last flush succeeded.
func (t *topic) close() error {
	t.mu.Lock()
	log := t.log
	t.log, t.closed = nil, true
	if log == nil {
		t.mu.Unlock()
		return nil
	}
	ck, expiry := t.table.Snapshot(t.logID, t.tail, t.s.streamNow(), int64(t.s.cfg.StreamTTL/time.Second))
	t.mu.Unlock()
	t.noteExpired(expiry)
	t.dropLeases()
	if err := log.Close(); err != nil {
		return err
	}
	// ckmu, not mu: a checkpoint write in flight finishes first, and the lock
	// order is ckmu then mu.
	t.ckmu.Lock()
	err := writeCheckpoint(t.ckPath, &ck)
	t.ckmu.Unlock()
	if err != nil {
		t.s.log.Warn("checkpoint not written", "topic", t.name, "err", err)
	}
	return nil
}

// dedupIncomplete reports whether the dedup table lost streams recently enough that a
// replay inside StreamTTL may duplicate. It takes t.mu and never the log's lock.
func (t *topic) dedupIncomplete() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.dedupIncompleteLocked()
}

// dedupIncompleteLocked is dedupIncomplete for a caller holding t.mu.
func (t *topic) dedupIncompleteLocked() bool {
	at := t.table.IncompleteAt
	return at != 0 && t.s.streamNow()-at < int64(t.s.cfg.StreamTTL/time.Second)
}

// forgotten is how many streams the table has dropped to make room and as
// unused for StreamTTL, since the log was last opened.
func (t *topic) forgotten() (evicted, expired uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.table.Evicted, t.table.Expired
}

// noteGap records that a read met the gap from..to. Quill lists a log's holes
// once, when it opens the log, so a segment that vanishes or is damaged under
// the running relay is a 416 to every read of it and in no list: unless the log
// lists the range already, the topic is marked, and stat says that its holes
// are unknown until the log is opened again. A range wholly below the log's
// first retained sequence is retention, not a hole, and marks nothing.
func (t *topic) noteGap(from, to uint64) {
	t.mu.Lock()
	log := t.log
	t.mu.Unlock()
	if log == nil {
		return
	}
	st, err := log.Stat()
	if err != nil {
		return
	}
	if to < st.First {
		// Wholly below the first retained sequence: retention expired it (quill's
		// refusal of a read below the first record), which is no hole and no lie of
		// the list. The first retained sequence only grows, so a gap that was at or
		// above it when it was met and is below it now was expired meanwhile.
		return
	}
	for _, h := range st.Holes {
		if h.From <= from && to <= h.To {
			return
		}
	}
	t.mu.Lock()
	if t.log == log { // not a log that was replaced meanwhile
		t.unknown = true
	}
	t.mu.Unlock()
}

// holesUnknown reports whether a read met a gap the log's list of holes lacks.
func (t *topic) holesUnknown() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.unknown
}

// reopenCount is how many times the topic's log failed and was taken out of
// service, since the relay began serving the topic.
func (t *topic) reopenCount() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reopens
}

// statLocked is the part of the topic's statistics that needs t.mu and, for
// Log, the log's lock, which quill's flush holds through an fsync: it can wait
// as long as a disk stalls, so only the probe calls it.
func (t *topic) statLocked() TopicStat {
	t.mu.Lock()
	defer t.mu.Unlock()
	st := TopicStat{Reopening: t.log == nil, Reopens: t.reopens}
	st.DedupIncomplete = t.dedupIncompleteLocked()
	st.Streams, st.Evicted, st.Expired = t.table.Len(), t.table.Evicted, t.table.Expired
	st.Gaps = t.gaps
	st.HolesUnknown = t.unknown
	st.CheckpointAge, st.CheckpointFailing = t.checkpointStateLocked()
	st.Resets = slices.Clone(t.resets)
	if t.log != nil {
		st.Log, _ = t.log.Stat()
	}
	return st
}
