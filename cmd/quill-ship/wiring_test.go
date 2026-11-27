package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
	"github.com/netstar-labs/quill-relay/ship"
)

// relayFor starts a relay with one topic, "events", and returns an identity file
// for it and a count of the append requests it has answered.
func relayFor(t *testing.T) (identity string, appends *atomic.Int64) {
	t.Helper()
	keys := keystest.NewRelay(t.TempDir())
	srv, err := server.New(server.Config{
		Root:          filepath.Join(t.TempDir(), "relay"),
		Topics:        []server.Topic{{Name: "events", Log: quill.Config{Retention: -1}}},
		Authenticator: principal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&keystest.Buffer{}, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	appends = new(atomic.Int64)
	h := srv.Handler()
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
		// Counted once the answer is written, so the count is of batches the relay took.
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/append") {
			appends.Add(1)
		}
	}))
	ts.EnableHTTP2 = true
	ts.TLS = keys.TLS()
	ts.StartTLS()
	t.Cleanup(func() { ts.Close(); srv.Close() })
	identity, _ = keys.Client(t.TempDir(), ts.URL)
	return identity, appends
}

// edgeLog writes n records of size bytes each to a new edge log and returns its directory.
func edgeLog(t *testing.T, n, size int) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "edge")
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	rec := bytes.Repeat([]byte("x"), size)
	for range n {
		if _, err := l.Append(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	return dir
}

// -consumer names the shipper's consumer in the edge log and -batch-bytes is the
// size after which one batch stops: both reach ship.Config. A -consumer that is
// dropped ships under the default name, and a -batch-bytes that is dropped ships
// everything in one request; neither is an error.
func TestConsumerAndBatchBytesReachTheShipper(t *testing.T) {
	const records, size = 20, 1000
	identity, appends := relayFor(t)
	dir := edgeLog(t, records, size)

	ctx, stop := context.WithCancel(bounded(t))
	defer stop()
	var stderr keystest.Buffer
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{"run", "-dir", dir, "-identity", identity, "-topic", "events", "-consumer", "edge-copy", "-batch-bytes", "4000"}, nil, &stderr)
	}()
	// 20 KB in batches that stop after 4000 bytes is at least 5 requests; with
	// the default batch size (1 MiB) it is one.
	keystest.WaitFor(t, "5 append requests", 30*time.Second, 20*time.Millisecond, func() bool { return appends.Load() >= 5 })
	stop()
	if got := <-done; got != exitOK {
		t.Fatalf("run: exit %d, stderr %q", got, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "consumers", "edge-copy")); err != nil {
		t.Errorf("run -consumer edge-copy: %v; want the consumer in the edge log under that name", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "consumers", ship.DefaultConsumer)); err == nil {
		t.Errorf("run -consumer edge-copy made the default consumer %q too", ship.DefaultConsumer)
	}
}

// reset, run on a log restored to an older state, lowers the relay's mark, exits
// 0, and says what it did on one line: the mark it had, from, and the one it has
// now, to.
func TestResetSucceedsAndSaysFromAndTo(t *testing.T) {
	identity, _ := relayFor(t)
	dir := edgeLog(t, 30, 1)
	backup := filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	l, err := quill.Open(quill.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for range 70 {
		if _, err := l.Append([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	l.Close()

	// Ship all 100 records, so the relay's mark is 100.
	c, err := client.Dial(client.Options{Identity: identity, RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, err := ship.Open(ship.Config{Dir: dir, Client: c, Topic: "events"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	keystest.WaitFor(t, "the shipper to pass 100", 30*time.Second, 20*time.Millisecond, func() bool { return s.Stat().Offset > 100 })
	stop()
	<-done
	s.Close()

	// The edge is restored from the copy taken at 30, which has no consumer: the
	// mark goes from 100 to 0 and everything is shipped again.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	got := run(bounded(t), []string{"reset", "-dir", dir, "-identity", identity, "-topic", "events", "-reason", "restored"}, nil, &stderr)
	if got != exitOK {
		t.Fatalf("reset: exit %d, stderr %q; want 0", got, stderr.String())
	}
	var found bool
	for line := range strings.SplitSeq(stderr.String(), "\n") {
		if !strings.Contains(line, "reset done") {
			continue
		}
		found = true
		_, msg, _ := strings.Cut(line, " level=INFO ")
		if want := `msg="reset done; run can ship again" from=100 to=0`; msg != want {
			t.Errorf("the closing line is %q; want %q", msg, want)
		}
	}
	if !found {
		t.Errorf("reset wrote no closing line; stderr %q", stderr.String())
	}
}
