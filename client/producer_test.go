package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func TestAppendedRecordsReachTheRelaysLog(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	if c.Topic(testTopic) != p {
		t.Fatal("a second Topic call made a second producer")
	}
	begun := time.Now().Unix()
	for seq := uint64(1); seq <= 100; seq++ {
		if got, err := p.Append(payloadFor(seq)); err != nil || got != seq {
			t.Fatalf("Append %d = %d, %v", seq, got, err)
		}
	}
	first, err := p.AppendBatch([][]byte{payloadFor(101), payloadFor(102), payloadFor(103)})
	if err != nil || first != 101 {
		t.Fatalf("AppendBatch = %d, %v", first, err)
	}
	if err := p.Sync(context.Background(), 103); err != nil {
		t.Fatal(err)
	}
	// Durable means on the relay's disk now, before any Close.
	wantOnce(t, r.root, p.StreamID(), 103)
	for _, e := range stored(t, r.root, p.StreamID()) {
		if e.SourceAt < begun || e.SourceAt > time.Now().Unix() {
			t.Fatalf("sequence %d has source time %d", e.StreamSeq, e.SourceAt)
		}
	}
	for name, seq := range map[string]uint64{"zero": 0, "not yet appended": 104} {
		if err := p.Sync(context.Background(), seq); !errors.Is(err, ErrNotAppended) {
			t.Errorf("Sync of a sequence that is %s: %v", name, err)
		}
	}
	if first, err := p.AppendBatch(nil); first != 0 || err != nil {
		t.Errorf("an empty batch: %d, %v", first, err)
	}
	if err := p.Flush(); err != nil {
		t.Errorf("Flush: %v", err)
	}
	if _, err := c.Topic("Bad Topic").Append(nil); !errors.Is(err, ErrConfig) {
		t.Errorf("a topic name that is not a name: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := p.Append([]byte("late")); !errors.Is(err, ErrClosed) {
		t.Errorf("Append after Close: %v", err)
	}
	if late := c.Topic("other"); late.Close() != nil {
		t.Errorf("closing a producer made after Close failed")
	} else if _, err := late.Append(nil); !errors.Is(err, ErrClosed) {
		t.Errorf("a producer made after Close: %v", err)
	}
}

// Records are sent without a Sync or Flush, once FlushInterval passes or
// FlushBytes are buffered, and Close delivers the rest.
func TestRecordsAreSentBySizeIntervalAndClose(t *testing.T) {
	s := &script{answer: ok}
	ts := serveTLS(t, s)
	c := dial(t, ts, func(o *Options) { o.FlushInterval = time.Hour; o.FlushBytes = 200 })
	p := c.Topic(testTopic)
	p.Append(make([]byte, 50))
	time.Sleep(30 * time.Millisecond)
	if n := len(s.seen()); n != 0 {
		t.Fatalf("%d requests before the buffer reached FlushBytes", n)
	}
	p.Append(make([]byte, 150))
	waitFor(t, "a request at FlushBytes", func() bool { return len(s.seen()) == 1 })
	p.Append(make([]byte, 10))
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if seen := s.seen(); len(seen) != 2 || seen[0].count != 2 || seen[1].first != 3 {
		t.Fatalf("requests: %+v", seen)
	}

	c = dial(t, ts, func(o *Options) { o.FlushInterval = 10 * time.Millisecond })
	c.Topic(testTopic).Append([]byte("x"))
	waitFor(t, "a request at FlushInterval", func() bool { return len(s.seen()) == 3 })
}

// A request never carries more than MaxBatchBytes, except a single record that is larger.
func TestBatchesAreBoundedByMaxBatchBytes(t *testing.T) {
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, s), func(o *Options) { o.MaxBatchBytes = 1000; o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	for range 10 {
		p.Append(make([]byte, 300))
	}
	p.Append(make([]byte, 5000))
	if err := p.Sync(context.Background(), 11); err != nil {
		t.Fatal(err)
	}
	seen := s.seen()
	total := 0
	for _, r := range seen {
		if r.count > 3 {
			t.Fatalf("a request of %d records of 300 bytes against a 1000-byte batch: %+v", r.count, seen)
		}
		total += r.count
	}
	if total != 11 {
		t.Fatalf("%d records sent in %+v", total, seen)
	}
}

// batchLen cuts at the record count limit and at the byte bound, never below one record.
func TestBatchLen(t *testing.T) {
	const maxBytes = 1000
	half := maxBytes/2 - recordOverhead
	for _, tc := range []struct {
		name  string
		sizes []int
		limit int
		want  int
	}{
		{"none", nil, 0, 0},
		{"all fit", []int{100, 100, 100}, 0, 3},
		{"exactly the bound", []int{half, half}, 0, 2},
		{"one byte over the bound", []int{half, half + 1}, 0, 1},
		{"cut by bytes", []int{284, 284, 284, 284}, 0, 3},
		{"cut by limit", []int{1, 1, 1, 1, 1}, 2, 2},
		{"limit above count", []int{1, 1}, 5, 2},
		{"a single record over the bound goes alone", []int{5000, 1, 1}, 0, 1},
		{"limit of one", []int{1, 1}, 1, 1},
	} {
		got := batchLen(len(tc.sizes), tc.limit, maxBytes, func(i int) int { return tc.sizes[i] })
		if got != tc.want {
			t.Errorf("%s: batchLen = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// T13 (G10): a 4xx other than 413 and 429 is permanent. The request is sent
// once; the producer stops; Sync, Append and Close all report the refusal.
func TestA4xxIsPermanent(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 405, 409, 416, 418, 301, 204} {
		s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) {
			return status, map[string]string{"Location": "http://example.invalid/", "Retry-After": "1"}
		}}
		c := dial(t, serveTLS(t, s), nil)
		p := c.Topic(testTopic)
		seq, _ := p.Append([]byte("x"))
		err := p.Sync(context.Background(), seq)
		var se *StatusError
		if !errors.As(err, &se) || se.Status != status || !se.Permanent() {
			t.Fatalf("status %d: Sync returned %v", status, err)
		}
		if status >= 400 && (se.Code != "scripted" || se.Error() != fmt.Sprintf("relay: %d scripted: as the test asked", status)) {
			t.Errorf("status %d: the error body was not read: %v", status, se)
		}
		time.Sleep(20 * time.Millisecond)
		if n := len(s.seen()); n != 1 {
			t.Errorf("status %d: the request was sent %d times", status, n)
		}
		if _, err := p.Append([]byte("y")); !errors.As(err, &se) {
			t.Errorf("status %d: Append after the refusal: %v", status, err)
		}
		if err := p.Flush(); !errors.As(err, &se) {
			t.Errorf("status %d: Flush after the refusal: %v", status, err)
		}
		if err := c.Close(); !errors.As(err, &se) {
			t.Errorf("status %d: Close after the refusal: %v", status, err)
		}
	}
}

// Acked is the high-water mark of what the relay has acknowledged: it counts what a
// request stored, stays there when a later request is refused for good, and is what a
// caller reports as stored after the refusal.
func TestAckedCountsWhatTheRelayAcknowledged(t *testing.T) {
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n > 1 {
			return http.StatusForbidden, nil
		}
		return http.StatusOK, nil
	}}
	c := dial(t, serveTLS(t, s), func(o *Options) { o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	if got := p.Acked(); got != 0 {
		t.Fatalf("Acked before anything was sent = %d", got)
	}
	p.Append([]byte("a"))
	if err := p.Sync(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if got := p.Acked(); got != 1 {
		t.Fatalf("Acked after one acknowledged record = %d, want 1", got)
	}
	p.Append([]byte("b"))
	p.Append([]byte("c"))
	var se *StatusError
	if err := p.Sync(context.Background(), 3); !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Fatalf("Sync after the refusal: %v", err)
	}
	if got := p.Acked(); got != 1 {
		t.Fatalf("Acked after a refusal for good of the next two = %d, want 1", got)
	}
}

// MaybeStored says whether the relay may hold records Acked does not count: a request that
// ended with no answer or a 5xx, whose records are still unacknowledged, may have been
// stored; a 429 or a refusal for good stored nothing; and an acknowledgement of everything
// sent ends the doubt.
func TestMaybeStoredSaysWhetherALostAnswerLeavesUncountedRecords(t *testing.T) {
	cases := []struct {
		name    string
		answers []int // the status of each request in turn; -1 drops the connection
		want    bool
	}{
		{"refused at once", []int{403}, false},
		{"a 429, then refused", []int{429, 403}, false},
		{"a 500, then refused", []int{500, 403}, true},
		{"a dropped connection, then refused", []int{-1, 403}, true},
		{"a 500, then acknowledged", []int{500, 200, 403}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
				if n > len(tc.answers) {
					return http.StatusForbidden, nil
				}
				if tc.answers[n-1] == -1 {
					panic(http.ErrAbortHandler)
				}
				return tc.answers[n-1], nil
			}}
			c := dial(t, serveTLS(t, s), func(o *Options) { o.backoff = 20 * time.Millisecond; o.FlushInterval = time.Hour })
			p := c.Topic(testTopic)
			seq, _ := p.Append([]byte("x"))
			if slices.Contains(tc.answers, 200) {
				if err := p.Sync(context.Background(), seq); err != nil {
					t.Fatal(err)
				}
				if p.MaybeStored() {
					t.Fatal("MaybeStored after every record was acknowledged")
				}
				seq, _ = p.Append([]byte("y"))
			}
			var se *StatusError
			if err := p.Sync(context.Background(), seq); !errors.As(err, &se) || se.Status != http.StatusForbidden {
				t.Fatalf("Sync = %v, want the 403", err)
			}
			if got := p.MaybeStored(); got != tc.want {
				t.Fatalf("MaybeStored = %v, want %v", got, tc.want)
			}
		})
	}
}

// T13 (G10): a 5xx, a 429, a dropped connection and a 200 that is not an ack
// are all retried, with a growing delay, until the relay acknowledges.
func TestA5xxBacksOffAndIsRetried(t *testing.T) {
	for name, failure := range map[string]int{"500": 500, "502": 502, "503": 503, "599": 599, "429": 429, "a dropped connection": -1, "a 200 that is not an ack": -2} {
		s := &script{}
		s.answer = func(n int, _ *wire.AppendRequest) (int, map[string]string) {
			if n > 4 {
				return 200, nil
			}
			switch failure {
			case -1:
				panic(http.ErrAbortHandler)
			case -2:
				return 200, map[string]string{"Content-Length": "0"}
			}
			return failure, nil
		}
		ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if failure == -2 {
				s.mu.Lock()
				n := len(s.requests)
				s.mu.Unlock()
				if n < 4 {
					s.mu.Lock()
					s.requests = append(s.requests, scripted{at: time.Now()})
					s.mu.Unlock()
					w.Write([]byte("not an ack"))
					return
				}
			}
			s.ServeHTTP(w, r)
		}))
		c := dial(t, ts, func(o *Options) { o.backoff = 20 * time.Millisecond })
		p := c.Topic(testTopic)
		seq, _ := p.Append([]byte("x"))
		if err := p.Sync(context.Background(), seq); err != nil {
			t.Fatalf("%s: Sync: %v", name, err)
		}
		seen := s.seen()
		if len(seen) != 5 {
			t.Fatalf("%s: %d requests, want 4 failures and a success", name, len(seen))
		}
		// The delays are at least three quarters of 20, 40, 80 and 160 ms.
		for i, floor := range []time.Duration{15, 30, 60, 120} {
			if gap := seen[i+1].at.Sub(seen[i].at); gap < floor*time.Millisecond {
				t.Errorf("%s: retry %d came after %v, want at least %v", name, i+1, gap, floor*time.Millisecond)
			}
		}
		// After a success the next failure starts from the first delay again.
		if got := backoff(20*time.Millisecond, time.Second, 1); got < 15*time.Millisecond || got > 20*time.Millisecond {
			t.Errorf("first backoff %v", got)
		}
	}
	if got := backoff(time.Second, defaultBackoffTo, 100); got < defaultBackoffTo*3/4 || got > defaultBackoffTo {
		t.Errorf("the hundredth backoff is %v", got)
	}
}

// T13: Retry-After is honoured in both of its forms.
func TestRetryAfterInSecondsAndAsAnHTTPDate(t *testing.T) {
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	for v, want := range map[string]time.Duration{
		"0":                              0,
		"7":                              7 * time.Second,
		"Fri, 13 Nov 2026 12:00:30 GMT":  30 * time.Second,
		"Friday, 13-Nov-26 12:01:00 GMT": time.Minute,     // RFC 850
		"Fri Nov 13 12:00:05 2026":       5 * time.Second, // asctime
		"Fri, 13 Nov 2026 11:00:00 GMT":  0,               // in the past
		"99999999999":                    maxRetryAfter,   // a relay cannot park a client
		"Sat, 14 Nov 2026 12:00:00 GMT":  maxRetryAfter,
		"9223372036854775807":            maxRetryAfter,
		"-5":                             0,
		"":                               0,
		"soon":                           0,
		"1.5":                            0,
	} {
		if got := retryAfter(v, now); got != want {
			t.Errorf("Retry-After %q = %v, want %v", v, got, want)
		}
	}
	// And the producer waits for it: both forms, against the real clock. An
	// HTTP-date has whole seconds, so two seconds ahead is at least one away.
	for name, header := range map[string]func() string{
		"seconds": func() string { return "1" },
		"date":    func() string { return time.Now().Add(2 * time.Second).UTC().Format(http.TimeFormat) },
	} {
		s := &script{}
		s.answer = func(n int, _ *wire.AppendRequest) (int, map[string]string) {
			if n == 1 {
				return 503, map[string]string{"Retry-After": header()}
			}
			return 200, nil
		}
		c := dial(t, serveTLS(t, s), nil)
		p := c.Topic(testTopic)
		seq, _ := p.Append([]byte("x"))
		if err := p.Sync(context.Background(), seq); err != nil {
			t.Fatal(err)
		}
		seen := s.seen()
		if gap := seen[1].at.Sub(seen[0].at); len(seen) != 2 || gap < 900*time.Millisecond || gap > 3*time.Second {
			t.Errorf("Retry-After as %s: the retry came after %v", name, gap)
		}
	}
}

// T13: a 413 halves the batch, again and again, until the relay takes it; the
// smaller size is kept. A single record that is too large is permanent.
func TestA413HalvesTheBatch(t *testing.T) {
	s := &script{answer: func(_ int, req *wire.AppendRequest) (int, map[string]string) {
		if req.Count > 5 {
			return 413, nil
		}
		return 200, nil
	}}
	c := dial(t, serveTLS(t, s), func(o *Options) { o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	for seq := uint64(1); seq <= 40; seq++ {
		p.Append(payloadFor(seq))
	}
	if err := p.Sync(context.Background(), 40); err != nil {
		t.Fatal(err)
	}
	var counts []int
	next := uint64(1)
	for _, r := range s.seen() {
		counts = append(counts, r.count)
		if r.first != next {
			t.Fatalf("a request starts at %d, want %d: %+v", r.first, next, s.seen())
		}
		if r.count <= 5 {
			next += uint64(r.count)
		}
	}
	if fmt.Sprint(counts) != "[40 20 10 5 5 5 5 5 5 5 5]" {
		t.Fatalf("request sizes %v", counts)
	}

	one := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) { return 413, nil }}
	c = dial(t, serveTLS(t, one), nil)
	p = c.Topic(testTopic)
	p.Append([]byte("a"))
	p.Append([]byte("b"))
	var se *StatusError
	if err := p.Sync(context.Background(), 2); !errors.As(err, &se) || se.Status != 413 {
		t.Fatalf("a record the relay will never take: %v", err)
	}
	if seen := one.seen(); len(seen) != 2 || seen[0].count != 2 || seen[1].count != 1 {
		t.Fatalf("requests %+v", seen)
	}
}

// T13 (G2): the relay stores a request durably and the answer is lost. The
// client retries, the relay deduplicates, and each record is stored once.
func TestAResponseDroppedAfterDurableIsRetriedAndDeduplicated(t *testing.T) {
	var dropped atomic.Int32
	r := startRelay(t, func(real http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if dropped.Add(1)%2 == 1 {
				// The relay does all of its work; then the connection dies before the answer.
				rec := &discard{h: http.Header{}}
				real.ServeHTTP(rec, req)
				if rec.status != 200 {
					panic(fmt.Sprintf("the relay answered %d", rec.status))
				}
				panic(http.ErrAbortHandler)
			}
			real.ServeHTTP(w, req)
		})
	})
	c := dial(t, r.ts, nil)
	p := c.Topic(testTopic)
	for seq := uint64(1); seq <= 60; seq++ {
		p.Append(payloadFor(seq))
		if seq%20 == 0 {
			if err := p.Sync(context.Background(), seq); err != nil {
				t.Fatal(err)
			}
		}
	}
	if dropped.Load() < 6 {
		t.Fatalf("only %d requests reached the relay", dropped.Load())
	}
	wantOnce(t, r.root, p.StreamID(), 60)
}

type discard struct {
	h      http.Header
	status int
}

func (d *discard) Header() http.Header { return d.h }
func (d *discard) WriteHeader(s int)   { d.status = s }
func (d *discard) Write(b []byte) (int, error) {
	if d.status == 0 {
		d.status = 200
	}
	return len(b), nil
}

// T14 (decision 21): with the relay down and the buffer full, Append fails at
// once with ErrBackpressure. Nothing buffered is dropped: when the relay
// returns, every record that Append accepted is delivered, once and in order.
func TestAFullBufferWithTheRelayDownIsBackpressure(t *testing.T) {
	var down atomic.Bool
	down.Store(true)
	r := startRelay(t, func(real http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if down.Load() {
				panic(http.ErrAbortHandler)
			}
			real.ServeHTTP(w, req)
		})
	})
	c := dial(t, r.ts, func(o *Options) { o.MaxBufferBytes = 2000 })
	p := c.Topic(testTopic)
	var accepted uint64
	deadline := time.Now().Add(5 * time.Second)
	for {
		begun := time.Now()
		seq, err := p.Append(payloadFor(accepted + 1))
		if errors.Is(err, ErrBackpressure) {
			if took := time.Since(begun); took > 100*time.Millisecond {
				t.Fatalf("ErrBackpressure took %v", took)
			}
			break
		}
		if err != nil || seq != accepted+1 {
			t.Fatalf("Append = %d, %v", seq, err)
		}
		accepted = seq
		if time.Now().After(deadline) {
			t.Fatal("the buffer never filled")
		}
	}
	if accepted < 50 || accepted > 100 { // 2000 bytes of records of about 25
		t.Fatalf("%d records were accepted into a 2000-byte buffer", accepted)
	}
	// It stays refused, and a refused record takes no sequence.
	if _, err := p.Append([]byte("x")); !errors.Is(err, ErrBackpressure) {
		t.Fatalf("a second Append into the full buffer: %v", err)
	}
	if _, err := p.AppendBatch([][]byte{make([]byte, 3000)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("a batch larger than the buffer: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	if err := p.Sync(ctx, accepted); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Sync with the relay down: %v", err)
	}
	cancel()

	down.Store(false)
	if err := p.Sync(context.Background(), accepted); err != nil {
		t.Fatal(err)
	}
	seq, err := p.Append(payloadFor(accepted + 1))
	if err != nil || seq != accepted+1 {
		t.Fatalf("Append after the relay returned = %d, %v", seq, err)
	}
	// What an acknowledgement frees is what the record took, no more: once all is
	// acknowledged, the relay down again fills the buffer at the same count, not at a
	// bound that drifted open (A7 second reader, Y-44: releasing twice the overhead
	// passed every test of the package).
	if err := p.Sync(context.Background(), seq); err != nil {
		t.Fatal(err)
	}
	down.Store(true)
	// The buffer is empty now: it takes the records whose payloads and 16 bytes
	// each fit in its 2000.
	want, room := uint64(0), 2000
	for n := seq + 1; room >= len(payloadFor(n))+16; n++ {
		room -= len(payloadFor(n)) + 16
		want++
	}
	var again uint64
	for {
		next, err := p.Append(payloadFor(seq + 1))
		if errors.Is(err, ErrBackpressure) {
			break
		}
		if err != nil || next != seq+1 {
			t.Fatalf("Append into the emptied buffer = %d, %v", next, err)
		}
		seq, again = next, again+1
		if again > 2*want {
			break
		}
	}
	if again != want {
		t.Fatalf("the emptied buffer took %d records before backpressure, want %d", again, want)
	}
	down.Store(false)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	wantOnce(t, r.root, p.StreamID(), seq)
}

// While the relay is acknowledging, a full buffer makes Append wait for room
// instead of failing: backpressure is for a relay that is not there.
func TestAFullBufferWithTheRelayUpWaits(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, func(o *Options) { o.MaxBufferBytes = 500; o.FlushBytes = 100 })
	p := c.Topic(testTopic)
	const n = 2000
	var wg sync.WaitGroup
	var mu sync.Mutex
	next := uint64(1)
	for range 4 {
		wg.Go(func() {
			for {
				mu.Lock()
				if next > n {
					mu.Unlock()
					return
				}
				seq, err := p.Append(payloadFor(next))
				if err != nil || seq != next {
					mu.Unlock()
					t.Errorf("Append %d = %d, %v", next, seq, err)
					return
				}
				next++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	wantOnce(t, r.root, p.StreamID(), n)
}

// Close gives up after CloseTimeout and says what it left; an Append that was
// waiting for room is released.
func TestCloseReportsWhatItCouldNotDeliver(t *testing.T) {
	block := make(chan struct{})
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer close(block)
	c := dial(t, ts, func(o *Options) { o.CloseTimeout = 50 * time.Millisecond; o.MaxBufferBytes = 100 })
	p := c.Topic(testTopic)
	p.Append(make([]byte, 60))
	// The relay holds the first request without answering: the producer is not
	// failing, so a second record that does not fit waits.
	waiting := make(chan error, 1)
	go func() {
		_, err := p.Append(make([]byte, 60))
		waiting <- err
	}()
	select {
	case err := <-waiting:
		t.Fatalf("Append into a full buffer returned %v while the relay was only slow", err)
	case <-time.After(50 * time.Millisecond):
	}
	begun := time.Now()
	err := c.Close()
	if !errors.Is(err, ErrUndelivered) || time.Since(begun) > 2*time.Second {
		t.Fatalf("Close = %v after %v", err, time.Since(begun))
	}
	if err := <-waiting; !errors.Is(err, ErrClosed) {
		t.Fatalf("the waiting Append returned %v", err)
	}
	if err := p.Sync(context.Background(), 1); !errors.Is(err, ErrClosed) {
		t.Fatalf("Sync after a Close that gave up: %v", err)
	}
	if err := p.Close(); !errors.Is(err, ErrUndelivered) {
		t.Fatalf("a second Close: %v", err)
	}
}

// SyncAppends: Append returns only when the record is durable on the relay.
func TestSyncAppends(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, func(o *Options) { o.SyncAppends = true; o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	for seq := uint64(1); seq <= 5; seq++ {
		if got, err := p.Append(payloadFor(seq)); err != nil || got != seq {
			t.Fatalf("Append = %d, %v", got, err)
		}
		wantOnce(t, r.root, p.StreamID(), seq)
	}
}

// T22 (decision 16): the client has no plaintext mode, and does not follow a
// relay's redirect to one.
func TestTheClientRefusesPlaintext(t *testing.T) {
	identity, _ := testRelay.Client(t.TempDir(), "") // a key file that names no relay
	for _, endpoint := range []string{"http://relay.example:8443", "relay.example:8443", "ws://relay.example", "HTTP://relay.example", "//relay.example", ""} {
		if c, err := Dial(Options{Identity: identity, Endpoint: endpoint}); !errors.Is(err, ErrInsecure) {
			t.Errorf("Dial(%q) = %v, %v", endpoint, c, err)
		}
	}
	for _, endpoint := range []string{"https://", "https://relay.example/path", "https://user@relay.example", "https://relay.example?x=1", "https://relay.example:port"} {
		if _, err := Dial(Options{Identity: identity, Endpoint: endpoint}); !errors.Is(err, ErrConfig) {
			t.Errorf("Dial(%q) = %v", endpoint, err)
		}
	}
	if _, err := Dial(Options{Identity: identity, Endpoint: "https://relay.example", MaxBufferBytes: -1}); !errors.Is(err, ErrConfig) {
		t.Errorf("a negative size: %v", err)
	}
	if c, err := Dial(Options{Identity: identity, Endpoint: "https://relay.example:8443/"}); err != nil || c.Close() != nil {
		t.Errorf("a good endpoint: %v", err)
	}
	// A relay that redirects to plaintext is not followed there.
	s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) {
		return 307, map[string]string{"Location": "http://127.0.0.1:1/v1/topics/events/append"}
	}}
	c := dial(t, serveTLS(t, s), nil)
	p := c.Topic(testTopic)
	p.Append([]byte("x"))
	var se *StatusError
	if err := p.Sync(context.Background(), 1); !errors.As(err, &se) || se.Status != 307 {
		t.Fatalf("a redirect: %v", err)
	}
	// A server whose key the client does not pin is not spoken to, whether
	// its certificate is one an authority signed or another relay's key.
	for name, tlsConfig := range map[string]*tls.Config{"a web certificate": nil, "another relay's key": keystest.NewRelay(t.TempDir()).TLS()} {
		untrusted := httptest.NewUnstartedServer(&script{answer: ok})
		untrusted.Config.ErrorLog = log.New(io.Discard, "", 0) // the refused handshakes are the point
		untrusted.TLS = tlsConfig
		untrusted.StartTLS()
		defer untrusted.Close()
		c, err := Dial(Options{Identity: identity, Endpoint: untrusted.URL, CloseTimeout: 20 * time.Millisecond, backoff: time.Millisecond})
		if err != nil {
			t.Fatal(err)
		}
		p = c.Topic(testTopic)
		p.Append([]byte("x"))
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		if err := p.Sync(ctx, 1); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%s: Sync = %v", name, err)
		}
		if n := len(untrusted.Config.Handler.(*script).seen()); n != 0 {
			t.Fatalf("%s: %d requests reached a relay whose key was not pinned", name, n)
		}
		c.Close()
	}
}

// A well-formed ack that does not cover the request (fewer records than were
// sent, or a mark below the last of them) acknowledges nothing: the producer
// sends again.
func TestAnAckThatDoesNotCoverTheRequestIsNotAnAcknowledgement(t *testing.T) {
	for name, short := range map[string]wire.Ack{
		"fewer records":      {Accepted: 2, FirstCentral: 1, LastCentral: 2, HWM: 3},
		"a mark below":       {Accepted: 3, FirstCentral: 1, LastCentral: 3, HWM: 2},
		"another request's":  {Duplicates: 1, HWM: 1},
		"more than was sent": {Accepted: 4, FirstCentral: 1, LastCentral: 4, HWM: 4},
	} {
		s := &script{answer: ok}
		var n atomic.Int32
		ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if n.Add(1) <= 2 {
				b, err := wire.AppendAck(nil, &short)
				if err != nil {
					panic(err)
				}
				w.Write(b)
				return
			}
			s.ServeHTTP(w, r)
		}))
		c := dial(t, ts, func(o *Options) { o.FlushInterval = time.Hour })
		p := c.Topic(testTopic)
		p.AppendBatch([][]byte{{1}, {2}, {3}})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := p.Sync(ctx, 3); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cancel()
		if seen := s.seen(); n.Load() != 3 || len(seen) != 1 || seen[0].first != 1 || seen[0].count != 3 {
			t.Errorf("%s: %d requests; the relay finally saw %+v", name, n.Load(), seen)
		}
	}
}

// Stream.Append sends until everything is acknowledged: it backs off on a 5xx
// and says so through OnRetry, halves on a 413, and stops for a refusal that is
// permanent or a context that ends.
func TestStreamAppend(t *testing.T) {
	recs := make([]StreamRecord, 40)
	for i := range recs {
		recs[i] = StreamRecord{SourceAt: int64(i), Payload: payloadFor(uint64(100 + i))}
	}
	id := [16]byte{9}
	s := &script{}
	s.answer = func(n int, req *wire.AppendRequest) (int, map[string]string) {
		switch {
		case req.StreamID != id || req.First < 100:
			panic("the stream's ID or sequences are not the caller's")
		case n <= 2:
			return 500, nil
		case req.Count > 12:
			return 413, nil
		}
		return 200, nil
	}
	c := dial(t, serveTLS(t, s), nil)
	st := c.Stream(testTopic, id)
	retries := 0
	st.OnRetry = func(err error, wait time.Duration) {
		var se *StatusError
		if !errors.As(err, &se) || se.Status != 500 || wait <= 0 {
			t.Errorf("OnRetry(%v, %v)", err, wait)
		}
		retries++
	}
	ack, err := st.Append(context.Background(), 100, recs)
	if err != nil || ack != (Ack{Accepted: 40, Gap: 0, HWM: 139}) || retries != 2 {
		t.Fatalf("Append = %+v, %v, after %d retries", ack, err, retries)
	}
	var counts []int
	for _, r := range s.seen() {
		counts = append(counts, r.count)
	}
	if fmt.Sprint(counts) != "[40 40 40 20 10 10 10 10]" {
		t.Fatalf("request sizes %v", counts)
	}
	// The same call again is all duplicates, in the smaller requests it learnt.
	if ack, err := st.Append(context.Background(), 100, recs[:20]); err != nil || ack != (Ack{Duplicates: 20, HWM: 139}) {
		t.Fatalf("the same records again: %+v, %v", ack, err)
	}
	if ack, err := st.Append(context.Background(), 1, nil); err != nil || ack != (Ack{}) {
		t.Fatalf("no records: %+v, %v", ack, err)
	}

	for name, status := range map[string]int{"a permanent refusal": 403, "a single record the relay will not take": 413} {
		s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) { return status, nil }}
		st := dial(t, serveTLS(t, s), nil).Stream(testTopic, id)
		var se *StatusError
		if _, err := st.Append(context.Background(), 1, recs[:1]); !errors.As(err, &se) || se.Status != status || len(s.seen()) != 1 {
			t.Errorf("%s: %v after %d requests", name, err, len(s.seen()))
		}
	}
	// A relay that is down: it takes one request, so that the connection is set
	// up (the TLS handshake of a loaded host can take longer than the deadline
	// below), then answers 503 to every request after it.
	down := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n == 1 {
			return http.StatusOK, nil
		}
		return http.StatusServiceUnavailable, nil
	}}
	st = dial(t, serveTLS(t, down), nil).Stream(testTopic, id)
	if _, err := st.Append(context.Background(), 1, recs[:1]); err != nil {
		t.Fatalf("the first request, which sets the connection up: %v", err)
	}
	// The deadline bounds the retries, so it starts when the connection is warm.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	if _, err := st.Append(ctx, 2, recs[1:2]); !errors.Is(err, context.DeadlineExceeded) || len(down.seen()) < 3 {
		t.Errorf("against a relay that is down: %v after %d requests, want the deadline and at least 2 after the first", err, len(down.seen()))
	}
}
