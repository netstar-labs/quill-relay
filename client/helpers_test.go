package client

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
	"github.com/netstar-labs/quill-relay/server"
)

const testTopic = "events"

// The test authenticators live in test files only (decision 18).

// fixedPrincipal says every request is one principal.
type fixedPrincipal string

func (p fixedPrincipal) Authenticate(*http.Request) (string, error) { return string(p), nil }

type allowAll struct{}

func (allowAll) Authorize(server.Access) bool { return true }

// relay is a real relay behind a TLS test server. It can be stopped and
// started again on the same root and the same address.
type relay struct {
	root string
	cfg  server.Config
	srv  *server.Server
	ts   *httptest.Server
	h    atomic.Pointer[http.Handler]
}

func relayConfig(root string) server.Config {
	return server.Config{
		Root:          root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: fixedPrincipal("edge"),
		Authorizer:    allowAll{},
	}
}

// startRelay runs a real relay. wrap, if given, sits in front of its handler.
func startRelay(t testing.TB, wrap func(http.Handler) http.Handler) *relay {
	return startRelayWith(t, nil, wrap)
}

// startRelayWith is startRelay with the configuration edited first.
func startRelayWith(t testing.TB, edit func(*server.Config), wrap func(http.Handler) http.Handler) *relay {
	t.Helper()
	r := &relay{root: filepath.Join(t.TempDir(), "root")}
	r.cfg = relayConfig(r.root)
	if edit != nil {
		edit(&r.cfg)
	}
	r.start(t)
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { (*r.h.Load()).ServeHTTP(w, req) })
	if wrap != nil {
		h = wrap(h)
	}
	r.ts = serveTLS(t, h)
	t.Cleanup(func() { r.srv.Close() })
	return r
}

// start opens the relay on its root. After stop, it is a restart: the leases
// are gone and everything else is as the disk has it.
func (r *relay) start(t testing.TB) {
	t.Helper()
	srv, err := server.New(r.cfg)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	r.srv = srv
	r.h.Store(&h)
}

// stop closes the relay. Until start, its address answers 503.
func (r *relay) stop(t testing.TB) {
	t.Helper()
	if err := r.srv.Close(); err != nil {
		t.Fatal(err)
	}
}

// testRelay is the key of every test server in this package that stands in
// for a relay.
var testRelay *keystest.Relay

func TestMain(m *testing.M) {
	if os.Getenv("QUILL_RELAY_NETCRASH_ROOT") != "" {
		// The relay process of the crash test: it is killed, so nothing would
		// remove a directory made here, and it takes its keys from the ones the
		// test that started it made (QUILL_RELAY_NETCRASH_KEYS), not from testRelay.
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "relay-client-test")
	if err != nil {
		panic(err)
	}
	testRelay = keystest.NewRelay(dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func serveTLS(t testing.TB, h http.Handler) *httptest.Server {
	t.Helper()
	ts := httptest.NewUnstartedServer(h)
	ts.EnableHTTP2 = true
	ts.TLS = testRelay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	return ts
}

// dial returns a Client for a test server, with a new key that pins
// testRelay, and with short delays so that tests of retry do not take long.
func dial(t testing.TB, ts *httptest.Server, edit func(*Options)) *Client {
	t.Helper()
	identity, _ := testRelay.Client(t.TempDir(), ts.URL)
	opt := Options{
		Identity:      identity,
		FlushInterval: 5 * time.Millisecond,
		CloseTimeout:  2 * time.Second,
		backoff:       2 * time.Millisecond,
	}
	if edit != nil {
		edit(&opt)
	}
	c, err := Dial(opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func payloadFor(seq uint64) []byte { return fmt.Appendf(nil, "record-%d", seq) }

// stored reads the relay's log from disk and returns the envelopes of one stream.
func stored(t testing.TB, root string, id envelope.StreamID) []envelope.Envelope {
	t.Helper()
	r, err := quill.OpenReader(filepath.Join(root, testTopic), quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var out []envelope.Envelope
	err = r.ScanAll(func(rec quill.Record) bool {
		e, err := envelope.Decode(rec.Payload)
		if err != nil {
			t.Fatalf("record %d: %v", rec.Seq, err)
		}
		if e.StreamID == id {
			e.Payload = append([]byte(nil), e.Payload...)
			out = append(out, e)
		}
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// wantOnce fails unless the stream's stored records are sequences 1 … n, each
// once, in order, with the payload of its sequence.
func wantOnce(t testing.TB, root string, id envelope.StreamID, n uint64) {
	t.Helper()
	got := stored(t, root, id)
	if uint64(len(got)) != n {
		t.Fatalf("stream %x: %d records stored, want %d", id[:4], len(got), n)
	}
	for i, e := range got {
		if e.StreamSeq != uint64(i+1) || string(e.Payload) != string(payloadFor(e.StreamSeq)) || e.Principal != "edge" {
			t.Fatalf("stream %x: position %d holds sequence %d of %s with payload %q", id[:4], i, e.StreamSeq, e.Principal, e.Payload)
		}
	}
}

// script is a relay that answers as a test tells it to. It records what it was sent.
type script struct {
	mu       sync.Mutex
	answer   func(n int, req *wire.AppendRequest) (status int, header map[string]string) // n counts requests from 1
	requests []scripted
	central  uint64
	hwm      uint64
}

type scripted struct {
	at    time.Time
	first uint64
	count int
}

func (s *script) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	req, err := wire.DecodeAppendRequest(body)
	if err != nil {
		if r.Context().Err() != nil {
			return // the client gave up while sending: the body is cut short
		}
		panic(fmt.Sprintf("the client sent a malformed request: %v", err))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, scripted{time.Now(), req.First, req.Count})
	status, header := s.answer(len(s.requests), &req)
	for k, v := range header {
		w.Header().Set(k, v)
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
		w.Write(wire.EncodeError(wire.ErrorBody{Code: "scripted", Message: "as the test asked"}))
		return
	}
	// Acknowledge as a relay would: what is above the mark is accepted.
	last := req.First + uint64(req.Count) - 1
	ack := wire.Ack{HWM: max(s.hwm, last)}
	if last > s.hwm {
		ack.Accepted = last - max(s.hwm, req.First-1)
		ack.FirstCentral, ack.LastCentral = s.central+1, s.central+ack.Accepted
		s.central, s.hwm = ack.LastCentral, last
	}
	ack.Duplicates = uint64(req.Count) - ack.Accepted
	out, err := wire.AppendAck(nil, &ack)
	if err != nil {
		panic(err)
	}
	w.Write(out)
}

func (s *script) seen() []scripted {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]scripted(nil), s.requests...)
}

func ok(int, *wire.AppendRequest) (int, map[string]string) { return http.StatusOK, nil }

func waitFor(t testing.TB, what string, cond func() bool) {
	t.Helper()
	keystest.WaitFor(t, what, 10*time.Second, time.Millisecond, cond)
}
