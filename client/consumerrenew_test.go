package client

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// blackhole is a TCP proxy in front of a server that can, on demand, stop
// forwarding on the connections it holds while still forwarding new ones: what a
// NAT that loses its mapping does. Bytes sent into a dead connection are read and
// dropped; nothing is answered and nothing is reset.
type blackhole struct {
	ln   net.Listener
	to   string
	mu   sync.Mutex
	gen  int // connections made before the last kill() are dead
	conn []net.Conn
}

func newBlackhole(t testing.TB, to string) *blackhole {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b := &blackhole{ln: ln, to: to}
	t.Cleanup(func() {
		ln.Close()
		b.mu.Lock()
		defer b.mu.Unlock()
		for _, c := range b.conn {
			c.Close()
		}
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go b.serve(c)
		}
	}()
	return b
}

func (b *blackhole) addr() string { return b.ln.Addr().String() }

// kill makes every connection held now silently dead.
func (b *blackhole) kill() {
	b.mu.Lock()
	b.gen++
	b.mu.Unlock()
}

func (b *blackhole) serve(c net.Conn) {
	up, err := net.Dial("tcp", b.to)
	if err != nil {
		c.Close()
		return
	}
	b.mu.Lock()
	gen := b.gen
	b.conn = append(b.conn, c, up)
	b.mu.Unlock()
	isDead := func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.gen != gen
	}
	pipe := func(dst, src net.Conn) {
		buf := make([]byte, 32<<10)
		for {
			n, err := src.Read(buf)
			if n > 0 && !isDead() {
				dst.Write(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}
	go pipe(up, c)
	pipe(c, up)
	c.Close()
	up.Close()
}

// leaseRelay answers every lease request with a lease of ttl, or with a status,
// and counts them.
type leaseRelay struct {
	mu   sync.Mutex
	n    int
	code int // 0: 200; else the status, with an error body
	ttl  time.Duration
}

func (l *leaseRelay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	l.mu.Lock()
	l.n++
	code := l.code
	l.mu.Unlock()
	if code != 0 {
		w.WriteHeader(code)
		fmt.Fprint(w, `{"error":{"code":"internal","message":"unavailable"}}`)
		return
	}
	fmt.Fprintf(w, `{"token":"t","ttl_ms":%d,"offset":1,"lag":0,"protected":false}`, l.ttl.Milliseconds())
}

func (l *leaseRelay) requests() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}

// A renewal on a connection that went silently dead is cut at a third of the
// lease, not at RequestTimeout, and the next one goes on a new connection, so the
// relay hears from the Consumer again inside the lease. Bounded by RequestTimeout
// (as long as the lease), the one request ran past the lease's end and no other was
// made. The failure is said through the Logger.
//
// The lease is long enough for the second request, which is made at two thirds of
// it, to have a third of it to dial a new connection in: seconds, so a test run on a
// loaded machine does not lose the race the lease is not meant to be.
func TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease(t *testing.T) {
	const ttl = 9 * time.Second
	rel := &leaseRelay{ttl: ttl}
	ts := serveTLS(t, rel)
	bh := newBlackhole(t, strings.TrimPrefix(ts.URL, "https://"))
	h := &logged{}
	c := dial(t, ts, func(o *Options) {
		o.Endpoint = "https://" + bh.addr()
		o.RequestTimeout = ttl // the default ratio: a request is bounded by the lease's length
		o.Logger = slog.New(h)
	})
	cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	took := time.Now()
	bh.kill()
	for end := took.Add(ttl); rel.requests() < 2 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if n := rel.requests(); n < 2 {
		t.Fatalf("the relay had %d lease requests by the end of the lease (%v after the take): the Consumer's renewals went into a dead connection and none went elsewhere", n, time.Since(took))
	}
	// And the Consumer's next call reaches the relay.
	if _, err := cons.Lag(); err != nil {
		t.Fatalf("Lag after the dead connection: %v", err)
	}
	var warned []slog.Record
	for _, r := range h.all() {
		if r.Level == slog.LevelWarn {
			warned = append(warned, r)
		}
	}
	if len(warned) != 1 {
		t.Fatalf("%d warnings logged for a renewal that timed out, want 1: %v", len(warned), h.all())
	}
}

// A renewal that fails with anything but lease_lost is said through the Logger, once
// a minute, with the count of those held back; the loop goes on.
func TestAFailedRenewalIsLoggedOnceAMinute(t *testing.T) {
	rel := &leaseRelay{ttl: 300 * time.Millisecond} // renewed every minRenew
	ts := serveTLS(t, rel)
	h := &logged{}
	c := dial(t, ts, func(o *Options) { o.Logger = slog.New(h) })
	cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rel.mu.Lock()
	rel.code = http.StatusInternalServerError
	rel.mu.Unlock()
	time.Sleep(700 * time.Millisecond)
	if n := rel.requests(); n < 5 {
		t.Fatalf("%d lease requests in 700 ms: the loop stopped", n)
	}
	recs := h.all()
	if len(recs) != 1 || recs[0].Level != slog.LevelWarn {
		t.Fatalf("logged %d records, want one at Warn: %v", len(recs), recs)
	}
	attrs := map[string]any{}
	recs[0].Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value.Any(); return true })
	if attrs["topic"] != testTopic || attrs["consumer"] != "billing" || attrs["err"] == nil || attrs["held_back"] != uint64(0) {
		t.Fatalf("attributes %v", attrs)
	}
	cons.Close()
	if n := len(h.all()); n != 1 {
		t.Fatalf("Close logged: %d records", n)
	}
}

// slowRelay is a relay that is slow: the first lease request (the take) is
// answered at once, a renewal waits for 250 ms, a commit and a read for 400 ms. A
// wait ends early if the client gives up. It counts the renewals the client gave
// up on.
type slowRelay struct {
	leases    atomic.Int64
	abandoned atomic.Int64 // renewals the client gave up on
}

func (s *slowRelay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	wait := func(d time.Duration) bool {
		select {
		case <-time.After(d):
			return true
		case <-r.Context().Done():
			return false
		}
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/lease"):
		if s.leases.Add(1) > 1 && !wait(250*time.Millisecond) {
			s.abandoned.Add(1)
			return
		}
		fmt.Fprint(w, `{"token":"t","ttl_ms":300,"offset":1,"lag":0,"protected":false}`)
	case strings.HasSuffix(r.URL.Path, "/offset"):
		if wait(400 * time.Millisecond) {
			fmt.Fprint(w, `{"offset":5}`)
		}
	case strings.HasSuffix(r.URL.Path, "/records"):
		if wait(400 * time.Millisecond) {
			w.Write(wire.AppendFramesHeader(nil, 0))
		}
	default:
		fmt.Fprint(w, `{}`)
	}
}

// A renewal that times out closes the connection it used, and that connection
// carries nothing else: a Read and a Commit of the same Consumer, in flight on
// the same Client while a renewal is cut short, are answered. Over HTTP/2 every
// request of a Client went on one connection, so the Close ended them with "use
// of closed network connection" (L2-75).
func TestATimedOutRenewalDoesNotFailARequestInFlightOnTheSameClient(t *testing.T) {
	rel := &slowRelay{}
	ts := serveTLS(t, rel)
	c := dial(t, ts, nil)
	cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cons.Close() })
	var wg sync.WaitGroup
	var readErr, commitErr error
	wg.Go(func() { _, readErr = cons.Read(10) })
	wg.Go(func() { commitErr = cons.Commit(5) })
	wg.Wait()
	if rel.abandoned.Load() == 0 {
		t.Fatal("no renewal timed out while the request was in flight: the test did not make the case it is for")
	}
	if readErr != nil {
		t.Errorf("Read, in flight while a renewal timed out: %v", readErr)
	}
	if commitErr != nil {
		t.Errorf("Commit, in flight while a renewal timed out: %v", commitErr)
	}
}

// The connection of the renewals is the Client's own, and Close closes it with
// the other: when Close has returned, the relay has no connection of the Client
// left open, however many the Client made.
func TestClientCloseClosesTheConnectionOfTheRenewalsToo(t *testing.T) {
	rel := &slowRelay{}
	var open, made atomic.Int64
	ts := httptest.NewUnstartedServer(rel)
	ts.EnableHTTP2 = true
	ts.TLS = testRelay.TLS()
	ts.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		switch s {
		case http.StateNew:
			open.Add(1)
			made.Add(1)
		case http.StateClosed, http.StateHijacked:
			open.Add(-1)
		}
	}
	ts.StartTLS()
	t.Cleanup(ts.Close)
	c := dial(t, ts, nil)
	cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Topics(); err != nil { // a request of the other kind
		t.Fatal(err)
	}
	waitFor(t, "a renewal to reach the relay", func() bool { return rel.leases.Load() > 1 })
	if n := made.Load(); n != 2 {
		t.Fatalf("%d connections made by a Client that took a consumer, asked for the topics and renewed, want 2: one for the requests, one for the leases", n)
	}
	cons.Close()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the relay to see every connection of the Client closed", func() bool { return open.Load() == 0 })
}
