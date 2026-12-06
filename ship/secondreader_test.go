package ship

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// meteredRelay is a relay with limits of its own, which notes the body size of
// every append request it is sent.
type meteredRelay struct {
	*relay
	mu     sync.Mutex
	bodies []int64 // Content-Length of each append request, in arrival order
}

func startMetered(t *testing.T, lim server.Limits) *meteredRelay {
	t.Helper()
	m := &meteredRelay{relay: &relay{root: filepath.Join(t.TempDir(), "relay")}}
	var err error
	m.srv, err = server.New(server.Config{
		Root:          m.root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Limits:        lim,
		Authenticator: fixedPrincipal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&m.log, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	h := m.srv.Handler()
	m.ts = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/append") {
			m.mu.Lock()
			m.bodies = append(m.bodies, req.ContentLength)
			m.mu.Unlock()
		}
		h.ServeHTTP(w, req)
	}))
	m.ts.EnableHTTP2 = true
	m.ts.TLS = testRelay.TLS()
	m.ts.StartTLS()
	t.Cleanup(func() { m.ts.Close(); m.srv.Close() })
	return m
}

func (m *meteredRelay) appendBodies() []int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]int64(nil), m.bodies...)
}

// stops fails unless Run returns within 10 s, with the shipper's log, and returns
// what it returned. what says what a Run that goes on would have done instead.
func stops(t testing.TB, run *running, what string) error {
	t.Helper()
	select {
	case err := <-run.done:
		run.done <- err
		return err
	case <-time.After(10 * time.Second):
		t.Fatalf("Run did not stop: %s\noffset %d\nshipper log:\n%s", what, run.s.Stat().Offset, run.log.String())
		return nil
	}
}

// A7 second reader, Y-95 (user guide, shipper section: "A record must fit in one
// request"). A record the relay refuses with 413 as a request of its own is
// permanent: Run returns an error that names its sequence, ships nothing after
// it, and does not commit past it, so that starting the shipper again stops at
// the same record. Skipping it would lose it silently. Every batch here is one
// record (BatchBytes 1), so the refused request is a batch of its own.
func TestARecordTooLargeForTheRelayStopsTheShipperAtItAndIsNotCommittedPast(t *testing.T) {
	m := startMetered(t, server.Limits{BodyBytes: 1024})
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 3)
	if seq, err := edge.Append(bytes.Repeat([]byte{'x'}, 2000)); err != nil || seq != 4 {
		t.Fatalf("Append of the large record = %d, %v, want 4", seq, err)
	}
	if err := edge.Flush(); err != nil {
		t.Fatal(err)
	}
	write(t, edge, "a", 2) // 5 and 6, which follow the record the relay refuses
	edge.Close()

	for round := range 2 { // the second start finds the offset where the first left it
		run := start(t, m.relay, dir, func(c *Config) { c.BatchBytes = 1 })
		err := stops(t, run, "it went past record 4, which the relay refuses with 413, and carried on")
		var se *client.StatusError
		if !errors.As(err, &se) || se.Status != http.StatusRequestEntityTooLarge || !strings.Contains(err.Error(), "sequences 4 to 4") || !strings.Contains(err.Error(), "record 4,") {
			t.Fatalf("round %d: Run = %v, want a 413 that names sequence 4\nshipper log:\n%s", round, err, run.log.String())
		}
		st := run.s.Stat()
		if st.Offset != 4 || st.Shipped != uint64(3*(1-round)) {
			t.Fatalf("round %d: Stat = %+v, want offset 4 (not past the refused record) and %d shipped", round, st, 3*(1-round))
		}
		run.end()
		wantStored(t, m.relay, st.StreamID, "a", 1, 3) // nothing of 4, 5 or 6
		if info, _ := relayStream(t, m.relay, st.StreamID); info.HWM != 3 {
			t.Fatalf("round %d: the relay's mark is %d, want 3", round, info.HWM)
		}
	}
}

// A7 second reader, Y-6 (G6) at its boundary: a relay whose mark is exactly one
// above the edge log's head holds a record the log does not have, so the log was
// rewound, and the shipper stops; a mark equal to the head is an intact log, and
// ships on. TestRewind has the mark 50 above the head.
func TestARelayMarkOneAboveTheEdgeHeadIsARewindAndAMarkAtTheHeadIsNot(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 20)
	id := run.s.Stat().StreamID
	run.end()

	// The relay's mark is the head, 20: an intact log, which ships what is new.
	run = start(t, r, dir, nil)
	write(t, edge, "a", 1)
	shippedTo(t, run, 21)
	if err := run.end(); err != nil {
		t.Fatalf("a relay mark equal to the edge head: Run = %v, want nil", err)
	}

	// Another history stored a record 22 that the edge, whose head is 21, does not have.
	otherHistory(t, r, id, 22)
	run = start(t, r, dir, nil)
	err := stops(t, run, "the relay's mark, 22, is one above the edge head, 21, and Run did not report a rewind")
	var rw *RewoundError
	if !errors.Is(err, ErrRewound) || !errors.As(err, &rw) || rw.RelayHWM != 22 || rw.EdgeHead != 21 || rw.Differs {
		t.Fatalf("Run = %v, want a RewoundError with relay mark 22, edge head 21 and no Differs\nshipper log:\n%s", err, run.log.String())
	}
	run.end()
}

// A7 second reader, Y-107: one batch to the relay is BatchBytes of the edge log,
// the size at which one read stops, and not a part of it. Each record here
// counts 100 bytes against it (a payload of 52 and the 48 of overhead quill
// counts), so a BatchBytes of 1000 is ten records a request, and 40 records are
// four requests.
func TestABatchFillsToBatchBytes(t *testing.T) {
	m := startMetered(t, server.Limits{})
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	for range 40 {
		if _, err := edge.Append(bytes.Repeat([]byte{'p'}, 52)); err != nil {
			t.Fatal(err)
		}
	}
	if err := edge.Flush(); err != nil {
		t.Fatal(err)
	}
	run := start(t, m.relay, dir, func(c *Config) { c.BatchBytes = 1000 })
	shippedTo(t, run, 40)
	if st := run.s.Stat(); st.Shipped != 40 {
		t.Fatalf("Stat = %+v, want 40 shipped", st)
	}
	run.end()
	bodies := m.appendBodies()
	if len(bodies) != 4 {
		t.Fatalf("the relay got %d append requests of %v bytes, want 4 of ten records each", len(bodies), bodies)
	}
	for _, n := range bodies {
		if n != bodies[0] {
			t.Fatalf("the append requests are %v bytes, want four of the same size: ten records each", bodies)
		}
	}
}

// A7 second reader, Y-82 (decision 93, the user guide's reset-then-reship recipe
// of the shipper section): an operator lowers a live stream's mark with the
// relay's reset, and the shipper, started again over an edge log that is intact,
// takes the lowered mark for what it is: the relay holds less than it was sent,
// so it ships again from the mark. A mark a reset lowered is no different from one
// a restore lowered. The relay stores 61 to 100 a second time, as the guide says
// it will, and the shipper says where it began.
func TestAStreamResetBelowTheShippersOffsetIsShippedAgainFromTheMark(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 100)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 100)
	id := run.s.Stat().StreamID
	run.end()
	wantStored(t, r, id, "a", 1, 100)

	other := dial(t, r.ts.URL) // the operator's own client
	if was, err := other.Stream(testTopic, id).Reset(context.Background(), 60, "lowered by hand"); err != nil || was != 100 {
		t.Fatalf("Reset = %d, %v, want 100", was, err)
	}
	if info, _ := relayStream(t, r, id); info.HWM != 60 || info.Resets != 1 {
		t.Fatalf("the relay's stream after the reset: %+v, want mark 60 and one reset", info)
	}

	run = start(t, r, dir, nil)
	keystest.WaitFor(t, "the shipper to ship 61 to 100 again", 10*time.Second, 5*time.Millisecond, func() bool { return run.s.Stat().Shipped >= 40 })
	st := run.s.Stat()
	if err := run.end(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.Shipped != 40 || st.Duplicates != 0 || st.Gaps != 0 {
		t.Errorf("Stat = %+v, want 40 shipped (61 to 100), no duplicate and no gap", st)
	}
	seqs, payloads := central(t, r, id)
	if len(seqs) != 140 {
		t.Fatalf("the relay holds %d records of the stream, want 140: 1 to 100, and 61 to 100 again: %v", len(seqs), clip(seqs))
	}
	for i, seq := range seqs {
		want := uint64(i + 1)
		if i >= 100 {
			want = uint64(i - 100 + 61)
		}
		if seq != want || payloads[i] != string(payload("a", seq)) {
			t.Fatalf("position %d holds sequence %d %q, want %d", i+1, seq, payloads[i], want)
		}
	}
	if info, _ := relayStream(t, r, id); info.HWM != 100 {
		t.Errorf("the relay's mark is %d, want 100", info.HWM)
	}
	if log := run.log.String(); !strings.Contains(log, "shipping again from the relay's mark") || !strings.Contains(log, "from=61 ") || !strings.Contains(log, "was=101 ") {
		t.Errorf("the shipper did not say it was shipping again from 61:\n%s", log)
	}
}

// A7 second reader, Y-29 (T20, G6): the shipper's own record of a reset, at
// Warn, with the reason, the stream and the marks, is the line an operator reads
// on the edge host. The relay's line is in TestRewind.
func TestAResetIsLoggedByTheShipperAtWarnWithItsReason(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 30)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 30)
	id := run.s.Stat().StreamID
	run.end()
	edge.Close()
	backup := filepath.Join(t.TempDir(), "backup") // with the consumer at 31
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 50)
	run.end()
	edge.Close()

	edge = restoreFrom(t, dir, backup)
	write(t, edge, "c", 10) // head 40, below the relay's mark of 50
	edge.Close()
	var buf keystest.Buffer
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(&buf, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if to, was, err := s.Reset(context.Background(), "restored from the 02:00 backup"); err != nil || to != 30 || was != 50 {
		t.Fatalf("Reset = %d, %d, %v, want 30, 50", to, was, err)
	}
	var line string
	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.Contains(l, `msg="stream reset on the relay"`) {
			line = l
		}
	}
	for _, want := range []string{"level=WARN", fmt.Sprintf("stream=%x", id[:]), "from=50", "to=30", `reason="restored from the 02:00 backup"`} {
		if !strings.Contains(line, want) {
			t.Fatalf("the shipper's reset line lacks %q; the shipper's log is:\n%s", want, buf.String())
		}
	}
}
