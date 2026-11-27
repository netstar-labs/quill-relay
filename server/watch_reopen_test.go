package server

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// The watch that the checkpointer runs on every tick finds the topic's log
// absent while a reopen is under way, and does nothing: it does not ask a log
// that is not there. The reopen is held at the gate and watch is called by the
// test, so that no tick has to fall inside the window.
func TestWatchLeavesATopicAloneWhileItsLogIsBeingReopened(t *testing.T) {
	f := &faults{gate: make(chan struct{})}
	cfg := testConfig(t)
	cfg.open = f.open
	s := start(t, cfg)
	// Registered after start's, so it runs first: a failed test must not leave the reopen held.
	release := sync.OnceFunc(func() { close(f.gate) })
	t.Cleanup(release)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	tp := s.topic(testTopic)

	f.arm(syncFailLose)
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 6, 5)); !errors.Is(err, errStorage) {
		t.Fatalf("the append that met the failure returned %v", err)
	}
	if st := s.Stat().Topics[testTopic]; !st.Reopening || st.Reopens != 1 {
		t.Fatalf("while the reopen is held: %+v", st)
	}

	tp.watch()
	tp.watch()

	if st := s.Stat().Topics[testTopic]; !st.Reopening || st.Reopens != 1 {
		t.Fatalf("after watch ran during the reopen: %+v, want it still reopening, once", st)
	}
	release()
	waitFor(t, "the reopen", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	tp.watch() // a healthy log is left in service
	if st := s.Stat().Topics[testTopic]; st.Reopening || st.Reopens != 1 {
		t.Fatalf("after watch ran on the reopened log: %+v", st)
	}
}
