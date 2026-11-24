package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A topic that cannot store what it is sent says so in what an operator reads:
// the stat answer and Server.Stat. quill reports the state (DiskFull,
// FlushFailing, BufferedRecords, LastFlushOK) and the relay carries it.

// fullDiskConfig is a topic whose free-space floor can never be met, with the
// shortest sweep, which finds that within a second.
func fullDiskConfig(t testing.TB) Config {
	cfg := testConfig(t)
	cfg.Topics = []Topic{{Name: testTopic, Log: quill.Config{Retention: -1, MinFreeBytes: 1 << 60, PruneInterval: time.Second}}}
	return cfg
}

// statMembers is the stat answer of a topic as its members, by name.
func statMembers(t testing.TB, s *Server) map[string]any {
	t.Helper()
	status, _, body := rawCall(t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	if status != 200 {
		t.Fatalf("stat: %d %s", status, body)
	}
	var members map[string]any
	if err := json.Unmarshal(body, &members); err != nil {
		t.Fatal(err)
	}
	return members
}

func TestAFullDiskShowsInTheStatAnswerAndInServerStat(t *testing.T) {
	s := start(t, fullDiskConfig(t))
	keystest.WaitFor(t, "the log to find its disk full", 10*time.Second, 5*time.Millisecond, func() bool {
		return s.Stat().Topics[testTopic].Log.DiskFull
	})
	members := statMembers(t, s)
	if members["disk_full"] != true {
		t.Fatalf("a topic with a full disk answers stat %v: no disk_full", members)
	}
	if _, ok := members["flush_failing"]; ok {
		t.Fatalf("flush_failing is set on a topic whose flushes work: %v", members)
	}
	st := get[wire.StatResponse](t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	if !st.DiskFull || st.FlushFailing || st.LastFlushOK == 0 {
		t.Fatalf("stat %+v", st)
	}
}

// flushFailingLog reports a log whose flushes fail and hold three records.
type flushFailingLog struct {
	topicLog
	at time.Time
}

func (l flushFailingLog) Stat() (quill.Stats, error) {
	st, err := l.topicLog.Stat()
	st.FlushFailing, st.BufferedRecords, st.LastFlushOK = true, 3, l.at
	return st, err
}

func TestAFailingFlushShowsInTheStatAnswerAndInServerStat(t *testing.T) {
	cfg := testConfig(t)
	at := time.Unix(1700000000, 0)
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		return flushFailingLog{l, at}, err
	}
	s := start(t, cfg)
	if got := s.Stat().Topics[testTopic].Log; !got.FlushFailing || got.BufferedRecords != 3 {
		t.Fatalf("Server.Stat: %+v", got)
	}
	members := statMembers(t, s)
	if members["flush_failing"] != true || members["buffered_records"] != float64(3) || members["last_flush_ok"] != float64(at.Unix()) {
		t.Fatalf("a topic whose flushes fail answers stat %v: want flush_failing, 3 buffered_records, last_flush_ok %d", members, at.Unix())
	}
	if _, ok := members["disk_full"]; ok {
		t.Fatalf("disk_full is set on a topic whose disk has room: %v", members)
	}
}

// oldStatResponse is StatResponse as it was before these members: what a client
// of the earlier version decodes into (the Go client decodes with
// encoding/json, which ignores a member it does not know).
type oldStatResponse struct {
	Head            uint64     `json:"head"`
	First           uint64     `json:"first"`
	Records         uint64     `json:"records"`
	Bytes           int64      `json:"bytes"`
	Segments        int        `json:"segments"`
	Holes           []wire.Gap `json:"holes,omitempty"`
	DedupIncomplete bool       `json:"dedup_incomplete,omitempty"`
}

// A healthy topic's answer is the bytes it was before, and an older client
// reads the answer of a topic that has the new members (decision 56).
func TestAHealthyTopicsStatAnswerIsUnchangedAndAnOldClientReadsANewOne(t *testing.T) {
	s := start(t, testConfig(t))
	mustAppend(t, s, "edge", sid(1), 1, 3)
	status, _, body := rawCall(t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	if status != 200 {
		t.Fatalf("stat: %d %s", status, body)
	}
	st := s.Stat().Topics[testTopic].Log
	old := oldStatResponse{Head: st.Head, First: st.First, Records: st.Records, Bytes: st.Bytes, Segments: st.Segments}
	if want := wire.EncodeControl(old); string(body) != string(want) {
		t.Fatalf("a healthy topic answers\n %s\nwant the bytes of before\n %s", body, want)
	}

	full := start(t, fullDiskConfig(t))
	keystest.WaitFor(t, "the log to find its disk full", 10*time.Second, 5*time.Millisecond, func() bool {
		return full.Stat().Topics[testTopic].Log.DiskFull
	})
	_, _, body = rawCall(t, serveHandler(t, full), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	var got oldStatResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("an old client cannot read %s: %v", body, err)
	}
	if got.First != 1 || got.Segments != 1 {
		t.Fatalf("an old client reads %+v from %s", got, body)
	}
}
