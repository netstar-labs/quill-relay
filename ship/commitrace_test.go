package ship

import (
	"context"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A1-19 (G5, decision 10): the edge's size cap can delete past a batch between
// its acknowledgement and its commit. The acknowledgement is durable, so the
// batch is shipped; what the cap deleted beyond it is a gap, and nothing else.
// Run goes on, and says at the edge the range the relay records as the gap,
// which does not include the records the relay holds.
func TestRetentionOvertakingAnAckedBatchIsAGapAfterTheBatchOnly(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 3 * 4096, ProtectedConsumers: []string{DefaultConsumer}})
	write(t, edge, "a", 20)
	var log keystest.Buffer
	var once bool
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(&log, nil)), afterAck: func() {
		if once {
			return
		}
		once = true
		// The cap deletes, as it does while a request is in flight.
		for i := range 1500 {
			if _, err := edge.Append(payload("a", uint64(21+i))); err != nil {
				t.Errorf("Append: %v", err)
				return
			}
		}
		if err := edge.Flush(); err != nil {
			t.Errorf("Flush: %v", err)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	exited := false
	defer func() {
		stop()
		if !exited {
			<-done
		}
	}()

	for deadline := time.Now().Add(30 * time.Second); s.Stat().Offset <= 1520; time.Sleep(5 * time.Millisecond) {
		select {
		case err := <-done:
			exited = true
			t.Fatalf("Run returned %v after an acknowledged batch, with the edge at offset %d\n%s", err, s.Stat().Offset, log.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %+v\n%s", s.Stat(), log.String())
		}
	}

	// A deletion can reach the edge's head; the relay learns of the gap from the
	// sequence of the next record.
	write(t, edge, "a", 10)
	shippedTo(t, &running{s: s}, 1530)
	st := s.Stat()
	id := st.StreamID
	info, ok := relayStream(t, r, id)
	if !ok || info.HWM != 1530 || info.GapsTotal != 1 || len(info.Gaps) != 1 {
		t.Fatalf("the relay's stream: %+v", info)
	}
	m := gapLine.FindAllStringSubmatch(log.String(), -1)
	if len(m) != 1 || st.Gaps != 1 {
		t.Fatalf("%d gap warnings, %d gaps counted:\n%s", len(m), st.Gaps, log.String())
	}
	from, _ := strconv.ParseUint(m[0][1], 10, 64)
	to, _ := strconv.ParseUint(m[0][2], 10, 64)
	if from == 1 || info.Gaps[0].From != from || info.Gaps[0].To != to {
		t.Fatalf("the relay recorded %+v; the shipper logged %d to %d, which includes records the relay holds", info.Gaps, from, to)
	}
	seqs, _ := central(t, r, id)
	for i, seq := range seqs {
		if i < int(from-1) && seq != uint64(i+1) {
			t.Fatalf("position %d holds %d, want the acknowledged %d", i, seq, i+1)
		}
	}
	if len(seqs) < int(from-1) {
		t.Fatalf("the relay holds %d records, fewer than the %d acknowledged before the gap", len(seqs), from-1)
	}
}
