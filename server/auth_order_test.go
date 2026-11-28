package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// askSpy is an Authorizer that records every question and answers each as it is
// told.
type askSpy struct {
	allow atomic.Bool
	asked chan Access
}

func (a *askSpy) Authorize(q Access) bool {
	a.asked <- q
	return a.allow.Load()
}

// orderCall is one request in flight, answered on done.
type orderCall struct {
	done chan orderAnswer
}

type orderAnswer struct {
	status int
	err    error
}

// orderRequest sends a request of accessRoutes' kind as the principal "edge", and
// answers on the call's channel: the test goroutine must not stop for it.
func orderRequest(ts *httptest.Server, method, path string, body any) *orderCall {
	c := &orderCall{done: make(chan orderAnswer, 1)}
	go func() {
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
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, method, ts.URL+path, rd)
		if err != nil {
			c.done <- orderAnswer{err: err}
			return
		}
		req.Header.Set("Test-Principal", "edge")
		resp, err := ts.Client().Do(req)
		if err != nil {
			c.done <- orderAnswer{err: err}
			return
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		c.done <- orderAnswer{status: resp.StatusCode}
	}()
	return c
}

// The Authorizer is asked before the topic is looked up, on every route that
// names a topic, so that a principal that may not use a topic cannot learn
// whether it exists (decision 46, call.allow in http.go), and no work is done for a request
// that is refused. A refusal that is the same for a topic that exists and one
// that does not shows the answers are the same; it cannot show a lookup whose
// result is dropped, which is what this holds the code to.
//
// The test takes the two locks a lookup needs, the map of topics and the
// topic's own, and keeps them while the request is made. A request the
// Authorizer refuses must be answered 403 with both held, so it touched neither.
// A request it allows must reach the Authorizer with both held, and only then
// proceed. A handler that looks the topic up first waits for the lock, and the
// Authorizer is not asked.
func TestTheAuthorizerIsAskedBeforeTheTopicIsLookedUp(t *testing.T) {
	spy := &askSpy{asked: make(chan Access, 64)}
	cfg := testConfig(t)
	cfg.Authorizer = spy
	s := start(t, cfg)
	ts := serveHandler(t, s)
	tp := s.topic(testTopic)

	held := false
	lock := func() {
		s.tmu.Lock()
		tp.mu.Lock()
		held = true
	}
	unlock := func() {
		if held {
			held = false
			tp.mu.Unlock()
			s.tmu.Unlock()
		}
	}
	t.Cleanup(unlock) // runs before the relay's own Close, which needs the locks

	const wait = 5 * time.Second
	for _, route := range accessRoutes {
		name := route.method + " " + route.path
		for _, allow := range []bool{false, true} {
			spy.allow.Store(allow)
			lock()
			call := orderRequest(ts, route.method, route.path, route.body)
			if !allow {
				select {
				case a := <-call.done:
					if a.err != nil || a.status != http.StatusForbidden {
						unlock()
						t.Fatalf("%s, refused by the Authorizer: status %d, %v; want 403", name, a.status, a.err)
					}
				case <-time.After(wait):
					unlock()
					t.Fatalf("%s, refused by the Authorizer: no answer in %v while the topics and the topic's lock were held: "+
						"the handler looked the topic up, or touched its log, before it asked the Authorizer", name, wait)
				}
				if n := len(spy.asked); n != 1 {
					unlock()
					t.Fatalf("%s, refused by the Authorizer: asked %d times, want once", name, n)
				}
				unlock()
				<-spy.asked
				continue
			}
			select {
			case q := <-spy.asked:
				if q.Principal != "edge" {
					unlock()
					t.Fatalf("%s: the Authorizer was asked about %q", name, q.Principal)
				}
			case a := <-call.done:
				unlock()
				t.Fatalf("%s, allowed: answered %d, %v without the Authorizer being asked", name, a.status, a.err)
			case <-time.After(wait):
				unlock()
				t.Fatalf("%s, allowed: the Authorizer was not asked in %v while the topics and the topic's lock were held: "+
					"the handler looked the topic up, or touched its log, before it asked", name, wait)
			}
			unlock()
			select {
			case a := <-call.done:
				if a.err != nil || a.status == http.StatusForbidden || a.status == http.StatusUnauthorized {
					t.Fatalf("%s, allowed: status %d, %v", name, a.status, a.err)
				}
			case <-time.After(wait):
				t.Fatalf("%s, allowed: no answer in %v once the locks were released", name, wait)
			}
			for len(spy.asked) > 0 { // a route that asks again, once the topic is known
				<-spy.asked
			}
		}
	}
}

// Every route http.go registers for a topic has a row in accessRoutes, so the
// access rules and the order of the Authorizer and the topic lookup are held to
// it. The registrations are read from the source: the mux does not list them.
func TestEveryRouteThatNamesATopicIsInAccessRoutes(t *testing.T) {
	src, err := os.ReadFile("http.go")
	if err != nil {
		t.Fatal(err)
	}
	prefix := map[string]string{
		"topic":    "/v1/topics/{topic}",
		"consumer": "/v1/topics/{topic}/consumers/{name}",
	}
	reg := regexp.MustCompile(`mux\.Handle\((\w+)(?:\+"([^"]*)")?, s\.route\(routes\{([^}]*)\}\)\)`)
	method := regexp.MustCompile(`http\.Method(\w+):`)
	var seen int
	for _, m := range reg.FindAllStringSubmatch(string(src), -1) {
		root, ok := prefix[m[1]]
		if !ok {
			continue
		}
		pattern := root + m[2]
		re := regexp.MustCompile("^" + regexp.MustCompile(`\{\w+\}`).ReplaceAllString(pattern, "[^/]+") + "$")
		for _, mm := range method.FindAllStringSubmatch(m[3], -1) {
			seen++
			found := false
			for _, route := range accessRoutes {
				path, _, _ := strings.Cut(route.path, "?")
				if strings.EqualFold(route.method, mm[1]) && re.MatchString(path) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s %s is registered in http.go and has no row in accessRoutes", strings.ToUpper(mm[1]), pattern)
			}
		}
	}
	if seen < 10 {
		t.Fatalf("read %d topic routes from http.go: the pattern of the registrations no longer matches", seen)
	}
}
