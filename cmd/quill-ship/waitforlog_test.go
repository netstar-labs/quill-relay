package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// syncBuffer is a stderr that the test reads while run still writes it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// withEdgeLogWait sets how long run waits for the edge log, for one test.
func withEdgeLogWait(t *testing.T, d time.Duration) {
	t.Helper()
	old := edgeLogWait
	edgeLogWait = d
	t.Cleanup(func() { edgeLogWait = old })
}

// startRun runs "quill-ship run" on dir in the background, against a relay that is not
// there (the shipper opens its log first), and returns its exit status when it ends.
func startRun(t *testing.T, ctx context.Context, dir string, stderr *syncBuffer) <-chan int {
	t.Helper()
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{"run", "-dir", dir, "-identity", identity, "-topic", "events"}, nil, stderr)
	}()
	return done
}

func waitingLines(stderr *syncBuffer) int {
	return strings.Count(stderr.String(), "waiting for the edge log")
}

// A log that appears after a delay shorter than the bound: run waits, says so once, and
// then opens it and ships (it has taken its consumer in the log, then stops with ctx).
func TestRunWaitsForAnEdgeLogThatAppears(t *testing.T) {
	withEdgeLogWait(t, 10*time.Second)
	dir := filepath.Join(t.TempDir(), "edge")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr syncBuffer
	done := startRun(t, ctx, dir, &stderr)
	time.Sleep(600 * time.Millisecond) // more than two looks
	select {
	case code := <-done:
		t.Fatalf("run ended with status %d before the log existed; stderr %q", code, stderr.String())
	default:
	}
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.Append([]byte("x"))
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "consumers", "relay")); err == nil {
			break
		}
		select {
		case code := <-done:
			t.Fatalf("run ended with status %d, the log is there and its consumer is not; stderr %q", code, stderr.String())
		case <-time.After(20 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			t.Fatalf("run did not take its consumer in the log that appeared; stderr %q", stderr.String())
		}
	}
	cancel()
	select {
	case code := <-done:
		if code != exitOK {
			t.Errorf("run, interrupted: exit %d, stderr %q", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not stop with its context")
	}
	if n := waitingLines(&stderr); n != 1 {
		t.Errorf("%d lines say it waits for the edge log, want 1; stderr %q", n, stderr.String())
	}
}

// A log that never appears: today's error, after the bound, with one Warn.
func TestRunGivesUpOnAnEdgeLogThatNeverAppears(t *testing.T) {
	const bound = 400 * time.Millisecond
	withEdgeLogWait(t, bound)
	var stderr syncBuffer
	start := time.Now()
	done := startRun(t, bounded(t), filepath.Join(t.TempDir(), "edge"), &stderr)
	select {
	case code := <-done:
		if code != exitError {
			t.Errorf("exit %d, want %d", code, exitError)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not give up")
	}
	if took := time.Since(start); took < bound {
		t.Errorf("run gave up after %v, before the bound %v", took, bound)
	}
	out := stderr.String()
	if !strings.Contains(out, "run failed") || !strings.Contains(out, "has no quill.format") {
		t.Errorf("stderr %q: want today's error, run failed and 'has no quill.format'", out)
	}
	if n := waitingLines(&stderr); n != 1 {
		t.Errorf("%d lines say it waits for the edge log, want 1; stderr %q", n, out)
	}
}

// ctx ended during the wait: run returns at once, and cleanly, as it does when
// interrupted while it ships.
func TestRunStopsWaitingForTheEdgeLogWhenInterrupted(t *testing.T) {
	withEdgeLogWait(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr syncBuffer
	done := startRun(t, ctx, filepath.Join(t.TempDir(), "edge"), &stderr)
	time.Sleep(300 * time.Millisecond)
	start := time.Now()
	cancel()
	select {
	case code := <-done:
		if code != exitOK {
			t.Errorf("exit %d, want %d; stderr %q", code, exitOK, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not stop waiting when its context ended")
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("run took %v to return after its context ended", took)
	}
	if n := waitingLines(&stderr); n != 1 {
		t.Errorf("%d lines say it waits for the edge log, want 1; stderr %q", n, stderr.String())
	}
}
