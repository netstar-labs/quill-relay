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
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
	"github.com/netstar-labs/quill-relay/ship"
)

// The exit statuses are an operator-facing contract (docs/reference.md, the
// user guide): a supervisor's unit file names them by number, for instance
// RestartPreventExitStatus=3. The other tests compare a result to the
// constants, so renumbering a constant moves the code and the expectation
// together; this one compares to the numbers.
func TestExitStatusesAreTheNumbersDocumented(t *testing.T) {
	for name, c := range map[string]struct{ got, want int }{
		"exitOK":      {exitOK, 0},
		"exitError":   {exitError, 1},
		"exitUsage":   {exitUsage, 2},
		"exitRewound": {exitRewound, 3},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d; the documented status is %d (changing it breaks a supervisor that names it)", name, c.got, c.want)
		}
	}
}

type principal string

func (p principal) Authenticate(*http.Request) (string, error) { return string(p), nil }

type allowAll struct{}

func (allowAll) Authorize(server.Access) bool { return true }

// run on an edge log that was restored to an older state stops with the status
// for a rewound log, 3, which is not the one for any other failure: the relay's
// mark is above the restored log's head. It is the one path to exitRewound.
func TestRunExitsWithThreeForARestoredEdgeLog(t *testing.T) {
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
	ts := httptest.NewUnstartedServer(srv.Handler())
	ts.EnableHTTP2 = true
	ts.TLS = keys.TLS()
	ts.StartTLS()
	t.Cleanup(func() { ts.Close(); srv.Close() })
	identity, _ := keys.Client(t.TempDir(), ts.URL)

	appendN := func(dir string, n int) {
		t.Helper()
		l, err := quill.Open(quill.Config{Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		for range n {
			if _, err := l.Append([]byte("x")); err != nil {
				t.Fatal(err)
			}
		}
		if err := l.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(t.TempDir(), "edge")
	appendN(dir, 30)
	backup := filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(backup, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	appendN(dir, 70)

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

	// The edge is restored from the copy taken at 30.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	got := run(context.Background(), []string{"run", "-dir", dir, "-identity", identity, "-topic", "events"}, nil, &stderr)
	if got != 3 || !strings.Contains(stderr.String(), "rewound") {
		t.Errorf("run on a restored edge log: exit %d, stderr %q; want exit 3 and the rewound error", got, stderr.String())
	}
}
