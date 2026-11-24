package server

import (
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A5-8: the stat answer carries the counts of streams the relay forgot, only
// when they are above zero, so the answer of a topic that forgot none is the
// bytes it was (TestAHealthyTopicsStatAnswerIsUnchangedAndAnOldClientReadsANewOne
// holds the golden), and what it carries is what Server.Stat says.
func TestTheStatAnswerCountsTheStreamsTheRelayForgot(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.StreamsPerPrincipal = 1
	cfg.StreamTTL = 100 * 1e9
	s := start(t, cfg)
	members := statMembers(t, s)
	for _, key := range []string{"evicted", "expired"} {
		if _, ok := members[key]; ok {
			t.Fatalf("a topic that forgot nothing answers stat with %s: %v", key, members)
		}
	}
	mustAppend(t, s, "edge", sid(1), 1, 1)
	clock.Advance(60 * 60)
	mustAppend(t, s, "edge", sid(2), 1, 1) // evicts stream 1
	clock.Advance(100)
	s.topics[testTopic].checkpoint() // expires stream 2
	st := get[wire.StatResponse](t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	if st.Evicted != 1 || st.Expired != 1 {
		t.Fatalf("stat %+v: want one evicted and one expired", st)
	}
	if got := s.Stat().Topics[testTopic]; got.Evicted != st.Evicted || got.Expired != st.Expired {
		t.Fatalf("Server.Stat %+v and the stat answer %+v disagree", got, st)
	}
}
