package server

import (
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A Close during a Reload that is opening topics stops the Reload after the
// topic it is on, rather than waiting for every added topic: the stop of a
// relay is not held for as long as the rebuild of the topics it was adding.
func TestACloseDuringAReloadStopsItAfterTheTopicItIsOn(t *testing.T) {
	cfg := testConfig(t)
	var opened atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	cfg.open = func(c quill.Config) (topicLog, error) {
		if opened.Add(1) == 2 { // the first topic the Reload adds
			close(entered)
			<-release
		}
		return openQuill(c)
	}
	s := start(t, cfg)
	topics := []Topic{cfg.Topics[0]}
	for _, n := range []string{"a", "b", "c", "d"} {
		topics = append(topics, Topic{Name: n, Log: quill.Config{Retention: -1}})
	}
	reloaded := make(chan error, 1)
	go func() { reloaded <- s.Reload(topics, Limits{}) }()
	<-entered
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	// Close marks the relay closed before it waits for the Reload.
	keystest.WaitFor(t, "Close to mark the server closed", 5*time.Second, time.Millisecond, s.isClosed)
	close(release)
	if err := <-reloaded; !errors.Is(err, errClosed) {
		t.Fatalf("Reload after a Close: %v, want errClosed", err)
	}
	if err := <-closed; err != nil {
		t.Fatalf("Close: %v", err)
	}
	if n := opened.Load(); n != 2 {
		t.Fatalf("%d logs opened: the Reload went on past the topic it was on after the Close (want 2)", n)
	}
	if n := len(s.allTopics()); n != 1 {
		t.Fatalf("%d topics registered, want only the declared one", n)
	}
}

// failingClose is a log whose Close fails, after closing the log underneath.
type failingClose struct {
	topicLog
	err error
}

func (f failingClose) Close() error { return errors.Join(f.err, f.topicLog.Close()) }

// A removed topic whose log fails to close has already been removed, and the
// new limits are already in force when that is known: Reload says so in the
// log and returns nil, rather than returning an error that the daemon reports
// as "not changed" while the change is live.
func TestAReloadWhoseRemovedTopicFailsToCloseHasTakenEffect(t *testing.T) {
	cfg := testConfig(t)
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	diskFull := errors.New("disk full")
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil || filepath.Base(c.Dir) != "audit" {
			return l, err
		}
		return failingClose{l, diskFull}, nil
	}
	cfg.Topics = append(cfg.Topics, topicNamed("audit"))
	s := start(t, cfg)
	if err := s.Reload([]Topic{topicNamed(testTopic)}, Limits{Conns: 7}); err != nil {
		t.Fatalf("Reload: %v: the change had taken effect, so the error says the opposite", err)
	}
	if s.topic("audit") != nil || s.limits().Conns != 7 {
		t.Fatalf("the change did not take effect: topic %v, conns %d", s.topic("audit"), s.limits().Conns)
	}
	out := logged.String()
	if !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "audit") || !strings.Contains(out, "disk full") {
		t.Fatalf("the failed close was not logged as an error:\n%s", out)
	}
}

// closeCounted counts the closes of the logs of the topics it is given.
type closeCounted struct {
	topicLog
	closes *atomic.Int32
}

func (c closeCounted) Close() error { c.closes.Add(1); return c.topicLog.Close() }

// A Reload that cannot open one of its new topics changes nothing, and the
// topics it had opened before that one are closed, not left holding their logs
// open with nothing to close them.
func TestAReloadThatFailsClosesTheTopicsItHadOpened(t *testing.T) {
	cfg := testConfig(t)
	var freshCloses atomic.Int32
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil || filepath.Base(c.Dir) != "fresh" {
			return l, err
		}
		return closeCounted{l, &freshCloses}, nil
	}
	s := start(t, cfg)
	broken := Topic{Name: "zbroken", Log: quill.Config{SegmentBytes: -1}} // the log refuses to open
	err := s.Reload([]Topic{cfg.Topics[0], topicNamed("fresh"), broken}, Limits{})
	if err == nil || !strings.Contains(err.Error(), "topic zbroken") {
		t.Fatalf("Reload with a topic that cannot be opened: %v", err)
	}
	if got := freshCloses.Load(); got != 1 {
		t.Fatalf("the topic opened before the failure was closed %d times, want once", got)
	}
	if s.topic("fresh") != nil || len(s.allTopics()) != 1 {
		t.Fatalf("a failed reload registered topics: %d", len(s.allTopics()))
	}
}
