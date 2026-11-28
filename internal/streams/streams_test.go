package streams

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func id(b byte) envelope.StreamID { return envelope.StreamID{b} }

func TestAdvanceRecordsGapsAndSetsTheMark(t *testing.T) {
	tb := New(4, 3600)
	s, gap := tb.Advance("p", id(1), 1, 10, 100, 50)
	if gap != 0 || s.HWM != 10 || s.LastCentral != 109 || s.LastSeen != 50 || len(s.Gaps) != 0 {
		t.Fatalf("contiguous from 1: gap %d, %+v", gap, s.Stream)
	}
	s, gap = tb.Advance("p", id(1), 15, 2, 110, 51)
	if gap != 4 || s.HWM != 16 || s.GapsTotal != 1 || !reflect.DeepEqual(s.Gaps, []wire.Gap{{From: 11, To: 14}}) {
		t.Fatalf("a jump to 15: gap %d, %+v", gap, s.Stream)
	}
	// A first contact above 1 is a gap from 1.
	s, gap = tb.Advance("p", id(2), 5000, 1, 112, 52)
	if gap != 4999 || !reflect.DeepEqual(s.Gaps, []wire.Gap{{From: 1, To: 4999}}) {
		t.Fatalf("first contact at 5000: gap %d, %+v", gap, s.Stream)
	}
	if tb.Len() != 2 || tb.Get("p", id(3)) != nil || tb.Get("q", id(1)) != nil {
		t.Fatalf("Len %d", tb.Len())
	}
}

// Decision 34: in a rebuild the last envelope of a stream sets its mark, so a
// fall in the sequence, which only a reset produces, lowers it.
func TestAdvanceTakesAFallAsAReset(t *testing.T) {
	tb := New(4, 3600)
	tb.Advance("p", id(1), 1, 1000, 1, 10)
	s, gap := tb.Advance("p", id(1), 501, 1, 1001, 20)
	if gap != 0 || s.HWM != 501 || s.Resets != 1 || s.LastResetAt != 20 || s.GapsTotal != 0 {
		t.Fatalf("after a fall to 501: gap %d, %+v", gap, s.Stream)
	}
	if s, _ = tb.Advance("p", id(1), 502, 1, 1002, 21); s.HWM != 502 || s.Resets != 1 {
		t.Fatalf("the next record: %+v", s.Stream)
	}
}

// A first sequence equal to the mark is a fall too, the smallest there is: the
// stream's last envelope is for a sequence the table already holds as its mark,
// which only a reset (or a rebuild over the records of one) produces. It is
// counted as a reset, not taken as the next record and not as a gap.
func TestAdvanceAtTheMarkItselfIsAReset(t *testing.T) {
	tb := New(4, 3600)
	tb.Advance("p", id(1), 1, 10, 1, 10)
	s, gap := tb.Advance("p", id(1), 10, 1, 11, 20)
	if gap != 0 || s.HWM != 10 || s.Resets != 1 || s.LastResetAt != 20 || s.GapsTotal != 0 || len(s.Gaps) != 0 {
		t.Fatalf("after Advance(10, 1) at the mark 10: gap %d, %+v", gap, s.Stream)
	}
	// One above the mark is the next record: neither a reset nor a gap.
	if s, gap = tb.Advance("p", id(1), 11, 1, 12, 21); gap != 0 || s.HWM != 11 || s.Resets != 1 || s.GapsTotal != 0 {
		t.Fatalf("the record after the mark: gap %d, %+v", gap, s.Stream)
	}
}

func TestOnlyTheMostRecentGapsAreKept(t *testing.T) {
	tb := New(4, 3600)
	for i := range wire.MaxGaps + 3 {
		tb.Advance("p", id(1), uint64(10*(i+1)), 1, uint64(i+1), 0)
	}
	s := tb.Get("p", id(1))
	if s.GapsTotal != wire.MaxGaps+3 || len(s.Gaps) != wire.MaxGaps {
		t.Fatalf("total %d, kept %d", s.GapsTotal, len(s.Gaps))
	}
	if first, last := s.Gaps[0], s.Gaps[wire.MaxGaps-1]; first.From != 31 || last.To != 10*(wire.MaxGaps+3)-1 {
		t.Fatalf("kept %v … %v", first, last)
	}
}

// T12 (decision 14): a full table admits a new stream only in place of one that
// is idle, and then the least recently used one.
func TestRoomAndEviction(t *testing.T) {
	tb := New(3, 3600)
	tb.Advance("p", id(1), 1, 1, 1, 1000)
	tb.Advance("p", id(2), 1, 1, 2, 2000)
	if !tb.Room("p", 2000) {
		t.Fatal("no room under the limit")
	}
	tb.Advance("p", id(3), 1, 1, 3, 3000)
	if tb.Room("p", 4599) {
		t.Fatal("room although the oldest stream was used 3599 s ago")
	}
	if !tb.Room("q", 4599) {
		t.Fatal("another principal's table is not full")
	}
	if !tb.Room("p", 4600) {
		t.Fatal("no room although the oldest stream has been idle for the whole period")
	}
	// A request that names the oldest stream makes it active again, even if it stores nothing.
	tb.Get("p", id(1)).Touch(4600)
	if tb.Room("p", 5599) {
		t.Fatal("room although every stream was used within the period")
	}
	if !tb.Room("p", 5600) { // stream 2, used at 2000
		t.Fatal("no room for an idle stream 2")
	}
	tb.Advance("p", id(4), 1, 1, 4, 5600)
	if tb.Get("p", id(2)) != nil || tb.Get("p", id(1)) == nil || tb.Get("p", id(3)) == nil || tb.Len() != 3 || tb.Evicted != 1 {
		t.Fatalf("the least recently used stream was not the one evicted: len %d, evicted %d", tb.Len(), tb.Evicted)
	}
	// Touch never moves a stream's use backwards.
	tb.Get("p", id(4)).Touch(1)
	if tb.Room("p", 5601) {
		t.Fatal("Touch with an older time made a stream idle")
	}
}

func TestSnapshotLoadRoundTripAndExpiry(t *testing.T) {
	tb := New(8, 3600)
	tb.Advance("web", id(9), 1, 3, 1, 100)
	tb.Advance("edge", id(2), 4, 1, 4, 200)
	tb.Advance("edge", id(1), 1, 1, 5, 300)
	tb.IncompleteAt = 77
	logID := [16]byte{7}
	ck, _ := tb.Snapshot(logID, 5, 300, 1000)
	if len(ck.Streams) != 3 || ck.Streams[0].Principal != "edge" || ck.Streams[0].ID != id(1) || ck.Streams[1].ID != id(2) || ck.Streams[2].Principal != "web" {
		t.Fatalf("snapshot order: %+v", ck.Streams)
	}
	// The snapshot is a valid checkpoint and shares nothing with the table.
	b, err := wire.AppendCheckpoint(nil, &ck)
	if err != nil {
		t.Fatal(err)
	}
	tb.Advance("edge", id(2), 9, 1, 6, 301)
	if len(ck.Streams[1].Gaps) != 1 {
		t.Fatalf("the snapshot changed with the table: %+v", ck.Streams[1])
	}
	dec, err := wire.DecodeCheckpoint(b)
	if err != nil {
		t.Fatal(err)
	}
	back := New(8, 3600)
	back.Load(&dec, 1<<40)
	again, none := back.Snapshot(logID, 5, 300, 1000)
	if back.Len() != 3 || back.IncompleteAt != 77 || !reflect.DeepEqual(again, ck) || none != (Expiry{}) {
		t.Fatalf("a loaded table snapshots differently")
	}
	if got := back.Of("edge"); len(got) != 2 || got[0].ID != id(1) || got[1].HWM != 4 || back.Of("nobody") != nil {
		t.Fatalf("Of: %+v", got)
	}
	// A loaded stream's use is its last record's time: at 1100 the stream last
	// seen at 100 has been unused for the whole TTL of 1000, the others not.
	ck, expiry := back.Snapshot(logID, 5, 1100, 1000)
	if len(ck.Streams) != 2 || back.Len() != 2 || back.Expired != 1 || back.Get("web", id(9)) != nil {
		t.Fatalf("after expiry: %d streams, expired %d", back.Len(), back.Expired)
	}
	if expiry != (Expiry{N: 1, OldestIdle: 1000}) {
		t.Fatalf("the snapshot says it dropped %+v, want one stream idle for 1000 s", expiry)
	}
	// Loading more streams than the limit keeps them, and the next new stream replaces one: the count stays.
	small := New(1, 3600)
	small.Load(&dec, 1<<40)
	small.Advance("edge", id(5), 1, 1, 6, 400)
	if small.Len() != 3 || small.Get("edge", id(2)) != nil {
		t.Fatalf("over-limit load: len %d", small.Len())
	}
}

// The checkpoint is encoded after the table's lock is released, while the live
// path goes on. A stream that holds wire.MaxGaps gaps drops its oldest in
// place when the next one arrives, shifting the array its Gaps slice points
// into, so a snapshot that shared that array would change under its encoder.
func TestSnapshotSharesNoGapSliceWithTheTable(t *testing.T) {
	tb := New(4, 3600)
	for i := range wire.MaxGaps {
		tb.Advance("p", id(1), uint64(10*(i+1)), 1, uint64(i+1), 0)
	}
	if s := tb.Get("p", id(1)); len(s.Gaps) != wire.MaxGaps {
		t.Fatalf("setup: %d gaps, want a full %d", len(s.Gaps), wire.MaxGaps)
	}
	ck, _ := tb.Snapshot([16]byte{1}, wire.MaxGaps, 0, 3600)
	want := append([]wire.Gap(nil), ck.Streams[0].Gaps...)
	before, err := wire.AppendCheckpoint(nil, &ck)
	if err != nil {
		t.Fatal(err)
	}

	// One more gap: the table drops its oldest and appends.
	s, gap := tb.Advance("p", id(1), uint64(10*(wire.MaxGaps+1)), 1, wire.MaxGaps+1, 1)
	if gap == 0 || s.Gaps[0] == want[0] {
		t.Fatalf("setup: the table did not shift its gaps: gap %d, first %v", gap, s.Gaps[0])
	}
	if !reflect.DeepEqual(ck.Streams[0].Gaps, want) {
		t.Fatalf("the snapshot's gaps changed with the table:\n got %v\nwant %v", ck.Streams[0].Gaps, want)
	}
	after, err := wire.AppendCheckpoint(nil, &ck)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("the snapshot encodes differently after the table advanced")
	}

	// And the other way: a write to the snapshot does not reach the table.
	ck.Streams[0].Gaps[0] = wire.Gap{From: 1, To: 1}
	if got := tb.Get("p", id(1)).Gaps[0]; got == (wire.Gap{From: 1, To: 1}) {
		t.Fatal("a write to the snapshot's gaps reached the table")
	}
}

func TestResetAndUndo(t *testing.T) {
	tb := New(4, 3600)
	tb.Advance("p", id(1), 1, 100, 1, 10)
	for name, to := range map[string]uint64{"the mark itself": 100, "above the mark": 101} {
		if _, ok := tb.Reset("p", id(1), to, 20); ok {
			t.Errorf("a reset to %s was allowed", name)
		}
	}
	if _, ok := tb.Reset("p", id(2), 5, 20); ok {
		t.Error("a reset of an unknown stream was allowed")
	}
	was, ok := tb.Reset("p", id(1), 0, 20)
	if s := tb.Get("p", id(1)); !ok || was != 100 || s.HWM != 0 || s.Resets != 1 || s.LastResetAt != 20 || s.LastCentral != 100 {
		t.Fatalf("a reset to 0: %d, %v, %+v", was, ok, s.Stream)
	}
	// An undo that names another reset, or comes after the stream moved, does nothing.
	tb.Undo("p", id(1), 5, 20, 100, 0)
	tb.Undo("p", id(1), 0, 21, 100, 0)
	tb.Undo("p", id(9), 0, 20, 100, 0)
	if s := tb.Get("p", id(1)); s.HWM != 0 || s.Resets != 1 {
		t.Fatalf("an undo of another reset changed the stream: %+v", s.Stream)
	}
	tb.Undo("p", id(1), 0, 20, 100, 0)
	if s := tb.Get("p", id(1)); s.HWM != 100 || s.Resets != 0 || s.LastResetAt != 0 {
		t.Fatalf("after the undo: %+v", s.Stream)
	}
}

// A1-17: a stream named only by retries of stored records (Touch, no Advance) is in
// use, and a checkpoint keeps that: after Snapshot and Load a table at its limit
// still evicts the stream that was idle. A checkpoint of version 1 has no use
// of its own and decodes with LastUsed equal to LastSeen, which Load then takes.
func TestLoadKeepsTheUseOfAStreamThatOnlyRetried(t *testing.T) {
	tb := New(2, 60)
	tb.Advance("edge", id(1), 1, 5, 1, 0)  // A at 0
	tb.Advance("edge", id(2), 1, 1, 6, 10) // B at 10
	tb.Get("edge", id(1)).Touch(50)        // a retry of A at 50
	snap, _ := tb.Snapshot([16]byte{}, 6, 50, 1000)
	b, err := wire.AppendCheckpoint(nil, &snap)
	if err != nil {
		t.Fatal(err)
	}
	ck, err := wire.DecodeCheckpoint(b)
	if err != nil {
		t.Fatal(err)
	}
	back := New(2, 60)
	back.Load(&ck, 50)
	if got := back.Get("edge", id(1)).LastUsed; got != 50 {
		t.Fatalf("A's use after a reload: %d, want 50", got)
	}
	back.Advance("edge", id(3), 1, 1, 7, 100) // a new stream at 100 takes B's place
	if back.Get("edge", id(1)) == nil || back.Get("edge", id(2)) != nil || back.Evicted != 1 {
		t.Fatalf("after the new stream: A %v, B %v, evicted %d; want A kept and B evicted", back.Get("edge", id(1)) != nil, back.Get("edge", id(2)) != nil, back.Evicted)
	}

	// A mark in the future is still taken as now.
	ck.Streams[0].LastUsed = 1 << 40
	fut := New(2, 60)
	fut.Load(&ck, 70)
	if got := fut.Get("edge", id(1)).LastUsed; got != 70 {
		t.Fatalf("a use in the future loaded as %d, want 70", got)
	}

	// Touch reports whether it changed anything, and never moves a stream's use back.
	s := back.Get("edge", id(1))
	if s.Touch(40) || s.LastUsed != 50 || !s.Touch(51) || s.LastUsed != 51 {
		t.Fatalf("Touch: use %d", s.LastUsed)
	}
}

// A mark from the future (the wall clock was wrong when the checkpoint was
// written) is loaded as now, so the stream can idle and be replaced, and the
// principal at its limit is not locked out until that time arrives.
func TestLoadTakesMarksFromTheFutureAsNow(t *testing.T) {
	ck := wire.Checkpoint{Streams: []wire.Stream{
		{Principal: "edge", ID: id(1), HWM: 5, LastCentral: 5, LastSeen: 1_000},
		{Principal: "edge", ID: id(2), HWM: 5, LastCentral: 6, LastSeen: 1 << 40},
	}}
	tb := New(2, 3600)
	tb.Load(&ck, 2_000)
	if tb.Room("edge", 2_000) {
		t.Fatal("a table at its limit of two has room for a third stream with both used within the hour")
	}
	// An hour and a second on, the stream from the future has idled like the other.
	if !tb.Room("edge", 2_000+3601) {
		t.Fatal("a stream marked in the future still holds its place an hour after the table's now")
	}
	// And it expires like the other, a week on, instead of staying until the year it names.
	if got, _ := tb.Snapshot([16]byte{}, 6, 2_000+8*24*3600, 7*24*3600); len(got.Streams) != 0 {
		t.Errorf("after a week and a day, %d streams are still remembered", len(got.Streams))
	}
}

// BenchmarkFullTable: a principal at the default limit of 1,024 streams that a
// request names a new stream of. A refusal is Room alone; an eviction is Room
// and then Advance, as the topic's append path does under its lock.
func BenchmarkFullTable(b *testing.B) {
	const limit = 1024
	newID := func(i int) envelope.StreamID {
		var s envelope.StreamID
		s[0], s[1], s[2] = byte(i), byte(i>>8), byte(i>>16)
		return s
	}
	fill := func() *Table {
		tb := New(limit, 3600)
		for i := range limit {
			tb.Advance("p", newID(i), 1, 1, uint64(i+1), 1000+int64(i%50))
		}
		return tb
	}
	b.Run("hit", func(b *testing.B) {
		tb := fill()
		for i := range b.N {
			tb.Get("p", newID(i%limit)).Touch(2000)
		}
	})
	b.Run("refused", func(b *testing.B) {
		tb := fill()
		for i := range b.N {
			if tb.Room("p", 1100) {
				b.Fatal("room")
			}
			_ = i
		}
	})
	b.Run("evict", func(b *testing.B) {
		tb := fill()
		now := int64(10_000)
		for i := range b.N {
			now++
			if !tb.Room("p", now) {
				b.Fatal("no room")
			}
			tb.Advance("p", newID(limit+i), 1, 1, uint64(limit+i+1), now)
			// Age the table so the next stream may again replace one.
			now += 3600
		}
	})
}
