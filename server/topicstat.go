package server

import (
	"context"
	"sync"
	"time"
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
