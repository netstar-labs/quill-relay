package server

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2 (G9): the whole HTTP handler, behind the authenticator, on whatever a
// client can send: any method, any route (the known ones with a topic and a
// name of any bytes, and paths that are not routes), any query, any
// Test-Principal and any lease header, any body. A relay whose storage is
// sound answers each with one of the statuses the protocol gives a request that
// can be refused (never 500, which is storage failing or a handler that
// panicked, and never a 5xx at all); a refusal is the error body of the
// protocol, decoded strictly, with a code that belongs to its status and a JSON
// content type; an answer of 200 is a body its route's format accepts (an
// acknowledgement, the frames of a read, or one JSON value); a request that does
// not name a principal is answered 401 whatever else it is; and the relay is
// still answering after it.

// handlerStatus is each status the protocol gives, with the codes that go with it.
var handlerStatus = map[int][]string{
	http.StatusBadRequest:                   {wire.CodeMalformed},
	http.StatusUnauthorized:                 {wire.CodeUnauthenticated},
	http.StatusForbidden:                    {wire.CodeForbidden, wire.CodeEnrolRefused},
	http.StatusNotFound:                     {wire.CodeUnknownTopic, wire.CodeUnknownConsumer, wire.CodeUnknownRoute},
	http.StatusMethodNotAllowed:             {wire.CodeMethodNotAllowed},
	http.StatusRequestTimeout:               {wire.CodeRequestTimeout},
	http.StatusConflict:                     {wire.CodeLeaseHeld, wire.CodeLeaseLost, wire.CodeConsumerAhead, wire.CodeNotRewound},
	http.StatusRequestEntityTooLarge:        {wire.CodeTooLarge},
	http.StatusRequestedRangeNotSatisfiable: {wire.CodeGap},
	http.StatusTooManyRequests:              {wire.CodePrincipalBusy, wire.CodeRateLimited},
	// A relay that has run long enough meets its bounds, and refuses with 503, which
	// is not storage failing (500, never accepted here): consumers_full once the topic
	// holds its limit of consumer names (the names one input creates stay, so a
	// process-long fuzz run fills the topic: L2F-2; lease.go roomForLocked), streams_full
	// (http.go classify), busy (a bound of requests, leases or enrolment attempts, the
	// key store, a relay that is closing) and reopening (a topic whose log failed).
	http.StatusServiceUnavailable: {wire.CodeBusy, wire.CodeStreamsFull, wire.CodeConsumersFull, wire.CodeReopening},
}

// handlerRoutes are the path templates a request is built from; {t} and {n}
// are the topic and the name.
var handlerRoutes = []string{
	"/v1/topics",
	"/v1/topics/{t}/append",
	"/v1/topics/{t}/records",
	"/v1/topics/{t}/head",
	"/v1/topics/{t}/stat",
	"/v1/topics/{t}/offset",
	"/v1/topics/{t}/streams",
	"/v1/topics/{t}/streams/{n}/reset",
	"/v1/topics/{t}/consumers",
	"/v1/topics/{t}/consumers/{n}",
	"/v1/topics/{t}/consumers/{n}/lease",
	"/v1/topics/{t}/consumers/{n}/offset",
	"/v1/keys/rotate",
	"/v1/enrol",
	"/v1/topics/{t}",
	"/v1",
	"/",
}

var handlerMethods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead, http.MethodPatch, "BREW"}

func FuzzHandler(f *testing.F) {
	good := encoded(sid(1), 1, 3)
	// route, method, topic, name, principal, query, lease header, body
	f.Add(uint8(1), uint8(1), "events", "", "p", "", "", good)
	f.Add(uint8(1), uint8(1), "events", "", "p", "", "", good[:len(good)-1])
	f.Add(uint8(1), uint8(1), "events", "", "p", "", "", encoded(sid(1), 0, 2))
	f.Add(uint8(1), uint8(1), "events", "", "p", "", "", []byte(nil))
	f.Add(uint8(1), uint8(1), "events", "", "", "", "", good)
	f.Add(uint8(2), uint8(0), "events", "", "p", "from=1&limit=2", "", []byte(nil))
	f.Add(uint8(2), uint8(0), "events", "", "p", "from=0", "", []byte(nil))
	f.Add(uint8(3), uint8(0), "events", "", "p", "", "", []byte(nil))
	f.Add(uint8(4), uint8(0), "events", "", "p", "", "", []byte(nil))
	f.Add(uint8(0), uint8(0), "", "", "p", "", "", []byte(nil))
	f.Add(uint8(9), uint8(1), "events", "c1", "p", "", "", []byte(`{"protect":true}`))
	f.Add(uint8(10), uint8(1), "events", "c1", "p", "", "", []byte(`{"protect":"on"}`))
	f.Add(uint8(11), uint8(2), "events", "c1", "p", "", "lease", []byte(`{"next":1}`))
	f.Add(uint8(7), uint8(1), "events", "0102030405060708090a0b0c0d0e0f10", "p", "", "", []byte(`{"to":0,"reason":"r"}`))
	f.Add(uint8(14), uint8(0), "../events", "", "p", "", "", []byte(nil))
	f.Add(uint8(2), uint8(0), "events%2f..", "", "p", "from=%zz", "", []byte(nil))
	f.Add(uint8(12), uint8(1), "events", "", "p", "", "", []byte(`{}`))
	f.Add(uint8(13), uint8(1), "events", "", "p", "", "", []byte(`{"secret":"00"}`))

	// One relay serves every input of a process: starting one costs a log and its
	// syncs, which would leave the fuzzer a few inputs a second. What an input leaves
	// behind (a stream, a consumer, a lease) is state the next one meets, as a relay
	// that has been running would.
	h := start(f, testConfig(f)).Handler()

	f.Fuzz(func(t *testing.T, route, method uint8, topic, name, principal, query, lease string, body []byte) {
		path := handlerRoutes[int(route)%len(handlerRoutes)]
		if topic == "" { // most requests are for the topic that exists
			topic = testTopic
		}
		path = strings.NewReplacer("{t}", url.PathEscape(topic), "{n}", url.PathEscape(name)).Replace(path)
		m := handlerMethods[int(method)%len(handlerMethods)]
		u := url.URL{Scheme: "https", Host: "relay.test", Path: path, RawQuery: query}
		req, err := http.NewRequest(m, u.String(), bytes.NewReader(body))
		if err != nil {
			return // not a request a client can send
		}
		// The principal is a name of the rule every principal's name has, as the
		// relay's authenticators give, or none.
		if !codec.ValidName(principal) {
			principal = ""
		}
		if principal != "" {
			req.Header.Set("Test-Principal", principal)
		}
		if lease != "" {
			req.Header.Set(wire.LeaseHeader, lease)
		}
		req.RemoteAddr = "192.0.2.1:4000"
		req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		resp := rec.Result()
		got := rec.Body.Bytes()
		where := func() string { return m + " " + req.URL.RequestURI() }

		if principal == "" {
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("%s with no principal: status %d", where(), resp.StatusCode)
			}
		}
		if resp.StatusCode == http.StatusOK {
			okBody(t, where(), req.URL.Path, m, resp.Header.Get("Content-Type"), got)
		} else {
			if err := refusalOK(resp.StatusCode, resp.Header.Get("Content-Type"), got); err != nil {
				t.Fatalf("%s: %v", where(), err)
			}
		}

		// Still answering: a read of the topic's head, as a principal that may.
		rec = httptest.NewRecorder()
		probe, _ := http.NewRequest(http.MethodGet, "https://relay.test/v1/topics/"+testTopic+"/head", nil)
		probe.Header.Set("Test-Principal", "probe")
		probe.RemoteAddr = "192.0.2.2:4000"
		probe.TLS = req.TLS
		h.ServeHTTP(rec, probe)
		if rec.Code != http.StatusOK {
			t.Fatalf("after %s the relay answers a head with %d: %s", where(), rec.Code, rec.Body.Bytes())
		}
	})
}

// refusalOK is the oracle for an answer that is not a 200: a status the protocol
// gives, with a JSON content type and the strictly decoded error body of a code
// that belongs to that status. FuzzHandler and the deterministic tests of the
// answers a long-running relay gives share it.
func refusalOK(status int, contentType string, body []byte) error {
	codes, known := handlerStatus[status]
	if !known {
		return fmt.Errorf("status %d, body %q", status, body)
	}
	e, err := wire.DecodeError(body)
	if err != nil || !slices.Contains(codes, e.Code) || contentType != "application/json" {
		return fmt.Errorf("status %d, body %q (%v), content type %q: want a protocol error of %v", status, body, err, contentType, codes)
	}
	return nil
}

// okBody checks the body of a 200 against the format its route gives.
func okBody(t *testing.T, where, path, method, contentType string, body []byte) {
	t.Helper()
	switch {
	case strings.HasSuffix(path, "/append"):
		if _, err := wire.DecodeAck(body); err != nil {
			t.Fatalf("%s: a 200 whose body is not an ack: %v", where, err)
		}
	case strings.HasSuffix(path, "/records"):
		if _, err := wire.DecodeFrames(body); err != nil {
			t.Fatalf("%s: a 200 whose body is not the frames of a read: %v", where, err)
		}
	case method == http.MethodHead:
	default:
		if contentType != "application/json" || !jsonValueOnly(body) {
			t.Fatalf("%s: a 200 with content type %q and body %q, not one JSON value", where, contentType, body)
		}
	}
}
