package ship

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
	"github.com/netstar-labs/quill-relay/server"
)

const testTopic = "events"

// testRelay is the key of every test server in this package that stands in
// for a relay, and testKeys is where the tests' key files are. A helper
// process is told both by its parent.
var (
	testRelay *keystest.Relay
	testKeys  string
)

func TestMain(m *testing.M) {
	if os.Getenv("SHIP_HELPER_DIR") != "" {
		os.Exit(m.Run()) // a helper process: it uses the key file its parent made
	}
	var err error
	if testKeys, err = os.MkdirTemp("", "relay-ship-test"); err != nil {
		panic(err)
	}
	testRelay = keystest.NewRelay(testKeys)
	code := m.Run()
	os.RemoveAll(testKeys)
	os.Exit(code)
}

// identity makes a key file for a client of the test relay at endpoint.
func identity(endpoint string) string {
	path, _ := testRelay.Client(testKeys, endpoint)
	return path
}

// The test authenticators live in test files only (decision 18).
type fixedPrincipal string

func (p fixedPrincipal) Authenticate(*http.Request) (string, error) { return string(p), nil }

type allowAll struct{}

func (allowAll) Authorize(server.Access) bool { return true }

// relay is a real relay behind a TLS test server, with a switch that makes it
// unreachable: every request then dies without an answer.
type relay struct {
	root string
	srv  *server.Server
	ts   *httptest.Server
	down atomic.Bool
	log  keystest.Buffer
}

func startRelay(t testing.TB) *relay {
	t.Helper()
	r := &relay{root: filepath.Join(t.TempDir(), "relay")}
	var err error
	r.srv, err = server.New(server.Config{
		Root:          r.root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: fixedPrincipal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&r.log, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	h := r.srv.Handler()
	r.ts = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.down.Load() {
			panic(http.ErrAbortHandler)
		}
		h.ServeHTTP(w, req)
	}))
	r.ts.EnableHTTP2 = true
	r.ts.TLS = testRelay.TLS()
	r.ts.StartTLS()
	t.Cleanup(func() { r.ts.Close(); r.srv.Close() })
	return r
}

func dial(t testing.TB, endpoint string) *client.Client {
	t.Helper()
	c, err := client.Dial(client.Options{Identity: identity(endpoint), RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// payload is what the edge writer of lineage tag stores at sequence seq, so a
// reader of the central log can tell which history a record came from.
func payload(tag string, seq uint64) []byte { return fmt.Appendf(nil, "%s-%d", tag, seq) }

// write appends n records to an edge log and makes them durable, in chunks
// small enough that the log has many segments.
func write(t testing.TB, l *quill.Log, tag string, n int) {
	t.Helper()
	for range n {
		// The payload names its own sequence: the head plus what is buffered, plus one.
		st, err := l.Stat()
		if err != nil {
			t.Fatal(err)
		}
		seq := st.Head + uint64(st.BufferedRecords) + 1
		if got, err := l.Append(payload(tag, seq)); err != nil || got != seq {
			t.Fatalf("Append = %d, %v, want %d", got, err, seq)
		}
		if seq%25 == 0 {
			if err := l.Flush(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
}

func openEdge(t testing.TB, dir string, cfg quill.Config) *quill.Log {
	t.Helper()
	cfg.Dir = dir
	l, err := quill.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

// running is a shipper running in the background.
type running struct {
	s    *Shipper
	log  *keystest.Buffer
	stop context.CancelFunc
	done chan error
}

// start opens a shipper on dir and runs it. end stops it and returns Run's error.
func start(t testing.TB, r *relay, dir string, edit func(*Config)) *running {
	t.Helper()
	run := &running{log: &keystest.Buffer{}, done: make(chan error, 1)}
	cfg := Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic, BatchBytes: 2048, Logger: slog.New(slog.NewTextHandler(run.log, nil))}
	if edit != nil {
		edit(&cfg)
	}
	s, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var ctx context.Context
	ctx, run.stop = context.WithCancel(context.Background())
	run.s = s
	go func() { run.done <- s.Run(ctx) }()
	t.Cleanup(func() { run.end() })
	return run
}

func (r *running) end() error {
	if r.s == nil {
		return nil
	}
	r.stop()
	err := <-r.done
	r.s.Close()
	r.s = nil
	return err
}

// finished waits for Run to return on its own and returns what it returned,
// leaving it for end to read as well. A Run that does not return fails the test
// with the shipper's log, where it would otherwise hold it until go test's alarm.
func finished(t testing.TB, run *running) error {
	t.Helper()
	select {
	case err := <-run.done:
		run.done <- err
		return err
	case <-time.After(20 * time.Second):
		t.Fatalf("Run did not return within 20s\nshipper log:\n%s", run.log.String())
		return nil
	}
}

// central reads the relay's log from disk and returns, for one stream, the
// stream sequences in central order and their payloads.
func central(t testing.TB, r *relay, id envelope.StreamID) (seqs []uint64, payloads []string) {
	t.Helper()
	rd, err := quill.OpenReader(filepath.Join(r.root, testTopic), quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer rd.Close()
	err = rd.ScanAll(func(rec quill.Record) bool {
		e, err := envelope.Decode(rec.Payload)
		if err != nil {
			t.Fatalf("record %d: %v", rec.Seq, err)
		}
		if e.StreamID == id {
			seqs = append(seqs, e.StreamSeq)
			payloads = append(payloads, string(e.Payload))
		}
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	return seqs, payloads
}

// wantStored fails unless the stream's central records are exactly the
// sequences from … to, each once, in order, each with the payload of lineage tag.
func wantStored(t testing.TB, r *relay, id envelope.StreamID, tag string, from, to uint64) {
	t.Helper()
	seqs, payloads := central(t, r, id)
	if uint64(len(seqs)) != to-from+1 {
		t.Fatalf("stream %x: %d records stored, want %d … %d: %v", id[:4], len(seqs), from, to, clip(seqs))
	}
	for i, seq := range seqs {
		if seq != from+uint64(i) || payloads[i] != string(payload(tag, seq)) {
			t.Fatalf("stream %x: position %d holds sequence %d with payload %q, want %d of %s", id[:4], i, seq, payloads[i], from+uint64(i), tag)
		}
	}
}

func clip(s []uint64) []uint64 { return s[:min(len(s), 30)] }

// relayStream asks the relay, as the edge's principal, for one stream.
func relayStream(t testing.TB, r *relay, id envelope.StreamID) (wire.StreamInfo, bool) {
	t.Helper()
	// Straight to the handler: the route's whole answer, which the client
	// library shows only in part.
	req := httptest.NewRequest("GET", fmt.Sprintf("/v1/topics/%s/streams?id=%x", testTopic, id[:]), nil)
	req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
	rec := httptest.NewRecorder()
	r.srv.Handler().ServeHTTP(rec, req)
	out, err := wire.DecodeControl[wire.StreamsResponse](rec.Body.Bytes())
	if err != nil || rec.Code != 200 {
		t.Fatalf("streams: %d %s", rec.Code, rec.Body)
	}
	if len(out.Streams) == 0 {
		return wire.StreamInfo{}, false
	}
	return out.Streams[0], true
}

func waitFor(t testing.TB, what string, cond func() bool) {
	t.Helper()
	keystest.WaitFor(t, what, 30*time.Second, 5*time.Millisecond, cond)
}

// shippedTo waits until the shipper's offset has passed seq.
func shippedTo(t testing.TB, run *running, seq uint64) {
	t.Helper()
	waitFor(t, fmt.Sprintf("the shipper to pass %d", seq), func() bool { return run.s.Stat().Offset > seq })
}
