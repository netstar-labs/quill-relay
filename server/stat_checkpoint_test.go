package server

import (
	"log/slog"
	"os"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A5-18: a topic whose checkpoint cannot be written says so in what an
// operator reads, not only in a Warn each interval: the stat answer carries
// checkpoint_failing and checkpoint_age while it holds, and a topic whose
// checkpoint is written carries neither (so its answer is the bytes it was).

// failCheckpoints puts a directory where the checkpoint's temporary file goes,
// so that every write of it fails.
func failCheckpoints(t testing.TB, cfg Config) {
	t.Helper()
	if err := os.Mkdir(checkpointPath(cfg)+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestAFailingCheckpointShowsInTheStatAnswer(t *testing.T) {
	clock := newFakeClock()
	var logged keystest.Buffer
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	tp := s.topics[testTopic]
	mustAppend(t, s, "edge", sid(1), 1, 1)
	tp.checkpoint() // written: the checkpoint is as old as now
	for _, key := range []string{"checkpoint_failing", "checkpoint_age"} {
		if _, ok := statMembers(t, s)[key]; ok {
			t.Fatalf("a topic whose checkpoint is written answers stat with %s", key)
		}
	}

	clock.Advance(30)
	mustAppend(t, s, "edge", sid(1), 2, 1)
	failCheckpoints(t, cfg)
	tp.checkpoint()
	if len(linesWith(logged.String(), "level=WARN", "checkpoint not written", "topic="+testTopic)) != 1 {
		t.Fatalf("no Warn for the checkpoint that failed:\n%s", logged.String())
	}
	members := statMembers(t, s)
	if members["checkpoint_failing"] != true || members["checkpoint_age"] != float64(30) {
		t.Fatalf("a topic whose checkpoint failed 30 s after the last one answers stat %v", members)
	}
	clock.Advance(10)
	tp.checkpoint()
	if got := statMembers(t, s)["checkpoint_age"]; got != float64(40) {
		t.Fatalf("the age of a checkpoint that is still failing is %v: want 40", got)
	}

	// A write that succeeds ends it.
	os.Remove(checkpointPath(cfg) + ".tmp")
	tp.checkpoint()
	members = statMembers(t, s)
	for _, key := range []string{"checkpoint_failing", "checkpoint_age"} {
		if _, ok := members[key]; ok {
			t.Fatalf("a checkpoint that was written again still answers stat with %s: %v", key, members)
		}
	}
	st := get[wire.StatResponse](t, serveHandler(t, s), "GET", "/v1/topics/"+testTopic+"/stat", "edge", "", nil)
	if st.CheckpointFailing || st.CheckpointAge != 0 {
		t.Fatalf("stat %+v", st)
	}
}

// A topic with nothing to write has no failure to report, however long it has
// been since a checkpoint was written.
func TestAnIdleTopicsCheckpointIsNotFailing(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	s := start(t, cfg)
	tp := s.topics[testTopic]
	tp.checkpoint() // the first pass writes the table the topic opened with
	clock.Advance(3600)
	tp.checkpoint() // nothing changed: nothing to write
	if members := statMembers(t, s); members["checkpoint_failing"] != nil || members["checkpoint_age"] != nil {
		t.Fatalf("an idle topic answers stat %v", members)
	}
	if age := s.Stat().Topics[testTopic].CheckpointAge; age != 0 {
		t.Fatalf("an idle topic's checkpoint is %v old: a pass that finds nothing to write finds the file current", age)
	}
}

// What a failing checkpoint costs is the Warn's and the age's to say; it is
// not an error of a stop (decision 42).
func TestAFailingCheckpointStillStopsWithoutAnError(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	failCheckpoints(t, cfg)
	s.topics[testTopic].checkpoint()
	if !s.Stat().Topics[testTopic].CheckpointFailing {
		t.Fatal("a failed checkpoint is not failing in Stat")
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close with a checkpoint that cannot be written: %v", err)
	}
}
