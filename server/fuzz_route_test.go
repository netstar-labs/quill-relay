package server

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2 (G9), L2F-3: the router, on the raw path of a request. FuzzHandler builds
// every path from a template with the topic escaped, so it never sends a doubled
// slash, a dot segment, an escaped fixed segment or an escaped slash, and these
// are what the clean-path guard of Handler stands between and the mux's redirect.
// This target is a second derivation of the route table, written from the table
// and not from the mux: the path as the client wrote it is split at "/", each
// segment unescaped, and the segments are matched against the routes by hand.
//
//   - A path that is not a route (an unknown name or length; a segment spelt %2F alone; an empty segment,
//     which no pattern matches, a trailing slash included; a "." or ".." segment,
//     which the guard refuses and the mux would redirect; /v1/enrol, which is not
//     in the mux, a relay with no key store having no enrolment) is 404
//     unknown_route, whatever the method.
//   - A path that is a route, with a method it does not take, is 405 with an Allow
//     header of its methods, sorted; with a method it takes it reaches ITS handler:
//     a 200 whose body has the members docs/protocol.md gives that route's answer (a
//     head answer is {"head"}, a stat answer has "first" and the rest, and so on:
//     routeAnswer), or a refusal of the protocol that is not unknown_route or
//     method_not_allowed. A refusal cannot say which handler answered, so six
//     routes are held to a status on a healthy relay and a known topic: head, stat,
//     streams, consumers and the topic list are 200, and a read with no "from" is 400
//     malformed (the protocol makes "from" required), each unless a bound of the
//     relay (429, 503) refuses it. (POST /v1/keys/rotate is the one route whose handler
//     does answer 404 unknown_route: this relay has no key store.) What the target does
//     not tell, because a refusal is accepted for it by design: which handler answered
//     a request of the consumer, lease, commit, reset and append routes that is
//     refused (an append with no body is 400 whichever handler answered, a lease or a
//     commit on a consumer that does not exist is 404); and a 200 of append and
//     records is held to their frame formats only (okBody), not to the route.
//   - Never a 3xx and never a Location, whatever the path.
//   - Nothing but a 200 of POST .../append moves the topic's head.
//
// The spellings the target was written to reach, and the seeds hold: "//v1/...",
// "/v1/topics/events/../head", a segment spelt with a percent escape that the mux
// unescapes before it compares (%68ead is head), an escaped slash inside a
// segment (a topic named "a/b", which is a topic and not a path), and a dot that
// is spelt %2e, which is a name and not a dot segment.
//
// The relay is state, and the path is not what bounds it: a consumer name or a
// stream an input makes stays, so that one relay serving a process-long run fills
// the topic's names (503 consumers_full, L2F-2) or the principal's leases (429),
// which the oracle gives for a route, but which would hide what a later input does.
// So the relay is replaced by a fresh one every routeFuzzRotate inputs. A fresh
// relay costs a log and its syncs (about 70 ms measured, against some 150 us an
// input), which is why it is not one per input.

// routeFuzzRotate is the inputs one relay serves. An input makes at most one
// consumer name and one stream, and the limits are 1,024 names on the topic and
// 1,024 streams of a principal: 900 inputs reach neither. (A principal may hold 64
// leases; the 65th is refused with 429, which the oracle gives.)
const routeFuzzRotate = 900

// routeFuzzRelay is the relay of the inputs of one process, replaced every
// routeFuzzRotate inputs.
type routeFuzzRelay struct {
	f    *testing.F
	s    *Server
	h    http.Handler
	root string
	uses int
}

func (r *routeFuzzRelay) get() (*Server, http.Handler) {
	if r.s == nil || r.uses >= routeFuzzRotate {
		r.close()
		// testConfig makes its root with TempDir, which a fuzz target may not call inside
		// its function; the root is under the target's own directory, removed when this
		// relay is replaced.
		cfg := Config{
			Root:          r.root + string(os.PathSeparator) + "relay",
			Topics:        []Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
			Authenticator: headerAuth{},
			Authorizer:    allowAll{},
		}
		s, err := New(cfg)
		if err != nil {
			r.f.Fatal(err)
		}
		r.s, r.h, r.uses = s, s.Handler(), 0
	}
	r.uses++
	return r.s, r.h
}

func (r *routeFuzzRelay) close() {
	if r.s != nil {
		r.s.Close()
		os.RemoveAll(r.root + string(os.PathSeparator) + "relay")
		r.s = nil
	}
}

// routeMethods is the methods the route a request path names takes, from the
// route table of Handler written out, and whether the path is a route at all. A
// variable segment is any one that is not empty.
func routeMethods(segs []string) ([]string, bool) {
	if len(segs) < 2 || segs[0] != "v1" {
		return nil, false
	}
	for _, s := range segs {
		if s == "" {
			return nil, false
		}
	}
	switch {
	case slices.Equal(segs, []string{"v1", "topics"}):
		return []string{http.MethodGet}, true
	case slices.Equal(segs, []string{"v1", "keys", "rotate"}):
		return []string{http.MethodPost}, true
	case segs[1] != "topics":
		return nil, false
	}
	// segs[2] is the topic.
	switch len(segs) {
	case 4:
		switch segs[3] {
		case "append":
			return []string{http.MethodPost}, true
		case "records", "head", "stat", "offset", "streams", "consumers":
			return []string{http.MethodGet}, true
		}
	case 5:
		if segs[3] == "consumers" {
			return []string{http.MethodDelete, http.MethodPost}, true
		}
	case 6:
		switch {
		case segs[3] == "streams" && segs[5] == "reset", segs[3] == "consumers" && segs[5] == "lease":
			return []string{http.MethodPost}, true
		case segs[3] == "consumers" && segs[5] == "offset":
			return []string{http.MethodPut}, true
		}
	}
	return nil, false
}

// routeOf is what the route table says of an escaped path (escapes and all, with no
// query): the methods of its route, or none if it is not a route. A path
// that is not clean is not a route whatever it spells, and cleanness is read from
// the text of the path and not unescaped: a segment of "." or ".." is a dot
// segment, %2e is not, and an empty segment is a doubled slash unless it is the
// last, which is a trailing slash and is a route of no pattern.
func routeOf(raw string) (methods, segs []string, route bool) {
	segs = strings.Split(strings.TrimPrefix(raw, "/"), "/")
	for i, s := range segs {
		if s == "." || s == ".." || (s == "" && i != len(segs)-1) {
			return nil, nil, false
		}
	}
	for i, s := range segs {
		u, err := url.PathUnescape(s)
		// A variable segment that is exactly an escaped slash is matched by no pattern: the
		// mux keeps "/" for the trailing slash of a pattern (found by this target; verified
		// with a bare ServeMux, Go 1.27.4). A name that is "/" is no name, so the answer is
		// the same 404 as for any path that is not a route, with another code.
		if err != nil || u == "/" {
			return nil, nil, false
		}
		segs[i] = u
	}
	methods, route = routeMethods(segs)
	return methods, segs, route
}

// routeAnswer is the members of the JSON a 200 of the route holds, from the
// protocol's table of answers (docs/protocol.md, Reading, Streams and reset and
// Consumers) and not from the handlers: the members that must be there and the
// members that may be, or nil for a route that does not answer JSON (append and
// records, which okBody checks). The route is its segments and the method.
func routeAnswer(segs []string, method string) (required, optional []string) {
	switch len(segs) {
	case 2:
		return []string{"topics"}, nil
	case 4:
		switch segs[3] {
		case "head":
			return []string{"head"}, nil
		case "stat":
			// Five members always; the rest are absent when false or zero.
			return []string{"head", "first", "records", "bytes", "segments"}, []string{"holes", "dedup_incomplete",
				"flush_failing", "disk_full", "buffered_records", "last_flush_ok", "stale_consumers", "dropped_segments",
				"evicted", "expired", "checkpoint_failing", "checkpoint_age", "reopens", "holes_unknown"}
		case "offset":
			return []string{"offset"}, nil
		case "streams":
			return []string{"streams"}, nil
		case "consumers":
			return []string{"consumers"}, nil
		}
	case 5: // POST registers: {"offset","protected"}; DELETE answers an empty object
		if method == http.MethodPost {
			return []string{"offset", "protected"}, nil
		}
		return nil, nil
	case 6:
		switch segs[5] {
		case "reset":
			return []string{"hwm", "was"}, nil
		case "lease": // a release answers with every member empty, so each may be absent
			return nil, []string{"token", "ttl_ms", "offset", "lag", "protected"}
		case "offset":
			return []string{"offset"}, []string{"lag"}
		}
	}
	return nil, nil
}

// routeKnownAnswer is the status the protocol gives a request of the route that
// the relay of this target cannot refuse: the topic is there and the principal is
// let do anything, so head, stat, streams, consumers and the list of topics are 200,
// and a read with no from is 400 (from is required, and the path carries no query).
// It is 0 for any other route.
func routeKnownAnswer(segs []string, method string) int {
	if method != http.MethodGet {
		return 0
	}
	switch {
	case len(segs) == 2:
		return http.StatusOK
	case len(segs) == 4 && segs[2] == testTopic:
		switch segs[3] {
		case "head", "stat", "streams", "consumers":
			return http.StatusOK
		case "records":
			return http.StatusBadRequest
		}
	}
	return 0
}

// routeFuzzHead is the topic's head. Stat waits a quarter of a second for the
// figures that need the topic's lock and the log's, and when a loaded machine does
// not give them it sets LogUnread and leaves the whole log's figures zero, so a head
// read then is 0 by omission and not a head. This asks again until the figures are
// read, and fails if they never are (within 10 s), so that no head the target
// compares is one that was not read.
func routeFuzzHead(t *testing.T, s *Server) uint64 {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if st := s.Stat().Topics[testTopic]; !st.LogUnread {
			return st.Log.Head
		}
		if time.Now().After(deadline) {
			t.Fatalf("the topic's figures were not read within 10 s: Stat set LogUnread each time")
		}
		runtime.Gosched()
	}
}

var routeMethodsSent = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead, http.MethodPatch, http.MethodOptions, "BREW"}

func FuzzRoutePath(f *testing.F) {
	for _, p := range []string{
		"/v1/topics", "/v1/topics/", "/v1/topics/events", "/v1/topics/events/", "/v1/topics/events/head", "/v1/topics/events/head/",
		"/v1/topics/events/append", "/v1/topics/events/records", "/v1/topics/events/stat", "/v1/topics/events/offset", "/v1/topics/events/streams",
		"/v1/topics/events/consumers", "/v1/topics/events/consumers/c1", "/v1/topics/events/consumers/c1/lease", "/v1/topics/events/consumers/c1/offset",
		"/v1/topics/events/streams/0102/reset", "/v1/keys/rotate", "/v1/enrol", "/v1", "/", "",
		"//v1/topics/events/head", "/v1//topics/events/head", "/v1/topics//head", "/v1/topics/events//head", "/v1/topics/events/head//",
		"/v1/topics/events/./head", "/v1/topics/events/../events/head", "/v1/topics/events/head/.", "/v1/topics/events/head/..", "/v1/topics/./events/head", "/./v1/topics",
		"/v1/topics/%2e/head", "/v1/topics/%2e%2e/head", "/v1/topics/.%2e/head", "/v1/topics/events/%68ead", "/v1/topics/events/hea%64", "/v%31/topics/events/head",
		"/v1/topics/events%2Fhead", "/v1/topics/a%2Fb/head", "/v1/topics/events/head%2F", "/v1/topics/events%2f/head", "/v1/topics/%2Fevents/head",
		"/v1/topics/%2F/head", "/v1/topics/%2f/head", "/v1/topics/events/consumers/%2F", "/v1/topics/events/consumers/%2F/lease", "/v1/topics/events/%61ppend", "/v1/topics/events/consumers/c%2F1/lease", "/v1/topics/events/consumers/c1/%6Cease",
		"/V1/TOPICS/events/head", "/v1/topics/events/head%00", "/v1/topics/ev%C3%A9nts/head", "/v1/topics/{topic}/head", "/v1/topics/%7Btopic%7D/head",
	} {
		for m := range uint8(len(routeMethodsSent)) {
			f.Add(m, p, uint8(0))
		}
	}
	f.Add(uint8(1), "/v1/topics/events/append", uint8(1))
	f.Add(uint8(1), "/v1/topics/events/%61ppend", uint8(2))
	f.Add(uint8(1), "//v1/topics/events/append", uint8(1))

	r := &routeFuzzRelay{f: f, root: f.TempDir()}
	f.Cleanup(r.close)

	f.Fuzz(func(t *testing.T, method uint8, raw string, stream uint8) {
		// A request target as a server reads it: a path, no query or fragment, with
		// escapes that decode, which a client's parser would have refused otherwise.
		if !strings.HasPrefix(raw, "/") || strings.ContainsAny(raw, "?#") {
			return
		}
		u, err := url.ParseRequestURI(raw)
		if err != nil {
			return
		}
		m := routeMethodsSent[int(method)%len(routeMethodsSent)]
		var body []byte
		if stream != 0 { // an append that a handler can accept, of the stream the byte names
			body = encoded(sid(stream), 1, 1)
		}
		req, err := http.NewRequest(m, "https://relay.test/", strings.NewReader(string(body)))
		if err != nil {
			return
		}
		req.URL = u
		req.Header.Set("Test-Principal", "p")
		req.RemoteAddr = "192.0.2.1:4000"
		req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}

		s, h := r.get()
		before := routeFuzzHead(t, s)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		resp := rec.Result()
		got := rec.Body.Bytes()
		where := m + " " + raw
		after := routeFuzzHead(t, s)

		if resp.StatusCode >= 300 && resp.StatusCode < 400 || resp.Header.Get("Location") != "" {
			t.Fatalf("%s: a redirect, status %d to %q", where, resp.StatusCode, resp.Header.Get("Location"))
		}
		// The path the mux is given is the escaped form of the one the parser read, which is the
		// client's text when that is a valid encoding and a normalised one when it is not (a space
		// in it, a byte over 0x7f); the route table is read from that text, split and matched by
		// hand.
		methods, segs, route := routeOf(u.EscapedPath())
		isAppend := route && len(segs) == 4 && segs[3] == "append"
		isRotate := route && len(segs) == 3 && segs[1] == "keys"
		code := ""
		if resp.StatusCode != http.StatusOK {
			if err := refusalOK(resp.StatusCode, resp.Header.Get("Content-Type"), got); err != nil {
				t.Fatalf("%s: %v", where, err)
			}
			e, _ := wire.DecodeError(got)
			code = e.Code
		}
		switch {
		case !route:
			if resp.StatusCode != http.StatusNotFound || code != wire.CodeUnknownRoute {
				t.Fatalf("%s is not a route, and is answered %d %q", where, resp.StatusCode, code)
			}
		case !slices.Contains(methods, m):
			if want := strings.Join(methods, ", "); resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != want {
				t.Fatalf("%s is a route of %s, and is answered %d %q with Allow %q", where, want, resp.StatusCode, code, resp.Header.Get("Allow"))
			}
		case isRotate:
			if resp.StatusCode != http.StatusNotFound || code != wire.CodeUnknownRoute {
				t.Fatalf("%s on a relay with no key store: %d %q", where, resp.StatusCode, code)
			}
		case resp.StatusCode == http.StatusOK:
			okBody(t, where, u.Path, m, resp.Header.Get("Content-Type"), got)
			routeShape(t, where, segs, m, got)
		case code == wire.CodeUnknownRoute || code == wire.CodeMethodNotAllowed:
			t.Fatalf("%s is a route that takes %s, and is answered %d %q", where, m, resp.StatusCode, code)
		}
		// A refusal is accepted for a route by design and does not say which handler
		// answered; a status the protocol fixes for the request does.
		if want := routeKnownAnswer(segs, m); route && slices.Contains(methods, m) && want != 0 {
			if resp.StatusCode != want && resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
				t.Fatalf("%s: status %d %q, the protocol gives %d", where, resp.StatusCode, code, want)
			}
			if want == http.StatusBadRequest && resp.StatusCode == want && code != wire.CodeMalformed {
				t.Fatalf("%s: a 400 that is %q, not malformed", where, code)
			}
		}
		if after != before && !(isAppend && m == http.MethodPost && resp.StatusCode == http.StatusOK) {
			t.Fatalf("%s moved the head from %d to %d, and only a 200 of POST .../append does", where, before, after)
		}
	})
}

// routeShape holds the body of a 200 to the members its route's answer has, which
// tells head from stat from streams from consumers, and one handler from another.
func routeShape(t *testing.T, where string, segs []string, method string, body []byte) {
	t.Helper()
	required, optional := routeAnswer(segs, method)
	if required == nil && optional == nil {
		if len(segs) == 5 && method == http.MethodDelete && string(body) != "{}" {
			t.Fatalf("%s: a 200 of %q, the answer to a delete is an empty object", where, body)
		}
		return // append and records: okBody
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil || members == nil {
		t.Fatalf("%s: a 200 of %q, which is not a JSON object: %v", where, body, err)
	}
	for _, name := range required {
		if _, ok := members[name]; !ok {
			t.Fatalf("%s: a 200 of %q without %q, a member of the route's answer", where, body, name)
		}
	}
	for name := range members {
		if !slices.Contains(required, name) && !slices.Contains(optional, name) {
			t.Fatalf("%s: a 200 of %q with a member %q that is not in the route's answer", where, body, name)
		}
	}
}
