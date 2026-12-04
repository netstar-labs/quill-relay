package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// commitGates holds a consumer's Commit where the test says, and records any use of a consumer's handle
// after it was closed, or a close while it was in use. Every log a topic opens through it shares them.
type commitGates struct {
	mu      sync.Mutex
	gates   map[string]chan struct{} // a Commit of this consumer sends its name on entered and waits for the channel to close
	entered chan string
	wrong   []string
}

func newCommitGates() *commitGates {
	return &commitGates{gates: map[string]chan struct{}{}, entered: make(chan string, 16)}
}

func (g *commitGates) hold(name string) chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	ch := make(chan struct{})
	g.gates[name] = ch
	return ch
}

func (g *commitGates) gate(name string) chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.gates[name]
}

func (g *commitGates) wrongf(format string, args ...any) {
	g.mu.Lock()
	g.wrong = append(g.wrong, fmt.Sprintf(format, args...))
	g.mu.Unlock()
}

func (g *commitGates) wrongs() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.wrong...)
}

func (g *commitGates) open(cfg quill.Config) (topicLog, error) {
	l, err := openQuill(cfg)
	if err != nil {
		return nil, err
	}
	return &gatedLog{topicLog: l, g: g}, nil
}

type gatedLog struct {
	topicLog
	g *commitGates
}

func (l *gatedLog) Consumer(name string, opts quill.ConsumerOptions) (topicConsumer, error) {
	c, err := l.topicLog.Consumer(name, opts)
	if err != nil {
		return nil, err
	}
	return &gatedConsumer{topicConsumer: c, name: name, g: l.g}, nil
}

type gatedConsumer struct {
	topicConsumer
	name   string
	g      *commitGates
	inUse  atomic.Int32
	closed atomic.Bool
}

func (c *gatedConsumer) enter(what string) func() {
	if c.closed.Load() {
		c.g.wrongf("%s of %s after its handle was closed", what, c.name)
	}
	c.inUse.Add(1)
	return func() { c.inUse.Add(-1) }
}

func (c *gatedConsumer) Commit(next uint64) error {
	defer c.enter("a commit")()
	if gate := c.g.gate(c.name); gate != nil {
		c.g.entered <- c.name
		<-gate
	}
	return c.topicConsumer.Commit(next)
}

func (c *gatedConsumer) Lag() (uint64, error) {
	defer c.enter("a lag")()
	return c.topicConsumer.Lag()
}

func (c *gatedConsumer) Close() error {
	if c.inUse.Load() != 0 {
		c.g.wrongf("%s was closed while its handle was in use", c.name)
	}
	c.closed.Store(true)
	return c.topicConsumer.Close()
}

// reply is one request's answer, made from a goroutine that is not the test's.
type reply struct {
	status int
	body   []byte
	err    error
}

func callAsync(ts *httptest.Server, method, path, principal, lease string, body any) <-chan reply {
	out := make(chan reply, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, method, ts.URL+path, bytes.NewReader(wire.EncodeControl(body)))
		if err != nil {
			out <- reply{err: err}
			return
		}
		req.Header.Set("Test-Principal", principal)
		req.Header.Set(wire.LeaseHeader, lease)
		resp, err := ts.Client().Do(req)
		if err != nil {
			out <- reply{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		out <- reply{status: resp.StatusCode, body: b, err: err}
	}()
	return out
}

// W5-T4: the commits of different leases on one topic do not wait for each other. A commit waits for the disk
// (quill writes the offset file and fsyncs it), and one consumer's slow commit held every other consumer of the
// topic behind it while the topic's lease lock covered the commit.
func TestACommitDoesNotWaitForAnotherLeasesCommit(t *testing.T) {
	g := newCommitGates()
	cfg := testConfig(t)
	cfg.open = g.open
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 20)
	a := takeLease(t, ts, "alice", "a", wire.LeaseRequest{})
	b := takeLease(t, ts, "alice", "b", wire.LeaseRequest{})

	release := g.hold("a")
	slow := callAsync(ts, "PUT", offsetPath("a"), "alice", a.Token, wire.CommitRequest{Next: u64(5)})
	select {
	case <-g.entered:
	case <-time.After(callTimeout):
		t.Fatal("a's commit never reached the consumer")
	}
	// A renewal of a's lease, as its client makes in the background, waits for a's handle too, and must not
	// hold the topic's lease table while it does.
	renewal := callAsync(ts, "POST", leasePath("a"), "alice", a.Token, wire.LeaseRequest{})
	time.Sleep(50 * time.Millisecond) // time for the renewal to reach a's handle
	fast := callAsync(ts, "PUT", offsetPath("b"), "alice", b.Token, wire.CommitRequest{Next: u64(7)})
	var got reply
	select {
	case got = <-fast:
	case <-time.After(10 * time.Second): // the commit itself takes milliseconds; the bound is for a stalled machine
		close(release)
		<-slow
		<-renewal
		<-fast
		t.Fatal("b's commit waited for a's: the commits of different leases are serialized")
	}
	if got.err != nil || got.status != 200 {
		t.Fatalf("b's commit while a's was held: %d %s %v", got.status, got.body, got.err)
	}
	close(release)
	if got := <-slow; got.err != nil || got.status != 200 {
		t.Fatalf("a's commit after it was let go: %d %s %v", got.status, got.body, got.err)
	}
	if got := <-renewal; got.err != nil || got.status != 200 {
		t.Fatalf("a's renewal: %d %s %v", got.status, got.body, got.err)
	}
	if w := g.wrongs(); len(w) > 0 {
		t.Fatal(w)
	}
}

// A lease whose time comes while a commit under it waits for the disk is ended after the commit, not under it:
// its handle is not closed while the commit uses it. Then a commit under its token is lease_lost.
func TestALeaseThatExpiresDuringACommitClosesItsHandleAfterIt(t *testing.T) {
	clock := newFakeClock()
	g := newCommitGates()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.open = g.open
	cfg.Limits = Limits{Lease: time.Hour} // the real timer never fires: the test ends the lease itself
	s := start(t, cfg)
	ts := serveHandler(t, s)
	tp := s.topic(testTopic)
	mustAppend(t, s, "edge", sid(1), 1, 20)

	l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	tp.lmu.Lock()
	held := tp.leases["billing"]
	tp.lmu.Unlock()
	release := g.hold("billing")
	commit := callAsync(ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(5)})
	<-g.entered
	clock.Advance(3601) // the lease's time comes while its commit waits for the disk
	ended := make(chan struct{})
	go func() {
		tp.expire("billing", held)
		close(ended)
	}()
	time.Sleep(50 * time.Millisecond) // time for the expiry to reach the handle; it must wait there
	close(release)
	if got := <-commit; got.err != nil || got.status != 200 {
		t.Fatalf("the commit the expiry came during: %d %s %v", got.status, got.body, got.err)
	}
	<-ended
	tp.lmu.Lock()
	left := tp.leases["billing"]
	tp.lmu.Unlock()
	if left != nil || s.liveLeases.Load() != 0 {
		t.Fatalf("after the expiry the table holds %+v and the relay counts %d leases", left, s.liveLeases.Load())
	}
	g.mu.Lock()
	delete(g.gates, "billing")
	g.mu.Unlock()
	refused(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(6)}, 409, wire.CodeLeaseLost)
	if w := g.wrongs(); len(w) > 0 {
		t.Fatal(w)
	}
}

// A commit or a renewal that found its lease in the table, and comes to its handle after the lease ended in
// between, is lease_lost and does not use the closed handle. The window is between heldLocked and the lease's
// own lock, too narrow to hit from a request, so the test ends the lease and then makes the second half.
func TestACommitThatComesToAnEndedLeaseIsLeaseLost(t *testing.T) {
	clock := newFakeClock()
	g := newCommitGates()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.open = g.open
	cfg.Limits = Limits{Lease: time.Hour}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	tp := s.topic(testTopic)
	mustAppend(t, s, "edge", sid(1), 1, 20)

	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	tp.lmu.Lock()
	held := tp.leases["billing"]
	tp.lmu.Unlock()
	clock.Advance(3601)
	tp.expire("billing", held)

	if _, err := held.commit(wire.CommitRequest{Next: u64(5)}); !errors.Is(err, errLeaseLost) {
		t.Errorf("a commit on an ended lease: %v, want lease_lost", err)
	}
	if _, err := tp.leaseResponse(held); !errors.Is(err, errLeaseLost) {
		t.Errorf("a renewal on an ended lease: %v, want lease_lost", err)
	}
	if w := g.wrongs(); len(w) > 0 {
		t.Fatal(w)
	}
}

// Commits, renewals and releases of one lease made at once, many times over: whichever order they meet the
// lease in, its handle is never used after it is closed, nor closed while in use. A commit is 200 or
// lease_lost; run under -race, this is also the check that use and ended are read under their lock.
func TestCommitsRenewalsAndAReleaseAtOnce(t *testing.T) {
	g := newCommitGates()
	cfg := testConfig(t)
	cfg.open = g.open
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 20)

	for i := range 30 {
		l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
		var calls []<-chan reply
		for j := range 3 { // seven requests at once: the principal may have eight in flight
			calls = append(calls, callAsync(ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(uint64(j) + 1)}))
			calls = append(calls, callAsync(ts, "POST", leasePath("billing"), "alice", l.Token, wire.LeaseRequest{}))
		}
		calls = append(calls, callAsync(ts, "POST", leasePath("billing"), "alice", l.Token, wire.LeaseRequest{Release: true}))
		for _, ch := range calls {
			got := <-ch
			if got.err != nil {
				t.Fatal(got.err)
			}
			if got.status == 409 {
				if e, _ := wire.DecodeError(got.body); e.Code == wire.CodeLeaseLost {
					continue
				}
			}
			if got.status != 200 {
				t.Fatalf("round %d: %d %s", i, got.status, got.body)
			}
		}
		if n := s.liveLeases.Load(); n != 0 {
			t.Fatalf("round %d: the relay counts %d leases after the release", i, n)
		}
	}
	if w := g.wrongs(); len(w) > 0 {
		t.Fatal(w)
	}
}
