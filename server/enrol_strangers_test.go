package server

import (
	"crypto/tls"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// stall opens a TLS 1.3 connection from a key no one has enrolled and sends the
// headers of a POST to /v1/enrol that promises a body it does not send. The
// request holds a place until the relay's auth timeout closes it, or the test
// does.
func stall(t testing.TB, k *keyed) {
	t.Helper()
	cert, _ := keystest.NewCert()
	conn, err := tls.Dial("tcp", k.addr, k.relay.ClientTLS(cert))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if _, err := fmt.Fprintf(conn, "POST /v1/enrol HTTP/1.1\r\nHost: relay\r\nContent-Length: 64\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
}

// strangerSlots is how many places the callers with no principal hold.
func strangerSlots(k *keyed) int {
	k.s.slots.mu.Lock()
	defer k.s.slots.mu.Unlock()
	return k.s.slots.byPrincipal[""]
}

// Callers with no principal are not bound by limits.per_principal: the
// enrolment limits count each of them. Holding as many places as that limit
// allows to one principal does not stop an enrolment.
func TestStrangersHoldingEnrolmentsDoNotBlockAnEnrolment(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 100, 100
	})
	n := k.s.limits().PerPrincipal
	for range n {
		stall(t, k)
	}
	keystest.WaitFor(t, "the strangers to hold their places", 10*time.Second, 5*time.Millisecond, func() bool {
		return strangerSlots(k) == n
	})
	principal, err := client.Enrol(t.Context(), k.token("edge-07", time.Hour), filepath.Join(t.TempDir(), "edge.key"))
	if err != nil || principal != "edge-07" {
		t.Fatalf("an enrolment while %d strangers hold places: %q, %v (%s)", n, principal, err, refusalOf(err))
	}
}

// What bounds the places strangers hold is the enrolment budget, which counts
// every request that reaches the route: past it a request is answered and its
// place is given back.
func TestStrangerSlotsAreBoundedByTheEnrolmentBudget(t *testing.T) {
	const budget = 5
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = budget, budget
	})
	for range 3 * budget {
		stall(t, k)
	}
	keystest.WaitFor(t, "the strangers to hold the budget's places", 10*time.Second, 5*time.Millisecond, func() bool {
		return strangerSlots(k) == budget
	})
	time.Sleep(300 * time.Millisecond)
	if got := strangerSlots(k); got != budget {
		t.Fatalf("strangers hold %d places, want %d", got, budget)
	}
}

// With no bound of their own, strangers that fill every place the relay has
// are met by the relay's limit, 503 busy, which is what the protocol says a
// caller with no principal is bound by; not by 429 principal_busy.
func TestStrangersFillingTheRelayAreAnsweredBusy(t *testing.T) {
	const total = 3
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 100, 100
		c.Limits.Concurrent, c.Limits.PerPrincipal = total, 1
	})
	for range total {
		stall(t, k)
	}
	keystest.WaitFor(t, "the strangers to hold every place", 10*time.Second, 5*time.Millisecond, func() bool {
		return strangerSlots(k) == total
	})
	cert, _ := keystest.NewCert()
	never, _ := keys.NewSecret()
	status, hdr, body := k.call(k.http(cert, false), "POST", "/v1/enrol", wire.EnrolRequest{Secret: never.String()})
	if e, err := wire.DecodeError(body); status != 503 || err != nil || e.Code != wire.CodeBusy || hdr.Get("Retry-After") == "" {
		t.Fatalf("a stranger while strangers hold every place: %d %q (%v), Retry-After %q", status, body, err, hdr.Get("Retry-After"))
	}
}
