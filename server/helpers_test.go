package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

const testTopic = "events"

func sid(b byte) envelope.StreamID { return envelope.StreamID{b, 0xee} }

// payloadFor is the payload every test gives stream sequence seq of stream id,
// so a reader can tell a record stored under the wrong sequence.
func payloadFor(id envelope.StreamID, seq uint64) []byte {
	return fmt.Appendf(nil, "%x/%d", id[:2], seq)
}

// request builds, encodes and decodes an append request for sequences first … first+n−1.
func request(t testing.TB, id envelope.StreamID, first uint64, n int) *wire.AppendRequest {
	t.Helper()
	b := wire.AppendRequestHeader(nil, id, first, n)
	for i := range n {
		b = wire.AppendRequestRecord(b, 1700000000+int64(i), payloadFor(id, first+uint64(i)))
	}
	q, err := wire.DecodeAppendRequest(b)
	if err != nil {
		t.Fatal(err)
	}
	return &q
}

// testConfig is one topic that never expires, under a fresh root.
func testConfig(t testing.TB) Config {
	return Config{
		Root:          filepath.Join(t.TempDir(), "root"),
		Topics:        []Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: headerAuth{},
		Authorizer:    allowAll{},
	}
}

// The test authenticators. They live in test files only: nothing that trusts a
// header or allows everything is ever exported (decision 18).

// headerAuth takes the principal from a header, and refuses a request without one.
type headerAuth struct{}

func (headerAuth) Authenticate(r *http.Request) (string, error) {
	if p := r.Header.Get("Test-Principal"); p != "" {
		return p, nil
	}
	return "", errors.New("no Test-Principal header")
}

type allowAll struct{}

func (allowAll) Authorize(Access) bool { return true }

func start(t testing.TB, cfg Config) *Server {
	t.Helper()
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// closeWithin registers a cleanup that closes the relay and waits within d for
// it. Cleanups run last in, first out: call it right after start, and the
// cleanup it registers runs before start's own, whose Close then finds the
// relay closed. Close waits for every request the relay has admitted, and a
// request of the test that never returns (the topic's lock held for good by a
// regression, a log sink that is never let go) would hold the package to its
// timeout with the assertion that caught it unprinted. Here that is one more
// failure line, and the Close is left to its goroutine.
func closeWithin(t testing.TB, s *Server, d time.Duration) {
	t.Helper()
	t.Cleanup(func() {
		closed := make(chan struct{})
		go func() { s.Close(); close(closed) }()
		select {
		case <-closed:
		case <-time.After(d):
			t.Errorf("the relay was not closed within %v: a request of this test never returned", d)
		}
	})
}

// testCtxTimeout bounds the calls a test makes with testCtx. A call of these
// tests takes milliseconds on an idle machine; 15 seconds is some thousand times
// that, so a loaded machine does not trip it. It is also short enough that
// a regression that hangs several tests ends them each in a failure line well
// inside the 90 seconds in which the reproductions of this package are run.
const testCtxTimeout = 15 * time.Second

// testCtx is the context of a test's calls into the relay and its client. A
// call that never returns (a table or a lock a regression left in a state
// nothing leaves) ends with the context's error after testCtxTimeout, which
// the test's own assertion reports, instead of holding the whole package to its
// timeout with no assertion line. It is cancelled when the test ends, before
// the relay's Close if it was made after start. A test that needs a context
// that is never cancelled, or one that it cancels itself, does not use it.
func testCtx(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testCtxTimeout)
	t.Cleanup(cancel)
	return ctx
}

// noAddr is the source of an append that did not come over a connection.
var noAddr netip.Addr

func mustAppend(t testing.TB, s *Server, principal string, id envelope.StreamID, first uint64, n int) wire.Ack {
	t.Helper()
	ack, err := s.append(testCtx(t), principal, noAddr, testTopic, request(t, id, first, n))
	if err != nil {
		t.Fatalf("append %s %x %d+%d: %v", principal, id[:2], first, n, err)
	}
	return ack
}

// stored reads the topic's log from disk, as any process on the relay host
// could, and returns each stream's sequences in central order.
func stored(t testing.TB, root string) map[string][]uint64 {
	t.Helper()
	r, err := quill.OpenReader(filepath.Join(root, testTopic), quill.ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	out := map[string][]uint64{}
	var prev uint64
	err = r.ScanAll(func(rec quill.Record) bool {
		e, err := envelope.Decode(rec.Payload)
		if err != nil {
			t.Fatalf("record %d: %v", rec.Seq, err)
		}
		if string(e.Payload) != string(payloadFor(e.StreamID, e.StreamSeq)) {
			t.Fatalf("record %d: stream sequence %d carries the payload %q", rec.Seq, e.StreamSeq, e.Payload)
		}
		if rec.Seq != prev+1 {
			t.Fatalf("central sequence %d after %d", rec.Seq, prev)
		}
		prev = rec.Seq
		key := fmt.Sprintf("%s/%x", e.Principal, e.StreamID[:2])
		out[key] = append(out[key], e.StreamSeq)
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// wantOnce fails unless the stream's stored sequences are exactly 1 … n, each
// once and in order (G2, G4).
func wantOnce(t testing.TB, got map[string][]uint64, principal string, id envelope.StreamID, n int) {
	t.Helper()
	seqs := got[fmt.Sprintf("%s/%x", principal, id[:2])]
	if len(seqs) != n {
		t.Fatalf("%s/%x: %d records stored, want %d: %v", principal, id[:2], len(seqs), n, clip(seqs))
	}
	for i, seq := range seqs {
		if seq != uint64(i+1) {
			t.Fatalf("%s/%x: position %d holds sequence %d: %v", principal, id[:2], i, seq, clip(seqs))
		}
	}
}

func clip(s []uint64) []uint64 { return s[:min(len(s), 40)] }

func waitFor(t testing.TB, what string, cond func() bool) {
	t.Helper()
	keystest.WaitFor(t, what, 10*time.Second, time.Millisecond, cond)
}

// The fault seam. faultLog sits between the relay and a real quill log and
// holds appended records back until a Sync, as quill holds them in its buffer,
// so that a test can decide what a failure does to them: lose them, or leave
// them on disk without saying so.

type fault int

const (
	noFault      fault = iota
	syncError          // Sync fails once; the log is healthy and the records stay buffered
	syncFailLose       // Sync fails the log (ErrFailed); the buffered records are lost
	syncFailKeep       // Sync fails the log (ErrFailed); the buffered records reached the disk anyway
	appendFail         // AppendBatch fails the log and returns the sequence it assigned; the records reached the disk
	appendRefuse       // AppendBatch refuses once, assigning nothing; the log is healthy
)

type faults struct {
	mu    sync.Mutex
	next  fault
	opens int
	done  int           // opens that have returned
	gate  chan struct{} // if set, every open after the first waits for it
}

func (f *faults) arm(x fault) {
	f.mu.Lock()
	f.next = x
	f.mu.Unlock()
}

// take returns the armed fault if it is one of kinds, and disarms it.
func (f *faults) take(kinds ...fault) fault {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range kinds {
		if f.next == k {
			f.next = noFault
			return k
		}
	}
	return noFault
}

func (f *faults) open(cfg quill.Config) (topicLog, error) {
	f.mu.Lock()
	f.opens++
	n, gate := f.opens, f.gate
	f.mu.Unlock()
	if n > 1 && gate != nil {
		<-gate
	}
	inner, err := quill.Open(cfg)
	f.mu.Lock()
	f.done++
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &faultLog{topicLog: quillLog{inner}, f: f, assigned: inner.Head()}, nil
}

type faultLog struct {
	topicLog // the real log: Read, Stat and ID go straight to it
	f        *faults

	mu       sync.Mutex
	pending  [][][]byte // batches appended and not yet handed to the real log
	assigned uint64     // the last sequence this log has given out
	dead     bool
}

var errInjected = errors.New("injected storage error")

// forward hands the held batches to the real log and makes them durable.
func (l *faultLog) forward() error {
	var last uint64
	for _, batch := range l.pending {
		first, err := l.topicLog.AppendBatch(batch)
		if err != nil {
			return err
		}
		last = first + uint64(len(batch)) - 1
	}
	l.pending = nil
	if last == 0 {
		return nil
	}
	return l.topicLog.Sync(context.Background(), last)
}

func (l *faultLog) AppendBatch(payloads [][]byte) (uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.dead {
		return 0, quill.ErrFailed
	}
	fault := l.f.take(appendFail, appendRefuse)
	if fault == appendRefuse {
		return 0, errInjected
	}
	batch := make([][]byte, len(payloads))
	for i, p := range payloads {
		batch[i] = append([]byte(nil), p...)
	}
	first := l.assigned + 1
	l.pending = append(l.pending, batch)
	l.assigned += uint64(len(batch))
	if fault == appendFail {
		if err := l.forward(); err != nil {
			panic(err)
		}
		l.dead = true
		return first, fmt.Errorf("%w: %w", quill.ErrFailed, errInjected)
	}
	return first, nil
}

func (l *faultLog) Sync(ctx context.Context, seq uint64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if st, _ := l.topicLog.Stat(); seq <= st.Head {
		return nil // durable already, whatever happened since: as quill
	}
	if l.dead {
		return quill.ErrFailed
	}
	switch l.f.take(syncError, syncFailLose, syncFailKeep) {
	case syncError:
		return errInjected
	case syncFailLose:
		l.pending, l.dead = nil, true
		return fmt.Errorf("%w: %w", quill.ErrFailed, errInjected)
	case syncFailKeep:
		if err := l.forward(); err != nil {
			panic(err)
		}
		l.dead = true
		return fmt.Errorf("%w: %w", quill.ErrFailed, errInjected)
	}
	return l.forward()
}

func (l *faultLog) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.dead {
		return quill.ErrFailed
	}
	return l.topicLog.Err()
}

func (l *faultLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	var err error
	if !l.dead {
		err = l.forward()
	}
	return errors.Join(err, l.topicLog.Close())
}

// logHooks scripts a topic's log where faults cannot: the next AppendBatch can
// be answered by a function of the test's own (given the real log, so it can
// store what it likes and return any sequence and error), the next Sync can be
// failed, and every Sync that is asked for is recorded with its sequence. The
// scripts are taken once. Every log a topic opens through it (a reopen opens
// another) shares them.
type logHooks struct {
	mu          sync.Mutex
	appendOnce  func(inner topicLog, payloads [][]byte) (uint64, error)
	syncErrOnce error
	syncs       []uint64
}

func (h *logHooks) open(cfg quill.Config) (topicLog, error) {
	l, err := openQuill(cfg)
	if err != nil {
		return nil, err
	}
	return &hookLog{topicLog: l, h: h}, nil
}

// takeSyncs returns the sequences Sync was asked for since the last call.
func (h *logHooks) takeSyncs() []uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.syncs
	h.syncs = nil
	return s
}

type hookLog struct {
	topicLog
	h *logHooks
}

func (l *hookLog) AppendBatch(payloads [][]byte) (uint64, error) {
	l.h.mu.Lock()
	f := l.h.appendOnce
	l.h.appendOnce = nil
	l.h.mu.Unlock()
	if f != nil {
		return f(l.topicLog, payloads)
	}
	return l.topicLog.AppendBatch(payloads)
}

func (l *hookLog) Sync(ctx context.Context, seq uint64) error {
	l.h.mu.Lock()
	l.h.syncs = append(l.h.syncs, seq)
	err := l.h.syncErrOnce
	l.h.syncErrOnce = nil
	l.h.mu.Unlock()
	if err != nil {
		return err
	}
	return l.topicLog.Sync(ctx, seq)
}
