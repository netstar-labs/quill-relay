package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Deleting a consumer ends its protection, so it needs the protect grant when
// the consumer is protected: one a principal registered, one the operator
// declared, and one whose file is damaged (quill lets it hold back everything).
// An unprotected consumer is still the consume grant's to delete.
func TestDeletingAProtectedConsumerNeedsTheProtectGrant(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics = []Topic{{Name: testTopic, Log: quill.Config{Retention: -1, ProtectedConsumers: []string{"a-declared"}}}}
	cfg.Authorizer = rules{
		"admin": {read: []string{testTopic}, consumerPrefix: "a", protect: true},
		"alice": {read: []string{testTopic}, consumerPrefix: "a"},
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	consumer := func(name string) string { return base + "/consumers/" + name }
	protected := func(name string) bool {
		t.Helper()
		for _, c := range get[wire.ConsumersResponse](t, ts, "GET", base+"/consumers", "admin", "", nil).Consumers {
			if c.Name == name {
				return c.Protected
			}
		}
		t.Fatalf("consumer %s is not there", name)
		return false
	}

	get[wire.ConsumerResponse](t, ts, "POST", consumer("a-shared"), "admin", "", wire.RegisterRequest{Protect: true})
	get[wire.ConsumerResponse](t, ts, "POST", consumer("a-plain"), "alice", "", wire.RegisterRequest{})
	damaged := filepath.Join(cfg.Root, testTopic, "consumers", "a-damaged")
	if err := os.WriteFile(damaged, []byte("not a consumer file"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"a-shared", "a-declared", "a-damaged"} {
		refused(t, ts, "DELETE", consumer(name), "alice", "", nil, 403, wire.CodeForbidden)
		if _, err := os.Stat(filepath.Join(cfg.Root, testTopic, "consumers", name)); err != nil {
			t.Errorf("%s is gone after a refused delete: %v", name, err)
		}
	}
	if !protected("a-shared") || !protected("a-declared") {
		t.Fatal("a refused delete changed a consumer's protection")
	}
	// A leased protected consumer is 409 first, for the one without the grant too.
	lease := get[wire.LeaseResponse](t, ts, "POST", consumer("a-shared")+"/lease", "alice", "", wire.LeaseRequest{})
	refused(t, ts, "DELETE", consumer("a-shared"), "alice", "", nil, 409, wire.CodeLeaseHeld)
	get[wire.LeaseResponse](t, ts, "POST", consumer("a-shared")+"/lease", "alice", lease.Token, wire.LeaseRequest{Release: true})
	// A consumer that is not there is 404 for the one that may not delete a protected one.
	refused(t, ts, "DELETE", consumer("a-never"), "alice", "", nil, 404, wire.CodeUnknownConsumer)
	// The consume grant still retires an unprotected consumer.
	if status, _, out := rawCall(t, ts, "DELETE", consumer("a-plain"), "alice", "", nil); status != 200 {
		t.Fatalf("delete of an unprotected consumer: %d %s", status, out)
	}
	// With the protect grant, the protected ones go.
	for _, name := range []string{"a-shared", "a-declared", "a-damaged"} {
		if status, _, out := rawCall(t, ts, "DELETE", consumer(name), "admin", "", nil); status != 200 {
			t.Fatalf("delete of %s with the protect grant: %d %s", name, status, out)
		}
	}
}
