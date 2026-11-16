package ship

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
)

// aheadCopy makes what a non-atomic copy of a live edge directory leaves: the log
// as it was at 30 records, and the consumer file as it was at 98, copied after the
// segments. The relay's mark for the stream is 98, and the copy's head is 30.
func aheadCopy(t *testing.T, r *relay) (copyDir string, id envelope.StreamID) {
	t.Helper()
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 30)
	run := start(t, r, dir, nil)
	shippedTo(t, run, 30)
	id = run.s.Stat().StreamID
	run.end()
	edge.Close()
	segments := filepath.Join(t.TempDir(), "segments")
	if err := os.CopyFS(segments, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	edge = openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 68)
	run = start(t, r, dir, nil)
	shippedTo(t, run, 98)
	run.end()
	edge.Close()
	later, err := os.ReadFile(filepath.Join(dir, "consumers", DefaultConsumer))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(segments, "consumers", DefaultConsumer), later, 0o644); err != nil {
		t.Fatal(err)
	}
	return segments, id
}

// A consumer offset ahead of the edge log (the consumer file copied after the
// segments) made Open fail, and Reset needs an open Shipper, so there was no way
// back. Open with Rewind takes the consumer, and Reset puts it, and the relay's mark,
// at the log's head and no higher: records the log writes after that are new at those
// sequences, and a mark above the head would skip them as duplicates.
func TestResetRecoversAConsumerAheadOfTheEdgeLog(t *testing.T) {
	r := startRelay(t)
	copyDir, id := aheadCopy(t, r)

	_, err := Open(Config{Dir: copyDir, Client: dial(t, r.ts.URL), Topic: testTopic})
	if !errors.Is(err, quill.ErrAhead) || !strings.Contains(err.Error(), "quill-ship reset") {
		t.Fatalf("Open of a consumer ahead of the log: %v, want quill.ErrAhead and the way out", err)
	}
	s, err := Open(Config{Dir: copyDir, Client: dial(t, r.ts.URL), Topic: testTopic, Rewind: true})
	if err != nil {
		t.Fatalf("Open with Rewind: %v", err)
	}
	if off := s.consumer.Offset(); off != 99 {
		t.Fatalf("the consumer is at %d, want the copy's 99", off)
	}
	to, was, err := s.Reset(context.Background(), "a copy of a live edge directory")
	if err != nil || to != 30 || was != 98 {
		t.Fatalf("Reset = %d, %d, %v, want 30, 98: the mark goes to the head, not to the consumer's 98", to, was, err)
	}
	if off := s.consumer.Offset(); off != 31 || s.Stat().Offset != 31 {
		t.Fatalf("the consumer is at %d after the reset, want 31", off)
	}
	s.Close()
	if info, _ := relayStream(t, r, id); info.HWM != 30 || info.Resets != 1 {
		t.Fatalf("the relay's stream after the reset: %+v", info)
	}

	// The log goes on from 31, and none of those records is skipped as a duplicate.
	edge := openEdge(t, copyDir, quill.Config{})
	write(t, edge, "c", 10)
	run := start(t, r, copyDir, nil) // without Rewind: the consumer is back inside the log
	shippedTo(t, run, 40)
	run.end()
	seqs, payloads := central(t, r, id)
	if len(seqs) != 108 {
		t.Fatalf("%d records of the stream stored, want the first 98 and 10 new", len(seqs))
	}
	for i, seq := range seqs[98:] {
		if seq != uint64(31+i) || payloads[98+i] != string(payload("c", seq)) {
			t.Fatalf("after the reset, position %d holds %d %q", i, seq, payloads[98+i])
		}
	}
}

// A shipper opened with Rewind whose consumer is still ahead of the log must not
// ship: when the head caught up, the records between would be skipped without a
// word. The relay not being above the head leaves Reset nothing to reset, and it says
// why that is not the end of the matter.
func TestAConsumerAheadOfTheEdgeLogIsNotShippedFrom(t *testing.T) {
	copyDir, _ := aheadCopy(t, startRelay(t))
	r := startRelay(t) // one that has never heard of the stream
	s, err := Open(Config{Dir: copyDir, Client: dial(t, r.ts.URL), Topic: testTopic, Rewind: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Run(context.Background()); !errors.Is(err, quill.ErrAhead) {
		t.Fatalf("Run = %v, want quill.ErrAhead", err)
	}
	if _, _, err := s.Reset(context.Background(), "nothing to reset"); !errors.Is(err, ErrNotRewound) || !strings.Contains(err.Error(), "ahead") {
		t.Fatalf("Reset = %v, want ErrNotRewound that says the consumer is ahead", err)
	}
	if off := s.consumer.Offset(); off != 99 {
		t.Fatalf("the consumer moved to %d", off)
	}
}
