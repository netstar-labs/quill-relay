package client

import (
	"context"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The sequences of an answer are the relay's word. One below the position asked for
// (or not above the one before it) is not a record the reader can pass on: a relay
// that answered sequence 1 to every request would keep Records and Follow going for
// ever, and the cursor would move back.
func TestFollowRefusesARecordBelowTheCursor(t *testing.T) {
	for name, answer := range map[string]func(from uint64) []uint64{
		"always sequence 1": func(uint64) []uint64 { return []uint64{1} },
		"the one before":    func(from uint64) []uint64 { return []uint64{from - 1} },
		"a repeat":          func(from uint64) []uint64 { return []uint64{from, from} }, // the wire decoder refuses these two already
		"out of order":      func(from uint64) []uint64 { return []uint64{from + 1, from} },
	} {
		var reads atomic.Int64
		ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/topics/"+testTopic+"/head" {
				w.Write([]byte(`{"head":1000}`))
				return
			}
			reads.Add(1)
			from, _ := strconv.ParseUint(r.URL.Query().Get("from"), 10, 64)
			seqs := answer(from)
			b := wire.AppendFramesHeader(nil, len(seqs))
			for _, seq := range seqs {
				env, _ := envelope.Append(nil, &envelope.Envelope{Principal: "edge", StreamSeq: seq, Payload: []byte("p")})
				b = wire.AppendFrame(b, seq, 0, env)
			}
			w.Write(b)
		}))
		c := dial(t, ts, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		var yielded int
		var failed error
		for _, err := range c.Reader(testTopic).Records(ctx, 2) {
			if err != nil {
				failed = err
				break
			}
			if yielded++; yielded > 100 {
				break
			}
		}
		cancel()
		if failed == nil || yielded > 1 || reads.Load() > 1 {
			t.Errorf("%s: %d records yielded after %d reads, error %v: want an error at the first record out of order", name, yielded, reads.Load(), failed)
		}
	}
}
