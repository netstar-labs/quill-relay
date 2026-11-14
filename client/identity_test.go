package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
	"github.com/netstar-labs/quill-relay/server"
)

// T23: the invariants of the client's TLS configuration. It turns Go's chain
// and name verification off, because the relay's certificate has neither, and
// so its own check is all there is: it must be there, and it must refuse
// every key but the pinned ones.
func TestTheClientTLSConfigurationInvariants(t *testing.T) {
	path, _ := testRelay.Client(t.TempDir(), "https://relay.example:1")
	f, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := newIdentity(f, path, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	cfg := id.tlsConfig()
	if cfg.MinVersion != tls.VersionTLS13 {
		t.Error("TLS below 1.3 is allowed")
	}
	if cfg.VerifyPeerCertificate == nil {
		t.Fatal("chain verification is off and nothing stands in for it")
	}
	if cfg.ClientSessionCache != nil {
		t.Error("the client resumes sessions: a resumed session checks no pin")
	}
	cert, err := cfg.GetClientCertificate(nil)
	if err != nil || len(cert.Certificate) != 1 {
		t.Fatalf("the client's certificate: %v", err)
	}
	if got, _ := keys.PeerKey(cert.Certificate); got != keys.IDOf(f.Key) {
		t.Error("the client does not present its own key")
	}
	other, _ := keystest.NewCert()
	for name, raw := range map[string][][]byte{
		"a key that is not pinned":   other.Certificate,
		"no certificate":             nil,
		"not a certificate":          {[]byte("x")},
		"the pinned key and another": {testRelay.TLS().Certificates[0].Certificate[0], other.Certificate[0]},
	} {
		if err := cfg.VerifyPeerCertificate(raw, nil); !errors.Is(err, ErrPin) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := cfg.VerifyPeerCertificate(testRelay.TLS().Certificates[0].Certificate, nil); err != nil {
		t.Errorf("the pinned key: %v", err)
	}
	// A key file that pins nothing trusts nobody: it cannot be dialled with.
	f.Pins = nil
	if _, err := newIdentity(f, "", slog.New(slog.DiscardHandler)); !errors.Is(err, ErrConfig) {
		t.Errorf("a key file with no pin: %v", err)
	}
}

// The client's check runs, like the relay's, before the peer has proved it
// holds its key: an impostor can show a certificate that carries the relay's
// public key. That is safe, and this shows it: the pin passes, the impostor
// cannot sign the handshake, and nothing is ever sent to it.
func TestTheClientRefusesAnImpostorShowingTheRelaysKey(t *testing.T) {
	var reached atomic.Int64
	impostor := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
	impostor.Config.ErrorLog = log.New(io.Discard, "", 0)
	impostor.TLS = &tls.Config{Certificates: []tls.Certificate{keystest.Forged(testRelay.Pin)}, MinVersion: tls.VersionTLS13}
	impostor.StartTLS()
	defer impostor.Close()
	// The certificate alone does pass the pin.
	path, _ := testRelay.Client(t.TempDir(), impostor.URL)
	f, _ := keys.Load(path)
	id, _ := newIdentity(f, "", slog.New(slog.DiscardHandler))
	if err := id.verify(impostor.TLS.Certificates[0].Certificate, nil); err != nil {
		t.Fatalf("the forged certificate does not carry the pinned key: %v", err)
	}
	c, err := Dial(Options{Identity: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Topics(); err == nil {
		t.Fatal("the client was answered by an impostor showing the relay's public key")
	} else {
		t.Logf("the client refused the impostor: %v", err)
	}
	if reached.Load() != 0 {
		t.Fatal("a request reached the impostor")
	}
}

// answered is an HTTP answer as the relay would have given it, for learn.
func answered(status int, by *keystest.Relay, nextPin string) *http.Response {
	leaf, err := x509.ParseCertificate(by.TLS().Certificates[0].Certificate[0])
	if err != nil {
		panic(err)
	}
	h := http.Header{}
	if nextPin != "" {
		h.Set(wire.NextPinHeader, nextPin)
	}
	return &http.Response{StatusCode: status, Header: h, TLS: &tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}}}
}

// The rule by which a client's pins follow the relay: after a 200 it accepts
// the key the relay proved and the key it announced, and no other. An answer
// that is not a 200 changes nothing, and neither does an announcement that is
// not a key.
func TestThePinsFollowTheRelay(t *testing.T) {
	dir := t.TempDir()
	path, _ := testRelay.Client(dir, "https://relay.example:1")
	f, _ := keys.Load(path)
	var logged bytes.Buffer
	id, err := newIdentity(f, path, slog.New(slog.NewTextHandler(&logged, nil)))
	if err != nil {
		t.Fatal(err)
	}
	next, third := keystest.NewRelay(t.TempDir()), keystest.NewRelay(t.TempDir())
	inFile := func() []keys.ID {
		f, err := keys.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return f.Pins
	}
	want := func(step string, pins ...keys.ID) {
		t.Helper()
		if got := *id.pins.Load(); !equal(got, pins) || !equal(inFile(), pins) {
			t.Fatalf("%s: pins in memory %v, in the file %v, want %v", step, got, inFile(), pins)
		}
	}
	before, _ := os.ReadFile(path)
	// Nothing to learn: the file is not even rewritten.
	id.learn(answered(200, testRelay, ""))
	if now, _ := os.ReadFile(path); string(now) != string(before) || logged.Len() != 0 {
		t.Fatal("an answer with nothing new rewrote the key file")
	}
	// Answers that announce nothing usable.
	id.learn(answered(403, testRelay, next.Pin.String()))
	id.learn(answered(401, testRelay, next.Pin.String()))
	id.learn(answered(503, testRelay, next.Pin.String()))
	want("after answers that are not a 200", testRelay.Pin)
	id.learn(answered(200, testRelay, "not a key"))
	id.learn(answered(200, testRelay, strings.Repeat("00", 32)))
	id.learn(answered(200, testRelay, testRelay.Pin.String()))
	id.learn(&http.Response{StatusCode: 200, Header: http.Header{wire.NextPinHeader: {next.Pin.String()}}})
	want("after answers that announce nothing", testRelay.Pin)
	// The announcement.
	id.learn(answered(200, testRelay, next.Pin.String()))
	want("after the announcement", testRelay.Pin, next.Pin)
	if !strings.Contains(logged.String(), "the relay's keys changed") {
		t.Fatalf("the change was not logged: %s", logged.String())
	}
	// A changed mind: another next key replaces the first.
	id.learn(answered(200, testRelay, third.Pin.String()))
	want("after another announcement", testRelay.Pin, third.Pin)
	// The relay moves: the old key is no longer accepted.
	id.learn(answered(200, third, ""))
	want("after the move", third.Pin)
	if err := id.verify(testRelay.TLS().Certificates[0].Certificate, nil); !errors.Is(err, ErrPin) {
		t.Fatalf("the relay's old key is still accepted: %v", err)
	}
	// A key file that cannot be written: the pins are kept in memory, and the
	// failure is logged as an error, because it will matter after a restart.
	if os.Getuid() != 0 {
		os.Chmod(dir, 0o500)
		defer os.Chmod(dir, 0o700)
		logged.Reset()
		id.learn(answered(200, third, next.Pin.String()))
		if got := *id.pins.Load(); !equal(got, []keys.ID{third.Pin, next.Pin}) || !strings.Contains(logged.String(), "level=ERROR") {
			t.Fatalf("with a key file that cannot be written: pins %v, log %s", got, logged.String())
		}
	}
}

func equal(a, b []keys.ID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// keyedServer is a relay with real keys and rules behind a test server whose
// handler a test can wrap.
func keyedServer(t *testing.T, wrap func(http.Handler) http.Handler) (ts *httptest.Server, root string, relay *keystest.Relay) {
	t.Helper()
	dir := t.TempDir()
	root = filepath.Join(dir, "root")
	relay = keystest.NewRelay(dir)
	keystest.WriteAccess(filepath.Join(dir, "access.json"), `{"edge":{"append":["events"],"read":["events"]}}`)
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: relay.KeyFile})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := server.LoadRules(filepath.Join(dir, "access.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := server.New(server.Config{
		Root: root, Topics: []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: auth, Authorizer: rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	ts = httptest.NewUnstartedServer(wrap(srv.Handler()))
	ts.EnableHTTP2 = true
	ts.TLS = auth.TLSConfig()
	// httptest adds a certificate of its own to a configuration that lists
	// none, and Go then prefers the list to GetCertificate.
	ts.TLS.Certificates = relay.TLS().Certificates
	ts.Config.ErrorLog = log.New(io.Discard, "", 0)
	ts.StartTLS()
	t.Cleanup(func() { ts.Close(); srv.Close(); auth.Close() })
	return ts, root, relay
}

func issueToken(t *testing.T, root string, ts *httptest.Server, relay *keystest.Relay) string {
	t.Helper()
	store, err := keys.OpenStore(filepath.Join(root, ".relay"), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	secret, err := store.Issue("edge", "test", 3600e9, nil)
	if err != nil {
		t.Fatal(err)
	}
	return keys.Token{Addr: strings.TrimPrefix(ts.URL, "https://"), Pin: relay.Pin, Secret: secret}.String()
}

// T26: the relay binds the key and its answer is lost. Enrol asks whether the
// key is known before it gives up, so the token is not wasted and the key
// file is kept. If the relay cannot be asked either, the file is removed.
func TestEnrolWhenTheAnswerIsLost(t *testing.T) {
	var lose, deaf atomic.Bool
	ts, root, relay := keyedServer(t, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case deaf.Load():
				panic(http.ErrAbortHandler)
			case r.URL.Path == "/v1/enrol" && lose.CompareAndSwap(true, false):
				h.ServeHTTP(httptest.NewRecorder(), r) // the relay does its part
				panic(http.ErrAbortHandler)            // and the answer never arrives
			}
			h.ServeHTTP(w, r)
		})
	})
	dir := t.TempDir()
	path := filepath.Join(dir, "edge.key")
	lose.Store(true)
	principal, err := Enrol(context.Background(), issueToken(t, root, ts, relay), path)
	if err != nil || principal != "" {
		t.Fatalf("Enrol with its answer lost = %q, %v", principal, err)
	}
	c, err := Dial(Options{Identity: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if topics, err := c.Topics(); err != nil || len(topics) != 1 {
		t.Fatalf("the key enrolled with its answer lost: %v, %v", topics, err)
	}
	// A relay that answers nothing at all: no key file is left.
	deaf.Store(true)
	second := filepath.Join(dir, "second.key")
	if _, err := Enrol(context.Background(), issueToken(t, root, ts, relay), second); err == nil {
		t.Fatal("Enrol at a relay that answers nothing succeeded")
	}
	if _, err := os.Stat(second); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a failed enrolment left a key file")
	}
}

// The options a consumer is taken with reach the relay: Rewind, to take a
// consumer that a restore left ahead of its log, and protection.
func TestConsumerOptionsReachTheRelay(t *testing.T) {
	var asked atomic.Pointer[string]
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if s := string(body); !strings.Contains(s, `"release"`) {
			asked.Store(&s)
		}
		w.Write(wire.EncodeControl(wire.LeaseResponse{Token: "t", TTLMillis: 60_000, Offset: 9}))
	}))
	c := dial(t, ts, nil)
	for want, opts := range map[string]quill.ConsumerOptions{
		`{}`:                              {},
		`{"rewind":true}`:                 {Rewind: true},
		`{"protect":"on"}`:                {Protect: quill.ProtectOn},
		`{"protect":"off","rewind":true}`: {Protect: quill.ProtectOff, Rewind: true},
	} {
		cons, err := c.Reader(testTopic).Consumer("billing", opts)
		if err != nil || cons.Offset() != 9 {
			t.Fatalf("%s: %v", want, err)
		}
		if got := *asked.Load(); got != want {
			t.Errorf("the lease was asked for with %s, want %s", got, want)
		}
		cons.Close()
	}
}
