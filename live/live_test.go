// Package live is the container topology tier (T25): one relay and several
// edge hosts as real machines, with real kills, a partition and a flood. It
// is not part of the ordinary suite: every test skips unless
// QUILL_RELAY_LIVE_NODES says how many edges to run. It needs Apple's
// container CLI with its service started, and the alpine:3.20 image.
//
//	container system start
//	QUILL_RELAY_LIVE_NODES=3 GOWORK=off go test -count=1 -timeout 30m -v ./live/
//
// The rules it follows (docs/design/build-prompt.md, "Live topology tier"):
// processes are restarted, never containers, because a restarted container
// gets a new address; a fault is held open by a flag file and asserted to be
// in effect before anything is said about recovery; durability is asserted,
// not acknowledgement; and every container is removed at the end, on failure
// and on interrupt too.
package live

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

const (
	nodesEnv = "QUILL_RELAY_LIVE_NODES"
	image    = "alpine:3.20"
	prefix   = "qrlive-" // every container this tier makes
	port     = "7443"
	topic    = "events"

	// perAddress is the relay's bound on the connections of one address
	// (limits.conns_per_address, 128 by default).
	perAddress = 128

	// minKills is how many of scenario 3's four kills must find a relay to kill.
	minKills = 3
)

// ranLive is set when TestLive got past its skip: the tier was asked for and
// the test was selected.
var ranLive atomic.Bool

// TestMain makes a run that was asked for the tier and ran none of it fail:
// `go test -run` with a name that matches nothing exits 0 and prints only a
// warning, and a green exit that ran nothing is how a scenario goes unchecked.
func TestMain(m *testing.M) {
	code := m.Run()
	list := flag.Lookup("test.list")
	if n, _ := strconv.Atoi(os.Getenv(nodesEnv)); n >= 2 && code == 0 && !ranLive.Load() && (list == nil || list.Value.String() == "") {
		fmt.Fprintf(os.Stderr, "FAIL: %s is set, and the -run filter %q selects no test of the live tier (TestLive)\n", nodesEnv, flag.Lookup("test.run").Value)
		code = 1
	}
	os.Exit(code)
}

// supervise runs one program again whenever it ends, unless a flag file says
// to hold it down. A test kills the program; the container, and its address,
// stay.
const supervise = `#!/bin/sh
name=$1; shift
while :; do
	if [ -e /qr/data/hold-$name ]; then sleep 0.1; continue; fi
	"$@" >>/qr/data/$name.log 2>&1
	echo "$name $?" >>/qr/data/exits
	sleep 0.2
done
`

type harness struct {
	t        *testing.T
	run      string
	dir      string // on this host: bin/, relay/, edge-N/
	relay    string // the relay's container
	addr     string // the relay's address, ip:port
	edges    []*edge
	observer *client.Client // a client on this host that may read everything
	obsKey   string
	obsToken string // the observer's one-time token, spent
	lastDial string // what the last dial of the relay did, for a failure's message
	relayKey string // the relay's key file, in the relay's container: tokens are issued with it

	mu     sync.Mutex
	cursor uint64                                // central records read so far
	seen   map[envelope.StreamID][]client.Record // by stream, in central order
}

type edge struct {
	name      string // the principal, and the host name in payloads
	container string
	ip        string
	dir       string // this host's path of the container's /qr/data
	id        envelope.StreamID
	token     string // the one-time token it was enrolled with, spent
	rewound   bool   // its stream was reset: it may hold a record twice, by design
}

// ctr runs the container CLI.
func ctr(args ...string) (string, error) {
	out, err := exec.Command("container", args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("container %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

func (h *harness) must(out string, err error) string {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

// sh runs a shell command inside a container.
func sh(container, command string) (string, error) {
	return ctr("exec", container, "sh", "-c", command)
}

// removeAll removes every container whose name begins with want.
func removeAll(want string) {
	out, err := ctr("ls", "-a")
	if err != nil {
		return
	}
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && strings.HasPrefix(fields[0], want) {
			ctr("rm", "-f", fields[0])
		}
	}
}

func (h *harness) waitFor(what string, limit time.Duration, cond func() bool) {
	h.t.Helper()
	for deadline := time.Now().Add(limit); !cond(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out after %v waiting for %s", limit, what)
		}
	}
}

// hold and release set and clear the flag that keeps a program down.
func (h *harness) hold(dir, program string) {
	h.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "hold-"+program), nil, 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) release(dir, program string) {
	h.t.Helper()
	if err := os.Remove(filepath.Join(dir, "hold-"+program)); err != nil {
		h.t.Fatal(err)
	}
}

// match is the pattern that finds a program's own process by its command
// line: it begins with the binary's path, which the supervisor's (sh
// /qr/bin/supervise …) and the probing shell's (sh -c …) do not.
func match(process string) string { return "'^/qr/bin/" + process + "( |$)'" }

// kill sends SIGKILL to a program in a container and reports whether there was
// a process to signal (pkill exits 0 for a match). It is not an error if the
// program is not running at that moment; a scenario that counts on its kills
// counts the true results.
func kill(container, process string) bool {
	_, err := sh(container, "pkill -KILL -f "+match(process))
	return err == nil
}

// probe reports whether the program runs in the container. pgrep exits 1 when
// nothing matches; a probe that fails any other way (the container CLI, the
// exec) could not look, and that is an error, not an answer: "not running"
// read from a probe that was blind is how a flake looked like a dead program.
func probe(container, process string) (bool, error) {
	out, err := sh(container, "pgrep -f "+match(process))
	if err == nil {
		return true, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("the probe for %s in %s could not look: %w (output %q)", process, container, err, out)
}

// running is probe, with a probe error a failure of the test.
func (h *harness) running(container, process string) bool {
	h.t.Helper()
	up, err := probe(container, process)
	if err != nil {
		h.t.Fatal(err)
	}
	return up
}

// state is what a container's supervisors and programs were doing, for the
// message of a failure: the processes and the exits the supervisors logged.
func state(container string) string {
	out, err := sh(container, "ps; echo --- exits; tail -8 /qr/data/exits; ls /qr/data | grep hold-")
	if err != nil {
		return fmt.Sprintf("(the state of %s could not be read: %v)", container, err)
	}
	return out
}

func pid(container, process string) string {
	out, _ := sh(container, "pgrep -f "+match(process))
	return strings.TrimSpace(out)
}

// down holds a program down, kills it, and returns once it is seen to be gone.
func (h *harness) down(container, dir, program, process string) {
	h.t.Helper()
	// The probe must be able to see the program before its "gone" means anything.
	// A supervised program that ended a moment ago is started again within a
	// fraction of a second: look for a few seconds before calling it down.
	deadline := time.Now().Add(5 * time.Second)
	for !h.running(container, process) {
		if time.Now().After(deadline) {
			h.t.Fatalf("%s is not running in %s before it is killed, after 5s of looking; the probe saw no process:\n%s", process, container, state(container))
		}
		time.Sleep(100 * time.Millisecond)
	}
	h.hold(dir, program)
	kill(container, process)
	h.waitFor(process+" to be gone from "+container, 20*time.Second, func() bool { return !h.running(container, process) })
	// The supervisor may have been between its look at the flag and its exec when
	// the flag was written: it then starts the program a moment after the kill
	// found nothing, and "gone" was seen before it was there. A run of the live
	// tier kept the proof: the edge writer, held down for a restore, was started
	// inside it and failed on the directory being replaced. Look again, and kill
	// what was started.
	for range 3 {
		time.Sleep(500 * time.Millisecond)
		if !h.running(container, process) {
			return
		}
		kill(container, process)
		h.waitFor(process+" to be gone from "+container+" the second time", 20*time.Second, func() bool { return !h.running(container, process) })
	}
}

func address(t *testing.T, container string) string {
	t.Helper()
	out, err := ctr("inspect", container)
	if err != nil {
		t.Fatal(err)
	}
	var info []struct {
		Status struct {
			Networks []struct {
				IPv4Address string `json:"ipv4Address"`
			} `json:"networks"`
		} `json:"status"`
	}
	if err := json.Unmarshal([]byte(out), &info); err != nil || len(info) != 1 || len(info[0].Status.Networks) == 0 {
		t.Fatalf("container inspect %s: %v: %s", container, err, out)
	}
	ip, _, _ := strings.Cut(info[0].Status.Networks[0].IPv4Address, "/")
	return ip
}

// bringUp builds the binaries, starts the relay and n edges, and enrols every
// client with a one-time token issued on the relay's host and redeemed on the
// client's: the "token enrolment across hosts" scenario is how the topology
// comes to exist at all.
func bringUp(t *testing.T, n int) *harness {
	var id [4]byte
	rand.Read(id[:])
	h := &harness{t: t, run: hex.EncodeToString(id[:]), seen: map[envelope.StreamID][]client.Record{}}
	if out, err := ctr("system", "status"); err != nil || !strings.Contains(out, "running") {
		t.Fatalf("the container service is not running: run `container system start` first\n%s", out)
	}
	// A container left by an earlier run is removed, never used.
	removeAll(prefix)
	// The run's files are in this package's directory, under .run/, which git
	// ignores; a bind mount is what makes them a container's /qr.
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	h.dir = filepath.Join(here, ".run", h.run)
	if err := os.MkdirAll(filepath.Join(h.dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	mine := prefix + h.run + "-"
	cleanup := func() {
		if h.observer != nil {
			h.observer.Close()
		}
		removeAll(mine)
		if !t.Failed() {
			os.RemoveAll(h.dir)
		} else {
			t.Logf("the run's files are kept in %s", h.dir)
		}
	}
	t.Cleanup(cleanup)
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)
	go func() {
		<-interrupted
		removeAll(mine)
		os.Exit(1)
	}()

	// Nothing is built inside a container: the binaries are cross-compiled here.
	for _, pkg := range []string{"./cmd/quill-relayd", "./cmd/quill-ship", "./cmd/quill-relay", "./live/edgewriter"} {
		build := exec.Command("go", "build", "-o", filepath.Join(h.dir, "bin")+"/", pkg)
		build.Dir = ".."
		build.Env = append(os.Environ(), "GOWORK=off", "GOOS=linux", "GOARCH="+runtime.GOARCH, "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", pkg, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(h.dir, "bin", "supervise"), []byte(supervise), 0o755); err != nil {
		t.Fatal(err)
	}
	start := func(name, data, command string, extra ...string) string {
		container := mine + name
		args := append([]string{"run", "-d", "--name", container, "-m", "256m"}, extra...)
		args = append(args, "-v", filepath.Join(h.dir, "bin")+":/qr/bin", "-v", data+":/qr/data", image, "sh", "-c", command)
		h.must(ctr(args...))
		return container
	}

	// The relay.
	relayDir := filepath.Join(h.dir, "relay")
	os.MkdirAll(relayDir, 0o755)
	relayKey := keystest.NewRelay(relayDir)
	principals := `"observer":{"read":["*"],"consume":{"*":["*"]}}`
	for i := range n {
		principals += fmt.Sprintf(`,"edge-%d":{"append":["%s"],"reset":["%s"]}`, i, topic, topic)
	}
	keystest.WriteAccess(filepath.Join(relayDir, "access.json"), "{"+principals+"}")
	h.writeRelayConfig(`"key":"/qr/data/relay.key"`)
	h.relay = start("relay", relayDir, "sh /qr/bin/supervise relayd /qr/bin/quill-relayd -config /qr/data/relay.json", "--cap-add", "CAP_NET_ADMIN")
	h.addr = net.JoinHostPort(address(t, h.relay), port)
	h.waitFor("the relay to listen", 60*time.Second, func() bool {
		c, err := net.DialTimeout("tcp", h.addr, time.Second)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	h.relayKey = "/qr/data/relay.key"
	issue := h.issue

	// The observer, on this host: enrolled over the network like any client.
	h.obsKey = filepath.Join(h.dir, "observer.key")
	h.obsToken = issue("observer")
	if who, err := client.Enrol(context.Background(), h.obsToken, h.obsKey); err != nil || who != "observer" {
		t.Fatalf("enrolling the observer: %q, %v", who, err)
	}
	if f, err := keys.Load(h.obsKey); err != nil || len(f.Pins) != 1 || f.Pins[0] != relayKey.Pin {
		t.Fatalf("the observer's key file does not pin the relay's key: %v", err)
	}
	h.observer = h.dialObserver()

	// The edges: a writer and a shipper each, both held down until the host is enrolled.
	for i := range n {
		e := &edge{name: fmt.Sprintf("edge-%d", i), dir: filepath.Join(h.dir, fmt.Sprintf("edge-%d", i))}
		os.MkdirAll(e.dir, 0o755)
		h.hold(e.dir, "writer")
		h.hold(e.dir, "ship")
		e.container = start(e.name, e.dir, fmt.Sprintf(
			"sh /qr/bin/supervise writer /qr/bin/edgewriter -dir /qr/data/log -host %s -run %s & "+
				"exec sh /qr/bin/supervise ship /qr/bin/quill-ship run -dir /qr/data/log -identity /qr/data/edge.key -topic %s",
			e.name, h.run, topic))
		e.ip = address(t, e.container)
		h.edges = append(h.edges, e)
	}
	for _, e := range h.edges {
		e.token = issue(e.name)
		out := h.must(sh(e.container, "/qr/bin/quill-relay enrol -out /qr/data/edge.key "+e.token))
		if !strings.Contains(out, "enrolled as "+e.name) {
			t.Fatalf("%s: enrol said %q", e.name, out)
		}
		h.release(e.dir, "writer")
	}
	for _, e := range h.edges {
		h.waitFor(e.name+"'s log to exist", 30*time.Second, func() bool { return h.edgeHead(e) > 0 })
		r, err := quill.OpenReader(filepath.Join(e.dir, "log"), quill.ReaderOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hex.Decode(e.id[:], []byte(r.ID())); err != nil {
			t.Fatal(err)
		}
		r.Close()
		h.release(e.dir, "ship")
	}
	return h
}

// issue has the relay issue a one-time token for a principal, on the relay's
// host, as an operator would.
func (h *harness) issue(principal string) string {
	h.t.Helper()
	out := h.must(sh(h.relay, fmt.Sprintf("/qr/bin/quill-relay enrol issue -root /qr/data/root -key %s -addr %s -principal %s -by live", h.relayKey, h.addr, principal)))
	return strings.TrimSpace(out)
}

// writeRelayConfig writes the relay's configuration, with the given key fields.
func (h *harness) writeRelayConfig(keyFields string) {
	h.t.Helper()
	cfg := fmt.Sprintf(`{"listen":"0.0.0.0:%s","root":"/qr/data/root","access":"/qr/data/access.json","topics":{"%s":{"retention":"-1s"},"private":{"retention":"-1s"}},%s}`, port, topic, keyFields)
	if err := os.WriteFile(filepath.Join(h.dir, "relay", "relay.json"), []byte(cfg), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) dialObserver() *client.Client {
	h.t.Helper()
	c, err := client.Dial(client.Options{Identity: h.obsKey, RequestTimeout: 10 * time.Second})
	if err != nil {
		h.t.Fatal(err)
	}
	return c
}

// edgeHead is the last record durable in an edge's log, read from its files.
func (h *harness) edgeHead(e *edge) uint64 {
	r, err := quill.OpenReader(filepath.Join(e.dir, "log"), quill.ReaderOptions{})
	if err != nil {
		return 0
	}
	defer r.Close()
	head, err := r.Head()
	if err != nil {
		return 0
	}
	return head
}

// edgeRecords reads an edge's log, sequences from … to, from its files.
func (h *harness) edgeRecords(e *edge, from, to uint64) map[uint64]string {
	h.t.Helper()
	r, err := quill.OpenReader(filepath.Join(e.dir, "log"), quill.ReaderOptions{})
	if err != nil {
		h.t.Fatal(err)
	}
	defer r.Close()
	out := map[uint64]string{}
	err = r.Scan(from, int(to-from+1), func(rec quill.Record) bool {
		out[rec.Seq] = string(rec.Payload)
		return true
	})
	if err != nil {
		h.t.Fatalf("%s: reading its log: %v", e.name, err)
	}
	return out
}

// pull reads what the central topic has gained, through the relay, as a
// remote reader would. It returns false if the relay could not be asked.
func (h *harness) pull() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for rec, err := range h.observer.Reader(topic).Records(ctx, h.cursor+1) {
		if err != nil {
			return false
		}
		if rec.Seq != h.cursor+1 {
			h.t.Fatalf("the central log gave sequence %d after %d", rec.Seq, h.cursor)
		}
		h.cursor = rec.Seq
		h.seen[rec.StreamID] = append(h.seen[rec.StreamID], rec)
	}
	return true
}

// stored returns the central records of an edge's stream, in central order.
func (h *harness) stored(e *edge) []client.Record {
	h.pull()
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.seen[e.id])
}

// mark is the highest stream sequence of an edge that the central log holds.
func (h *harness) mark(e *edge) uint64 {
	var top uint64
	for _, r := range h.stored(e) {
		top = max(top, r.StreamSeq)
	}
	return top
}

// converge waits until every edge record durable at the edge now is in the
// central log, and then checks each edge's stream: its records are the edge
// log's, under its own principal, each once and in order. This is G1, G2, G4
// and G5 on real hosts.
func (h *harness) converge(what string) {
	h.t.Helper()
	for _, e := range h.edges {
		target := h.edgeHead(e)
		h.waitFor(fmt.Sprintf("%s: %s's record %d at the relay", what, e.name, target), 90*time.Second, func() bool { return h.mark(e) >= target })
		h.check(what, e, target)
		h.noLoss(what, e)
	}
}

// noLoss fails if an edge's shipper had to ship again from the relay's mark.
// That is the shipper's defence for records the relay does not hold although
// the shipper sent them (decision 93): it makes the end state right, so a
// check of the end state cannot see that records were lost on the way. Neither
// a relay that syncs before it acknowledges nor a client that retries a batch
// it did not get through ever needs it; the lines are in the shipper's log
// when one of them does not hold. A reset stream is shipped again by design.
func (h *harness) noLoss(what string, e *edge) {
	h.t.Helper()
	if e.rewound {
		return
	}
	log, err := os.ReadFile(filepath.Join(e.dir, "ship.log"))
	if err != nil {
		return // the shipper has not run
	}
	for _, line := range strings.Split(string(log), "\n") {
		for _, lost := range []string{"shipping again from the relay's mark", "the relay's mark is below this shipper's offset", "recorded a gap in the stream"} {
			if strings.Contains(line, lost) {
				h.t.Fatalf("%s: %s's shipper had to repair a loss: records were lost between it and the relay, and shipped again:\n%s", what, e.name, line)
			}
		}
	}
}

// payloadScenario is the scenario a record was written in: the fourth field
// of the payload edgewriter makes, "?" for a payload that has none.
func payloadScenario(payload string) string {
	if f := strings.Fields(payload); len(f) >= 5 {
		return f[3]
	}
	return "?"
}

// scenario tells every edge writer which scenario, or phase of one, its
// records are written in from now on, and returns once each has written a
// record that says so: the records after that are the scenario's. The file
// is the writer's, read for every record; it is written whole and moved into
// place so that a writer never reads half a name.
func (h *harness) scenario(tag string) {
	h.t.Helper()
	for _, e := range h.edges {
		path := filepath.Join(e.dir, "log.scn")
		if err := os.WriteFile(path+".tmp", []byte(tag+"\n"), 0o644); err != nil {
			h.t.Fatal(err)
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			h.t.Fatal(err)
		}
	}
	for _, e := range h.edges {
		h.waitFor(e.name+"'s writer to write under "+tag, 30*time.Second, func() bool {
			head := h.edgeHead(e)
			return head > 0 && payloadScenario(h.edgeRecords(e, head, head)[head]) == tag
		})
	}
}

// delivered requires that at least min records an edge wrote under a scenario
// are at the relay. Called after a converge, which has shown that every record
// the edge holds is there once and in order, it says that the scenario's own
// records, written while its fault was in effect, are among them.
func (h *harness) delivered(e *edge, tag string, min int) {
	h.t.Helper()
	n := 0
	for _, r := range h.stored(e) {
		if payloadScenario(string(r.Payload)) == tag {
			n++
		}
	}
	if n < min {
		h.t.Fatalf("%s: %d records written under %s are at the relay, want at least %d", e.name, n, tag, min)
	}
}

// steady waits until every shipper has been acknowledged since it last
// started: the same process, and the relay's mark for its edge has moved. A
// fault applied before that finds a shipper in its start-up check, which asks
// the relay what it holds and repairs what a kill did to it, not in its send
// loop, where a batch is in flight.
func (h *harness) steady(what string) {
	h.t.Helper()
	for _, e := range h.edges {
		var started string
		var at uint64
		h.waitFor(fmt.Sprintf("%s: %s's shipper to be acknowledged since its last start", what, e.name), 60*time.Second, func() bool {
			p := pid(e.container, "quill-ship")
			if p == "" || p != started {
				started, at = p, h.mark(e)
				return false
			}
			return h.mark(e) > at
		})
	}
}

// spentTokensRefused redeems tokens that were redeemed, over the network, from
// this host, as the holder of a copy of one would: an observer's, and an
// edge's (a principal that may append). The relay must refuse each with 403
// enrol_refused; no key file may be left, and the relay must hold the same keys
// and tokens as before.
func (h *harness) spentTokensRefused() {
	h.t.Helper()
	listing := func() string {
		return h.must(sh(h.relay, "/qr/bin/quill-relay enrol list -root /qr/data/root"))
	}
	before := listing()
	if strings.Count(before, "key ") != len(h.edges)+1 {
		h.t.Fatalf("before the second redemptions the relay should hold one key for each of the %d edges and the observer:\n%s", len(h.edges), before)
	}
	spent := map[string]string{"observer": h.obsToken}
	for _, e := range h.edges {
		spent[e.name] = e.token
	}
	for who, token := range spent {
		path := filepath.Join(h.dir, "second-"+who+".key")
		principal, err := client.Enrol(context.Background(), token, path)
		var refusal *client.StatusError
		// The relay admits 5 enrolment attempts a minute from one address and answers the
		// sixth 429 before it looks at the token, so with more than four edges the check waits
		// for the next minute, as the answer says, and asks again: the 429 proves nothing.
		for try := 0; try < 3 && errors.As(err, &refusal) && refusal.Status == 429 && refusal.Code == "rate_limited"; try++ {
			wait := refusal.RetryAfter
			if wait <= 0 || wait > time.Minute {
				wait = time.Minute
			}
			time.Sleep(wait + time.Second)
			principal, err = client.Enrol(context.Background(), token, path)
		}
		if err == nil || !errors.As(err, &refusal) || refusal.Status != 403 || refusal.Code != "enrol_refused" {
			h.t.Fatalf("a second redemption of %s's token: enrolled as %q, or the wrong refusal: %v", who, principal, err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			h.t.Fatalf("a second redemption of %s's token left a key file: %v", who, err)
		}
	}
	if after := listing(); after != before {
		h.t.Fatalf("a refused second redemption changed what the relay holds:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// onlyEdgeStreams fails unless the relay holds a stream for each edge and for
// nothing else: no record under a stream that no edge's log made.
func (h *harness) onlyEdgeStreams(what string) {
	h.t.Helper()
	h.pull()
	h.mu.Lock()
	defer h.mu.Unlock()
	edges := map[envelope.StreamID]string{}
	for _, e := range h.edges {
		edges[e.id] = e.name
		if len(h.seen[e.id]) == 0 {
			h.t.Fatalf("%s: %s's stream is not at the relay", what, e.name)
		}
	}
	for id, recs := range h.seen {
		if _, ok := edges[id]; !ok {
			h.t.Fatalf("%s: the relay holds a stream %x that is no edge's, %d records, the first %q", what, id[:], len(recs), recs[0].Payload)
		}
	}
}

func (h *harness) check(what string, e *edge, upTo uint64) {
	h.t.Helper()
	got := h.stored(e)
	if e.rewound {
		return // a reset stream holds some records twice, by design; its scenario checks it
	}
	want := h.edgeRecords(e, 1, upTo)
	for i, r := range got {
		if r.StreamSeq != uint64(i+1) {
			before := "none"
			if i > 0 {
				before = payloadScenario(string(got[i-1].Payload))
			}
			h.t.Fatalf("%s: %s's stream holds sequence %d at position %d: not once each and in order (that record was written under %s, the one before it under %s)", what, e.name, r.StreamSeq, i+1, payloadScenario(string(r.Payload)), before)
		}
		if r.Principal != e.name {
			h.t.Fatalf("%s: %s's record %d (written under %s) is stored as %s's", what, e.name, r.StreamSeq, payloadScenario(string(r.Payload)), r.Principal)
		}
		if r.StreamSeq <= upTo && string(r.Payload) != want[r.StreamSeq] {
			h.t.Fatalf("%s: %s's record %d (written under %s) is %q at the relay and %q at the edge", what, e.name, r.StreamSeq, payloadScenario(string(r.Payload)), r.Payload, want[r.StreamSeq])
		}
		if !strings.HasPrefix(string(r.Payload), h.run+" "+e.name+" ") {
			h.t.Fatalf("%s: %s's stream holds a record that is not its own: %q", what, e.name, r.Payload)
		}
	}
	if uint64(len(got)) < upTo {
		h.t.Fatalf("%s: %s has %d records at the relay, %d at the edge", what, e.name, len(got), upTo)
	}
}

// refused reports whether a dial of the relay from this host is refused at
// once, as against timing out: the mark of a process that is gone on a host
// that is there.
func (h *harness) refused() bool {
	_, err := net.DialTimeout("tcp", h.addr, 3*time.Second)
	h.lastDial = fmt.Sprint(err)
	return err != nil && strings.Contains(err.Error(), "refused")
}

// waitRefused waits for a dial of the relay to be refused, and says what the
// last dial did if none was.
func (h *harness) waitRefused(limit time.Duration) {
	h.t.Helper()
	for deadline := time.Now().Add(limit); !h.refused(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out after %v waiting for a dial of the relay to be refused; the last dial: %s; the relay container:\n%s", limit, h.lastDial, state(h.relay))
		}
	}
}

func TestLive(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv(nodesEnv))
	if n < 2 {
		t.Skipf("the live tier runs only with %s set to the number of edges, at least 2", nodesEnv)
	}
	version, _ := ctr("--version")
	ranLive.Store(true)
	t.Logf("%d edges; %s", n, strings.TrimSpace(version))
	h := bringUp(t, n)
	relayDir := filepath.Join(h.dir, "relay")
	// A scenario that -run does not select is reported as skipped, not as a pass
	// in no time; and a -run that selects none of them is a failure of the test.
	var scenarios []string
	ran := 0
	defer func() {
		if ran == 0 && !t.Failed() {
			t.Fatalf("no scenario ran: the -run filter %q selects none of %q", flag.Lookup("test.run").Value, scenarios)
		}
	}()
	step := func(name string, f func(t *testing.T)) {
		// The records the edge writers make from the start of this scenario carry its
		// sequence number in their payload: a failure says where a record was made.
		tag := fmt.Sprintf("s%02d", len(scenarios)+1)
		scenarios = append(scenarios, name)
		began := time.Now()
		selected := false
		ok := t.Run(name, func(t *testing.T) { selected = true; h.t = t; h.scenario(tag); f(t) })
		h.t = t
		if !selected {
			t.Logf("%-40s skipped: the -run filter does not select it", name)
			return
		}
		ran++
		t.Logf("%-40s %v in %v", name, map[bool]string{true: "pass", false: "FAIL"}[ok], time.Since(began).Round(time.Millisecond))
		if !ok {
			t.FailNow() // the scenarios share one topology: after a failure the rest would say nothing
		}
	}

	step("baseline and token enrolment", func(t *testing.T) {
		h.waitFor("every edge to have written 200 records", 60*time.Second, func() bool {
			for _, e := range h.edges {
				if h.edgeHead(e) < 200 {
					return false
				}
			}
			return true
		})
		h.converge("baseline")
		// One stream per edge and nothing else: no record under a principal that did not send it.
		h.onlyEdgeStreams("baseline")
		h.spentTokensRefused()
	})

	step("relay killed and held down", func(t *testing.T) {
		before := map[*edge]uint64{}
		// The kill must find a shipper with a batch to lose: one that has been
		// acknowledged since it started, not one still in its start-up check.
		h.steady("before the relay was held down")
		h.down(h.relay, relayDir, "relayd", "quill-relayd")
		// In effect: the host is there and nothing listens.
		h.waitRefused(20 * time.Second)
		h.scenario("s02-down")
		for _, e := range h.edges {
			before[e] = h.edgeHead(e)
		}
		// The edges go on writing, and none of it can have arrived.
		for _, e := range h.edges {
			h.waitFor(e.name+" to write 300 more records during the outage", 60*time.Second, func() bool { return h.edgeHead(e) >= before[e]+300 })
		}
		if h.pull() {
			t.Fatal("the relay answered a read while it was held down")
		}
		if h.running(h.relay, "quill-relayd") || !h.refused() {
			t.Fatal("the relay came back while it was held down")
		}
		h.release(relayDir, "relayd")
		h.converge("after the relay was held down")
		for _, e := range h.edges {
			h.delivered(e, "s02-down", 300) // what was written while it was down
		}
	})

	step("relay killed mid-flight", func(t *testing.T) {
		h.steady("before four kills of the relay")
		was := pid(h.relay, "quill-relayd")
		killed := 0
		for range 4 {
			time.Sleep(700 * time.Millisecond)
			if kill(h.relay, "quill-relayd") {
				killed++
			}
		}
		t.Logf("%d of 4 kills found a relay to kill", killed)
		if killed < minKills {
			t.Fatalf("only %d of 4 kills found a relay to kill: the scenario is not four kills", killed)
		}
		h.waitFor("the relay to be back", 30*time.Second, func() bool {
			now := pid(h.relay, "quill-relayd")
			return now != "" && now != was
		})
		h.converge("after four kills of the relay")
	})

	step("shipper killed and held down", func(t *testing.T) {
		e := h.edges[0]
		h.down(e.container, e.dir, "ship", "quill-ship")
		h.scenario("s04-held")
		at := h.mark(e)
		head := h.edgeHead(e)
		h.waitFor("the edge to write 300 more records with no shipper", 60*time.Second, func() bool { return h.edgeHead(e) >= head+300 })
		// In effect: no shipper, and the relay has nothing new from this edge.
		if h.running(e.container, "quill-ship") {
			t.Fatal("the shipper is running while it is held down")
		}
		if now := h.mark(e); now != at {
			t.Fatalf("the relay's mark for %s moved from %d to %d with no shipper", e.name, at, now)
		}
		// The others are not affected.
		other := h.edges[1]
		was := h.mark(other)
		h.waitFor("another edge to go on shipping", 30*time.Second, func() bool { return h.mark(other) > was })
		h.release(e.dir, "ship")
		h.converge("after a shipper was held down")
		h.delivered(e, "s04-held", 300)
	})

	step("shipper and writer killed mid-flight", func(t *testing.T) {
		for _, e := range h.edges {
			for range 3 {
				kill(e.container, "quill-ship")
				kill(e.container, "edgewriter")
				time.Sleep(300 * time.Millisecond)
			}
		}
		for _, e := range h.edges {
			head := h.edgeHead(e)
			h.waitFor(e.name+"'s writer to be writing again", 30*time.Second, func() bool { return h.edgeHead(e) > head })
		}
		// What counts is what is durable at the edge, not what the writer was
		// told: converge takes each edge's head from its files.
		h.converge("after kills of shippers and writers")
	})

	step("partition", func(t *testing.T) {
		if out, err := sh(h.relay, "apk add --no-cache iptables"); err != nil {
			t.Skipf("iptables could not be installed in the relay's container (it needs a package mirror): %v\n%s", err, out)
		}
		cut, other := h.edges[0], h.edges[1]
		probe := func(e *edge) (out string, took time.Duration, err error) {
			began := time.Now()
			out, err = sh(e.container, "timeout 5 /qr/bin/quill-relay topics -identity /qr/data/edge.key")
			return out, time.Since(began), err
		}
		if out, _, err := probe(cut); err != nil || !strings.Contains(out, topic) {
			t.Fatalf("before the cut, %s cannot reach the relay: %v %s", cut.name, err, out)
		}
		// The cut must find the shipper sending: a request in flight is not answered,
		// and nothing but a cut that outlasts the client's request timeout makes
		// that request fail (before then, the cut is only a delay that TCP heals), so
		// that the shipper has a batch to send again, or to lose.
		h.steady("before the cut")
		retries := func() int {
			log, _ := os.ReadFile(filepath.Join(cut.dir, "ship.log"))
			return strings.Count(string(log), "the relay did not take the records; retrying")
		}
		retried := retries()
		h.must(sh(h.relay, "iptables -I INPUT -s "+cut.ip+" -j DROP"))
		cutAt := time.Now()
		restore := func() { sh(h.relay, "iptables -D INPUT -s "+cut.ip+" -j DROP") }
		defer restore()
		// In effect: the cut edge's dial times out, and is not refused; another edge still gets through.
		if out, took, err := probe(cut); err == nil || took < 4*time.Second || strings.Contains(out, "refused") {
			t.Fatalf("the cut edge's dial did not time out: %v after %v: %s", err, took, out)
		}
		if out, _, err := probe(other); err != nil || !strings.Contains(out, topic) {
			t.Fatalf("an edge that was not cut cannot reach the relay: %v %s", err, out)
		}
		h.scenario("s06-cut")
		at := h.mark(cut)
		head, otherMark := h.edgeHead(cut), h.mark(other)
		h.waitFor("the cut edge to write 300 more records", 60*time.Second, func() bool { return h.edgeHead(cut) >= head+300 })
		h.waitFor("the other edge to go on shipping", 30*time.Second, func() bool { return h.mark(other) > otherMark })
		// A batch that was in flight when the rule went in may still have landed; nothing after it does.
		settled := h.mark(cut)
		time.Sleep(3 * time.Second)
		if now := h.mark(cut); now != settled {
			t.Fatalf("records of the cut edge arrived during the cut: its mark went from %d (at the cut %d) to %d", settled, at, now)
		}
		// Hold it past the request timeout, so that the request in flight at the cut ends in an error.
		time.Sleep(time.Until(cutAt.Add(client.DefaultRequestTimeout + 5*time.Second)))
		if now := h.mark(cut); now != settled {
			t.Fatalf("records of the cut edge arrived during the cut: its mark went from %d (at the cut %d) to %d", settled, at, now)
		}
		// The shipper gave up on that request and is sending it again, as its log says
		// (it says it once a minute at most, and this process has not said it yet). A
		// client that gave up on a batch and went on to the next would say nothing.
		h.waitFor("the cut edge's shipper to say that it is sending again", 15*time.Second, func() bool { return retries() > retried })
		restore()
		h.converge("after the partition")
		h.delivered(cut, "s06-cut", 300)
	})

	step("an unenrolled key and a forbidden topic", func(t *testing.T) {
		// A key nobody enrolled, pinning the relay correctly: refused, and nothing of it is stored.
		f, err := keys.Load(h.obsKey)
		if err != nil {
			t.Fatal(err)
		}
		strangerKey := filepath.Join(h.dir, "stranger.key")
		if _, err := keys.Create(strangerKey, f.Relay, f.Pins); err != nil {
			t.Fatal(err)
		}
		stranger, err := client.Dial(client.Options{Identity: strangerKey, RequestTimeout: 10 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer stranger.Close()
		_, err = stranger.Stream(topic, envelope.StreamID{0xba, 0xd0}).Append(context.Background(), 1, []client.StreamRecord{{Payload: []byte("from a stranger")}})
		var refusal *client.StatusError
		if !errors.As(err, &refusal) || refusal.Status != 401 {
			t.Fatalf("an append with a key that is not enrolled: %v", err)
		}
		// An enrolled edge, on a topic that exists and that it may not use.
		out, err := sh(h.edges[0].container, "echo forbidden | /qr/bin/quill-relay append -identity /qr/data/edge.key -topic private")
		if err == nil || !strings.Contains(out, "403 forbidden") {
			t.Fatalf("an append to a forbidden topic: %v %s", err, out)
		}
		if head, err := h.observer.Reader("private").Head(); err != nil || head != 0 {
			t.Fatalf("the forbidden topic holds %d records (%v)", head, err)
		}
		// Alone, this scenario starts before any edge has shipped: wait for each to
		// have, and then the relay must hold the edges' streams and no other.
		h.waitFor("every edge to have shipped", 60*time.Second, func() bool {
			for _, e := range h.edges {
				if h.mark(e) == 0 {
					return false
				}
			}
			return true
		})
		h.onlyEdgeStreams("after the refusals")
		log, _ := os.ReadFile(filepath.Join(relayDir, "relayd.log"))
		if !bytes.Contains(log, []byte("kind=unauthenticated")) || !bytes.Contains(log, []byte("kind=forbidden")) {
			t.Fatalf("the relay's log does not show the refusals")
		}
	})

	step("connection flood", func(t *testing.T) {
		was := pid(h.relay, "quill-relayd")
		const flood = 1100
		var conns []net.Conn
		defer func() {
			for _, c := range conns {
				c.Close()
			}
		}()
		floodStart := time.Now()
		for range flood {
			c, err := net.DialTimeout("tcp", h.addr, 5*time.Second)
			if err != nil {
				break // the relay's host refusing more is the bound doing its work
			}
			conns = append(conns, c)
		}
		if len(conns) < 300 {
			t.Fatalf("only %d connections could be opened: the flood is not one", len(conns))
		}
		// In effect: the relay has closed all but its bound for one address.
		floodTook := time.Since(floodStart)
		time.Sleep(2 * time.Second)
		open := 0
		for _, c := range conns {
			c.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
			if _, err := c.Read(make([]byte, 1)); errors.Is(err, os.ErrDeadlineExceeded) {
				open++
			}
		}
		t.Logf("%d connections opened from one address, %d still open after two seconds", len(conns), open)
		// The bound from both sides: not above it, and not far below it (this host's
		// own clients hold some of the slots, and more of them under load: 116 were
		// seen at 8 edges on a loaded machine, so the floor is three quarters of the bound).
		if open > perAddress {
			t.Fatalf("%d idle connections from one address are still open: the bound per address is %d", open, perAddress)
		}
		// A silent connection is closed by the relay's header_timeout (10 s), so on a machine
		// so loaded that the dials took more than 6 s the first of them are gone for that
		// reason (56 of 128 were seen so, at a load average above 300): the floor is then
		// not a statement about the bound, and is skipped, with the log saying so.
		if floodTook > 6*time.Second {
			t.Logf("the flood took %s: the floor of the bound is not checked (header_timeout closes silent connections at 10 s)", floodTook.Round(time.Millisecond))
		} else if open < perAddress*3/4 {
			t.Fatalf("only %d idle connections from one address are still open: the relay keeps fewer than the %d its bound per address allows", open, perAddress)
		}
		// The edges, at other addresses, are served through it, with their shippers
		// made to dial again.
		marks := map[*edge]uint64{}
		for _, e := range h.edges {
			marks[e] = h.edgeHead(e)
			kill(e.container, "quill-ship")
		}
		for _, c := range conns {
			c.Close() // this host's own address is at its bound; the observer needs a place
		}
		conns = nil
		for _, e := range h.edges {
			h.waitFor(e.name+" to ship through the flood's aftermath", 60*time.Second, func() bool { return h.mark(e) > marks[e] })
		}
		if now := pid(h.relay, "quill-relayd"); now != was {
			t.Fatalf("the relay's process changed from %s to %s during the flood", was, now)
		}
		h.converge("after the flood")
	})

	step("a remote consumer follows through relay restarts", func(t *testing.T) {
		rd := h.observer.Reader(topic)
		head, err := rd.Head()
		if err != nil {
			t.Fatal(err)
		}
		first := head + 1
		ctx, cancel := context.WithCancel(context.Background())
		var (
			mu    sync.Mutex
			got   []uint64
			taken int
		)
		done := make(chan struct{})
		go func() {
			defer close(done)
			for ctx.Err() == nil {
				cons, err := rd.Consumer("follower", quill.ConsumerOptions{})
				if err != nil {
					time.Sleep(200 * time.Millisecond) // the relay is down, or the old lease has not run out
					continue
				}
				mu.Lock()
				taken++
				mu.Unlock()
				if cons.Offset() < first {
					if err := cons.Commit(first); err != nil {
						cons.Close()
						continue
					}
				}
				for rec, err := range cons.Follow(ctx) {
					if err != nil {
						break // the lease was lost with the relay: take the consumer again
					}
					mu.Lock()
					got = append(got, rec.Seq)
					mu.Unlock()
					if err := cons.Commit(rec.Seq + 1); err != nil {
						break
					}
				}
				cons.Close()
			}
		}()
		count := func() int { mu.Lock(); defer mu.Unlock(); return len(got) }
		h.waitFor("the follower to read 100 records", 60*time.Second, func() bool { return count() >= 100 })
		for range 2 {
			kill(h.relay, "quill-relayd")
			at := count()
			h.waitFor("the follower to read 100 more records after a kill", 90*time.Second, func() bool { return count() >= at+100 })
		}
		cancel()
		<-done
		mu.Lock()
		defer mu.Unlock()
		if taken < 3 {
			t.Fatalf("the consumer was taken %d times: the kills did not end its lease", taken)
		}
		// At-least-once: every record from the first on, in order; one it had read
		// and not yet committed when the relay died may come again, and none is missed.
		next, again := first, 0
		for _, seq := range got {
			switch {
			case seq == next:
				next++
			case seq < next:
				again++
			default:
				t.Fatalf("the follower went from %d to %d: it missed records", next-1, seq)
			}
		}
		t.Logf("the follower read %d records through 2 kills, took its consumer %d times, and saw %d records twice", len(got), taken, again)
		if again > 2*2 {
			t.Fatalf("%d records were seen twice: more than one uncommitted record per kill", again)
		}
	})

	step("an edge restored from a copy", func(t *testing.T) {
		e := h.edges[n-1]
		log, backup := filepath.Join(e.dir, "log"), filepath.Join(e.dir, "backup")
		stop := func() {
			h.down(e.container, e.dir, "ship", "quill-ship")
			h.down(e.container, e.dir, "writer", "edgewriter")
		}
		exits := func() int {
			b, _ := os.ReadFile(filepath.Join(e.dir, "exits"))
			return strings.Count(string(b), "ship 3\n")
		}
		// The backup, taken with nothing running.
		stop()
		if err := os.CopyFS(backup, os.DirFS(log)); err != nil {
			t.Fatal(err)
		}
		backedUp := h.edgeHead(e)
		h.release(e.dir, "writer")
		h.release(e.dir, "ship")
		h.waitFor("records written after the backup to reach the relay", 60*time.Second, func() bool { return h.mark(e) >= backedUp+200 })
		// The restore: the log as it was, and a writer of another generation.
		stop()
		relayMark := h.mark(e)
		if err := os.RemoveAll(log); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(log, os.DirFS(backup)); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(log+".gen", []byte("b"), 0o644)
		if got := h.edgeHead(e); got != backedUp || got >= relayMark {
			t.Fatalf("the restored log's head is %d; the backup's was %d and the relay's mark is %d", got, backedUp, relayMark)
		}
		h.release(e.dir, "writer")
		h.waitFor("the restored log to be written to", 30*time.Second, func() bool { return h.edgeHead(e) >= backedUp+50 })
		// In effect: the shipper stops, each time it is started, and ships nothing.
		before := exits()
		h.release(e.dir, "ship")
		h.waitFor("the shipper to stop three times, with the status for a rewound log", 60*time.Second, func() bool { return exits() >= before+3 })
		for _, r := range h.stored(e) {
			if strings.HasPrefix(string(r.Payload), h.run+" "+e.name+" b ") {
				t.Fatalf("a record of the restored log reached the relay before any reset: %q", r.Payload)
			}
		}
		if now := h.mark(e); now != relayMark || len(h.stored(e)) != int(relayMark) {
			t.Fatalf("the relay's mark moved from %d to %d while the shipper was refusing to ship", relayMark, now)
		}
		// The operator's decision. The shipper is held down for it; it is between
		// two of its refusals, so there may be nothing to kill.
		h.hold(e.dir, "ship")
		kill(e.container, "quill-ship")
		h.waitFor("the shipper to be down for the reset", 20*time.Second, func() bool { return !h.running(e.container, "quill-ship") })
		out, err := sh(e.container, "/qr/bin/quill-ship reset -dir /qr/data/log -identity /qr/data/edge.key -topic "+topic+" -reason 'live tier restore' 2>&1")
		if err != nil {
			listing, _ := sh(e.container, "ls -la --full-time /qr/data/log; date +%T.%N")
			t.Fatalf("quill-ship reset: %v\n%s\nthe edge log's directory now:\n%s\nthe container:\n%s", err, out, listing, state(e.container))
		}
		e.rewound = true
		h.release(e.dir, "ship")
		// Nothing of the restored log is skipped: every record it wrote after the
		// restore is at the relay under its own sequence.
		head := h.edgeHead(e)
		h.waitFor("the restored log's records to reach the relay", 90*time.Second, func() bool {
			got := h.stored(e)
			return len(got) > 0 && got[len(got)-1].StreamSeq >= head && strings.Contains(string(got[len(got)-1].Payload), " b ")
		})
		want := h.edgeRecords(e, backedUp+1, head)
		// The relay holds a sequence once for each time the shipper sent it: the
		// last copy is the restored log's. The backup was copied from a log whose
		// writer was killed, so its files can hold records past the head quill
		// reports, and reopening adopts them as the old generation's: the first
		// records after backedUp need not be the new generation's.
		have := map[uint64]string{}
		for _, r := range h.stored(e) {
			have[r.StreamSeq] = string(r.Payload)
		}
		for seq := backedUp + 1; seq <= head; seq++ {
			if have[seq] != want[seq] {
				t.Fatalf("record %d of the restored log is %q at the edge and %q at the relay", seq, want[seq], have[seq])
			}
		}
		relayLog, _ := os.ReadFile(filepath.Join(relayDir, "relayd.log"))
		if !bytes.Contains(relayLog, []byte("live tier restore")) {
			t.Fatal("the relay's log does not record the reset and its reason")
		}
		t.Logf("backup at %d, relay's mark %d at the restore, %d records of the restored log delivered after the reset", backedUp, relayMark, head-backedUp)
		h.converge("after the reset") // the other edges were never touched
	})

	step("the relay's key rotates with two pins", func(t *testing.T) {
		old, err := keys.Load(filepath.Join(relayDir, "relay.key"))
		if err != nil {
			t.Fatal(err)
		}
		nextDir := filepath.Join(relayDir, "next")
		os.MkdirAll(nextDir, 0o755)
		next := keystest.NewRelay(nextDir)
		pins := func(path string) []keys.ID {
			f, err := keys.Load(path)
			if err != nil {
				return nil
			}
			return f.Pins
		}
		everyClient := func(want ...keys.ID) bool {
			if _, err := h.observer.Topics(); err != nil {
				return false
			}
			for _, path := range append([]string{h.obsKey}, h.edgeKeys()...) {
				if !slices.Equal(pins(path), want) {
					return false
				}
			}
			return true
		}
		hup := func() { h.must(sh(h.relay, "pkill -HUP -f "+match("quill-relayd"))) }
		// 1. Announce.
		h.writeRelayConfig(`"key":"/qr/data/relay.key","next_key":"/qr/data/next/relay.key"`)
		hup()
		h.waitFor("every client to hold both pins", 60*time.Second, func() bool { return everyClient(keys.IDOf(old.Key), next.Pin) })
		// 2. Move. Every shipper is made to dial again: it must accept the new key.
		h.writeRelayConfig(`"key":"/qr/data/next/relay.key"`)
		h.relayKey = "/qr/data/next/relay.key" // the key a token is issued with from now on
		hup()
		marks := map[*edge]uint64{}
		for _, e := range h.edges {
			marks[e] = h.mark(e)
			kill(e.container, "quill-ship")
		}
		for _, e := range h.edges {
			h.waitFor(e.name+" to ship to the relay under its new key", 60*time.Second, func() bool { return h.mark(e) > marks[e] })
		}
		// A client started now, from its key file, reaches the relay and holds the new pin alone.
		fresh := h.dialObserver()
		defer fresh.Close()
		if _, err := fresh.Topics(); err != nil {
			t.Fatalf("a client started after the move: %v", err)
		}
		h.observer.Close()
		h.observer = h.dialObserver()
		h.waitFor("every client to hold the new pin alone", 60*time.Second, func() bool { return everyClient(next.Pin) })
		h.converge("after the relay's key was changed")
	})

	step("a key in use is revoked", func(t *testing.T) {
		victim, others := h.edges[0], h.edges[1:]
		keyFile := filepath.Join(victim.dir, "edge.key")
		h.steady("before the revocation")
		stale, err := client.Dial(client.Options{Identity: keyFile, RequestTimeout: 10 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer stale.Close()
		if _, err := stale.Topics(); err != nil {
			t.Fatal("before revocation: ", err)
		}
		out := h.must(sh(h.relay, "/qr/bin/quill-relay enrol revoke -root /qr/data/root "+victim.name+" 2>&1"))
		if !strings.Contains(out, "revoked 1 keys and tokens of "+victim.name) {
			t.Fatalf("the revocation of %s said %q", victim.name, out)
		}
		// In effect: every request that starts now, on a connection already open and on
		// new ones, is refused 401, and a write is refused as a read is.
		refused := func(what string, err error) {
			t.Helper()
			var refusal *client.StatusError
			if !errors.As(err, &refusal) || refusal.Status != 401 {
				t.Fatalf("%s with %s's revoked key: %v, want 401", what, victim.name, err)
			}
		}
		for range 5 {
			_, err := stale.Topics()
			refused("a read", err)
			fresh, err := client.Dial(client.Options{Identity: keyFile, RequestTimeout: 10 * time.Second})
			if err != nil {
				t.Fatal(err)
			}
			_, err = fresh.Stream(topic, envelope.StreamID{0xaa, 0x01}).Append(context.Background(), 1, []client.StreamRecord{{Payload: []byte("after the revocation")}})
			refused("an append", err)
			fresh.Close()
		}
		// Its shipper is refused too: what the relay holds of the stream stops moving.
		// (A batch already in flight when the key was revoked may still have landed.)
		time.Sleep(2 * time.Second)
		settled, head := h.mark(victim), h.edgeHead(victim)
		marks := map[*edge]uint64{}
		for _, e := range others {
			marks[e] = h.mark(e)
		}
		for _, e := range others {
			h.waitFor(e.name+" to go on shipping after "+victim.name+" was revoked", 30*time.Second, func() bool { return h.mark(e) > marks[e] })
		}
		time.Sleep(3 * time.Second)
		if now := h.mark(victim); now != settled {
			t.Fatalf("the relay's mark for %s moved from %d to %d after its key was revoked", victim.name, settled, now)
		}
		if now := h.edgeHead(victim); now <= head {
			t.Fatalf("%s stopped writing (%d, then %d): it was to go on writing and be refused", victim.name, head, now)
		}
		// The operator's remedy: a new key by a new token. What the edge wrote
		// meanwhile reaches the relay, once and in order.
		fresh := h.issue(victim.name)
		h.must(sh(victim.container, "/qr/bin/quill-relay enrol -out /qr/data/edge.key.new "+fresh+" && mv /qr/data/edge.key.new /qr/data/edge.key"))
		kill(victim.container, "quill-ship") // not wait out its backoff
		h.converge("after the revoked key was replaced")
		h.delivered(victim, "s12", 1)
	})
}

func (h *harness) edgeKeys() []string {
	var out []string
	for _, e := range h.edges {
		out = append(out, filepath.Join(e.dir, "edge.key"))
	}
	return out
}
