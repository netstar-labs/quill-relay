package server

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"
)

// stallingSink is a log sink whose Handle blocks until released: a relay log
// on a pipe whose reader has stopped.
type stallingSink struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (h *stallingSink) Enabled(context.Context, slog.Level) bool { return true }
func (h *stallingSink) Handle(context.Context, slog.Record) error {
	h.once.Do(func() { close(h.entered) })
	<-h.release
	return nil
}
func (h *stallingSink) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *stallingSink) WithGroup(string) slog.Handler      { return h }

// The relay's own log line about an eviction is written outside the topic's
// lock: a stalled log sink stalls the one request that logs, not every append
// and Stat of the topic (decision 79).
func TestAStalledLogSinkDoesNotStopTheTopic(t *testing.T) {
	clock := newFakeClock()
	sink := &stallingSink{entered: make(chan struct{}), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.StreamsPerPrincipal = 1
	cfg.now = clock.Now
	cfg.Logger = slog.New(sink)
	s := start(t, cfg)
	closeWithin(t, s, 10*time.Second)
	// The appends carry a context that a cleanup cancels before the relay's Close.
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var releaseOnce sync.Once
	releaseSink := func() { releaseOnce.Do(func() { close(sink.release) }) }
	defer releaseSink()

	mustAppend(t, s, "edge", sid(1), 1, 1)
	clock.Advance(60 * 60)
	evicting := make(chan error, 1)
	go func() {
		_, err := s.append(ctx, "edge", noAddr, testTopic, request(t, sid(2), 1, 1))
		evicting <- err
	}()
	select {
	case <-sink.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the eviction was not logged")
	}

	others := make(chan error, 1)
	go func() {
		_, err := s.append(ctx, "other", noAddr, testTopic, request(t, sid(3), 1, 1))
		s.Stat()
		others <- err
	}()
	select {
	case err := <-others:
		if err != nil {
			t.Fatalf("another principal's append: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("another principal's append or Stat is blocked while the log sink is stalled")
	}
	releaseSink()
	select {
	case err := <-evicting:
		if err != nil {
			t.Fatalf("the evicting append: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the evicting append was not answered once the log sink was let go")
	}
}
