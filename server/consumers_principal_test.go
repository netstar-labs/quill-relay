package server

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A principal whose consume grant is a prefix has a bound of its own on the consumer names the
// grant covers (limits.consumers_per_principal), so one of them cannot fill the topic's bound
// (limits.consumers_per_topic) and lock every other principal out. The count is of names in the
// principal's scope, deleted ones included, whoever made them. A grant that covers every name
// (consume "*") is bounded by the topic only: it would otherwise count everyone's names.
func TestConsumerNamesPerPrincipalBound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.json")
	keystest.WriteAccess(path, `{
		"mallory": {"read":["events"],"consume":{"events":["m-*"]}},
		"victim":  {"read":["events"],"consume":{"events":["v-*"]}},
		"admin":   {"read":["events"],"consume":{"events":["*"]}}
	}`)
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(t)
	cfg.Authorizer = rules
	cfg.Limits = Limits{ConsumersPerTopic: 12, ConsumersPerPrincipal: 3}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	consumer := func(name string) string { return base + "/consumers/" + name }
	register := func(principal, name string) {
		t.Helper()
		get[wire.ConsumerResponse](t, ts, "POST", consumer(name), principal, "", wire.RegisterRequest{})
	}
	full := func(method, path, principal string, body any) {
		t.Helper()
		_, h, _ := rawCall(t, ts, method, path, principal, "", body)
		if h.Get("Retry-After") != "60" {
			t.Errorf("%s %s: Retry-After %q, want 60", method, path, h.Get("Retry-After"))
		}
		e := refused(t, ts, method, path, principal, "", body, 503, wire.CodeConsumersFull)
		if want := "this principal is at its limit of 3 consumer names on the topic"; e.Message != want {
			t.Errorf("%s %s: message %q, want %q", method, path, e.Message, want)
		}
	}

	register("mallory", "m-1")
	register("mallory", "m-2")
	takeLease(t, ts, "mallory", "m-3", wire.LeaseRequest{}) // a lease creates a name too
	full("POST", consumer("m-4"), "mallory", wire.RegisterRequest{})
	full("POST", leasePath("m-5"), "mallory", wire.LeaseRequest{})
	// A name the principal already has is not refused: register again, and take the lease on m-2.
	register("mallory", "m-1")
	takeLease(t, ts, "mallory", "m-2", wire.LeaseRequest{})
	// Deleting frees the offset file and not the name (quill keeps the lock file), so it frees no room.
	get[struct{}](t, ts, "DELETE", consumer("m-1"), "mallory", "", nil)
	full("POST", consumer("m-4"), "mallory", wire.RegisterRequest{})
	register("mallory", "m-1")

	// Mallory's names are not the victim's: it has its own three.
	register("victim", "v-1")
	takeLease(t, ts, "victim", "v-2", wire.LeaseRequest{})

	// A grant that covers every name is bounded by the topic: 3 + 2 + 7 = 12, and the 13th is refused.
	for i := range 7 {
		register("admin", fmt.Sprintf("a-%d", i))
	}
	e := refused(t, ts, "POST", consumer("a-7"), "admin", "", wire.RegisterRequest{}, 503, wire.CodeConsumersFull)
	if want := "the topic is at its limit of 12 consumer names"; e.Message != want {
		t.Errorf("the topic's refusal: message %q, want %q", e.Message, want)
	}
}
