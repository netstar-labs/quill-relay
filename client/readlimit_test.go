package client

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay that answers a read with more records than were asked for is refused
// before one record is built: the answer is the relay's word, and each record
// costs the client many times its bytes on the wire. A caller that names no limit
// is asked for maxAnswerRecords, which the relay cuts to its own.
func TestReadRefusesMoreRecordsThanAskedFor(t *testing.T) {
	env, err := envelope.Append(nil, &envelope.Envelope{Principal: "edge", StreamSeq: 1, Payload: nil})
	if err != nil {
		t.Fatal(err)
	}
	// The limit of each records request, by the offset it read from. Each case reads from an
	// offset of its own, so that what it finds is its own request's limit and not that of the
	// last request to reach this address, which could be another process's or a leftover of
	// another test's.
	var mu sync.Mutex
	asked := map[string]string{}
	var answer atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/head") {
			w.Write([]byte(`{"head":1000000}`))
			return
		}
		q := r.URL.Query()
		mu.Lock()
		asked[q.Get("from")] = q.Get("limit")
		mu.Unlock()
		n := int(answer.Load())
		b := wire.AppendFramesHeader(nil, n)
		for seq := 1; seq <= n; seq++ {
			b = wire.AppendFrame(b, uint64(seq), 0, env)
		}
		w.Write(b)
	}))
	rd := dial(t, ts, nil).Reader(testTopic)
	for i, tc := range []struct {
		name    string
		limit   int
		answer  int
		asked   string
		refused bool
	}{
		{"as many as asked for", 3, 3, "3", false},
		{"fewer than asked for", 3, 1, "3", false},
		{"one more than asked for", 3, 4, "3", true},
		{"no limit, the most taken", 0, maxAnswerRecords, strconv.Itoa(maxAnswerRecords), false},
		{"no limit, one more than the most", 0, maxAnswerRecords + 1, strconv.Itoa(maxAnswerRecords), true},
		{"a negative limit is no limit", -5, maxAnswerRecords + 1, strconv.Itoa(maxAnswerRecords), true},
	} {
		answer.Store(int64(tc.answer))
		from := 1000 + i
		recs, err := rd.Read(uint64(from), tc.limit)
		mu.Lock()
		got, made := asked[strconv.Itoa(from)]
		mu.Unlock()
		if !made || got != tc.asked {
			t.Errorf("%s: asked for limit=%q (a request from offset %d was made: %v), want %s", tc.name, got, from, made, tc.asked)
		}
		switch {
		case tc.refused && (err == nil || recs != nil || !strings.Contains(err.Error(), "unusable answer")):
			t.Errorf("%s: Read = %d records, %v; want an unusable answer and no records", tc.name, len(recs), err)
		case !tc.refused && (err != nil || len(recs) != tc.answer):
			t.Errorf("%s: Read = %d records, %v; want %d", tc.name, len(recs), err, tc.answer)
		}
	}
	// The iterators name no limit, so they are held to the same bound.
	answer.Store(maxAnswerRecords + 1)
	var failed error
	var yielded int
	for _, err := range rd.Records(context.Background(), 1) {
		if err != nil {
			failed = err
			break
		}
		yielded++
	}
	if failed == nil || yielded != 0 || !strings.Contains(failed.Error(), "unusable answer") {
		t.Errorf("Records yielded %d records, then %v; want an unusable answer and none", yielded, failed)
	}
}
