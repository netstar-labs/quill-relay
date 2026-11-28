package server

import (
	"bytes"
	"context"
	"encoding/hex"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// An append that records a gap in a stream is told to the relay's own log,
// once per principal per minute with the count held back, and it names the
// topic, the principal, the missing range and the address, never the stream
// (decisions 3 and 14). An append that records none says nothing.
func TestAGapRecordedByAnAppendIsLoggedUnderABudget(t *testing.T) {
	var logged bytes.Buffer
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	ts := serveHandler(t, s)
	gapLines := func() []string {
		var out []string
		for _, l := range strings.Split(logged.String(), "\n") {
			if strings.Contains(l, "stream gap recorded") {
				out = append(out, l)
			}
		}
		return out
	}

	id := sid(1)
	post(t, ts, "edge", encoded(sid(1), 1, 3))
	post(t, ts, "edge", encoded(sid(1), 4, 3))
	if l := gapLines(); len(l) != 0 {
		t.Fatalf("appends with no gap logged:\n%s", logged.String())
	}

	if a := post(t, ts, "edge", encoded(sid(1), 21, 2)); a.status != 200 || a.ack.Gap != 14 {
		t.Fatalf("the gap append: status %d, ack %+v", a.status, a.ack)
	}
	lines := gapLines()
	if len(lines) != 1 {
		t.Fatalf("one gap recorded, %d lines:\n%s", len(lines), logged.String())
	}
	for _, w := range []string{"level=WARN", "principal=edge", "kind=stream_gap", "held_back=0", "topic=" + testTopic, "range=7-20", "addr=127.0.0.1"} {
		if !strings.Contains(lines[0], w) {
			t.Errorf("the gap line has no %q:\n%s", w, lines[0])
		}
	}
	if strings.Contains(lines[0], "stream=") || strings.Contains(lines[0], "stream_id") || strings.Contains(lines[0], hex.EncodeToString(id[:])) {
		t.Errorf("the gap line names the stream:\n%s", lines[0])
	}

	post(t, ts, "edge", encoded(sid(1), 30, 1)) // a second gap in the minute
	post(t, ts, "edge", encoded(sid(1), 40, 1)) // and a third
	if l := gapLines(); len(l) != 1 {
		t.Fatalf("two more gaps in the minute, %d lines:\n%s", len(l), logged.String())
	}
	clock.Advance(60)
	post(t, ts, "edge", encoded(sid(1), 50, 1))
	l := gapLines()
	if len(l) != 2 || !strings.Contains(l[1], "held_back=2") || !strings.Contains(l[1], "range=41-49") {
		t.Fatalf("after the minute:\n%s", logged.String())
	}
}

// The smallest gap there is, one missing sequence, is a gap: the line says it,
// with the range of that one sequence, as it does for any other.
func TestAGapOfOneSequenceIsLogged(t *testing.T) {
	var logged bytes.Buffer
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	ts := serveHandler(t, s)
	post(t, ts, "edge", encoded(sid(1), 1, 3))
	if a := post(t, ts, "edge", encoded(sid(1), 5, 1)); a.status != 200 || a.ack.Gap != 1 {
		t.Fatalf("the append that skips sequence 4: status %d, ack %+v", a.status, a.ack)
	}
	var lines []string
	for _, l := range strings.Split(logged.String(), "\n") {
		if strings.Contains(l, "stream gap recorded") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "range=4-4") {
		t.Fatalf("no gap line for a gap of one sequence, or not for 4-4:\n%s", logged.String())
	}
	if n := s.Stat().Topics[testTopic].Gaps; n != 1 {
		t.Fatalf("Stat counts %d gaps, want 1", n)
	}
}

// The topic counts the gaps its appends record, in Stat, and a request with no
// gap, a duplicate or a stream's first records does not add to it.
func TestTheTopicCountsTheGapsAppendsRecorded(t *testing.T) {
	s := start(t, testConfig(t))
	count := func() uint64 { return s.Stat().Topics[testTopic].Gaps }
	mustAppend(t, s, "edge", sid(1), 1, 3)
	mustAppend(t, s, "edge", sid(1), 1, 3) // a duplicate
	if n := count(); n != 0 {
		t.Fatalf("a first append and its duplicate: counted %d", n)
	}
	mustAppend(t, s, "edge", sid(2), 100, 1)
	if n := count(); n != 1 { // a stream is expected to start at 1
		t.Fatalf("a stream that starts at 100 is a gap of 99: counted %d", n)
	}
	mustAppend(t, s, "edge", sid(1), 4, 2)
	if n := count(); n != 1 {
		t.Fatalf("an append with no gap: counted %d", n)
	}
	mustAppend(t, s, "web", sid(1), 10, 1)
	mustAppend(t, s, "edge", sid(1), 20, 1)
	if n := count(); n != 3 {
		t.Fatalf("three gaps recorded: counted %d", n)
	}
}

// The gap line is written outside the topic's lock: a stalled log sink stops
// the request that logs, not the topic (decision 79).
func TestAStalledLogSinkDoesNotStopTheTopicAtAGap(t *testing.T) {
	sink := &stallingSink{entered: make(chan struct{}), release: make(chan struct{})}
	cfg := testConfig(t)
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
	gapping := make(chan error, 1)
	go func() {
		_, err := s.append(ctx, "edge", noAddr, testTopic, request(t, sid(1), 10, 1))
		gapping <- err
	}()
	select {
	case <-sink.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the gap was not logged")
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
	case err := <-gapping:
		if err != nil {
			t.Fatalf("the gapping append: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the gapping append was not answered once the log sink was let go")
	}
}
