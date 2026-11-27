package ship

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/server"
)

const noSumWarn = "the relay's record at the mark is not available"

// cappedRelay is a relay whose log keeps about three segments, so that records
// a stream stored are deleted by the relay's own cap once enough others come.
func cappedRelay(t *testing.T) *relay {
	t.Helper()
	r := &relay{root: filepath.Join(t.TempDir(), "relay")}
	var err error
	r.srv, err = server.New(server.Config{
		Root:          r.root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 3 * 4096}}},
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

// forget has another stream fill the relay's log until its cap has deleted the
// record the stream id's mark names: the relay still knows the stream and has no
// sum to give for it.
func forget(t *testing.T, r *relay, id envelope.StreamID) {
	t.Helper()
	other := dial(t, r.ts.URL).Stream(testTopic, envelope.StreamID{0xee, 1})
	recs := make([]client.StreamRecord, 100)
	for i := range recs {
		recs[i] = client.StreamRecord{SourceAt: 1, Payload: bytes.Repeat([]byte{'x'}, 100)}
	}
	for first := uint64(1); first < 2000; first += 100 {
		if _, err := other.Append(context.Background(), first, recs); err != nil {
			t.Fatal(err)
		}
		if info, ok := relayStream(t, r, id); ok && info.LastSum == "" {
			return
		}
	}
	t.Fatal("the relay's cap never deleted the stream's last record")
}

// shippedEdge builds an edge log of 50 records shipped to r, with a copy of the
// log taken at 30. It returns the directory, the stream and the copy.
func shippedEdge(t *testing.T, r *relay) (dir string, id envelope.StreamID, backup string) {
	t.Helper()
	dir = edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 30)
	edge.Close()
	backup = filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 50)
	id = run.s.Stat().StreamID
	run.end()
	edge.Close()
	return dir, id, backup
}

func restoreFrom(t *testing.T, dir, backup string) *quill.Log {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	return openEdge(t, dir, quill.Config{})
}

// When the relay's own cap has deleted the record its mark names, the relay has
// no sum to compare, so a restored edge log whose head is at or above the mark
// cannot be told from an intact one, and its records at or below the mark are
// dropped as duplicates. The shipper says so, once, and ships as before.
func TestAMarkWithoutASumAndAnEdgeLogAtOrAboveItIsAWarnOnce(t *testing.T) {
	r := cappedRelay(t)
	dir, id, backup := shippedEdge(t, r)
	forget(t, r, id)

	edge := restoreFrom(t, dir, backup)
	write(t, edge, "b", 40) // head 70, above the mark of 50
	run := start(t, r, dir, nil)
	shippedTo(t, run, 70)
	if err := run.end(); err != nil {
		t.Fatalf("Run returned %v", err)
	}
	log := run.log.String()
	if n := strings.Count(log, noSumWarn); n != 1 {
		t.Fatalf("%d lines say the relay's record at the mark is not available, want 1:\n%s", n, log)
	}
	for _, want := range []string{"level=WARN", "relay_hwm=50", "edge_head=70"} {
		if !strings.Contains(log, want) {
			t.Fatalf("the line lacks %s:\n%s", want, log)
		}
	}
	if strings.Contains(log, "level=ERROR") {
		t.Fatalf("a shipper that cannot compare must not refuse:\n%s", log)
	}
}

// A mark of one with no sum is a mark like any other: the shipper cannot compare,
// and says so, once. The edge log here is the intact one, grown past the mark.
func TestAMarkOfOneWithoutASumIsAWarnOnce(t *testing.T) {
	r := cappedRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 1)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 1)
	id := run.s.Stat().StreamID
	run.end()
	forget(t, r, id)
	if info, ok := relayStream(t, r, id); !ok || info.HWM != 1 || info.LastSum != "" {
		t.Fatalf("the relay's stream = %+v, %v, want a mark of 1 with no sum", info, ok)
	}

	write(t, edge, "a", 2) // head 3, above the mark of 1
	run = start(t, r, dir, nil)
	shippedTo(t, run, 3)
	if err := run.end(); err != nil {
		t.Fatalf("Run returned %v", err)
	}
	log := run.log.String()
	if n := strings.Count(log, noSumWarn); n != 1 {
		t.Fatalf("%d lines say the relay's record at the mark is not available, want 1:\n%s", n, log)
	}
	if !strings.Contains(log, "relay_hwm=1") || strings.Contains(log, "level=ERROR") {
		t.Fatalf("want a Warn at relay_hwm=1 and no refusal:\n%s", log)
	}
}

// A shipper looks at the relay's mark again after a retried send and on waking
// from idle, and says the line once for the shipper, not at every look.
func TestAMarkWithoutASumIsSaidOncePerShipperAtEveryLook(t *testing.T) {
	r := cappedRelay(t)
	dir, id, backup := shippedEdge(t, r)
	forget(t, r, id)
	edge := restoreFrom(t, dir, backup)
	write(t, edge, "b", 40) // head 70, above the mark of 50
	edge.Close()

	var buf bytes.Buffer
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(&buf, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := range 3 {
		if err := s.rewound(context.Background()); err != nil {
			t.Fatalf("look %d: %v", i+1, err)
		}
	}
	if n := strings.Count(buf.String(), noSumWarn); n != 1 {
		t.Fatalf("%d lines in three looks at a relay with no sum, want 1:\n%s", n, buf.String())
	}
}

// A mark the relay itself lowered by a reset has no sum until a record is stored
// above it, and that is no restore: it is not a Warn. The streams answer's reset
// count is what tells the two apart.
func TestAMarkWithoutASumAfterAResetIsNotAWarn(t *testing.T) {
	r := cappedRelay(t)
	dir, id, backup := shippedEdge(t, r)
	forget(t, r, id)
	st := dial(t, r.ts.URL).Stream(testTopic, id)
	if _, err := st.Reset(context.Background(), 30, "restored from a backup"); err != nil {
		t.Fatal(err)
	}
	if state, err := st.State(context.Background()); err != nil || !state.Known || state.HWM != 30 || state.HasSum || state.Resets != 1 {
		t.Fatalf("State = %+v, %v, want mark 30, no sum, one reset", state, err)
	}

	edge := restoreFrom(t, dir, backup)
	write(t, edge, "b", 40) // head 70
	run := start(t, r, dir, nil)
	shippedTo(t, run, 70)
	if err := run.end(); err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if log := run.log.String(); strings.Contains(log, noSumWarn) {
		t.Fatalf("a reset mark was reported as a missed compare:\n%s", log)
	}
}

// With the sum present the compare runs, and an intact log is silent.
func TestAMarkWithASumIsCompared(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 50)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 50)
	id := run.s.Stat().StreamID
	run.end()
	if info, _ := relayStream(t, r, id); info.LastSum == "" {
		t.Fatal("the relay gave no sum for a record it holds")
	}
	write(t, edge, "a", 10)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 60)
	if err := run.end(); err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if log := run.log.String(); strings.Contains(log, noSumWarn) {
		t.Fatalf("an intact log with a sum on the relay was warned about:\n%s", log)
	}
}
