package server

import (
	"os"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
)

// A rebuild that meets a gap resumes at the first record after it, and folds
// it: that record is retained, so a stream whose only record it is must still
// be known. The gap is the records retention deleted, and the mark
// dedup_incomplete says what they cost; it does not cover a retained record
// that the rebuild skipped. Every stream here has one record, so the stream of
// the first retained record has nothing after it to teach the table.
func TestARebuildAcrossAGapKnowsTheFirstRecordAfterIt(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 8192}
	s := start(t, cfg)
	const streams = 399
	id := func(i int) envelope.StreamID { return envelope.StreamID{byte(i), byte(i >> 8), 0xee} }

	firstCentral := make([]uint64, streams)
	var early []byte
	for i := range streams {
		firstCentral[i] = mustAppend(t, s, "edge", id(i), 1, 1).FirstCentral
		if i == 0 {
			s.topics[testTopic].checkpoint()
			var err error
			if early, err = os.ReadFile(checkpointPath(cfg)); err != nil {
				t.Fatal(err)
			}
		}
	}
	first := s.Stat().Topics[testTopic].Log.First
	if first <= 2 {
		t.Fatalf("the cap deleted nothing past the checkpoint: first retained %d", first)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(checkpointPath(cfg), early, 0o600); err != nil {
		t.Fatal(err)
	}

	s = start(t, cfg)
	if !s.Stat().Topics[testTopic].DedupIncomplete {
		t.Fatal("a rebuild across the gap is not marked incomplete")
	}
	checked := 0
	for i := range streams {
		if firstCentral[i] < first {
			continue // in the gap: its retry is stored again, which the mark says
		}
		checked++
		if ack := mustAppend(t, s, "edge", id(i), 1, 1); ack.Duplicates != 1 || ack.Accepted != 0 {
			t.Fatalf("stream %d (record %d, first retained %d): the retry of a retained record answered %+v", i, firstCentral[i], first, ack)
		}
	}
	if checked == 0 {
		t.Fatalf("no stream is retained: first retained %d", first)
	}
}
