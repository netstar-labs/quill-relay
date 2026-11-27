package server

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// L2F-2: FuzzHandler serves every input of a process from one relay, and the
// consumer names its inputs create stay (quill keeps a deleted consumer's lock
// file), so a long run reaches the topic's limit of consumer names and the relay
// correctly answers 503 consumers_full. The oracle must accept that answer, and
// the other refusals the protocol gives that a long run can meet.

// serveAs sends one request to h as principal over TLS and returns the recorded answer.
func serveAs(h http.Handler, method, path, principal, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "https://relay.test"+path, strings.NewReader(body))
	req.Header.Set("Test-Principal", principal)
	req.RemoteAddr = "192.0.2.1:4000"
	req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestHandlerOracleAcceptsConsumersFull fills the topic with its limit of consumer
// names through the handler, as the fuzz target's inputs do, and judges the
// refusal of the next new name, by lease and by register, with the oracle of
// FuzzHandler. The limit is a small one: each name the relay creates cost it about
// 12 ms of syncs (measured: the default of 1024 took 12 s), and the refusal is
// the same code at any limit (roomForLocked compares the names that are there
// with Limits.ConsumersPerTopic).
func TestHandlerOracleAcceptsConsumersFull(t *testing.T) {
	const limit = 8
	cfg := testConfig(t)
	cfg.Limits = Limits{ConsumersPerTopic: limit}
	h := start(t, cfg).Handler()
	name := func(i int) string { return fmt.Sprintf("c%04d", i) }
	for i := range limit {
		rec := serveAs(h, http.MethodPost, "/v1/topics/"+testTopic+"/consumers/"+name(i), "p", `{}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("name %d: status %d, body %s", i, rec.Code, rec.Body.Bytes())
		}
	}

	for _, c := range []struct{ method, path, body string }{
		{http.MethodPost, "/consumers/" + name(limit) + "/lease", `{}`},
		{http.MethodPost, "/consumers/" + name(limit+1), `{}`},
	} {
		rec := serveAs(h, c.method, "/v1/topics/"+testTopic+c.path, "p", c.body)
		resp := rec.Result()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("%s %s: status %d, body %s; want 503", c.method, c.path, resp.StatusCode, rec.Body.Bytes())
		}
		e, err := wire.DecodeError(rec.Body.Bytes())
		if err != nil || e.Code != wire.CodeConsumersFull {
			t.Fatalf("%s %s: body %s (%v); want code %q", c.method, c.path, rec.Body.Bytes(), err, wire.CodeConsumersFull)
		}
		if err := refusalOK(resp.StatusCode, resp.Header.Get("Content-Type"), rec.Body.Bytes()); err != nil {
			t.Errorf("%s %s: the oracle of FuzzHandler refuses the relay's own answer: %v", c.method, c.path, err)
		}
	}
}

// TestHandlerOracleRefusals pins the oracle row by row: every (status, code) pair
// the protocol's table gives and a long run of the fuzz target can meet is
// accepted, and a pair it does not give is not (an unknown code, a code of another
// status, a 5xx other than 503).
func TestHandlerOracleRefusals(t *testing.T) {
	for _, c := range []struct {
		status int
		code   string
		ok     bool
	}{
		{http.StatusServiceUnavailable, wire.CodeBusy, true},
		{http.StatusServiceUnavailable, wire.CodeStreamsFull, true},
		{http.StatusServiceUnavailable, wire.CodeConsumersFull, true},
		{http.StatusServiceUnavailable, wire.CodeReopening, true},
		{http.StatusRequestTimeout, wire.CodeRequestTimeout, true},
		// Not in the protocol: still refused.
		{http.StatusServiceUnavailable, wire.CodeStorage, false},
		{http.StatusServiceUnavailable, "overloaded", false},
		{http.StatusServiceUnavailable, wire.CodeMalformed, false},
		{http.StatusRequestTimeout, wire.CodeBusy, false},
		{http.StatusInternalServerError, wire.CodeStorage, false},
		{http.StatusInternalServerError, wire.CodeBusy, false},
		{http.StatusBadGateway, wire.CodeBusy, false},
		{http.StatusGatewayTimeout, wire.CodeRequestTimeout, false},
	} {
		body := wire.EncodeError(wire.ErrorBody{Version: 1, Code: c.code, Message: "m"})
		err := refusalOK(c.status, "application/json", body)
		if (err == nil) != c.ok {
			t.Errorf("%d %s: oracle says %v, want accepted=%v", c.status, c.code, err, c.ok)
		}
		if c.ok && refusalOK(c.status, "text/plain", body) == nil {
			t.Errorf("%d %s: accepted with a content type that is not JSON", c.status, c.code)
		}
	}
}
