package server

import (
	"bytes"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2, T23 (G9; L2F-7, the lens's P8): the whole HTTP handler as a real relay runs it,
// behind the key authenticator (Keys, a bindings file, the access file), not the test
// authenticator FuzzHandler uses. A request arrives as one of fourteen callers: a key
// that is bound to nobody, one that was revoked, one whose rotation grace has ended, no
// certificate, a TLS 1.2 connection, two certificates, and the keys of seven principals
// with the rights of TestAccessRulesPerOperation, one of them a key reached by a
// rotation. The route, method, topic, name, query and body are the fuzzer's.
//
// The oracle, apart from FuzzHandler's (a status and a code the protocol gives, so no 5xx
// but the documented 503 and 408; the body of a 200 in its route's format):
//
//   - a caller with no usable key is 401 on every route, bar /v1/enrol for a key that is
//     well formed, which is answered 400, 403 enrol_refused (the same bytes every time,
//     decision 27), 405, 408, 413, 429 or 503 and never 200, and binds nothing: the count of
//     bound keys is the same after every input;
//   - the Relay-Next-Pin header is on the answer to a request that authenticated, with the
//     relay's next key and no other, and on no other answer;
//   - a principal that the access rules (modelled here by name, not by calling Rules) do
//     not allow the operation a request names is refused with 403 (the routes that read a
//     body or a name first may say 400, 408 or 413 instead) and nothing is stored;
//   - what a principal stores is stored under its own name, and the streams it lists are
//     its own;
//   - the topics a principal is shown are those it may append to or read, and the consumers
//     those it may consume.
//
// The rights model judges the Authorizer and the handlers' use of it, not the parser of the
// access file. What the model does not say is whether an allowed request is answered 200:
// a body that asks for protection, a stream that does not exist or a lease held by another
// is refused for reasons of its own.

// keyedRules are the access entries the model below states by name.
const keyedRules = `{
	"writer":  {"append":["events"]},
	"reader":  {"read":["events"]},
	"worker":  {"read":["events"],"consume":{"events":["billing","job-*"]}},
	"keeper":  {"read":["events"],"consume":{"events":["*"]},"protect":true},
	"fixer":   {"append":["events"],"reset":["events"]},
	"root":    {"append":["*"],"read":["*"],"consume":{"*":["*"]},"protect":true,"reset":["*"]},
	"nothing": {}
}`

// keyedMayAppend and the others are the rights of keyedRules, written out again: a topic
// other than the test topic is allowed to root only.
func keyedMayAppend(p, topic string) bool {
	return p == "root" || (topic == testTopic && (p == "writer" || p == "fixer"))
}

func keyedMayRead(p, topic string) bool {
	return p == "root" || (topic == testTopic && (p == "reader" || p == "worker" || p == "keeper"))
}

func keyedMayReset(p, topic string) bool {
	return p == "root" || (topic == testTopic && p == "fixer")
}

// keyedMayConsume: a consumer reads the log, so it needs read as well as the name.
func keyedMayConsume(p, topic, name string) bool {
	if !keyedMayRead(p, topic) {
		return false
	}
	switch p {
	case "root", "keeper":
		return true
	case "worker":
		return name == "billing" || strings.HasPrefix(name, "job-")
	}
	return false
}

// keyedNeeds says whether the request names an operation the rules decide (the method is
// the route's own, and a consumer route has a valid name). strict is true for a route whose
// handler asks the rules before it reads anything else, so that a refusal is 403 and
// nothing else.
func keyedNeeds(template, method, name string) (decided, strict bool) {
	switch {
	case template == "/v1/topics/{t}/append" && method == http.MethodPost,
		template == "/v1/topics/{t}/records" && method == http.MethodGet,
		template == "/v1/topics/{t}/head" && method == http.MethodGet,
		template == "/v1/topics/{t}/stat" && method == http.MethodGet,
		template == "/v1/topics/{t}/offset" && method == http.MethodGet,
		template == "/v1/topics/{t}/streams" && method == http.MethodGet,
		template == "/v1/topics/{t}/streams/{n}/reset" && method == http.MethodPost,
		template == "/v1/topics/{t}/consumers" && method == http.MethodGet:
		return true, true
	case template == "/v1/topics/{t}/consumers/{n}" && (method == http.MethodPost || method == http.MethodDelete),
		template == "/v1/topics/{t}/consumers/{n}/lease" && method == http.MethodPost,
		template == "/v1/topics/{t}/consumers/{n}/offset" && method == http.MethodPut:
		return codec.ValidName(name), false
	}
	return false, false
}

// keyedAllowed answers keyedNeeds for a principal: the rights the request needs.
func keyedAllowed(p, template, topic, name string, q url.Values) bool {
	switch template {
	case "/v1/topics/{t}/append", "/v1/topics/{t}/streams":
		return keyedMayAppend(p, topic)
	case "/v1/topics/{t}/records":
		if c := q.Get("consumer"); c != "" {
			return keyedMayConsume(p, topic, c)
		}
		return keyedMayRead(p, topic)
	case "/v1/topics/{t}/head", "/v1/topics/{t}/stat", "/v1/topics/{t}/offset", "/v1/topics/{t}/consumers":
		return keyedMayRead(p, topic)
	case "/v1/topics/{t}/streams/{n}/reset":
		return keyedMayReset(p, topic)
	}
	return keyedMayConsume(p, topic, name) // the three consumer routes
}

// keyedActor is who sends a request: the TLS state it arrives with, and the principal
// the relay must make of it, "" for nobody.
type keyedActor struct {
	name      string
	tls       *tls.ConnectionState
	principal string
	wellKey   bool // a usable key that is bound to nobody now: /v1/enrol takes it
}

func FuzzKeyedHandler(f *testing.F) {
	// The relay: real keys, the access file above, and a next key that every answer
	// to an authenticated request announces. The clock is the test's, moved on every
	// input so that the bounds that count a minute do not fill for the length of a run.
	next := keystest.NewRelay(f.TempDir())
	k := startKeyed(f, keyedRules, func(c *Config, kc *KeysConfig) {
		c.Logger = slog.New(slog.DiscardHandler) // a run of millions of inputs keeps no log
		kc.NextKeyFile = next.KeyFile
	})
	h := k.s.Handler()
	op := k.operator()

	leafOf := func(priv ed25519.PrivateKey) (*x509.Certificate, keys.ID) {
		cert, err := keys.Certificate(priv)
		if err != nil {
			f.Fatal(err)
		}
		leaf, err := x509.ParseCertificate(cert.Certificate[0])
		if err != nil {
			f.Fatal(err)
		}
		return leaf, keys.IDOf(priv)
	}
	seed := byte(0)
	newKey := func() (*x509.Certificate, keys.ID) {
		seed++
		return leafOf(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{seed}, ed25519.SeedSize)))
	}
	state := func(version uint16, leaves ...*x509.Certificate) *tls.ConnectionState {
		return &tls.ConnectionState{Version: version, PeerCertificates: leaves}
	}
	var actors []keyedActor
	add := func(a keyedActor) { actors = append(actors, a) }

	strangerLeaf, _ := newKey()
	add(keyedActor{name: "stranger", tls: state(tls.VersionTLS13, strangerLeaf), wellKey: true})
	// A key that was bound to root and revoked.
	revokedLeaf, revokedID := newKey()
	if err := op.Bind(revokedID, "root", "fuzz"); err != nil {
		f.Fatal(err)
	}
	if _, err := op.Revoke(revokedID.String()); err != nil {
		f.Fatal(err)
	}
	add(keyedActor{name: "revoked", tls: state(tls.VersionTLS13, revokedLeaf), wellKey: true})
	// A key of root that a rotation retired, once its grace was over, and the key that replaced it.
	oldLeaf, oldID := newKey()
	if err := op.Bind(oldID, "root", "fuzz"); err != nil {
		f.Fatal(err)
	}
	secret, err := op.Issue("root", "fuzz", time.Hour, &oldID)
	if err != nil {
		f.Fatal(err)
	}
	rotatedLeaf, rotatedID := newKey()
	if _, err := op.Redeem(rotatedID, secret); err != nil {
		f.Fatal(err)
	}
	k.clock.Advance(int64(2 * keys.DefaultGrace / time.Second)) // the operator's store, which redeemed it, gave the default grace
	add(keyedActor{name: "ended", tls: state(tls.VersionTLS13, oldLeaf), wellKey: true})
	add(keyedActor{name: "rotated", tls: state(tls.VersionTLS13, rotatedLeaf), principal: "root"})
	// What is not a key at all.
	add(keyedActor{name: "no certificate", tls: state(tls.VersionTLS13)})
	// The principals of the access file.
	var writerLeaf *x509.Certificate
	for _, p := range []string{"writer", "reader", "worker", "keeper", "fixer", "root", "nothing"} {
		leaf, id := newKey()
		if err := op.Bind(id, p, "fuzz"); err != nil {
			f.Fatal(err)
		}
		if p == "writer" {
			writerLeaf = leaf
		}
		add(keyedActor{name: p, tls: state(tls.VersionTLS13, leaf), principal: p})
	}
	add(keyedActor{name: "tls 1.2", tls: state(tls.VersionTLS12, writerLeaf)})
	add(keyedActor{name: "two certificates", tls: state(tls.VersionTLS13, writerLeaf, strangerLeaf)})
	_, wantBound, _, err := k.auth.Bindings()
	if err != nil {
		f.Fatal(err)
	}

	// Seeds: every caller on every route with the method and body that route is for.
	natural := map[string]struct {
		method int // index into handlerMethods
		query  string
		name   string
		body   []byte
	}{
		"/v1/topics":                          {0, "", "", nil},
		"/v1/topics/{t}/append":               {1, "", "", appendBody},
		"/v1/topics/{t}/records":              {0, "from=1", "", nil},
		"/v1/topics/{t}/head":                 {0, "", "", nil},
		"/v1/topics/{t}/stat":                 {0, "", "", nil},
		"/v1/topics/{t}/offset":               {0, "time=0", "", nil},
		"/v1/topics/{t}/streams":              {0, "", "", nil},
		"/v1/topics/{t}/streams/{n}/reset":    {1, "", streamHex, []byte(`{"to":0,"reason":"r"}`)},
		"/v1/topics/{t}/consumers":            {0, "", "", nil},
		"/v1/topics/{t}/consumers/{n}":        {1, "", "billing", []byte(`{}`)},
		"/v1/topics/{t}/consumers/{n}/lease":  {1, "", "billing", []byte(`{}`)},
		"/v1/topics/{t}/consumers/{n}/offset": {2, "", "billing", []byte(`{"next":1}`)},
		"/v1/keys/rotate":                     {1, "", "", nil},
		"/v1/enrol":                           {1, "", "", []byte(`{"secret":"` + strings.Repeat("00", 32) + `"}`)},
		"/v1/topics/{t}":                      {0, "", "", nil},
		"/v1":                                 {0, "", "", nil},
		"/":                                   {0, "", "", nil},
	}
	for ri, tpl := range handlerRoutes {
		n := natural[tpl]
		for ai := range actors {
			f.Add(uint8(ri), uint8(n.method), uint8(ai), "events", n.name, n.query, n.body)
		}
	}
	// A consumer's read, a delete, a protected register, a topic that is not there, streams of
	// several principals listed by each, a body that is not JSON and a rotation.
	route := func(tpl string) uint8 { return uint8(slices.Index(handlerRoutes, tpl)) }
	actor := func(name string) uint8 {
		return uint8(slices.IndexFunc(actors, func(a keyedActor) bool { return a.name == name }))
	}
	f.Add(route("/v1/topics/{t}/records"), uint8(0), actor("worker"), "events", "", "from=1&consumer=billing", []byte(nil))
	f.Add(route("/v1/topics/{t}/consumers/{n}"), uint8(3), actor("worker"), "events", "billing", "", []byte(nil))
	f.Add(route("/v1/topics/{t}/consumers/{n}"), uint8(1), actor("reader"), "events", "billing", "", []byte(`{"protect":true}`))
	f.Add(route("/v1/topics/{t}/append"), uint8(1), actor("root"), "nosuch", "", "", appendBody)
	f.Add(route("/v1/topics/{t}/append"), uint8(1), actor("root"), "events", "", "", encoded(sid(2), 1, 2))
	f.Add(route("/v1/topics/{t}/append"), uint8(1), actor("fixer"), "events", "", "", encoded(sid(3), 1, 2))
	f.Add(route("/v1/topics/{t}/append"), uint8(1), actor("reader"), "events", "", "", encoded(sid(4), 1, 2))
	for _, who := range []string{"writer", "fixer", "root", "rotated", "nothing"} {
		f.Add(route("/v1/topics/{t}/streams"), uint8(0), actor(who), "events", "", "", []byte(nil))
	}
	f.Add(route("/v1/enrol"), uint8(1), actor("stranger"), "", "", "", []byte(`{"secret":"x"}`))
	f.Add(route("/v1/enrol"), uint8(1), actor("stranger"), "", "", "", []byte(`not json`))
	f.Add(route("/v1/enrol"), uint8(0), actor("stranger"), "", "", "", []byte(nil))
	f.Add(route("/v1/keys/rotate"), uint8(1), actor("worker"), "", "", "", []byte(nil))
	f.Add(route("/v1/keys/rotate"), uint8(1), actor("stranger"), "", "", "", []byte(nil))

	rd, err := quill.OpenReader(filepath.Join(k.root, testTopic), quill.ReaderOptions{})
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { rd.Close() })
	streamsOf := map[string]map[string]bool{} // what the log holds, by principal
	var enrolRefusal []byte                   // the one body every refused enrolment gets

	f.Fuzz(func(t *testing.T, route, method, who uint8, topic, name, query string, body []byte) {
		tpl := handlerRoutes[int(route)%len(handlerRoutes)]
		a := actors[int(who)%len(actors)]
		if topic == "" { // most requests are for the topic that exists
			topic = testTopic
		}
		path := strings.NewReplacer("{t}", url.PathEscape(topic), "{n}", url.PathEscape(name)).Replace(tpl)
		m := handlerMethods[int(method)%len(handlerMethods)]
		u := url.URL{Scheme: "https", Host: "relay.test", Path: path, RawQuery: query}
		req, err := http.NewRequest(m, u.String(), bytes.NewReader(body))
		if err != nil {
			return // not a request a client can send
		}
		req.RemoteAddr = "192.0.2.1:4000"
		req.TLS = a.tls
		where := func() string { return a.name + ": " + m + " " + req.URL.RequestURI() }

		headBefore, err := rd.Head()
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		k.clock.Advance(61)
		resp := rec.Result()
		got := rec.Body.Bytes()

		// The protocol's statuses, bodies and codes, as FuzzHandler holds them.
		if resp.StatusCode == http.StatusOK {
			okBody(t, where(), req.URL.Path, m, resp.Header.Get("Content-Type"), got)
		} else if err := refusalOK(resp.StatusCode, resp.Header.Get("Content-Type"), got); err != nil {
			t.Fatalf("%s: %v", where(), err)
		}
		// Whatever was asked, nobody was enrolled.
		if _, bound, _, err := k.auth.Bindings(); err != nil || bound != wantBound {
			t.Fatalf("%s: the relay binds %d keys (%v), was %d", where(), bound, err, wantBound)
		}

		// Who the relay took the caller for.
		pin := resp.Header.Get(wire.NextPinHeader)
		enrol := req.URL.Path == "/v1/enrol"
		switch {
		case a.principal != "":
			if pin != next.Pin.String() {
				t.Fatalf("%s: an authenticated caller's answer carries %s %q, want the next key %s", where(), wire.NextPinHeader, pin, next.Pin)
			}
		case a.wellKey && enrol:
			switch resp.StatusCode {
			case 400, 403, 405, 408, 413, 429, 503:
			default:
				t.Fatalf("%s: a key bound to nobody is answered %d at /v1/enrol: %s", where(), resp.StatusCode, got)
			}
			if pin != "" {
				t.Fatalf("%s: a caller bound to nobody is announced %q", where(), pin)
			}
		default:
			if resp.StatusCode != http.StatusUnauthorized || pin != "" {
				t.Fatalf("%s: a caller with no usable key: status %d, %s %q, body %s", where(), resp.StatusCode, wire.NextPinHeader, pin, got)
			}
		}
		if enrol && resp.StatusCode == http.StatusForbidden {
			if e, err := wire.DecodeError(got); err == nil && e.Code == wire.CodeEnrolRefused {
				if enrolRefusal == nil {
					enrolRefusal = slices.Clone(got)
				} else if !bytes.Equal(enrolRefusal, got) {
					t.Fatalf("%s: a refused enrolment answers %q, another answered %q", where(), got, enrolRefusal)
				}
			}
		}
		if a.principal == "" {
			// Nothing a caller without a principal does reaches a log.
			if head, err := rd.Head(); err != nil || head != headBefore {
				t.Fatalf("%s: the head moved from %d to %d (%v)", where(), headBefore, head, err)
			}
			return
		}

		// What a principal is allowed, by the model.
		q := req.URL.Query()
		decided, strict := keyedNeeds(tpl, m, name)
		allowed := !decided || keyedAllowed(a.principal, tpl, topic, name, q)
		if decided && !allowed {
			code := ""
			if e, err := wire.DecodeError(got); err == nil {
				code = e.Code
			}
			switch {
			case resp.StatusCode == http.StatusForbidden && code == wire.CodeForbidden:
			case resp.StatusCode == http.StatusNotFound && code == wire.CodeUnknownRoute:
				// A path that is not clean is no route for anyone.
			case !strict && (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusRequestEntityTooLarge || resp.StatusCode == http.StatusRequestTimeout):
				// These routes read a body, for the protection it asks for, before they ask the rules.
			default:
				t.Fatalf("%s: not allowed by the rules, and answered %d %s", where(), resp.StatusCode, got)
			}
		}

		// What a principal stores is its own, and nothing is stored that the rules refuse.
		if tpl == "/v1/topics/{t}/append" {
			head, err := rd.Head()
			if err != nil {
				t.Fatal(err)
			}
			if head < headBefore || (decided && !allowed && head != headBefore) {
				t.Fatalf("%s: the head went from %d to %d for a request the rules refuse", where(), headBefore, head)
			}
			if head > headBefore {
				err := rd.Scan(headBefore+1, 0, func(r quill.Record) bool {
					e, err := envelope.Decode(r.Payload)
					if err != nil {
						t.Fatalf("%s: record %d: %v", where(), r.Seq, err)
					}
					if e.Principal != a.principal {
						t.Fatalf("%s: stored under the principal %q", where(), e.Principal)
					}
					if streamsOf[e.Principal] == nil {
						streamsOf[e.Principal] = map[string]bool{}
					}
					streamsOf[e.Principal][fmt.Sprintf("%x", e.StreamID)] = true
					return true
				})
				if err != nil {
					t.Fatal(err)
				}
			}
		} else if head, err := rd.Head(); err != nil || head != headBefore {
			t.Fatalf("%s: a request that is not an append moved the head from %d to %d (%v)", where(), headBefore, head, err)
		}

		// What a principal is shown is its own.
		if resp.StatusCode != http.StatusOK || m != http.MethodGet {
			return
		}
		switch tpl {
		case "/v1/topics":
			list, err := wire.DecodeControl[wire.TopicsResponse](got)
			if err != nil {
				t.Fatalf("%s: %v", where(), err)
			}
			want := []string{}
			if keyedMayAppend(a.principal, testTopic) || keyedMayRead(a.principal, testTopic) {
				want = append(want, testTopic)
			}
			if !slices.Equal(list.Topics, want) {
				t.Fatalf("%s: shown the topics %v, want %v", where(), list.Topics, want)
			}
		case "/v1/topics/{t}/streams":
			list, err := wire.DecodeControl[wire.StreamsResponse](got)
			if err != nil {
				t.Fatalf("%s: %v", where(), err)
			}
			for _, s := range list.Streams {
				if !streamsOf[a.principal][s.ID] {
					t.Fatalf("%s: listed the stream %s, which %s never stored", where(), s.ID, a.principal)
				}
			}
		case "/v1/topics/{t}/consumers":
			list, err := wire.DecodeControl[wire.ConsumersResponse](got)
			if err != nil {
				t.Fatalf("%s: %v", where(), err)
			}
			for _, c := range list.Consumers {
				if !keyedMayConsume(a.principal, topic, c.Name) {
					t.Fatalf("%s: listed the consumer %s, which it may not consume", where(), c.Name)
				}
			}
		}
	})
}
