package server

import (
	"bytes"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/streams"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// batchSpy is a log that takes every batch: it keeps a copy of what it was
// given, or only counts it, and assigns central sequences in order.
type batchSpy struct {
	topicLog
	keep    bool
	next    uint64
	batches [][][]byte
}

func (l *batchSpy) AppendBatch(payloads [][]byte) (uint64, error) {
	first := l.next + 1
	l.next += uint64(len(payloads))
	if l.keep {
		batch := make([][]byte, len(payloads))
		for i, p := range payloads {
			batch[i] = bytes.Clone(p)
		}
		l.batches = append(l.batches, batch)
	}
	return first, nil
}

func newStoreTopic(maxBatch int) *topic {
	return &topic{maxBatch: maxBatch, table: streams.New(1000, 3600)}
}

// sizedRequest is a request of n records of size bytes from sequence first.
func sizedRequest(t testing.TB, id envelope.StreamID, first uint64, n, size int) *wire.AppendRequest {
	t.Helper()
	b := wire.AppendRequestHeader(nil, id, first, n)
	for i := range n {
		b = wire.AppendRequestRecord(b, 1700000000+int64(i), bytes.Repeat([]byte{byte(i)}, size))
	}
	q, err := wire.DecodeAppendRequest(b)
	if err != nil {
		t.Fatal(err)
	}
	return &q
}

// store's batches are the envelopes of the records, byte for byte, split where
// the log's batch limit says, whichever side of the limit the buffer it sizes
// falls: one record short of a batch, exactly a batch, and one over.
func TestStoreBatchesAreTheRecordsEnvelopesAtTheBatchBound(t *testing.T) {
	const (
		principal = "edge1"
		n, size   = 12, 100
		// The 34 is written out, not taken from quillBatchOverhead: it is quill's
		// own charge per record in its MaxBatchBytes check (the sum of
		// len(payload)+34 over a batch of more than one record), and a test that
		// took it from the constant it checks would move with a wrong constant.
		cost = size + len(principal) + envelopeOverhead + 34
	)
	id := sid(1)
	for _, tc := range []struct {
		name     string
		maxBatch int
		perBatch int // records the greedy split puts in a batch
	}{
		{"one byte under n records", n*cost - 1, n - 1},
		{"exactly n records", n * cost, n},
		{"one byte over n records", n*cost + 1, n},
		{"exactly 3 records", 3 * cost, 3},
		{"under one record", cost - 1, 1}, // the first record of a batch is taken whatever its cost
	} {
		t.Run(tc.name, func(t *testing.T) {
			tp, spy := newStoreTopic(tc.maxBatch), &batchSpy{keep: true}
			req := sizedRequest(t, id, 1, n, size)
			var ack wire.Ack
			if reopen, err := tp.store(spy, principal, req, 0, 1700000000, &ack); err != nil || reopen {
				t.Fatalf("reopen=%v err=%v", reopen, err)
			}
			var want [][][]byte
			for seq, rec := range req.Records() {
				e, err := envelope.Append(nil, &envelope.Envelope{Principal: principal, StreamID: id, StreamSeq: seq, SourceAt: rec.SourceAt, Payload: rec.Payload})
				if err != nil {
					t.Fatal(err)
				}
				if len(want) == 0 || len(want[len(want)-1]) == tc.perBatch {
					want = append(want, nil)
				}
				want[len(want)-1] = append(want[len(want)-1], e)
			}
			if len(spy.batches) != len(want) {
				t.Fatalf("%d batches, want %d", len(spy.batches), len(want))
			}
			for i := range want {
				if len(spy.batches[i]) != len(want[i]) {
					t.Fatalf("batch %d holds %d records, want %d", i, len(spy.batches[i]), len(want[i]))
				}
				for j := range want[i] {
					if !bytes.Equal(spy.batches[i][j], want[i][j]) {
						t.Fatalf("batch %d record %d differs", i, j)
					}
				}
			}
			if ack.Accepted != n || ack.FirstCentral != 1 || ack.LastCentral != n {
				t.Fatalf("ack %+v", ack)
			}
		})
	}
}

// store sizes the buffer of a batch's envelopes once, from the request: the
// allocations of a store do not depend on how large the records are, as they
// would if the buffer grew by append with the bytes written.
func TestStoreSizesItsEnvelopeBufferOnce(t *testing.T) {
	const runs, n = 20, 100
	measure := func(size, maxBatch int) float64 {
		tp, spy := newStoreTopic(maxBatch), &batchSpy{}
		id := sid(2)
		reqs := make([]*wire.AppendRequest, runs+1)
		for i := range reqs {
			reqs[i] = sizedRequest(t, id, uint64(i*n+1), n, size)
		}
		i := 0
		return testing.AllocsPerRun(runs, func() {
			var ack wire.Ack
			if _, err := tp.store(spy, "edge1", reqs[i], reqs[i].First-1, 1700000000, &ack); err != nil {
				t.Fatal(err)
			}
			i++
		})
	}
	small, large := measure(1, 1<<20), measure(5000, 1<<22)
	if small != large {
		t.Fatalf("%v allocations for 100 records of 1 byte, %v for 100 of 5000 bytes: the buffer is grown with the records", small, large)
	}
}
