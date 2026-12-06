package examples

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The three programs of the README, built and run as the README runs them, against a
// relay in this process. producer says its records are durable: 10, which consumer reads
// and commits before it is interrupted; then 1000, which go in one request and whose
// segment, with the first 10 in it, the topic's size cap deletes once it is sealed; then
// 10 more, which stay. local
// reads the topic's directory and decodes every envelope left. consumer, started again,
// reports the deleted records as a gap, not skipped, reads and commits the last 10, and
// on its third start reads from after them. A7-V10: the examples were compiled by the
// gate and run by no test.
func TestTheExamplesRunAsTheREADMESays(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	build := exec.Command("go", "build", "-o", bin+string(filepath.Separator), "./producer", "./consumer", "./local")
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	relay := keystest.NewRelay(dir)
	access := filepath.Join(dir, "access.json")
	keystest.WriteAccess(access, `{"edge":{"append":["events"]},"reader":{"read":["events"],"consume":{"events":["demo"]}}}`)
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: relay.KeyFile})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := server.LoadRules(access)
	if err != nil {
		t.Fatal(err)
	}
	// Small segments under a size cap: a large batch is deleted once its segment is
	// sealed, so a consumer that was behind it meets a gap.
	s, err := server.New(server.Config{
		Root:          root,
		Topics:        []server.Topic{{Name: "events", Log: quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 5 * 4096}}},
		Authenticator: auth, Authorizer: rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go s.Serve(ln)
	t.Cleanup(func() { s.Close(); auth.Close() })
	endpoint := "https://" + ln.Addr().String()
	edgeKey, edge := relay.Client(dir, endpoint)
	keystest.Bind(root, edge, "edge")
	readerKey, reader := relay.Client(dir, endpoint)
	keystest.Bind(root, reader, "reader")

	// producer KEYFILE TOPIC COUNT
	produce := func(count string) {
		t.Helper()
		out, err := exec.Command(filepath.Join(bin, "producer"), edgeKey, "events", count).CombinedOutput()
		if err != nil || !regexp.MustCompile(`^`+count+` records are durable on the relay, stream [0-9a-f]{32}\n$`).Match(out) {
			t.Fatalf("producer %s: %v\n%s", count, err, out)
		}
	}
	// records lists the lines consumer prints for a producer run of n records whose
	// first is the topic's record seq.
	records := func(seq, n int) (lines []string) {
		for i := range n {
			lines = append(lines, fmt.Sprintf("%d from edge: record %d at ", seq+i, i))
		}
		return lines
	}

	// consumer KEYFILE TOPIC NAME, first from the start of the topic.
	produce("10")
	consume(t, bin, readerKey, append([]string{"reading from 1"}, records(1, 10)...))
	produce("1000")
	produce("10")
	st := s.Stat().Topics["events"].Log
	if st.Head != 1020 || st.First != 1011 || st.Records != 10 {
		t.Fatalf("want the size cap to have deleted the segment of the 1000, with the first 10 in it, and left 1011 to 1020: %+v", st)
	}

	// local TOPICDIR: a line for each record left, the third run's stream sequences 1 to 10.
	out, err := exec.Command(filepath.Join(bin, "local"), filepath.Join(root, "events")).CombinedOutput()
	if err != nil {
		t.Fatalf("local: %v\n%s", err, out)
	}
	line := regexp.MustCompile(`^(\d+)\tedge\t[0-9a-f]{8}:(\d+)\t"record (\d+) at [^"]+"$`)
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("local printed %d lines, want 10:\n%s", len(lines), out)
	}
	for i, l := range lines {
		m := line.FindStringSubmatch(l)
		if m == nil || m[1] != fmt.Sprint(1011+i) || m[2] != fmt.Sprint(1+i) || m[3] != fmt.Sprint(i) {
			t.Fatalf("local line %q, want record %d, stream sequence %d, payload \"record %d at ...\"", l, 1011+i, 1+i, i)
		}
	}

	// consumer again: the gap from its offset, then the 10 left.
	consume(t, bin, readerKey, append([]string{"reading from 11", "records 11 to 1010 are gone"}, records(1011, 10)...))
	consume(t, bin, readerKey, []string{"reading from 1021"})
}

// consume runs the consumer example until it has printed the lines want, in order, and
// nothing else, then interrupts it and requires it to exit 0 without printing more. A
// line of want that ends in " at " is a record's line, whose time is not known, and
// matches any line that starts with it; any other line must be equal.
func consume(t *testing.T, bin, key string, want []string) {
	t.Helper()
	cmd := exec.Command(filepath.Join(bin, "consumer"), key, "events", "demo")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	got := make(chan string)
	go func() {
		defer close(got)
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			got <- sc.Text()
		}
	}()
	fail := func(format string, args ...any) {
		t.Helper()
		cmd.Process.Kill()
		for range got {
		}
		cmd.Wait()
		t.Fatalf(format+"; stderr:\n%s", append(args, stderr.String())...)
	}
	deadline := time.After(30 * time.Second)
	for i, w := range want {
		select {
		case l, ok := <-got:
			if !ok || !(l == w || strings.HasSuffix(w, " at ") && strings.HasPrefix(l, w)) {
				fail("consumer line %d is %q (still running: %v), want %q", i, l, ok, w)
			}
		case <-deadline:
			fail("consumer: line %d, %q, did not come in 30 s", i, w)
		}
	}
	// Nothing more is due: give a stray line a moment to show before the interrupt.
	select {
	case l := <-got:
		fail("consumer printed %q after the last line due", l)
	case <-time.After(200 * time.Millisecond):
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	for l := range got {
		t.Errorf("consumer printed %q after the interrupt", l)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("consumer after an interrupt: %v; stderr:\n%s", err, stderr.String())
	}
}
