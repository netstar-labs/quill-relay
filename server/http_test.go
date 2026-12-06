package server

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// serveHandler runs the relay's handler behind a TLS test server.
func serveHandler(t testing.TB, s *Server) *httptest.Server {
	t.Helper()
	ts := httptest.NewUnstartedServer(s.Handler())
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)
	return ts
}

// answer is what a test looks at in a response.
type answer struct {
	status int
	header http.Header
	body   []byte
	err    wire.ErrorBody // decoded strictly when the status is not 200
	ack    wire.Ack       // decoded when it is
}

// callTimeout is how long a test waits for the relay's answer to a request that
// it expects to be answered, whatever its outcome. A request that gets none in
// that time fails the test where it was made, with what was sent, instead of
// holding the package to its timeout with no line to read. It is long next to
// any answer, and no wait a test makes is cut to it: the reads that wait for
// a record are answered when the relay closes or when the wait ends, both well
// inside it. A request that must be answered at once is made with a shorter bound.
const callTimeout = 60 * time.Second

func do(t testing.TB, ts *httptest.Server, method, path, principal string, body io.Reader) answer {
	t.Helper()
	return doWithin(t, ts, callTimeout, method, path, principal, body)
}

// doWithin is do with the time the answer may take.
func doWithin(t testing.TB, ts *httptest.Server, within time.Duration, method, path, principal string, body io.Reader) answer {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, ts.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if principal != "" {
		req.Header.Set("Test-Principal", principal)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: no answer within %v: %v", method, path, within, err)
	}
	defer resp.Body.Close()
	a := answer{status: resp.StatusCode, header: resp.Header}
	var rerr error
	a.body, rerr = io.ReadAll(resp.Body)
	if rerr != nil && ctx.Err() != nil {
		t.Fatalf("%s %s: the answer was not complete within %v: %v", method, path, within, rerr)
	}
	if a.status == http.StatusOK {
		if a.ack, err = wire.DecodeAck(a.body); err != nil {
			t.Fatalf("%s %s: a 200 whose body is not an ack: %v", method, path, err)
		}
		return a
	}
	if a.err, err = wire.DecodeError(a.body); err != nil {
		t.Fatalf("%s %s: status %d with a body that is not the error format: %v: %q", method, path, a.status, err, a.body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("%s %s: error Content-Type %q", method, path, ct)
	}
	return a
}

func appendPath(topic string) string { return "/v1/topics/" + topic + "/append" }

func encoded(id envelope.StreamID, first uint64, n int) []byte {
	b := wire.AppendRequestHeader(nil, id, first, n)
	for i := range n {
		b = wire.AppendRequestRecord(b, 0, payloadFor(id, first+uint64(i)))
	}
	return b
}

func post(t testing.TB, ts *httptest.Server, principal string, body []byte) answer {
	t.Helper()
	return do(t, ts, http.MethodPost, appendPath(testTopic), principal, bytes.NewReader(body))
}

// postWithin is post for an append that must be answered, or refused, within a time.
func postWithin(t testing.TB, ts *httptest.Server, within time.Duration, principal string, body []byte) answer {
	t.Helper()
	return doWithin(t, ts, within, http.MethodPost, appendPath(testTopic), principal, bytes.NewReader(body))
}

// denyTopic allows everything except one topic for one principal.
type denyTopic struct{ principal, topic string }

func (d denyTopic) Authorize(a Access) bool {
	return a.Op != OpAppend || a.Principal != d.principal || a.Topic != d.topic
}

// heldLog blocks every Sync until release is closed, so requests stay in flight.
type heldLog struct {
	topicLog
	entered chan struct{}
	release chan struct{}
}

func (l *heldLog) Sync(ctx context.Context, seq uint64) error {
	l.entered <- struct{}{}
	<-l.release
	return l.topicLog.Sync(ctx, seq)
}

type want struct {
	status int
	code   string
	retry  string // the Retry-After header
}

func (w want) check(t *testing.T, row string, a answer) {
	t.Helper()
	if a.status != w.status || a.err.Code != w.code || a.header.Get("Retry-After") != w.retry {
		t.Errorf("%s: got %d %q Retry-After %q (%s), want %d %q Retry-After %q",
			row, a.status, a.err.Code, a.header.Get("Retry-After"), a.err.Message, w.status, w.code, w.retry)
	}
}

// T10 (G10, decision 20): the status table of docs/protocol.md, row by row, for
// the append route. Every row is produced the way a client would meet it.
func TestStatusTableRowByRow(t *testing.T) {
	cfg := testConfig(t)
	cfg.Authorizer = denyTopic{"mallory", testTopic}
	cfg.Limits = Limits{BodyBytes: 4096, Records: 50}
	cfg.StreamsPerPrincipal = 2
	cfg.Topics[0].Log.MaxPayloadBytes = 512
	f := &faults{gate: make(chan struct{})}
	cfg.open = f.open
	s := start(t, cfg)
	ts := serveHandler(t, s)
	good := encoded(sid(1), 1, 3)

	// 200.
	if a := post(t, ts, "edge", good); a.status != 200 || a.ack != (wire.Ack{Accepted: 3, FirstCentral: 1, LastCentral: 3, HWM: 3}) ||
		a.header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("a good request: %d %+v", a.status, a.ack)
	}

	// 400 malformed: each is a body the decoder refuses.
	for row, body := range map[string][]byte{
		"empty body":       {},
		"garbage":          []byte("not a request"),
		"version 2":        append([]byte{2}, good[1:]...),
		"a trailing byte":  append(bytes.Clone(good), 0),
		"a truncated body": good[:len(good)-2],
		"no records":       wire.AppendRequestHeader(nil, sid(1), 1, 0),
		"sequence 0":       encoded(sid(1), 0, 1),
		"past the ceiling": encoded(sid(1), wire.MaxStreamSeq, 2),
	} {
		want{400, wire.CodeMalformed, ""}.check(t, "400 "+row, post(t, ts, "edge", body))
	}

	// 401 unauthenticated: no credential, and a principal that is not a name.
	want{401, wire.CodeUnauthenticated, ""}.check(t, "401 no credential", post(t, ts, "", good))
	want{401, wire.CodeUnauthenticated, ""}.check(t, "401 a principal that is not a name", post(t, ts, "Not A Name", good))
	// Without a credential nothing else is learnt: an unknown route is 401 too.
	want{401, wire.CodeUnauthenticated, ""}.check(t, "401 before routing", do(t, ts, "GET", "/v1/nothing", "", nil))

	// 403 forbidden, whether or not the topic exists.
	want{403, wire.CodeForbidden, ""}.check(t, "403", post(t, ts, "mallory", good))

	// 404 and 405.
	want{404, wire.CodeUnknownTopic, ""}.check(t, "404 unknown topic", do(t, ts, "POST", appendPath("nope"), "edge", bytes.NewReader(good)))
	want{404, wire.CodeUnknownTopic, ""}.check(t, "404 a topic name that is not a name", do(t, ts, "POST", appendPath(".relay"), "edge", bytes.NewReader(good)))
	want{404, wire.CodeUnknownRoute, ""}.check(t, "404 unknown route", do(t, ts, "GET", "/v1/nothing", "edge", nil))
	want{404, wire.CodeUnknownRoute, ""}.check(t, "404 root", do(t, ts, "GET", "/", "edge", nil))
	// A path that is not in clean form is an unknown route, not the mux's non-JSON 307.
	for _, path := range []string{"/v1//topics", "/v1/./topics", "/v1/x/../topics", "/v1/topics//x/head"} {
		want{404, wire.CodeUnknownRoute, ""}.check(t, "404 unclean path "+path, do(t, ts, "GET", path, "edge", nil))
	}
	a := do(t, ts, "GET", appendPath(testTopic), "edge", nil)
	want{405, wire.CodeMethodNotAllowed, ""}.check(t, "405", a)
	if a.header.Get("Allow") != "POST" {
		t.Errorf("405 without Allow: POST")
	}

	// 413 too large: the body by its declared length, the body as it arrives,
	// the record count, and one record the topic cannot hold.
	want{413, wire.CodeTooLarge, ""}.check(t, "413 declared length", post(t, ts, "edge", make([]byte, 4097)))
	want{413, wire.CodeTooLarge, ""}.check(t, "413 chunked body", do(t, ts, "POST", appendPath(testTopic), "edge", io.LimitReader(zeros{}, 1<<20)))
	want{413, wire.CodeTooLarge, ""}.check(t, "413 record count", post(t, ts, "edge", encoded(sid(1), 4, 51)))
	big := wire.AppendRequestRecord(wire.AppendRequestHeader(nil, sid(1), 4, 1), 0, make([]byte, 600))
	want{413, wire.CodeTooLarge, ""}.check(t, "413 one record over the topic's limit", post(t, ts, "edge", big))

	// 503 streams_full: the principal's two streams are taken and neither is idle.
	post(t, ts, "edge", encoded(sid(2), 1, 1))
	want{503, wire.CodeStreamsFull, "60"}.check(t, "503 streams full", post(t, ts, "edge", encoded(sid(3), 1, 1)))

	// 500 storage: the log refuses the append. The cause is not sent.
	f.arm(appendRefuse)
	a = post(t, ts, "edge", encoded(sid(1), 4, 1))
	want{500, wire.CodeStorage, ""}.check(t, "500", a)
	if strings.Contains(a.err.Message, "injected") {
		t.Errorf("the 500 tells the client the cause: %q", a.err.Message)
	}

	// 503 reopening: the log failed, and the reopen is held at the gate.
	f.arm(syncFailLose)
	want{500, wire.CodeStorage, ""}.check(t, "500 the request that met the failure", post(t, ts, "edge", encoded(sid(1), 4, 1)))
	want{503, wire.CodeReopening, "1"}.check(t, "503 reopening", post(t, ts, "edge", encoded(sid(1), 4, 1)))
	close(f.gate)
	waitFor(t, "the reopen", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	if a := post(t, ts, "edge", encoded(sid(1), 4, 1)); a.status != 200 || a.ack.Accepted != 1 {
		t.Fatalf("after the reopen: %d %+v", a.status, a.ack)
	}

	// 503 busy: the relay is shutting down.
	s.Close()
	want{503, wire.CodeBusy, "1"}.check(t, "503 shutting down", post(t, ts, "edge", good))

	// Every refusal was counted under its code.
	got := s.Stat().Refusals
	for code, n := range map[string]uint64{
		wire.CodeMalformed: 8, wire.CodeUnauthenticated: 3, wire.CodeForbidden: 1, wire.CodeUnknownTopic: 2, wire.CodeUnknownRoute: 6,
		wire.CodeMethodNotAllowed: 1, wire.CodeTooLarge: 4, wire.CodeStreamsFull: 1, wire.CodeStorage: 2, wire.CodeReopening: 1, wire.CodeBusy: 1,
	} {
		if got[code] != n {
			t.Errorf("refusals[%s] = %d, want %d", code, got[code], n)
		}
	}
	// Nothing a refused request carried was stored.
	wantOnce(t, stored(t, cfg.Root), "edge", sid(1), 4)
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

// T10, the rule under the table: a storage failure is never a 4xx, whichever
// way it falls, and a request the client got wrong is never a 5xx, whatever
// bytes it is.
func TestStorageErrorsAreNever4xxAndClientErrorsNever5xx(t *testing.T) {
	for _, fault := range []fault{syncError, syncFailLose, syncFailKeep, appendFail, appendRefuse} {
		f := &faults{}
		cfg := testConfig(t)
		cfg.open = f.open
		s := start(t, cfg)
		ts := serveHandler(t, s)
		f.arm(fault)
		if a := post(t, ts, "edge", encoded(sid(1), 1, 2)); a.status != 500 || a.err.Code != wire.CodeStorage {
			t.Errorf("fault %d: %d %s", fault, a.status, a.err.Code)
		}
	}
	s := start(t, testConfig(t))
	ts := serveHandler(t, s)
	rng := rand.New(rand.NewPCG(1, 2))
	good := encoded(sid(1), 1, 3)
	for i := range 300 {
		body := bytes.Clone(good)
		switch i % 3 {
		case 0: // random bytes
			body = make([]byte, rng.IntN(64))
			for j := range body {
				body[j] = byte(rng.Uint32())
			}
		case 1: // one byte of a good request changed
			body[rng.IntN(len(body))] ^= byte(1 + rng.IntN(255))
		case 2: // a good request cut short
			body = body[:rng.IntN(len(body))]
		}
		if a := post(t, ts, "edge", body); a.status >= 500 {
			t.Fatalf("body %x answered %d %s", body, a.status, a.err.Code)
		}
	}
}

// T10 and T11 (G9): the two concurrency bounds. 429 is the principal's own
// limit and 503 the relay's, and one principal cannot take every slot.
func TestConcurrencyBounds(t *testing.T) {
	held := &heldLog{entered: make(chan struct{}, 16), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.Limits = Limits{PerPrincipal: 2, Concurrent: 3}
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		held.topicLog = l
		return held, err
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	// Every request held in the log is let go before the test server closes, which
	// waits for them, whatever became of the test.
	t.Cleanup(func() {
		select {
		case <-held.release:
		default:
			close(held.release)
		}
	})
	const within = 5 * time.Second
	results := make(chan answer, 8)
	inflight := func(principal string, id byte) {
		go func() { results <- post(t, ts, principal, encoded(sid(id), 1, 1)) }()
		select {
		case <-held.entered:
		case <-time.After(within):
			t.Fatalf("the request of %s was not admitted and held in the log within %v: a bound is tighter than its limit", principal, within)
		}
	}
	inflight("edge", 1)
	inflight("edge", 2)
	want{429, wire.CodePrincipalBusy, ""}.check(t, "429 a third request of one principal", postWithin(t, ts, within, "edge", encoded(sid(3), 1, 1)))
	inflight("web", 1) // another principal still gets in
	want{503, wire.CodeBusy, "1"}.check(t, "503 a fourth request overall", postWithin(t, ts, within, "other", encoded(sid(1), 1, 1)))
	// A refused request holds nothing: the same answers again.
	want{429, wire.CodePrincipalBusy, ""}.check(t, "429 again", postWithin(t, ts, within, "edge", encoded(sid(3), 1, 1)))
	close(held.release)
	for range 3 {
		select {
		case a := <-results:
			if a.status != 200 {
				t.Errorf("a held request finished with %d", a.status)
			}
		case <-time.After(within):
			t.Fatalf("a held request was not answered within %v of being let go", within)
		}
	}
	// The slots are free again, for everyone.
	held.release = make(chan struct{})
	close(held.release)
	go func() {
		for range held.entered {
		}
	}()
	for _, p := range []string{"edge", "edge", "other", "web"} {
		if a := post(t, ts, p, encoded(sid(9), 1, 1)); a.status != 200 {
			t.Errorf("after the release, %s got %d", p, a.status)
		}
	}
	if s.slots.total != 0 || len(s.slots.byPrincipal) != 0 {
		t.Errorf("slots still held: %d, %v", s.slots.total, s.slots.byPrincipal)
	}
}

// T11 (G9): the body bound holds in memory, not only in the answer. The handler
// is given a body of 64 MiB against a limit of 64 KiB, with no declared length:
// it reads no more than the limit and a little, and allocates in proportion to
// the limit, not the body.
func TestAnOversizedBodyIsNotBuffered(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{BodyBytes: 64 << 10}
	s := start(t, cfg)
	h := s.Handler()
	call := func(body io.Reader) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", appendPath(testTopic), body)
		req.Header.Set("Test-Principal", "edge")
		req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
		req.ContentLength = -1
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call(bytes.NewReader(encoded(sid(1), 1, 1))); rec.Code != 200 {
		t.Fatalf("a good request through the handler: %d", rec.Code)
	}
	body := &countingReader{r: io.LimitReader(zeros{}, 64<<20)}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	rec := call(body)
	runtime.ReadMemStats(&after)
	if rec.Code != 413 {
		t.Fatalf("status %d", rec.Code)
	}
	if body.n > 2*(64<<10) {
		t.Errorf("the handler read %d bytes of a body limited to %d", body.n, 64<<10)
	}
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 1<<20 {
		t.Errorf("refusing a 64 MiB body allocated %d bytes", grew)
	}
}

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// Refusals leave a trace, under a budget: one line per principal and kind per
// minute, with the number held back.
func TestRefusalsAreLoggedUnderABudget(t *testing.T) {
	var logged bytes.Buffer
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	ts := serveHandler(t, s)
	for range 5 {
		post(t, ts, "edge", []byte("junk"))
	}
	post(t, ts, "web", []byte("junk"))
	post(t, ts, "edge", nil)
	do(t, ts, "GET", "/nothing", "edge", nil)
	lines := strings.Split(strings.TrimSpace(logged.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "principal=edge") || !strings.Contains(lines[0], "kind=malformed") ||
		!strings.Contains(lines[1], "principal=web") || !strings.Contains(lines[2], "kind=unknown_route") {
		t.Fatalf("8 refusals of 3 kinds logged as:\n%s", logged.String())
	}
	logged.Reset()
	clock.Advance(60)
	post(t, ts, "edge", []byte("junk"))
	if !strings.Contains(logged.String(), "held_back=5") {
		t.Fatalf("after a minute:\n%s", logged.String())
	}
	if s.Stat().Refusals[wire.CodeMalformed] != 8 {
		t.Fatalf("refusals counted: %v", s.Stat().Refusals)
	}
}

// An eviction is logged once per principal per minute (decision 14).
func TestAnEvictionIsLogged(t *testing.T) {
	var logged bytes.Buffer
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.StreamsPerPrincipal = 1
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	clock.Advance(3600)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	if !strings.Contains(logged.String(), "kind=stream_evicted") || !strings.Contains(logged.String(), "principal=edge") {
		t.Fatalf("no eviction line:\n%s", logged.String())
	}
}

// testTLS returns a server configuration with a certificate for 127.0.0.1 and
// a client configuration that trusts it, borrowed from net/http/httptest.
func testTLS(t testing.TB) (server, client *tls.Config) {
	t.Helper()
	ts := httptest.NewUnstartedServer(nil)
	ts.StartTLS()
	defer ts.Close()
	pool := x509.NewCertPool()
	pool.AddCert(ts.Certificate())
	return &tls.Config{Certificates: ts.TLS.Certificates}, &tls.Config{RootCAs: pool}
}

// serve runs s.Serve on a loopback port and returns its address.
func serve(t testing.TB, s *Server) (addr string, client *tls.Config) {
	t.Helper()
	srvTLS, client := testTLS(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	s.cfg.tls = srvTLS
	go func() { done <- s.Serve(ln) }()
	t.Cleanup(func() {
		s.Close()
		if err := <-done; err != nil {
			t.Errorf("Serve returned %v", err)
		}
	})
	return ln.Addr().String(), client
}

func clientFor(cfg *tls.Config) *http.Client {
	return &http.Client{Transport: &http.Transport{TLSClientConfig: cfg, ForceAttemptHTTP2: true}, Timeout: 10 * time.Second}
}

// T22 (decision 16): the server has no plaintext path. Serve speaks only
// TLS 1.3, and the handler, mounted on a plaintext server by mistake, serves
// nobody.
func TestTheServerHasNoPlaintextPath(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	body := encoded(sid(1), 1, 1)
	request := func(c *http.Client, url string) (*http.Response, error) {
		req, _ := http.NewRequest("POST", url+appendPath(testTopic), bytes.NewReader(body))
		req.Header.Set("Test-Principal", "edge")
		return c.Do(req)
	}
	// Over TLS 1.3 it works, on HTTP/2.
	resp, err := request(clientFor(clientTLS), "https://"+addr)
	if err != nil || resp.StatusCode != 200 || resp.ProtoMajor != 2 {
		t.Fatalf("over TLS: %v, %+v", err, resp)
	}
	resp.Body.Close()
	// Plaintext to the same port is not served.
	if resp, err := request(http.DefaultClient, "http://"+addr); err == nil {
		resp.Body.Close()
		if resp.StatusCode < 400 {
			t.Fatalf("plaintext HTTP was answered %d", resp.StatusCode)
		}
	}
	// TLS 1.2 is refused in the handshake.
	old := clientTLS.Clone()
	old.MaxVersion = tls.VersionTLS12
	if resp, err := request(clientFor(old), "https://"+addr); err == nil {
		resp.Body.Close()
		t.Fatalf("a TLS 1.2 client was answered %d", resp.StatusCode)
	}
	// The handler on a plaintext listener: 401, whatever header is sent.
	plain := httptest.NewServer(s.Handler())
	defer plain.Close()
	resp, err = request(plain.Client(), plain.URL)
	if err != nil || resp.StatusCode != 401 {
		t.Fatalf("the handler over plaintext: %v, %+v", err, resp)
	}
	resp.Body.Close()
	if _, err := tls.Dial("tcp", addr, clientTLS); err != nil {
		t.Fatalf("the server stopped serving: %v", err)
	}
	if head := s.Stat().Topics[testTopic].Log.Head; head != 1 {
		t.Fatalf("%d records stored, want the 1 sent over TLS", head)
	}
	s.cfg.tls = nil
	if err := s.Serve(nil); !errors.Is(err, ErrConfig) {
		t.Fatalf("Serve without a TLS configuration = %v", err)
	}
}

// T11 (G9): the connection bound. A connection beyond it is closed on arrival
// and counted; when one of the open ones ends, the next gets in.
func TestTheConnectionBound(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Conns: 2}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	open := func() (*tls.Conn, error) {
		return tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", addr, clientTLS)
	}
	c1, err := open()
	if err != nil {
		t.Fatal(err)
	}
	c2, err := open()
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	if c3, err := open(); err == nil {
		c3.Close()
		t.Fatal("a third connection completed its handshake")
	}
	if n := s.Stat().ConnsRefused; n != 1 {
		t.Fatalf("ConnsRefused = %d", n)
	}
	c1.Close()
	waitFor(t, "a connection slot", func() bool {
		c, err := open()
		if err == nil {
			c.Close()
		}
		return err == nil
	})
}

// T11 (G9): the timeouts. A client that dribbles its headers or its body is
// cut off, and holds no request slot afterwards.
func TestSlowClientsAreCutOff(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{HeaderTimeout: 100 * time.Millisecond, ReadTimeout: 300 * time.Millisecond}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	for name, partial := range map[string]string{
		"slow headers": "POST " + appendPath(testTopic) + " HTTP/1.1\r\nHost: x\r\nTest-Principal: edge\r\n",
		"slow body":    "POST " + appendPath(testTopic) + " HTTP/1.1\r\nHost: x\r\nTest-Principal: edge\r\nContent-Length: 1000\r\n\r\nabc",
	} {
		h1 := clientTLS.Clone()
		h1.NextProtos = []string{"http/1.1"}
		c, err := tls.Dial("tcp", addr, h1)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Write([]byte(partial)); err != nil {
			t.Fatal(err)
		}
		begun := time.Now()
		c.SetReadDeadline(begun.Add(5 * time.Second))
		answer, err := io.ReadAll(c) // returns when the server closes the connection
		if took := time.Since(begun); err != nil || took > 3*time.Second {
			t.Errorf("%s: the connection was still open after %v (%v)", name, took, err)
		}
		if strings.HasPrefix(string(answer), "HTTP/1.1 2") {
			t.Errorf("%s: answered %q", name, answer)
		}
		c.Close()
	}
	waitFor(t, "the request slots to be released", func() bool {
		s.slots.mu.Lock()
		defer s.slots.mu.Unlock()
		return s.slots.total == 0
	})
	if st := s.Stat().Topics[testTopic]; st.Log.Head != 0 || st.Streams != 0 {
		t.Fatalf("a cut-off request stored something: %+v", st)
	}
}

// What limits.header_timeout leaves a client that has not finished its headers, as the
// user guide says it: the connection is closed, and "if limits.header_timeout closes it
// in the middle of a request line or a header name, the relay writes a 400 first". The
// 400 is net/http's, not the relay's code, so this pins the guide's sentence against a
// change of Go. TestSlowClientsAreCutOff asserts only that such an answer is not a 2xx
// (A7-V3's side note).
func TestAHeaderTimeoutAnswers400OnlyInARequestLineOrAHeaderName(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{HeaderTimeout: 100 * time.Millisecond}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	const line = "POST /v1/topics/" + testTopic + "/append HTTP/1.1\r\nHost: x\r\n"
	for _, c := range []struct {
		name, partial string
		answers400    bool
	}{
		{"nothing sent", "", false},
		{"in the request line", "POST /v1/topics/" + testTopic + "/append", true},
		{"in a header name", line + "Test-Prin", true},
		{"in a header value", line + "Test-Principal: ed", false},
		{"after a whole header line", line + "Test-Principal: edge\r\n", false},
	} {
		h1 := clientTLS.Clone()
		h1.NextProtos = []string{"http/1.1"}
		conn, err := tls.Dial("tcp", addr, h1)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Write([]byte(c.partial)); err != nil {
			t.Fatal(err)
		}
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		answer, err := io.ReadAll(conn) // returns when the server closes the connection
		conn.Close()
		if err != nil {
			t.Errorf("%s: the connection was not closed: %v", c.name, err)
			continue
		}
		if got := strings.HasPrefix(string(answer), "HTTP/1.1 400 "); got != c.answers400 || !got && len(answer) != 0 {
			t.Errorf("%s: answered %q, want a 400: %v", c.name, answer, c.answers400)
		}
	}
}

// dialH1 opens a TLS connection that speaks HTTP/1.1, so that a server timeout
// is seen as the server closing the connection.
func dialH1(t *testing.T, addr string, clientTLS *tls.Config) *tls.Conn {
	t.Helper()
	h1 := clientTLS.Clone()
	h1.NextProtos = []string{"http/1.1"}
	c, err := tls.Dial("tcp", addr, h1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// T11 (G9): the idle timeout. A kept-alive connection that sends no request is
// closed by the relay after IdleTimeout, after it has answered the one it was
// given; the other timeouts are far longer, so only IdleTimeout can end it.
func TestAnIdleConnectionIsCutOff(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{IdleTimeout: 200 * time.Millisecond}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	c := dialH1(t, addr, clientTLS)
	if _, err := c.Write([]byte("GET " + base + "/head HTTP/1.1\r\nHost: x\r\nTest-Principal: edge\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(c)
	resp, err := http.ReadResponse(r, nil)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("the request before the idle period: %v %v", resp, err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	begun := time.Now()
	if _, err := r.ReadByte(); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("the idle connection was not closed by the relay: %v", err)
	}
	if took := time.Since(begun); took > 3*time.Second {
		t.Errorf("the idle connection was still open after %v", took)
	}
}

// T11 (G9): the write timeout. A response that is not ready within WriteTimeout
// of the request's headers is never sent: the relay's write fails and the
// connection is closed. The append is held in its sync past the timeout, and
// then let go.
func TestAResponseThatIsLateIsCutOff(t *testing.T) {
	held := &heldLog{entered: make(chan struct{}, 4), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.Limits = Limits{WriteTimeout: 200 * time.Millisecond, Wait: 100 * time.Millisecond}
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		held.topicLog = l
		return held, err
	}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	c := dialH1(t, addr, clientTLS)
	body := encoded(sid(1), 1, 1)
	req := fmt.Sprintf("POST %s HTTP/1.1\r\nHost: x\r\nTest-Principal: edge\r\nContent-Length: %d\r\n\r\n", appendPath(testTopic), len(body))
	if _, err := c.Write(append([]byte(req), body...)); err != nil {
		t.Fatal(err)
	}
	<-held.entered
	time.Sleep(600 * time.Millisecond) // three times WriteTimeout
	close(held.release)
	begun := time.Now()
	c.SetReadDeadline(begun.Add(5 * time.Second))
	answer, err := io.ReadAll(c) // returns when the relay closes the connection
	if took := time.Since(begun); took > 3*time.Second || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("the connection was still open after %v (%v)", took, err)
	}
	if strings.HasPrefix(string(answer), "HTTP/1.1") {
		t.Errorf("a response that was late was sent: %q", answer)
	}
}

// The drain period is 30 seconds when the configuration names none: the user guide says "a
// request still in flight after 30 seconds is cut" (docs/userguide.md). The test that holds a
// request through Close passes with any default over 100 ms, so the figure is read here.
func TestTheDrainPeriodDefaultIsThirtySeconds(t *testing.T) {
	cfg := testConfig(t)
	if err := cfg.withDefaults(); err != nil {
		t.Fatal(err)
	}
	if want := 30 * time.Second; cfg.drain != want {
		t.Fatalf("the default drain is %v, the user guide says %v", cfg.drain, want)
	}
}

// Close lets a request in flight finish, within the drain period, and Serve
// then returns.
func TestCloseDrainsRequestsInFlight(t *testing.T) {
	held := &heldLog{entered: make(chan struct{}, 4), release: make(chan struct{})}
	cfg := testConfig(t)
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		held.topicLog = l
		return held, err
	}
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	status := make(chan int, 1)
	go func() {
		req, _ := http.NewRequest("POST", "https://"+addr+appendPath(testTopic), bytes.NewReader(encoded(sid(1), 1, 2)))
		req.Header.Set("Test-Principal", "edge")
		resp, err := clientFor(clientTLS).Do(req)
		if err != nil {
			status <- -1
			return
		}
		resp.Body.Close()
		status <- resp.StatusCode
	}()
	<-held.entered
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	select {
	case <-closed:
		t.Fatal("Close returned with a request in flight")
	case <-time.After(100 * time.Millisecond):
	}
	close(held.release)
	if got := <-status; got != 200 {
		t.Fatalf("the request in flight during Close got %d", got)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	wantOnce(t, stored(t, cfg.Root), "edge", sid(1), 2)
	if _, err := tls.DialWithDialer(&net.Dialer{Timeout: time.Second}, "tcp", addr, clientTLS); err == nil {
		t.Fatal("the listener is still open after Close")
	}
}

// panicAuth is an Authorizer that panics with v: the relay calls a public
// interface first in every handler, and its panic must not reach the client as
// a reset stream.
type panicAuth struct{ v any }

func (p panicAuth) Authorize(Access) bool { panic(p.v) }

// A handler that panics is answered 500 `storage` with a JSON body that does
// not carry the panic value, is counted as a refusal, and is logged at Error
// with the stack; the request slot is given back (docs/protocol.md, Errors).
func TestAHandlerPanicIsAnswered500(t *testing.T) {
	cfg := testConfig(t)
	cfg.Authorizer = panicAuth{"authorizer boom"}
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelInfo}))
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	// More requests than a principal may have in flight: a slot left held by the
	// panic would turn one of them into a 429.
	n := s.limits().PerPrincipal + 2
	for i := range n {
		req, _ := http.NewRequest("POST", "https://"+addr+appendPath(testTopic), bytes.NewReader(encoded(sid(1), 1, 1)))
		req.Header.Set("Test-Principal", "edge")
		resp, err := clientFor(clientTLS).Do(req)
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusInternalServerError || resp.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request %d: %d %q %s", i, resp.StatusCode, resp.Header.Get("Content-Type"), body)
		}
		eb, err := wire.DecodeError(body)
		if err != nil || eb.Code != wire.CodeStorage {
			t.Fatalf("request %d: body %s: %+v, %v", i, body, eb, err)
		}
		if strings.Contains(string(body), "boom") {
			t.Fatalf("the answer carries the panic value: %s", body)
		}
	}
	out := logged.String()
	for _, want := range []string{"level=ERROR", "principal=edge", appendPath(testTopic), "authorizer boom", "goroutine"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the Error log lacks %q:\n%s", want, out)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if got := s.refusals[wire.CodeStorage]; got != uint64(n) {
		t.Fatalf("refusals[storage] = %d, want %d", got, n)
	}
}

// http.ErrAbortHandler is the handler's own way to abort a response: it is not
// answered and not logged, as net/http treats it.
func TestAnAbortedHandlerIsNotAnswered(t *testing.T) {
	cfg := testConfig(t)
	cfg.Authorizer = panicAuth{http.ErrAbortHandler}
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelInfo}))
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	req, _ := http.NewRequest("POST", "https://"+addr+appendPath(testTopic), bytes.NewReader(encoded(sid(1), 1, 1)))
	req.Header.Set("Test-Principal", "edge")
	if resp, err := clientFor(clientTLS).Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("an aborted handler was answered %d", resp.StatusCode)
	}
	if out := logged.String(); out != "" {
		t.Fatalf("an aborted handler was logged:\n%s", out)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.refusals) != 0 {
		t.Fatalf("refusals = %v", s.refusals)
	}
}

// The default of limits.concurrent is 256 (decision 86): a fleet of about a
// hundred senders, one request in flight each, must never meet it, because a
// refusal costs a request a second or more. At 64 it did, whenever an fsync
// stalled, and the same-day runs of benchmark-baselines.md saw 0.5% of
// requests take over 2 s.
func TestConcurrentDefaultIsAboveTheAcceptedFleet(t *testing.T) {
	var l Limits
	if err := l.withDefaults(); err != nil {
		t.Fatal(err)
	}
	if l.Concurrent != 256 || l.PerPrincipal != 8 {
		t.Errorf("defaults: concurrent %d, per principal %d, want 256 and 8", l.Concurrent, l.PerPrincipal)
	}
	if l.Concurrent < 2*100 {
		t.Errorf("concurrent %d is not at least twice decision 19's 100 principals", l.Concurrent)
	}
}

// A request that finds the relay at its limit waits a moment for a place
// instead of being sent away for a second or more (slots.acquire, decision 88).
func TestAcquireWaitsForARelease(t *testing.T) {
	var s slots
	if ref := s.take("a", 8, 1, "requests in flight"); ref != nil {
		t.Fatal(ref)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		s.release("a")
	}()
	start := time.Now()
	if ref := s.acquire(t.Context(), t.Context(), "b", 8, 1, "requests in flight", 5*time.Second); ref != nil {
		t.Fatalf("a request that waited for a release was refused: %v", ref)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("it took %v to get a place that was free after 20 ms", d)
	}
}

func TestAcquireRefusesWhenNoPlaceFrees(t *testing.T) {
	var s slots
	s.take("a", 8, 1, "requests in flight")
	start := time.Now()
	ref := s.acquire(t.Context(), t.Context(), "b", 8, 1, "requests in flight", 50*time.Millisecond)
	if ref == nil || ref.status != http.StatusServiceUnavailable || ref.body.Code != wire.CodeBusy || ref.retry != retryBusy {
		t.Fatalf("after the wait: %+v, want 503 %s with Retry-After %d", ref, wire.CodeBusy, retryBusy)
	}
	if d := time.Since(start); d < 50*time.Millisecond {
		t.Errorf("refused after %v, before the wait of 50ms was up", d)
	}
}

// The principal's own bound, a client that has gone and a relay that is
// closing are answered at once, not after the wait.
func TestAcquireDoesNotWaitWhenWaitingCannotHelp(t *testing.T) {
	var s slots
	s.take("a", 1, 1, "requests in flight")
	gone, cancelGone := context.WithCancel(t.Context())
	cancelGone()
	closing, cancelClosing := context.WithCancel(t.Context())
	cancelClosing()
	for name, c := range map[string]struct {
		principal string
		ctx, quit context.Context
		status    int
	}{
		"the principal's own bound": {"a", t.Context(), t.Context(), http.StatusTooManyRequests},
		"a client that has gone":    {"b", gone, t.Context(), http.StatusServiceUnavailable},
		"a relay that is closing":   {"b", t.Context(), closing, http.StatusServiceUnavailable},
	} {
		start := time.Now()
		ref := s.acquire(c.ctx, c.quit, c.principal, 1, 1, "requests in flight", 10*time.Second)
		if ref == nil || ref.status != c.status {
			t.Errorf("%s: %+v, want %d", name, ref, c.status)
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("%s: answered after %v, want at once", name, d)
		}
	}
}

// The case the wait is for: a burst of 100 senders against a limit of 10, each
// holding its place briefly. With no wait most are refused; with a wait none is,
// and the limit is never exceeded.
func TestAcquireAbsorbsABurst(t *testing.T) {
	const senders, limit = 100, 10
	run := func(wait time.Duration) (refused int) {
		var (
			s        slots
			mu       sync.Mutex
			held, hi int
			wg       sync.WaitGroup
			start    = make(chan struct{})
			out      = make(chan bool, senders)
		)
		for i := range senders {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				p := fmt.Sprintf("p%d", i)
				if ref := s.acquire(t.Context(), t.Context(), p, 8, limit, "requests in flight", wait); ref != nil {
					out <- true
					return
				}
				mu.Lock()
				held++
				hi = max(hi, held)
				mu.Unlock()
				time.Sleep(5 * time.Millisecond)
				mu.Lock()
				held--
				mu.Unlock()
				s.release(p)
				out <- false
			}()
		}
		close(start)
		wg.Wait()
		close(out)
		for r := range out {
			if r {
				refused++
			}
		}
		if hi > limit {
			t.Errorf("wait %v: %d held at once, over the limit of %d", wait, hi, limit)
		}
		return refused
	}
	if n := run(0); n == 0 {
		t.Errorf("without a wait nobody was refused: the test does not show what the wait is for")
	}
	if n := run(5 * time.Second); n != 0 {
		t.Errorf("with a wait of 5 s, %d of %d were refused", n, senders)
	}
}

// Serve after Close returns nil, as it does after serving, and closes the listener it was
// given, as it does then: the caller's listener is not left open and unserved.
func TestServeAfterCloseClosesTheListener(t *testing.T) {
	cfg := testConfig(t)
	cfg.tls = &tls.Config{}
	s := start(t, cfg)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Serve(ln); err != nil {
		t.Fatalf("Serve after Close = %v, want nil", err)
	}
	if err := ln.Close(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("Close of the listener Serve was given = %v, want net.ErrClosed: Serve left it open", err)
	}
}

// The relay's own read timeout firing on a slow upload is a condition that passes,
// not a malformed request: 408 request_timeout, which a client retries, and not a
// 400, which is permanent to every client (decision 20). It is so whether or not the
// upload declared its length: readSized, which holds a body of the declared size once,
// has a path of its own for one that did (A7 second reader, Y-136: a read deadline
// there answered as a truncated body, 400, and no test sent a slow body with a length).
func TestASlowUploadCutByTheReadTimeoutIs408(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := httptest.NewUnstartedServer(s.Handler())
	ts.Config.ReadTimeout = 300 * time.Millisecond
	ts.StartTLS()
	t.Cleanup(ts.Close)

	for _, c := range []struct {
		name     string
		declared int64 // the Content-Length the request sends; -1 for none (chunked)
	}{
		{"a body with no declared length", -1},
		{"a body with a declared length it does not reach", 1000},
	} {
		t.Run(c.name, func(t *testing.T) {
			pr, pw := io.Pipe()
			t.Cleanup(func() { pw.Close() })
			go func() { pw.Write(make([]byte, 20)) }() // a few bytes of a body that never completes
			ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+appendPath(testTopic), pr)
			if err != nil {
				t.Fatal(err)
			}
			req.ContentLength = c.declared // a pipe has none of its own: this puts the Content-Length on the wire
			req.Header.Set("Test-Principal", "edge")
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatalf("no answer: %v", err)
			}
			defer resp.Body.Close()
			out, _ := io.ReadAll(resp.Body)
			e, err := wire.DecodeError(out)
			if resp.StatusCode != 408 || err != nil || e.Code != wire.CodeRequestTimeout {
				t.Fatalf("a body cut by the read timeout: %d %s, want 408 %s", resp.StatusCode, out, wire.CodeRequestTimeout)
			}
		})
	}
}

// A body that cannot be read for any other reason is still a 400.
func TestAnUnreadableBodyThatIsNotATimeoutIsStill400(t *testing.T) {
	c := &call{w: httptest.NewRecorder(), r: &http.Request{Body: io.NopCloser(brokenBody{})}}
	_, err := c.readBody(1 << 20)
	var ref *refusal
	if !errors.As(err, &ref) || ref.status != http.StatusBadRequest || ref.body.Code != wire.CodeMalformed {
		t.Fatalf("a body that fails to read: %v, want 400 %s", err, wire.CodeMalformed)
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("connection reset by peer") }

// Serve that refuses to start for want of a TLS configuration closes the listener it
// was given, as it does on every other path that returns, so the caller's listener is
// not left open and unserved.
func TestServeWithoutATLSConfigurationClosesTheListener(t *testing.T) {
	s := start(t, testConfig(t))
	s.cfg.tls = nil
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Serve(ln); !errors.Is(err, ErrConfig) {
		t.Fatalf("Serve without a TLS configuration = %v", err)
	}
	if err := ln.Close(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("Close of the listener Serve was given = %v, want net.ErrClosed: Serve left it open", err)
	}
}
