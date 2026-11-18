package client

import (
	"context"
	"net/http"
	"strconv"
	"strings"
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
	var asked atomic.Value // the limit of the last request
	var answer atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/head") {
			w.Write([]byte(`{"head":1000000}`))
			return
		}
		asked.Store(r.URL.Query().Get("limit"))
		n := int(answer.Load())
		b := wire.AppendFramesHeader(nil, n)
		for seq := 1; seq <= n; seq++ {
			b = wire.AppendFrame(b, uint64(seq), 0, env)
		}
		w.Write(b)
	}))
	rd := dial(t, ts, nil).Reader(testTopic)
	for _, tc := range []struct {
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
		recs, err := rd.Read(1, tc.limit)
		if got := asked.Load(); got != tc.asked {
			t.Errorf("%s: asked for limit=%v, want %s", tc.name, got, tc.asked)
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
