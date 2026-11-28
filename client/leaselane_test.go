package client

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A Client sends the lease requests of its Consumers on a transport of their own
// (L2-75). These tests hold the two lanes to what they share, which is the
// Client's identity: the pins it accepts and the pins it learns, and to which
// requests go on which.

// movingRelay is a relay whose key can be changed while it runs, and that
// announces a next key, as a relay does while it rotates. It answers a lease
// request with a lease, an offset request with an offset, and any other with {}.
// It records the connection (the client's address) each kind of request came on.
type movingRelay struct {
	mu    sync.Mutex
	cert  tls.Certificate
	next  string              // announced in Relay-Next-Pin; "" announces nothing
	conns map[string][]string // "lease", "other": the client addresses of the requests
}

func (m *movingRelay) present(cert tls.Certificate, next string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cert, m.next = cert, next
}

func (m *movingRelay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	kind := "other"
	if strings.HasSuffix(r.URL.Path, "/lease") {
		kind = "lease"
	}
	m.mu.Lock()
	m.conns[kind] = append(m.conns[kind], r.RemoteAddr)
	next := m.next
	m.mu.Unlock()
	if next != "" {
		w.Header().Set(wire.NextPinHeader, next)
	}
	switch {
	case kind == "lease":
		fmt.Fprint(w, `{"token":"t","ttl_ms":30000,"offset":1,"lag":0,"protected":false}`)
	case strings.HasSuffix(r.URL.Path, "/offset"):
		fmt.Fprint(w, `{"offset":5}`)
	default:
		fmt.Fprint(w, `{}`)
	}
}

// serveMoving serves a movingRelay that presents the test relay's key. A new
// connection gets the key it presents when the connection is made.
func serveMoving(t testing.TB) (*movingRelay, *httptest.Server) {
	t.Helper()
	m := &movingRelay{cert: testRelay.TLS().Certificates[0], conns: map[string][]string{}}
	base := testRelay.TLS()
	ts := httptest.NewUnstartedServer(m)
	ts.EnableHTTP2 = true
	ts.TLS = &tls.Config{
		GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
			m.mu.Lock()
			defer m.mu.Unlock()
			c := base.Clone()
			c.Certificates = []tls.Certificate{m.cert}
			c.NextProtos = []string{"h2", "http/1.1"}
			return c, nil
		},
	}
	ts.Config.ErrorLog = log.New(io.Discard, "", 0) // a client that refuses the key is the point of some tests
	ts.StartTLS()
	t.Cleanup(ts.Close)
	return m, ts
}

// A relay that shows a key that is not pinned is refused on the lease lane, the
// take, as on the other: both are made with the one set of pins.
func TestAnUnpinnedRelayIsRefusedOnBothLanes(t *testing.T) {
	m, ts := serveMoving(t)
	stranger, _ := keystest.NewCert()
	m.present(stranger, "")
	c := dial(t, ts, nil)
	if _, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{}); !errors.Is(err, ErrPin) {
		t.Errorf("the take (the lease lane), by a relay with a key that is not pinned: %v, want ErrPin", err)
	}
	if _, err := c.Topics(); !errors.Is(err, ErrPin) {
		t.Errorf("a request (the other lane), by a relay with a key that is not pinned: %v, want ErrPin", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := len(m.conns["lease"]) + len(m.conns["other"]); n != 0 {
		t.Errorf("%d requests reached the relay with the key that is not pinned", n)
	}
}

// A key the relay announced in an answer on one lane is accepted on the other
// once the relay has moved to it, in either direction: the lanes learn into
// and verify against the same pins.
func TestAnAnnouncedKeyLearnedOnOneLaneIsAcceptedOnTheOther(t *testing.T) {
	for _, tc := range []struct {
		name  string
		learn func(*Client) error // the first request, answered with the announcement
		then  func(*Client) error // the request made after the move, on the other lane
	}{
		{"main to lease",
			func(c *Client) error { _, err := c.Topics(); return err },
			func(c *Client) error {
				cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
				if err == nil {
					cons.Close()
				}
				return err
			}},
		{"lease to main",
			func(c *Client) error {
				cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
				if err == nil {
					cons.Close()
				}
				return err
			},
			func(c *Client) error { _, err := c.Topics(); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, ts := serveMoving(t)
			moved, movedPin := keystest.NewCert()
			m.present(testRelay.TLS().Certificates[0], movedPin.String())
			c := dial(t, ts, nil)
			if err := tc.learn(c); err != nil {
				t.Fatalf("the first request: %v", err)
			}
			if got := *c.id.pins.Load(); len(got) != 2 || got[1] != movedPin {
				t.Fatalf("pins after the announcement: %v, want the relay's and %v", got, movedPin)
			}
			m.present(moved, "") // the relay moves; a connection made now has the announced key
			if err := tc.then(c); err != nil {
				t.Fatalf("the request on the other lane, to the relay that moved to the announced key: %v", err)
			}
		})
	}
}

// Lease requests go on one connection and the rest on another: the take, a
// renewal's kind (Lag) and the release on the first; a read, a commit and a request
// for the topics on the second. A request on the wrong one is what L2-75 was.
func TestLeaseRequestsGoOnTheirOwnConnection(t *testing.T) {
	m, ts := serveMoving(t)
	c := dial(t, ts, nil)
	cons, err := c.Reader(testTopic).Consumer("billing", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Topics(); err != nil {
		t.Fatal(err)
	}
	if err := cons.Commit(5); err != nil {
		t.Fatal(err)
	}
	if _, err := cons.Lag(); err != nil {
		t.Fatal(err)
	}
	if err := cons.Close(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	lease, other := m.conns["lease"], m.conns["other"]
	if len(lease) != 3 || len(other) != 2 { // take, Lag, release; topics, commit
		t.Fatalf("lease requests %v, others %v: want 3 and 2", lease, other)
	}
	for i, a := range lease {
		if a != lease[0] {
			t.Errorf("lease request %d (0 the take, 1 Lag, 2 the release) came on %s, the take on %s", i, a, lease[0])
		}
	}
	for i, a := range other {
		if a == lease[0] {
			t.Errorf("request %d (0 topics, 1 commit) came on the connection of the leases, %s", i, a)
		}
		if a != other[0] {
			t.Errorf("request %d (0 topics, 1 commit) came on %s, the first on %s", i, a, other[0])
		}
	}
}
