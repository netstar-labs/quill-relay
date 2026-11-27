package streams

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2 (G3, G5): the stream table agrees with a plain model after every step of
// any sequence of operations. The model is a map from (principal, stream) to
// the stream's state and nothing else: no cache, no per-principal index. It
// finds the stream to evict by a scan for the least recently used (the earlier
// ID on a tie), which is what the victim cache must always agree with; records
// a gap when a first sequence is above the mark plus one, a reset when it is at
// or below the mark, and caps the gaps it keeps; drops a stream unused for the
// TTL when a snapshot is taken; and refuses a reset that does not lower the
// mark. After each operation every stream of both principals, the table's
// length and its counters of eviction and expiry are compared with the model's,
// and a snapshot is compared with the model in the order a checkpoint holds
// it. A restart encodes the snapshot, decodes it and loads it into a new table,
// which must hold exactly what the old one did: the table can always be
// checkpointed, and a checkpoint loads back as it was.

type modelKey struct {
	principal string
	id        envelope.StreamID
}

type tableModel struct {
	streams          map[modelKey]*wire.Stream
	evicted, expired uint64
	incompleteAt     int64
}

// evict removes the principal's least recently used stream.
func (m *tableModel) evict(principal string) {
	var victim *wire.Stream
	for k, s := range m.streams {
		if k.principal != principal {
			continue
		}
		if victim == nil || s.LastUsed < victim.LastUsed || (s.LastUsed == victim.LastUsed && bytes.Compare(s.ID[:], victim.ID[:]) < 0) {
			victim = s
		}
	}
	delete(m.streams, modelKey{principal, victim.ID})
	m.evicted++
}

func (m *tableModel) count(principal string) (n int) {
	for k := range m.streams {
		if k.principal == principal {
			n++
		}
	}
	return n
}

// oldestUse is the least LastUsed among the principal's streams.
func (m *tableModel) oldestUse(principal string) (use int64) {
	first := true
	for k, s := range m.streams {
		if k.principal == principal && (first || s.LastUsed < use) {
			use, first = s.LastUsed, false
		}
	}
	return use
}

// sorted is the model's streams in (principal, ID) order, as a checkpoint holds them.
func (m *tableModel) sorted() []wire.Stream {
	var out []wire.Stream
	for _, s := range m.streams {
		cp := *s
		cp.Gaps = slices.Clone(s.Gaps)
		out = append(out, cp)
	}
	slices.SortFunc(out, func(a, b wire.Stream) int {
		if a.Principal != b.Principal {
			return bytes.Compare([]byte(a.Principal), []byte(b.Principal))
		}
		return bytes.Compare(a.ID[:], b.ID[:])
	})
	return out
}

// sameStreams reports whether two lists hold the same streams, an absent list
// of gaps being an empty one.
func sameStreams(a, b []wire.Stream) bool {
	return slices.EqualFunc(a, b, func(x, y wire.Stream) bool {
		return x.Principal == y.Principal && x.ID == y.ID && x.HWM == y.HWM && x.LastCentral == y.LastCentral &&
			x.LastSeen == y.LastSeen && x.LastUsed == y.LastUsed && x.GapsTotal == y.GapsTotal &&
			slices.Equal(x.Gaps, y.Gaps) && x.Resets == y.Resets && x.LastResetAt == y.LastResetAt
	})
}

func FuzzTableOps(f *testing.F) {
	// Each seed starts with two bytes, the limit less one and the idle seconds, then
	// operations of six bytes: operation, principal, stream, two parameters, time.
	f.Add([]byte{1, 5, 0, 0, 1, 0, 1, 5, 0, 0, 2, 0, 1, 6, 4, 0, 0, 0, 0, 9, 5, 0, 0, 0, 0, 0})
	f.Add([]byte{2, 0, 0, 0, 1, 1, 2, 3, 0, 0, 1, 1, 2, 4, 2, 0, 1, 0, 0, 5, 7, 0, 1, 0, 0, 6, 5, 0, 0, 0, 0, 0})
	// Four streams of one principal at a limit of two, then a snapshot that expires them.
	f.Add([]byte{1, 0, 0, 1, 1, 0, 0, 10, 0, 1, 2, 0, 0, 20, 0, 1, 3, 0, 0, 5, 0, 1, 4, 0, 0, 30, 1, 1, 5, 0, 0, 40, 5, 0, 0, 0, 0, 90})
	// Six streams, all last used at the same time and named out of order, at a limit of three: each
	// new one takes the place of the least recently used, which on a tie is the one with the lower ID.
	f.Add([]byte{2, 0, 0, 0, 3, 0, 0, 10, 0, 0, 1, 0, 0, 10, 0, 0, 2, 0, 0, 10, 0, 0, 6, 0, 0, 10, 0, 0, 5, 0, 0, 10, 0, 0, 4, 0, 0, 10, 0, 0, 3, 0, 0, 10})
	// A reset to the mark it is at is refused.
	f.Add([]byte{0, 5, 0, 0, 1, 0, 0, 1, 4, 0, 1, 1, 0, 1})
	// A stream expires exactly when it has been unused for the TTL.
	f.Add([]byte{0, 5, 0, 0, 1, 0, 0, 10, 5, 0, 0, 4, 0, 15})
	// A restart at a time before the stream's last use: the checkpoint's mark from the future is taken as now.
	f.Add([]byte{0, 5, 0, 0, 1, 0, 0, 200, 7, 0, 0, 0, 0, 10})
	// A gap on every record, more than a stream keeps.
	gaps := []byte{0, 5}
	for range 2 * wire.MaxGaps {
		gaps = append(gaps, 0, 0, 1, 1, 1, 1)
	}
	f.Add(append(gaps, 5, 0, 0, 0, 0, 0))

	f.Fuzz(func(t *testing.T, script []byte) {
		if len(script) > 6*150 {
			script = script[:6*150]
		}
		if len(script) < 2 {
			return
		}
		limit, idle := 1+int(script[0]%3), int64(script[1]%64)
		script = script[2:]
		tb := New(limit, idle)
		m := &tableModel{streams: map[modelKey]*wire.Stream{}}
		var central uint64 // the central sequence of the last record stored
		var now int64

		for pc := 0; len(script)-pc >= 6; pc += 6 {
			op, p, sid := script[pc]%8, string('a'+script[pc+1]%2), envelope.StreamID{1 + script[pc+2]%6}
			a, b := script[pc+3], script[pc+4]
			now = int64(script[pc+5]) // any clock, so one that steps back too
			where := fmt.Sprintf("step %d (op %d, %s, stream %d, now %d)", pc/6, op, p, sid[0], now)
			k := modelKey{p, sid}
			ms := m.streams[k]
			switch op {
			case 0, 1: // records of a stream, as the live path and as a rebuild
				var first uint64
				switch a % 4 {
				case 0, 1:
					if ms != nil {
						first = ms.HWM + 1 + uint64(b%3)*uint64(a%2) // the next, or past a gap
					}
				case 2:
					first = uint64(b%6) + 1 // at or below the mark: a reset seen in the log
				default:
					first = uint64(b) + 1
				}
				first = max(first, 1)
				n := 1 + int(a>>4)%4
				if op == 0 && ms == nil && !tb.Room(p, now) {
					break // the live path stores nothing for a new stream that has no room
				}
				central += uint64(n)
				if ms == nil {
					if m.count(p) >= limit {
						m.evict(p)
					}
					ms = &wire.Stream{Principal: p, ID: sid}
					m.streams[k] = ms
				}
				var wantGap uint64
				switch {
				case first > ms.HWM+1:
					wantGap = first - ms.HWM - 1
					ms.GapsTotal++
					if len(ms.Gaps) == wire.MaxGaps {
						ms.Gaps = ms.Gaps[1:]
					}
					ms.Gaps = append(ms.Gaps, wire.Gap{From: ms.HWM + 1, To: first - 1})
				case first <= ms.HWM:
					ms.Resets++
					ms.LastResetAt = now
				}
				ms.HWM = first + uint64(n) - 1
				ms.LastCentral = central
				ms.LastSeen = now
				ms.LastUsed = max(ms.LastUsed, now)
				s, gap := tb.Advance(p, sid, first, n, central-uint64(n)+1, now)
				if gap != wantGap || s != tb.Get(p, sid) {
					t.Fatalf("%s: Advance(first %d, n %d) gap %d, want %d", where, first, n, gap, wantGap)
				}
			case 2: // Room
				want := m.count(p) < limit || now-m.oldestUse(p) >= idle
				if got := tb.Room(p, now); got != want {
					t.Fatalf("%s: Room = %v, want %v", where, got, want)
				}
			case 3: // a request that names a stream
				if s := tb.Get(p, sid); s != nil {
					if changed := s.Touch(now); changed != (now > ms.LastUsed) {
						t.Fatalf("%s: Touch changed = %v", where, changed)
					}
					ms.LastUsed = max(ms.LastUsed, now)
				} else if ms != nil {
					t.Fatalf("%s: the table has lost a stream", where)
				}
			case 4: // a reset by the operator, and sometimes its undoing
				to := uint64(a % 40)
				was, ok := tb.Reset(p, sid, to, now)
				wantOK := ms != nil && ms.HWM > to
				if ok != wantOK {
					t.Fatalf("%s: Reset(%d) ok = %v, want %v", where, to, ok, wantOK)
				}
				if !ok {
					break
				}
				lastResetAt := ms.LastResetAt
				if was != ms.HWM {
					t.Fatalf("%s: Reset returned the mark %d, want %d", where, was, ms.HWM)
				}
				ms.HWM, ms.Resets, ms.LastResetAt, ms.LastUsed = to, ms.Resets+1, now, max(ms.LastUsed, now)
				if b%2 == 0 {
					tb.Undo(p, sid, to, now, was, lastResetAt)
					ms.HWM, ms.Resets, ms.LastResetAt = was, ms.Resets-1, lastResetAt
				}
			case 5: // a snapshot that drops what has been idle for the TTL
				ttl := int64(a%100) + 1
				var dropped int
				for mk, s := range m.streams {
					if now-s.LastUsed >= ttl {
						delete(m.streams, mk)
						m.expired++
						dropped++
					}
				}
				ck, ex := tb.Snapshot([16]byte{}, central+1, now, ttl)
				if !sameStreams(ck.Streams, m.sorted()) || ck.IncompleteAt != m.incompleteAt || ck.CentralSeq != central+1 {
					t.Fatalf("%s: snapshot %+v, model %+v", where, ck, m.sorted())
				}
				if ex.N != dropped {
					t.Fatalf("%s: snapshot says it dropped %d streams, model %d", where, ex.N, dropped)
				}
			case 6: // a rebuild that met a gap in the log
				tb.IncompleteAt, m.incompleteAt = now, now
			case 7: // a restart: checkpoint, encode, decode, load into a new table
				ck, ex := tb.Snapshot([16]byte{7}, central+1, 0, 1<<40)
				if ex.N != 0 {
					t.Fatalf("%s: a snapshot with a TTL no stream has reached dropped %d", where, ex.N)
				}
				enc, err := wire.AppendCheckpoint(nil, &ck)
				if err != nil {
					t.Fatalf("%s: the table's own checkpoint is refused: %v", where, err)
				}
				back, err := wire.DecodeCheckpoint(enc)
				if err != nil || !sameStreams(back.Streams, ck.Streams) {
					t.Fatalf("%s: checkpoint %+v decodes as %+v, %v", where, ck, back, err)
				}
				fresh := New(limit, idle)
				fresh.Load(&back, now)
				for _, ms := range m.streams {
					ms.LastUsed = min(ms.LastUsed, now) // a use from the future is taken as now
				}
				fresh.Evicted, fresh.Expired = tb.Evicted, tb.Expired
				tb = fresh
			}

			// The table and the model hold the same.
			if tb.Len() != len(m.streams) || tb.Evicted != m.evicted || tb.Expired != m.expired || tb.IncompleteAt != m.incompleteAt {
				t.Fatalf("%s: table holds %d streams (%d evicted, %d expired), model %d (%d, %d)", where, tb.Len(), tb.Evicted, tb.Expired, len(m.streams), m.evicted, m.expired)
			}
			var all []wire.Stream
			for _, q := range []string{"a", "b"} {
				all = append(all, tb.Of(q)...)
			}
			if !sameStreams(all, m.sorted()) {
				t.Fatalf("%s: table holds %+v, model %+v", where, all, m.sorted())
			}
		}
	})
}
