package server

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// decodedCheckpoint decodes the topic's checkpoint file.
func decodedCheckpoint(t testing.TB, cfg Config) wire.Checkpoint {
	t.Helper()
	b, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatalf("no checkpoint file: %v", err)
	}
	ck, err := wire.DecodeCheckpoint(b)
	if err != nil {
		t.Fatal(err)
	}
	return ck
}

// The checkpoint says no more than the log: the topic makes the sequence the
// file records durable before it writes the file (topic.checkpointNow). The
// real log makes the call invisible, since an append is already synced when it
// is acknowledged, so the Sync that a checkpoint asks for is recorded, with its
// sequence, by a log of the test's.
func TestACheckpointIsWrittenOnlyAfterItsSequenceIsSynced(t *testing.T) {
	h := &logHooks{}
	cfg := testConfig(t)
	cfg.open = h.open
	cfg.CheckpointInterval = time.Hour // the test makes the passes, and counts the syncs they ask for
	s := start(t, cfg)
	tp := s.topics[testTopic]
	mustAppend(t, s, "edge", sid(1), 1, 10)
	h.takeSyncs() // the append's own

	tp.checkpoint()
	if got := h.takeSyncs(); !slices.Equal(got, []uint64{10}) {
		t.Fatalf("a checkpoint of a table at central sequence 10 asked for the syncs %v, want [10]", got)
	}
	if ck := decodedCheckpoint(t, cfg); ck.CentralSeq != 10 {
		t.Fatalf("the checkpoint: %+v", ck)
	}

	// A sync that fails leaves no file that is newer than the log, and the table
	// stays marked as changed: the next pass writes it.
	mustAppend(t, s, "edge", sid(2), 1, 5)
	h.takeSyncs()
	h.mu.Lock()
	h.syncErrOnce = errInjected
	h.mu.Unlock()
	if err := tp.checkpointNow(); !errors.Is(err, errInjected) {
		t.Fatalf("a checkpoint whose sync failed returned %v", err)
	}
	if ck := decodedCheckpoint(t, cfg); ck.CentralSeq != 10 || len(ck.Streams) != 1 {
		t.Fatalf("a checkpoint whose sync failed was written anyway: %+v", ck)
	}
	if err := tp.checkpointNow(); err != nil {
		t.Fatal(err)
	}
	if ck := decodedCheckpoint(t, cfg); ck.CentralSeq != 15 || len(ck.Streams) != 2 {
		t.Fatalf("the pass after the failed sync: %+v", ck)
	}
}

// A request that stores records marks the table as changed, so the next
// checkpoint pass writes it. A new stream is the case that nothing else marks:
// the first record of a stream is no use of an existing one.
func TestAStoredBatchMarksTheTableForTheNextCheckpoint(t *testing.T) {
	cfg := testConfig(t)
	cfg.CheckpointInterval = time.Hour // only the test's passes write
	s := start(t, cfg)
	tp := s.topics[testTopic]
	mustAppend(t, s, "edge", sid(1), 1, 3)
	tp.checkpoint()
	if ck := decodedCheckpoint(t, cfg); len(ck.Streams) != 1 || ck.CentralSeq != 3 {
		t.Fatalf("the first checkpoint: %+v", ck)
	}
	mustAppend(t, s, "edge", sid(2), 1, 4)
	tp.checkpoint()
	if ck := decodedCheckpoint(t, cfg); len(ck.Streams) != 2 || ck.CentralSeq != 7 {
		t.Fatalf("the checkpoint after a batch of a new stream was stored holds %d streams at central sequence %d, want 2 at 7", len(ck.Streams), ck.CentralSeq)
	}
}
