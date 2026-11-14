package server

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// syncRecorder is a Config.syncTail that records the directories it was asked
// to make durable, then does it.
type syncRecorder struct {
	mu   sync.Mutex
	dirs []string
	err  error
}

func (r *syncRecorder) syncTail(dir string) error {
	r.mu.Lock()
	r.dirs = append(r.dirs, dir)
	r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	return syncNewestSegment(dir)
}

func (r *syncRecorder) calls() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.dirs...)
}

// adoptedTail leaves cfg's root as a relay that died between a flush's write
// and its fsync leaves it: the stream's records 4..6 sit intact in the newest
// segment past quill's marker and the checkpoint, which both stop at record 3.
// quill's Open adopts such frames without an fsync.
func adoptedTail(t *testing.T, cfg Config) {
	t.Helper()
	tail := filepath.Join(cfg.Root, testTopic, "quill.tail")
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	oldTail, err := os.ReadFile(tail)
	if err != nil {
		t.Fatal(err)
	}
	oldCk, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatal(err)
	}
	s = start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 4, 3)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tail, oldTail, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(checkpointPath(cfg), oldCk, 0o600); err != nil {
		t.Fatal(err)
	}
}

// F24 (decisions 6, 17, 42): quill's Open adopts the intact frames past its
// marker and counts them durable without an fsync, so a Sync of one of their
// sequences returns at once. The rebuild folds them into the table; a client's
// retry of those records is then acknowledged as a duplicate, and a checkpoint
// may claim them, on the strength of no fsync. The relay fsyncs the newest
// segment of a log it opens before the log serves.
func TestAnAdoptedTailIsMadeDurableBeforeTheLogServes(t *testing.T) {
	cfg := testConfig(t)
	adoptedTail(t, cfg)

	rec := &syncRecorder{}
	cfg.syncTail = rec.syncTail
	s := start(t, cfg)
	if st := tableOf(s); len(st) != 1 || st[0].HWM != 6 {
		t.Fatalf("the rebuilt table does not hold the adopted records 4..6: %+v", st)
	}
	if got, want := rec.calls(), []string{filepath.Join(cfg.Root, testTopic)}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("the newest segment was made durable at %v before the log served, want once at %v", got, want)
	}
	if ack := mustAppend(t, s, "edge", sid(1), 4, 3); ack.Duplicates != 3 || ack.Accepted != 0 {
		t.Fatalf("the retry of the adopted records: %+v", ack)
	}
}

// A log whose newest segment cannot be made durable is not put in service:
// nothing it holds can be acknowledged on its word.
func TestALogWhoseTailCannotBeMadeDurableDoesNotServe(t *testing.T) {
	cfg := testConfig(t)
	adoptedTail(t, cfg)

	boom := errors.New("injected fsync error")
	cfg.syncTail = (&syncRecorder{err: boom}).syncTail
	s, err := New(cfg)
	if err == nil {
		s.Close()
		t.Fatal("New served a log whose adopted tail was not made durable")
	}
	if !errors.Is(err, boom) {
		t.Fatalf("New: %v, want the fsync error", err)
	}
}
