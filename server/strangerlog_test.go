package server

import (
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A stranger's refusals are logged under one principal, "", at one line a
// minute per kind, so the line must say where the request came from: the
// operator has nothing else to trace it by. The 401 comes from the handler,
// the 405 from a route, and both are sent by the one function that logs.
func TestAStrangersRefusalNamesItsSourceAddress(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	stranger, _ := keystest.NewCert()
	c := k.http(stranger, false)
	k.log.Reset()
	if status, _, _ := k.call(c, "GET", base+"/head", nil); status != 401 {
		t.Fatalf("an unenrolled key: %d", status)
	}
	if status, _, _ := k.call(c, "GET", "/v1/enrol", nil); status != 405 {
		t.Fatalf("GET on the enrolment route: %d", status)
	}
	// The test dials from loopback.
	got := k.log.String()
	for _, kind := range []string{"kind=unauthenticated", "kind=method_not_allowed"} {
		var line string
		for _, l := range strings.Split(got, "\n") {
			if strings.Contains(l, kind) {
				line = l
			}
		}
		if line == "" || !strings.Contains(line, "principal=\"\"") || !strings.Contains(line, "addr=127.0.0.1") {
			t.Errorf("no %s line with the source address in:\n%s", kind, got)
		}
	}
}

// At debug, net/http logs every failed handshake. A stranger who makes them
// by the thousand must not make the log grow with them: they go through the
// refusal budget, one line a minute with the count of those held back.
func TestFailedHandshakesAtDebugAreLoggedUnderABudget(t *testing.T) {
	const attempts = 30
	logged := &keystest.Buffer{}
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Logger = slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
	logged.Reset()
	garbage := func() {
		conn, err := net.Dial("tcp", k.addr)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(10 * time.Second))
		// Not HTTP, which net/http answers and closes before it logs.
		conn.Write([]byte("\x00\x01\x02 this is not a TLS record\r\n"))
		// The relay logs the failure and then closes: EOF or a reset, either way after the line.
		io.Copy(io.Discard, conn)
	}
	for range attempts {
		garbage()
	}
	lines := func() int { return strings.Count(logged.String(), "TLS handshake error") }
	if n := lines(); n != 1 {
		t.Fatalf("%d failed handshakes logged as %d lines:\n%s", attempts, n, logged.String())
	}
	logged.Reset()
	k.clock.Advance(60)
	garbage()
	if n, want := lines(), 1; n != want || !strings.Contains(logged.String(), "held_back=29") {
		t.Fatalf("after a minute, %d lines:\n%s", n, logged.String())
	}
}

// A peer's certificate that does not parse is quoted back by net/http in the
// handshake error, in full and more than once: a stranger with no key sends
// 60 KB of URI and the line is 120 KB. The line is one a minute, but what it
// carries is the stranger's to choose, so its length is bounded.
func TestAFailedHandshakeLineDoesNotCarryAStrangersCertificateWhole(t *testing.T) {
	logged := &keystest.Buffer{}
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Logger = slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
	logged.Reset()
	conn, err := net.Dial("tcp", k.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	tc := tls.Client(conn, k.relay.ClientTLS(keystest.Unparseable(60000)))
	tc.Handshake() // the relay's refusal reaches the client as an alert, here or on the read
	io.Copy(io.Discard, tc)
	keystest.WaitFor(t, "the handshake line", 10*time.Second, 10*time.Millisecond, func() bool {
		return strings.Contains(logged.String(), "TLS handshake error")
	})
	got := logged.String()
	if !strings.Contains(got, "failed to parse client certificate") {
		t.Fatalf("the refusal is not the one under test:\n%.500s", got)
	}
	if len(got) > 4<<10 {
		t.Errorf("one stranger's certificate made %d bytes of log; it starts %.200s", len(got), got)
	}
}
