package server

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// keyed is a relay that authenticates as a real one does: by Keys and Rules,
// served by Serve. Nothing in it is a fake but the clock.
type keyed struct {
	t               testing.TB
	s               *Server
	auth            *Keys
	rules           *Rules
	relay           *keystest.Relay
	dir, root, addr string
	clock           *fakeClock
	log             *keystest.Buffer
}

// everything is the access entry of a principal that may do all there is to
// do with the test topic.
const everything = `{"append":["events"],"read":["events"],"consume":{"events":["*"]},"protect":true,"reset":["events"]}`

func startKeyed(t testing.TB, rules string, edit func(*Config, *KeysConfig)) *keyed {
	t.Helper()
	k := &keyed{t: t, dir: t.TempDir(), root: filepath.Join(t.TempDir(), "root"), clock: newFakeClock(), log: &keystest.Buffer{}}
	k.relay = keystest.NewRelay(k.dir)
	keystest.WriteAccess(k.access(), rules)
	kc := KeysConfig{Root: k.root, KeyFile: k.relay.KeyFile, Grace: time.Hour, now: k.clock.Now}
	cfg := Config{
		Root:   k.root,
		Topics: []Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Logger: slog.New(slog.NewTextHandler(k.log, nil)),
		now:    k.clock.Now,
	}
	if edit != nil {
		edit(&cfg, &kc)
	}
	var err error
	if k.auth, err = OpenKeys(kc); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(k.auth.Close)
	if k.rules, err = LoadRules(k.access()); err != nil {
		t.Fatal(err)
	}
	cfg.Authenticator, cfg.Authorizer = k.auth, k.rules
	k.s = start(t, cfg)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	k.addr = ln.Addr().String()
	done := make(chan error, 1)
	go func() { done <- k.s.Serve(ln) }()
	t.Cleanup(func() {
		k.s.Close()
		if err := <-done; err != nil {
			t.Errorf("Serve returned %v", err)
		}
	})
	return k
}

func (k *keyed) access() string { return filepath.Join(k.dir, "access.json") }

// operator is the bindings as the operator's command opens them: another
// Store on the same file as the relay's.
func (k *keyed) operator() *keys.Store {
	k.t.Helper()
	s, err := keys.OpenStore(filepath.Join(k.root, stateDir), 0, k.clock.Now)
	if err != nil {
		k.t.Fatal(err)
	}
	k.t.Cleanup(s.Close)
	return s
}

// client makes a key file for a client of the relay and, unless principal is
// empty, binds its key to that principal by hand.
func (k *keyed) client(principal string) (path string, id keys.ID) {
	k.t.Helper()
	path, id = k.relay.Client(k.dir, "https://"+k.addr)
	if principal != "" {
		if err := k.operator().Bind(id, principal, "test"); err != nil {
			k.t.Fatal(err)
		}
	}
	return path, id
}

func (k *keyed) dial(path string) *client.Client {
	k.t.Helper()
	c, err := client.Dial(client.Options{Identity: path, RequestTimeout: 5 * time.Second})
	if err != nil {
		k.t.Fatal(err)
	}
	k.t.Cleanup(func() { c.Close() })
	return c
}

// token issues an enrolment token as the operator's command does.
func (k *keyed) token(principal string, ttl time.Duration) string {
	k.t.Helper()
	secret, err := k.operator().Issue(principal, "operator", ttl, nil)
	if err != nil {
		k.t.Fatal(err)
	}
	return keys.Token{Addr: k.addr, Pin: k.relay.Pin, Secret: secret}.String()
}

// certOf returns the certificate that carries a key file's key.
func certOf(t testing.TB, path string) tls.Certificate {
	t.Helper()
	f, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := keys.Certificate(f.Key)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// http returns an HTTP client that presents cert and pins the relay: for
// looking at the relay's answers as they are.
func (k *keyed) http(cert tls.Certificate, h2 bool) *http.Client {
	tr := &http.Transport{TLSClientConfig: k.relay.ClientTLS(cert), ForceAttemptHTTP2: h2}
	k.t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 10 * time.Second}
}

func (k *keyed) call(c *http.Client, method, path string, body any) (int, http.Header, []byte) {
	k.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		rd = bytes.NewReader(b)
	case string:
		rd = strings.NewReader(b)
	default:
		rd = bytes.NewReader(wire.EncodeControl(b))
	}
	req, err := http.NewRequest(method, "https://"+k.addr+path, rd)
	if err != nil {
		k.t.Fatal(err)
	}
	resp, err := c.Do(req)
	if err != nil {
		k.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, out
}

// handshake runs one TLS handshake against a listener with the server
// configuration cfg, presenting cert, and returns what the client saw and
// whether the server completed the handshake.
func handshake(t testing.TB, cfg, clientCfg *tls.Config) (saw string, completed bool) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan bool, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- false
			return
		}
		defer conn.Close()
		done <- tls.Server(conn, cfg).Handshake() == nil
	}()
	c, err := tls.Dial("tcp", ln.Addr().String(), clientCfg)
	if err != nil {
		saw = err.Error()
	} else {
		// In TLS 1.3 the client learns of the server's alert at its first read.
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := c.Read(make([]byte, 1)); err != nil {
			saw = err.Error()
		}
		c.Close()
	}
	return saw, <-done
}

// T23, the oracle test. A client with no private key at all can still show
// the relay a certificate that carries someone else's public key. It must not
// be able to tell, from how the relay refuses it, whether that key is
// enrolled.
//
// The positive control comes first: the same probe against a configuration
// that tests membership inside the handshake must see two different refusals.
// If it does not, the probe is blind and the test proves nothing.
func TestAForgedCertificateDoesNotRevealEnrolment(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	_, enrolled := k.client("edge-07")
	_, stranger := keystest.NewCert()
	probe := func(cfg *tls.Config, victim keys.ID) (string, bool) {
		return handshake(t, cfg, k.relay.ClientTLS(keystest.Forged(victim)))
	}

	vulnerable := k.auth.TLSConfig()
	vulnerable.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		key, err := keys.PeerKey(rawCerts)
		if err != nil {
			return err
		}
		if _, ok, _ := k.auth.store.Find(key); !ok {
			return errors.New("not enrolled")
		}
		return nil
	}
	controlEnrolled, _ := probe(vulnerable, enrolled)
	controlStranger, _ := probe(vulnerable, stranger)
	t.Logf("control, membership in the handshake: enrolled %q, unenrolled %q", controlEnrolled, controlStranger)
	if controlEnrolled == controlStranger {
		t.Fatalf("the positive control did not reproduce the oracle (both %q): this test proves nothing", controlEnrolled)
	}

	gotEnrolled, doneEnrolled := probe(k.auth.TLSConfig(), enrolled)
	gotStranger, doneStranger := probe(k.auth.TLSConfig(), stranger)
	t.Logf("the relay's configuration: enrolled %q, unenrolled %q", gotEnrolled, gotStranger)
	if doneEnrolled || doneStranger {
		t.Fatal("a forged certificate completed a handshake")
	}
	if gotEnrolled == "" || gotEnrolled != gotStranger {
		t.Fatalf("the two refusals can be told apart:\n  enrolled   %q\n  unenrolled %q", gotEnrolled, gotStranger)
	}
	// And a key the client does hold completes the handshake, enrolled or
	// not: the refusal of an unenrolled one comes after, as a 401.
	cert, _ := keystest.NewCert()
	if saw, done := handshake(t, k.auth.TLSConfig(), k.relay.ClientTLS(cert)); !done {
		t.Fatalf("a well-formed, unenrolled key did not complete the handshake: %s", saw)
	}
}

// The reason membership is checked after the handshake and not in
// VerifyConnection: Go runs VerifyConnection, like VerifyPeerCertificate,
// before it has checked that the client holds the key. This measures it, so
// that the design rests on what this Go does and not on what was read once.
func TestVerifyConnectionRunsBeforeProofOfPossession(t *testing.T) {
	k := startKeyed(t, `{}`, nil)
	var (
		mu    sync.Mutex
		fired []string
	)
	note := func(s string) { mu.Lock(); fired = append(fired, s); mu.Unlock() }
	cfg := k.auth.TLSConfig()
	cfg.VerifyPeerCertificate = func([][]byte, [][]*x509.Certificate) error { note("VerifyPeerCertificate"); return nil }
	cfg.VerifyConnection = func(tls.ConnectionState) error { note("VerifyConnection"); return nil }
	_, victim := keystest.NewCert()
	if _, completed := handshake(t, cfg, k.relay.ClientTLS(keystest.Forged(victim))); completed {
		t.Fatal("a forged certificate completed a handshake")
	}
	mu.Lock()
	defer mu.Unlock()
	t.Logf("callbacks before the handshake failed: %v", fired)
	if !slices.Contains(fired, "VerifyPeerCertificate") {
		t.Fatal("VerifyPeerCertificate did not run: the probe is not reaching the certificate")
	}
	if !slices.Contains(fired, "VerifyConnection") {
		t.Skip("VerifyConnection no longer runs before proof of possession: the premise of keys.WellFormed has changed and should be looked at again")
	}
}

// T23: the invariants of the relay's TLS configuration, each of which, if
// changed, brings back a fault this design was made to avoid.
func TestTheTLSConfigurationInvariants(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	cfg := k.auth.TLSConfig()
	if cfg.MinVersion != tls.VersionTLS13 {
		t.Error("TLS below 1.3 is allowed")
	}
	if cfg.ClientAuth != tls.RequireAnyClientCert {
		t.Errorf("ClientAuth is %v: a client must present a key, and no authority can vouch for one", cfg.ClientAuth)
	}
	if !cfg.SessionTicketsDisabled {
		t.Error("session tickets are on: a resumed session proves no key on its connection")
	}
	if cfg.VerifyConnection != nil {
		t.Error("VerifyConnection is set: whatever it tests, it tests before proof of possession")
	}
	if cfg.InsecureSkipVerify || cfg.ClientCAs != nil {
		t.Error("the relay's configuration has client-side or authority settings")
	}
	// The handshake check judges shape, not identity: it accepts an enrolled
	// key and a key nobody has seen alike.
	path, _ := k.client("edge-07")
	stranger, _ := keystest.NewCert()
	if cfg.VerifyPeerCertificate == nil ||
		cfg.VerifyPeerCertificate(certOf(t, path).Certificate, nil) != nil ||
		cfg.VerifyPeerCertificate(stranger.Certificate, nil) != nil {
		t.Error("VerifyPeerCertificate is missing, or refuses a well-formed certificate")
	}
	if cfg.VerifyPeerCertificate(nil, nil) == nil {
		t.Error("VerifyPeerCertificate accepts no certificate at all")
	}
	if got, err := cfg.GetCertificate(&tls.ClientHelloInfo{}); err != nil {
		t.Errorf("GetCertificate: %v", err)
	} else if key, err := keys.PeerKey(got.Certificate); err != nil || key != k.relay.Pin {
		t.Errorf("the relay does not present its key: %v", err)
	}
	if k.auth.Pin() != k.relay.Pin.String() {
		t.Errorf("Pin = %s", k.auth.Pin())
	}

	// As served: no TLS 1.2, no client without a certificate, no resumption.
	cert := certOf(t, path)
	old := k.relay.ClientTLS(cert)
	old.MinVersion, old.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
	if c, err := tls.Dial("tcp", k.addr, old); err == nil {
		c.Close()
		t.Error("a TLS 1.2 handshake completed")
	}
	bare := k.relay.ClientTLS(cert)
	bare.Certificates = nil
	if c, err := tls.Dial("tcp", k.addr, bare); err == nil {
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := c.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("a client with no certificate was not refused: %v", err)
		}
		c.Close()
	}
	resuming := k.relay.ClientTLS(cert)
	resuming.ClientSessionCache = tls.NewLRUClientSessionCache(4)
	for i := range 3 {
		c, err := tls.Dial("tcp", k.addr, resuming)
		if err != nil {
			t.Fatal(err)
		}
		// A request, so that any ticket the relay sent has been read.
		fmt.Fprintf(c, "GET /v1/topics HTTP/1.1\r\nHost: relay\r\n\r\n")
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := c.Read(make([]byte, 1)); err != nil {
			t.Fatal(err)
		}
		if c.ConnectionState().DidResume {
			t.Errorf("connection %d resumed a session", i)
		}
		c.Close()
	}
}

var (
	appendBody = encoded(sid(1), 1, 1)
	streamHex  = fmt.Sprintf("%x", sid(1))
)

// accessRoutes is every route that names a topic, as a request that reaches its
// handler, with the principals of TestAccessRulesPerOperation that the access
// file in that test allows it. A route registered in http.go is to be added
// here: the access rules and the order of the Authorizer and the topic lookup
// (TestTheAuthorizerIsAskedBeforeTheTopicIsLookedUp) are both held to this list,
// and TestEveryRouteThatNamesATopicIsInAccessRoutes fails for a route that is
// missing from it.
var accessRoutes = []struct {
	method, path string
	body         any
	allowed      string
}{
	{"POST", base + "/append", appendBody, "writer fixer root"},
	{"GET", base + "/streams", nil, "writer fixer root"},
	{"GET", base + "/records?from=1", nil, "reader worker keeper root"},
	{"GET", base + "/records?from=1&consumer=billing", nil, "worker keeper root"}, // refused for the lease, not the rules
	{"GET", base + "/head", nil, "reader worker keeper root"},
	{"GET", base + "/stat", nil, "reader worker keeper root"},
	{"GET", base + "/offset?time=0", nil, "reader worker keeper root"},
	{"GET", base + "/consumers", nil, "reader worker keeper root"},
	{"POST", base + "/streams/" + streamHex + "/reset", wire.ResetRequest{To: new(uint64(0)), Reason: "test"}, "fixer root"},
	{"POST", base + "/consumers/billing", wire.RegisterRequest{}, "worker keeper root"},
	{"POST", base + "/consumers/billing", wire.RegisterRequest{Protect: true}, "keeper root"},
	{"POST", base + "/consumers/job-7", wire.RegisterRequest{}, "worker keeper root"},
	{"POST", base + "/consumers/job", wire.RegisterRequest{}, "keeper root"},
	{"POST", base + "/consumers/xjob-7", wire.RegisterRequest{}, "keeper root"}, // contains job-, does not start with it
	{"POST", base + "/consumers/other", wire.RegisterRequest{}, "keeper root"},
	{"POST", base + "/consumers/billing/lease", wire.LeaseRequest{}, "worker keeper root"},
	{"POST", base + "/consumers/billing/lease", wire.LeaseRequest{Protect: wire.ProtectOn}, "keeper root"},
	{"POST", base + "/consumers/other/lease", wire.LeaseRequest{}, "keeper root"},
	{"PUT", base + "/consumers/billing/offset", wire.CommitRequest{Next: u64(1)}, "worker keeper root"},
	{"DELETE", base + "/consumers/billing", nil, "worker keeper root"},
	// A topic that does not exist is forbidden like one that does, to all but
	// a principal allowed every topic, who is told it is not there.
	{"GET", "/v1/topics/nosuch/head", nil, "root"},
	{"POST", "/v1/topics/nosuch/append", appendBody, "root"},
	// The rules are asked before the topic is looked up on the consumer
	// routes too, or a principal with no rights could tell which topics exist.
	{"PUT", "/v1/topics/nosuch/consumers/billing/offset", wire.CommitRequest{Next: u64(1)}, "root"},
	{"POST", "/v1/topics/nosuch/consumers/billing", wire.RegisterRequest{}, "root"},
	{"DELETE", "/v1/topics/nosuch/consumers/billing", nil, "root"},
	// And before a commit's body is read: a body that is not a control
	// message is 400 to a principal the rules allow, 403 to any other.
	{"PUT", base + "/consumers/billing/offset", "not a control message", "worker keeper root"},
}

// T23: who may do what, operation by operation, through the relay as served.
// Each route is tried by every principal; it must be 403 for exactly those
// the access file does not allow, and 401 for a key that is not enrolled.
//
// "taker" has consume and no read: consume does not imply read (userguide,
// decision 77), so it may use no consumer route and read no record.
func TestAccessRulesPerOperation(t *testing.T) {
	k := startKeyed(t, `{
		"writer":  {"append":["events"]},
		"reader":  {"read":["events"]},
		"worker":  {"read":["events"],"consume":{"events":["billing","job-*"]}},
		"keeper":  {"read":["events"],"consume":{"events":["*"]},"protect":true},
		"taker":   {"consume":{"events":["*"]},"protect":true},
		"fixer":   {"append":["events"],"reset":["events"]},
		"root":    {"append":["*"],"read":["*"],"consume":{"*":["*"]},"protect":true,"reset":["*"]},
		"nothing": {}
	}`, nil)
	principals := []string{"writer", "reader", "worker", "keeper", "taker", "fixer", "root", "nothing", "absent"}
	clients := map[string]*http.Client{}
	for _, p := range principals {
		path, _ := k.client(p) // "absent" is enrolled and has no entry in the access file
		clients[p] = k.http(certOf(t, path), true)
	}
	for _, route := range accessRoutes {
		for _, p := range principals {
			status, _, body := k.call(clients[p], route.method, route.path, route.body)
			allowed := slices.Contains(strings.Fields(route.allowed), p)
			if status == 401 || (status == 403) == allowed {
				t.Errorf("%s %s (%v) as %s: %d %s; allowed is %v", route.method, route.path, route.body, p, status, body, allowed)
			}
		}
	}
	// The topics a principal is shown are those it may append to or read.
	for p, want := range map[string]string{"writer": "[events]", "reader": "[events]", "keeper": "[events]", "taker": "[]", "root": "[events]", "nothing": "[]", "absent": "[]"} {
		status, _, body := k.call(clients[p], "GET", "/v1/topics", nil)
		got, err := wire.DecodeControl[wire.TopicsResponse](body)
		if status != 200 || err != nil || fmt.Sprint(got.Topics) != want {
			t.Errorf("topics as %s: %d %s, want %s", p, status, body, want)
		}
	}
	// A key that is not enrolled is 401 on every route, known or not.
	cert, _ := keystest.NewCert()
	for _, path := range []string{base + "/head", "/v1/topics", "/v1/keys/rotate", "/nothing", "/v1/topics/nosuch/head"} {
		if status, _, body := k.call(k.http(cert, true), "GET", path, nil); status != 401 {
			t.Errorf("GET %s with a key that is not enrolled: %d %s", path, status, body)
		}
	}
}

// The access rules themselves, question by question.
func TestRulesAnswerEachQuestion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.json")
	keystest.WriteAccess(path, `{
		"edge": {"append":["events","audit"],"reset":["events"]},
		"app":  {"read":["events"],"consume":{"events":["billing","job-*"],"audit":["*"]}},
		"ops":  {"read":["*"],"consume":{"*":["ops-*"]},"protect":true},
		"taker": {"consume":{"events":["*"],"*":["*"]},"protect":true}
	}`)
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		a    Access
		want bool
	}{
		{Access{Principal: "edge", Topic: "events", Op: OpAppend}, true},
		{Access{Principal: "edge", Topic: "audit", Op: OpAppend}, true},
		{Access{Principal: "edge", Topic: "other", Op: OpAppend}, false},
		{Access{Principal: "edge", Topic: "events", Op: OpRead}, false},
		{Access{Principal: "edge", Topic: "events", Op: OpReset}, true},
		{Access{Principal: "edge", Topic: "audit", Op: OpReset}, false},
		{Access{Principal: "edge", Topic: "events", Op: OpConsume, Consumer: "billing"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpRead}, true},
		{Access{Principal: "app", Topic: "audit", Op: OpRead}, false},
		{Access{Principal: "app", Topic: "events", Op: OpAppend}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "billing"}, true},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "billing2"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "bill"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "job-"}, true},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "job-17"}, true},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "job"}, false},
		// A7 second reader, Y-53: the pattern is a prefix of the name, not something the name contains.
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "xjob-1"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "my-job-17"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "xjob-"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "bjob-"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "xbilling"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "job-job-"}, true}, // it does start with the prefix
		{Access{Principal: "ops", Topic: "anything", Op: OpConsume, Consumer: "x-ops-1"}, false},
		{Access{Principal: "app", Topic: "audit", Op: OpConsume, Consumer: "anything"}, false}, // listed under consume, but no read on audit
		{Access{Principal: "app", Topic: "other", Op: OpConsume, Consumer: "billing"}, false},
		{Access{Principal: "app", Topic: "events", Op: OpConsume, Consumer: "billing", Protect: true}, false},
		{Access{Principal: "ops", Topic: "anything", Op: OpRead}, true},
		{Access{Principal: "ops", Topic: "anything", Op: OpAppend}, false},
		{Access{Principal: "ops", Topic: "anything", Op: OpConsume, Consumer: "ops-1", Protect: true}, true},
		{Access{Principal: "ops", Topic: "anything", Op: OpConsume, Consumer: "billing"}, false},
		// Consume names a consumer and does not imply read: without read on the topic the answer is no.
		{Access{Principal: "taker", Topic: "events", Op: OpConsume, Consumer: "billing"}, false},
		{Access{Principal: "taker", Topic: "other", Op: OpConsume, Consumer: "billing", Protect: true}, false},
		{Access{Principal: "nobody", Topic: "events", Op: OpRead}, false},
		{Access{Principal: "", Topic: "events", Op: OpRead}, false},
		{Access{Principal: "ops", Topic: "events"}, false}, // no operation
		{Access{Principal: "ops", Topic: "events", Op: Operation(99)}, false},
	} {
		if got := rules.Authorize(c.a); got != c.want {
			t.Errorf("%+v = %v", c.a, got)
		}
	}
}

// An access file that cannot be used is refused whole, and on a reload the
// rules in force stay as they were: a typing mistake neither opens the relay
// nor closes it.
// The cap on an access file is 4 MiB: one byte more is refused for its size,
// and the rules in force stay as they were.
func TestAnAccessFileOverFourMiBIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.json")
	keystest.WriteAccess(path, `{"edge":{"append":["events"]}}`)
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	const limit = 4 << 20
	for _, size := range []int{limit, limit + 1} {
		if err := os.WriteFile(path, bytes.Repeat([]byte(" "), size), 0o600); err != nil {
			t.Fatal(err)
		}
		err := rules.Reload()
		if !errors.Is(err, ErrConfig) {
			t.Fatalf("an access file of %d bytes: Reload = %v", size, err)
		}
		if got := strings.Contains(err.Error(), "it cannot be read, or is over 4194304 bytes"); got != (size > limit) {
			t.Errorf("an access file of %d bytes: %v", size, err)
		}
		if !rules.Authorize(Access{Principal: "edge", Topic: "events", Op: OpAppend}) {
			t.Fatalf("an access file of %d bytes changed the rules in force", size)
		}
	}
}

func TestAnAccessFileIsStrict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.json")
	keystest.WriteAccess(path, `{"edge":{"append":["events"]}}`)
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	allowed := func() bool { return rules.Authorize(Access{Principal: "edge", Topic: "events", Op: OpAppend}) }
	for name, content := range map[string]string{
		"not JSON":                 `principals`,
		"another version":          `{"version":2,"principals":{}}`,
		"no version":               `{"principals":{}}`,
		"an unknown field":         `{"version":1,"principals":{},"default":"allow"}`,
		"an unknown entry field":   `{"version":1,"principals":{"edge":{"admin":true}}}`,
		"a principal twice":        `{"version":1,"principals":{"edge":{"append":["events"]},"edge":{"append":["*"]}}}`,
		"a field twice":            `{"version":1,"principals":{"edge":{"append":["events"],"append":["*"]}}}`,
		"a bad principal":          `{"version":1,"principals":{"Edge":{}}}`,
		"a bad topic":              `{"version":1,"principals":{"edge":{"read":["Events"]}}}`,
		"a topic pattern":          `{"version":1,"principals":{"edge":{"read":["ev*"]}}}`,
		"a bad consume topic":      `{"version":1,"principals":{"edge":{"consume":{"a b":["x"]}}}}`,
		"an empty consumer":        `{"version":1,"principals":{"edge":{"consume":{"events":[""]}}}}`,
		"a star inside a consumer": `{"version":1,"principals":{"edge":{"consume":{"events":["a*b"]}}}}`,
		"two stars":                `{"version":1,"principals":{"edge":{"consume":{"events":["a**"]}}}}`,
		"a reserved consumer":      `{"version":1,"principals":{"edge":{"consume":{"events":["_x*"]}}}}`,
		"bytes after":              `{"version":1,"principals":{}} {}`,
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := rules.Reload(); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: Reload = %v", name, err)
		}
		if !allowed() {
			t.Fatalf("%s: the failed reload changed the rules in force", name)
		}
		if _, err := LoadRules(path); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: LoadRules = %v", name, err)
		}
	}
	// Whoever can write the file can grant itself anything.
	keystest.WriteAccess(path, `{}`)
	for _, mode := range []os.FileMode{0o620, 0o602, 0o666} {
		os.Chmod(path, mode)
		if err := rules.Reload(); !errors.Is(err, ErrConfig) {
			t.Errorf("mode %v: Reload = %v", mode, err)
		}
	}
	os.Chmod(path, 0o644) // readable by others is the operator's choice
	if err := rules.Reload(); err != nil || allowed() {
		t.Fatalf("a good reload: %v, still allowed %v", err, allowed())
	}
	os.Remove(path)
	if err := rules.Reload(); !errors.Is(err, ErrConfig) || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
	if _, err := LoadRules(dir); !errors.Is(err, ErrConfig) {
		t.Errorf("a directory: %v", err)
	}
}

// T23: revocation without a restart, both ways there are to revoke. A changed
// access file is in force after Reload; a removed binding is in force on the
// key's next request, with nothing reloaded. The client and its connection
// are the same throughout.
func TestRevocationNeedsNoRestart(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`,"edge-08":`+everything+`}`, nil)
	path7, id7 := k.client("edge-07")
	path8, _ := k.client("edge-08")
	c7, c8 := k.dial(path7), k.dial(path8)
	appendOne := func(c *client.Client, seq uint64) error {
		_, err := c.Stream(testTopic, sid(byte(seq))).Append(testCtx(t), 1, []client.StreamRecord{{Payload: []byte("x")}})
		return err
	}
	status := func(err error) int {
		var se *client.StatusError
		if errors.As(err, &se) {
			return se.Status
		}
		return 0
	}
	for i, c := range []*client.Client{c7, c8} {
		if err := appendOne(c, uint64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	// The access file loses edge-07's right to append. Until Reload, nothing changes.
	keystest.WriteAccess(k.access(), `{"edge-07":{"read":["events"]},"edge-08":`+everything+`}`)
	if err := appendOne(c7, 3); err != nil {
		t.Fatalf("before Reload: %v", err)
	}
	if err := k.rules.Reload(); err != nil {
		t.Fatal(err)
	}
	if err := appendOne(c7, 4); status(err) != 403 {
		t.Fatalf("after Reload, an append by edge-07: %v", err)
	}
	if _, err := c7.Reader(testTopic).Head(); err != nil {
		t.Fatalf("after Reload, a read by edge-07: %v", err)
	}
	if err := appendOne(c8, 5); err != nil {
		t.Fatalf("after Reload, edge-08: %v", err)
	}
	// The operator revokes edge-07's key. No reload: its next request is refused.
	if n, err := k.operator().Revoke(id7.String()); err != nil || n != 1 {
		t.Fatalf("Revoke = %d, %v", n, err)
	}
	if _, err := c7.Reader(testTopic).Head(); status(err) != 401 {
		t.Fatalf("after its key was revoked, edge-07: %v", err)
	}
	if err := appendOne(c8, 6); err != nil {
		t.Fatalf("after another's key was revoked, edge-08: %v", err)
	}
	// Revoking the principal does the same for every key it has.
	if _, err := k.operator().Revoke("edge-08"); err != nil {
		t.Fatal(err)
	}
	if err := appendOne(c8, 7); status(err) != 401 {
		t.Fatalf("after the principal was revoked, edge-08: %v", err)
	}
	// Stored: the two at the start, edge-07's before the reload, and edge-08's two after.
	if head := k.s.Stat().Topics[testTopic].Log.Head; head != 5 {
		t.Fatalf("%d records stored, want the 5 that were allowed", head)
	}
}

// T23: a key that is not enrolled gets one answer whatever its history, and
// leaves a trace under the budget: one line a minute however many requests,
// with the count of those held back. Its connection is not kept.
func TestUnenrolledKeysAreRefusedAlikeAndLoggedUnderABudget(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	stranger, strangerID := keystest.NewCert()
	revokedPath, revokedID := k.client("edge-07")
	retiredPath, _ := k.client("edge-07")
	// One key is revoked, and one was retired by a rotation an hour ago.
	if _, err := k.operator().Revoke(revokedID.String()); err != nil {
		t.Fatal(err)
	}
	retired := certOf(t, retiredPath)
	if err := client.Rotate(testCtx(t), retiredPath); err != nil {
		t.Fatal(err)
	}
	k.clock.Advance(3600)
	k.log.Reset()

	answer := func(c *http.Client) string {
		status, h, body := k.call(c, "GET", base+"/head", nil)
		h.Del("Date")
		return fmt.Sprint(status, h, string(body))
	}
	want := answer(k.http(stranger, false))
	if !strings.Contains(want, "401") || !strings.Contains(want, "unauthenticated") {
		t.Fatalf("a key that was never enrolled: %s", want)
	}
	for name, cert := range map[string]tls.Certificate{"revoked": certOf(t, revokedPath), "retired": retired} {
		if got := answer(k.http(cert, false)); got != want {
			t.Fatalf("a %s key is answered\n%s\nand one never enrolled\n%s", name, got, want)
		}
	}
	// Control: the probe does see an enrolled key differently.
	live, _ := k.client("edge-07")
	if got := answer(k.http(certOf(t, live), false)); got == want || !strings.Contains(got, "200") {
		t.Fatalf("control: an enrolled key is answered %s", got)
	}

	// The budget.
	c := k.http(stranger, true)
	for range 40 {
		answer(c)
	}
	lines := strings.Count(k.log.String(), "kind=unauthenticated")
	if lines != 1 || !strings.Contains(k.log.String(), strangerID.String()) {
		t.Fatalf("43 refusals logged as %d lines:\n%s", lines, k.log.String())
	}
	k.log.Reset()
	k.clock.Advance(60)
	answer(c)
	// The retired key's one request is held back under its principal's own line (kind=key_expired).
	if !strings.Contains(k.log.String(), "held_back=41") {
		t.Fatalf("after a minute:\n%s", k.log.String())
	}
	// 44 here, and one when Rotate asked whether its new key was already known.
	if n := k.s.Stat().Refusals[wire.CodeUnauthenticated]; n != 45 {
		t.Fatalf("%d refusals counted", n)
	}
	// None of those connections is kept, though the clients kept theirs open.
	waitFor(t, "the refused connections to be closed", func() bool { return k.s.Stat().Conns <= 1 })
}

// The bindings file cannot be read: the relay says "try again" (503), not
// "you are nobody" (401), which a client would take as final (G10).
func TestUnreadableBindingsAreA503NotA401(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	path, _ := k.client("edge-07")
	c := k.http(certOf(t, path), true)
	if status, _, body := k.call(c, "GET", base+"/head", nil); status != 200 {
		t.Fatalf("before: %d %s", status, body)
	}
	bindings := filepath.Join(k.root, stateDir, "bindings")
	good, _ := os.ReadFile(bindings)
	os.Remove(bindings)
	if err := os.WriteFile(bindings, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, h, body := k.call(c, "GET", base+"/head", nil)
	if e, _ := wire.DecodeError(body); status != 503 || e.Code != wire.CodeBusy || h.Get("Retry-After") == "" {
		t.Fatalf("with unreadable bindings: %d %v %s", status, h, body)
	}
	if strings.Contains(string(body), "bindings") {
		t.Fatalf("the answer says why: %s", body)
	}
	os.Remove(bindings)
	os.WriteFile(bindings, good, 0o600)
	if status, _, body := k.call(c, "GET", base+"/head", nil); status != 200 {
		t.Fatalf("after: %d %s", status, body)
	}
}

// The bindings file is gone while the relay runs (a volume unmounted, a restore
// that left it out): 503 "try again", not 401, which a client takes as final
// (G10, decision 66). Nothing else is done to the file, so this is the removed
// state itself and not a removed-then-corrupt one.
func TestRemovedBindingsAreA503NotA401(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	path, _ := k.client("edge-07")
	c := k.http(certOf(t, path), true)
	if status, _, body := k.call(c, "GET", base+"/head", nil); status != 200 {
		t.Fatalf("before: %d %s", status, body)
	}
	bindings := filepath.Join(k.root, stateDir, "bindings")
	good, err := os.ReadFile(bindings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(bindings); err != nil {
		t.Fatal(err)
	}
	status, h, body := k.call(c, "GET", base+"/head", nil)
	if e, _ := wire.DecodeError(body); status != 503 || e.Code != wire.CodeBusy || h.Get("Retry-After") == "" {
		t.Fatalf("with the bindings removed: %d %v %s", status, h, body)
	}
	if err := os.WriteFile(bindings, good, 0o600); err != nil {
		t.Fatal(err)
	}
	if status, _, body := k.call(c, "GET", base+"/head", nil); status != 200 {
		t.Fatalf("after: %d %s", status, body)
	}
}

// T24, against the real implementation: a principal sees its own streams and
// no other's, and the topics it may use and no other.
func TestAKeyedPrincipalSeesOnlyItsOwnStreamsAndTopics(t *testing.T) {
	k := startKeyed(t, `{
		"edge-a": {"append":["events"]},
		"edge-b": {"append":["events","audit"],"read":["audit"]}
	}`, func(c *Config, _ *KeysConfig) {
		c.Topics = append(c.Topics, Topic{Name: "audit", Log: quill.Config{Retention: -1}}, Topic{Name: "private", Log: quill.Config{Retention: -1}})
	})
	pathA, _ := k.client("edge-a")
	pathB, _ := k.client("edge-b")
	a, b := k.dial(pathA), k.dial(pathB)
	ctx := testCtx(t)
	records := func(id byte, n int) []client.StreamRecord {
		out := make([]client.StreamRecord, n)
		for i := range out {
			out[i].Payload = payloadFor(sid(id), uint64(i+1))
		}
		return out
	}
	// The two use the same stream ID: the streams are still two.
	if _, err := a.Stream(testTopic, sid(1)).Append(ctx, 1, records(1, 3)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Stream(testTopic, sid(1)).Append(ctx, 1, records(1, 5)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Stream(testTopic, sid(2)).Append(ctx, 1, records(2, 1)); err != nil {
		t.Fatal(err)
	}
	if st, err := a.Stream(testTopic, sid(1)).State(ctx); err != nil || st.HWM != 3 {
		t.Fatalf("edge-a's stream: %+v, %v", st, err)
	}
	if st, err := b.Stream(testTopic, sid(1)).State(ctx); err != nil || st.HWM != 5 {
		t.Fatalf("edge-b's stream: %+v, %v", st, err)
	}
	if st, err := a.Stream(testTopic, sid(2)).State(ctx); err != nil || st.Known {
		t.Fatalf("edge-a sees edge-b's stream: %+v, %v", st, err)
	}
	// The whole list, as the relay gives it.
	ha := k.http(certOf(t, pathA), true)
	_, _, body := k.call(ha, "GET", base+"/streams", nil)
	list, err := wire.DecodeControl[wire.StreamsResponse](body)
	if err != nil || len(list.Streams) != 1 || list.Streams[0].HWM != 3 {
		t.Fatalf("edge-a's streams: %s", body)
	}
	// Topics.
	if topics, err := a.Topics(); err != nil || fmt.Sprint(topics) != "[events]" {
		t.Fatalf("edge-a's topics: %v, %v", topics, err)
	}
	if topics, err := b.Topics(); err != nil || fmt.Sprint(topics) != "[audit events]" {
		t.Fatalf("edge-b's topics: %v, %v", topics, err)
	}
	// A topic a principal may not use is the same to it whether it exists or not.
	statusOf := func(topic string) string {
		status, h, body := k.call(ha, "GET", "/v1/topics/"+topic+"/head", nil)
		h.Del("Date")
		return fmt.Sprint(status, h, string(body))
	}
	if exists, not := statusOf("private"), statusOf("nosuch"); exists != not || !strings.Contains(exists, "403") {
		t.Fatalf("a forbidden topic that exists:\n%s\nand one that does not:\n%s", exists, not)
	}
	// The principal in the stored envelope is the key's, whatever the client says.
	got := stored(t, k.root)
	if len(got) != 3 || len(got["edge-a/01ee"]) != 3 || len(got["edge-b/01ee"]) != 5 || len(got["edge-b/02ee"]) != 1 {
		t.Fatalf("stored streams: %v", got)
	}
}

// A7 second reader, Y-113 (protocol.md, Transport): the principal is taken from
// the authenticated connection and never from a header. With the real
// authenticator, a request that carries a header naming another principal is
// still the key's principal: what the key's principal may not do stays refused,
// what it may do is still done and attributed to it, and what it lists is its
// own. Each header name is a way a deployment behind a proxy might spell "who
// this is"; the relay trusts none of them.
func TestThePrincipalIsTheKeysAndNeverAHeaderTheClientSends(t *testing.T) {
	k := startKeyed(t, `{
		"edge-a": {"append":["events"]},
		"edge-b": {"append":["events"]},
		"reader": {"read":["events"]}
	}`, nil)
	pathA, _ := k.client("edge-a")
	pathB, _ := k.client("edge-b")
	pathR, _ := k.client("reader")
	ca, cb, cr := k.http(certOf(t, pathA), true), k.http(certOf(t, pathB), true), k.http(certOf(t, pathR), true)
	send := func(c *http.Client, method, path string, body []byte, header, value string) (int, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, "https://"+k.addr+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if header != "" {
			req.Header.Set(header, value)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}

	// Controls, with no header: edge-a appends and the reader may not. A relay
	// that refused everything, or one that allowed everything, would fail one.
	if status, body := send(ca, "POST", base+"/append", encoded(sid(1), 1, 1), "", ""); status != 200 {
		t.Fatalf("control: edge-a's append: %d %s", status, body)
	}
	if status, body := send(cr, "POST", base+"/append", encoded(sid(2), 1, 1), "", ""); status != 403 {
		t.Fatalf("control: the reader's append: %d %s", status, body)
	}
	want := map[string][]uint64{"edge-a/01ee": {1}}

	headers := []string{
		"X-Principal", "Principal", "X-Quill-Principal", "X-Forwarded-Principal", "X-Forwarded-User",
		"X-Remote-User", "Remote-User", "X-Authenticated-User", "X-User", "Test-Principal",
	}
	for i, h := range headers {
		// The reader names a principal that may append, and is refused as the reader.
		status, body := send(cr, "POST", base+"/append", encoded(sid(2), 1, 1), h, "edge-a")
		if e, _ := wire.DecodeError(body); status != 403 || e.Code != wire.CodeForbidden {
			t.Fatalf("%s: edge-a, sent by the reader's key: %d %s, want 403 %s", h, status, body, wire.CodeForbidden)
		}
		// edge-b names the reader, which may not append, and its own append is done, as edge-b's.
		id := sid(byte(10 + i))
		if status, body := send(cb, "POST", base+"/append", encoded(id, 1, 1), h, "reader"); status != 200 {
			t.Fatalf("%s: reader, sent by edge-b's key: %d %s, want edge-b's append to be done", h, status, body)
		}
		want[fmt.Sprintf("edge-b/%02xee", 10+i)] = []uint64{1}
		// edge-a names edge-b, and lists its own streams and not edge-b's.
		status, body = send(ca, "GET", base+"/streams", nil, h, "edge-b")
		list, err := wire.DecodeControl[wire.StreamsResponse](body)
		if status != 200 || err != nil || len(list.Streams) != 1 || list.Streams[0].ID != "01ee0000000000000000000000000000" {
			t.Fatalf("%s: edge-b, sent by edge-a's key, lists streams: %d %s, want edge-a's one stream", h, status, body)
		}
	}
	// What was stored is attributed to the keys' principals only.
	if got := stored(t, k.root); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("stored streams %v, want %v", got, want)
	}
}

// Decision 18: nothing that runs for real can use an authenticator that is
// not a key the peer proved. New refuses one outside a test binary.
func TestNewRefusesAFakeAuthenticatorOutsideATest(t *testing.T) {
	if !underTest() {
		t.Fatal("testing.Testing is false in a test")
	}
	cfg := testConfig(t)
	underTest = func() bool { return false }
	defer func() { underTest = testing.Testing }()
	if _, err := New(cfg); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "*Keys") {
		t.Fatalf("New with a fake authenticator, outside a test: %v", err)
	}
	// The real one is accepted, on its own root only.
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	auth, err := OpenKeys(KeysConfig{Root: cfg.Root, KeyFile: relay.KeyFile})
	if err != nil {
		t.Fatal(err)
	}
	defer auth.Close()
	cfg.Authenticator = auth
	s, err := New(cfg)
	if err != nil {
		t.Fatalf("New with Keys: %v", err)
	}
	s.Close()
	cfg.Root = filepath.Join(dir, "elsewhere")
	if _, err := New(cfg); !errors.Is(err, ErrConfig) {
		t.Fatalf("New with Keys opened on another root: %v", err)
	}
	// Keys needs a key file that is there.
	for name, kc := range map[string]KeysConfig{
		"no root":            {KeyFile: relay.KeyFile},
		"no key file":        {Root: dir},
		"a missing key":      {Root: dir, KeyFile: filepath.Join(dir, "none.key")},
		"a missing next key": {Root: dir, KeyFile: relay.KeyFile, NextKeyFile: filepath.Join(dir, "none.key")},
		"a negative grace":   {Root: dir, KeyFile: relay.KeyFile, Grace: -1},
	} {
		if _, err := OpenKeys(kc); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) > 3 {
		t.Errorf("OpenKeys made a key: %v", entries)
	}
}

// fakeConn is a connection from a chosen address.
type fakeConn struct {
	net.Conn
	remote net.Addr
	closed atomic.Bool
}

func (c *fakeConn) RemoteAddr() net.Addr { return c.remote }
func (c *fakeConn) Close() error         { c.closed.Store(true); return nil }

// fakeListener hands out the connections a test queued.
type fakeListener struct{ queue chan net.Conn }

func (l *fakeListener) Accept() (net.Conn, error) {
	c, ok := <-l.queue
	if !ok {
		return nil, net.ErrClosed
	}
	return c, nil
}
func (l *fakeListener) Close() error   { return nil }
func (l *fakeListener) Addr() net.Addr { return &net.TCPAddr{} }

// T11 (G9): the bound on connections from one address. An address is an IPv4
// address or an IPv6 /64.
func TestTheConnectionBoundPerAddress(t *testing.T) {
	var refused atomic.Uint64
	inner := &fakeListener{queue: make(chan net.Conn, 16)}
	l := &limitListener{Listener: inner, max: 5, perAddr: 2, authTimeout: time.Hour, refused: &refused, byAddr: map[netip.Addr]int{}}
	from := func(addr string) *fakeConn {
		return &fakeConn{remote: net.TCPAddrFromAddrPort(netip.MustParseAddrPort(addr))}
	}
	accepted := make(chan net.Conn)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			accepted <- c
		}
	}()
	defer close(inner.queue)
	// accept offers one connection and reports whether the listener kept it:
	// it either comes out of Accept or is closed.
	accept := func(addr string) (net.Conn, bool) {
		c := from(addr)
		inner.queue <- c
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
			select {
			case got := <-accepted:
				if got.(*limitConn).Conn != net.Conn(c) {
					t.Fatalf("Accept returned another connection than the one from %s", addr)
				}
				return got, true
			default:
				if c.closed.Load() {
					return nil, false
				}
			}
		}
		t.Fatalf("the connection from %s was neither kept nor closed", addr)
		return nil, false
	}
	a1, ok1 := accept("10.0.0.1:1000")
	_, ok2 := accept("10.0.0.1:1001")
	if _, ok := accept("10.0.0.1:1002"); !ok1 || !ok2 || ok {
		t.Fatalf("three from one address: %v %v %v", ok1, ok2, ok)
	}
	if _, ok := accept("10.0.0.2:1000"); !ok {
		t.Fatal("another address was refused")
	}
	// One /64 is one address; an IPv4 address written as IPv6 is that IPv4 address.
	_, v6a := accept("[2001:db8:0:1::1]:1")
	_, v6b := accept("[2001:db8:0:1:ffff::2]:1")
	if !v6a || !v6b {
		t.Fatalf("two from one /64: %v %v", v6a, v6b)
	}
	// Five are open now: the bound on all.
	if _, ok := accept("10.0.0.9:1"); ok {
		t.Fatal("a sixth connection was kept")
	}
	a1.Close()
	a1.Close() // twice is once
	if _, ok := accept("[2001:db8:0:1::3]:1"); ok {
		t.Fatal("a third from one /64 was kept")
	}
	if _, ok := accept("[::ffff:10.0.0.1]:1"); !ok {
		t.Fatal("the slot a closed connection gave back was not usable by its address")
	}
	if _, ok := accept("10.0.0.1:1003"); ok {
		t.Fatal("a third from one address, counted in both forms, was kept")
	}
	if refused.Load() != 4 {
		t.Fatalf("%d refused", refused.Load())
	}
	if l.open != 5 || len(l.byAddr) != 3 {
		t.Fatalf("open %d, addresses %v", l.open, l.byAddr)
	}
	if source("nonsense") != (netip.Addr{}) {
		t.Fatal("an unreadable address has a source")
	}
}

// T11 (G9): a connection that makes no authenticated request is closed after
// Limits.AuthTimeout, and one that does is kept.
func TestAConnectionThatDoesNotAuthenticateIsClosed(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.AuthTimeout = 300 * time.Millisecond
	})
	path, _ := k.client("edge-07")
	stranger, _ := keystest.NewCert()
	open := func(cert tls.Certificate) *tls.Conn {
		c, err := tls.Dial("tcp", k.addr, k.relay.ClientTLS(cert))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	silent, unknown, known := open(certOf(t, path)), open(stranger), open(certOf(t, path))
	// The enrolled one makes a request; the others say nothing.
	fmt.Fprintf(known, "GET /v1/topics HTTP/1.1\r\nHost: relay\r\n\r\n")
	buf := make([]byte, 4096)
	known.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, err := known.Read(buf); err != nil || !strings.HasPrefix(string(buf[:n]), "HTTP/1.1 200") {
		t.Fatalf("the authenticated request: %q, %v", buf[:n], err)
	}
	begun := time.Now()
	for name, c := range map[string]*tls.Conn{"an enrolled key that says nothing": silent, "a key that is not enrolled": unknown} {
		c.SetReadDeadline(time.Now().Add(10 * time.Second))
		if _, err := c.Read(buf); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("%s: the connection was not closed: %v", name, err)
		}
	}
	if took := time.Since(begun); took > 5*time.Second {
		t.Fatalf("closed after %v", took)
	}
	// The one that authenticated is still served, well after the timeout.
	time.Sleep(400 * time.Millisecond)
	fmt.Fprintf(known, "GET /v1/topics HTTP/1.1\r\nHost: relay\r\n\r\n")
	known.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, err := known.Read(buf); err != nil || !strings.HasPrefix(string(buf[:n]), "HTTP/1.1 200") {
		t.Fatalf("the authenticated connection, later: %q, %v", buf[:n], err)
	}
	waitFor(t, "the closed connections to be counted out", func() bool { return k.s.Stat().Conns == 1 })
}

// The relay's own key changes without locking a client out (decision 27):
// the next key is announced to authenticated clients, which keep it in their
// key files; then the relay moves to it.
func TestTheRelayKeyRotatesWithTwoPins(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	path, _ := k.client("edge-07")
	stale, _ := k.client("edge-07") // a client that makes no request until the relay has moved
	pins := func(p string) string {
		f, err := keys.Load(p)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(f.Pins)
	}
	c := k.dial(path)
	if _, err := c.Topics(); err != nil {
		t.Fatal(err)
	}
	if got := pins(path); got != fmt.Sprint([]keys.ID{k.relay.Pin}) {
		t.Fatalf("pins before any rotation: %s", got)
	}
	// 1. The next key is announced, to authenticated clients only.
	next := keystest.NewRelay(t.TempDir())
	if err := k.auth.Rekey(k.relay.KeyFile, next.KeyFile); err != nil {
		t.Fatal(err)
	}
	strangerCert, _ := keystest.NewCert()
	if _, h, _ := k.call(k.http(strangerCert, true), "GET", "/v1/topics", nil); h.Get(wire.NextPinHeader) != "" {
		t.Fatal("the next key was announced to a key that is not enrolled")
	}
	if _, h, _ := k.call(k.http(certOf(t, path), true), "GET", "/nothing", nil); h.Get(wire.NextPinHeader) != next.Pin.String() {
		t.Fatalf("the next key is not announced on every authenticated answer: %v", h)
	}
	if _, err := c.Topics(); err != nil {
		t.Fatal(err)
	}
	if got := pins(path); got != fmt.Sprint([]keys.ID{k.relay.Pin, next.Pin}) {
		t.Fatalf("pins after the announcement: %s", got)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the key file has mode %v", fi.Mode())
	}
	// 2. The relay moves to the next key.
	if err := k.auth.Rekey(next.KeyFile, ""); err != nil {
		t.Fatal(err)
	}
	if k.auth.Pin() != next.Pin.String() {
		t.Fatal("the relay did not move to its next key")
	}
	// A client that was connected before the move is still served on its old
	// connection, which proved the old key. The relay tells it, there, the key
	// it now shows to new connections: the client must not forget that key.
	if _, err := c.Topics(); err != nil {
		t.Fatalf("a connected client after the move: %v", err)
	}
	if got := pins(path); got != fmt.Sprint([]keys.ID{k.relay.Pin, next.Pin}) {
		t.Fatalf("pins of a client on a connection made before the move: %s", got)
	}
	// A client started now, from the key file, reaches the relay.
	restarted := k.dial(path)
	if _, err := restarted.Topics(); err != nil {
		t.Fatalf("a client restarted after the move: %v", err)
	}
	// It now trusts the new key alone: the old one is retired for it.
	if got := pins(path); got != fmt.Sprint([]keys.ID{next.Pin}) {
		t.Fatalf("pins after the move: %s", got)
	}
	// A client that never heard the announcement does not accept the new key,
	// and sends it nothing.
	before := k.s.Stat().Refusals[wire.CodeUnauthenticated]
	if _, err := k.dial(stale).Topics(); !errors.Is(err, client.ErrPin) {
		t.Fatalf("a client that missed the announcement: %v", err)
	}
	if k.s.Stat().Refusals[wire.CodeUnauthenticated] != before {
		t.Fatal("a request reached a relay whose key was not pinned")
	}
	// A failed Rekey changes nothing.
	if err := k.auth.Rekey(filepath.Join(k.dir, "none.key"), ""); !errors.Is(err, ErrConfig) || k.auth.Pin() != next.Pin.String() {
		t.Fatalf("Rekey with a missing file: %v", err)
	}
}
