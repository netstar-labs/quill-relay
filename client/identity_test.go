package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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
	id.retry = 0 // this test follows each change; the spacing of saves is tested on its own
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

// A key file that is a symlink keeps its pins where the file really is: the link stays, and
// a program that reads the real path knows the relay's next key.
func TestPinsLearnedThroughASymlinkedKeyFileAreSavedInTheTarget(t *testing.T) {
	dir := t.TempDir()
	target, _ := testRelay.Client(dir, "https://relay.example:1")
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	f, _ := keys.Load(link)
	id, err := newIdentity(f, link, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	next := keystest.NewRelay(t.TempDir())
	id.learn(answered(200, testRelay, next.Pin.String()))
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v, %v", fi, err)
	}
	got, err := keys.Load(target)
	if err != nil || !equal(got.Pins, []keys.ID{testRelay.Pin, next.Pin}) {
		t.Errorf("the target's pins: %v, %v", got.Pins, err)
	}
	if id.unsaved.Load() {
		t.Error("the pins are saved and still marked unsaved")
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
	ts, root, relay, _ = keyedServerWith(t, server.Limits{}, wrap)
	return ts, root, relay
}

// keyedServerWith is keyedServer with the relay's limits given, and the relay returned, so
// that a test can reload them.
func keyedServerWith(t *testing.T, limits server.Limits, wrap func(http.Handler) http.Handler) (ts *httptest.Server, root string, relay *keystest.Relay, srv *server.Server) {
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
	srv, err = server.New(server.Config{
		Root: root, Topics: []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: auth, Authorizer: rules, Limits: limits,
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
	return ts, root, relay, srv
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
// file is kept. If the relay cannot be asked either, the outcome is unknown,
// and the file is kept then too: the relay may hold a key that nobody else has.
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
	// A relay that answers nothing at all: the outcome is unknown, so the key
	// file stays and the error says so and names it.
	deaf.Store(true)
	second := filepath.Join(dir, "second.key")
	_, err = Enrol(context.Background(), issueToken(t, root, ts, relay), second)
	if !errors.Is(err, ErrEnrolUnknown) || !strings.Contains(err.Error(), second) {
		t.Fatalf("Enrol at a relay that answers nothing: %v", err)
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatalf("the key file of an enrolment of unknown outcome is gone: %v", err)
	}
}

// An enrolment that fails inside the TLS handshake sent nothing, not even the token's secret:
// the key file is removed and the token is still good, whatever the peer did (it closed at
// once, spoke plain HTTP, or sent bytes that are not TLS). Only a failure before the request
// was written is treated so; the cases in which the request may have gone out keep the file
// (TestEnrolWhenTheAnswerIsLost).
func TestEnrolThatFailsInTheHandshakeRemovesTheKeyFile(t *testing.T) {
	secret, err := keys.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	for name, serve := range map[string]func(net.Conn){
		"a peer that closes at once": func(c net.Conn) { c.Close() },
		"a plain HTTP server": func(c net.Conn) {
			io.Copy(io.Discard, io.LimitReader(c, 1)) // the ClientHello has started
			c.Write([]byte("HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\n\r\n"))
			c.Close()
		},
		"bytes that are not TLS": func(c net.Conn) { c.Write([]byte("\x00garbage, not a TLS record at all\r\n")); c.Close() },
		"a TLS alert":            func(c net.Conn) { c.Write([]byte("\x15\x03\x03\x00\x02\x02\x28")); c.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				for {
					c, err := ln.Accept()
					if err != nil {
						return
					}
					go serve(c)
				}
			}()
			path := filepath.Join(t.TempDir(), "edge.key")
			token := keys.Token{Addr: ln.Addr().String(), Pin: testRelay.Pin, Secret: secret}.String()
			_, err = Enrol(context.Background(), token, path)
			if err == nil {
				t.Fatal("Enrol succeeded")
			}
			if errors.Is(err, ErrEnrolUnknown) {
				t.Errorf("the outcome is called unknown, though nothing was sent: %v", err)
			}
			if _, statErr := os.Stat(path); statErr == nil {
				t.Errorf("the key file was kept: %v", err)
			}
		})
	}
}

// A relay that answers 5xx may have bound the key all the same: Redeem
// commits the binding before it syncs the directory. Only an answer that
// proves the key unbound, a 4xx, or a request that was never sent, removes
// the key file.
func TestEnrolKeepsTheKeyFileUnlessTheKeyIsKnownUnbound(t *testing.T) {
	var status atomic.Int32 // the status to answer /v1/enrol with, 0 for none
	var bind atomic.Bool
	ts, root, relay := keyedServer(t, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/v1/enrol" && status.Load() != 0:
				if bind.Load() {
					h.ServeHTTP(httptest.NewRecorder(), r) // the relay binds the key
				}
				w.WriteHeader(int(status.Load()))
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
	dir := t.TempDir()

	// 5xx after the binding: the probe finds the key known.
	status.Store(503)
	bind.Store(true)
	path := filepath.Join(dir, "bound.key")
	if principal, err := Enrol(context.Background(), issueToken(t, root, ts, relay), path); err != nil || principal != "" {
		t.Fatalf("Enrol with a 503 after the binding = %q, %v", principal, err)
	}
	if !exists(path) {
		t.Fatal("a 503 after the binding removed the key file of a key the relay holds")
	}
	c, err := Dial(Options{Identity: path})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Topics(); err != nil {
		t.Fatalf("the key was not bound: %v", err)
	}
	c.Close()

	// 5xx, and the probe fails: unknown.
	unknown := filepath.Join(dir, "unknown.key")
	tok := issueToken(t, root, ts, relay)
	status.Store(503)
	bind.Store(false) // nothing was bound, so the probe is refused: the key is not known
	_, err = Enrol(context.Background(), tok, unknown)
	if !errors.Is(err, ErrEnrolUnknown) || !strings.Contains(err.Error(), unknown) || !exists(unknown) {
		t.Fatalf("Enrol with a 503 and a probe that fails: %v, file kept %v", err, exists(unknown))
	}

	// 4xx, 429 included, come before any write: the key is unbound.
	for _, code := range []int{400, 401, 403, 429} {
		status.Store(int32(code))
		path := filepath.Join(dir, fmt.Sprintf("refused-%d.key", code))
		_, err := Enrol(context.Background(), issueToken(t, root, ts, relay), path)
		var se *StatusError
		if !errors.As(err, &se) || se.Status != code || errors.Is(err, ErrEnrolUnknown) {
			t.Fatalf("Enrol answered %d: %v", code, err)
		}
		if exists(path) {
			t.Fatalf("a %d left a key file", code)
		}
	}

	// A relay that cannot be reached was sent nothing.
	ts.Close()
	gone := filepath.Join(dir, "gone.key")
	if _, err := Enrol(context.Background(), issueToken(t, root, ts, relay), gone); err == nil || errors.Is(err, ErrEnrolUnknown) || exists(gone) {
		t.Fatalf("Enrol at a relay that is down: %v, file kept %v", err, exists(gone))
	}
}

// A 503 busy that carries a Retry-After is the relay's refusal before it read the token: it
// bound nothing, so the token is unspent and the key file is removed, with no probe. Told apart
// by the code and the header, never by the status: a 503 without the header, a 503 that is
// not busy, a 500 and a 502 with the relay's own code and header all keep the probe, and
// the key file when the probe finds nothing.
func TestEnrolThatTheRelayDidNotProcessLeavesTheTokenUnspent(t *testing.T) {
	var status atomic.Int32
	var code, retryAfter atomic.Value
	var probes atomic.Int64
	ts, root, relay := keyedServer(t, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/enrol" {
				probes.Add(1)
			} else if st := int(status.Load()); st != 0 {
				if ra, _ := retryAfter.Load().(string); ra != "" {
					w.Header().Set("Retry-After", ra)
				}
				w.WriteHeader(st)
				if c, _ := code.Load().(string); c != "" {
					w.Write(wire.EncodeError(wire.ErrorBody{Code: c, Message: "stub"}))
				}
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
	dir := t.TempDir()
	for i, tc := range []struct {
		name        string
		status      int
		code, retry string
		unspent     bool
	}{
		{"503 busy with Retry-After", 503, wire.CodeBusy, "7", true},
		{"503 busy without Retry-After", 503, wire.CodeBusy, "", false},
		{"503 busy with a Retry-After of 0", 503, wire.CodeBusy, "0", false},
		{"503 with Retry-After and no code", 503, "", "7", false},
		{"503 reopening with Retry-After", 503, wire.CodeReopening, "7", false},
		{"500 storage with Retry-After", 500, wire.CodeStorage, "7", false},
		{"502 busy with Retry-After", 502, wire.CodeBusy, "7", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status.Store(int32(tc.status))
			code.Store(tc.code)
			retryAfter.Store(tc.retry)
			probes.Store(0)
			path := filepath.Join(dir, fmt.Sprintf("case-%d.key", i))
			_, err := Enrol(context.Background(), issueToken(t, root, ts, relay), path)
			var se *StatusError
			if !errors.As(err, &se) || se.Status != tc.status {
				t.Fatalf("Enrol = %v, want the relay's %d", err, tc.status)
			}
			if tc.unspent {
				if errors.Is(err, ErrEnrolUnknown) || exists(path) || probes.Load() != 0 {
					t.Fatalf("a refusal that bound nothing: unknown %v, key file kept %v, probes %d: %v", errors.Is(err, ErrEnrolUnknown), exists(path), probes.Load(), err)
				}
				if msg := err.Error(); !strings.Contains(msg, "unspent") || !strings.Contains(msg, "7 seconds") || strings.Contains(msg, "new token") {
					t.Fatalf("the error does not say the token is unspent and can be tried again after 7 seconds: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrEnrolUnknown) || !exists(path) || probes.Load() == 0 {
				t.Fatalf("an answer that may follow a binding: unknown %v, key file kept %v, probes %d: %v", errors.Is(err, ErrEnrolUnknown), exists(path), probes.Load(), err)
			}
		})
	}
}

// The relay's enrolment budget refuses with 503 busy before it reads the token, and the
// token is redeemable afterwards: Enrol leaves no key file, and the same token enrols
// once the budget allows it.
func TestEnrolRefusedByTheRelaysBudgetCanBeTriedAgainWithTheSameToken(t *testing.T) {
	// The budget is a fixed minute: do not start in its last seconds.
	if s := time.Now().Second(); s >= 57 {
		time.Sleep(time.Duration(60-s) * time.Second)
	}
	ts, root, relay, srv := keyedServerWith(t, server.Limits{EnrolAttempts: 1, EnrolAttemptsPerAddress: 100}, func(h http.Handler) http.Handler { return h })
	dir := t.TempDir()
	// One attempt uses the budget up: a token the relay does not know is refused with 403.
	stray, err := keys.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	_, err = Enrol(context.Background(), keys.Token{Addr: strings.TrimPrefix(ts.URL, "https://"), Pin: relay.Pin, Secret: stray}.String(), filepath.Join(dir, "stray.key"))
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Fatalf("the first attempt: %v, want 403", err)
	}
	token := issueToken(t, root, ts, relay)
	path := filepath.Join(dir, "edge.key")
	_, err = Enrol(context.Background(), token, path)
	if !errors.As(err, &se) || se.Status != http.StatusServiceUnavailable || se.Code != wire.CodeBusy || se.RetryAfter <= 0 {
		t.Fatalf("the attempt over the budget: %v, want 503 busy with a Retry-After", err)
	}
	if errors.Is(err, ErrEnrolUnknown) || !strings.Contains(err.Error(), "unspent") {
		t.Fatalf("the refusal is called unknown, or does not say the token is unspent: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the key file was kept after a refusal that bound nothing")
	}
	// The budget allows another attempt (the next minute has the same effect): the same token enrols.
	if err := srv.Reload([]server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}}, server.Limits{EnrolAttempts: 100, EnrolAttemptsPerAddress: 100}); err != nil {
		t.Fatal(err)
	}
	principal, err := Enrol(context.Background(), token, path)
	if err != nil || principal != "edge" {
		t.Fatalf("the same token after the refusal = %q, %v", principal, err)
	}
	c, err := Dial(Options{Identity: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Topics(); err != nil {
		t.Fatalf("the key enrolled with the same token: %v", err)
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
