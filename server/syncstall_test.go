package server

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// diskStall is a log whose flush stalls as quill's does: the first Sync takes the
// log's lock and keeps it until release, every Sync waits for release, and so do
// AppendBatch, Stat and OffsetForTime, which need the lock. Nothing else about the
// log changes.
type diskStall struct {
	topicLog
	lock    sync.Mutex // quill's lock, held through the fsync
	start   sync.Once
	stalled chan struct{} // closed when the first Sync holds the lock
	gate    chan struct{} // closed to let the flush finish
	done    sync.Once
}

func newDiskStall(l topicLog) *diskStall {
	return &diskStall{topicLog: l, stalled: make(chan struct{}), gate: make(chan struct{})}
}

func (l *diskStall) Sync(ctx context.Context, seq uint64) error {
	l.start.Do(func() {
		l.lock.Lock()
		close(l.stalled)
	})
	select {
	case <-l.gate:
	case <-ctx.Done():
		return ctx.Err()
	}
	return l.topicLog.Sync(ctx, seq)
}

func (l *diskStall) AppendBatch(p [][]byte) (uint64, error) {
	l.lock.Lock()
	defer l.lock.Unlock()
	return l.topicLog.AppendBatch(p)
}

func (l *diskStall) Stat() (quill.Stats, error) {
	l.lock.Lock()
	defer l.lock.Unlock()
	return l.topicLog.Stat()
}

// OffsetForTime reads through a view of the log, which needs the lock, as quill's does.
func (l *diskStall) OffsetForTime(at time.Time) (uint64, error) {
	l.lock.Lock()
	defer l.lock.Unlock()
	return l.topicLog.OffsetForTime(at)
}

// release ends the stall. It is safe to call twice.
func (l *diskStall) release() {
	l.done.Do(func() {
		close(l.gate)
		select {
		case <-l.stalled:
			l.lock.Unlock()
		default: // no Sync came: nothing holds the lock
		}
	})
}

// stalledPair is a relay with a topic "slow" whose disk stalls and a topic "fine",
// one principal at its limit of requests on "slow".
type stalledPair struct {
	s      *Server
	ts     *httptest.Server
	disk   *diskStall
	logged *keystest.Buffer
	n      int // the principal's requests held on "slow"
	answer chan answer
	end    sync.Once
	ended  []answer
}

// finish ends the stall and waits for the answers of the held requests, which the test
// server's Close would otherwise cut off.
func (p *stalledPair) finish() []answer {
	p.end.Do(func() {
		p.disk.release()
		for range p.n {
			p.ended = append(p.ended, <-p.answer)
		}
	})
	return p.ended
}

func stallTheSlowTopic(t *testing.T) *stalledPair {
	t.Helper()
	p := &stalledPair{logged: &keystest.Buffer{}, answer: make(chan answer, 16)}
	cfg := testConfig(t)
	cfg.Topics = []Topic{{Name: "slow", Log: quill.Config{Retention: -1}}, {Name: "fine", Log: quill.Config{Retention: -1}}}
	cfg.Logger = slog.New(slog.NewTextHandler(p.logged, nil))
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil || filepath.Base(c.Dir) != "slow" {
			return l, err
		}
		p.disk = newDiskStall(l)
		return p.disk, nil
	}
	p.s = start(t, cfg)
	p.ts = serveHandler(t, p.s)
	p.n = DefaultPerPrincipal
	// The stalled requests are let go and answered before the test server and the relay close.
	t.Cleanup(func() { p.finish() })
	for i := range p.n {
		go func() {
			p.answer <- do(t, p.ts, "POST", appendPath("slow"), "shipper", strings.NewReader(string(encoded(sid(byte(i)), 1, 1))))
		}()
	}
	waitFor(t, "every request of the principal to be inside the slow topic", func() bool {
		return p.s.topic("slow").inflight.Load() == int32(p.n)
	})
	<-p.disk.stalled
	return p
}

// A slow disk on one topic shows as 429 principal_busy on the same principal's other
// topic, and the refusal line names the topic that was refused (A5-26).
func TestAStalledFlushOnOneTopicRefusesTheSamePrincipalOnAnotherAndTheLineNamesTheTopic(t *testing.T) {
	p := stallTheSlowTopic(t)
	a := doWithin(t, p.ts, 5*time.Second, "POST", appendPath("fine"), "shipper", strings.NewReader(string(encoded(sid(99), 1, 1))))
	if a.status != 429 || a.err.Code != wire.CodePrincipalBusy {
		t.Fatalf("a request for the healthy topic: %d %s, want 429 principal_busy", a.status, a.err.Code)
	}
	var line string
	for _, l := range strings.Split(p.logged.String(), "\n") {
		if strings.Contains(l, "request refused") {
			line = l
		}
	}
	for _, w := range []string{"principal=shipper", "kind=principal_busy", "status=429", "bound=limits.per_principal", " topic=fine"} {
		if !strings.Contains(line, w) {
			t.Errorf("the refusal line has no %q:\n%s", w, p.logged.String())
		}
	}
	if strings.Contains(line, "consumer=") {
		t.Errorf("a refusal at the slot names a consumer:\n%s", line)
	}
}

// A name the request chose is never on the refusal line: only a topic the relay serves is. Each
// name gets a relay of its own, so that its refusal is the first of its minute and its line is
// written, and the line is asserted to have no topic (A5-26).
func TestARefusalAtTheSlotNamesNoTopicTheRelayDoesNotServe(t *testing.T) {
	for _, tc := range []struct{ what, name string }{
		{"a line feed", "a\nb"},
		{"an escape sequence", "\x1b[31mred"},
		{"a space", "no such"},
		{"3000 characters", strings.Repeat("x", 3000)},
		{"a name nobody declared", "unknown"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			p := stallTheSlowTopic(t)
			a := doWithin(t, p.ts, 5*time.Second, "POST", "/v1/topics/"+url.PathEscape(tc.name)+"/append", "shipper", strings.NewReader(""))
			if a.status != 429 || a.err.Code != wire.CodePrincipalBusy {
				t.Fatalf("a request for %s: %d %s, want 429 principal_busy", tc.what, a.status, a.err.Code)
			}
			var line string
			for _, l := range strings.Split(p.logged.String(), "\n") {
				if strings.Contains(l, "request refused") {
					line = l
				}
			}
			if !strings.Contains(line, "kind=principal_busy") {
				t.Fatalf("no refusal line for %s:\n%s", tc.what, p.logged.String())
			}
			if strings.Contains(line, "topic=") || strings.Contains(p.logged.String(), tc.name[:min(len(tc.name), 5)]) {
				t.Errorf("the line for %s has a topic the relay does not serve:\n%s", tc.what, p.logged.String())
			}
		})
	}
}

// Stat answers while the fsync is stalled, with what needs no lock and without what
// does, and says so; once the flush ends it carries everything (A5-26).
func TestStatDoesNotWaitForAStalledFlush(t *testing.T) {
	p := stallTheSlowTopic(t)
	// The flush stays stalled until the test lets it go, which is far longer than Stat may take.
	got := make(chan Stat, 1)
	go func() { got <- p.s.Stat() }()
	var st Stat
	select {
	case st = <-got:
	case <-time.After(time.Second):
		t.Fatalf("Stat did not answer in a second with the flush stalled")
	}
	slow, fine := st.Topics["slow"], st.Topics["fine"]
	if !slow.LogUnread {
		t.Errorf("the stalled topic's locked figures were not read, and LogUnread is false: %+v", slow)
	}
	if slow.InFlight != p.n {
		t.Errorf("InFlight %d, want %d", slow.InFlight, p.n)
	}
	waitFor(t, "the stall to be seen in SyncWait", func() bool { return p.s.Stat().Topics["slow"].SyncWait > 20*time.Millisecond })
	if fine.LogUnread || fine.InFlight != 0 || fine.Reopening {
		t.Errorf("the healthy topic: %+v", fine)
	}
	// A call of Stat that comes while the first read still waits shares it: one goroutine, not one for each call.
	pr := &p.s.topic("slow").probe
	pr.mu.Lock()
	first := pr.cur
	pr.mu.Unlock()
	p.s.Stat()
	pr.mu.Lock()
	second := pr.cur
	pr.mu.Unlock()
	if first == nil || first != second {
		t.Errorf("the read of the stalled topic was not shared: %p then %p", first, second)
	}

	for _, a := range p.finish() {
		if a.status != 200 {
			t.Fatalf("a held request was answered %d", a.status)
		}
	}
	waitFor(t, "the locked figures to be read again", func() bool { return !p.s.Stat().Topics["slow"].LogUnread })
	after := p.s.Stat().Topics["slow"]
	if after.InFlight != 0 {
		t.Errorf("InFlight %d after every request ended", after.InFlight)
	}
	c := &p.s.topic("slow").syncs
	c.mu.Lock()
	waiting := c.n
	c.mu.Unlock()
	if waiting != 0 {
		t.Errorf("%d requests still counted as waiting for Sync after they all ended", waiting)
	}
	if after.SyncWait <= 0 {
		t.Errorf("SyncWait %v after a Sync that waited for the stall", after.SyncWait)
	}
	if after.Log.Head == 0 {
		t.Errorf("the log's head is not read after the flush: %+v", after.Log)
	}
}

// The count of appends in flight ends with the append, whatever it ended in.
func TestInFlightEndsWithTheAppendWhateverItEndedIn(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.open = f.open
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	f.arm(syncError)
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 2, 1)); err == nil {
		t.Fatalf("the append after a failing Sync succeeded")
	}
	if n := s.topic(testTopic).inflight.Load(); n != 0 {
		t.Fatalf("%d appends in flight after the last ended in an error", n)
	}
	if st := s.Stat().Topics[testTopic]; st.InFlight != 0 {
		t.Fatalf("InFlight %d", st.InFlight)
	}
}

// nopSync is a log whose Sync does nothing, so a benchmark sees only what is around it.
type nopSync struct{ topicLog }

func (nopSync) Sync(context.Context, uint64) error { return nil }

// What the counters cost an append (A5-26): timedSync and the in-flight count, against the bare call.
func BenchmarkTheCountersAroundSync(b *testing.B) {
	tp := &topic{}
	var log topicLog = nopSync{}
	ctx := context.Background()
	b.Run("bare", func(b *testing.B) {
		for b.Loop() {
			log.Sync(ctx, 1)
		}
	})
	b.Run("counted", func(b *testing.B) {
		for b.Loop() {
			tp.inflight.Add(1)
			tp.timedSync(ctx, log, 1)
			tp.inflight.Add(-1)
		}
	})
	b.Run("counted-parallel", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				tp.inflight.Add(1)
				tp.timedSync(ctx, log, 1)
				tp.inflight.Add(-1)
			}
		})
	})
}
