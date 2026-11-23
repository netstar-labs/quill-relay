package main

import (
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// stuckable is a standard error that can stop draining, as a pipe does when
// the process reading it stalls: once stuck, a write waits until it is freed.
type stuckable struct {
	out   io.Writer
	mu    sync.Mutex
	stuck chan struct{} // not nil while stuck; closed to free the writers
}

func (w *stuckable) Write(p []byte) (int, error) {
	w.mu.Lock()
	gate := w.stuck
	w.mu.Unlock()
	if gate != nil {
		<-gate
	}
	return w.out.Write(p)
}

// stick stops the output draining. The returned function frees it, and is safe
// to call more than once.
func (w *stuckable) stick() (free func()) {
	gate := make(chan struct{})
	w.mu.Lock()
	w.stuck = gate
	w.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { close(gate) }) }
}

// startStuckable starts a daemon whose standard error can be stuck, and a
// client of it that is allowed to append to events.
func startStuckable(t *testing.T) (*daemon, *stuckable, *client.Client) {
	t.Helper()
	s := newSite(t)
	log := &keystest.Buffer{}
	w := &stuckable{out: log}
	d := s.startOn(w, log)
	d.wait("serving")
	c, _ := s.client(d, "edge")
	if _, err := appendTo(c, "events", 1, 1); err != nil {
		t.Fatal(err)
	}
	return d, w, c
}

// With the relay's standard error stuck, a refusal is still answered: the
// answer does not wait for the line that records it.
func TestARefusalIsAnsweredWhileTheLogOutputIsStuck(t *testing.T) {
	d, w, c := startStuckable(t)
	free := w.stick()
	t.Cleanup(free)
	start := time.Now()
	// A topic the relay does not have: the first refusal of its kind, so the one the budget logs.
	_, err := appendTo(c, "audit", 1, 1)
	var status *client.StatusError
	if !errors.As(err, &status) || time.Since(start) > 2*time.Second {
		t.Fatalf("the refusal was answered with %v after %v; want a status within 2s", err, time.Since(start))
	}
	free()
	d.wait("request refused") // and the line is written when the output drains
}

// With the relay's standard error stuck, a stop still stops the relay: it
// waits no longer than the bound on flushing the log.
func TestAStopEndsTheRelayWhileTheLogOutputIsStuck(t *testing.T) {
	d, w, _ := startStuckable(t)
	free := w.stick()
	t.Cleanup(free)
	d.stop()
	select {
	case code := <-d.exit:
		if code != exitOK {
			t.Fatalf("exit %d", code)
		}
	case <-time.After(flushLogWait + 3*time.Second):
		t.Fatal("the relay was still running 5s after a stop, with its log output stuck")
	}
	free()
}
