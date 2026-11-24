package server

import (
	"bufio"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// T6 (G1, G2, G4): a relay process is killed with SIGKILL at randomised points
// while writers retry on the same streams. After every kill a new process takes
// over the same root, and each writer resumes after the last acknowledgement the
// parent saw, which may be behind what the dead process stored. At the end the
// central log holds every acknowledged record, each stream's records exactly
// once and in order.
//
// The helper is this test binary run again with QUILL_RELAY_CRASH_ROOT set.

const (
	crashStreams = 3
	crashRunsEnv = "QUILL_RELAY_CRASH_RUNS"
)

func crashConfig(root string) Config {
	return Config{
		Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{},
		// Small segments, so kills land around rotations too, and a checkpoint
		// interval short enough that many kills land inside a checkpoint write.
		Topics:             []Topic{{Name: testTopic, Log: quill.Config{Retention: -1, SegmentBytes: 16 << 10}}},
		CheckpointInterval: 2 * time.Millisecond,
	}
}

// TestCrashHelper is the relay process that gets killed. It never returns on
// its own: each writer appends, with overlapping resends mixed in, and reports
// every acknowledgement on stdout as "ack <stream> <last sequence>".
func TestCrashHelper(t *testing.T) {
	root := os.Getenv("QUILL_RELAY_CRASH_ROOT")
	if root == "" {
		t.Skip("the helper process of TestAKilledRelayStoresEveryAcknowledgedRecordOnce")
	}
	next := strings.Split(os.Getenv("QUILL_RELAY_CRASH_NEXT"), ",")
	s, err := New(crashConfig(root))
	if err != nil {
		fmt.Printf("fatal New: %v\n", err)
		os.Exit(3)
	}
	os.Stdout.WriteString("ready\n")
	for i := range crashStreams {
		go func() {
			first, _ := strconv.ParseUint(next[i], 10, 64)
			for {
				n := 1 + rand.IntN(20)
				from := first
				if back := uint64(rand.IntN(30)); rand.IntN(4) == 0 && back < from {
					from -= back // resend some of what was already acknowledged
				}
				ack, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(byte(i)), from, n))
				if err != nil {
					fmt.Printf("fatal append: %v\n", err)
					os.Exit(3)
				}
				if last := from + uint64(n) - 1; ack.HWM < last || ack.Accepted+ack.Duplicates != uint64(n) {
					fmt.Printf("fatal ack %+v for %d+%d\n", ack, from, n)
					os.Exit(3)
				}
				first = max(first, from+uint64(n))
				os.Stdout.WriteString(fmt.Sprintf("ack %d %d\n", i, first-1))
			}
		}()
	}
	select {}
}

func TestAKilledRelayStoresEveryAcknowledgedRecordOnce(t *testing.T) {
	runs := 1000
	if v := os.Getenv(crashRunsEnv); v != "" {
		runs, _ = strconv.Atoi(v)
	} else if testing.Short() {
		runs = 40
	}
	// The runs are spread over independent roots, killed in parallel.
	const roots = 8
	for r := range roots {
		t.Run(fmt.Sprintf("root%d", r), func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			rng := rand.New(rand.NewPCG(uint64(r), 2026))
			acked := make([]uint64, crashStreams)
			n := (runs + roots - 1 - r) / roots
			for run := range n {
				crashOnce(t, root, rng, run, acked)
				if run%50 == 49 {
					checkCrashed(t, root, acked)
				}
			}
			stored := checkCrashed(t, root, acked)
			t.Logf("%d kills; acknowledged %v; stored %d records", n, acked, stored)
			if n >= 20 && stored == 0 {
				t.Fatal("nothing was ever stored: the test killed too early to test anything")
			}
		})
	}
}

// crashOnce runs the helper on root until a randomly chosen point, kills it,
// and records in acked the acknowledgements it reported before it died.
func crashOnce(t *testing.T, root string, rng *rand.Rand, run int, acked []uint64) {
	next := make([]string, len(acked))
	for i, a := range acked {
		next[i] = strconv.FormatUint(a+1, 10)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "QUILL_RELAY_CRASH_ROOT="+root, "QUILL_RELAY_CRASH_NEXT="+strings.Join(next, ","))
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Three ways to pick the moment: a delay from process start, which also lands
	// in the open and the rebuild; a delay after the relay is ready; and a number
	// of acknowledgements.
	killAtAcks := -1
	switch run % 3 {
	case 0:
		time.AfterFunc(time.Duration(rng.IntN(60))*time.Millisecond, func() { cmd.Process.Kill() })
	case 2:
		killAtAcks = 1 + rng.IntN(12)
	}
	acks, said := 0, ""
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		line := sc.Text()
		var i int
		var last uint64
		switch {
		case line == "ready":
			if run%3 == 1 {
				time.AfterFunc(time.Duration(rng.IntN(30000))*time.Microsecond, func() { cmd.Process.Kill() })
			}
		case strings.HasPrefix(line, "fatal"):
			said = line
			cmd.Process.Kill()
		default:
			if n, _ := fmt.Sscanf(line, "ack %d %d", &i, &last); n == 2 {
				acked[i] = max(acked[i], last)
				if acks++; acks == killAtAcks {
					cmd.Process.Kill()
				}
			}
		}
	}
	cmd.Wait()
	if said != "" {
		t.Fatalf("run %d: the relay said: %s", run, said)
	}
}

// checkCrashed reads the log from disk and checks G1, G2 and G4 for every
// stream. It returns how many records the log holds.
func checkCrashed(t *testing.T, root string, acked []uint64) (records int) {
	t.Helper()
	got := stored(t, root)
	for i, a := range acked {
		seqs := got[fmt.Sprintf("edge/%x", []byte{byte(i), 0xee})]
		if uint64(len(seqs)) < a {
			t.Fatalf("stream %d: %d records stored, but sequence %d was acknowledged", i, len(seqs), a)
		}
		wantOnce(t, got, "edge", sid(byte(i)), len(seqs))
		records += len(seqs)
	}
	return records
}
