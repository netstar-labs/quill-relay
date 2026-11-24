package server

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// The stream table ages streams by the time that has passed, not by what the
// wall clock says (decision 14 forgets a stream idle for a week; a step of the
// clock is not a week of idleness). A test steps the wall clock, which the
// Config's now returns, and moves the steady clock (Config.mono, seconds since
// New) only by real time.
type steppedClock struct{ wall, steady atomic.Int64 }

func newSteppedClock(wall int64) *steppedClock {
	c := &steppedClock{}
	c.wall.Store(wall)
	return c
}

func (c *steppedClock) now() time.Time { return time.Unix(c.wall.Load(), 0) }
func (c *steppedClock) mono() time.Duration {
	return time.Duration(c.steady.Load()) * time.Second
}

// pass is real time: both clocks move. step is a jump of the wall clock alone.
func (c *steppedClock) pass(d int64) { c.wall.Add(d); c.steady.Add(d) }
func (c *steppedClock) step(d int64) { c.wall.Add(d) }

func steppedConfig(t *testing.T, c *steppedClock) Config {
	cfg := testConfig(t)
	cfg.now, cfg.mono = c.now, c.mono
	return cfg
}

// R3: a forward step of the wall clock past StreamTTL, seen by a checkpoint, made
// the relay forget streams that had been idle for seconds; after the clock was
// corrected, a retry of an acknowledged batch was stored again.
func TestAForwardStepOfTheWallClockDoesNotMakeTheRelayForgetStreams(t *testing.T) {
	c := newSteppedClock(1_700_000_000)
	cfg := steppedConfig(t, c)
	cfg.CheckpointInterval = 20 * time.Millisecond
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	c.pass(2)

	c.step(8 * 24 * 3600) // the clock jumps forward
	mustAppend(t, s, "edge", sid(2), 2, 1)
	time.Sleep(200 * time.Millisecond) // the ticker runs checkpointNow, with the clock stepped
	c.step(-8 * 24 * 3600)             // and the clock is put right

	if ack := mustAppend(t, s, "edge", sid(1), 1, 3); ack.Duplicates != 3 || ack.Accepted != 0 {
		t.Fatalf("the retry of an acknowledged batch after a step of the clock: %+v, want 3 duplicates", ack)
	}
}

// The control: a stream idle for eight days of real time is forgotten, as decision 14 says.
func TestAStreamIdleForAWeekOfRealTimeIsStillForgotten(t *testing.T) {
	c := newSteppedClock(1_700_000_000)
	cfg := steppedConfig(t, c)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	c.pass(8 * 24 * 3600)
	mustAppend(t, s, "edge", sid(2), 2, 1)
	if err := s.topic(testTopic).checkpointNow(); err != nil {
		t.Fatal(err)
	}
	if ack := mustAppend(t, s, "edge", sid(1), 1, 3); ack.Duplicates != 0 || ack.Accepted != 3 {
		t.Fatalf("a retry after eight days of real idleness: %+v, want the batch stored again (decision 14)", ack)
	}
}

// R4: a backward step made a principal at its limit wait, for new streams,
// until the wall clock passed the step plus StreamIdle.
func TestABackwardStepOfTheWallClockDoesNotBlockNewStreams(t *testing.T) {
	c := newSteppedClock(1_700_000_000)
	cfg := steppedConfig(t, c)
	cfg.StreamsPerPrincipal = 2
	cfg.StreamIdle = time.Hour
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	c.step(-3 * 3600)
	c.pass(2 * 3600) // two hours of real time: both streams are idle for longer than StreamIdle
	if _, err := s.append(t.Context(), "edge", noAddr, testTopic, request(t, sid(3), 1, 1)); err != nil {
		t.Fatalf("a third stream after two real hours of idleness and a backward step: %v (streams_full: %v)", err, errors.Is(err, errStreamsFull))
	}
}
