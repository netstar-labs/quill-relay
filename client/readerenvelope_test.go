package client

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A record the client cannot decode is never stepped over (G7). The relay frames
// records 5, 6 and 7, and the envelope of 6 is bytes no client knows (a newer
// relay's version, or corruption). A read that starts before it returns the
// records before it and no more, so that the caller's next read starts at 6; a
// read that starts at it is refused with an error that names it. Neither ever
// returns 7 with 6 missing, which a consumer would commit past.
func TestARecordThatIsNotAnEnvelopeIsNeverSkipped(t *testing.T) {
	var reads atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/topics/"+testTopic+"/head" {
			w.Write([]byte(`{"head":7}`))
			return
		}
		reads.Add(1)
		from, _ := strconv.ParseUint(r.URL.Query().Get("from"), 10, 64)
		var seqs []uint64
		for seq := max(from, 5); seq <= 7; seq++ {
			seqs = append(seqs, seq)
		}
		b := wire.AppendFramesHeader(nil, len(seqs))
		for _, seq := range seqs {
			env, _ := envelope.Append(nil, &envelope.Envelope{Principal: "edge", StreamSeq: seq, Payload: []byte("p")})
			if seq == 6 {
				env = []byte{0xff, 0xff, 0xff}
			}
			b = wire.AppendFrame(b, seq, 0, env)
		}
		w.Write(b)
	}))
	c := dial(t, ts, nil)
	rd := c.Reader(testTopic)
	seqsOf := func(recs []Record) (out []uint64) {
		for _, r := range recs {
			out = append(out, r.Seq)
		}
		return out
	}

	got, err := rd.Read(5, 10)
	if err != nil || len(got) != 1 || got[0].Seq != 5 {
		t.Fatalf("Read(5) = %v, %v: want record 5 alone, and no error", seqsOf(got), err)
	}
	got, err = rd.Read(6, 10)
	if len(got) != 0 || err == nil || !errors.Is(err, envelope.ErrVersion) || !strings.Contains(err.Error(), "record 6") {
		t.Fatalf("Read(6) = %v, %v: want no records and an error for record 6 that wraps envelope.ErrVersion", seqsOf(got), err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Records goes on from 5 to the next read, which meets 6: it yields 5, then
	// the error for 6, and never 7.
	var yielded []uint64
	var failed error
	for rec, err := range rd.Records(ctx, 5) {
		if err != nil {
			failed = err
			break
		}
		yielded = append(yielded, rec.Seq)
	}
	if len(yielded) != 1 || yielded[0] != 5 {
		t.Errorf("Records(5) yielded %v: want 5 alone, never 7", yielded)
	}
	if !errors.Is(failed, envelope.ErrVersion) || !strings.Contains(failed.Error(), "record 6") {
		t.Fatalf("Records(5) ended with %v: want the error for record 6", failed)
	}
	// From 6 it yields nothing at all.
	yielded, failed = nil, nil
	for rec, err := range rd.Records(ctx, 6) {
		if err != nil {
			failed = err
			break
		}
		yielded = append(yielded, rec.Seq)
	}
	if len(yielded) != 0 || !errors.Is(failed, envelope.ErrVersion) || !strings.Contains(failed.Error(), "record 6") {
		t.Fatalf("Records(6) yielded %v and ended with %v: want nothing, and the error for record 6", yielded, failed)
	}

	// ReadWait does not ask again: the same record would come back.
	before := reads.Load()
	if _, err := rd.ReadWait(ctx, 6, 10); !errors.Is(err, envelope.ErrVersion) {
		t.Fatalf("ReadWait(6) = %v: want the envelope error at once", err)
	}
	if n := reads.Load() - before; n != 1 {
		t.Fatalf("ReadWait(6) asked the relay %d times, want 1", n)
	}
}

// A record's At is when the relay appended it, and its SourceAt is when the
// producer buffered it; they are two clocks and a reader never mixes them (A7
// second reader, Y-21). The producer's clock is set an hour behind the relay's,
// so the two differ by far more than the second every other test works within:
// a reader that fills At from the envelope's SourceAt returns a record an hour
// old, and fails the At assertion.
func TestARecordsAppendTimeIsTheRelaysAndNotTheProducersSourceTime(t *testing.T) {
	r := startRelay(t, nil)
	source := time.Now().Add(-time.Hour)
	c := dial(t, r.ts, func(o *Options) { o.now = func() time.Time { return source } })
	p := c.Topic(testTopic)
	begun := time.Now()
	produce(t, r, p, 1)
	ended := time.Now()

	recs, err := c.Reader(testTopic).Read(1, 10)
	if err != nil || len(recs) != 1 {
		t.Fatalf("Read(1, 10) = %d records, %v: want the one record", len(recs), err)
	}
	rec := recs[0]
	if rec.SourceAt != source.Unix() {
		t.Errorf("SourceAt = %d, want the producer's clock, %d (an hour before the relay's now)", rec.SourceAt, source.Unix())
	}
	if rec.At < begun.Unix() || rec.At > ended.Unix() {
		t.Errorf("At = %d (%v from now), want the relay's append time, between %d and %d", rec.At, time.Since(time.Unix(rec.At, 0)).Round(time.Second), begun.Unix(), ended.Unix())
	}
}
