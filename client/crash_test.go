package client

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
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

// testTLS returns a server configuration with a certificate for 127.0.0.1 and
// a client configuration that trusts it, borrowed from net/http/httptest. The
// certificate is the same in every process.
func testTLS() (srv, client *tls.Config) {
	ts := httptest.NewUnstartedServer(nil)
	ts.StartTLS()
	defer ts.Close()
	pool := x509.NewCertPool()
	pool.AddCert(ts.Certificate())
	return &tls.Config{Certificates: ts.TLS.Certificates}, &tls.Config{RootCAs: pool}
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
	cfg := relayConfig(root)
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
	srvTLS, _ := testTLS()
	os.Stdout.WriteString("ready\n")
	fatal("Serve", s.Serve(ln, srvTLS))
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
func relayProcess(t *testing.T, root, addr string) (*exec.Cmd, chan struct{}) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestNetworkCrashHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "QUILL_RELAY_NETCRASH_ROOT="+root, "QUILL_RELAY_NETCRASH_ADDR="+addr)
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

// freeAddr returns a loopback address nothing is listening on.
func freeAddr(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func netCrash(t *testing.T, kills int, rng *rand.Rand) {
	root := t.TempDir()
	addr := freeAddr(t)
	_, clientTLS := testTLS()

	startRelay := func() (*exec.Cmd, chan struct{}) { return relayProcess(t, root, addr) }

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
			Endpoint: "https://" + addr, tlsConfig: clientTLS,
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

	for run := range kills {
		cmd, ready := startRelay()
		if run%3 != 0 { // two runs in three are killed after the relay is serving, one at any point
			select {
			case <-ready:
			case <-time.After(20 * time.Second):
				t.Error("the relay did not come up")
			}
		}
		time.Sleep(time.Duration(rng.IntN(120000)) * time.Microsecond)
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
	if kills >= 20 && total < 3*uint64(kills) {
		t.Fatalf("only %d records in %d kills: the test is not exercising the relay", total, kills)
	}
}
