package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// linesOf returns the lines of logged that carry every one of the parts.
func linesOf(logged *keystest.Buffer, parts ...string) []string {
	var out []string
next:
	for _, l := range strings.Split(logged.String(), "\n") {
		for _, p := range parts {
			if !strings.Contains(l, p) {
				continue next
			}
		}
		out = append(out, l)
	}
	return out
}

// unavailableAuth is an Authenticator whose key store cannot answer.
type unavailableAuth struct{}

func (unavailableAuth) Authenticate(*http.Request) (string, error) {
	return "", errors.Join(ErrUnavailable, errors.New("the bindings could not be read"))
}

// Several bounds answer 503 busy, and the client is told which in the body. The
// relay's log is what an operator has, so its line says which bound was hit: the
// limit to raise, or the state the relay is in. Two different bounds that one
// principal meets in one minute are two lines, not one: the second would
// otherwise be counted as held back behind the first, and the operator would
// raise the limit the first line names.
func TestARefusalLineNamesTheBoundThatWasHit(t *testing.T) {
	logged, clock := &keystest.Buffer{}, newFakeClock()
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	cfg.now = clock.Now
	cfg.Limits = Limits{Leases: 1, Concurrent: 1, Waiting: 1, SlotWait: 1}
	s := start(t, cfg)
	ts := serveHandler(t, s)

	busy := func(step, principal, method, path string, body any) {
		t.Helper()
		status, _, out := rawCall(t, ts, method, path, principal, "", body)
		if e, err := wire.DecodeError(out); status != 503 || err != nil || e.Code != wire.CodeBusy {
			t.Fatalf("%s: %d %s, want 503 busy", step, status, out)
		}
	}
	// check wants the newest busy line of the principal to carry bound, and that
	// every bound met so far has its own line.
	seen := 0
	check := func(step, bound string) {
		t.Helper()
		seen++
		lines := linesOf(logged, "request refused", "principal=bob", "kind=busy")
		if len(lines) != seen {
			t.Fatalf("%s: %d busy lines for bob, want %d (one for each bound):\n%s", step, len(lines), seen, logged.String())
		}
		if last := lines[len(lines)-1]; !strings.Contains(last, "bound="+bound) {
			t.Errorf("%s: the line does not name %q:\n%s", step, bound, last)
		}
	}

	// The relay-wide lease cap, with the request slots idle.
	takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
	busy("the lease cap", "bob", "POST", leasePath("two"), wire.LeaseRequest{})
	check("the lease cap", "limits.leases")

	// The request-slot bound.
	if ref := s.slots.take("hog", 8, 1, "requests in flight"); ref != nil {
		t.Fatal(ref)
	}
	busy("the slot bound", "bob", "POST", leasePath("two"), wire.LeaseRequest{})
	check("the slot bound", "limits.concurrent")
	s.slots.release("hog")

	// The waiting-read bound.
	if ref := s.waiting.take("hog", 16, 1, "reads waiting"); ref != nil {
		t.Fatal(ref)
	}
	busy("the waiting-read bound", "bob", "GET", base+"/records?from=1&wait=1000", nil)
	check("the waiting-read bound", "limits.waiting")
	s.waiting.release("hog")

	// A closing relay.
	s.Close()
	busy("a closing relay", "bob", "POST", appendPath(testTopic), encoded(sid(1), 1, 1))
	check("a closing relay", "closing")
}

func TestARefusalLineNamesAnUnavailableKeyStore(t *testing.T) {
	logged := &keystest.Buffer{}
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	cfg.Authenticator = unavailableAuth{}
	ts := serveHandler(t, start(t, cfg))
	if status, _, out := rawCall(t, ts, "GET", base+"/records?from=1", "bob", "", nil); status != 503 {
		t.Fatalf("%d %s, want 503", status, out)
	}
	if lines := linesOf(logged, "request refused", "kind=busy", "bound=key_store"); len(lines) != 1 {
		t.Fatalf("the line does not name the key store:\n%s", logged.String())
	}
}

// A principal's own bounds answer 429 principal_busy under one code too.
func TestAPrincipalBusyLineNamesItsBound(t *testing.T) {
	logged := &keystest.Buffer{}
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	cfg.Limits = Limits{LeasesPerPrincipal: 1, PerPrincipal: 1}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
	refused(t, ts, "POST", leasePath("two"), "alice", "", wire.LeaseRequest{}, 429, wire.CodePrincipalBusy)
	if s.slots.take("alice", 1, 8, "requests in flight") != nil {
		t.Fatal("no place")
	}
	refused(t, ts, "POST", leasePath("one"), "alice", "", wire.LeaseRequest{}, 429, wire.CodePrincipalBusy)
	for _, bound := range []string{"limits.leases_per_principal", "limits.per_principal"} {
		if lines := linesOf(logged, "request refused", "kind=principal_busy", "bound="+bound); len(lines) != 1 {
			t.Errorf("no line names %s:\n%s", bound, logged.String())
		}
	}
}

// lease_held and lease_lost say which consumer on which topic, where the
// principal, who may hold many leases, would not.
func TestLeaseHeldAndLostLinesNameTheTopicAndConsumer(t *testing.T) {
	logged := &keystest.Buffer{}
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	ts := serveHandler(t, start(t, cfg))
	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	refused(t, ts, "POST", leasePath("billing"), "bob", "", wire.LeaseRequest{}, 409, wire.CodeLeaseHeld)
	refused(t, ts, "PUT", offsetPath("billing"), "alice", strings.Repeat("0", 32), wire.CommitRequest{Next: u64(5)}, 409, wire.CodeLeaseLost)
	for _, kind := range []string{"lease_held", "lease_lost"} {
		if lines := linesOf(logged, "request refused", "kind="+kind, "topic="+testTopic, "consumer=billing"); len(lines) != 1 {
			t.Errorf("the %s line does not name the topic and the consumer:\n%s", kind, logged.String())
		}
	}
}

// The enrolment budget's two refusals each carry a cause and name their bound:
// the second, 503 busy, was logged as cause <nil> and as every other busy.
func TestTheEnrolmentBudgetRefusalsCarryACauseAndTheirBound(t *testing.T) {
	never, _ := keys.NewSecret()
	attempt := func(k *keyed) {
		t.Helper()
		bad := keys.Token{Addr: k.addr, Pin: k.relay.Pin, Secret: never}.String()
		path := filepath.Join(t.TempDir(), "try.key")
		_, err := client.Enrol(context.Background(), bad, path)
		os.Remove(path)
		if err == nil {
			t.Fatal("a token nobody issued enrolled")
		}
	}
	for _, c := range []struct {
		name, kind, bound string
		edit              func(*Config, *KeysConfig)
	}{
		{"in all", wire.CodeBusy, "limits.enrol_attempts", func(c *Config, _ *KeysConfig) {
			c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 1, 100
		}},
		{"from one address", wire.CodeRateLimited, "limits.enrol_attempts_per_address", func(c *Config, _ *KeysConfig) {
			c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 100, 1
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			k := startKeyed(t, `{}`, c.edit)
			attempt(k)
			attempt(k) // over the budget
			lines := linesOf(k.log, "request refused", "kind="+c.kind)
			if len(lines) != 1 {
				t.Fatalf("%d lines of kind %s:\n%s", len(lines), c.kind, k.log.String())
			}
			if l := lines[0]; strings.Contains(l, "cause=<nil>") || !strings.Contains(l, "bound="+c.bound) || !strings.Contains(l, "cause=") {
				t.Errorf("the line has no cause, or does not name %s:\n%s", c.bound, l)
			}
		})
	}
}
