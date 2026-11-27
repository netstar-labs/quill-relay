package ship

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func edgeDir(t testing.TB) string { return filepath.Join(t.TempDir(), "edge") }

func TestAShipperDeliversAnEdgeLog(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	begun := time.Now().Unix()
	write(t, edge, "a", 300)
	run := start(t, r, dir, func(c *Config) { c.progress = time.Nanosecond })
	shippedTo(t, run, 300)
	id := run.s.Stat().StreamID
	if fmt.Sprintf("%x", id[:]) != edge.ID() {
		t.Fatalf("the stream ID %x is not the edge log's ID %s", id[:], edge.ID())
	}
	wantStored(t, r, id, "a", 1, 300)
	// It keeps shipping what is written afterwards.
	write(t, edge, "a", 200)
	shippedTo(t, run, 500)
	wantStored(t, r, id, "a", 1, 500)
	st := run.s.Stat()
	if st.Shipped != 500 || st.Duplicates != 0 || st.Gaps != 0 || st.Offset != 501 {
		t.Fatalf("stat %+v", st)
	}
	// The source time of a shipped record is the edge record's own time, and
	// the principal is the relay's, not anything the shipper said.
	rd := run.s.cfg.Client.Reader(testTopic)
	recs, err := rd.Read(1, 1)
	if err != nil || recs[0].Principal != "edge-07" || recs[0].StreamSeq != 1 || recs[0].SourceAt < begun || recs[0].SourceAt > time.Now().Unix() {
		t.Fatalf("the first central record: %+v, %v", recs, err)
	}
	// Its consumer in the edge log is protected and committed.
	infos, err := edge.Consumers()
	if err != nil || len(infos) != 1 || infos[0].Name != "relay" || !infos[0].Protected || infos[0].Offset != 501 {
		t.Fatalf("the edge log's consumers: %+v, %v", infos, err)
	}
	if !strings.Contains(run.log.String(), `msg=shipping offset=`) {
		t.Fatalf("no progress line:\n%s", run.log.String())
	}
	// One shipper at a time on a log.
	if _, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic}); !errors.Is(err, quill.ErrLocked) {
		t.Fatalf("a second shipper on the same log: %v", err)
	}
	if err := run.end(); err != nil {
		t.Fatalf("Run, stopped: %v", err)
	}
	// Stopped and started again, it resumes without resending.
	run = start(t, r, dir, nil)
	write(t, edge, "a", 10)
	shippedTo(t, run, 510)
	if st := run.s.Stat(); st.Shipped != 10 || st.Duplicates != 0 {
		t.Fatalf("after a restart: %+v", st)
	}
	wantStored(t, r, id, "a", 1, 510)
}

func TestOpenRefusesABadConfig(t *testing.T) {
	r := startRelay(t)
	c := dial(t, r.ts.URL)
	dir := edgeDir(t)
	openEdge(t, dir, quill.Config{})
	for name, cfg := range map[string]Config{
		"no dir": {Client: c, Topic: testTopic}, "no client": {Dir: dir, Topic: testTopic}, "no topic": {Dir: dir, Client: c},
		"negative batch": {Dir: dir, Client: c, Topic: testTopic, BatchBytes: -1},
	} {
		if _, err := Open(cfg); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Open(Config{Dir: filepath.Join(dir, "nope"), Client: c, Topic: testTopic}); !errors.Is(err, quill.ErrNoLog) {
		t.Errorf("no log there: %v", err)
	}
	if _, err := Open(Config{Dir: dir, Client: c, Topic: testTopic, Consumer: "Not A Name"}); !errors.Is(err, quill.ErrInvalidName) {
		t.Errorf("a bad consumer name: %v", err)
	}
	// A topic the relay does not have stops the shipper: no retry can help.
	s, err := Open(Config{Dir: dir, Client: c, Topic: "nope"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// A Run that does not stop on its own ends with the context, and returns nil.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var se *client.StatusError
	if err := s.Run(ctx); !errors.As(err, &se) || se.Status != 404 {
		t.Errorf("Run against an unknown topic: %v (the context's error: %v), want a 404 StatusError", err, ctx.Err())
	}
}

var gapLine = regexp.MustCompile(`deleted records before they were shipped.* from=(\d+) to=(\d+)`)

// T19 (G5, decision 10): while the relay is down, the edge's retention by age
// cannot delete what has not been shipped, because the shipper's consumer is
// protected. quill's caps and ConsumerTTL can; then the loss is a gap that is
// said at both ends: a warning in the shipper's log, and a stream gap on the
// relay, naming the same sequences.
func TestEdgeRetentionAndTheShipper(t *testing.T) {
	for name, c := range map[string]struct {
		edge quill.Config
		gap  bool
	}{
		"retention by age waits for the shipper": {quill.Config{Retention: time.Second, PruneInterval: time.Second, SegmentBytes: 4096}, false},
		"a size cap does not":                    {quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 3 * 4096}, true},
		"ConsumerTTL does not":                   {quill.Config{Retention: time.Second, PruneInterval: time.Second, SegmentBytes: 4096, ConsumerTTL: 2 * time.Second}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startRelay(t)
			dir := edgeDir(t)
			c.edge.ProtectedConsumers = []string{DefaultConsumer}
			edge := openEdge(t, dir, c.edge)
			r.down.Store(true)
			run := start(t, r, dir, nil)
			write(t, edge, "a", 1500)
			first := func() uint64 {
				st, err := edge.Stat()
				if err != nil {
					t.Fatal(err)
				}
				return st.First
			}
			if c.gap {
				waitFor(t, "the edge to delete unshipped records", func() bool { return first() > 200 })
			} else {
				// Five retention periods with the relay down: nothing is deleted.
				time.Sleep(5 * time.Second)
				if got := first(); got != 1 {
					t.Fatalf("the edge deleted up to %d while nothing had been shipped", got)
				}
			}
			if !strings.Contains(run.log.String(), "retrying") || run.s.Stat().Shipped != 0 {
				t.Fatalf("the shipper was not retrying against a relay that is down: %+v\n%s", run.s.Stat(), run.log.String())
			}
			r.down.Store(false)
			shippedTo(t, run, 1500)
			// A deletion can reach the edge's head. The relay learns of a gap from
			// the sequence of the next record, so there is one.
			write(t, edge, "a", 10)
			shippedTo(t, run, 1510)
			id := run.s.Stat().StreamID
			info, ok := relayStream(t, r, id)
			if !ok || info.HWM != 1510 {
				t.Fatalf("the relay's stream: %+v", info)
			}
			if !c.gap {
				if info.GapsTotal != 0 || run.s.Stat().Gaps != 0 {
					t.Fatalf("a gap although nothing was deleted: relay %+v, shipper %+v", info, run.s.Stat())
				}
				wantStored(t, r, id, "a", 1, 1510)
				// Shipped and committed, the records are the edge's to delete.
				waitFor(t, "the edge to delete shipped records", func() bool { return first() > 1 })
				return
			}
			// The gap, at the edge: one warning naming the lost sequences.
			m := gapLine.FindAllStringSubmatch(run.log.String(), -1)
			if len(m) != 1 || run.s.Stat().Gaps != 1 {
				t.Fatalf("%d gap warnings, %d gaps counted:\n%s", len(m), run.s.Stat().Gaps, run.log.String())
			}
			from, _ := strconv.ParseUint(m[0][1], 10, 64)
			to, _ := strconv.ParseUint(m[0][2], 10, 64)
			// And at the relay: the same sequences, as the stream's one gap.
			if info.GapsTotal != 1 || len(info.Gaps) != 1 || info.Gaps[0].From != from || info.Gaps[0].To != to {
				t.Fatalf("the relay recorded %+v; the shipper logged %d to %d", info.Gaps, from, to)
			}
			// Everything that was not deleted arrived, once, in order: what the
			// shipper had already read before the deletion, and what came after.
			seqs, payloads := central(t, r, id)
			want := uint64(1)
			for i, seq := range seqs {
				if want == from {
					want = to + 1
				}
				if seq != want || payloads[i] != string(payload("a", seq)) {
					t.Fatalf("position %d holds %d (%s), want %d; gap %d to %d", i, seq, payloads[i], want, from, to)
				}
				want++
			}
			if want != 1511 || to < from || to > 1500 || len(seqs) < 10 {
				t.Fatalf("stored up to %d with a gap of %d to %d", want-1, from, to)
			}
		})
	}
}

// T20 (G6, decision 9): rewind is never silent. A wiped edge log is a new log
// with a new ID, so a new stream, and nothing is skipped. An edge log restored
// from an older copy keeps its ID: the shipper sees it, stops with ErrRewound,
// and ships nothing until an explicit reset, which both ends log.
func TestRewind(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)

	// A wiped log: the same directory, a new log.
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 50)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 50)
	first := run.s.Stat().StreamID
	run.end()
	edge.Close()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "b", 30)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 30)
	id := run.s.Stat().StreamID
	if id == first {
		t.Fatal("a wiped log kept its stream ID")
	}
	wantStored(t, r, first, "a", 1, 50)
	wantStored(t, r, id, "b", 1, 30) // sequences 1 to 30 again, and none skipped

	// A restored log. The copy is taken at 30; the log then goes on to 100.
	run.end()
	edge.Close()
	backup := filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	restore := func() *quill.Log {
		t.Helper()
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
			t.Fatal(err)
		}
		return openEdge(t, dir, quill.Config{})
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "b", 70)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 100)
	run.end()
	edge.Close()
	wantStored(t, r, id, "b", 1, 100)

	// Restored to 30, with 20 new records: the head, 50, is below the relay's mark, 100.
	edge = restore()
	write(t, edge, "c", 20)
	central0, _ := central(t, r, id)
	for round := range 3 {
		run = start(t, r, dir, nil)
		err := finished(t, run)
		var rw *RewoundError
		if !errors.Is(err, ErrRewound) || !errors.As(err, &rw) || rw.RelayHWM != 100 || rw.EdgeHead != 50 || rw.Differs {
			t.Fatalf("round %d: Run on a restored log returned %v", round, err)
		}
		if !strings.Contains(run.log.String(), "level=ERROR") || !strings.Contains(run.log.String(), "rewound") {
			t.Fatalf("the rewind was not logged as an error:\n%s", run.log.String())
		}
		run.end()
	}
	if now, _ := central(t, r, id); len(now) != len(central0) {
		t.Fatalf("a rewound shipper shipped %d records", len(now)-len(central0))
	}

	// The reset: explicit, with a reason, logged at both ends, kept in Stat.
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic})
	if err != nil {
		t.Fatal(err)
	}
	to, was, err := s.Reset(context.Background(), "restored from last night's backup")
	if err != nil || to != 30 || was != 100 {
		t.Fatalf("Reset = %d, %d, %v", to, was, err)
	}
	if _, _, err := s.Reset(context.Background(), "again"); !errors.Is(err, ErrNotRewound) {
		t.Fatalf("a second Reset: %v", err)
	}
	s.Close()
	if log := r.log.String(); !strings.Contains(log, `msg="stream reset"`) || !strings.Contains(log, `reason="restored from last night's backup"`) ||
		!strings.Contains(log, "from=100 to=30") || !strings.Contains(log, "principal=edge-07") {
		t.Fatalf("the relay did not log the reset:\n%s", log)
	}
	resets := r.srv.Stat().Topics[testTopic].Resets
	if len(resets) != 1 || resets[0].From != 100 || resets[0].To != 30 || resets[0].Reason != "restored from last night's backup" ||
		resets[0].Principal != "edge-07" || resets[0].StreamID != id {
		t.Fatalf("Stat().Resets = %+v", resets)
	}
	if info, _ := relayStream(t, r, id); info.HWM != 30 || info.Resets != 1 || info.LastResetAt == 0 || info.LastSum != "" {
		t.Fatalf("the relay's stream after the reset: %+v", info)
	}

	// Shipping resumes, and the new records arrive: none is skipped as a duplicate.
	write(t, edge, "c", 10)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 60)
	run.end()
	edge.Close()
	seqs, payloads := central(t, r, id)
	if len(seqs) != 130 {
		t.Fatalf("%d records of the stream stored, want the first lineage's 100 and the second's 30", len(seqs))
	}
	for i, seq := range seqs[100:] {
		if seq != uint64(31+i) || payloads[100+i] != string(payload("c", seq)) {
			t.Fatalf("after the reset, position %d holds %d %q", i, seq, payloads[100+i])
		}
	}
	// Restored again, and this time the log grows past the relay's mark before
	// the shipper runs. The head no longer gives the rewind away; the record at
	// the mark does.
	edge = restore()
	write(t, edge, "d", 90) // head 120, above the mark of 60
	run = start(t, r, dir, nil)
	err = finished(t, run)
	var rw *RewoundError
	if !errors.As(err, &rw) || !rw.Differs || rw.RelayHWM != 60 || rw.EdgeHead != 120 {
		t.Fatalf("Run on a restored log that grew past the mark returned %v", err)
	}
	run.end()
	s, err = Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic})
	if err != nil {
		t.Fatal(err)
	}
	if to, was, err := s.Reset(context.Background(), "restored twice"); err != nil || to != 30 || was != 60 {
		t.Fatalf("the second Reset = %d, %d, %v", to, was, err)
	}
	s.Close()
	run = start(t, r, dir, nil)
	shippedTo(t, run, 120)
	seqs, payloads = central(t, r, id)
	if len(seqs) != 220 || seqs[130] != 31 || payloads[130] != "d-31" || seqs[219] != 120 || payloads[219] != "d-120" {
		t.Fatalf("after the second reset: %d records, then %v", len(seqs), clip(seqs[130:]))
	}
}

// A consumer file at offset 0 is valid to quill but is never written by it: only a
// hand edit makes one. Reset must not compute the offset minus one from it, which
// wraps to the largest uint64, a sequence the relay refuses as malformed.
func TestResetOfAConsumerAtOffsetZero(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 30)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 30)
	id := run.s.Stat().StreamID
	run.end()
	edge.Close()
	backup := filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 70)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 100)
	run.end()
	edge.Close()
	// Restored to 30 and grown to 50: below the relay's mark of 100.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "c", 20)
	edge.Close()

	// The consumer file, as an operator might leave it: this log's ID, offset 0, protected.
	path := filepath.Join(dir, "consumers", DefaultConsumer)
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(old))
	if len(fields) != 3 {
		t.Fatalf("consumer file %q", old)
	}
	if err := os.WriteFile(path, fmt.Appendf(nil, "%s 0 %s\n", fields[0], fields[2]), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if off := s.consumer.Offset(); off != 0 {
		t.Fatalf("the consumer is at %d, want the hand-built 0", off)
	}
	to, was, err := s.Reset(context.Background(), "offset zero")
	if err != nil || to != 0 || was != 100 {
		t.Fatalf("Reset = %d, %d, %v, want 0, 100, nil: nothing was shipped, so the mark goes to 0", to, was, err)
	}
	if info, _ := relayStream(t, r, id); info.HWM != 0 || info.Resets != 1 {
		t.Fatalf("the relay's stream after the reset: %+v", info)
	}
}

// TestShipHelper is a shipper process for the kill tests. It ships until its
// offset passes SHIP_HELPER_UNTIL and prints its counters. With SHIP_HELPER_DIE
// it kills itself, with SIGKILL, after that many acks and before the commit
// that would follow the last of them.
func TestShipHelper(t *testing.T) {
	dir := os.Getenv("SHIP_HELPER_DIR")
	if dir == "" {
		t.Skip("the helper process of the shipper kill tests")
	}
	fatal := func(what string, err error) {
		fmt.Printf("fatal %s: %v\n", what, err)
		os.Exit(3)
	}
	until, _ := strconv.ParseUint(os.Getenv("SHIP_HELPER_UNTIL"), 10, 64)
	die, _ := strconv.Atoi(os.Getenv("SHIP_HELPER_DIE"))
	c, err := client.Dial(client.Options{Identity: os.Getenv("SHIP_HELPER_IDENTITY")})
	if err != nil {
		fatal("Dial", err)
	}
	acks := 0
	s, err := Open(Config{Dir: dir, Client: c, Topic: testTopic, BatchBytes: 512, afterAck: func() {
		if acks++; acks == die {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
			select {}
		}
	}})
	if err != nil {
		fatal("Open", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for s.Stat().Offset <= until {
			time.Sleep(time.Millisecond)
		}
		cancel()
	}()
	if err := s.Run(ctx); err != nil {
		fatal("Run", err)
	}
	st := s.Stat()
	fmt.Printf("stat shipped=%d duplicates=%d offset=%d\n", st.Shipped, st.Duplicates, st.Offset)
	os.Exit(0)
}

// helper runs TestShipHelper and returns its counters line, "" if it was killed.
func helper(t *testing.T, dir, relay string, until uint64, die int, killAfter time.Duration) (line string, killed bool) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestShipHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SHIP_HELPER_DIR="+dir, "SHIP_HELPER_IDENTITY="+identity(relay),
		"SHIP_HELPER_UNTIL="+strconv.FormatUint(until, 10), "SHIP_HELPER_DIE="+strconv.Itoa(die))
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if killAfter > 0 {
		timer := time.AfterFunc(killAfter, func() { cmd.Process.Kill() })
		defer timer.Stop()
	}
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		switch text := sc.Text(); {
		case strings.HasPrefix(text, "fatal"):
			t.Fatalf("the shipper said: %s", text)
		case strings.HasPrefix(text, "stat "):
			line = text
		}
	}
	err = cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() && ws.Signal() == syscall.SIGKILL {
			return "", true
		}
		t.Fatalf("the shipper exited with %v", err)
	}
	return line, false
}

// T21 (G2): the shipper is killed between an ack and its commit. The next
// shipper resends what the dead one had not committed, the relay skips it, and
// every record is in the central log once.
func TestAShipperKilledBetweenAckAndCommitResendsAndIsDeduplicated(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 400)
	var id envelope.StreamID

	// Killed at exactly that point: after the third ack, before its commit.
	if _, killed := helper(t, dir, r.ts.URL, 400, 3, 0); !killed {
		t.Fatal("the shipper was not killed")
	}
	infos, err := edge.Consumers()
	if err != nil || len(infos) != 1 {
		t.Fatalf("consumers: %+v, %v", infos, err)
	}
	rd, err := quill.OpenReader(dir, quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hex.Decode(id[:], []byte(rd.ID())); err != nil {
		t.Fatal(err)
	}
	rd.Close()
	info, ok := relayStream(t, r, id)
	// The relay holds, durably, records the edge's consumer does not know were shipped.
	if !ok || info.HWM < infos[0].Offset {
		t.Fatalf("the relay's mark is %d and the edge consumer's offset %d: the kill did not land between ack and commit", info.HWM, infos[0].Offset)
	}
	uncommitted := info.HWM - infos[0].Offset + 1
	line, killed := helper(t, dir, r.ts.URL, 400, 0, 0)
	if killed || !strings.Contains(line, fmt.Sprintf("duplicates=%d ", uncommitted)) {
		t.Fatalf("the next shipper reported %q, want %d duplicates", line, uncommitted)
	}
	wantStored(t, r, id, "a", 1, 400)

	// And killed at random moments, many times, while the edge keeps writing.
	rng := rand.New(rand.NewPCG(21, 21))
	head := uint64(400)
	for range 25 {
		write(t, edge, "a", 40)
		head += 40
		helper(t, dir, r.ts.URL, head, 0, time.Duration(20+rng.IntN(60))*time.Millisecond)
	}
	if line, killed := helper(t, dir, r.ts.URL, head, 0, 0); killed || !strings.Contains(line, fmt.Sprintf("offset=%d", head+1)) {
		t.Fatalf("the last shipper reported %q", line)
	}
	wantStored(t, r, id, "a", 1, head)
}

// The rewind check on every ack (decision 9): a relay whose mark, in an ack,
// is above the log's head has records this log does not. The shipper stops
// there, and does not commit the batch that was "acknowledged".
func TestARewindSeenInAnAckStopsTheShipperBeforeItCommits(t *testing.T) {
	ts := ackingRelay(t, 10_000)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 20)
	var log keystest.Buffer
	s, err := Open(Config{Dir: dir, Client: dial(t, ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(&log, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var rw *RewoundError
	if err := s.Run(ctx); !errors.As(err, &rw) || rw.RelayHWM != 10_000 || rw.EdgeHead != 20 {
		t.Fatalf("Run = %v", err)
	}
	if got := s.consumer.Offset(); got != 1 || s.Stat().Offset != 1 {
		t.Fatalf("the shipper committed %d after an ack that showed a rewind", got)
	}
	if !strings.Contains(log.String(), "level=ERROR") {
		t.Fatalf("not logged as an error:\n%s", log.String())
	}
}

// ackingRelay is a relay that knows nothing of the stream when asked, then
// acknowledges every batch as a duplicate with a mark of hwm: as a relay would if
// the log had been restored and the stream query had raced the restore.
func ackingRelay(t *testing.T, hwm uint64) *httptest.Server {
	t.Helper()
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Write(wire.EncodeControl(wire.StreamsResponse{}))
			return
		}
		body, _ := io.ReadAll(r.Body)
		req, err := wire.DecodeAppendRequest(body)
		if err != nil {
			panic(err)
		}
		ack, _ := wire.AppendAck(nil, &wire.Ack{Duplicates: uint64(req.Count), HWM: hwm})
		w.Write(ack)
	}))
	ts.TLS = testRelay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	return ts
}

// The edge of the rewind check on an ack: a mark one above the log's head is a
// record the log does not have, and a rewind; a mark equal to the head is not. A
// mark far above the head, as in the test above, passes any off-by-one.
func TestAnAckOneAboveTheHeadIsARewindAndOneAtTheHeadIsNot(t *testing.T) {
	t.Run("one above", func(t *testing.T) {
		ts := ackingRelay(t, 21)
		dir := edgeDir(t)
		edge := openEdge(t, dir, quill.Config{})
		write(t, edge, "a", 20)
		s, err := Open(Config{Dir: dir, Client: dial(t, ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var rw *RewoundError
		if err := s.Run(ctx); !errors.As(err, &rw) || rw.RelayHWM != 21 || rw.EdgeHead != 20 {
			t.Fatalf("Run = %v (the context's error: %v), want a RewoundError with relay mark 21 and edge head 20", err, ctx.Err())
		}
		if got := s.consumer.Offset(); got != 1 || s.Stat().Offset != 1 {
			t.Fatalf("the shipper committed %d after an ack that showed a rewind", got)
		}
	})
	t.Run("at the head", func(t *testing.T) {
		ts := ackingRelay(t, 20)
		dir := edgeDir(t)
		edge := openEdge(t, dir, quill.Config{})
		write(t, edge, "a", 20)
		run := start(t, &relay{ts: ts}, dir, nil)
		shippedTo(t, run, 20) // the batches were acknowledged and committed
		if err := run.end(); err != nil {
			t.Fatalf("Run = %v, want it to end only when stopped", err)
		}
	})
}
