package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The edges of the lease table, each pinned by a test that takes no sleep: the
// clock is a fake and the real timer, set for an hour, never fires.

// A timer that had already fired when a takeover or a release ended its lease
// runs expire against that old lease. It must leave the new holder alone: not
// drop its lease from the table, and not give the relay-wide slot back a second
// time, which would let one lease more than the limit in.
func TestAStaleExpiryLeavesTheNewHoldersLeaseAlone(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Limits = Limits{Lease: time.Hour}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	tp := s.topic(testTopic)

	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	tp.lmu.Lock()
	stale := tp.leases["billing"]
	tp.lmu.Unlock()
	clock.Advance(3600) // alice's time has come; her timer is the one that "already fired"
	takeLease(t, ts, "bob", "billing", wire.LeaseRequest{})
	tp.lmu.Lock()
	current := tp.leases["billing"]
	tp.lmu.Unlock()
	if current == nil || current == stale || current.principal != "bob" {
		t.Fatalf("bob's take did not replace alice's lease: %+v", current)
	}

	tp.expire("billing", stale)

	tp.lmu.Lock()
	got := tp.leases["billing"]
	tp.lmu.Unlock()
	if got != current {
		t.Errorf("a stale expiry changed the lease table: %+v, want bob's lease %+v", got, current)
	}
	if n := s.liveLeases.Load(); n != 1 {
		t.Errorf("relay-wide leases after a stale expiry: %d, want 1", n)
	}
	// And bob's lease is still his: the consumer's handle was not closed under him.
	if info := get[wire.ConsumersResponse](t, ts, "GET", base+"/consumers", "bob", "", nil); len(info.Consumers) != 1 || !info.Consumers[0].Leased {
		t.Errorf("consumers after a stale expiry: %+v, want billing leased", info.Consumers)
	}
}

// Only a valid consumer name counts against limits.consumers_per_topic: a temp file or any other
// file in the consumers directory is not a consumer's, and does not take a name's place.
func TestAFileInTheConsumersDirectoryThatIsNotAConsumersIsNotCounted(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{ConsumersPerTopic: 1}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	dir := filepath.Join(s.topic(testTopic).cfg.Dir, consumersDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Neither of these is a valid name once the lock suffix is cut off ('.' is not allowed in one).
	for _, stray := range []string{"x.tmp", "x.tmp" + lockSuffix} {
		if err := os.WriteFile(filepath.Join(dir, stray), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	// The limit is in force: the one name the stray files did not take is now taken.
	refused(t, ts, "POST", leasePath("other"), "alice", "", wire.LeaseRequest{}, 503, wire.CodeConsumersFull)
}

// The expiry that a 409 lease_held carries is in whole seconds and never early:
// a client that waits until it is up is not told "held" again by a lease that
// still has part of a second to run. The fake clock is half a second past a whole
// second, so that rounding down is told from rounding up.
func TestTheExpiryOfALeaseHeldAnswerIsNeverEarly(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = func() time.Time { return clock.Now().Add(500 * time.Millisecond) }
	cfg.Limits = Limits{Lease: time.Hour}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	tp := s.topic(testTopic)

	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	tp.lmu.Lock()
	expires := tp.leases["billing"].expires
	tp.lmu.Unlock()
	if expires.Nanosecond() == 0 {
		t.Fatalf("the lease ends on a whole second, %v: the test cannot tell the rounding", expires)
	}
	e := refused(t, ts, "POST", leasePath("billing"), "bob", "", wire.LeaseRequest{}, 409, wire.CodeLeaseHeld)
	told := time.Unix(e.Expires, 0)
	if told.Before(expires) || !told.Before(expires.Add(time.Second)) {
		t.Fatalf("lease_held says expires %v for a lease that ends at %v, want the whole second at or after it, less than one second later", told, expires)
	}
}

// A consumer that a process on the relay host holds is 409 lease_held with no
// expires (docs/protocol.md, the status table): the relay has no lease whose end it
// could name, and a number there would send a client to retry at a time that means
// nothing. The key is absent from the body, not zero in it (A7 second reader, Y-132:
// classify's row for a local holder gained an expires, and the only tests of that 409
// decode it and look at the code).
func TestALeaseHeldAnswerForALocalHolderHasNoExpires(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := serveHandler(t, s)
	r, err := quill.OpenReader(filepath.Join(cfg.Root, testTopic), quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	local, err := r.Consumer("local", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	for _, c := range []struct {
		name, method, path string
		body               any
	}{
		{"a take", "POST", leasePath("local"), wire.LeaseRequest{}},
		{"a registration", "POST", base + "/consumers/local", wire.RegisterRequest{}},
		{"a deletion", "DELETE", base + "/consumers/local", nil},
	} {
		status, _, out := rawCall(t, ts, c.method, c.path, "alice", "", c.body)
		e, err := wire.DecodeError(out)
		if status != 409 || err != nil || e.Code != wire.CodeLeaseHeld {
			t.Fatalf("%s of a consumer a local process holds: %d %s, want 409 %s", c.name, status, out, wire.CodeLeaseHeld)
		}
		var raw map[string]any
		if err := json.Unmarshal(out, &raw); err != nil {
			t.Fatalf("%s: %v: %s", c.name, err, out)
		}
		if _, ok := raw["expires"]; ok || e.Expires != 0 {
			t.Errorf("%s of a consumer a local process holds says expires: %s", c.name, out)
		}
	}
}

// A lease past its time is not leased, though its timer has not run yet: the consumers
// listing says so by the clock, not by the table.
func TestAConsumerWhoseLeaseHasPassedItsTimeIsListedAsNotLeased(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Limits = Limits{Lease: time.Hour}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	leased := func() bool {
		t.Helper()
		out := get[wire.ConsumersResponse](t, ts, "GET", base+"/consumers", "alice", "", nil)
		if len(out.Consumers) != 1 || out.Consumers[0].Name != "billing" {
			t.Fatalf("consumers: %+v", out.Consumers)
		}
		return out.Consumers[0].Leased
	}
	if !leased() {
		t.Fatal("a lease that is running is listed as not leased")
	}
	clock.Advance(3599)
	if !leased() {
		t.Fatal("a lease with a second left is listed as not leased")
	}
	clock.Advance(1) // exactly its time
	if leased() {
		t.Fatal("a lease at its time is listed as leased")
	}
}
