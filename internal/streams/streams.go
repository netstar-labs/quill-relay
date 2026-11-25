// Package streams is the relay's stream table for one topic: a high-water mark
// and the recorded gaps per (principal, stream ID), bounded per principal, with
// idle eviction. It is checkpointed to a file that is only a lower bound on what
// the log says (it also keeps the marks of use, the progress of expiry and a reset
// no record has followed), and is rebuilt by folding the topic's log forward from
// that checkpoint.
//
// A Table is not safe for concurrent use: the topic's lock covers it.
package streams

import (
	"bytes"
	"maps"
	"slices"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Stream is one stream's state. The embedded fields are what a checkpoint keeps,
// LastUsed, when a request last named the stream, among them: eviction goes by it.
type Stream struct {
	wire.Stream
}

// Table holds every stream of one topic.
type Table struct {
	limit int   // streams per principal
	idle  int64 // seconds a stream must be unused before a new one may take its place

	byPrincipal map[string]map[envelope.StreamID]*Stream
	n           int

	// victims caches, per principal, the least recently used stream and its
	// LastUsed when it was found, so that a request for a new stream at the limit
	// does not scan the principal's table each time. An entry is trusted while
	// the stream is still in the table and its LastUsed is the one cached: no
	// other stream's LastUsed falls (Touch only raises it and Load drops the
	// cache), and Advance drops the entry whenever it creates a stream, so
	// nothing else can have become older.
	victims map[string]victim

	// IncompleteAt is when a rebuild last met a gap in the log, Unix seconds, so
	// that streams may be missing from the table; 0 if never.
	IncompleteAt int64
	// Evicted counts streams dropped to make room, and Expired those dropped as
	// idle past the TTL, which Snapshot does and Get does not. A retry for such a
	// stream is stored again once it has been dropped.
	Evicted, Expired uint64
}

// New returns an empty table that keeps at most limit streams per principal and
// lets a new stream replace one unused for idleSeconds.
func New(limit int, idleSeconds int64) *Table {
	return &Table{limit: limit, idle: idleSeconds, byPrincipal: map[string]map[envelope.StreamID]*Stream{}}
}

// Len is the number of streams.
func (t *Table) Len() int { return t.n }

// Get returns the stream, or nil if the table does not hold it.
func (t *Table) Get(principal string, id envelope.StreamID) *Stream {
	return t.byPrincipal[principal][id]
}

// Touch records that a request named s at now, so it is not idle. It reports
// whether that changed what a checkpoint holds.
func (s *Stream) Touch(now int64) bool {
	if now <= s.LastUsed {
		return false
	}
	s.LastUsed = now
	return true
}

// victim is a cached least recently used stream and the LastUsed it had.
type victim struct {
	s    *Stream
	used int64
}

// before reports whether a is used less recently than b: the order oldest takes.
func before(a, b *Stream) bool {
	return a.LastUsed < b.LastUsed || (a.LastUsed == b.LastUsed && bytes.Compare(a.ID[:], b.ID[:]) < 0)
}

// oldest returns the least recently used stream of one principal's table by a
// scan; the table's own oldest is the one to call.
func oldest(of map[envelope.StreamID]*Stream) *Stream {
	var v *Stream
	for _, s := range of {
		if v == nil || before(s, v) {
			v = s
		}
	}
	return v
}

// cached returns the principal's cached victim if it can still be trusted.
func (t *Table) cached(principal string, of map[envelope.StreamID]*Stream) (victim, bool) {
	c, ok := t.victims[principal]
	return c, ok && of[c.s.ID] == c.s && c.s.LastUsed == c.used
}

// oldest returns the principal's least recently used stream, or nil if it has
// none, scanning only when the cache cannot be trusted.
func (t *Table) oldest(principal string, of map[envelope.StreamID]*Stream) *Stream {
	if c, ok := t.cached(principal, of); ok {
		return c.s
	}
	v := oldest(of)
	if v != nil {
		if t.victims == nil {
			t.victims = map[string]victim{}
		}
		t.victims[principal] = victim{v, v.LastUsed}
	}
	return v
}

// Room reports whether a new stream of principal can be admitted at now: the
// principal is under its limit, or its least recently used stream has been
// unused for the idle period. It changes nothing the table reports.
func (t *Table) Room(principal string, now int64) bool {
	of := t.byPrincipal[principal]
	return len(of) < t.limit || now-t.oldest(principal, of).LastUsed >= t.idle
}

// Advance folds n consecutive records of a stream into the table: stream
// sequences first … first+n−1, stored at central sequences central …
// central+n−1 at time at. It is the one rule for the live path and for a rebuild:
//
//   - a first sequence above the mark + 1 is a gap, and is recorded;
//   - a first sequence at or below the mark is a reset seen in the log (it
//     cannot come from the live path, which stores nothing at or below the mark);
//   - the mark becomes the last sequence either way.
//
// A stream the table does not hold is created. If its principal is at the
// limit, the principal's least recently used stream makes room: the caller of
// the live path has checked Room, so that stream is idle, and a rebuild replays
// records the live path already admitted. It returns the stream and the number
// of sequences in the gap, 0 if none.
func (t *Table) Advance(principal string, id envelope.StreamID, first uint64, n int, central uint64, at int64) (*Stream, uint64) {
	of := t.byPrincipal[principal]
	s := of[id]
	if s == nil {
		if of == nil {
			of = map[envelope.StreamID]*Stream{}
			t.byPrincipal[principal] = of
		} else if len(of) >= t.limit {
			delete(of, t.oldest(principal, of).ID)
			t.n--
			t.Evicted++
		}
		// The principal's set of streams changes, and the new one may be the
		// oldest of them, as a rebuild folds in records of any time.
		delete(t.victims, principal)
		s = &Stream{Stream: wire.Stream{Principal: principal, ID: id}}
		of[id] = s
		t.n++
	}
	var gap uint64
	switch {
	case first > s.HWM+1:
		gap = first - s.HWM - 1
		s.GapsTotal++
		if len(s.Gaps) == wire.MaxGaps {
			s.Gaps = slices.Delete(s.Gaps, 0, 1)
		}
		s.Gaps = append(s.Gaps, wire.Gap{From: s.HWM + 1, To: first - 1})
	case first <= s.HWM:
		s.Resets++
		s.LastResetAt = at
	}
	s.HWM = first + uint64(n) - 1
	s.LastCentral = central + uint64(n) - 1
	s.LastSeen = at
	s.Touch(at)
	return s, gap
}

// Expiry says what a Snapshot dropped: how many streams were unused for the
// TTL, and for how many seconds the longest unused of them had been.
type Expiry struct {
	N          int
	OldestIdle int64
}

// Snapshot returns the table as a checkpoint as of centralSeq, after dropping
// every stream unused for ttlSeconds at now, and says what it dropped. The
// checkpoint shares nothing with the table.
func (t *Table) Snapshot(logID [16]byte, centralSeq uint64, now, ttlSeconds int64) (wire.Checkpoint, Expiry) {
	var expiry Expiry
	c := wire.Checkpoint{LogID: logID, CentralSeq: centralSeq, IncompleteAt: t.IncompleteAt, Streams: make([]wire.Stream, 0, t.n)}
	// Principals in order and, within one, the streams in ID order, sorted as pointers: the
	// checkpoint is in (principal, ID) order without one sort over every stream.
	var live []*Stream
	for _, principal := range slices.Sorted(maps.Keys(t.byPrincipal)) {
		of := t.byPrincipal[principal]
		live = live[:0]
		for id, s := range of {
			if now-s.LastUsed >= ttlSeconds {
				delete(of, id)
				t.n--
				t.Expired++
				expiry.N++
				expiry.OldestIdle = max(expiry.OldestIdle, now-s.LastUsed)
				continue
			}
			live = append(live, s)
		}
		slices.SortFunc(live, func(a, b *Stream) int { return bytes.Compare(a.ID[:], b.ID[:]) })
		for _, s := range live {
			cp := s.Stream
			cp.Gaps = slices.Clone(s.Gaps)
			c.Streams = append(c.Streams, cp)
		}
		if len(of) == 0 {
			delete(t.byPrincipal, principal)
			delete(t.victims, principal)
		}
	}
	return c, expiry
}

// Load replaces the table's content with a checkpoint's. A principal with more
// streams than the limit keeps them all; each new stream replaces one, so its
// count falls only when streams expire (Snapshot).
func (t *Table) Load(c *wire.Checkpoint, now int64) {
	t.byPrincipal = map[string]map[envelope.StreamID]*Stream{}
	t.victims = nil
	t.n = len(c.Streams)
	t.IncompleteAt = c.IncompleteAt
	for i := range c.Streams {
		// A mark from the future, left by a wall clock that was wrong while the
		// checkpoint was written, is taken as now: kept, it would hold the stream
		// in the table, and its principal's room, until that time arrived. A
		// checkpoint of version 1 has no use of its own; decoding gives it LastSeen.
		s := &Stream{Stream: c.Streams[i]}
		s.LastUsed = min(s.LastUsed, now)
		s.Gaps = slices.Clone(s.Gaps)
		of := t.byPrincipal[s.Principal]
		if of == nil {
			of = map[envelope.StreamID]*Stream{}
			t.byPrincipal[s.Principal] = of
		}
		of[s.ID] = s
	}
}

// Of returns a copy of the principal's streams, in stream ID order.
func (t *Table) Of(principal string) []wire.Stream {
	var out []wire.Stream
	for _, s := range t.byPrincipal[principal] {
		cp := s.Stream
		cp.Gaps = slices.Clone(s.Gaps)
		out = append(out, cp)
	}
	slices.SortFunc(out, func(a, b wire.Stream) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	return out
}

// Reset lowers a stream's mark to to, after an operator decided that the
// edge log it comes from was restored to an older state (decision 9). It
// refuses, returning ok false, a stream the table does not hold and a mark that
// is not above to. It returns the mark as it was.
func (t *Table) Reset(principal string, id envelope.StreamID, to uint64, at int64) (was uint64, ok bool) {
	s := t.Get(principal, id)
	if s == nil || s.HWM <= to {
		return 0, false
	}
	was = s.HWM
	s.HWM = to
	s.Resets++
	s.LastResetAt = at
	s.Touch(at)
	return was, true
}

// Undo reverses the Reset to to made at at, which could not be made durable,
// unless the stream has changed since. It restores the mark, the reset count
// and the time of the last reset, not LastUsed, which the Reset may have raised.
func (t *Table) Undo(principal string, id envelope.StreamID, to uint64, at int64, was uint64, lastResetAt int64) {
	if s := t.Get(principal, id); s != nil && s.HWM == to && s.LastResetAt == at && s.Resets > 0 {
		s.HWM = was
		s.Resets--
		s.LastResetAt = lastResetAt
	}
}
