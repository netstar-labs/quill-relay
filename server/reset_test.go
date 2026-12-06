package server

import (
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func resetPath(id envelope.StreamID) string { return fmt.Sprintf("%s/streams/%x/reset", base, id[:]) }

func streamOf(t testing.TB, s *Server, principal string, id envelope.StreamID) wire.Stream {
	t.Helper()
	tp := s.topics[testTopic]
	tp.mu.Lock()
	defer tp.mu.Unlock()
	st := tp.table.Get(principal, id)
	if st == nil {
		t.Fatalf("no stream %x for %s", id[:2], principal)
	}
	return st.Stream
}

// The reset route (decision 9): a principal lowers the mark of one of its own
// streams, with a reason, if it is allowed to; records above the new mark are
// then new, and records at or below it are still duplicates.
func TestStreamReset(t *testing.T) {
	cfg := testConfig(t)
	cfg.Authorizer = resetOnly{"operator-edge"}
	logged := &keystest.Buffer{}
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "operator-edge", sid(1), 1, 100)
	mustAppend(t, s, "plain-edge", sid(1), 1, 100)
	reset := func(to uint64, reason string) wire.ResetRequest { return wire.ResetRequest{To: &to, Reason: reason} }

	// One stream asked for by id carries the checksum of its last record.
	one := get[wire.StreamsResponse](t, ts, "GET", fmt.Sprintf("%s/streams?id=%x", base, sid(1)), "operator-edge", "", nil).Streams
	if want := fmt.Sprintf("%08x", wire.RecordSum(1700000099, payloadFor(sid(1), 100))); len(one) != 1 || one[0].HWM != 100 || one[0].LastSum != want {
		t.Fatalf("the stream by id: %+v, want sum %s", one, want)
	}
	if all := get[wire.StreamsResponse](t, ts, "GET", base+"/streams", "operator-edge", "", nil).Streams; len(all) != 1 || all[0].LastSum != "" {
		t.Fatalf("the list carries a checksum: %+v", all)
	}
	if none := get[wire.StreamsResponse](t, ts, "GET", fmt.Sprintf("%s/streams?id=%x", base, sid(7)), "operator-edge", "", nil).Streams; len(none) != 0 {
		t.Fatalf("an unknown stream by id: %+v", none)
	}
	refused(t, ts, "GET", base+"/streams?id=xyz", "operator-edge", "", nil, 400, wire.CodeMalformed)

	// Who may, and on what.
	refused(t, ts, "POST", resetPath(sid(1)), "plain-edge", "", reset(40, "r"), 403, wire.CodeForbidden)
	refused(t, ts, "POST", "/v1/topics/nope/streams/"+strings.Repeat("0", 32)+"/reset", "plain-edge", "", reset(40, "r"), 403, wire.CodeForbidden)
	refused(t, ts, "POST", "/v1/topics/nope/streams/"+strings.Repeat("0", 32)+"/reset", "operator-edge", "", reset(40, "r"), 404, wire.CodeUnknownTopic)
	refused(t, ts, "GET", resetPath(sid(1)), "operator-edge", "", nil, 405, wire.CodeMethodNotAllowed)
	for name, body := range map[string]any{
		"no reason": reset(40, ""), "a long reason": reset(40, strings.Repeat("r", 201)), "no body": "", "an unknown field": `{"to":40,"reason":"r","force":true}`,
		"past the largest sequence": reset(wire.MaxStreamSeq+1, "r"),
		"no to":                     `{"reason":"r"}`, "a null to": `{"to":null,"reason":"r"}`,
	} {
		if got, _, out := rawCall(t, ts, "POST", resetPath(sid(1)), "operator-edge", "", body); got != 400 {
			t.Errorf("a reset with %s: %d %s", name, got, out)
		}
	}
	refused(t, ts, "POST", base+"/streams/abc/reset", "operator-edge", "", reset(40, "r"), 400, wire.CodeMalformed)
	// The preconditions: the stream exists, and its mark is above the sequence.
	refused(t, ts, "POST", resetPath(sid(9)), "operator-edge", "", reset(40, "r"), 409, wire.CodeNotRewound)
	refused(t, ts, "POST", resetPath(sid(1)), "operator-edge", "", reset(100, "r"), 409, wire.CodeNotRewound)
	refused(t, ts, "POST", resetPath(sid(1)), "operator-edge", "", reset(500, "r"), 409, wire.CodeNotRewound)
	if st := streamOf(t, s, "operator-edge", sid(1)); st.HWM != 100 || st.Resets != 0 {
		t.Fatalf("a refused reset changed the stream: %+v", st)
	}

	if got := get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "operator-edge", "", reset(40, "edge restored")); got != (wire.ResetResponse{HWM: 40, Was: 100}) {
		t.Fatalf("the reset: %+v", got)
	}
	// It is another principal's stream of the same ID that is untouched.
	if st := streamOf(t, s, "plain-edge", sid(1)); st.HWM != 100 || st.Resets != 0 {
		t.Fatalf("another principal's stream: %+v", st)
	}
	st := streamOf(t, s, "operator-edge", sid(1))
	if st.HWM != 40 || st.Resets != 1 || st.LastResetAt == 0 || st.LastCentral != 100 {
		t.Fatalf("after the reset: %+v", st)
	}
	// The checksum is gone: the record at the old mark is not the one at the new.
	if one := get[wire.StreamsResponse](t, ts, "GET", fmt.Sprintf("%s/streams?id=%x", base, sid(1)), "operator-edge", "", nil).Streams; one[0].HWM != 40 || one[0].LastSum != "" {
		t.Fatalf("the stream by id after the reset: %+v", one)
	}
	// At or below the mark is still a duplicate; above it is stored, with no gap.
	if a := mustAppend(t, s, "operator-edge", sid(1), 31, 20); a.Duplicates != 10 || a.Accepted != 10 || a.Gap != 0 || a.HWM != 50 {
		t.Fatalf("an append across the new mark: %+v", a)
	}
	// The reset is logged, as a warning, with who, which stream, from where to where
	// and why (T20; A7 second reader, Y-29: no test read the line).
	if want := fmt.Sprintf(`level=WARN msg="stream reset" topic=%s principal=operator-edge stream=%x from=100 to=40 reason="edge restored"`, testTopic, sid(1)); !strings.Contains(logged.String(), want) {
		t.Fatalf("the relay's log has no line %s:\n%s", want, logged.String())
	}
	if rs := s.Stat().Topics[testTopic].Resets; len(rs) != 1 || rs[0].From != 100 || rs[0].To != 40 || rs[0].Reason != "edge restored" || rs[0].Principal != "operator-edge" {
		t.Fatalf("Stat().Resets: %+v", rs)
	}
	// Only the last sixteen are kept.
	for i := range 20 {
		get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "operator-edge", "", reset(uint64(49-i), "again"))
	}
	if rs := s.Stat().Topics[testTopic].Resets; len(rs) != 16 || rs[15].To != 30 {
		t.Fatalf("after 21 resets, Stat keeps %d", len(rs))
	}
}

// A reason of 200 bytes is the longest a reset takes: the answer says 1 to 200,
// so 200 is taken and 201 is refused. The reason is kept whole, as sent.
func TestAResetReasonOfExactly200BytesIsTaken(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 100)
	reset := func(to uint64, reason string) wire.ResetRequest { return wire.ResetRequest{To: &to, Reason: reason} }
	refused(t, ts, "POST", resetPath(sid(1)), "edge", "", reset(40, strings.Repeat("r", 201)), 400, wire.CodeMalformed)
	if st := streamOf(t, s, "edge", sid(1)); st.HWM != 100 || st.Resets != 0 {
		t.Fatalf("a refused reset changed the stream: %+v", st)
	}
	reason := strings.Repeat("r", 199) + "z"
	if got := get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "edge", "", reset(40, reason)); got != (wire.ResetResponse{HWM: 40, Was: 100}) {
		t.Fatalf("a reset with a reason of 200 bytes: %+v", got)
	}
	if rs := s.Stat().Topics[testTopic].Resets; len(rs) != 1 || rs[0].Reason != reason {
		t.Fatalf("Stat().Resets: %+v", rs)
	}
}

// resetOnly lets one principal reset, and everyone append and read.
type resetOnly struct{ principal string }

func (r resetOnly) Authorize(a Access) bool { return a.Op != OpReset || a.Principal == r.principal }

// A reset is durable before it is answered, and survives whatever the
// checkpoint is afterwards (decisions 9 and 34): with the checkpoint written at
// the reset; with a checkpoint from before it, once a record has followed; and
// with no checkpoint at all, once a record has followed. If nothing followed and
// the checkpoint is lost, the mark returns to where the log puts it, which the
// shipper sees as a rewind again: the reset is asked for twice, never half-kept.
func TestAResetSurvivesARebuild(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 100)
	s.topics[testTopic].checkpoint()
	before, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatal(err)
	}
	get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "edge", "", wire.ResetRequest{To: new(uint64(40)), Reason: "r"})
	// The answer has been sent: the disk as it is now is what a crash would leave.
	atReset, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if ck, err := wire.DecodeCheckpoint(atReset); err != nil || len(ck.Streams) != 1 || ck.Streams[0].HWM != 40 || ck.Streams[0].Resets != 1 {
		t.Fatalf("the checkpoint on disk when the reset was answered: %+v, %v", ck, err)
	}
	restart := func(checkpoint []byte) wire.Stream {
		t.Helper()
		s.Close()
		if checkpoint == nil {
			os.Remove(checkpointPath(cfg))
		} else if err := os.WriteFile(checkpointPath(cfg), checkpoint, 0o600); err != nil {
			t.Fatal(err)
		}
		s = start(t, cfg)
		return streamOf(t, s, "edge", sid(1))
	}
	if st := restart(atReset); st.HWM != 40 || st.Resets != 1 {
		t.Fatalf("restarted on the reset's own checkpoint: %+v", st)
	}
	// Nothing has followed the reset. With the checkpoint lost, the log says 100.
	if st := restart(nil); st.HWM != 100 || st.Resets != 0 {
		t.Fatalf("a reset with no record after it and no checkpoint: %+v", st)
	}
	// Reset again, and let records follow: now the log itself carries the reset.
	ts = serveHandler(t, s)
	get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "edge", "", wire.ResetRequest{To: new(uint64(40)), Reason: "r"})
	mustAppend(t, s, "edge", sid(1), 41, 5)
	want := streamOf(t, s, "edge", sid(1))
	if want.HWM != 45 || want.Resets != 1 {
		t.Fatalf("after the reset and five records: %+v", want)
	}
	for name, checkpoint := range map[string][]byte{"no checkpoint": nil, "a checkpoint from before the reset": before} {
		got := restart(checkpoint)
		// The relay's clock then, a record's time now: a rebuilt stream takes the time quill
		// stamped on its last record, which falls in a later second when the test crosses a
		// second boundary. A use rebuilt from the log is never earlier than the live one.
		if got.LastUsed < want.LastUsed {
			t.Errorf("restarted with %s: last use %d is before the live %d", name, got.LastUsed, want.LastUsed)
		}
		got.LastSeen, got.LastResetAt, got.LastUsed = want.LastSeen, want.LastResetAt, want.LastUsed
		if !reflect.DeepEqual(got, want) {
			t.Errorf("restarted with %s:\n%+v\nwant\n%+v", name, got, want)
		}
		if a := mustAppend(t, s, "edge", sid(1), 41, 5); a.Duplicates != 5 {
			t.Errorf("restarted with %s: a retry of the records after the reset: %+v", name, a)
		}
	}
}

// A reset that cannot be made durable is refused as a storage failure and
// leaves the stream as it was.
func TestAResetThatCannotBeMadeDurableIsUndone(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 100)
	if err := os.Mkdir(checkpointPath(cfg)+".tmp", 0o700); err != nil { // where the checkpoint's temporary file goes
		t.Fatal(err)
	}
	refused(t, ts, "POST", resetPath(sid(1)), "edge", "", wire.ResetRequest{To: new(uint64(40)), Reason: "r"}, 500, wire.CodeStorage)
	if st := streamOf(t, s, "edge", sid(1)); st.HWM != 100 || st.Resets != 0 || st.LastResetAt != 0 {
		t.Fatalf("after a reset that failed: %+v", st)
	}
	if len(s.Stat().Topics[testTopic].Resets) != 0 {
		t.Fatal("a failed reset is in Stat")
	}
	os.Remove(checkpointPath(cfg) + ".tmp")
	get[wire.ResetResponse](t, ts, "POST", resetPath(sid(1)), "edge", "", wire.ResetRequest{To: new(uint64(40)), Reason: "r"})
}
