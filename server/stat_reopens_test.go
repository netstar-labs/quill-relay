package server

import (
	"context"
	"errors"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A5-11: a log that fails and reopens in a loop leaves each client with a
// one-second 503 and nothing lasting, so the stat answer carries how many
// times the topic's log failed and was reopened, as the optional member
// reopens, and a topic whose log never failed answers the bytes it did.
func TestAReopenedLogShowsItsCountInTheStatAnswer(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.open = f.open
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	if _, ok := statMembers(t, s)["reopens"]; ok {
		t.Fatalf("a topic whose log never failed answers stat with reopens: %v", statMembers(t, s))
	}

	next := uint64(6)
	for flap := uint64(1); flap <= 2; flap++ {
		f.arm(syncFailLose)
		_, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), next, 5))
		if !errors.Is(err, errStorage) {
			t.Fatalf("flap %d: the failed request returned %v, want a storage error", flap, err)
		}
		waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
		mustAppend(t, s, "edge", sid(1), next, 5) // the retry
		next += 5
		if got := statMembers(t, s)["reopens"]; got != float64(flap) {
			t.Fatalf("after %d flaps stat answers reopens %v, want %d: %v", flap, got, flap, statMembers(t, s))
		}
		st := get[wire.StatResponse](t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
		if st.Reopens != flap {
			t.Fatalf("after %d flaps the decoded answer has Reopens %d", flap, st.Reopens)
		}
	}
	// The count is the topic's own: it is what Stat says.
	if got := s.Stat().Topics[testTopic].Reopens; got != 2 {
		t.Fatalf("Stat says %d reopens, want 2", got)
	}
}
