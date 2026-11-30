package server

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// rawCall makes any request, with an optional lease token, and returns the raw answer.
// It fails the test if no answer comes within callTimeout.
func rawCall(t testing.TB, ts *httptest.Server, method, path, principal, lease string, body any) (int, http.Header, []byte) {
	t.Helper()
	return rawCallWithin(t, ts, callTimeout, method, path, principal, lease, body)
}

// rawCallWithin is rawCall with the time the answer may take.
func rawCallWithin(t testing.TB, ts *httptest.Server, within time.Duration, method, path, principal, lease string, body any) (int, http.Header, []byte) {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		rd = bytes.NewReader(b)
	case string:
		rd = strings.NewReader(b)
	default:
		rd = bytes.NewReader(wire.EncodeControl(b))
	}
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, ts.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Test-Principal", principal)
	if lease != "" {
		req.Header.Set(wire.LeaseHeader, lease)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: no answer within %v: %v", method, path, within, err)
	}
	defer resp.Body.Close()
	out, rerr := io.ReadAll(resp.Body)
	if rerr != nil && ctx.Err() != nil {
		t.Fatalf("%s %s: the answer was not complete within %v: %v", method, path, within, rerr)
	}
	return resp.StatusCode, resp.Header, out
}

// get decodes a 200 JSON answer into T, and fails on anything else.
func get[T any](t testing.TB, ts *httptest.Server, method, path, principal, lease string, body any) T {
	t.Helper()
	status, _, out := rawCall(t, ts, method, path, principal, lease, body)
	if status != 200 {
		t.Fatalf("%s %s: %d %s", method, path, status, out)
	}
	v, err := wire.DecodeControl[T](out)
	if err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, out)
	}
	return v
}

// refused checks that a request is refused with a status and a code, and returns the error body.
func refused(t testing.TB, ts *httptest.Server, method, path, principal, lease string, body any, status int, code string) wire.ErrorBody {
	t.Helper()
	got, _, out := rawCall(t, ts, method, path, principal, lease, body)
	e, err := wire.DecodeError(out)
	if got != status || err != nil || e.Code != code {
		t.Fatalf("%s %s as %s: got %d %s, want %d %s", method, path, principal, got, out, status, code)
	}
	return e
}

// frames reads records and returns the central sequences and the decoded envelopes.
func frames(t testing.TB, ts *httptest.Server, path, principal, lease string) (seqs []uint64, envs []envelope.Envelope) {
	t.Helper()
	return framesWithin(t, ts, callTimeout, path, principal, lease)
}

// framesWithin is frames with the time the answer may take.
func framesWithin(t testing.TB, ts *httptest.Server, within time.Duration, path, principal, lease string) (seqs []uint64, envs []envelope.Envelope) {
	t.Helper()
	status, h, out := rawCallWithin(t, ts, within, "GET", path, principal, lease, nil)
	if status != 200 || h.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("GET %s: %d %s", path, status, out)
	}
	fs, err := wire.DecodeFrames(out)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	for f := range fs.All() {
		e, err := envelope.Decode(f.Envelope)
		if err != nil {
			t.Fatal(err)
		}
		seqs = append(seqs, f.Seq)
		envs = append(envs, e)
	}
	return seqs, envs
}

const base = "/v1/topics/" + testTopic

// T10 (G10, decision 20): the 416 row of the status table, as a client meets it.
// A read that starts in the range the log no longer holds is refused with the
// gap's code and the range that is gone, and nothing says to retry: the range
// is not coming back. The records after it are read from To + 1.
func TestAReadIntoAGapIs416WithTheRange(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 5 * 4096}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	payload := make([]byte, 100)
	for i := range 20 { // 2000 records of 100 bytes: the size cap deletes the oldest segments
		body := wire.AppendRequestHeader(nil, sid(1), uint64(i)*100+1, 100)
		for range 100 {
			body = wire.AppendRequestRecord(body, 0, payload)
		}
		if a := post(t, ts, "edge", body); a.status != 200 {
			t.Fatalf("append %d: %d %s", i, a.status, a.err.Code)
		}
	}
	first := get[wire.StatResponse](t, ts, "GET", base+"/stat", "edge", "", nil).First
	if first <= 1 {
		t.Fatalf("the size cap deleted nothing: first retained %d", first)
	}

	for _, c := range []struct {
		row  string
		path string
		from uint64 // the first sequence the answer says is gone
	}{
		{"a read from 1", base + "/records?from=1", 1},
		{"a read from 1 that would wait", base + "/records?from=1&wait=1", 1},
		{"a read at the last one deleted", base + "/records?from=" + fmt.Sprint(first-1), first - 1},
	} {
		status, h, out := rawCall(t, ts, "GET", c.path, "edge", "", nil)
		e, err := wire.DecodeError(out)
		if err != nil || status != 416 || e.Code != wire.CodeGap || e.From != c.from || e.To != first-1 ||
			h.Get("Content-Type") != "application/json" || h.Get("Retry-After") != "" {
			t.Errorf("%s: got %d %+v Retry-After %q (%v), want 416 %q from %d to %d with no Retry-After",
				c.row, status, e, h.Get("Retry-After"), err, wire.CodeGap, c.from, first-1)
		}
	}
	// The refusals are counted under the gap's code, and a read from To + 1 is answered.
	if n := s.Stat().Refusals[wire.CodeGap]; n != 3 {
		t.Errorf("refusals[%s] = %d, want 3", wire.CodeGap, n)
	}
	if seqs, _ := frames(t, ts, base+"/records?from="+fmt.Sprint(first), "edge", ""); len(seqs) == 0 || seqs[0] != first {
		t.Errorf("a read from To+1 = %v", seqs)
	}
}

func TestReadRoutes(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	ts := serveHandler(t, s)
	begun := time.Now().Unix()
	mustAppend(t, s, "edge", sid(1), 1, 30)
	mustAppend(t, s, "web", sid(2), 1, 10)

	seqs, envs := frames(t, ts, base+"/records?from=1", "reader", "")
	if len(seqs) != 40 || seqs[0] != 1 || seqs[39] != 40 || envs[0].Principal != "edge" || envs[30].Principal != "web" ||
		envs[30].StreamSeq != 1 || string(envs[29].Payload) != string(payloadFor(sid(1), 30)) {
		t.Fatalf("a read of everything: %v", seqs)
	}
	if seqs, _ := frames(t, ts, base+"/records?from=35&limit=3", "reader", ""); fmt.Sprint(seqs) != "[35 36 37]" {
		t.Fatalf("from 35, limit 3: %v", seqs)
	}
	// max_bytes stops the answer once it is reached, after at least one record.
	if seqs, _ := frames(t, ts, base+"/records?from=1&max_bytes=1", "reader", ""); len(seqs) != 1 {
		t.Fatalf("max_bytes=1: %v", seqs)
	}
	if seqs, _ := frames(t, ts, base+"/records?from=1&max_bytes=200", "reader", ""); len(seqs) < 2 || len(seqs) > 8 {
		t.Fatalf("max_bytes=200 over records of about 40 bytes: %v", seqs)
	}
	// At and past the head there is nothing, and that is not an error.
	for _, from := range []string{"41", "500"} {
		if seqs, _ := frames(t, ts, base+"/records?from="+from, "reader", ""); len(seqs) != 0 {
			t.Fatalf("from %s: %v", from, seqs)
		}
	}
	for _, q := range []string{"", "?from=0", "?from=x", "?from=-1", "?from=1&limit=many", "?from=1&max_bytes=1e3", "?from=1&wait=soon", "?from=99999999999999999999"} {
		refused(t, ts, "GET", base+"/records"+q, "reader", "", nil, 400, wire.CodeMalformed)
	}

	if h := get[wire.HeadResponse](t, ts, "GET", base+"/head", "reader", "", nil); h.Head != 40 {
		t.Fatalf("head %+v", h)
	}
	st := get[wire.StatResponse](t, ts, "GET", base+"/stat", "reader", "", nil)
	if st.Head != 40 || st.First != 1 || st.Records != 40 || st.Segments != 1 || st.Bytes == 0 || st.DedupIncomplete || st.Holes != nil {
		t.Fatalf("stat %+v", st)
	}
	if o := get[wire.OffsetResponse](t, ts, "GET", fmt.Sprintf("%s/offset?time=%d", base, begun), "reader", "", nil); o.Offset != 1 {
		t.Fatalf("offset for the start: %+v", o)
	}
	if o := get[wire.OffsetResponse](t, ts, "GET", fmt.Sprintf("%s/offset?time=%d", base, begun+3600), "reader", "", nil); o.Offset != 41 {
		t.Fatalf("offset for an hour from now: %+v", o)
	}
	refused(t, ts, "GET", base+"/offset", "reader", "", nil, 400, wire.CodeMalformed)
	refused(t, ts, "GET", base+"/offset?time=noon", "reader", "", nil, 400, wire.CodeMalformed)

	for _, route := range []string{"/records?from=1", "/head", "/stat", "/offset?time=1", "/streams"} {
		refused(t, ts, "GET", "/v1/topics/nope"+route, "reader", "", nil, 404, wire.CodeUnknownTopic)
		refused(t, ts, "POST", base+route, "reader", "", nil, 405, wire.CodeMethodNotAllowed)
	}
}

// T11, the read part (G9): each bound of reading. The three sizes a client
// asks for are cut to the relay's; the waiting reads are bounded on their own,
// per principal and overall, and hold no request slot.
func TestReadBounds(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{ReadRecords: 5, ReadBytes: 150, Wait: 300 * time.Millisecond, PerPrincipal: 1, WaitingPerPrincipal: 1, Waiting: 2}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 20)

	if seqs, _ := frames(t, ts, base+"/records?from=1&limit=1000&max_bytes=100000000", "reader", ""); len(seqs) < 2 || len(seqs) >= 5 {
		t.Fatalf("a read asking for everything got %d records against limits of 5 records and 150 bytes: the bytes cut it to fewer than the 5 the records allow, and at least two", len(seqs))
	}
	// The byte bound above cuts that read before the record bound can: each
	// bound needs a read it alone binds. With bytes made ample, a read asking
	// for more than the relay's 5 records gets exactly 5 of the 20.
	s.limits().ReadBytes = 1 << 20
	if seqs, _ := frames(t, ts, base+"/records?from=1&limit=1000&max_bytes=100000000", "reader", ""); len(seqs) != 5 {
		t.Fatalf("a read asking for everything got %d records against a limit of 5 records and ample bytes: %v", len(seqs), seqs)
	}
	s.limits().ReadBytes = 150
	// limit=0 is the same as an absent limit: the relay's limit, not one record.
	absent, _ := frames(t, ts, base+"/records?from=1", "reader", "")
	if zero, _ := frames(t, ts, base+"/records?from=1&limit=0", "reader", ""); len(zero) < 2 || len(zero) != len(absent) {
		t.Fatalf("limit=0 got %d records, an absent limit got %d", len(zero), len(absent))
	}
	// A wait longer than the limit is cut to it: the answer is empty, and prompt.
	// So is one too long for a time.Duration: 2^64-1 ms would wrap to a negative
	// wait, and 2^63 and 2^54 ms (whose nanoseconds overflow too) to others, and
	// each would be read as no wait at all and answered at once.
	for _, wait := range []string{"600000", "18446744073709551615", "9223372036854775808", "18014398509481984"} {
		begun := time.Now()
		// The answer is due when the limit of 300 ms ends the wait, whatever the wait asked for: a
		// bound that stops cutting it would leave the read waiting for minutes, and the test would
		// be held to its package timeout with nothing to read.
		if seqs, _ := framesWithin(t, ts, 5*time.Second, base+"/records?from=21&wait="+wait, "reader", ""); len(seqs) != 0 {
			t.Fatalf("a wait of %s ms at the head returned %v", wait, seqs)
		}
		if took := time.Since(begun); took < 250*time.Millisecond || took > 5*time.Second {
			t.Fatalf("a wait of %s ms against a limit of 300 ms took %v", wait, took)
		}
	}

	// A waiting read is woken by an append, which the same principal can make
	// although its one request slot was taken by the read: waiting holds none.
	got := background(ts, base+"/records?from=21&wait=300", "edge")
	waitFor(t, "the read to wait", func() bool { return waitingNow(s) == 1 })
	if a := post(t, ts, "edge", encoded(sid(1), 21, 1)); a.status != 200 {
		t.Fatalf("an append while the principal's read waits: %d", a.status)
	}
	// The woken read takes a request slot again (F48), and the append that woke
	// it may not have given back the principal's only one: the principal being
	// busy is then the answer, and it only comes from a read that was woken.
	// TestAWokenReadHoldsARequestSlot holds the refusal to account.
	woken := <-got
	if fs, err := wire.DecodeFrames(woken); err != nil || fs.Count != 1 {
		if e, derr := wire.DecodeError(woken); derr != nil || e.Code != wire.CodePrincipalBusy {
			t.Fatalf("the woken read returned %d records, %v: neither one record nor %s", fs.Count, err, wire.CodePrincipalBusy)
		}
	}

	// The bounds on waiting: one per principal, two overall.
	s.limits().Wait = 30 * time.Second
	for _, p := range []string{"alice", "bob"} {
		background(ts, base+"/records?from=22&wait=30000", p)
	}
	waitFor(t, "two reads to wait", func() bool { return waitingNow(s) == 2 })
	refused(t, ts, "GET", base+"/records?from=22&wait=30000", "alice", "", nil, 429, wire.CodePrincipalBusy)
	e := refused(t, ts, "GET", base+"/records?from=22&wait=30000", "carol", "", nil, 503, wire.CodeBusy)
	if !strings.Contains(e.Message, "waiting") {
		t.Errorf("the 503 does not say what is full: %q", e.Message)
	}
	// A read that does not wait is not affected.
	frames(t, ts, base+"/records?from=22", "carol", "")
	// Close answers the waiting reads at once, with nothing.
	begun := time.Now()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(begun); took > 5*time.Second {
		t.Fatalf("Close waited %v for reads that were waiting", took)
	}
	// Close wakes the reads, but each gives its place back on its own handler
	// goroutine, which the test's server does not drain: wait for that.
	waitFor(t, "the answered reads to give their places back", func() bool { return waitingNow(s) == 0 })
}

// closeGate is a log whose Close waits to be let go: it holds the relay's
// closing of its topics, which comes after the waiting reads have been woken.
type closeGate struct {
	topicLog
	release chan struct{}
}

func (l *closeGate) Close() error {
	<-l.release
	return l.topicLog.Close()
}

// What a waiting read is answered when the relay closes is an empty 200, as the
// protocol says of a relay shutting down: the relay's closing wakes it, and it
// does not wait for the log to close under it, which would answer it a 503. The
// closing of the logs is held back until the reads have been answered, so that
// the answer is the one the wake gives and not the outcome of a race between the
// wake and the closing of the log.
func TestAWaitingReadIsAnsweredEmptyWhenTheRelayCloses(t *testing.T) {
	gate := &closeGate{release: make(chan struct{})}
	var once sync.Once
	let := func() { once.Do(func() { close(gate.release) }) }

	cfg := testConfig(t)
	cfg.Limits = Limits{Wait: 30 * time.Second, WaitingPerPrincipal: 1, Waiting: 2}
	cfg.open = func(qc quill.Config) (topicLog, error) {
		l, err := openQuill(qc)
		if err != nil {
			return nil, err
		}
		return &closeGate{topicLog: l, release: gate.release}, nil
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	t.Cleanup(let) // before the relay's own Close, which waits for the gate

	var waiters []<-chan []byte
	for _, p := range []string{"alice", "bob"} {
		waiters = append(waiters, background(ts, base+"/records?from=1&wait=30000", p))
	}
	waitFor(t, "two reads to wait", func() bool { return waitingNow(s) == 2 })

	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	for i, w := range waiters {
		select {
		case body := <-w:
			if fs, err := wire.DecodeFrames(body); err != nil || fs.Count != 0 {
				e, _ := wire.DecodeError(body)
				t.Errorf("waiter %d answered at Close with %d records, %v (error body %+v): want an empty answer", i, fs.Count, err, e)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("waiter %d was not answered while the log was still open", i)
		}
	}
	let()
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
}

// scanHold is a log whose Scan, once armed, announces itself and then waits to
// be let go: it holds a read at the point where the records are being built.
type scanHold struct {
	topicLog
	armed   atomic.Bool
	entered chan struct{}
	release chan struct{}
}

func (l *scanHold) Scan(offset uint64, limit int, fn func(quill.Record) bool) error {
	if l.armed.Load() {
		l.entered <- struct{}{}
		<-l.release
	}
	return l.topicLog.Scan(offset, limit, fn)
}

// F48: a read that has waited and been woken builds its response, up to
// ReadBytes, while it is held by nothing but the waiting table, which bounds
// the count and not the bytes. It takes a request slot again before it does,
// so the bound that decision 48 sizes memory against holds for it too: with
// one slot, of two reads woken together one builds its response and the other
// is told the relay is busy.
func TestAWokenReadHoldsARequestSlot(t *testing.T) {
	hold := &scanHold{entered: make(chan struct{}, 2), release: make(chan struct{})}
	var once sync.Once
	let := func() { once.Do(func() { close(hold.release) }) }

	cfg := testConfig(t)
	cfg.Limits = Limits{Concurrent: 1}
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil {
			return nil, err
		}
		hold.topicLog = l
		return hold, nil
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	t.Cleanup(let) // before the test server's Close, which waits for the requests held in Scan

	type result struct {
		status int
		body   []byte
	}
	results := make(chan result, 2)
	for i, p := range []string{"alice", "bob"} {
		go func() {
			status, _, body := rawCall(t, ts, "GET", base+"/records?from=1&wait=30000", p, "", nil)
			results <- result{status, body}
		}()
		waitFor(t, "the read to wait", func() bool { return waitingNow(s) == i+1 })
	}

	hold.armed.Store(true)
	mustAppend(t, s, "edge", sid(1), 1, 1)

	select {
	case <-hold.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("no woken read built its response")
	}
	select {
	case r := <-results:
		if e, err := wire.DecodeError(r.body); r.status != 503 || err != nil || e.Code != wire.CodeBusy {
			t.Fatalf("the second woken read got %d %q, want 503 %s", r.status, r.body, wire.CodeBusy)
		}
	case <-hold.entered:
		t.Fatal("two woken reads were building their responses at once, against one request slot")
	case <-time.After(10 * time.Second):
		t.Fatal("the second woken read was neither served nor refused")
	}
	s.slots.mu.Lock()
	inFlight := s.slots.total
	s.slots.mu.Unlock()
	if inFlight != 1 {
		t.Fatalf("%d request slots in use while a woken read builds its response, want 1", inFlight)
	}

	let()
	select {
	case r := <-results:
		if fs, err := wire.DecodeFrames(r.body); r.status != 200 || err != nil || fs.Count != 1 {
			t.Fatalf("the woken read got %d, %d records, %v", r.status, fs.Count, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the woken read was not answered")
	}
	waitFor(t, "the slot and the waiting place to be released", func() bool {
		s.slots.mu.Lock()
		defer s.slots.mu.Unlock()
		return s.slots.total == 0 && waitingNow(s) == 0
	})
}

// A read does not stop an append: the scan that builds a response runs outside
// the topic's lock, which covers compare, append and advance, and its hold lasts
// as long as the appends' own records take to validate and store (decision 40),
// not as long as a reader takes. With a read
// held at the point where it builds its response, an append by another principal
// is acknowledged. The same for the three ways a response is built: by a plain
// read, by a read of a consumer under its lease, and by a read that waited and
// was woken, which scans again.
func TestAReadDoesNotStopAnAppend(t *testing.T) {
	for _, c := range []struct {
		name     string
		path     string // of the read
		wait     bool   // the read waits for a record first
		consumer string // a consumer the read is made under, or ""
	}{
		{name: "a plain read", path: base + "/records?from=1"},
		{name: "a read under a lease", path: base + "/records?from=1&consumer=billing", consumer: "billing"},
		{name: "a read woken by an append", path: base + "/records?from=2&wait=30000", wait: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			hold := &scanHold{entered: make(chan struct{}, 2), release: make(chan struct{})}
			var once sync.Once
			let := func() { once.Do(func() { close(hold.release) }) }
			cfg := testConfig(t)
			cfg.open = func(qc quill.Config) (topicLog, error) {
				l, err := openQuill(qc)
				if err != nil {
					return nil, err
				}
				hold.topicLog = l
				return hold, nil
			}
			s := start(t, cfg)
			ts := serveHandler(t, s)
			t.Cleanup(let) // before the test server's Close, which waits for the requests held in Scan
			mustAppend(t, s, "edge", sid(1), 1, 1)

			lease := ""
			if c.consumer != "" {
				get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/"+c.consumer, "reader", "", wire.RegisterRequest{})
				lease = takeLease(t, ts, "reader", c.consumer, wire.LeaseRequest{}).Token
			}
			type result struct {
				status int
				body   []byte
			}
			read := make(chan result, 1)
			if !c.wait {
				hold.armed.Store(true) // before the read is made: its first scan is the one held
			}
			go func() {
				status, _, body := rawCall(t, ts, "GET", c.path, "reader", lease, nil)
				read <- result{status, body}
			}()
			if c.wait {
				// Its first scan found nothing, which is why it waits; the scan after the wake is the one held.
				waitFor(t, "the read to wait", func() bool { return waitingNow(s) == 1 })
				hold.armed.Store(true)
				mustAppend(t, s, "edge", sid(1), 2, 1) // wakes the read, which scans again
			}
			select {
			case <-hold.entered:
			case <-time.After(10 * time.Second):
				t.Fatal("the read never reached the scan that builds its response")
			}

			// The read is in Scan. An append by another principal must not wait for it.
			appended := make(chan error, 1)
			ctx := testCtx(t)
			go func() {
				_, err := s.append(ctx, "other", noAddr, testTopic, request(t, sid(2), 1, 1))
				appended <- err
			}()
			select {
			case err := <-appended:
				if err != nil {
					t.Fatalf("an append while a read is in Scan: %v", err)
				}
			case <-time.After(5 * time.Second):
				let()
				t.Fatal("an append waited for a read that was scanning: the read holds the topic's lock")
			}
			let()
			select {
			case r := <-read:
				if r.status != 200 {
					t.Fatalf("the read answered %d %q", r.status, r.body)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the read was not answered once it was let go")
			}
		})
	}
}

// A read that has waited and been woken by one record answers with what the log
// holds when it builds its response, up to both bounds: appends that land while
// it is held at the point of building it are in the answer, as many as the
// record bound and the byte bound allow. Each case makes one bound the binding
// one, so that a read built with the two bounds swapped, or either dropped, is
// told apart from a correct one.
func TestAWokenReadIsBuiltUpToBothBounds(t *testing.T) {
	const more = 29 // appended while the woken read is held, after the one that woke it
	for _, c := range []struct {
		name  string
		lim   Limits
		check func(t *testing.T, woken int, plain []uint64)
	}{
		{"records", Limits{ReadRecords: 10, ReadBytes: 1 << 20}, func(t *testing.T, woken int, plain []uint64) {
			if woken != 10 || len(plain) != 10 {
				t.Fatalf("a read woken by 1 record with %d more appended got %d, a plain read got %d, against a limit of 10 records and ample bytes", more, woken, len(plain))
			}
		}},
		{"bytes", Limits{ReadRecords: 1000, ReadBytes: 150}, func(t *testing.T, woken int, plain []uint64) {
			// The bytes cut it to fewer than the records that exist, and at least two:
			// what a read that did not wait is cut to.
			if len(plain) < 2 || len(plain) >= 1+more || woken != len(plain) {
				t.Fatalf("a read woken by 1 record with %d more appended got %d records, a plain read got %d, against a limit of 150 bytes and ample records", more, woken, len(plain))
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			hold := &scanHold{entered: make(chan struct{}, 2), release: make(chan struct{})}
			var once sync.Once
			let := func() { once.Do(func() { close(hold.release) }) }

			cfg := testConfig(t)
			cfg.Limits = c.lim
			cfg.Limits.Wait = 30 * time.Second
			cfg.open = func(qc quill.Config) (topicLog, error) {
				l, err := openQuill(qc)
				if err != nil {
					return nil, err
				}
				hold.topicLog = l
				return hold, nil
			}
			s := start(t, cfg)
			ts := serveHandler(t, s)
			t.Cleanup(let) // before the test server's Close, which waits for the requests held in Scan

			got := background(ts, base+"/records?from=1&wait=30000", "reader")
			waitFor(t, "the read to wait", func() bool { return waitingNow(s) == 1 })
			hold.armed.Store(true)
			mustAppend(t, s, "edge", sid(1), 1, 1)
			select {
			case <-hold.entered:
			case <-time.After(10 * time.Second):
				t.Fatal("the woken read did not build its response")
			}
			mustAppend(t, s, "edge", sid(1), 2, more)
			hold.armed.Store(false)
			let()

			var body []byte
			select {
			case body = <-got:
			case <-time.After(10 * time.Second):
				t.Fatal("the woken read was not answered")
			}
			fs, err := wire.DecodeFrames(body)
			if err != nil {
				t.Fatalf("the woken read: %v (%q)", err, body)
			}
			plain, _ := frames(t, ts, base+"/records?from=1", "reader", "")
			c.check(t, fs.Count, plain)
		})
	}
}

// background makes a GET from another goroutine and delivers the body, or nil.
func background(ts *httptest.Server, path, principal string) <-chan []byte {
	out := make(chan []byte, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+path, nil)
		req.Header.Set("Test-Principal", principal)
		resp, err := ts.Client().Do(req)
		if err != nil {
			out <- nil
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		out <- body
	}()
	return out
}

func waitingNow(s *Server) int {
	s.waiting.mu.Lock()
	defer s.waiting.mu.Unlock()
	return s.waiting.total
}

func leasePath(name string) string  { return base + "/consumers/" + name + "/lease" }
func offsetPath(name string) string { return base + "/consumers/" + name + "/offset" }

func takeLease(t testing.TB, ts *httptest.Server, principal, name string, req wire.LeaseRequest) wire.LeaseResponse {
	t.Helper()
	return get[wire.LeaseResponse](t, ts, "POST", leasePath(name), principal, "", req)
}

// localConsumer tries to take a consumer as a process on the relay host would:
// through quill, with the consumer's lock.
func localConsumer(root, name string) error {
	r, err := quill.OpenReader(filepath.Join(root, testTopic), quill.ReaderOptions{})
	if err != nil {
		return err
	}
	defer r.Close()
	c, err := r.Consumer(name, quill.ConsumerOptions{})
	if err != nil {
		return err
	}
	return c.Close()
}

// T16 (decision 12): a lease is exclusive; a commit needs it; a second client
// gets 409 with the expiry; a read or a commit renews it; and its expiry
// releases the quill consumer's lock, so the next client, or a process on the
// relay host, can take the consumer.
func TestLeases(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Lease: 400 * time.Millisecond}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 20)

	l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	if len(l.Token) != 32 || l.Offset != 1 || l.Lag != 20 || l.TTLMillis != 400 || l.Protected {
		t.Fatalf("a new lease: %+v", l)
	}
	// Exclusive: nobody else, not even the same principal without the token.
	for _, p := range []string{"bob", "alice"} {
		e := refused(t, ts, "POST", leasePath("billing"), p, "", wire.LeaseRequest{}, 409, wire.CodeLeaseHeld)
		if now := time.Now().Unix(); e.Expires < now || e.Expires > now+2 {
			t.Fatalf("lease_held for %s says expires %d, now %d", p, e.Expires, now)
		}
	}
	// While it lives the relay holds the quill consumer's lock.
	if err := localConsumer(cfg.Root, "billing"); err == nil {
		t.Fatal("a local process took a leased consumer")
	}
	// A commit needs the lease: no token, a wrong token, the right token from
	// another principal, the token of another consumer's lease.
	other := takeLease(t, ts, "alice", "audit", wire.LeaseRequest{})
	for name, c := range map[string][2]string{
		"no token": {"alice", ""}, "wrong token": {"alice", strings.Repeat("0", 32)},
		"another principal": {"bob", l.Token}, "another lease's token": {"alice", other.Token},
	} {
		got, _, out := rawCall(t, ts, "PUT", offsetPath("billing"), c[0], c[1], wire.CommitRequest{Next: u64(5)})
		if e, _ := wire.DecodeError(out); got != 409 || e.Code != wire.CodeLeaseLost {
			t.Fatalf("a commit with %s: %d %s", name, got, out)
		}
	}
	if o := get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(11)}); o.Offset != 11 || o.Lag != 10 {
		t.Fatalf("a commit under the lease: %+v", o)
	}
	// Reads and commits keep it alive well past its length.
	// Reads alone, then commits alone, each for twice the lease's length.
	for range 8 {
		time.Sleep(100 * time.Millisecond)
		frames(t, ts, base+"/records?from=11&consumer=billing", "alice", l.Token)
	}
	for range 8 {
		time.Sleep(100 * time.Millisecond)
		get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(12)})
	}
	if r := get[wire.LeaseResponse](t, ts, "POST", leasePath("billing"), "alice", l.Token, wire.LeaseRequest{}); r.Token != l.Token || r.Offset != 12 || r.Lag != 9 {
		t.Fatalf("a renewal after 1.6 s of use: %+v", r)
	}
	// A read for a consumer without its lease is refused, and renews nothing.
	refused(t, ts, "GET", base+"/records?from=11&consumer=billing", "bob", l.Token, nil, 409, wire.CodeLeaseLost)

	// Left alone, it expires: the lock is released and the token is dead.
	waitFor(t, "the lease to expire and release the quill lock", func() bool { return localConsumer(cfg.Root, "billing") == nil })
	refused(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(13)}, 409, wire.CodeLeaseLost)
	l2 := takeLease(t, ts, "bob", "billing", wire.LeaseRequest{})
	if l2.Offset != 12 || l2.Token == l.Token {
		t.Fatalf("the next holder: %+v", l2)
	}
	// Released, it is free at once.
	get[wire.LeaseResponse](t, ts, "POST", leasePath("billing"), "bob", l2.Token, wire.LeaseRequest{Release: true})
	l3 := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	refused(t, ts, "POST", leasePath("billing"), "bob", l2.Token, wire.LeaseRequest{}, 409, wire.CodeLeaseLost)

	// Seek by time, and the commit's own refusals.
	far := time.Now().Unix() + 3600
	if o := get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l3.Token, wire.CommitRequest{Time: &far}); o.Offset != 21 || o.Lag != 0 {
		t.Fatalf("a seek past the last record: %+v", o)
	}
	zero := int64(0)
	if o := get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l3.Token, wire.CommitRequest{Time: &zero}); o.Offset != 1 {
		t.Fatalf("a seek to the beginning: %+v", o)
	}
	for name, body := range map[string]any{
		"past the head": wire.CommitRequest{Next: u64(23)}, "neither": wire.CommitRequest{}, "both": wire.CommitRequest{Next: u64(2), Time: &zero}, "both, next zero": wire.CommitRequest{Next: u64(0), Time: &zero},
		"both, time first": `{"time":0,"next":0}`, "next zero alone": `{"next":0}`, "next null alone": `{"next":null}`,
		"an unknown field": `{"next":2,"force":true}`, "two objects": `{"next":2}{"next":3}`, "not JSON": `next=2`, "empty": ``,
	} {
		got, _, out := rawCall(t, ts, "PUT", offsetPath("billing"), "alice", l3.Token, body)
		if e, _ := wire.DecodeError(out); got != 400 || e.Code != wire.CodeMalformed {
			t.Fatalf("a commit of %s: %d %s", name, got, out)
		}
	}
	refused(t, ts, "PUT", offsetPath("billing"), "alice", l3.Token, strings.Repeat(" ", 5000)+`{"next":2}`, 413, wire.CodeTooLarge)
	refused(t, ts, "POST", leasePath("Billing"), "alice", "", wire.LeaseRequest{}, 400, wire.CodeMalformed)
	refused(t, ts, "POST", leasePath("_archive"), "alice", "", wire.LeaseRequest{}, 400, wire.CodeMalformed)
	refused(t, ts, "POST", leasePath("x"), "alice", "", wire.LeaseRequest{Protect: "maybe"}, 400, wire.CodeMalformed)
	// A release without the token is malformed: it must not fall through to taking a lease.
	refused(t, ts, "POST", leasePath("ghost"), "alice", "", wire.LeaseRequest{Release: true}, 400, wire.CodeMalformed)
	if err := localConsumer(cfg.Root, "ghost"); err != nil {
		t.Fatalf("a release without the token took the consumer: %v", err)
	}

	// A failed log takes its leases with it: the holder is told, and takes again.
	s.topics[testTopic].fail(s.topics[testTopic].log, errInjected)
	waitFor(t, "the reopen", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	refused(t, ts, "PUT", offsetPath("billing"), "alice", l3.Token, wire.CommitRequest{Next: u64(2)}, 409, wire.CodeLeaseLost)
	if l4 := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{}); l4.Offset != 1 {
		t.Fatalf("after the reopen: %+v", l4)
	}
	// Close releases every lock.
	s.Close()
	for _, name := range []string{"billing", "audit"} {
		if err := localConsumer(cfg.Root, name); err != nil {
			t.Fatalf("after Close, %s is still locked: %v", name, err)
		}
	}
}

// Registration, deletion, protection, a consumer held on the relay host, and a
// consumer ahead of the log.
func TestConsumerRoutes(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{LeasesPerPrincipal: 2}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	consumer := func(name string) string { return base + "/consumers/" + name }

	if c := get[wire.ConsumerResponse](t, ts, "POST", consumer("keep"), "alice", "", wire.RegisterRequest{Protect: true}); c.Offset != 1 || !c.Protected {
		t.Fatalf("a protected registration: %+v", c)
	}
	// Registering again without protection leaves it as stored.
	if c := get[wire.ConsumerResponse](t, ts, "POST", consumer("keep"), "alice", "", wire.RegisterRequest{}); !c.Protected {
		t.Fatalf("a second registration cleared the protection: %+v", c)
	}
	// A lease can set and clear it.
	l := takeLease(t, ts, "alice", "keep", wire.LeaseRequest{Protect: wire.ProtectOff})
	if l.Protected {
		t.Fatalf("protect=off: %+v", l)
	}
	// Leased, it can be neither registered nor deleted by anyone.
	for _, e := range []wire.ErrorBody{
		refused(t, ts, "POST", consumer("keep"), "bob", "", wire.RegisterRequest{}, 409, wire.CodeLeaseHeld),
		refused(t, ts, "DELETE", consumer("keep"), "bob", "", nil, 409, wire.CodeLeaseHeld),
	} {
		if e.Expires < time.Now().Unix() {
			t.Fatalf("lease_held without the lease's expiry: %+v", e)
		}
	}
	get[wire.LeaseResponse](t, ts, "POST", leasePath("keep"), "alice", l.Token, wire.LeaseRequest{Release: true})
	if l = takeLease(t, ts, "alice", "keep", wire.LeaseRequest{Protect: wire.ProtectOn}); !l.Protected {
		t.Fatalf("protect=on: %+v", l)
	}
	get[wire.LeaseResponse](t, ts, "POST", leasePath("keep"), "alice", l.Token, wire.LeaseRequest{Release: true})

	if status, _, out := rawCall(t, ts, "DELETE", consumer("keep"), "alice", "", nil); status != 200 {
		t.Fatalf("delete: %d %s", status, out)
	}
	refused(t, ts, "DELETE", consumer("keep"), "alice", "", nil, 404, wire.CodeUnknownConsumer)
	refused(t, ts, "DELETE", consumer("never"), "alice", "", nil, 404, wire.CodeUnknownConsumer)
	refused(t, ts, "POST", consumer("x"), "alice", "", `{"protect":"yes"}`, 400, wire.CodeMalformed)
	refused(t, ts, "GET", consumer("x"), "alice", "", nil, 405, wire.CodeMethodNotAllowed)

	// The bound on leases: two for a principal on a topic.
	takeLease(t, ts, "alice", "one", wire.LeaseRequest{})
	two := takeLease(t, ts, "alice", "two", wire.LeaseRequest{})
	refused(t, ts, "POST", leasePath("three"), "alice", "", wire.LeaseRequest{}, 429, wire.CodePrincipalBusy)
	takeLease(t, ts, "bob", "three", wire.LeaseRequest{})
	get[wire.LeaseResponse](t, ts, "POST", leasePath("two"), "alice", two.Token, wire.LeaseRequest{Release: true})
	takeLease(t, ts, "alice", "four", wire.LeaseRequest{})

	// A consumer a process on the relay host holds cannot be leased.
	r, err := quill.OpenReader(filepath.Join(cfg.Root, testTopic), quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	local, err := r.Consumer("local", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	refused(t, ts, "POST", leasePath("local"), "carol", "", wire.LeaseRequest{}, 409, wire.CodeLeaseHeld)
	local.Close()

	// A consumer whose offset is above the head (the log was restored to an
	// older state) is refused, unless the client asks to rewind it.
	file := filepath.Join(cfg.Root, testTopic, "consumers", "local")
	stored, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, bytes.Replace(stored, []byte(" 1 "), []byte(" 900 "), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	refused(t, ts, "POST", leasePath("local"), "carol", "", wire.LeaseRequest{}, 409, wire.CodeConsumerAhead)
	ahead := takeLease(t, ts, "carol", "local", wire.LeaseRequest{Rewind: true})
	if ahead.Offset != 900 || ahead.Lag != 0 {
		t.Fatalf("a rewind lease: %+v", ahead)
	}
	if o := get[wire.OffsetResponse](t, ts, "PUT", offsetPath("local"), "carol", ahead.Token, wire.CommitRequest{Next: u64(3)}); o.Offset != 3 || o.Lag != 3 {
		t.Fatalf("the rewinding commit: %+v", o)
	}
}

// rules is a test authorizer with the shape of the access file to come: per
// principal, the topics it may append to and read, the consumer-name prefix it
// may use, and whether it may set protection.
type rules map[string]struct {
	appendTo, read []string
	consumerPrefix string
	protect        bool
}

func (r rules) Authorize(a Access) bool {
	p, ok := r[a.Principal]
	if !ok {
		return false
	}
	in := func(list []string) bool {
		for _, t := range list {
			if t == a.Topic {
				return true
			}
		}
		return false
	}
	switch a.Op {
	case OpAppend:
		return in(p.appendTo)
	case OpRead:
		return in(p.read)
	case OpConsume:
		return in(p.read) && p.consumerPrefix != "" && strings.HasPrefix(a.Consumer, p.consumerPrefix) && (!a.Protect || p.protect)
	}
	return false
}

// T24 (decision 18), with a test authorizer: a principal sees only its own
// streams and the topics it may see, and what it may not do is 403 whether or
// not the thing exists.
func TestAPrincipalSeesOnlyItsOwnStreamsAndTopics(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics = append(cfg.Topics, Topic{Name: "audit", Log: quill.Config{Retention: -1}}, Topic{Name: "private", Log: quill.Config{Retention: -1}})
	cfg.Authorizer = rules{
		"edge-1": {appendTo: []string{testTopic}},
		"edge-2": {appendTo: []string{testTopic, "audit"}},
		"reader": {read: []string{testTopic}, consumerPrefix: "reader-"},
		"admin":  {read: []string{testTopic, "audit", "private"}, appendTo: []string{"private"}, consumerPrefix: "a", protect: true},
		"nobody": {},
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	post(t, ts, "edge-1", encoded(sid(1), 1, 3))
	post(t, ts, "edge-1", encoded(sid(2), 5, 1))
	post(t, ts, "edge-2", encoded(sid(1), 1, 7))

	// Streams: each principal gets its own, with nothing of the other's.
	one := get[wire.StreamsResponse](t, ts, "GET", base+"/streams", "edge-1", "", nil).Streams
	if len(one) != 2 || one[0].ID != "01ee0000000000000000000000000000" || one[0].HWM != 3 || one[1].HWM != 5 ||
		one[1].GapsTotal != 1 || len(one[1].Gaps) != 1 || one[1].Gaps[0] != (wire.Gap{From: 1, To: 4}) {
		t.Fatalf("edge-1's streams: %+v", one)
	}
	two := get[wire.StreamsResponse](t, ts, "GET", base+"/streams", "edge-2", "", nil).Streams
	if len(two) != 1 || two[0].HWM != 7 || two[0].LastCentral != 11 {
		t.Fatalf("edge-2's streams: %+v", two)
	}
	// There is no way to ask for another principal's: a parameter is ignored, and
	// a principal that may not append may not ask at all.
	if got := get[wire.StreamsResponse](t, ts, "GET", base+"/streams?principal=edge-2", "edge-1", "", nil).Streams; len(got) != 2 {
		t.Fatalf("with a principal parameter: %+v", got)
	}
	if got := get[wire.StreamsResponse](t, ts, "GET", "/v1/topics/audit/streams", "edge-2", "", nil).Streams; len(got) != 0 {
		t.Fatalf("a topic it has not written to: %+v", got)
	}
	refused(t, ts, "GET", base+"/streams", "reader", "", nil, 403, wire.CodeForbidden)

	// Topics: what the principal may append to or read, and nothing else.
	for principal, want := range map[string]string{
		"edge-1": "[events]", "edge-2": "[audit events]", "reader": "[events]", "admin": "[audit events private]", "nobody": "[]", "stranger": "[]",
	} {
		if got := get[wire.TopicsResponse](t, ts, "GET", "/v1/topics", principal, "", nil).Topics; fmt.Sprint(got) != want {
			t.Errorf("topics for %s: %v, want %s", principal, got, want)
		}
	}
	// Forbidden is forbidden whether or not the topic exists: no way to probe.
	for _, topic := range []string{"private", "does-not-exist"} {
		for _, route := range []string{"/records?from=1", "/head", "/stat", "/offset?time=1", "/streams"} {
			refused(t, ts, "GET", "/v1/topics/"+topic+route, "reader", "", nil, 403, wire.CodeForbidden)
		}
		refused(t, ts, "POST", "/v1/topics/"+topic+"/append", "reader", "", encoded(sid(1), 1, 1), 403, wire.CodeForbidden)
		refused(t, ts, "POST", "/v1/topics/"+topic+"/consumers/reader-1/lease", "reader", "", wire.LeaseRequest{}, 403, wire.CodeForbidden)
	}
	// A writer cannot read, and a reader cannot write.
	refused(t, ts, "GET", base+"/records?from=1", "edge-1", "", nil, 403, wire.CodeForbidden)
	refused(t, ts, "POST", base+"/append", "reader", "", encoded(sid(1), 1, 1), 403, wire.CodeForbidden)

	// Consumers: by name prefix, and protection only where allowed.
	l := takeLease(t, ts, "reader", "reader-1", wire.LeaseRequest{})
	refused(t, ts, "POST", leasePath("billing"), "reader", "", wire.LeaseRequest{}, 403, wire.CodeForbidden)
	refused(t, ts, "POST", leasePath("reader-2"), "reader", "", wire.LeaseRequest{Protect: wire.ProtectOn}, 403, wire.CodeForbidden)
	refused(t, ts, "POST", leasePath("reader-2"), "reader", "", wire.LeaseRequest{Protect: wire.ProtectOff}, 403, wire.CodeForbidden)
	refused(t, ts, "POST", base+"/consumers/reader-2", "reader", "", wire.RegisterRequest{Protect: true}, 403, wire.CodeForbidden)
	refused(t, ts, "DELETE", base+"/consumers/billing", "reader", "", nil, 403, wire.CodeForbidden)
	refused(t, ts, "PUT", offsetPath("billing"), "reader", l.Token, wire.CommitRequest{Next: u64(2)}, 403, wire.CodeForbidden)
	refused(t, ts, "GET", base+"/records?from=1&consumer=billing", "reader", l.Token, nil, 403, wire.CodeForbidden)
	if a := takeLease(t, ts, "admin", "archive", wire.LeaseRequest{Protect: wire.ProtectOn}); !a.Protected {
		t.Fatalf("admin's protected lease: %+v", a)
	}
	// What a read returns names every sender: reading a topic is reading all of it.
	_, envs := frames(t, ts, base+"/records?from=1&consumer=reader-1", "reader", l.Token)
	seen := map[string]bool{}
	for _, e := range envs {
		seen[e.Principal] = true
	}
	if len(envs) != 11 || !seen["edge-1"] || !seen["edge-2"] {
		t.Fatalf("a reader's view: %d records from %v", len(envs), seen)
	}
	if _, _, body := rawCall(t, ts, "GET", base+"/streams", "edge-2", "", nil); strings.Contains(string(body), "edge-1") {
		t.Fatalf("edge-2's streams mention edge-1: %s", body)
	}
}

// A lease ends at its time by the relay's clock, whether or not the timer that
// closes it has run yet: the token is dead, and the consumer can be taken.
func TestALeasePastItsTimeIsDeadBeforeItsTimerRuns(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Limits = Limits{Lease: time.Hour} // the real timer never fires in this test
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	clock.Advance(3599)
	get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(2)})
	clock.Advance(3599) // renewed by the commit, so still live
	get[wire.OffsetResponse](t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(3)})
	clock.Advance(3600)
	refused(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(4)}, 409, wire.CodeLeaseLost)
	refused(t, ts, "GET", base+"/records?from=1&consumer=billing", "alice", l.Token, nil, 409, wire.CodeLeaseLost)
	if next := takeLease(t, ts, "bob", "billing", wire.LeaseRequest{}); next.Offset != 3 {
		t.Fatalf("the next holder: %+v", next)
	}
}

// A read that waits under a lease is cut short of the lease's length, so the
// renewal when the read ends finds the lease alive: a client that asks for the
// longest wait (as long as the lease, by default) can commit after the empty answer.
func TestAWaitingReadDoesNotOutliveItsLease(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Lease: time.Second, Wait: time.Second} // the proportions of the 30 s defaults
	s := start(t, cfg)
	ts := serveHandler(t, s)
	l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
	st, _, body := rawCall(t, ts, "GET", base+"/records?from=1&consumer=billing&wait=1000", "alice", l.Token, nil)
	if st != 200 {
		t.Fatalf("the waiting read: %d %s", st, body)
	}
	if st, _, body := rawCall(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(1)}); st != 200 {
		t.Fatalf("a commit right after a full-length wait: %d %s", st, body)
	}
}

// The renewal when a waited read ends gives the client the lease's whole length
// to commit from then, not what the wait left of it. The clock is the test's: a
// wait that ends after most of the lease, and a commit after most of it again,
// are 1.5 leases after the take, and are inside the lease only if the read's end
// renewed it.
func TestAWaitedReadRenewsTheLeaseWhenItEnds(t *testing.T) {
	const lease = 120 // seconds, on the test's clock; the relay's own timer is real and does not run within the test
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Limits = Limits{Lease: lease * time.Second, Wait: 100 * time.Second} // a wait under a lease is cut to two thirds of it, 80 s
	s := start(t, cfg)
	ts := serveHandler(t, s)
	l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})

	type result struct {
		status int
		body   []byte
	}
	read := make(chan result, 1)
	go func() {
		status, _, body := rawCall(t, ts, "GET", base+"/records?from=1&consumer=billing&wait=100000", "alice", l.Token, nil)
		read <- result{status, body}
	}()
	waitFor(t, "the read to wait", func() bool { return waitingNow(s) == 1 })
	clock.Advance(lease * 2 / 3) // most of the lease is spent waiting
	mustAppend(t, s, "edge", sid(1), 1, 1)
	select {
	case r := <-read:
		if fs, err := wire.DecodeFrames(r.body); r.status != 200 || err != nil || fs.Count != 1 {
			t.Fatalf("the woken read: %d, %d records, %v", r.status, fs.Count, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the woken read was not answered")
	}
	clock.Advance(lease * 5 / 6) // 1.5 leases after the take; inside the lease the read's end renewed
	if st, _, body := rawCall(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: u64(2)}); st != 200 {
		t.Fatalf("a commit %d s after the read ended, in a lease of %d s: %d %s", lease*5/6, lease, st, body)
	}
}

// A stream ID of any length but 32 hex digits is malformed: a 400, whatever
// its length. (A longer one once reached hex.Decode, which panics on a source
// longer than its room.)
func TestAStreamIDOfTheWrongLengthIsMalformed(t *testing.T) {
	for _, v := range []string{"", "ab", strings.Repeat("ab", 15), strings.Repeat("ab", 16) + "a", strings.Repeat("ab", 17), strings.Repeat("ab", 4096), strings.Repeat("zz", 16)} {
		_, err := streamID(v)
		var ref *refusal
		if !errors.As(err, &ref) || ref.status != 400 {
			t.Errorf("streamID of %d characters = %v", len(v), err)
		}
	}
	if id, err := streamID(strings.Repeat("ab", 16)); err != nil || id[0] != 0xab {
		t.Errorf("a good stream ID: %v", err)
	}
}

// F47: the consumers of a topic are bounded. A name past the bound is refused with 503
// consumers_full, by register and by lease alike; a name that is already there is not, and a
// deleted consumer's name still counts, because quill keeps its lock file.
func TestConsumersPerTopicBound(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{ConsumersPerTopic: 3}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	consumer := func(name string) string { return base + "/consumers/" + name }
	register := func(name string) {
		t.Helper()
		get[wire.ConsumerResponse](t, ts, "POST", consumer(name), "mallory", "", wire.RegisterRequest{})
	}
	full := func(method, path string, body any) {
		t.Helper()
		_, h, _ := rawCall(t, ts, method, path, "mallory", "", body)
		if h.Get("Retry-After") == "" {
			t.Errorf("%s %s: a 503 without Retry-After", method, path)
		}
		refused(t, ts, method, path, "mallory", "", body, 503, wire.CodeConsumersFull)
	}

	register("a")
	register("b")
	takeLease(t, ts, "mallory", "c", wire.LeaseRequest{}) // a lease creates a name too
	full("POST", consumer("d"), wire.RegisterRequest{})
	full("POST", leasePath("e"), wire.LeaseRequest{})
	// A refused name was not created.
	if got := get[wire.ConsumersResponse](t, ts, "GET", base+"/consumers", "mallory", "", nil); len(got.Consumers) != 3 {
		t.Fatalf("consumers after the refusals: %+v", got.Consumers)
	}
	// A name that is there is not refused: register again, and take the lease on b.
	register("a")
	takeLease(t, ts, "mallory", "b", wire.LeaseRequest{})
	// Deleting frees the offset file and not the name: quill keeps the lock file.
	get[struct{}](t, ts, "DELETE", consumer("a"), "mallory", "", nil)
	full("POST", consumer("d"), wire.RegisterRequest{})
	register("a")
}

// scanFault is a log whose Scan delivers up to after records and then fails
// with err, as quill's does when a later segment cannot be opened.
type scanFault struct {
	topicLog
	after atomic.Int64
	err   error
}

func (l *scanFault) Scan(offset uint64, limit int, fn func(quill.Record) bool) error {
	n, after := int64(0), l.after.Load()
	stopped := false
	err := l.topicLog.Scan(offset, limit, func(r quill.Record) bool {
		if n == after {
			stopped = true
			return false
		}
		n++
		return fn(r)
	})
	if err == nil && stopped {
		err = l.err
	}
	return err
}

// scanStub is a log whose Scan delivers recs records and then returns err.
type scanStub struct {
	topicLog
	recs int
	err  error
}

func (l scanStub) Scan(offset uint64, limit int, fn func(quill.Record) bool) error {
	for i := range l.recs {
		if !fn(quill.Record{Seq: offset + uint64(i), Payload: []byte("p")}) {
			return nil
		}
	}
	return l.err
}

// sizedStub is a log whose Scan delivers records with the given payloads, in order.
type sizedStub struct {
	topicLog
	payloads [][]byte
}

func (l sizedStub) Scan(offset uint64, limit int, fn func(quill.Record) bool) error {
	for i, p := range l.payloads {
		if i >= limit || !fn(quill.Record{Seq: offset + uint64(i), At: int64(i) * 1000, Payload: p}) {
			return nil
		}
	}
	return nil
}

// scan's answer is the frames of the records it took, byte for byte, whatever
// the sizes of the records and however the buffer it grows is sized: payloads
// from empty to larger than the answer limit, and limits from one byte up.
func TestScanFramesAreTheRecordsFramesWhateverTheSizes(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		payloads := make([][]byte, rng.IntN(300))
		for i := range payloads {
			payloads[i] = bytes.Repeat([]byte{byte(i)}, []int{0, 1, 20, 290, 5000}[rng.IntN(5)]+rng.IntN(3))
		}
		limit, maxBytes := 1+rng.IntN(400), 1+rng.IntN(1<<17)
		frames, n, stopped, err := scan(sizedStub{payloads: payloads}, 7, limit, maxBytes)
		if stopped != nil || err != nil {
			t.Fatalf("stopped=%v err=%v", stopped, err)
		}
		var want []byte
		wantN := 0
		for i, p := range payloads {
			if wantN == limit || wantN > 0 && len(want)+len(p)+3*binary.MaxVarintLen64 > maxBytes {
				break
			}
			want = wire.AppendFrame(want, 7+uint64(i), int64(i)*1000, p)
			wantN++
			if len(want) >= maxBytes {
				break
			}
		}
		if n != wantN || !bytes.Equal(frames, want) {
			t.Fatalf("%d records, limit %d, maxBytes %d: got n=%d, %d bytes; want n=%d, %d bytes", len(payloads), limit, maxBytes, n, len(frames), wantN, len(want))
		}
		if bound := answerCapBound(payloads, maxBytes); cap(frames) > bound {
			t.Fatalf("%d records, limit %d, maxBytes %d: the answer's buffer has capacity %d, over the bound %d", len(payloads), limit, maxBytes, cap(frames), bound)
		}
	}
}

// answerCapBound is the most memory scan's answer may hold: maxBytes, or the
// first record's frame when that is larger, which is taken whatever its size.
func answerCapBound(payloads [][]byte, maxBytes int) int {
	if len(payloads) > 0 {
		return max(maxBytes, len(payloads[0])+3*binary.MaxVarintLen64)
	}
	return maxBytes
}

// The buffer of a read's answer is held while it is written to a slow client,
// and the 256 answer slots are sized for limits.read_bytes each: growing the
// buffer by doubling must not carry its capacity past that, however the sizes
// of the records fall against it.
func TestScanAnswerCapacityStaysWithinReadBytes(t *testing.T) {
	const maxBytes = 1 << 20
	for _, size := range []int{1, 290, 1000, 8000, 100000, maxBytes - 100, 2 * maxBytes} {
		payloads := make([][]byte, 2*maxBytes/size+2)
		for i := range payloads {
			payloads[i] = make([]byte, size)
		}
		frames, n, _, err := scan(sizedStub{payloads: payloads}, 0, len(payloads), maxBytes)
		if err != nil || n == 0 {
			t.Fatalf("%d-byte records: n=%d err=%v", size, n, err)
		}
		if bound := answerCapBound(payloads, maxBytes); cap(frames) > bound {
			t.Errorf("%d-byte records, %d taken, %d bytes: capacity %d is over the bound %d", size, n, len(frames), cap(frames), bound)
		}
	}
}

// scan forgives a gap and a storage error after records, and nothing before
// them; a failed or closed log is never forgiven, so the topic is reopened.
func TestScanAfterAnError(t *testing.T) {
	ioErr := fmt.Errorf("open segment: %w", errInjected)
	for _, tc := range []struct {
		name    string
		recs    int
		err     error
		n       int
		stopped error
		failed  error
	}{
		{"no error", 3, nil, 3, nil, nil},
		{"a gap after records", 3, &quill.GapError{From: 4, To: 9}, 3, nil, nil},
		{"a storage error after records", 3, ioErr, 3, ioErr, nil},
		{"corruption after records", 3, quill.ErrCorrupt, 3, quill.ErrCorrupt, nil},
		{"a failed log after records", 3, quill.ErrFailed, 3, nil, quill.ErrFailed},
		{"a closed log after records", 3, quill.ErrClosed, 3, nil, quill.ErrClosed},
		{"a storage error before records", 0, ioErr, 0, nil, ioErr},
		{"a gap before records", 0, &quill.GapError{From: 1, To: 9}, 0, nil, &quill.GapError{From: 1, To: 9}},
	} {
		frames, n, stopped, err := scan(scanStub{recs: tc.recs, err: tc.err}, 1, 100, 1<<20)
		if n != tc.n || (n > 0) != (len(frames) > 0) || stopped != tc.stopped {
			t.Errorf("%s: n=%d stopped=%v, want n=%d stopped=%v", tc.name, n, stopped, tc.n, tc.stopped)
		}
		if tc.failed == nil && err != nil || tc.failed != nil && err == nil || tc.failed != nil && err.Error() != tc.failed.Error() {
			t.Errorf("%s: err=%v, want %v", tc.name, err, tc.failed)
		}
	}
}

// A storage error met after records does not take the records
// with it: the read answers with them, and the next read meets the error again,
// or does not if it was a fault of the moment. With no record delivered the
// error is the answer.
func TestAReadKeepsTheRecordsBeforeAStorageError(t *testing.T) {
	var fault *scanFault
	var logged bytes.Buffer
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		fault = &scanFault{topicLog: l, err: fmt.Errorf("open segment: %w", errInjected)}
		return fault, err
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 10)

	fault.after.Store(4)
	if seqs, _ := frames(t, ts, base+"/records?from=1", "reader", ""); fmt.Sprint(seqs) != "[1 2 3 4]" {
		t.Fatalf("a read that met a storage error after 4 records: %v", seqs)
	}
	if !strings.Contains(logged.String(), "injected storage error") {
		t.Fatalf("the cause was not logged:\n%s", logged.String())
	}

	fault.after.Store(0)
	refused(t, ts, "GET", base+"/records?from=1", "reader", "", nil, 500, wire.CodeStorage)

	fault.after.Store(1 << 20) // the fault was of the moment: the next read gets everything
	if seqs, _ := frames(t, ts, base+"/records?from=5", "reader", ""); len(seqs) != 6 || seqs[0] != 5 || seqs[5] != 10 {
		t.Fatalf("the read after the fault: %v", seqs)
	}
}

// blockedInHandleLease reports whether a request goroutine is parked on a
// mutex inside handleLease, past c.log(): the one place a take can wait while
// the test holds the topic's lease lock.
func blockedInHandleLease() bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	for _, g := range strings.Split(string(buf), "\n\n") {
		if strings.Contains(g, "(*Server).handleLease") && strings.Contains(g, "(*Mutex).lockSlow") && !strings.Contains(g, "(*call).log") {
			return true
		}
	}
	return false
}

// A take that read the topic's log and then waited for the lease lock while the
// log was taken out of service must not store a lease on the retired log: the
// lease, and the quill consumer's flock with it, would outlive the log and be
// renewed for as long as the client kept asking. It gets the answer a moment
// later would have given, a 503 reopening.
func TestATakeOnALogRetiredWhileItWaitedStoresNoLease(t *testing.T) {
	s := start(t, testConfig(t))
	ts := serveHandler(t, s)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	tp := s.topics[testTopic]
	tp.mu.Lock()
	retired := tp.log
	tp.mu.Unlock()

	// Hold the lease lock, as fail's dropLeases does while it runs, and let a
	// take read the log and queue behind it.
	tp.lmu.Lock()
	held := true
	defer func() {
		if held {
			tp.lmu.Unlock()
		}
	}()
	type answer struct {
		status int
		body   []byte
	}
	answered := make(chan answer, 1)
	go func() {
		status, _, body := rawCall(t, ts, "POST", leasePath("w"), "alice", "", wire.LeaseRequest{})
		answered <- answer{status, body}
	}()
	waitFor(t, "the take to queue for the lease lock", blockedInHandleLease)

	// What fail does before it drops the leases: the log leaves service. There
	// is no lease to drop, so the take finds nothing of the old state but its log.
	tp.mu.Lock()
	tp.log = nil
	tp.mu.Unlock()
	tp.lmu.Unlock()
	held = false

	a := <-answered
	tp.lmu.Lock()
	stored := tp.leases["w"] != nil
	tp.lmu.Unlock()
	// Put the log back so the server closes it.
	tp.mu.Lock()
	tp.log = retired
	tp.mu.Unlock()
	if stored {
		t.Errorf("a lease was stored on a log the topic no longer serves (take answered %d %s)", a.status, a.body)
	}
	if e, _ := wire.DecodeError(a.body); a.status != 503 || e.Code != wire.CodeReopening {
		t.Errorf("the take: %d %s, want 503 %s", a.status, a.body, wire.CodeReopening)
	}
}

// register and delete of a consumer whose lease has passed its time, while its
// timer has not run yet, end the lease first: the relay's own handle on the
// consumer is closed, so they act on the consumer instead of meeting that handle.
func TestRegisterAndDeleteEndALeasePastItsTimeBeforeItsTimerRuns(t *testing.T) {
	for _, op := range []struct {
		name, method, path string
		body               any
	}{
		{"register", "POST", base + "/consumers/billing", wire.RegisterRequest{}},
		{"delete", "DELETE", base + "/consumers/billing", nil},
	} {
		t.Run(op.name, func(t *testing.T) {
			clock := newFakeClock()
			cfg := testConfig(t)
			cfg.now = clock.Now
			cfg.Limits = Limits{Lease: time.Hour} // the real timer never fires in this test
			s := start(t, cfg)
			ts := serveHandler(t, s)
			takeLease(t, ts, "alice", "billing", wire.LeaseRequest{})
			clock.Advance(3600)
			if status, _, out := rawCall(t, ts, op.method, op.path, "alice", "", op.body); status != 200 {
				t.Fatalf("%s of a consumer whose lease ended a moment ago: %d %s", op.name, status, out)
			}
			tp := s.topic(testTopic)
			tp.lmu.Lock()
			left := tp.leases["billing"]
			tp.lmu.Unlock()
			if left != nil {
				t.Fatal("the expired lease is still in the table")
			}
		})
	}
}

// waitErrLog is a log whose first ReadWait fails at once with err, as quill's
// does for a log that has failed or been closed: it returns the condition at
// the head instead of waiting. A log opened after it is the real one.
type waitErrLog struct {
	topicLog
	err error
}

func (l *waitErrLog) ReadWait(ctx context.Context, offset uint64, limit int) ([]quill.Record, error) {
	return nil, l.err
}

// A1-12 (G10): an error from the wait is the answer, not an empty 200. A log
// that failed is a 503 reopening, and the topic is reopened by the read; a log
// that was closed under the read is the same 503, which a client retries; a
// gap is a 416. Only the wait running out is an empty answer, after the full
// wait.
func TestAWaitThatFailsIsNotAnEmptyAnswer(t *testing.T) {
	for _, c := range []struct {
		name    string
		err     error
		status  int
		code    string
		retry   string
		reopens uint64
	}{
		{"failed", fmt.Errorf("%w: injected", quill.ErrFailed), 503, wire.CodeReopening, "1", 1},
		{"closed", quill.ErrClosed, 503, wire.CodeReopening, "1", 0},
		{"gap", &quill.GapError{From: 1, To: 3}, 416, wire.CodeGap, "", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := testConfig(t)
			opened := 0
			cfg.open = func(q quill.Config) (topicLog, error) {
				l, err := openQuill(q)
				if opened++; opened == 1 && err == nil {
					return &waitErrLog{topicLog: l, err: c.err}, nil
				}
				return l, err
			}
			s := start(t, cfg)
			ts := serveHandler(t, s)
			begun := time.Now()
			status, h, out := rawCall(t, ts, "GET", base+"/records?from=1&wait=5000", "reader", "", nil)
			e, derr := wire.DecodeError(out)
			if status != c.status || derr != nil || e.Code != c.code || h.Get("Retry-After") != c.retry {
				t.Fatalf("a wait that failed with %v: got %d %q Retry-After %q (%s), want %d %q Retry-After %q",
					c.err, status, out, h.Get("Retry-After"), derr, c.status, c.code, c.retry)
			}
			if took := time.Since(begun); took > 2*time.Second {
				t.Errorf("the failed wait took %v", took)
			}
			if c.status == 416 && (e.From != 1 || e.To != 3) {
				t.Errorf("the gap is %d to %d, want 1 to 3", e.From, e.To)
			}
			waitFor(t, "the topic to be in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
			if got := s.Stat().Topics[testTopic].Reopens; got != c.reopens {
				t.Errorf("%d reopens, want %d", got, c.reopens)
			}
		})
	}
}

// A1-12: a wait that runs out, on a healthy log, is still an empty 200 and
// still takes the whole wait.
func TestAWaitThatRunsOutIsAnEmptyAnswer(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Wait: 300 * time.Millisecond}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	begun := time.Now()
	if seqs, _ := frames(t, ts, base+"/records?from=1&wait=30000", "reader", ""); len(seqs) != 0 {
		t.Fatalf("a wait at the head returned %v", seqs)
	}
	if took := time.Since(begun); took < 250*time.Millisecond {
		t.Fatalf("the wait ended after %v, before its limit of 300 ms", took)
	}
	if got := s.Stat().Topics[testTopic].Reopens; got != 0 {
		t.Errorf("%d reopens after a timeout", got)
	}
}

// u64 is the address of n, for a CommitRequest whose Next is present.
func u64(n uint64) *uint64 { return &n }
