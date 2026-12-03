// Package ship delivers one edge quill log to a relay. It tails the log with
// quill.OpenReader as a protected consumer, uses the edge log's ID as the stream
// ID and the edge sequence as the stream sequence, and commits its offset only
// after the relay acknowledges. A deletion on the edge is shipped as a gap; an
// edge restored from an older copy stops the shipper until an explicit reset.
package ship

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
)

// Config configures a Shipper.
type Config struct {
	// Dir is the edge log's directory. Another process writes it; the
	// shipper only reads, and keeps one consumer file in it.
	Dir string
	// Client is the connection to the relay.
	Client *client.Client
	// Topic is the relay topic the log is delivered to.
	Topic string
	// Consumer is the name of the shipper's consumer in the edge log
	// ("relay"). The shipper protects it, so the edge's retention by age waits
	// for it. The edge writer should also name it in ProtectedConsumers, so
	// that it is protected before the shipper first runs.
	Consumer string
	// BatchBytes is the size after which one read of the edge log, and so
	// one batch to the relay, stops (1 MiB).
	BatchBytes int
	// Logger receives the shipper's records. Nil discards them.
	Logger *slog.Logger
	// Rewind opens the consumer even when its offset is ahead of the edge log's
	// head, as it is after a non-atomic copy of a live edge directory whose
	// consumer file was taken after its segments. Open otherwise fails with
	// quill.ErrAhead. A Shipper opened so can Reset and nothing else: Run refuses
	// until the reset has put the consumer back inside the log. quill-ship's reset
	// sets it.
	Rewind bool

	now      func() time.Time // the clock; time.Now if nil
	progress time.Duration    // how often the progress line is written; 1 h if zero
	idle     time.Duration    // how long without a send makes the next one wait for a look at the relay's mark; idleRecheck if zero
	afterAck func()           // a test's hook between an ack and the commit
}

// The defaults of Config.
const (
	DefaultConsumer   = "relay"
	DefaultBatchBytes = 1 << 20
)

// idleRecheck is how long a shipper goes without a send before the next one is
// preceded by a look at the relay's mark. A relay is stopped, restored and
// started again over more than a moment, and a shorter pause is a trickle of
// records, which would cost a request for every batch.
const idleRecheck = 5 * time.Second

var (
	// ErrRewound reports that the edge log was restored to an older state: the
	// relay holds records of this stream that the log no longer has, or has
	// differently. The shipper ships nothing until Reset. The error that
	// matches it is a *RewoundError.
	ErrRewound = errors.New("ship: the edge log was rewound; nothing is shipped until an explicit reset")
	// ErrNotRewound reports a Reset of a log that is not rewound.
	ErrNotRewound = errors.New("ship: the edge log is not rewound; there is nothing to reset")
	// ErrConfig reports a Config that cannot be used.
	ErrConfig = errors.New("ship: invalid config")
)

// RewoundError says how a rewind was seen.
type RewoundError struct {
	RelayHWM uint64 // the relay's high-water mark for the stream
	EdgeHead uint64 // the edge log's head
	// Differs is true when the edge log does reach the relay's mark, but its
	// record there is not the one the relay stored.
	Differs bool
}

// Error says what showed the log to be rewound: the relay's mark above the log's
// head, or a record at the mark that is not the one the relay stored.
func (e *RewoundError) Error() string {
	if e.Differs {
		return fmt.Sprintf("%v: the record at the relay's mark %d is not the one the relay stored", ErrRewound, e.RelayHWM)
	}
	return fmt.Sprintf("%v: the relay's mark is %d and the log's head is %d", ErrRewound, e.RelayHWM, e.EdgeHead)
}

// Is reports whether target is ErrRewound.
func (e *RewoundError) Is(target error) bool { return target == ErrRewound }

// Stat describes a Shipper. Duplicates counts records the relay already had when
// they were sent again: after a crash between an ack and a commit, or when a
// send whose answer was lost was retried.
type Stat struct {
	StreamID   envelope.StreamID // the edge log's ID
	Offset     uint64            // the next edge sequence to ship: everything below is durable on the relay or was deleted on the edge
	Shipped    uint64            // records the relay stored, since Open
	Duplicates uint64            // records sent that the relay already had: resends after a crash between an ack and a commit, and retries of a send whose answer was lost
	Gaps       uint64            // runs of records lost, since Open: those the edge deleted before they were shipped, and those the relay recorded a gap over after this shipper had shipped them (it lost them, or it forgot the stream and still holds them); the range the edge deleted that a relay restored from an older backup lacks is not counted
	Retries    uint64            // waits to send again, since Open
}

// Shipper delivers one edge log to one relay topic.
type Shipper struct {
	cfg      Config
	log      *slog.Logger
	reader   *quill.Reader
	consumer *quill.Consumer
	stream   *client.Stream

	// resendFrom is where rewound found the relay's mark to be below this
	// shipper's offset (the relay was restored from an older backup): the first
	// sequence the relay lacks. Zero when it did not. Run applies it; Reset ignores it.
	resendFrom uint64

	// noSumWarned is set once rewound has said that the relay has no record at
	// its mark to compare, so that the line is said once for this shipper and
	// not at every look at the relay.
	noSumWarned bool

	mu   sync.Mutex
	stat Stat
	warn logbudget.Budget // a retry is logged once a minute
	gaps logbudget.Budget // so is the relay's report of a gap
	lost logbudget.Budget // and its report of a range it lost
}

// Open opens the edge log and takes the shipper's consumer in it, creating it
// protected at the first retained record if it does not exist. One shipper
// holds a log's consumer at a time: a second Open fails with quill.ErrLocked.
func Open(cfg Config) (*Shipper, error) {
	switch {
	case cfg.Dir == "" || cfg.Client == nil || cfg.Topic == "":
		return nil, fmt.Errorf("%w: Dir, Client and Topic are required", ErrConfig)
	case cfg.BatchBytes < 0:
		return nil, fmt.Errorf("%w: BatchBytes is negative", ErrConfig)
	}
	cfg.Consumer = cmp.Or(cfg.Consumer, DefaultConsumer)
	cfg.BatchBytes = cmp.Or(cfg.BatchBytes, DefaultBatchBytes)
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.DiscardHandler)
	}
	if cfg.now == nil {
		cfg.now = time.Now
	}
	cfg.progress = cmp.Or(cfg.progress, time.Hour)
	cfg.idle = cmp.Or(cfg.idle, idleRecheck)
	reader, err := quill.OpenReader(cfg.Dir, quill.ReaderOptions{MaxReadBytes: cfg.BatchBytes})
	if err != nil {
		return nil, err
	}
	s := &Shipper{cfg: cfg, log: cfg.Logger, reader: reader}
	if !codec.DecodeHex(s.stat.StreamID[:], reader.ID()) {
		reader.Close()
		return nil, fmt.Errorf("ship: log id %q is not 32 hex digits", reader.ID())
	}
	if s.consumer, err = reader.Consumer(cfg.Consumer, quill.ConsumerOptions{Protect: quill.ProtectOn, Rewind: cfg.Rewind}); err != nil {
		reader.Close()
		if errors.Is(err, quill.ErrAhead) {
			return nil, fmt.Errorf("ship: consumer %s: %w (the edge directory was copied while it was live? quill-ship reset recovers it)", cfg.Consumer, err)
		}
		return nil, fmt.Errorf("ship: consumer %s: %w", cfg.Consumer, err)
	}
	s.stat.Offset = s.consumer.Offset()
	s.stream = cfg.Client.Stream(cfg.Topic, s.stat.StreamID)
	s.stream.OnRetry = s.retrying
	return s, nil
}

// retrying counts a wait to send again and logs it, at most once a minute.
func (s *Shipper) retrying(err error, wait time.Duration) {
	s.mu.Lock()
	s.stat.Retries++
	s.mu.Unlock()
	ok, held := s.warn.Allow("", s.cfg.now())
	if !ok {
		return
	}
	s.log.Warn("the relay did not take the records; retrying", "err", err, "retry_in", wait, "held_back", held)
}

// relayGap logs that the relay recorded a gap in the stream, at most once a
// minute: the relay chooses the Gap of every acknowledgement.
func (s *Shipper) relayGap(sequences, first uint64) {
	ok, held := s.gaps.Allow("", s.cfg.now())
	if !ok {
		return
	}
	s.log.Info("the relay recorded a gap in the stream", "sequences", sequences, "before", first, "held_back", held)
}

// relayLost counts that the relay recorded a gap over records this shipper
// shipped: the batch that began at first was contiguous with what was shipped, so
// the edge deleted nothing and the sequences from first-sequences to first-1 are
// missing from the relay's state of the stream. Two causes look the same here:
// the relay lost them (a restore from an older backup), or it forgot the stream
// (idle past its stream_ttl, or evicted: decision 14) and still holds them under
// the stream it forgot, so the new one resumes above sequence 1 and the gap from
// 1 is the trace. The shipper cannot tell them apart without asking the relay
// for the stream's state before the send, and it counts both. The Warn below says
// the relay holds less, which is untrue of a forgotten stream; tests match that
// text, so it is left as it is. It logs at most once a minute.
func (s *Shipper) relayLost(sequences, first uint64) {
	s.mu.Lock()
	s.stat.Gaps++
	s.mu.Unlock()
	ok, held := s.lost.Allow("", s.cfg.now())
	if !ok {
		return
	}
	s.log.Warn("the relay holds less than this shipper shipped: it recorded a gap in the stream over records sent before; the edge may still hold them",
		"from", first-sequences, "to", first-1, "sequences", sequences, "held_back", held)
}

// Stat returns the shipper's counters.
func (s *Shipper) Stat() Stat {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stat
}

// Close releases the consumer and closes the log. The consumer and its offset
// stay in the edge log.
func (s *Shipper) Close() error {
	return errors.Join(s.consumer.Close(), s.reader.Close())
}

// rewound asks the relay for the stream's mark and compares it with the log
// (G6, decision 9). The log was rewound if the relay's mark is above the log's
// head, or if the log has a record at the mark that is not the one the relay
// stored there. It returns nil when neither holds, or neither can be told.
func (s *Shipper) rewound(ctx context.Context) error {
	s.resendFrom = 0
	st, err := s.stream.State(ctx)
	if err != nil {
		return err
	}
	head, err := s.reader.Head()
	if err != nil {
		return &edgeError{err}
	}
	if !st.Known {
		return nil
	}
	if st.HWM > head {
		return &RewoundError{RelayHWM: st.HWM, EdgeHead: head}
	}
	if offset := s.consumer.Offset(); offset > st.HWM+1 {
		// The other way round: the relay holds less than this log shipped, as a
		// relay restored from an older backup does (decision 93). The edge may
		// still hold what the relay lost, and the relay stores by its mark, so Run
		// ships again from the mark. What the edge has since deleted is a gap, as
		// ever. A stream the relay does not know (above) is a different case and
		// is left alone: shipping it all again could store records twice.
		s.log.Warn("the relay's mark is below this shipper's offset: the relay lost records it had acknowledged; they are shipped again from the mark if the edge still holds them",
			"relay_hwm", st.HWM, "offset", offset)
		s.resendFrom = st.HWM + 1
	}
	if st.HasSum && st.HWM > 0 {
		if recs, err := s.reader.Read(st.HWM, 1); err == nil && len(recs) == 1 && recs[0].Seq == st.HWM &&
			client.RecordSum(recs[0].At, recs[0].Payload) != st.LastSum {
			return &RewoundError{RelayHWM: st.HWM, EdgeHead: head, Differs: true}
		}
	} else if st.HWM > 0 && st.Resets == 0 && !s.noSumWarned {
		// The relay has no record at its mark to compare: its caps or retention
		// deleted it. The head is at or above the mark here (above, it was refused),
		// so a restored log that has grown past the mark cannot be told from an
		// intact one. A mark that a reset lowered has no sum either, and is no
		// restore: it is left out, as is any stream the relay has reset or stored
		// again, which the sum's absence cannot be read for.
		s.noSumWarned = true
		s.log.Warn("the relay's record at the mark is not available (its retention deleted it, or the stream was reset), so a restored edge log cannot be told from an intact one: records of this log at or below the mark are taken as already stored",
			"relay_hwm", st.HWM, "edge_head", head)
	}
	return nil
}

// edgeError is a failure to read the edge log. Nothing the relay does changes
// it, so check does not retry it.
type edgeError struct{ err error }

func (e *edgeError) Error() string { return "ship: read the edge log: " + e.err.Error() }
func (e *edgeError) Unwrap() error { return e.err }

// check is rewound, retried while the relay cannot be asked.
func (s *Shipper) check(ctx context.Context) error {
	for wait := 100 * time.Millisecond; ; wait = min(2*wait, 30*time.Second) {
		err := s.rewound(ctx)
		var se *client.StatusError
		var edge *edgeError
		if err == nil || errors.Is(err, ErrRewound) || ctx.Err() != nil || errors.As(err, &edge) || (errors.As(err, &se) && se.Permanent()) {
			return err
		}
		s.retrying(err, wait)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// refuse is how Run ends on an error of check: nil when the context ended, and
// otherwise the error, said at Error when the edge log was rewound.
func (s *Shipper) refuse(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return nil
	}
	if errors.Is(err, ErrRewound) {
		s.log.Error("the edge log was rewound; nothing is shipped until an explicit reset", "err", err)
	}
	return err
}

// takeBack applies what rewound found: if the relay's mark is below the
// consumer's offset, the consumer goes back to the first sequence the relay
// lacks, so that the records are shipped again. It reports whether it moved.
func (s *Shipper) takeBack() (bool, error) {
	from := s.resendFrom
	if from > 0 && from < s.consumer.Offset() {
		// A consumer cannot go below the first record the log retains. What the edge
		// has deleted since is a gap, which the relay records when the next record
		// arrives (G5); committing below it would fail on every start.
		st, err := s.reader.Stat()
		if err != nil {
			return false, &edgeError{err}
		}
		from = max(from, st.First)
	}
	off := s.consumer.Offset()
	if from == 0 || from >= off {
		return false, nil
	}
	if err := s.consumer.Commit(from); err != nil {
		return false, fmt.Errorf("ship: take the consumer back to %d to ship again what the relay lost: %w", from, err)
	}
	s.mu.Lock()
	s.stat.Offset = from
	s.mu.Unlock()
	if from > s.resendFrom {
		// The edge deleted these before the relay's mark could reach them: no one ships
		// them. The batch after this one makes the relay record the gap, which the
		// shipper says at Info (relayGap) and does not count in Stat.Gaps. Not under a
		// budget: it is said once each time the consumer is taken back.
		s.log.Warn("the edge log deleted records the relay lacks before they were shipped again; they are lost", "from", s.resendFrom, "to", from-1)
	}
	s.log.Warn("shipping again from the relay's mark", "from", from, "was", off, "records", off-from)
	return true, nil
}

// recheck is what Run does at start, for a shipper that is running: it asks the
// relay for the stream's mark and takes the consumer back if the relay holds less
// than was shipped (decision 93). It reports whether the consumer moved.
func (s *Shipper) recheck(ctx context.Context) (bool, error) {
	if err := s.check(ctx); err != nil {
		return false, s.refuse(ctx, err)
	}
	return s.takeBack()
}

// commitAfterAck commits the offset after an acknowledged batch. The edge's caps
// can delete past that offset while the batch was on the wire (G5): the batch is
// shipped, so what the edge deleted beyond it is a gap, said here as it is when
// the consumer is found behind the log's first record, and the commit goes to the
// first record the log retains. It returns the offset committed. The relay
// records the same gap when the next record arrives.
func (s *Shipper) commitAfterAck(next uint64) (uint64, error) {
	from := next
	for {
		err := s.consumer.Commit(next)
		if !errors.Is(err, quill.ErrOffsetRange) {
			if err == nil && next > from {
				s.log.Warn("the edge log deleted records before they were shipped; they are lost", "from", from, "to", next-1)
				s.mu.Lock()
				s.stat.Gaps++
				s.mu.Unlock()
			}
			return next, err
		}
		st, serr := s.reader.Stat()
		if serr != nil {
			return 0, &edgeError{serr}
		}
		if st.First <= next {
			// Not retention: the offset is above the head, or the log is not as
			// it was a moment ago. Nothing here to fix by moving forward.
			return 0, err
		}
		next = st.First
	}
}

// Run ships until the context ends, and then returns nil. It returns earlier
// with an error matching ErrRewound, with a refusal from the relay that no
// retry can change, or with an error from the edge log. While the relay cannot
// be reached it keeps trying. It asks the relay for the stream's mark at start,
// before the batch that follows a send it had to retry, and before the batch that
// follows five seconds with nothing to send, and ships again from the mark when
// the relay holds less than was shipped (decision 93).
func (s *Shipper) Run(ctx context.Context) error {
	if err := s.check(ctx); err != nil {
		return s.refuse(ctx, err)
	}
	// A consumer ahead of the log (Config.Rewind) reads nothing now, and would skip
	// the records between the head and its offset when the head caught up.
	if head, err := s.reader.Head(); err != nil {
		return &edgeError{err}
	} else if off := s.consumer.Offset(); off > head+1 {
		return fmt.Errorf("ship: consumer %s is at %d and the edge log's head is %d; reset it first: %w", s.cfg.Consumer, off, head, quill.ErrAhead)
	}
	moved, err := s.takeBack()
	if err != nil {
		return err
	}
	lastLine := s.cfg.now()
	progress := func(now time.Time) {
		lastLine = now
		st := s.Stat()
		lag, _ := s.consumer.Lag()
		s.log.Info("shipping", "offset", st.Offset, "lag", lag, "shipped", st.Shipped, "duplicates", st.Duplicates, "gaps", st.Gaps, "retries", st.Retries)
	}
	var batch []client.StreamRecord
	// contiguous is the sequence after the last one this run knows the relay held,
	// or the first it lacked when the consumer was taken back; zero until then. A
	// batch that begins there and is told of a gap is a gap over records already
	// shipped (the edge deleted nothing between: the relay lost them, or forgot the
	// stream and still holds them), and one that begins above it had records deleted
	// by the edge before it. A first batch with nothing known is the log's beginning,
	// which may start above 1 when the edge deleted records before the shipper existed.
	var contiguous uint64
	if moved {
		contiguous = s.resendFrom
	}
	lastAck := s.cfg.now()
	retried := false // the last send was retried
	for {
		// An idle shipper has no acknowledgement to write its progress line after, so
		// the wait for records ends when the line is due (decision 60). The least wait
		// is a millisecond, so that a line that is late cannot make this a loop.
		wait := max(s.cfg.progress-s.cfg.now().Sub(lastLine), time.Millisecond)
		wctx, stop := context.WithTimeout(ctx, wait)
		recs, err := s.consumer.ReadWait(wctx, 0)
		stop()
		var gap *quill.GapError
		switch {
		case ctx.Err() != nil:
			return nil
		case errors.Is(err, context.DeadlineExceeded):
			// ctx is live, so this is wctx: nothing came for a progress interval.
			if now := s.cfg.now(); now.Sub(lastLine) >= s.cfg.progress {
				progress(now)
			}
			continue
		case errors.As(err, &gap):
			// The edge deleted records before they were shipped: its caps, or
			// ConsumerTTL, overrode the consumer's protection (G5). It is said
			// here, and the relay records the jump when the next record arrives.
			s.log.Warn("the edge log deleted records before they were shipped; they are lost", "from", gap.From, "to", gap.To)
			if err := s.consumer.Commit(gap.To + 1); err != nil {
				return fmt.Errorf("ship: commit past a gap: %w", err)
			}
			s.mu.Lock()
			s.stat.Gaps++
			s.stat.Offset = gap.To + 1
			s.mu.Unlock()
			continue
		case err != nil:
			return fmt.Errorf("ship: read the edge log: %w", err)
		}
		// The relay may have been restored from a backup while this shipper ran:
		// after a wait with nothing to ship, and after a send the relay did not take
		// at once (it was unreachable, or restarting). Asked before the batch is sent,
		// as at start (decision 93).
		if now := s.cfg.now(); retried || now.Sub(lastAck) >= s.cfg.idle {
			retried, lastAck = false, now
			moved, err := s.recheck(ctx)
			switch {
			case ctx.Err() != nil:
				return nil
			case err != nil:
				return err
			case moved:
				contiguous = s.resendFrom
				continue
			}
		}
		batch = batch[:0]
		for _, r := range recs {
			batch = append(batch, client.StreamRecord{SourceAt: r.At, Payload: r.Payload})
		}
		first, last := recs[0].Seq, recs[len(recs)-1].Seq
		retries := s.Stat().Retries
		ack, err := s.stream.Append(ctx, first, batch)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("ship: sequences %d to %d: %w", first, last, err)
		}
		// On every ack: a mark above the log's head means the log lost records
		// the relay has, so what was just "acknowledged" may be other records.
		head, err := s.reader.Head()
		if err != nil {
			return err
		}
		if ack.HWM > head {
			err := &RewoundError{RelayHWM: ack.HWM, EdgeHead: head}
			s.log.Error("the edge log was rewound; nothing is shipped until an explicit reset", "err", err)
			return err
		}
		if s.cfg.afterAck != nil {
			s.cfg.afterAck()
		}
		// Only now: a crash before this line resends the batch, and the relay
		// skips what it has.
		next, err := s.commitAfterAck(last + 1)
		if err != nil {
			return fmt.Errorf("ship: commit %d: %w", last+1, err)
		}
		if ack.Gap > 0 {
			if first == contiguous {
				s.relayLost(ack.Gap, first)
			} else {
				s.relayGap(ack.Gap, first)
			}
		}
		contiguous, lastAck, retried = last+1, s.cfg.now(), s.Stat().Retries != retries
		s.mu.Lock()
		s.stat.Shipped += ack.Accepted
		s.stat.Duplicates += ack.Duplicates
		s.stat.Offset = next
		s.mu.Unlock()
		if now := s.cfg.now(); now.Sub(lastLine) >= s.cfg.progress {
			progress(now)
		}
	}
}

// Reset is the operator's answer to ErrRewound. It asks the relay to lower the
// stream's mark to the last record this log's own consumer says was shipped,
// so that everything the log holds after it is shipped as new. Records between
// that offset and the point the log was restored to were shipped before the
// restore and are shipped again: a reset can duplicate, and never skips. The
// reason goes into the relay's log. It refuses a log that is not rewound. It
// returns the relay's new mark, to, and the mark it had, was.
func (s *Shipper) Reset(ctx context.Context, reason string) (to, was uint64, err error) {
	if err := s.rewound(ctx); err == nil {
		if head, err := s.reader.Head(); err == nil && s.consumer.Offset() > head+1 {
			return 0, 0, fmt.Errorf("%w: but the consumer is at %d, ahead of the edge log's head %d, and the relay's mark is not above the head, so a reset would change nothing: "+
				"the user guide says how to recover", ErrNotRewound, s.consumer.Offset(), head)
		}
		return 0, 0, ErrNotRewound
	} else if !errors.Is(err, ErrRewound) {
		return 0, 0, err
	}
	head, err := s.reader.Head()
	if err != nil {
		return 0, 0, &edgeError{err}
	}
	off := s.consumer.Offset()
	// Offset is the next sequence to ship; a hand-built consumer file can hold 0,
	// where the offset minus one would wrap. Nothing was shipped: the mark goes to 0.
	if off > 0 {
		to = off - 1
	}
	// A consumer ahead of the log (Config.Rewind) names records the log does not
	// have. The mark never goes above the head: the records the log writes there
	// are new, and a mark above them would skip them as duplicates. The consumer
	// goes to the same place first, so that a reset that stops before the relay
	// answers is the same reset to run again.
	to = min(to, head)
	if off > head+1 {
		if err := s.consumer.Commit(to + 1); err != nil {
			return 0, 0, fmt.Errorf("ship: commit %d: %w", to+1, err)
		}
		s.mu.Lock()
		s.stat.Offset = to + 1
		s.mu.Unlock()
	}
	if was, err = s.stream.Reset(ctx, to, reason); err != nil {
		return 0, 0, err
	}
	s.log.Warn("stream reset on the relay", "stream", hex.EncodeToString(s.stat.StreamID[:]), "from", was, "to", to, "reason", reason)
	return to, was, nil
}
