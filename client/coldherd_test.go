package client

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// countListener counts the connections it accepts.
type countListener struct {
	net.Listener
	n atomic.Int64
}

func (l *countListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		l.n.Add(1)
	}
	return c, err
}

// Requests that begin together on a Client with no connection yet share the one
// connection that the first of them makes. Each of them used to dial, so K
// goroutines that started or reconnected together made K full handshakes (the
// relay does not resume sessions) and, from one address, could reach the relay's
// bound on connections per address.
func TestRequestsThatBeginTogetherShareOneConnection(t *testing.T) {
	const herd = 32
	var arrived atomic.Int64
	allHere := make(chan struct{})
	ln := &countListener{}
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Every request is held until all of them have arrived, so that the
		// connections they make are open together, as they are in a real herd.
		if arrived.Add(1) == herd {
			close(allHere)
		}
		select {
		case <-allHere:
		case <-time.After(10 * time.Second):
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"topics":["` + testTopic + `"]}`))
	}))
	ln.Listener = ts.Listener
	ts.Listener = ln
	ts.EnableHTTP2 = true
	ts.TLS = testRelay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	c := dial(t, ts, nil)

	var wg sync.WaitGroup
	errs := make([]error, herd)
	for i := range herd {
		wg.Go(func() { _, errs[i] = c.Topics() })
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("request %d: %v", i, err)
		}
	}
	if got := ln.n.Load(); got != 1 {
		t.Fatalf("%d requests that began together made %d connections, want 1", herd, got)
	}
}

// The others wait for the first request's connection and not for its answer: a
// request that is still in the relay's hands, a long poll, holds nobody. Over
// HTTP/1.1, which cannot share a connection, they dial for themselves.
func TestAWaitingRequestDoesNotHoldTheOnesThatBeginAfterIt(t *testing.T) {
	for _, h2 := range []bool{true, false} {
		t.Run(map[bool]string{true: "HTTP2", false: "HTTP1"}[h2], func(t *testing.T) {
			var n atomic.Int64
			started, release := make(chan struct{}), make(chan struct{})
			ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if n.Add(1) == 1 {
					close(started)
					select {
					case <-release:
					case <-time.After(10 * time.Second):
					}
				}
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"topics":["` + testTopic + `"]}`))
			}))
			ts.EnableHTTP2 = h2
			ts.TLS = testRelay.TLS()
			ts.StartTLS()
			t.Cleanup(ts.Close)
			c := dial(t, ts, nil)

			first := make(chan error, 1)
			go func() { _, err := c.Topics(); first <- err }()
			<-started
			second := make(chan error, 1)
			go func() { _, err := c.Topics(); second <- err }()
			select {
			case err := <-second:
				if err != nil {
					t.Fatalf("second request: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("a request that began while another was waiting for an answer did not get its own")
			}
			close(release)
			if err := <-first; err != nil {
				t.Fatalf("first request: %v", err)
			}
		})
	}
}

// A relay that cannot be reached costs the requests that began together one
// attempt more than one request would have, and not one attempt after another:
// when the first fails to connect, the others try for themselves, all at once.
func TestRequestsThatBeginTogetherDoNotDialOneAfterAnother(t *testing.T) {
	const (
		herd = 8
		d    = 250 * time.Millisecond
	)
	ts := serveTLS(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	c := dial(t, ts, nil)
	dials := blackholed(t, c, d)

	start := time.Now()
	var wg sync.WaitGroup
	errs := make([]error, herd)
	for i := range herd {
		wg.Go(func() { _, errs[i] = c.Topics() })
	}
	wg.Wait()
	took := time.Since(start)
	for i, err := range errs {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("request %d: %v, want the dial's timeout", i, err)
		}
	}
	if took > 4*d {
		t.Fatalf("%d requests that began together took %v to fail at %v a dial: they dialled one after another", herd, took, d)
	}
	if got := dials.Load(); got != herd {
		t.Fatalf("%d dials for %d requests", got, herd)
	}
}

// A request that waits for the first one's connection stops waiting when its own
// context ends.
func TestAWaitingRequestEndsWithItsContext(t *testing.T) {
	ts := serveTLS(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	c := dial(t, ts, nil)
	blackholed(t, c, 2*time.Second)
	go c.Topics() // the first request: it holds the gate until its dial fails
	waitFor(t, "the first request to hold the gate", func() bool {
		c.conn.mu.Lock()
		defer c.conn.mu.Unlock()
		return c.conn.busy != nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/topics", nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := c.do(req, maxResponse); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("do = %v, want the context's deadline", err)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("a request with a 50ms deadline waited %v", took)
	}
}
