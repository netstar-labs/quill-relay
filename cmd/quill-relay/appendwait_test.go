package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// front is a TCP front before a relay that refuses every connection, by closing it, until
// it is told to come up, and then passes them through: to the client the relay is down,
// then back. It listens from the start on one port, which it keeps.
type front struct {
	addr   string
	target string
	ln     net.Listener

	mu      sync.Mutex
	up      bool
	refused int
	upAt    int // when above 0, the front comes up at this many refusals
	conns   []net.Conn
	wg      sync.WaitGroup
}

func newFront(t *testing.T, target string) *front {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &front{addr: ln.Addr().String(), target: target, ln: ln}
	f.wg.Add(1)
	go f.accept()
	t.Cleanup(func() {
		ln.Close()
		f.mu.Lock()
		for _, c := range f.conns {
			c.Close()
		}
		f.mu.Unlock()
		f.wg.Wait()
	})
	return f
}

// comeUpAfter has the front come up when it has refused n more connections.
func (f *front) comeUpAfter(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upAt = f.refused + n
}

func (f *front) isUp() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.up
}

func (f *front) accept() {
	defer f.wg.Done()
	for {
		c, err := f.ln.Accept()
		if err != nil {
			return
		}
		f.mu.Lock()
		if !f.up {
			f.refused++
			f.up = f.upAt > 0 && f.refused >= f.upAt
			f.mu.Unlock()
			c.Close()
			continue
		}
		f.conns = append(f.conns, c)
		f.mu.Unlock()
		f.wg.Add(1)
		go f.pass(c)
	}
}

// pass copies both ways between a connection and the relay until one of them ends.
func (f *front) pass(c net.Conn) {
	defer f.wg.Done()
	defer c.Close()
	r, err := net.Dial("tcp", f.target)
	if err != nil {
		return
	}
	defer r.Close()
	f.mu.Lock()
	f.conns = append(f.conns, r)
	f.mu.Unlock()
	done := make(chan struct{}, 2)
	go func() { io.Copy(r, c); done <- struct{}{} }()
	go func() { io.Copy(c, r); done <- struct{}{} }()
	<-done
}

// lineReader is an input of equal lines, which does not give a line and the start of the
// next in one Read: at the start of line i, the number of lines served in whole, hook
// is called with i, before the line's first byte is given.
type lineReader struct {
	lines [][]byte
	cur   int
	off   int
	hook  func(served int)
}

func (r *lineReader) Read(p []byte) (int, error) {
	if r.cur == len(r.lines) {
		return 0, io.EOF
	}
	if r.off == 0 && r.hook != nil {
		r.hook(r.cur)
	}
	n := copy(p, r.lines[r.cur][r.off:])
	if r.off += n; r.off == len(r.lines[r.cur]) {
		r.cur, r.off = r.cur+1, 0
	}
	return n, nil
}

// A relay that does not keep up, or is not there, fills the command's buffer of 16 MiB,
// and then an append waits for the relay instead of dropping the line it could not
// buffer: every line is appended once, in order, and the count says so. The relay here
// is down while the command reads 16 lines of 1 MiB, which is more than the buffer
// holds, and for the first two attempts to reach it after that, and then it is back.
func TestAppendWaitsOutAFullBufferAndDropsNoLine(t *testing.T) {
	const lines, size = 18, 1 << 20
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	f := newFront(t, addr)
	identity, id := relay.Client(dir, "https://"+f.addr)
	keystest.Bind(root, id, "edge")

	in := &lineReader{}
	for i := 1; i <= lines; i++ {
		line := make([]byte, size+1)
		copy(line, fmt.Sprintf("%02d ", i))
		for j := 3; j < size; j++ {
			line[j] = 'x'
		}
		line[size] = '\n'
		in.lines = append(in.lines, line)
	}
	// The command takes line 16 from its input only when it has taken line 15, and it
	// is taking line 16 when this is called, before it has found the buffer full and
	// the relay down; it is then that the relay must still be down, for two more
	// attempts, which a producer makes after waits of 75 ms and more.
	in.hook = func(served int) {
		if served == 16 {
			f.comeUpAfter(2)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out, errs keystest.Buffer
	exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
	if exit != exitOK || !strings.HasPrefix(out.String(), "18 records appended on stream ") {
		t.Fatalf("exit %d, stdout %q, stderr %q; want all 18 lines appended", exit, out.String(), errs.String())
	}
	if !f.isUp() {
		t.Fatal("the relay was never down for the command: the case does not test a full buffer")
	}
	got := ok(t, "", "read", "-identity", identity, "-topic", "events")
	stored := strings.Split(got, "\n")
	if len(stored) != lines {
		t.Fatalf("%d records stored, want %d", len(stored), lines)
	}
	for i, rec := range stored {
		fields := strings.Split(rec, "\t")
		if len(fields) != 5 || !strings.HasPrefix(fields[4], fmt.Sprintf(`"%02d x`, i+1)) {
			t.Fatalf("record %d is not line %d: %.60q", i+1, i+1, rec)
		}
	}
}

// A signal ends the reading, not the delivery of what was read: the command waits for the
// relay's answer about the records it appended, with the signal's cancellation set aside,
// and says they are stored when the relay says so. The relay here holds its answer until
// the command is waiting for it, after the signal.
func TestTheFirstSignalDoesNotCutShortTheWaitForTheRelaysAnswer(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var gate *holdGate
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, relayOpts{
		log: quill.Config{Retention: -1},
		wrap: func(a server.Authorizer) server.Authorizer {
			gate = &holdGate{Authorizer: a, op: server.OpAppend, release: make(chan struct{})}
			gate.hold.Store(true)
			return gate
		},
	})
	t.Cleanup(gate.let) // before the relay is closed, which waits for its requests
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pw.Close(); pr.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan appendResult, 1)
	go func() {
		var out, errs keystest.Buffer
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, pr, &out, &errs)
		done <- appendResult{exit, out.String(), errs.String()}
	}()
	if _, err := pw.WriteString("one\n"); err != nil {
		t.Fatal(err)
	}
	// The record is buffered, sent, and held on the relay: it is neither acknowledged nor lost.
	keystest.WaitFor(t, "the relay to hold the append", 10*time.Second, 5*time.Millisecond, func() bool { return gate.held.Load() > 0 })
	cancel()
	waitParkedInSync(t, done)
	gate.let()
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		if !strings.Contains(r.stderr, "interrupted; the 1 records appended are stored on stream ") || strings.Contains(r.stderr, "may or may not") {
			t.Errorf("stderr does not say that the record is stored: %q", r.stderr)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the command did not end after the relay answered")
	}
	if got := ok(t, "", "read", "-identity", identity, "-topic", "events"); !strings.HasSuffix(got, `"one"`) || strings.Count(got, "\n") != 0 {
		t.Errorf("the relay stored %q, want the one record", got)
	}
}

// appendResult is how a command that ran in a goroutine ended.
type appendResult struct {
	exit        int
	out, stderr string
}

// waitParkedInSync waits until the append command, which is running in a goroutine and
// will send its result on done, is waiting for the relay's answer: a goroutine parked in
// the producer's Sync. A command that did not set the cancellation of its context aside
// would not park there, since the context is done, and would be over: that is a failure.
//
// With caller, the Sync must be a call made from that function (quill-relay.appendEach, say) and
// not from another.
func waitParkedInSync(t *testing.T, done <-chan appendResult, caller ...string) {
	t.Helper()
	frames := append([]string{"client.(*Producer).Sync("}, caller...)
	for deadline := time.Now().Add(10 * time.Second); !parkedIn(frames...); time.Sleep(5 * time.Millisecond) {
		select {
		case r := <-done:
			t.Fatalf("the command ended at the signal, before the relay answered: exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the command to wait for the relay's answer: it is not waiting in Sync with the signal set aside")
		}
	}
}

// parkedIn reports whether a goroutine is blocked in a select inside the function whose
// frame, as a stack prints it, begins with each of frames.
func parkedIn(frames ...string) bool {
	for _, g := range goroutineStacks() {
		if !strings.Contains(g, "[select") {
			continue
		}
		all := true
		for _, f := range frames {
			all = all && strings.Contains(g, f)
		}
		if all {
			return true
		}
	}
	return false
}

// goroutineStacks returns the stack of every goroutine, one string each.
func goroutineStacks() []string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	var gs []string
	for _, g := range strings.Split(string(buf), "\n\n") {
		if strings.HasPrefix(g, "goroutine ") {
			gs = append(gs, g)
		}
	}
	return gs
}

// goroutinesIn counts the goroutines that have frame in their stack.
func goroutinesIn(frame string) int {
	n := 0
	for _, g := range goroutineStacks() {
		if strings.Contains(g, frame) {
			n++
		}
	}
	return n
}

// When the input fails after a record the relay refused for good, the error names the
// line that could not be read, the one after the last appended, and says how many records
// are stored. The relay here refuses the second line, which is over its payload limit,
// and the input fails on the third, which is over the command's.
func TestAnInputErrorAfterARefusedRecordNamesTheLineThatFailed(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelayWith(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, quill.Config{Retention: -1, MaxPayloadBytes: 1 << 20})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, "one\n"+strings.Repeat("x", 2<<20)+"\n"+strings.Repeat("y", 5<<20)+"\nfive\n", "append", "-identity", identity, "-topic", "events")
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	for _, want := range []string{"line 3: ", "too long", "1 of 2 records are stored on stream ", "the rest were refused"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %q", want, stderr)
		}
	}
	if strings.Contains(stderr, "line 2") {
		t.Errorf("stderr names the line the relay refused, not the one that could not be read: %q", stderr)
	}
}

// A signal before the command has read a line says that no record was appended, and
// does not say that none are stored on a stream: nothing was appended, so there is no
// stream to name. The input here never gives a line.
func TestASignalBeforeAnyLineIsReadSaysNoRecordWasAppended(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pw.Close(); pr.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errs keystest.Buffer
	exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, pr, &out, &errs)
	if exit != exitError || out.String() != "" || errs.String() != "quill-relay append: interrupted before any record was appended\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out.String(), errs.String())
	}
}

// An input that fails on its first line, which is over the command's limit, is reported
// as the error it is: there is no line before it to count, and no records to say are stored.
func TestAnInputErrorOnTheFirstLineIsReportedAsIs(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, strings.Repeat("x", 5<<20)+"\nnext\n", "append", "-identity", identity, "-topic", "events")
	if exit != exitError || out != "" || stderr != "quill-relay append: bufio.Scanner: token too long\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
}

// A signal that comes while the relay is deciding on a record, and the relay refuses the
// record for good, is reported as the refusal it is: the signal is not an input error, so
// the report names no line that could not be read, and does not say the context was
// cancelled. The relay here holds the decision, on a line that is over its payload
// limit, until the command is waiting for it, after the signal.
func TestASignalAndARefusedRecordAreReportedAsTheRefusalOnly(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var gate *holdGate
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, relayOpts{
		log: quill.Config{Retention: -1, MaxPayloadBytes: 1 << 10},
		wrap: func(a server.Authorizer) server.Authorizer {
			gate = &holdGate{Authorizer: a, op: server.OpAppend, release: make(chan struct{})}
			gate.hold.Store(true)
			return gate
		},
	})
	t.Cleanup(gate.let) // before the relay is closed, which waits for its requests
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pw.Close(); pr.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan appendResult, 1)
	go func() {
		var out, errs keystest.Buffer
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, pr, &out, &errs)
		done <- appendResult{exit, out.String(), errs.String()}
	}()
	if _, err := pw.WriteString(strings.Repeat("x", 2<<10) + "\n"); err != nil {
		t.Fatal(err)
	}
	keystest.WaitFor(t, "the relay to hold the append", 10*time.Second, 5*time.Millisecond, func() bool { return gate.held.Load() > 0 })
	cancel()
	waitParkedInSync(t, done)
	gate.let()
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		for _, want := range []string{"0 of 1 records are stored on stream ", "the rest were refused"} {
			if !strings.Contains(r.stderr, want) {
				t.Errorf("stderr lacks %q: %q", want, r.stderr)
			}
		}
		for _, not := range []string{"line ", "context canceled"} {
			if strings.Contains(r.stderr, not) {
				t.Errorf("stderr has %q, which the signal does not cause: %q", not, r.stderr)
			}
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the command did not end after the relay answered")
	}
}

// endlessLines is an input of one long first line and then as many one-byte lines as the
// command will take, up to limit bytes, so that it keeps sending while the relay is
// refusing what it sent.
type endlessLines struct {
	first []byte
	limit int
	pos   int
}

func (r *endlessLines) Read(p []byte) (int, error) {
	if r.pos >= r.limit {
		return 0, io.EOF
	}
	n := 0
	for n < len(p) && r.pos < r.limit {
		switch {
		case r.pos < len(r.first):
			p[n] = r.first[r.pos]
		case (r.pos-len(r.first))%2 == 0:
			p[n] = 'x'
		default:
			p[n] = '\n'
		}
		n++
		r.pos++
	}
	return n, nil
}

// When the relay refuses the first record for good and the input goes on giving lines, the
// producer's refusal is what the command's next append returns, and it is the report's one
// cause: the count of the records stored, and the refusal. It does not have, before that,
// a line number that the refusal is said to have come at, as if the input had failed
// there. The relay here refuses line 1, which is over its payload limit.
func TestARefusalThatTheNextAppendReturnsIsReportedOnceAndNamesNoLine(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelayWith(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, quill.Config{Retention: -1, MaxPayloadBytes: 1 << 10})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	// The input outlives the command's buffer, so that the refusal is reached by an
	// append: the lines are taken until the producer has stopped, and then the append
	// returns its error.
	first := append([]byte(strings.Repeat("y", 2<<10)), '\n')
	in := &endlessLines{first: first, limit: 256 << 20}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel() // ends the goroutine that reads the input
	var out, errs keystest.Buffer
	exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
	got := errs.String()
	if exit != exitError || out.String() != "" {
		t.Fatalf("exit %d, stdout %q, stderr %.300q", exit, out.String(), got)
	}
	if !strings.Contains(got, "0 of ") || !strings.Contains(got, " records are stored on stream ") || !strings.Contains(got, "the rest were refused: ") {
		t.Errorf("stderr lacks the count of the stored records and the refusal: %.300q", got)
	}
	if strings.Contains(got, "line ") {
		t.Errorf("stderr names a line for what the relay refused, as if the input had failed there: %.300q", got)
	}
	if n := strings.Count(got, "relay: 413 "); n != 1 {
		t.Errorf("the refusal is in the report %d times, want once: %.300q", n, got)
	}
}

// A signal that comes after the input failed is not the reason the reading ended, so it
// does not set aside the cancellation of the wait for the relay's answer: the wait ends
// at the signal, and the report is that of the input error, with the records said to be
// in an unknown state. The input here fails on its second line, which is over the
// command's limit, while the relay holds its answer about the first.
func TestASignalAfterAnInputErrorEndsTheWaitForTheRelaysAnswer(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var gate *holdGate
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, relayOpts{
		log: quill.Config{Retention: -1},
		wrap: func(a server.Authorizer) server.Authorizer {
			gate = &holdGate{Authorizer: a, op: server.OpAppend, release: make(chan struct{})}
			gate.hold.Store(true)
			return gate
		},
	})
	t.Cleanup(gate.let) // before the relay is closed, which waits for its requests
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan appendResult, 1)
	go func() {
		var out, errs keystest.Buffer
		in := strings.NewReader("one\n" + strings.Repeat("x", 5<<20) + "\n")
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
		done <- appendResult{exit, out.String(), errs.String()}
	}()
	keystest.WaitFor(t, "the relay to hold the append", 10*time.Second, 5*time.Millisecond, func() bool { return gate.held.Load() > 0 })
	waitParkedInSync(t, done, "quill-relay.appendLines(")
	cancel()
	// The wait for the answer ends at the signal, though the relay has not answered: the
	// command is not in Sync any more, while the answer is still held. A wait that the signal
	// did not end would last the client's close timeout, 10 s, and not the 5 s given here.
	for deadline := time.Now().Add(5 * time.Second); parkedIn("client.(*Producer).Sync(", "quill-relay.appendLines("); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the command is still waiting for the relay's answer after the signal, which did not end the reading")
		}
	}
	gate.let() // Close of the client delivers what is buffered
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		for _, want := range []string{"line 2: ", "token too long", "1 records were appended on stream ", "may or may not be stored"} {
			if !strings.Contains(r.stderr, want) {
				t.Errorf("stderr lacks %q: %q", want, r.stderr)
			}
		}
		if strings.HasPrefix(r.stderr, "quill-relay append: interrupted") {
			t.Errorf("the report is that of a signal, not of the input error: %q", r.stderr)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the command did not end after the relay answered")
	}
}

// When the relay is down and the command's buffer is full, the command waits for the relay,
// and a signal ends that wait: the command stops reading, waits for what it buffered the
// way a signal always does, and says that the records it appended are stored when the
// relay has come back and taken them. The goroutine that reads the input, which has the
// next line and is waiting to hand it over, ends at the signal too. The relay here is down
// from the start, for 17 lines of 1 MiB, of which 15 fit the buffer, and comes back after
// the signal.
func TestASignalWhileTheCommandWaitsForAFullBufferEndsTheWaitAndDeliversWhatWasBuffered(t *testing.T) {
	const lines, size = 17, 1 << 20
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	f := newFront(t, addr)
	identity, id := relay.Client(dir, "https://"+f.addr)
	keystest.Bind(root, id, "edge")
	readers := goroutinesIn("quill-relay.appendEach.func1(")
	in := &lineReader{}
	for i := 1; i <= lines; i++ {
		line := make([]byte, size+1)
		copy(line, fmt.Sprintf("%02d ", i))
		for j := 3; j < size; j++ {
			line[j] = 'x'
		}
		line[size] = '\n'
		in.lines = append(in.lines, line)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	done := make(chan appendResult, 1)
	go func() {
		var out, errs keystest.Buffer
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
		done <- appendResult{exit, out.String(), errs.String()}
	}()
	// The command is waiting for room in the buffer, with the relay down: in the Sync it
	// makes after the producer's refusal to take the sixteenth line.
	waitParkedInSync(t, done, "quill-relay.appendEach(")
	cancel()
	f.comeUpAfter(1)
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		if !strings.HasPrefix(r.stderr, "quill-relay append: interrupted; the 15 records appended are stored on stream ") {
			t.Errorf("stderr = %q, want the 15 records of the buffer said to be stored after the signal", r.stderr)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the command did not end after the relay came back")
	}
	got := ok(t, "", "read", "-identity", identity, "-topic", "events")
	if n := strings.Count(got, "\n") + 1; n != 15 {
		t.Errorf("%d records stored, want the 15 of the buffer", n)
	}
	keystest.WaitFor(t, "the goroutine that reads the input to end", 10*time.Second, 5*time.Millisecond, func() bool {
		return goroutinesIn("quill-relay.appendEach.func1(") <= readers
	})
}

// lateSignal is a context that is done, as far as Err says, for every caller but the
// reading of the input, appendEach: it is the signal that comes after the reading has
// ended, in the moment before the command looks at why it ended. Done never fires, so
// that nothing but that look can see it.
type lateSignal struct{ context.Context }

func (lateSignal) Err() error {
	pcs := make([]uintptr, 16)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := frames.Next()
		if strings.HasSuffix(f.Function, ".appendEach") {
			return nil
		}
		if !more {
			return context.Canceled
		}
	}
}

// A signal that comes after the input has failed is not the reason the reading ended: the
// report is that of the input error, with the records before it said to be stored, not
// that of an interruption. The input here fails on its second line, which is over the
// command's limit, and the context is done only from the moment the reading is over.
func TestAnInputErrorIsNotReportedAsTheSignalThatCameAfterIt(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	var out, errs keystest.Buffer
	in := strings.NewReader("one\n" + strings.Repeat("x", 5<<20) + "\n")
	exit := run(lateSignal{context.Background()}, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
	if exit != exitError || out.String() != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out.String(), errs.String())
	}
	for _, want := range []string{"line 2: ", "token too long", "the 1 records before it are stored on stream "} {
		if !strings.Contains(errs.String(), want) {
			t.Errorf("stderr lacks %q: %q", want, errs.String())
		}
	}
	if strings.Contains(errs.String(), "interrupted") {
		t.Errorf("the input error is reported as an interruption: %q", errs.String())
	}
}

// inOrder requires each of the pieces to be in report once, and in the order given.
func inOrder(t *testing.T, report string, pieces ...string) {
	t.Helper()
	prev, prevPiece := -1, ""
	for _, piece := range pieces {
		if n := strings.Count(report, piece); n != 1 {
			t.Errorf("%q is in the report %d times, want once: %.600q", piece, n, report)
			return
		}
		i := strings.Index(report, piece)
		if i < prev {
			t.Errorf("%q comes before %q in the report, want it after: %.600q", piece, prevPiece, report)
		}
		prev, prevPiece = i, piece
	}
}

// Each cause is in the report once, and in the order the command's steps happened. When
// the input fails after the relay refused a record for good, the producer's refusal
// reaches the command as the wait's error and again as the error of closing the client:
// the report has it once, after the line that could not be read, and the count of the
// records that are stored comes with it. The relay here refuses the second line, which is
// over its payload limit, and the input fails on the third, which is over the command's.
func TestAnInputErrorAfterARefusedRecordIsReportedWithEachCauseOnceAndInOrder(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelayWith(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, quill.Config{Retention: -1, MaxPayloadBytes: 1 << 20})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, "one\n"+strings.Repeat("x", 2<<20)+"\n"+strings.Repeat("y", 5<<20)+"\nfive\n", "append", "-identity", identity, "-topic", "events")
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %.300q", exit, out, stderr)
	}
	inOrder(t, stderr, "line 3: ", "token too long", "1 of 2 records are stored on stream ", "the rest were refused: ", "relay: 413 ")
}

// The error of closing the client, when it is none of the others, is in the report once,
// and last. A signal that comes after the input failed ends the wait for the relay's
// answer, and the relay then refuses for good the record it was holding: the producer's
// refusal is not the wait's error, which is the signal's, nor the input's, so it is the
// third cause, after the input's and the wait's. The relay here holds its decision on the
// first line, which is over its payload limit, until the command has left the wait; the
// input fails on the second line, which is over the command's.
func TestACloseErrorThatNoOtherCauseRepeatsIsReportedLast(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var gate *holdGate
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, relayOpts{
		log: quill.Config{Retention: -1, MaxPayloadBytes: 1 << 10},
		wrap: func(a server.Authorizer) server.Authorizer {
			gate = &holdGate{Authorizer: a, op: server.OpAppend, release: make(chan struct{})}
			gate.hold.Store(true)
			return gate
		},
	})
	t.Cleanup(gate.let) // before the relay is closed, which waits for its requests
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan appendResult, 1)
	go func() {
		var out, errs keystest.Buffer
		in := strings.NewReader(strings.Repeat("x", 2<<10) + "\n" + strings.Repeat("y", 5<<20) + "\n")
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, in, &out, &errs)
		done <- appendResult{exit, out.String(), errs.String()}
	}()
	keystest.WaitFor(t, "the relay to hold the append", 10*time.Second, 5*time.Millisecond, func() bool { return gate.held.Load() > 0 })
	waitParkedInSync(t, done, "quill-relay.appendLines(")
	cancel()
	for deadline := time.Now().Add(5 * time.Second); parkedIn("client.(*Producer).Sync(", "quill-relay.appendLines("); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the command is still waiting for the relay's answer after the signal, which did not end the reading")
		}
	}
	gate.let() // the relay refuses the record, and Close of the client reports it
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		inOrder(t, r.stderr, "line 2: ", "token too long", "1 records were appended on stream ", "may or may not be stored", "topic events: ", "relay: 413 ")
	case <-time.After(15 * time.Second):
		t.Fatal("the command did not end after the relay answered")
	}
}

// An append whose key file cannot be read does not go on and does not exit 0: it says
// what the client said of the file, with the exit status of an error. The file here is
// not there.
func TestAppendWithAnUnusableKeyFileFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none.key")
	exit, out, stderr := cmd(t, "one\n", "append", "-identity", missing, "-topic", "events")
	want := "quill-relay append: relay client: invalid options: key file: open " + missing + ": no such file or directory\n"
	if exit != exitError || out != "" || stderr != want {
		t.Errorf("exit %d, stdout %q, stderr %q, want %q", exit, out, stderr, want)
	}
}

// A file argument of "-" is the standard input, as no argument is, and not a file of that
// name: the lines of the input are appended, and are what the relay then has.
func TestADashAsTheFileReadsStandardInput(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, "alpha\nbeta\n", "append", "-identity", identity, "-topic", "events", "-")
	if exit != exitOK || !strings.HasPrefix(out, "2 records appended on stream ") {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	got := ok(t, "", "read", "-identity", identity, "-topic", "events")
	if lines := strings.Split(got, "\n"); len(lines) != 2 || !strings.HasSuffix(lines[0], `"alpha"`) || !strings.HasSuffix(lines[1], `"beta"`) {
		t.Errorf("the relay has %q, want alpha and beta", got)
	}
}
