package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A lease keeps one quill consumer open, and with it one descriptor, so the leases the relay holds in all are bounded
// by limits.leases: a take over it is 503 busy with Retry-After 1, where it would otherwise run the process out of
// descriptors and fail as 500 storage. Every way a lease ends gives its slot back, and a renewal takes none.
func TestLeaseRelayWideCap(t *testing.T) {
	const other = "audit"
	otherLease := func(name string) string { return "/v1/topics/" + other + "/consumers/" + name + "/lease" }
	live := func(s *Server) int64 { return s.liveLeases.Load() }
	wantLive := func(s *Server, step string, want int64) {
		t.Helper()
		if got := live(s); got != want {
			t.Fatalf("%s: liveLeases = %d, want %d", step, got, want)
		}
	}
	atCap := func(t *testing.T, ts *httptest.Server, path, principal string, limit int) {
		t.Helper()
		status, h, out := rawCall(t, ts, "POST", path, principal, "", wire.LeaseRequest{})
		e, err := wire.DecodeError(out)
		if status != 503 || err != nil || e.Code != wire.CodeBusy {
			t.Fatalf("a take over the cap: %d %s, want 503 busy", status, out)
		}
		if h.Get("Retry-After") != "1" {
			t.Errorf("Retry-After %q, want 1", h.Get("Retry-After"))
		}
		if want := "the relay is at its limit of " + strconv.Itoa(limit) + " leases"; e.Message != want {
			t.Errorf("message %q, want %q", e.Message, want)
		}
	}

	t.Run("the cap, release, reload and a second topic", func(t *testing.T) {
		cfg := testConfig(t)
		cfg.Topics = append(cfg.Topics, Topic{Name: other, Log: quill.Config{Retention: -1}})
		cfg.Limits = Limits{Leases: 2}
		s := start(t, cfg)
		ts := serveHandler(t, s)
		wantLive(s, "at the start", 0)

		a := takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
		wantLive(s, "one take", 1)
		get[wire.LeaseResponse](t, ts, "POST", otherLease("two"), "bob", "", wire.LeaseRequest{})
		wantLive(s, "two takes, on two topics and two principals", 2)

		atCap(t, ts, leasePath("three"), "carol", 2)
		wantLive(s, "a refused take", 2)
		if _, err := os.Stat(filepath.Join(cfg.Root, testTopic, "consumers", "three.lock")); !os.IsNotExist(err) {
			t.Fatalf("a refused take opened the consumer: stat %v", err)
		}
		// A renewal is not a take: it reserves nothing and is not refused at the cap.
		get[wire.LeaseResponse](t, ts, "POST", leasePath("one"), "alice", a.Token, wire.LeaseRequest{})
		wantLive(s, "a renewal", 2)
		// Registering opens and closes a handle within the request and holds no slot.
		get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/reg", "carol", "", wire.RegisterRequest{})
		wantLive(s, "a registration", 2)

		get[wire.LeaseResponse](t, ts, "POST", leasePath("one"), "alice", a.Token, wire.LeaseRequest{Release: true})
		wantLive(s, "a release", 1)
		takeLease(t, ts, "carol", "three", wire.LeaseRequest{})
		wantLive(s, "a take after a release", 2)

		// A reload that removes the second topic drops its lease.
		if err := s.Reload(cfg.Topics[:1], Limits{Leases: 2}); err != nil {
			t.Fatal(err)
		}
		wantLive(s, "a reload that removes a topic", 1)

		// A reload that lowers the cap below the live count refuses new takes and ends no lease.
		takeLease(t, ts, "alice", "four", wire.LeaseRequest{})
		wantLive(s, "refilled", 2)
		if err := s.Reload(cfg.Topics[:1], Limits{Leases: 1}); err != nil {
			t.Fatal(err)
		}
		wantLive(s, "a reload that lowers the cap", 2)
		atCap(t, ts, leasePath("five"), "dave", 1)
		wantLive(s, "a take over the lowered cap", 2)

		s.Close()
		wantLive(s, "after Close", 0)
	})

	t.Run("a lease that expires gives its slot back", func(t *testing.T) {
		cfg := testConfig(t)
		// The two takes and the count must come before the first lease ends: 2 s leaves
		// a stalled machine room that 300 ms did not.
		cfg.Limits = Limits{Leases: 2, Lease: 2 * time.Second}
		s := start(t, cfg)
		ts := serveHandler(t, s)
		takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
		takeLease(t, ts, "bob", "two", wire.LeaseRequest{})
		wantLive(s, "two takes", 2)
		waitFor(t, "both leases to expire", func() bool { return live(s) == 0 })
		takeLease(t, ts, "carol", "three", wire.LeaseRequest{})
		wantLive(s, "a take after the expiry", 1)
	})

	t.Run("an abandoned lease gives its slot back when its time is out, not twice as late", func(t *testing.T) {
		// The relay's timer is a real one, so this one bounds real time: the slot
		// is back within one and a half leases of the take, which leaves a second
		// of slack each way at this length, and not at two.
		const lease = 2 * time.Second
		cfg := testConfig(t)
		cfg.Limits = Limits{Leases: 1, Lease: lease}
		s := start(t, cfg)
		ts := serveHandler(t, s)
		begun := time.Now()
		takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
		wantLive(s, "one take", 1)
		atCap(t, ts, leasePath("two"), "bob", 1)
		waitFor(t, "the abandoned lease to expire", func() bool { return live(s) == 0 })
		if took := time.Since(begun); took > lease*3/2 {
			t.Fatalf("the slot of a lease of %v came back after %v", lease, took)
		}
		takeLease(t, ts, "bob", "two", wire.LeaseRequest{})
		wantLive(s, "a take after the expiry", 1)
	})

	t.Run("a take whose consumer cannot be opened gives its slot back", func(t *testing.T) {
		cfg := testConfig(t)
		cfg.Limits = Limits{Leases: 2}
		s := start(t, cfg)
		ts := serveHandler(t, s)
		takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
		// A process on the relay host holds the consumer's lock: the take is 409 lease_held, after the slot was reserved.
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
		for range 3 {
			refused(t, ts, "POST", leasePath("local"), "bob", "", wire.LeaseRequest{}, 409, wire.CodeLeaseHeld)
		}
		wantLive(s, "failed takes", 1)
		takeLease(t, ts, "bob", "two", wire.LeaseRequest{})
		wantLive(s, "a take after the failed ones", 2)
	})
}

// The default cap is a quarter of the descriptor limit, or 1024 if that is lower, so that connections (half), leases
// (a quarter) and the relay's own files (the rest) do not exhaust the descriptors between them.
func TestDefaultLeases(t *testing.T) {
	for _, c := range []struct{ files, want int }{{160, 40}, {1024, 256}, {1 << 30, 1024}, {0, 0}} {
		if got := defaultLeases(c.files); got != c.want {
			t.Errorf("defaultLeases(%d) = %d, want %d", c.files, got, c.want)
		}
	}
}
