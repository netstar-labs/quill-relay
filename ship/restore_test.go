package ship

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/server"
)

// relayOn is a relay on the given root, for a test that restores one.
func relayOn(t *testing.T, root string) *relay {
	t.Helper()
	r := &relay{root: root}
	var err error
	r.srv, err = server.New(server.Config{
		Root:          root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: fixedPrincipal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&r.log, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	r.ts = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { r.srv.Handler().ServeHTTP(w, req) }))
	r.ts.EnableHTTP2 = true
	r.ts.TLS = testRelay.TLS()
	r.ts.StartTLS()
	t.Cleanup(func() { r.ts.Close(); r.srv.Close() })
	return r
}

// restored builds the situation of a relay restored from a backup older than
// what the edge shipped: the edge wrote 1..60 and the relay took them; a copy of
// that relay's root was kept; the edge wrote 61..100 and the first relay took
// those too and was lost; the edge wrote 101..110; the relay is the copy.
func restored(t *testing.T) (dir string, c *relay, id [16]byte) {
	t.Helper()
	dir = edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)

	rootA := filepath.Join(t.TempDir(), "relay")
	a := relayOn(t, rootA)
	run := start(t, a, dir, nil)
	shippedTo(t, run, 60)
	id = run.s.Stat().StreamID
	run.end()
	a.ts.Close()
	a.srv.Close()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.CopyFS(snap, os.DirFS(rootA)); err != nil {
		t.Fatal(err)
	}

	rootB := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootB, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	b := relayOn(t, rootB)
	write(t, edge, "a", 40)
	run = start(t, b, dir, nil)
	shippedTo(t, run, 100)
	run.end()
	b.ts.Close()
	b.srv.Close()

	rootC := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootC, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	c = relayOn(t, rootC)
	write(t, edge, "a", 10)
	return dir, c, id
}

// A relay restored from an older backup holds less than the shipper's consumer
// says was shipped. The edge still has the records the relay lost, and the shipper
// used to ship on from its own offset, so they stayed lost and the relay recorded a
// gap. It now ships again from the relay's mark (decision 93).
func TestARelayRestoredFromABackupGetsWhatTheEdgeStillHolds(t *testing.T) {
	dir, c, id := restored(t)
	run := start(t, c, dir, nil)
	shippedTo(t, run, 110)
	seqs, _ := central(t, c, id)
	if len(seqs) != 110 {
		t.Fatalf("the restored relay holds %d of 110 records (first %v, last %v)\nshipper log:\n%s", len(seqs), clip(seqs), seqs[max(0, len(seqs)-3):], run.log.String())
	}
	for i, s := range seqs {
		if s != uint64(i+1) {
			t.Fatalf("position %d holds sequence %d: not once each and in order", i+1, s)
		}
	}
	if !strings.Contains(run.log.String(), "shipping again from the relay's mark") {
		t.Errorf("the shipper did not say it was shipping again:\n%s", run.log.String())
	}
}

// A relay restored from a backup taken one record ago holds one record less than
// the shipper's consumer says was shipped. That record is shipped again, and only
// that one: the edge's offset is two above the relay's mark, which is the least
// gap the shipper acts on (decision 93).
func TestARelayOneRecordBehindGetsThatRecordOnceAndNoDuplicate(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)

	a := relayOn(t, filepath.Join(t.TempDir(), "relay"))
	run := start(t, a, dir, nil)
	shippedTo(t, run, 20)
	id := run.s.Stat().StreamID
	run.end()
	a.ts.Close()
	a.srv.Close()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.CopyFS(snap, os.DirFS(a.root)); err != nil {
		t.Fatal(err)
	}

	// The first relay takes record 21 too, and is lost.
	root := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(root, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	b := relayOn(t, root)
	write(t, edge, "a", 1)
	run = start(t, b, dir, nil)
	shippedTo(t, run, 21)
	run.end()
	b.ts.Close()
	b.srv.Close()

	// The relay is the backup, at 20, and the edge's offset is 22.
	root = filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(root, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	c := relayOn(t, root)
	write(t, edge, "a", 5)
	run = start(t, c, dir, nil)
	shippedTo(t, run, 26)
	st := run.s.Stat()
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	wantStored(t, c, id, "a", 1, 26)
	if st.Shipped != 6 || st.Duplicates != 0 || st.Gaps != 0 {
		t.Errorf("Stat = %+v, want 6 shipped (21 to 26), no duplicate and no gap\nshipper log:\n%s", st, run.log.String())
	}
	if !strings.Contains(run.log.String(), "shipping again from the relay's mark") || !strings.Contains(run.log.String(), "from=21 ") {
		t.Errorf("the shipper did not say it was shipping again from 21:\n%s", run.log.String())
	}
}

// A shipper that is caught up with its relay has an offset one above the relay's
// mark. That is not a relay that lost records, and a restart says nothing of it.
func TestARestartedShipperThatIsCaughtUpDoesNotSayTheRelayLostRecords(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 20)
	run.end()
	write(t, edge, "a", 2)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 22)
	st := run.s.Stat()
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.Shipped != 2 || st.Duplicates != 0 {
		t.Errorf("Stat = %+v, want 2 shipped and no duplicate", st)
	}
	if strings.Contains(run.log.String(), "the relay's mark is below") || strings.Contains(run.log.String(), "shipping again") {
		t.Errorf("a shipper that was caught up said the relay lost records:\n%s", run.log.String())
	}
}

// A relay restored from an older backup whose mark is below what the edge has
// since deleted: the edge's size cap removed records the relay lacks, so the
// shipper cannot take its consumer back to the relay's mark. It used to fail
// every start (a consumer cannot go below the first retained record) and a
// reset refused too. The lost range is a gap, as for any shipper (decision 93).
func TestARelayRestoredBelowWhatTheEdgeDeletedGetsWhatRemainsAndRecordsTheGap(t *testing.T) {
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 3 * 4096})
	stat := func() quill.Stats {
		t.Helper()
		st, err := edge.Stat()
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	write(t, edge, "a", 50)

	rootA := filepath.Join(t.TempDir(), "relay")
	a := relayOn(t, rootA)
	run := start(t, a, dir, nil)
	shippedTo(t, run, 50)
	id := run.s.Stat().StreamID
	run.end()
	a.ts.Close()
	a.srv.Close()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.CopyFS(snap, os.DirFS(rootA)); err != nil {
		t.Fatal(err)
	}

	// The first relay takes on, and the edge's cap deletes what it has shipped.
	rootB := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootB, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	b := relayOn(t, rootB)
	run = start(t, b, dir, nil)
	for range 6 {
		write(t, edge, "a", 250)
		shippedTo(t, run, stat().Head)
	}
	run.end()
	b.ts.Close()
	b.srv.Close()
	st := stat()
	if st.First <= 51 {
		t.Fatalf("the edge's first retained record is %d: the cap did not delete below the relay's mark", st.First)
	}

	// The relay is the backup again: its mark is 50, below the edge's first record.
	rootC := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootC, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	c := relayOn(t, rootC)
	run = start(t, c, dir, nil)
	want := st.Head - st.First + 1
	for deadline := time.Now().Add(30 * time.Second); run.s.Stat().Shipped < want; time.Sleep(5 * time.Millisecond) {
		select {
		case err := <-run.done:
			run.done <- err
			t.Fatalf("Run ended with %v before shipping what the edge holds\nshipper log:\n%s", err, run.log.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %d of %d records shipped\nshipper log:\n%s", run.s.Stat().Shipped, want, run.log.String())
		}
	}
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	seqs, _ := central(t, c, id)
	if uint64(len(seqs)) != 50+want {
		t.Fatalf("the relay holds %d records, want 1..50 and %d..%d: %v", len(seqs), st.First, st.Head, clip(seqs))
	}
	for i, s := range seqs {
		w := uint64(i + 1)
		if i >= 50 {
			w = st.First + uint64(i-50)
		}
		if s != w {
			t.Fatalf("position %d holds sequence %d, want %d", i+1, s, w)
		}
	}
	info, _ := relayStream(t, c, id)
	if info.HWM != st.Head || info.GapsTotal != 1 || len(info.Gaps) != 1 || info.Gaps[0].From != 51 || info.Gaps[0].To != st.First-1 {
		t.Errorf("the relay's stream = %+v, want HWM %d and one gap 51..%d", info, st.Head, st.First-1)
	}
	// The shipper names the range that is lost to everyone, at Warn: an operator
	// who reads only Warn lines must be able to tell which records are gone.
	wantLost := fmt.Sprintf("level=WARN msg=%q from=51 to=%d\n", "the edge log deleted records the relay lacks before they were shipped again; they are lost", st.First-1)
	if !strings.Contains(run.log.String(), wantLost) {
		t.Errorf("the shipper's log does not name the lost range 51..%d; want the line %q in:\n%s", st.First-1, wantLost, run.log.String())
	}
}
