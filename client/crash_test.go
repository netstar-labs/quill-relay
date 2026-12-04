package client

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// T6 over the network (G1, G2, G4): a relay process serving TLS is killed with
// SIGKILL at randomised points and started again on the same root and port,
// while three Producers in this process keep appending and retrying on their
// streams, exactly as a real client would: through dropped connections, refused
// connections and answers that never came. At the end the central log holds
// every record the producers were told is durable, and each stream's records
// exactly once and in order.
//
// The helper is this test binary run again with QUILL_RELAY_NETCRASH_ROOT set.

const netCrashRunsEnv = "QUILL_RELAY_CRASH_RUNS"

// keyedRelay sets up what a real, authenticated relay on root needs, in dir:
// its key, and an access file that lets the principal "edge" use the test
// topic. client returns a key file for a client that is "edge".
type keyedRelay struct {
	dir, root, addr string
	relay           *keystest.Relay
}

func newKeyedRelay(t testing.TB, root, addr string) *keyedRelay {
	k := &keyedRelay{dir: t.TempDir(), root: root, addr: addr}
	k.relay = keystest.NewRelay(k.dir)
	keystest.WriteAccess(filepath.Join(k.dir, "access.json"), `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["*"]},"protect":true,"reset":["events"]}}`)
	return k
}

func (k *keyedRelay) client() string {
	path, id := k.relay.Client(k.dir, "https://"+k.addr)
	keystest.Bind(k.root, id, "edge")
	return path
}

// TestNetworkCrashHelper is the relay process that gets killed.
func TestNetworkCrashHelper(t *testing.T) {
	root := os.Getenv("QUILL_RELAY_NETCRASH_ROOT")
	if root == "" {
		t.Skip("the helper process of TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce")
	}
	fatal := func(what string, err error) {
		fmt.Printf("fatal %s: %v\n", what, err)
		os.Exit(3)
	}
	// Authenticated as a real relay is: by key, with the bindings and the
	// access file the test wrote.
	dir := os.Getenv("QUILL_RELAY_NETCRASH_KEYS")
	relayKeys, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: filepath.Join(dir, "relay.key")})
	if err != nil {
		fatal("OpenKeys", err)
	}
	rules, err := server.LoadRules(filepath.Join(dir, "access.json"))
	if err != nil {
		fatal("LoadRules", err)
	}
	cfg := relayConfig(root)
	cfg.Authenticator, cfg.Authorizer = relayKeys, rules
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 16 << 10}
	cfg.CheckpointInterval = 2 * time.Millisecond
	s, err := server.New(cfg)
	if err != nil {
		fatal("New", err)
	}
	var ln net.Listener
	for range 200 { // the port of the process killed a moment ago
		if ln, err = net.Listen("tcp", os.Getenv("QUILL_RELAY_NETCRASH_ADDR")); err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err != nil {
		fatal("listen", err)
	}
	os.Stdout.WriteString("ready\n")
	fatal("Serve", s.Serve(ln))
}

func TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce(t *testing.T) {
	runs := 1000
	if v := os.Getenv(netCrashRunsEnv); v != "" {
		runs, _ = strconv.Atoi(v)
	} else if testing.Short() {
		runs = 40
	}
	const roots = 8
	for r := range roots {
		t.Run(fmt.Sprintf("root%d", r), func(t *testing.T) {
			t.Parallel()
			netCrash(t, (runs+roots-1-r)/roots, rand.New(rand.NewPCG(uint64(r), 2026)))
		})
	}
}

// relayProcess runs the helper on root and addr, and returns it with a channel
// that is closed when it is serving.
func relayProcess(t *testing.T, k *keyedRelay) (*exec.Cmd, chan struct{}) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestNetworkCrashHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "QUILL_RELAY_NETCRASH_ROOT="+k.root, "QUILL_RELAY_NETCRASH_ADDR="+k.addr, "QUILL_RELAY_NETCRASH_KEYS="+k.dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			switch line := sc.Text(); {
			case line == "ready":
				close(ready)
			case len(line) > 5 && line[:5] == "fatal":
				t.Errorf("the relay said: %s", line)
			}
		}
	}()
	return cmd, ready
}

// The ports freeAddr chooses from: below every default ephemeral range (Linux
// starts at 32768, the BSDs and IANA at 49152), so that no outgoing connection
// or port-0 listener of any process takes one between the probe and the bind of
// the relay process.
const (
	freePortLo = 10000
	freePortHi = 30000
)

var (
	freeAddrMu    sync.Mutex
	freeAddrGiven = make(map[int]bool) // ports this process handed out
)

// freeAddr returns a loopback address nothing is listening on, outside the
// ephemeral range, and one no other call in this process has returned.
func freeAddr(t *testing.T) string {
	freeAddrMu.Lock()
	defer freeAddrMu.Unlock()
	for range 1000 {
		port := freePortLo + rand.IntN(freePortHi-freePortLo)
		if freeAddrGiven[port] {
			continue
		}
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			continue // in use by someone else
		}
		ln.Close()
		freeAddrGiven[port] = true
		return addr
	}
	t.Fatal("no free port below the ephemeral range")
	return ""
}

func netCrash(t *testing.T, kills int, rng *rand.Rand) {
	root := t.TempDir()
	addr := freeAddr(t)
	keyed := newKeyedRelay(t, root, addr)

	startRelay := func() (*exec.Cmd, chan struct{}) { return relayProcess(t, keyed) }

	// The writers: one Client, so one stream, each.
	const writers = 3
	var (
		stop     atomic.Bool
		wg       sync.WaitGroup
		clients  [writers]*Client
		streams  [writers]envelope.StreamID
		appended [writers]uint64 // the last sequence Append returned
		acked    [writers]atomic.Uint64
	)
	for i := range writers {
		c, err := Dial(Options{
			Identity:      keyed.client(),
			FlushInterval: time.Millisecond, RequestTimeout: 5 * time.Second, CloseTimeout: 20 * time.Second,
			// The relay is up for a tenth of a second at a time: a client that backed off for longer would never meet it.
			backoff: time.Millisecond, backoffTo: 8 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		clients[i] = c
		p := c.Topic(testTopic)
		streams[i] = p.StreamID()
		wrng := rand.New(rand.NewPCG(uint64(i), 7))
		wg.Go(func() {
			for !stop.Load() {
				batch := make([][]byte, 1+wrng.IntN(20))
				for j := range batch {
					batch[j] = payloadFor(appended[i] + uint64(j) + 1)
				}
				first, err := p.AppendBatch(batch)
				if err != nil || first != appended[i]+1 {
					t.Errorf("writer %d: AppendBatch = %d, %v", i, first, err)
					return
				}
				appended[i] += uint64(len(batch))
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				err = p.Sync(ctx, appended[i])
				cancel()
				if err != nil {
					t.Errorf("writer %d: Sync(%d): %v", i, appended[i], err)
					return
				}
				acked[i].Store(appended[i])
			}
		})
	}

	acknowledged := func() (n uint64) {
		for i := range acked {
			n += acked[i].Load()
		}
		return n
	}
	var served []bool // for each kill after the relay was serving: whether a writer was acknowledged before it
	for run := range kills {
		before := acknowledged()
		cmd, ready := startRelay()
		awaited := run%3 != 0 // two runs in three are killed after the relay is serving, one at any point
		if awaited {
			select {
			case <-ready:
			case <-time.After(20 * time.Second):
				t.Error("the relay did not come up")
			}
		}
		time.Sleep(time.Duration(rng.IntN(120000)) * time.Microsecond)
		if awaited {
			served = append(served, acknowledged() > before)
		}
		cmd.Process.Kill()
		cmd.Wait()
		if t.Failed() {
			break
		}
	}
	// One last relay, left running until every writer has been acknowledged.
	cmd, _ := startRelay()
	stop.Store(true)
	wg.Wait()
	var total uint64
	for i, c := range clients {
		if err := c.Close(); err != nil {
			t.Errorf("writer %d: Close: %v", i, err)
		}
		total += appended[i]
	}
	cmd.Process.Kill()
	cmd.Wait()
	if t.Failed() {
		return
	}
	for i := range clients {
		wantOnce(t, root, streams[i], appended[i])
	}
	t.Logf("%d kills; %d records acknowledged over the network, each stored once", kills, total)
	progressed := 0
	for _, p := range served {
		if p {
			progressed++
		}
	}
	t.Logf("%d of the %d kills after the relay was serving came after an acknowledgement", progressed, len(served))
	if kills >= 20 {
		if err := crashProgress(total, progressed, len(served)); err != nil {
			t.Fatalf("%v: the test is not exercising the relay", err)
		}
	}
}

// crashJudged is the fewest kills after the relay was serving from which
// crashProgress judges the share of them that came after an acknowledgement.
const crashJudged = 8

// crashProgress says whether the writers made progress through the kills, which is
// all the test's floor is for: a relay that never serves, or writers that never
// recover, would pass the checks of what is stored with nothing stored. It asks
// that records were acknowledged at all and, from crashJudged kills on, that at
// least one in 16 of the kills that came after the relay was serving (progressed of
// served) came after an acknowledgement in that relay's time. It does not ask for a
// number of records per kill. The relay serves for 120 ms or less before a kill, a
// time that does not stretch with the machine, and the records acknowledged in it
// fall with how long an acknowledgement takes there at that moment; the share of
// kills with any acknowledgement before them falls much less (measured here: two in
// three on a quiet machine, one in two with the machine's load average at about 90).
func crashProgress(total uint64, progressed, served int) error {
	switch {
	case total == 0:
		return errors.New("no record was acknowledged")
	case served >= crashJudged && progressed*16 < served:
		return fmt.Errorf("only %d records, and only %d of the %d kills after the relay was serving came after an acknowledgement", total, progressed, served)
	}
	return nil
}

// The floor of the crash test: what it passes and what it fails.
func TestCrashProgress(t *testing.T) {
	for _, tc := range []struct {
		name               string
		total              uint64
		progressed, served int
		fail               bool
	}{
		{"a quiet machine: two kills in three came after an acknowledgement", 1250, 55, 83, false},
		{"a loaded machine: one in two", 800, 41, 83, false},
		{"one kill in 16", 400, 5, 80, false},
		{"fewer than one in 16", 400, 4, 80, true},
		{"records, but no kill after an acknowledgement", 400, 0, 83, true},
		{"nothing acknowledged at all", 0, 0, 83, true},
		{"nothing acknowledged, and too few kills to judge the share", 0, 0, crashJudged - 1, true},
		{"too few kills to judge the share, something acknowledged", 40, 0, crashJudged - 1, false},
		{"as many kills as are judged, none after an acknowledgement", 40, 0, crashJudged, true},
		{"no kill after the relay was serving, something acknowledged", 40, 0, 0, false},
	} {
		if err := crashProgress(tc.total, tc.progressed, tc.served); (err != nil) != tc.fail {
			t.Errorf("%s: crashProgress(%d, %d, %d) = %v, want an error: %v", tc.name, tc.total, tc.progressed, tc.served, err, tc.fail)
		}
	}
}

// A port that freeAddr hands out is given back to the operating system before
// the relay process binds it. In the system's ephemeral range (from 32768 on
// Linux, from 49152 on the BSDs and by default) other test processes running
// at the same time take ports from the same allocator with every listener and
// dial, so the bind of the helper could meet a port someone else holds. The
// address is therefore taken from below that range, and no two callers in this
// process get the same one.
func TestFreeAddrStaysOutOfTheEphemeralRange(t *testing.T) {
	const ephemeralFloor = 32768
	seen := make(map[string]bool)
	for range 200 {
		addr := freeAddr(t)
		_, p, err := net.SplitHostPort(addr)
		if err != nil {
			t.Fatal(err)
		}
		if port, _ := strconv.Atoi(p); port >= ephemeralFloor {
			t.Fatalf("freeAddr gave %s: in the range the operating system hands out for outgoing connections and for port 0", addr)
		}
		if seen[addr] {
			t.Fatalf("freeAddr gave %s twice", addr)
		}
		seen[addr] = true
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatalf("freeAddr gave %s, which cannot be bound: %v", addr, err)
		}
		ln.Close()
	}
}
