package ship

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// The record at the relay's mark is compared with the edge's from the first
// record on: a mark of one is a mark like any other. An edge log restored to
// before its first record, which then grew a different history, is told from an
// intact one by that record alone (G6, decision 9).
func TestAMarkOfOneIsCompared(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	edge.Close()
	backup := filepath.Join(t.TempDir(), "backup") // the log before its first record
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 1)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 1)
	id := run.s.Stat().StreamID
	run.end()
	edge.Close()
	if info, _ := relayStream(t, r, id); info.HWM != 1 || info.LastSum == "" {
		t.Fatalf("the relay's stream = %+v, want a mark of 1 with its sum", info)
	}

	edge = restoreFrom(t, dir, backup)
	write(t, edge, "b", 3) // the head, 3, is above the mark, so only the record at the mark tells
	run = start(t, r, dir, nil)
	err := finished(t, run)
	var rw *RewoundError
	if !errors.As(err, &rw) || !rw.Differs || rw.RelayHWM != 1 || rw.EdgeHead != 3 {
		t.Fatalf("Run = %v, want a RewoundError with Differs, relay mark 1 and edge head 3\nshipper log:\n%s", err, run.log.String())
	}
	wantStored(t, r, id, "a", 1, 1)
}

// The wait between the checks of a shipper that cannot reach the relay doubles
// from 100 ms, so that a relay that is down is not asked ten times a second.
// The fifth failed check follows four waits, 100, 200, 400 and 800 ms, and so
// cannot come sooner than 1.5 s after the first. A timer never fires early, so
// the least time is a bound a loaded machine cannot break; a wait that stays at
// 100 ms reaches the fifth at 0.4 s.
func TestTheCheckBacksOffWhileTheRelayIsDown(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 3)
	r.down.Store(true)
	begun := time.Now()
	run := start(t, r, dir, nil)
	waitFor(t, "the fifth failed check", func() bool { return run.s.Stat().Retries >= 5 })
	if got := time.Since(begun); got < 1400*time.Millisecond {
		t.Fatalf("the fifth failed check came after %v, want at least 1.4 s: the wait between checks does not grow\nshipper log:\n%s", got, run.log.String())
	}
}
