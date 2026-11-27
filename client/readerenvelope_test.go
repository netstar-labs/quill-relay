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
