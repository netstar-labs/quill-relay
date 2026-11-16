package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
	"github.com/netstar-labs/quill-relay/server"
)

// produce appends n records on a new client's stream and waits until they are durable.
func produce(t testing.TB, r *relay, p *Producer, n int) {
	t.Helper()
	var last uint64
	for range n {
		seq, err := p.Append(payloadFor(0))
		if err != nil {
			t.Fatal(err)
		}
		last = seq
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := p.Sync(ctx, last); err != nil {
		t.Fatal(err)
	}
}

// collect drains a sequence, returning the central sequences and the error that ended it.
func collect(seq func(func(Record, error) bool)) (seqs []uint64, err error) {
	for rec, e := range seq {
		if e != nil {
			return seqs, e
		}
		seqs = append(seqs, rec.Seq)
	}
	return seqs, nil
}

func span(from, to uint64) []uint64 {
	var out []uint64
	for s := from; s <= to; s++ {
		out = append(out, s)
	}
	return out
}

func TestReaderReadsWhatWasAppended(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	begun := time.Now()
	produce(t, r, p, 50)
	rd := c.Reader(testTopic)

	recs, err := rd.Read(1, 10)
	if err != nil || len(recs) != 10 {
		t.Fatalf("Read(1, 10) = %d records, %v", len(recs), err)
	}
	for i, rec := range recs {
		if rec.Seq != uint64(i+1) || rec.StreamSeq != uint64(i+1) || rec.Principal != "edge" || rec.StreamID != p.StreamID() ||
			string(rec.Payload) != "record-0" || rec.At < begun.Unix() || rec.SourceAt < begun.Unix() {
			t.Fatalf("record %d: %+v", i, rec)
		}
	}
	if recs, err := rd.Read(1, 0); err != nil || len(recs) != 50 {
		t.Fatalf("Read(1, 0) = %d records, %v", len(recs), err)
	}
	for _, off := range []uint64{51, 1000} {
		if recs, err := rd.Read(off, 0); err != nil || len(recs) != 0 {
			t.Fatalf("Read(%d) = %d records, %v", off, len(recs), err)
		}
	}
	if seqs, err := collect(rd.Records(context.Background(), 41)); err != nil || !slices.Equal(seqs, span(41, 50)) {
		t.Fatalf("Records(41) = %v, %v", seqs, err)
	}
	if seqs, err := collect(rd.Records(context.Background(), 51)); err != nil || len(seqs) != 0 {
		t.Fatalf("Records past the head = %v, %v", seqs, err)
	}
	// Stopping early is allowed.
	for rec := range rd.Records(context.Background(), 1) {
		if rec.Seq != 1 {
			t.Fatalf("first record %d", rec.Seq)
		}
		break
	}
	if head, err := rd.Head(); err != nil || head != 50 {
		t.Fatalf("Head = %d, %v", head, err)
	}
	if st, err := rd.Stat(); err != nil || st.Head != 50 || st.First != 1 || st.Records != 50 || st.Segments != 1 || st.Holes != nil || st.DedupIncomplete {
		t.Fatalf("Stat = %+v, %v", st, err)
	}
	if off, err := rd.OffsetForTime(begun.Add(-time.Minute)); err != nil || off != 1 {
		t.Fatalf("OffsetForTime before everything = %d, %v", off, err)
	}
	if off, err := rd.OffsetForTime(begun.Add(time.Hour)); err != nil || off != 51 {
		t.Fatalf("OffsetForTime after everything = %d, %v", off, err)
	}
	if topics, err := c.Topics(); err != nil || fmt.Sprint(topics) != "[events]" {
		t.Fatalf("Topics = %v, %v", topics, err)
	}
	// ReadWait returns what is there at once, and waits for what is not.
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if recs, err := rd.ReadWait(ctx, 50, 5); err != nil || len(recs) != 1 {
		t.Fatalf("ReadWait at the last record = %d, %v", len(recs), err)
	}
	if recs, err := rd.ReadWait(ctx, 51, 5); !errors.Is(err, context.DeadlineExceeded) || recs != nil {
		t.Fatalf("ReadWait past the head = %v, %v", recs, err)
	}
	// A topic that does not exist is a refusal no retry can change, for every call.
	nope := c.Reader("nope")
	var se *StatusError
	if _, err := nope.Read(1, 1); !errors.As(err, &se) || se.Status != 404 || !se.Permanent() {
		t.Fatalf("Read of an unknown topic: %v", err)
	}
	if _, err := nope.ReadWait(context.Background(), 1, 1); !errors.As(err, &se) {
		t.Fatalf("ReadWait of an unknown topic: %v", err)
	}
	if _, err := collect(nope.Follow(context.Background(), 1)); !errors.As(err, &se) {
		t.Fatalf("Follow of an unknown topic: %v", err)
	}
	if _, err := collect(nope.Records(context.Background(), 1)); !errors.As(err, &se) {
		t.Fatalf("Records of an unknown topic: %v", err)
	}
	if _, err := nope.Stat(); !errors.As(err, &se) {
		t.Fatalf("Stat of an unknown topic: %v", err)
	}
	if _, err := nope.Consumer("x", quill.ConsumerOptions{}); !errors.As(err, &se) {
		t.Fatalf("Consumer of an unknown topic: %v", err)
	}
}

// T15 (G7): a remote read never skips a gap. Across a retention gap and across
// a hole, the relay answers 416 with the range, the client surfaces quill's
// *GapError, and Follow resumes from To + 1.
func TestGapsOverTheWire(t *testing.T) {
	r := startRelayWith(t, func(cfg *server.Config) {
		cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 5 * 4096}
	}, nil)
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	for range 20 {
		produce(t, r, p, 100)
	}
	rd := c.Reader(testTopic)
	st, err := rd.Stat()
	if err != nil || st.First <= 1 || st.Head != 2000 {
		t.Fatalf("the size cap deleted nothing: %+v, %v", st, err)
	}

	// The retention gap: everything before the first retained record.
	var gap *quill.GapError
	if recs, err := rd.Read(1, 10); !errors.As(err, &gap) || gap.From != 1 || gap.To != st.First-1 || recs != nil {
		t.Fatalf("Read(1) across the retention gap = %v, %v (first retained %d)", recs, err, st.First)
	}
	if _, err := rd.Read(st.First-1, 10); !errors.As(err, &gap) || gap.From != st.First-1 || gap.To != st.First-1 {
		t.Fatalf("Read at the last deleted record: %v", err)
	}
	if seqs, err := collect(rd.Records(context.Background(), 1)); !errors.As(err, &gap) || len(seqs) != 0 {
		t.Fatalf("Records(1) = %v, %v", seqs, err)
	}
	if seqs, err := collect(rd.Follow(context.Background(), 1)); !errors.As(err, &gap) || len(seqs) != 0 {
		t.Fatalf("Follow(1) = %v, %v", seqs, err)
	}
	if seqs, err := collect(rd.Records(context.Background(), gap.To+1)); err != nil || !slices.Equal(seqs, span(st.First, 2000)) {
		t.Fatalf("Records from To+1: %d records, %v", len(seqs), err)
	}

	// A hole: a sealed segment in the middle goes missing while the relay is down.
	// The segment that goes is one holding records with another holding records on
	// each side of it: the size cap deletes the oldest segments as it goes, so how many
	// are left varies, and the newest file is empty when a segment has just rolled. A
	// gate run met 'the last valid sequence is 1900 but quill.tail says 2000 is
	// durable' when the file at len/2 was the last one with records: that loses the
	// tail, which quill rightly calls a corrupt log, not a hole.
	r.stop(t)
	segments, err := filepath.Glob(filepath.Join(r.root, testTopic, "*.log"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(segments)
	var full []string // the segments that hold records
	var onDisk []string
	for _, sg := range segments {
		fi, err := os.Stat(sg)
		if err != nil {
			t.Fatal(err)
		}
		onDisk = append(onDisk, fmt.Sprintf("%s %d", filepath.Base(sg), fi.Size()))
		if fi.Size() > 0 {
			full = append(full, sg)
		}
	}
	tail, _ := os.ReadFile(filepath.Join(r.root, testTopic, "quill.tail"))
	t.Logf("segments before the removal: %v; quill.tail %s", onDisk, tail)
	if len(full) < 3 {
		t.Fatalf("%d segments hold records, want at least 3 to take one from the middle of: %v", len(full), onDisk)
	}
	if err := os.Remove(full[len(full)/2]); err != nil {
		t.Fatal(err)
	}
	r.start(t)
	st, err = rd.Stat()
	// The checkpoint Close wrote covers every record, the lost ones included, so
	// deduplication state is whole: only reading is affected.
	if err != nil || len(st.Holes) != 1 || st.DedupIncomplete {
		t.Fatalf("after losing a segment: %+v, %v", st, err)
	}
	hole := st.Holes[0]
	if hole.From <= st.First || hole.To >= st.Head {
		t.Fatalf("the hole %+v is not in the middle of %d … %d", hole, st.First, st.Head)
	}
	// A read that starts before the hole returns the records before it, and the
	// next read, at the hole, is the gap: nothing is skipped.
	seqs, err := collect(rd.Records(context.Background(), st.First))
	if !errors.As(err, &gap) || gap.From != hole.From || gap.To != hole.To || !slices.Equal(seqs, span(st.First, hole.From-1)) {
		t.Fatalf("Records across the hole: %d records ending %v, then %v; hole %+v", len(seqs), seqs[len(seqs)-1:], err, hole)
	}
	if _, err := rd.Read(hole.From+1, 1); !errors.As(err, &gap) || gap.From != hole.From+1 || gap.To != hole.To {
		t.Fatalf("Read inside the hole: %v", err)
	}
	// Follow meets the same gap, and resumes from To + 1 to the head and beyond.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seqs, err = collect(rd.Follow(ctx, hole.From-3))
	if !errors.As(err, &gap) || !slices.Equal(seqs, span(hole.From-3, hole.From-1)) {
		t.Fatalf("Follow into the hole = %v, %v", seqs, err)
	}
	var after []uint64
	for rec, err := range rd.Follow(ctx, gap.To+1) {
		if err != nil {
			t.Fatalf("Follow from To+1: %v", err)
		}
		after = append(after, rec.Seq)
		if rec.Seq == 2000 {
			produce(t, r, p, 5) // and it goes on to records appended after
		}
		if rec.Seq == 2005 {
			cancel()
		}
	}
	if !slices.Equal(after, span(hole.To+1, 2005)) {
		t.Fatalf("Follow from To+1 yielded %d records, %v … %v", len(after), after[:1], after[len(after)-1:])
	}

	// A consumer meets the gap the same way, and goes past it by committing To + 1.
	cons, err := rd.Consumer("across", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cons.Close()
	if cons.Offset() != st.First {
		t.Fatalf("a new consumer starts at %d, first retained is %d", cons.Offset(), st.First)
	}
	if err := cons.Commit(hole.From); err != nil {
		t.Fatal(err)
	}
	if _, err := cons.Read(10); !errors.As(err, &gap) || gap.From != hole.From || gap.To != hole.To {
		t.Fatalf("a consumer's Read at the hole: %v", err)
	}
	if _, err := collect(cons.Follow(context.Background())); !errors.As(err, &gap) {
		t.Fatalf("a consumer's Follow at the hole: %v", err)
	}
	if err := cons.Commit(gap.To + 1); err != nil {
		t.Fatal(err)
	}
	if recs, err := cons.Read(3); err != nil || len(recs) != 3 || recs[0].Seq != hole.To+1 {
		t.Fatalf("after Commit(To+1): %v, %v", recs, err)
	}
}

// Follow waits for records that are not there yet, and keeps going through a
// relay restart: every record once, in order.
func TestFollowContinuesThroughARelayRestart(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got := make(chan uint64, 100)
	ended := make(chan error, 1)
	go func() {
		for rec, err := range c.Reader(testTopic).Follow(ctx, 1) {
			if err != nil {
				ended <- err
				return
			}
			got <- rec.Seq
		}
		ended <- nil
	}()
	next := uint64(1)
	expect := func(n int) {
		t.Helper()
		for range n {
			select {
			case seq := <-got:
				if seq != next {
					t.Fatalf("Follow yielded %d, want %d", seq, next)
				}
				next++
			case err := <-ended:
				t.Fatalf("Follow ended with %v at %d", err, next)
			case <-time.After(20 * time.Second):
				t.Fatalf("Follow stopped at %d", next)
			}
		}
	}
	produce(t, r, p, 10)
	expect(10)
	r.stop(t)
	time.Sleep(50 * time.Millisecond) // the follower meets 503s
	r.start(t)
	produce(t, r, p, 10)
	expect(10)
	cancel()
	select {
	case err := <-ended:
		if err != nil {
			t.Fatalf("a cancelled Follow ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a cancelled Follow did not end")
	}
}

// T16 (decision 12), from the client: the lease is exclusive and a second
// client is told until when; it is kept while the Consumer is open, however slow
// its owner; Close hands it over at once; and a relay restart loses it, which
// the Consumer reports instead of committing blind.
func TestConsumerLease(t *testing.T) {
	r := startRelayWith(t, func(cfg *server.Config) { cfg.Limits.Lease = 300 * time.Millisecond }, nil)
	c1 := dial(t, r.ts, nil)
	c2 := dial(t, r.ts, nil)
	produce(t, r, c1.Topic(testTopic), 30)

	a, err := c1.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Name() != "billing" || a.Offset() != 1 || a.Protected() {
		t.Fatalf("a new consumer: %s at %d", a.Name(), a.Offset())
	}
	_, err = c2.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	var se *StatusError
	if !errors.Is(err, ErrLeaseHeld) || !errors.As(err, &se) || se.Status != 409 || se.Expires < time.Now().Unix() {
		t.Fatalf("a second client: %v", err)
	}
	recs, err := a.Read(10)
	if err != nil || len(recs) != 10 || recs[0].Seq != 1 {
		t.Fatalf("Read = %v, %v", recs, err)
	}
	// Reading does not move the offset; Commit does.
	if recs, _ = a.Read(10); recs[0].Seq != 1 || a.Offset() != 1 {
		t.Fatalf("a second Read began at %d", recs[0].Seq)
	}
	if err := a.Commit(11); err != nil || a.Offset() != 11 {
		t.Fatalf("Commit = %v, offset %d", err, a.Offset())
	}
	if lag, err := a.Lag(); err != nil || lag != 20 {
		t.Fatalf("Lag = %d, %v", lag, err)
	}
	if seqs, err := collect(a.Records(context.Background())); err != nil || !slices.Equal(seqs, span(11, 30)) {
		t.Fatalf("Records = %v, %v", seqs, err)
	}
	if err := a.Commit(99); err == nil || a.Offset() != 11 {
		t.Fatalf("a commit past the head = %v, offset %d", err, a.Offset())
	}
	// Three lease lengths of doing nothing: the lease is still ours.
	time.Sleep(900 * time.Millisecond)
	if _, err := c2.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{}); !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("after 900 ms idle, a second client got: %v", err)
	}
	if err := a.Commit(16); err != nil {
		t.Fatalf("a commit after 900 ms idle: %v", err)
	}
	// Follow under the lease, from the committed offset.
	ctx, cancel := context.WithCancel(context.Background())
	var followed []uint64
	for rec, err := range a.Follow(ctx) {
		if err != nil {
			t.Fatal(err)
		}
		if followed = append(followed, rec.Seq); rec.Seq == 30 {
			cancel()
		}
	}
	cancel()
	if !slices.Equal(followed, span(16, 30)) {
		t.Fatalf("Follow = %v", followed)
	}
	if recs, err := a.ReadWait(context.Background(), 2); err != nil || len(recs) != 2 || recs[0].Seq != 16 {
		t.Fatalf("ReadWait = %v, %v", recs, err)
	}
	if err := a.SeekToTime(time.Now().Add(time.Hour)); err != nil || a.Offset() != 31 {
		t.Fatalf("SeekToTime past the end = %v, offset %d", err, a.Offset())
	}
	if err := a.Commit(21); err != nil {
		t.Fatal(err)
	}

	// Close hands the consumer over at once, at its committed offset.
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := c2.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{Protect: quill.ProtectOn})
	if err != nil || b.Offset() != 21 || !b.Protected() {
		t.Fatalf("the next holder: %v, %v", b, err)
	}
	for name, err := range map[string]error{
		"Commit": a.Commit(22), "SeekToTime": a.SeekToTime(time.Now()), "Close": a.Close(),
		"Read": second(a.Read(1)), "ReadWait": second(a.ReadWait(context.Background(), 1)), "Lag": second(a.Lag()),
		"Follow": second(collect(a.Follow(context.Background()))), "Records": second(collect(a.Records(context.Background()))),
	} {
		if !errors.Is(err, ErrClosed) {
			t.Errorf("%s on a closed Consumer: %v", name, err)
		}
	}

	// A relay restart loses the lease. The Consumer says so, on every call.
	r.stop(t)
	r.start(t)
	if err := b.Commit(25); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("a commit after the relay restarted: %v", err)
	}
	for name, err := range map[string]error{
		"Commit": b.Commit(25), "Read": second(b.Read(1)), "Lag": second(b.Lag()), "Follow": second(collect(b.Follow(context.Background()))),
	} {
		if !errors.Is(err, ErrLeaseLost) {
			t.Errorf("%s after the lease was lost: %v", name, err)
		}
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close after the lease was lost: %v", err)
	}
	// Taken again, it resumes where the last acknowledged commit left it.
	again, err := c2.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil || again.Offset() != 21 || !again.Protected() {
		t.Fatalf("taken again: %v, %v", again, err)
	}
	again.Close()
}

func second[T any](_ T, err error) error { return err }

// T17 (decision 11, G8): a consumer registered with protection from another
// host is honoured by the relay's own retention, because the relay is an
// ordinary quill writer: its unread segments are kept past Retention, and are
// released when it commits past them, or when ConsumerTTL finds it stale. The
// first case is the control: without a protected consumer the same records go.
func TestARemoteProtectedConsumerHoldsRetention(t *testing.T) {
	for name, c := range map[string]struct {
		protect     bool
		consumerTTL time.Duration
		kept        bool
	}{
		"control: no protected consumer":  {false, 0, false},
		"a protected consumer":            {true, 0, true},
		"a protected consumer gone stale": {true, 2 * time.Second, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startRelayWith(t, func(cfg *server.Config) {
				cfg.Topics[0].Log = quill.Config{Retention: time.Second, PruneInterval: time.Second, SegmentBytes: 4096, ConsumerTTL: c.consumerTTL}
			}, nil)
			cl := dial(t, r.ts, nil)
			rd := cl.Reader(testTopic)
			if c.protect {
				cons, err := rd.Consumer("keeper", quill.ConsumerOptions{Protect: quill.ProtectOn})
				if err != nil {
					t.Fatal(err)
				}
				if err := cons.Close(); err != nil { // protection outlives the lease
					t.Fatal(err)
				}
			}
			// A request is stored as one quill batch, and a batch lands in one
			// segment: many small requests, so that there are many segments.
			for range 30 {
				produce(t, r, cl.Topic(testTopic), 50)
			}
			first := func() uint64 {
				st, err := rd.Stat()
				if err != nil {
					t.Fatal(err)
				}
				if st.Segments < 8 {
					t.Fatalf("only %d segments", st.Segments)
				}
				return st.First
			}
			if c.kept {
				// Six retention periods and as many prune passes: nothing goes.
				time.Sleep(6 * time.Second)
				if got := first(); got != 1 {
					t.Fatalf("retention deleted up to %d under a protected consumer at 1", got)
				}
				// Committed past them, they go.
				cons, err := rd.Consumer("keeper", quill.ConsumerOptions{})
				if err != nil || !cons.Protected() {
					t.Fatalf("taking the consumer again: %v, %v", cons, err)
				}
				defer cons.Close()
				if err := cons.Commit(1400); err != nil {
					t.Fatal(err)
				}
			}
			waitFor(t, "retention to delete the oldest records", func() bool {
				st, err := rd.Stat()
				return err == nil && st.First > 1
			})
		})
	}
}

// T18 (G8): a commit the relay acknowledged survives the relay's SIGKILL.
func TestARemoteCommitSurvivesARelayKill(t *testing.T) {
	root, addr := t.TempDir(), freeAddr(t)
	keyed := newKeyedRelay(t, root, addr)
	c, err := Dial(Options{Identity: keyed.client(), FlushInterval: time.Millisecond, backoff: time.Millisecond, backoffTo: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	rd := c.Reader(testTopic)
	take := func() *Consumer {
		t.Helper()
		var cons *Consumer
		waitFor(t, "the relay to give the lease", func() bool {
			cons, err = rd.Consumer("billing", quill.ConsumerOptions{})
			return err == nil
		})
		return cons
	}
	offset := uint64(1)
	for round := range 5 {
		cmd, ready := relayProcess(t, keyed)
		select {
		case <-ready:
		case <-time.After(20 * time.Second):
			t.Fatal("the relay did not come up")
		}
		produce(t, nil, c.Topic(testTopic), 20)
		cons := take()
		if cons.Offset() != offset {
			t.Fatalf("round %d: the consumer is at %d, the last acknowledged commit was %d", round, cons.Offset(), offset)
		}
		// Commit a few times; the last one acknowledged is what must survive.
		for range 1 + round {
			offset += 3
			if err := cons.Commit(offset); err != nil {
				t.Fatalf("round %d: Commit(%d): %v", round, offset, err)
			}
		}
		cmd.Process.Kill() // at once, with the commit's answer just read
		cmd.Wait()
	}
	if offset != 1+3*15 {
		t.Fatalf("offset %d", offset)
	}
}

// Records ends at the head as it was when the call began, even when a read
// returns records appended since.
func TestRecordsEndsAtTheHeadItStartedWith(t *testing.T) {
	// Seven records a read: the read that reaches record 50 runs on to 56.
	r := startRelayWith(t, func(cfg *server.Config) { cfg.Limits.ReadRecords = 7 }, nil)
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	produce(t, r, p, 50)
	var seqs []uint64
	for rec, err := range c.Reader(testTopic).Records(context.Background(), 1) {
		if err != nil {
			t.Fatal(err)
		}
		if seqs = append(seqs, rec.Seq); rec.Seq == 1 {
			produce(t, r, p, 20)
		}
	}
	if !slices.Equal(seqs, span(1, 50)) {
		t.Fatalf("Records yielded %d records, ending at %v", len(seqs), seqs[len(seqs)-1:])
	}
}

// A read does not size what it allocates from the frame count the relay
// declares (decision 31): a body of frames the size of a few bytes each would
// otherwise buy one Record of 88 bytes per frame. The body here is valid in
// shape and not in content, so the read fails at its first record; whatever the
// read allocated beyond the body it had to hold was sized from the count.
func TestReadDoesNotAllocateFromTheFrameCount(t *testing.T) {
	const bodySize = 16 << 20
	var frames []byte
	var n int
	for seq := uint64(1); len(frames) < bodySize; seq++ {
		frames = wire.AppendFrame(frames, seq, 0, nil)
		n++
	}
	body := append(wire.AppendFramesHeader(nil, n), frames...)
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(body)
	}))
	r := dial(t, ts, nil).Reader(testTopic)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	recs, err := r.Read(1, 0)
	runtime.ReadMemStats(&after)
	if err == nil || len(recs) != 0 {
		t.Fatalf("Read returned %d records, err %v; want the empty envelope of record 1 refused", len(recs), err)
	}
	// Reading the body costs a few times its size; the preallocation, were it
	// made, is n*88 bytes, about 15 times the body.
	if got := after.TotalAlloc - before.TotalAlloc; got > 8*bodySize {
		t.Fatalf("one Read of a %d MiB body with %d frames allocated %d MiB", bodySize>>20, n, got>>20)
	}
}

// A 503 that carries Retry-After holds a long poll back for that long, as it
// does a producer and a stream (protocol.md: a client honours it on every 503).
func TestReadWaitHonoursRetryAfter(t *testing.T) {
	var mu sync.Mutex
	var at []time.Time
	c := dial(t, serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		at = append(at, time.Now())
		n := len(at)
		mu.Unlock()
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNotFound) // permanent: ends the loop
	})), nil)
	var se *StatusError
	if _, err := c.Reader(testTopic).ReadWait(context.Background(), 1, 1); !errors.As(err, &se) || se.Status != http.StatusNotFound {
		t.Fatalf("ReadWait = %v, want the 404", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(at) != 2 {
		t.Fatalf("the relay saw %d reads, want 2", len(at))
	}
	if gap := at[1].Sub(at[0]); gap < 900*time.Millisecond || gap > 3*time.Second {
		t.Errorf("re-polled after %v, want about the 1s that Retry-After asked", gap)
	}
}
