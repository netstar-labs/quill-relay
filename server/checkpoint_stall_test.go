package server

import (
	"context"
	"log/slog"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// A1d-S1: each topic has its own checkpointer, so a topic whose Sync stalls
// holds up its own checkpoint and no other topic's.

// stalledSync holds every Sync of its log until release is closed (then it
// fails) or the relay closes (as quill holds one while a flush stalls), and
// says when one begins.
type stalledSync struct {
	topicLog
	entered chan struct{} // capacity 1: a Sync has begun
	release <-chan struct{}
}

func (l *stalledSync) Sync(ctx context.Context, seq uint64) error {
	select {
	case l.entered <- struct{}{}:
	default:
	}
	select {
	case <-l.release:
		return errInjected
	case <-ctx.Done():
		return ctx.Err()
	}
}

// heldWarn is a log sink that holds the Warn of one topic's checkpoint that
// failed until release is closed, so that the topic's checkpointer is still
// running after its Sync has ended; every other record is dropped.
type heldWarn struct {
	topic   string
	entered chan struct{} // capacity 1
	release chan struct{}
}

func (h *heldWarn) Enabled(context.Context, slog.Level) bool { return true }
func (h *heldWarn) Handle(_ context.Context, r slog.Record) error {
	if r.Message != "checkpoint not written" {
		return nil
	}
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "topic" && a.Value.String() == h.topic {
			select {
			case h.entered <- struct{}{}:
			default:
			}
			<-h.release
			return false
		}
		return true
	})
	return nil
}
func (h *heldWarn) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *heldWarn) WithGroup(string) slog.Handler      { return h }

// stallTopic opens real logs, and stalls every Sync of the named topic's.
func stallTopic(name string, entered chan struct{}, release <-chan struct{}) func(quill.Config) (topicLog, error) {
	return func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil || filepath.Base(c.Dir) != name {
			return l, err
		}
		return &stalledSync{topicLog: l, entered: entered, release: release}, nil
	}
}

// checkpointers counts the goroutines that are running a topic's checkpointer.
func checkpointers() int {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return strings.Count(string(buf[:n]), "server.(*topic).checkpointer(")
		}
		buf = make([]byte, 2*len(buf))
	}
}

func waitEntered(t testing.TB, entered <-chan struct{}) {
	t.Helper()
	select {
	case <-entered:
	case <-time.After(testCtxTimeout):
		t.Fatal("no checkpoint of the stalled topic began")
	}
}

// Two topics; one topic's checkpoint is stalled in its log's Sync. The other
// topic's checkpoint is still written each interval, and the stalled topic's
// figures say what they said before: its age grows, and it is not failing,
// because no attempt has ended.
func TestAStalledSyncHoldsUpOnlyItsOwnTopicsCheckpoint(t *testing.T) {
	clock := newFakeClock()
	entered := make(chan struct{}, 1)
	cfg := testConfig(t)
	cfg.Topics = append(cfg.Topics, Topic{Name: "stalled", Log: quill.Config{Retention: -1}})
	cfg.now = clock.Now
	cfg.CheckpointInterval = 20 * time.Millisecond
	cfg.open = stallTopic("stalled", entered, nil) // held until Close
	s := start(t, cfg)
	waitEntered(t, entered) // a topic opens with its table to write, so its first pass syncs

	mustAppend(t, s, "edge", sid(1), 1, 1) // the healthy topic has something to write
	clock.Advance(100)
	waitFor(t, "the healthy topic's checkpoint while the other topic's Sync is stalled", func() bool {
		return s.Stat().Topics[testTopic].CheckpointAge == 0
	})
	if st := s.Stat().Topics[testTopic]; st.CheckpointFailing {
		t.Fatalf("the healthy topic: %+v", st)
	}
	if ck := decodedCheckpoint(t, cfg); ck.CentralSeq != 1 {
		t.Fatalf("the healthy topic's checkpoint: %+v, want central sequence 1", ck)
	}
	if st := s.Stat().Topics["stalled"]; st.CheckpointAge != 100*time.Second || st.CheckpointFailing {
		t.Fatalf("the stalled topic's checkpoint is %v old, failing %v: want 100s, not failing", st.CheckpointAge, st.CheckpointFailing)
	}
}

// ended reports whether the topic's checkpointer has returned.
func ended(tp *topic) bool {
	select {
	case <-tp.ckDone:
		return true
	default:
		return false
	}
}

// waitCheckpointers waits for the count of checkpointer goroutines to be want:
// one that has returned may still be on its way out of the stack.
func waitCheckpointers(t testing.TB, want int) {
	t.Helper()
	waitFor(t, "the checkpointer goroutines to number "+strconv.Itoa(want), func() bool { return checkpointers() == want })
}

// A topic's checkpointer starts with the topic and has returned by the time
// the reload that removes the topic, or Close, returns: none outlives its topic
// or the relay.
func TestATopicsCheckpointerEndsWithTheTopic(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics = append(cfg.Topics, Topic{Name: "other", Log: quill.Config{Retention: -1}})
	base := checkpointers()
	s := start(t, cfg)
	waitCheckpointers(t, base+2)

	other := s.topic("other")
	if err := s.Reload(cfg.Topics[:1], Limits{}); err != nil {
		t.Fatal(err)
	}
	if !ended(other) {
		t.Fatal("the reload that removed a topic returned before the topic's checkpointer did")
	}
	waitCheckpointers(t, base+1)

	if err := s.Reload(cfg.Topics, Limits{}); err != nil { // declared again: a topic of its own, with a checkpointer of its own
		t.Fatal(err)
	}
	waitCheckpointers(t, base+2)

	topics := s.allTopics()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tp := range topics {
		if !ended(tp) {
			t.Fatalf("Close returned before topic %s's checkpointer did", tp.name)
		}
	}
	waitCheckpointers(t, base)
}

// A reload that removes a topic whose checkpoint is stalled in Sync waits for
// that Sync, as close has always waited for a checkpoint in flight; the other
// topics' checkpoints go on meanwhile. Once the Sync ends the reload still
// waits for the topic's checkpointer to return, and then returns.
func TestRemovingATopicWhoseSyncIsStalledWaitsForItAlone(t *testing.T) {
	clock := newFakeClock()
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	warn := &heldWarn{topic: "stalled", entered: make(chan struct{}, 1), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.Topics = append(cfg.Topics, Topic{Name: "stalled", Log: quill.Config{Retention: -1}})
	cfg.now = clock.Now
	cfg.CheckpointInterval = 20 * time.Millisecond
	cfg.open = stallTopic("stalled", entered, release)
	cfg.Logger = slog.New(warn)
	base := checkpointers()
	s := start(t, cfg)
	// Registered after start's, so they run first: a failed test must not leave the Sync or the Warn held.
	letGo := sync.OnceFunc(func() { close(release) })
	letWarn := sync.OnceFunc(func() { close(warn.release) })
	t.Cleanup(letGo)
	t.Cleanup(letWarn)
	waitEntered(t, entered)
	stalled := s.topic("stalled")

	reloaded := make(chan error, 1)
	go func() { reloaded <- s.Reload(cfg.Topics[:1], Limits{}) }()
	clock.Advance(100)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	waitFor(t, "the healthy topic's checkpoint while a removed topic's Sync is stalled", func() bool {
		return s.Stat().Topics[testTopic].CheckpointAge == 0
	})
	select {
	case err := <-reloaded:
		t.Fatalf("the reload returned (%v) while the removed topic's checkpoint was in its Sync", err)
	case <-time.After(50 * time.Millisecond):
	}

	letGo() // the Sync fails; the checkpointer is held in its Warn, past close's wait
	waitEntered(t, warn.entered)
	select {
	case err := <-reloaded:
		t.Fatalf("the reload returned (%v) while the removed topic's checkpointer was still running", err)
	case <-time.After(200 * time.Millisecond):
	}
	letWarn()
	select {
	case err := <-reloaded:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(testCtxTimeout):
		t.Fatal("the reload did not return once the removed topic's checkpointer could")
	}
	if !ended(stalled) {
		t.Fatal("the reload that removed a topic returned before the topic's checkpointer did")
	}
	waitCheckpointers(t, base+1)
}
