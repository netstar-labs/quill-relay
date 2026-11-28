package server

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// readStub is a log that answers Read as it is told, and nothing else.
type readStub struct {
	topicLog
	recs []quill.Record
	err  error
}

func (l readStub) Read(uint64, int) ([]quill.Record, error) { return l.recs, l.err }

// statStub is a log that answers Stat as it is told, and nothing else.
type statStub struct {
	topicLog
	st  quill.Stats
	err error
}

func (l statStub) Stat() (quill.Stats, error) { return l.st, l.err }

// The checksum a stream shows is that of the record its mark names, and of that
// record only when it is the stream's own: the principal, the stream and the
// sequence are each checked against the mark. Through the relay the table and
// the log agree, so the principal is a defence in depth that nothing else
// exercises: a record of another principal with the same stream ID and sequence
// at the mark's central sequence must not be shown as this stream's.
func TestLastSumIsOnlyOfTheStreamsOwnRecord(t *testing.T) {
	const central, seq = 9, 7
	rec := func(principal string, id envelope.StreamID, streamSeq uint64) []quill.Record {
		e, err := envelope.Append(nil, &envelope.Envelope{Principal: principal, StreamID: id, StreamSeq: streamSeq, SourceAt: 1700000000, Payload: []byte("payload")})
		if err != nil {
			t.Fatal(err)
		}
		return []quill.Record{{Seq: central, Payload: e}}
	}
	st := &wire.Stream{Principal: "edge", ID: sid(1), HWM: seq, LastCentral: central}
	own := wire.FormatSum(wire.RecordSum(1700000000, []byte("payload")))
	for _, tc := range []struct {
		name string
		log  readStub
		want string
	}{
		{"the stream's own record", readStub{recs: rec("edge", sid(1), seq)}, own},
		{"a record of another principal", readStub{recs: rec("other", sid(1), seq)}, ""},
		{"a record of another stream", readStub{recs: rec("edge", sid(2), seq)}, ""},
		{"a record of another sequence", readStub{recs: rec("edge", sid(1), seq-1)}, ""},
		{"a record at another central sequence", readStub{recs: func() []quill.Record {
			r := rec("edge", sid(1), seq)
			r[0].Seq = central + 1
			return r
		}()}, ""},
		{"no record", readStub{}, ""},
		{"a read error", readStub{err: errors.New("read failed")}, ""},
		{"a payload that is no envelope", readStub{recs: []quill.Record{{Seq: central, Payload: []byte("x")}}}, ""},
	} {
		if got := lastSum(tc.log, "edge", st); got != tc.want {
			t.Errorf("%s: lastSum = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// noteGap marks the topic's holes unknown unless the gap a read met is already
// in the log's list or was expired by retention. Each edge of both rules is a
// row: a gap whose end is exactly the first retained sequence is not below it,
// and a listed hole covers a gap only if it contains it, edge to edge.
func TestNoteGapMarksAGapOnlyTheLogsListsDoNotExplain(t *testing.T) {
	const first = 5
	hole := quill.Hole{From: 10, To: 20}
	for _, tc := range []struct {
		name     string
		from, to uint64
		marked   bool
	}{
		{"wholly below the first retained sequence", 1, first - 1, false},
		{"ending at the first retained sequence", first, first, true},
		{"starting below it and ending at it", 1, first, true},
		{"exactly the listed hole", 10, 20, false},
		{"inside the listed hole", 12, 15, false},
		{"the listed hole's first sequence", 10, 10, false},
		{"the listed hole's last sequence", 20, 20, false},
		{"starting one below the listed hole", 9, 15, true},
		{"ending one above the listed hole", 12, 21, true},
		{"wider than the listed hole on both sides", 9, 21, true},
		{"just below the listed hole", 8, 9, true},
		{"just above the listed hole", 21, 22, true},
	} {
		tp := &topic{log: &statStub{st: quill.Stats{First: first, Head: 100, Holes: []quill.Hole{hole}}}}
		tp.noteGap(tc.from, tc.to)
		if got := tp.holesUnknown(); got != tc.marked {
			t.Errorf("%s: a gap %d-%d with first retained %d and the hole %d-%d: holes unknown %v, want %v", tc.name, tc.from, tc.to, first, hole.From, hole.To, got, tc.marked)
		}
	}
	// With no hole listed any gap at or above the first retained sequence is unexplained.
	tp := &topic{log: &statStub{st: quill.Stats{First: first, Head: 100}}}
	tp.noteGap(7, 8)
	if !tp.holesUnknown() {
		t.Error("a gap in a log that lists no hole did not mark the topic")
	}
	// A log that cannot say what it holds, or no log in service, marks nothing.
	for name, tp := range map[string]*topic{
		"a log whose Stat fails": {log: &statStub{err: errors.New("stat failed")}},
		"no log in service":      {},
	} {
		tp.noteGap(7, 8)
		if tp.holesUnknown() {
			t.Errorf("%s: the topic was marked", name)
		}
	}
}

// What the relay does not know of the log's holes it says in Stat until the log
// is opened again, and then it knows them: a reopen of a live topic ends
// holes_unknown, as the restart that the Stat text names does.
func TestAReopenEndsHolesUnknown(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.open = f.open
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	tp := s.topic(testTopic)
	tp.noteGap(500, 600) // a range of sequences the log does not hold and does not list
	if !s.Stat().Topics[testTopic].HolesUnknown {
		t.Fatal("a gap the log does not list did not mark the topic")
	}
	f.arm(syncFailLose)
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 6, 1)); !errors.Is(err, errStorage) {
		t.Fatalf("the append whose flush failed returned %v, want a storage error", err)
	}
	waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	if st := s.Stat().Topics[testTopic]; st.Reopens != 1 || st.HolesUnknown {
		t.Fatalf("after the reopen: reopens %d, holes unknown %v, want 1 and false", st.Reopens, st.HolesUnknown)
	}
}

// scanErrorAfter is a log whose first Scan hands over after records and then
// fails, as a read of a segment that gives way part-way does.
type scanErrorAfter struct {
	topicLog
	after int
	fired atomic.Bool
}

var errScanFault = errors.New("injected scan fault")

func (l *scanErrorAfter) Scan(offset uint64, limit int, fn func(quill.Record) bool) error {
	if !l.fired.CompareAndSwap(false, true) {
		return l.topicLog.Scan(offset, limit, fn)
	}
	n := 0
	if err := l.topicLog.Scan(offset, limit, func(r quill.Record) bool {
		if n == l.after {
			return false
		}
		n++
		return fn(r)
	}); err != nil {
		return err
	}
	return errScanFault
}

// An error the rebuild meets after it has folded records is not the end of it:
// the scan that starts where they end meets it again, if it is real, and goes
// on if it was a fault of the moment (rebuild.go). An error before any record
// is the end, since the rebuild could not go on from there.
func TestARebuildGoesOnAfterAScanErrorThatFollowsRecords(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 6)
	mustAppend(t, s, "edge", sid(2), 1, 6)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checkpointPath(cfg)); err != nil {
		t.Fatal(err)
	}

	faulty := &scanErrorAfter{after: 5}
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		faulty.topicLog = l
		return faulty, err
	}
	s = start(t, cfg) // fails the test if the rebuild gives up
	if !faulty.fired.Load() {
		t.Fatal("the rebuild never scanned the log")
	}
	for _, id := range []envelope.StreamID{sid(1), sid(2)} {
		if ack := mustAppend(t, s, "edge", id, 1, 6); ack.Duplicates != 6 || ack.Accepted != 0 {
			t.Fatalf("stream %x: the retry of its stored records answered %+v: the rebuild did not fold them all", id[:2], ack)
		}
	}

	// An error before any record is the end of the rebuild, and the topic is not served.
	failing := &scanErrorAfter{after: 0}
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		failing.topicLog = l
		return failing, err
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checkpointPath(cfg)); err != nil { // the close wrote one, and with it nothing is scanned
		t.Fatal(err)
	}
	if _, err := New(cfg); !errors.Is(err, errScanFault) {
		t.Fatalf("a scan that fails before any record: New returned %v, want the scan's error", err)
	}
}

// A rebuild takes a record at the mark itself as a fall: the stream was reset
// to N−1 and N was sent again, so the log holds N twice, and the rebuilt table
// counts the one reset, as the table that ran the reset did.
func TestARebuildOverTheSameSequenceTwiceCountsAReset(t *testing.T) {
	cfg := testConfig(t)
	cfg.Authorizer = resetOnly{"operator-edge"}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "operator-edge", sid(1), 1, 10)
	to := uint64(9)
	get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "operator-edge", "", wire.ResetRequest{To: &to, Reason: "edge restored"})
	if ack := mustAppend(t, s, "operator-edge", sid(1), 10, 1); ack.Accepted != 1 {
		t.Fatalf("sequence 10 again after the reset: %+v", ack)
	}
	live := streamOf(t, s, "operator-edge", sid(1))
	if live.HWM != 10 || live.Resets != 1 {
		t.Fatalf("the table that ran the reset: %+v", live)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checkpointPath(cfg)); err != nil {
		t.Fatal(err)
	}
	s = start(t, cfg)
	if got := streamOf(t, s, "operator-edge", sid(1)); got.HWM != 10 || got.Resets != 1 || got.GapsTotal != 0 {
		t.Fatalf("the rebuilt table (the log holds sequence 10 twice): %+v", got)
	}
}
