package ship

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/server"
)

// swapped is a relay whose server can be replaced while a shipper is connected
// to it: the endpoint stays and the root behind it changes, as when a relay is
// stopped, restored from a backup and started again at the same address.
type swapped struct {
	*relay
	cur atomic.Pointer[server.Server]
	off atomic.Bool // while set, every request dies without an answer
}

func startSwapped(t *testing.T) *swapped {
	t.Helper()
	w := &swapped{relay: &relay{root: filepath.Join(t.TempDir(), "relay")}}
	w.srv = w.open(t, w.root)
	w.ts = httptest.NewUnstartedServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if w.off.Load() {
			panic(http.ErrAbortHandler)
		}
		w.cur.Load().Handler().ServeHTTP(rw, req)
	}))
	w.ts.EnableHTTP2 = true
	w.ts.TLS = testRelay.TLS()
	w.ts.StartTLS()
	t.Cleanup(func() { w.ts.Close(); w.cur.Load().Close() })
	return w
}

func (w *swapped) open(t *testing.T, root string) *server.Server {
	t.Helper()
	srv, err := server.New(server.Config{
		Root:          root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: fixedPrincipal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&w.log, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	w.cur.Store(srv)
	return srv
}

// snapshot copies the relay's root while the relay is stopped, and starts it again.
func (w *swapped) snapshot(t *testing.T) string {
	t.Helper()
	w.cur.Load().Close()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.CopyFS(snap, os.DirFS(w.root)); err != nil {
		t.Fatal(err)
	}
	w.srv = w.open(t, w.root)
	return snap
}

// stop makes the relay unreachable and closes its server.
func (w *swapped) stop() {
	w.off.Store(true)
	w.cur.Load().Close()
}

// restore starts the relay at its address on a copy of snap, and makes it reachable.
func (w *swapped) restore(t *testing.T, snap string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(root, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	w.root = root
	w.srv = w.open(t, root)
	w.off.Store(false)
}

// wantWholeStream fails unless the relay holds the edge's sequences 1..n once
// each, in order, and records no gap in the stream.
func wantWholeStream(t *testing.T, w *swapped, run *running, id envelope.StreamID, n uint64) {
	t.Helper()
	seqs, _ := central(t, w.relay, id)
	for i, s := range seqs {
		if s != uint64(i+1) {
			t.Fatalf("the relay holds %v: position %d is sequence %d, not once each from 1\nshipper log:\n%s", clip(seqs), i+1, s, run.log.String())
		}
	}
	if uint64(len(seqs)) != n {
		t.Fatalf("the relay holds %d of %d records, last %v\nshipper log:\n%s", len(seqs), n, seqs[max(0, len(seqs)-3):], run.log.String())
	}
	if info, _ := relayStream(t, w.relay, id); info.HWM != n || info.GapsTotal != 0 {
		t.Errorf("the relay's stream = %+v, want HWM %d and no gap\nshipper log:\n%s", info, n, run.log.String())
	}
}

// A shipper that is running when the relay is restored from an older backup
// ships what the relay lost, as one that starts afterwards does (decision 93).
// It used to find out only at start: its next batch landed above the restored
// mark and the relay recorded the lost range as a gap, for records the edge
// still held.
func TestAShipperRunningThroughARestoreShipsWhatTheRelayLost(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)
	w := startSwapped(t)
	run := start(t, w.relay, dir, func(c *Config) { c.idle = 20 * time.Millisecond })
	shippedTo(t, run, 60)
	id := run.s.Stat().StreamID
	snap := w.snapshot(t) // the backup, at 60
	write(t, edge, "a", 40)
	shippedTo(t, run, 100)
	w.stop() // the relay is lost and restored from the backup
	w.restore(t, snap)
	time.Sleep(100 * time.Millisecond) // the shipper has nothing to send for longer than its idle limit
	write(t, edge, "a", 10)
	shippedTo(t, run, 110)
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	wantWholeStream(t, w, run, id, 110)
}

// A relay restored while a send is being retried takes the batch above its
// mark and records the range it lost as a gap: nothing the shipper asks first
// can prevent that, and the records are no longer shipped again, because the
// relay stores by its mark. The shipper says so at Warn, with the range, and
// counts it, where it used to say it at Info once a minute and count nothing: the
// edge deleted nothing, so the relay lost the range, and the edge may still hold it.
func TestAGapOverARangeTheRelayLostIsAWarnAndIsCounted(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)
	w := startSwapped(t)
	run := start(t, w.relay, dir, nil)
	shippedTo(t, run, 60)
	id := run.s.Stat().StreamID
	snap := w.snapshot(t) // the backup, at 60
	write(t, edge, "a", 40)
	shippedTo(t, run, 100)
	w.stop()
	write(t, edge, "a", 10)
	waitFor(t, "the shipper to retry", func() bool { return run.s.Stat().Retries > 0 })
	w.restore(t, snap)
	shippedTo(t, run, 110)
	st := run.s.Stat()
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.Gaps != 1 {
		t.Errorf("Stat.Gaps = %d, want 1", st.Gaps)
	}
	// A7 second reader, Y-82 (iii): the range is not shipped again, so the relay
	// holds 1..60 and 101..110 and the shipper counted no duplicate.
	if st.Duplicates != 0 {
		t.Errorf("Stat.Duplicates = %d, want 0", st.Duplicates)
	}
	seqs, _ := central(t, w.relay, id)
	for i, seq := range seqs {
		if want := uint64(i+1) + 40*uint64(i/60); seq != want {
			t.Fatalf("the relay holds %v: position %d is sequence %d, want %d (1..60, then 101..110)", clip(seqs), i+1, seq, want)
		}
	}
	if len(seqs) != 70 {
		t.Errorf("the relay holds %d records of the stream, want 70 (1..60 and 101..110)", len(seqs))
	}
	var warns []string
	for _, line := range strings.Split(run.log.String(), "\n") {
		if strings.Contains(line, "level=WARN") && strings.Contains(line, "records this shipper shipped may be missing") {
			warns = append(warns, line)
		}
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "from=61 to=100 sequences=40") || !strings.Contains(warns[0], "the edge may still hold them") {
		t.Errorf("the Warn lines are %q, want one naming 61 to 100\nshipper log:\n%s", warns, run.log.String())
	}
	if strings.Contains(run.log.String(), "the relay recorded a gap in the stream") {
		t.Errorf("the Info line for an edge deletion was written for a range the edge still holds:\n%s", run.log.String())
	}
}

// What the edge deleted is still said at Info, and counted once by the edge's
// own line: the relay's gap over it is not a loss of the relay's.
func TestAGapOverWhatTheEdgeDeletedStaysAnInfoLine(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 3 * 4096})
	write(t, edge, "a", 50)
	r := startRelay(t)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 50)
	run.end()
	// The shipper is not running while the edge's cap deletes what it has not shipped.
	for range 6 {
		write(t, edge, "a", 250)
	}
	st, err := edge.Stat()
	if err != nil || st.First <= 51 {
		t.Fatalf("the edge's first record is %d (%v): the cap did not delete past the shipper's offset", st.First, err)
	}
	run = start(t, r, dir, nil)
	shippedTo(t, run, st.Head)
	got := run.s.Stat()
	run.end()
	if got.Gaps != 1 {
		t.Errorf("Stat.Gaps = %d, want 1 (the edge's deletion)", got.Gaps)
	}
	if strings.Contains(run.log.String(), "records this shipper shipped may be missing") {
		t.Errorf("a range the edge deleted was said to be lost by the relay:\n%s", run.log.String())
	}
	if !strings.Contains(run.log.String(), "level=INFO msg=\"the relay recorded a gap in the stream\"") {
		t.Errorf("the Info line is missing:\n%s", run.log.String())
	}
}

// A shipper whose last send needed a retry looks at the relay's mark before it
// sends the next batch, even when it has not been idle: the relay was unreachable
// a moment ago, and may have been restored since (decision 93). Here the relay is
// restored between two batches that follow each other at once.
func TestAShipperLooksAtTheRelayAfterASendItRetried(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)
	w := startSwapped(t)
	run := start(t, w.relay, dir, nil) // the default idle limit: this test is never idle for it
	shippedTo(t, run, 60)
	id := run.s.Stat().StreamID
	snap := w.snapshot(t) // the backup, at 60
	write(t, edge, "a", 40)
	shippedTo(t, run, 100)
	w.off.Store(true) // unreachable, not restored
	write(t, edge, "a", 10)
	waitFor(t, "the shipper to retry", func() bool { return run.s.Stat().Retries > 0 })
	w.off.Store(false)
	shippedTo(t, run, 110)
	w.stop() // now restored, before the next batch
	w.restore(t, snap)
	write(t, edge, "a", 10)
	shippedTo(t, run, 120)
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	wantWholeStream(t, w, run, id, 120)
}

// otherHistory appends to the relay, as the edge's stream, a record at seq that
// is not the one the edge holds: what the relay has stored of another history
// of the same log, as when the edge was restored from a backup (G6, decision 9).
func otherHistory(t *testing.T, r *relay, id envelope.StreamID, seq uint64) {
	t.Helper()
	ack, err := dial(t, r.ts.URL).Stream(testTopic, id).Append(context.Background(), seq, []client.StreamRecord{{SourceAt: 1, Payload: payload("b", seq)}})
	if err != nil || ack.Accepted != 1 || ack.HWM != seq {
		t.Fatalf("the other history's record %d: %+v, %v", seq, ack, err)
	}
}

// wantDivergedStop fails unless run ended with a RewoundError that says the
// record at the relay's mark differs, for a relay at mark and an edge at head,
// and the relay holds mark records of which the last is the other history's.
func wantDivergedStop(t *testing.T, r *relay, run *running, id envelope.StreamID, mark, head uint64) {
	t.Helper()
	err := finished(t, run)
	var rw *RewoundError
	if !errors.As(err, &rw) || !rw.Differs || rw.RelayHWM != mark || rw.EdgeHead != head {
		t.Fatalf("Run = %v, want a RewoundError with Differs, relay mark %d and edge head %d\nshipper log:\n%s", err, mark, head, run.log.String())
	}
	seqs, payloads := central(t, r, id)
	if uint64(len(seqs)) != mark || payloads[mark-1] != string(payload("b", mark)) {
		t.Fatalf("the relay holds %d records, want %d with the last from the other history\nshipper log:\n%s", len(seqs), mark, run.log.String())
	}
}

// A shipper that is running looks at the relay's mark after it has been idle,
// and stops if the edge log has a different record there than the relay holds: it
// cannot see that from an ack, because the mark is not above the head. Without
// the stop it ships on, and the edge's record at the mark is dropped as a
// duplicate of the other history's (G6, decisions 9 and 93). The idle limit is
// one nanosecond, so that every batch is preceded by the look.
func TestARunningShipperThatFindsTheEdgeDivergedBeforeTheNextBatchStopsAndShipsNothing(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)
	run := start(t, r, dir, func(c *Config) { c.idle = time.Nanosecond })
	shippedTo(t, run, 60)
	id := run.s.Stat().StreamID
	otherHistory(t, r, id, 61)
	write(t, edge, "a", 1) // the edge's own 61
	wantDivergedStop(t, r, run, id, 61, 61)
	if st := run.s.Stat(); st.Shipped != 60 || st.Duplicates != 0 || st.Offset != 61 {
		t.Errorf("Stat = %+v, want 60 shipped, no duplicate and the offset still at 61", st)
	}
}

// The same stop for the other reason the shipper looks: the last send was
// retried. The relay is back, restored to the other history, when the retried
// batch lands, which the mark in its ack cannot tell; the look before the batch
// that follows does.
func TestARunningShipperThatFindsTheEdgeDivergedAfterARetriedSendStopsAndShipsNothing(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)
	w := startSwapped(t)
	run := start(t, w.relay, dir, nil) // the default idle limit: this test is never idle for it
	shippedTo(t, run, 60)
	id := run.s.Stat().StreamID
	otherHistory(t, w.relay, id, 61)
	other := w.snapshot(t) // the relay as it will be restored: the other history, at 61
	w.stop()
	write(t, edge, "a", 1) // the edge's own 61
	waitFor(t, "the shipper to retry", func() bool { return run.s.Stat().Retries > 0 })
	w.restore(t, other)
	shippedTo(t, run, 61) // the retried batch was taken as a duplicate
	write(t, edge, "a", 1)
	wantDivergedStop(t, w.relay, run, id, 61, 62)
	if st := run.s.Stat(); st.Shipped != 60 || st.Duplicates != 1 || st.Offset != 62 {
		t.Errorf("Stat = %+v, want 60 shipped, the retried 61 a duplicate and the offset at 62", st)
	}
}
