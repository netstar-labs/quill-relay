package server

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// statWait is how long Stat waits for the figures of a topic that need t.mu and
// the log's lock. quill's flush holds the log's lock through an fsync and an
// append waits for it holding t.mu, so while a disk is stalled those two are
// not to be had, and the figures that need no lock (what is in flight, how long
// Sync has waited) are the ones that say so.
const statWait = 250 * time.Millisecond

// syncClock is how long the requests of a topic have waited for Sync. Its own
// mutex is held for a few instructions and never with t.mu or the log's lock,
// so reading it cannot wait on a disk.
type syncClock struct {
	mu    sync.Mutex
	n     int       // requests inside Sync
	since time.Time // when n last rose from zero: the start of the busy stretch. A wait that is still going began at or after it, so now less since is at least as long as the oldest of them has waited, and longer when the waits overlap without a gap
	last  time.Duration
}

func (c *syncClock) begin(now time.Time) {
	c.mu.Lock()
	if c.n == 0 {
		c.since = now
	}
	c.n++
	c.mu.Unlock()
}

func (c *syncClock) end(took time.Duration) {
	c.mu.Lock()
	c.n--
	c.last = took
	c.mu.Unlock()
}

// wait is the time since the busy stretch began, the last moment when no
// request was waiting for Sync, or, when none is waiting, the time the last
// Sync took. It is an upper bound for how long the oldest request still
// waiting has waited: it is that wait's own length unless waits overlapped
// without a gap, when it is longer.
func (c *syncClock) wait() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n > 0 {
		return time.Since(c.since)
	}
	return c.last
}

// timedSync is log.Sync, counted in t.syncs. The wait is ended by the return,
// whether Sync returned an error or a panic unwinds it.
func (t *topic) timedSync(ctx context.Context, log topicLog, seq uint64) error {
	start := time.Now()
	t.syncs.begin(start)
	defer func() { t.syncs.end(time.Since(start)) }()
	return log.Sync(ctx, seq)
}

// statProbe is the read of statLocked that is in progress for a topic. Callers
// that come while it is waiting share it, so a stalled disk leaves one
// goroutine behind and not one for every call of Stat.
type statProbe struct {
	mu  sync.Mutex
	cur *probeRun
}

type probeRun struct {
	done chan struct{}
	st   TopicStat // valid once done is closed
}

// startProbe returns the read in progress, starting one if there is none.
func (t *topic) startProbe() *probeRun {
	p := &t.probe
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cur == nil {
		run := &probeRun{done: make(chan struct{})}
		p.cur = run
		go func() {
			run.st = t.statLocked()
			p.mu.Lock()
			p.cur = nil
			p.mu.Unlock()
			close(run.done)
		}()
	}
	return p.cur
}

// stat is the topic's statistics. What needs no lock is always read; the rest
// is read if ctx lasts until it can be, and otherwise left zero, with
// LogUnread set.
func (t *topic) stat(ctx context.Context, run *probeRun) TopicStat {
	var st TopicStat
	select {
	case <-run.done:
		st = run.st
	case <-ctx.Done():
		select { // ready at the same moment: take it
		case <-run.done:
			st = run.st
		default:
			st.LogUnread = true
		}
	}
	st.InFlight = int(t.inflight.Load())
	st.SyncWait = t.syncs.wait()
	return st
}

// The states of a read of figures: waited for, or let go by whichever of the read
// and its route came to it first.
const (
	readWaited int32 = iota
	readReturned
	readAbandoned
)

// figures runs read for a route that only reports on a topic (stat, head,
// consumers, offset). read needs mu or the log's lock, which quill's flush holds
// through an fsync, so it waits as long as a disk stalls. The route waits for it
// for statWait at most, and not at all once its client has gone, so that its
// request slot is given back: then it answers 503 busy, and read is left to end
// on its own, its result dropped.
//
// A read its route let go is counted in t.stuck until it ends, and while one is,
// the topic's next reads are refused at once and not started. So a stalled disk
// holds only the reads that were already waiting when the first was let go, each
// started by a request that held a slot then, never more than limits.concurrent,
// and none for the requests that come after.
func figures[T any](c *call, read func(t *topic, log topicLog) (T, error)) (T, error) {
	var zero T
	t := c.s.topic(c.topic)
	if t == nil {
		return zero, errUnknownTopic
	}
	if t.stuck.Load() > 0 {
		return zero, t.stalled()
	}
	type result struct {
		v   T
		err error
	}
	out := make(chan result, 1)
	var state atomic.Int32
	go func() {
		var r result
		t.mu.Lock()
		log := t.log
		t.mu.Unlock()
		if log == nil {
			r.err = errReopening
		} else {
			r.v, r.err = read(t, log)
		}
		out <- r
		if !state.CompareAndSwap(readWaited, readReturned) {
			t.stuck.Add(-1) // the route counted it when it let it go
		}
	}()
	timer := time.NewTimer(statWait)
	defer timer.Stop()
	select {
	case r := <-out:
		return r.v, r.err
	case <-c.r.Context().Done():
	case <-timer.C:
	}
	// Counted before it is let go, so that the read, which uncounts it once it
	// sees it let go, never takes the count below zero.
	t.stuck.Add(1)
	if !state.CompareAndSwap(readWaited, readAbandoned) {
		t.stuck.Add(-1) // it ended in the same instant: its result is there
		r := <-out
		return r.v, r.err
	}
	if err := c.r.Context().Err(); err != nil {
		gone := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the client went away")
		gone.cause, gone.gone = err, true
		return zero, gone
	}
	return zero, t.stalled()
}

// stalled is the refusal of a read of the topic's figures that could not be had in
// statWait, or that comes while one that could not still waits.
func (t *topic) stalled() *refusal {
	ref := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the topic's log did not answer in time")
	ref.retry, ref.bound, ref.topic = retryBusy, boundLockedFigures, t.name
	return ref
}
