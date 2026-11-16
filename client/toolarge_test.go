package client

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// One record over the relay's body limit gets a 413 as a request of its own, and
// no retry or smaller request changes that. The error says which record, how big,
// and what to change, whoever answered 413, and is still the refusal: a *StatusError
// that is Permanent, with the relay's own words in it. The record is not skipped.
func TestStreamAppendNamesARecordTooLargeForOneRequest(t *testing.T) {
	s := &script{answer: func(_ int, req *wire.AppendRequest) (int, map[string]string) {
		if req.Count > 1 || req.First == 3 {
			return 413, nil
		}
		return 200, nil
	}}
	c := dial(t, serveTLS(t, s), nil)
	st := c.Stream(testTopic, envelope.StreamID{11})
	recs := streamRecords(1, 4)
	recs[2].Payload = make([]byte, 5000)
	ack, err := st.Append(context.Background(), 1, recs)
	var se *StatusError
	if !errors.As(err, &se) || se.Status != 413 || !se.Permanent() {
		t.Fatalf("Append = %v, want a permanent *StatusError of 413", err)
	}
	for _, want := range []string{
		"record 3", "5000 bytes", "limits.body_bytes", "MaxPayloadBytes", "the relay (or a proxy in front of it)",
		"relay: 413 scripted: as the test asked", // the relay's own text is kept
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not contain %q:\n%v", want, err)
		}
	}
	// Records 1 and 2 were acknowledged before it, and the caller can tell: nothing past 3 was sent.
	if ack.Accepted != 2 || ack.HWM != 2 {
		t.Errorf("the ack so far is %+v, want the two records before the large one", ack)
	}
	for _, r := range s.seen() {
		if r.first > 3 {
			t.Fatalf("a record after the one that is too large was sent: %+v", s.seen())
		}
	}
}

// State asks for one stream by id and must not act on the state of another.
func TestStreamStateRefusesAnAnswerForAnotherStream(t *testing.T) {
	var answer string
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, answer)
	}))
	c := dial(t, ts, nil)
	id11, id12 := envelope.StreamID{11}, envelope.StreamID{12}
	st := c.Stream(testTopic, id11)
	mine, other := hex.EncodeToString(id11[:]), hex.EncodeToString(id12[:])

	answer = `{"streams":[{"id":"` + mine + `","hwm":7,"last_central":9,"last_seen":1}]}`
	if got, err := st.State(context.Background()); err != nil || !got.Known || got.HWM != 7 {
		t.Fatalf("the answer for the stream asked about: %+v, %v", got, err)
	}
	for name, body := range map[string]string{
		"another stream":          `{"streams":[{"id":"` + other + `","hwm":7,"last_central":9,"last_seen":1}]}`,
		"two streams":             `{"streams":[{"id":"` + mine + `","hwm":7},{"id":"` + other + `","hwm":8}]}`,
		"an id that is not a hex": `{"streams":[{"id":"nope","hwm":7}]}`,
	} {
		answer = body
		if got, err := st.State(context.Background()); err == nil || got.Known {
			t.Errorf("%s: State = %+v, %v; want an error and no state", name, got, err)
		}
	}
	answer = `{"streams":[]}`
	if got, err := st.State(context.Background()); err != nil || got.Known {
		t.Errorf("no streams: %+v, %v; want unknown and no error", got, err)
	}
}
