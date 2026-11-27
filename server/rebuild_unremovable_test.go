package server

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// F25 (decision 42): a checkpoint that is ahead of the log and cannot be removed
// keeps the topic from starting. Skipping it in memory is not enough: it stays on
// disk, and once the log has grown past it, it looks valid to the next start.
func TestAnAheadCheckpointThatCannotBeRemovedRefusesToStart(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 10)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	logID := s.topics[testTopic].logID
	forged, err := wire.AppendCheckpoint(nil, &wire.Checkpoint{LogID: logID, CentralSeq: 30, Streams: []wire.Stream{
		{Principal: "edge", ID: sid(1), HWM: 1 << 40, LastCentral: 30},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(checkpointPath(cfg), forged, 0o600); err != nil {
		t.Fatal(err)
	}
	// A directory that cannot be written to: its files cannot be removed.
	dir := filepath.Dir(checkpointPath(cfg))
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if f, err := os.CreateTemp(dir, "probe"); err == nil {
		f.Close()
		t.Skip("the directory can be written to although its mode forbids it (running as the superuser?)")
	}

	if s, err := New(cfg); err == nil {
		s.Close()
		t.Fatal("New started with a checkpoint ahead of the log that it could not remove")
	} else if !strings.Contains(err.Error(), "removing a checkpoint that is ahead of the log") || !errors.Is(err, os.ErrPermission) {
		t.Fatalf("New: %v, want the refusal to remove the checkpoint, wrapping the permission error", err)
	}
	if got, err := os.ReadFile(checkpointPath(cfg)); err != nil || !bytes.Equal(got, forged) {
		t.Fatalf("the checkpoint after the refused start: %v, %d bytes, want it untouched", err, len(got))
	}
}
