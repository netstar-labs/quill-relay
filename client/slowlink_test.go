package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// carrying wraps a relay so that an append takes perRecord for each record it
// carries, as a link of limited speed does. It stops when the client gives up,
// and then the relay never sees the request.
func carrying(next http.Handler, perRecord time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if req, err := wire.DecodeAppendRequest(body); err == nil {
			select {
			case <-time.After(time.Duration(req.Count) * perRecord):
			case <-r.Context().Done():
				return
			}
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

func streamRecords(first uint64, n int) []StreamRecord {
	recs := make([]StreamRecord, n)
	for i := range recs {
		recs[i] = StreamRecord{SourceAt: int64(first) + int64(i), Payload: payloadFor(first + uint64(i))}
	}
	return recs
}

// A link too slow to carry a full batch in RequestTimeout never answers it, and
// only a 413 used to make the batch smaller. A timeout of the request itself,
// with the caller's context live, now halves it, at once and through OnRetry,
// and the smaller size is kept for the next call.
func TestStreamAppendShrinksTheBatchWhenARequestTimesOut(t *testing.T) {
	s := &script{answer: ok}
	// 64 records take 3.2 s, 32 take 1.6 s: both over the timeout. 16 take 800 ms. The timeout
	// sits in the middle, 400 ms from each side, so that a machine that stalls for less than that
	// neither makes a batch that fits time out nor lets one that does not fit be answered (and
	// stored) just as the client gives up on it.
	c := dial(t, serveTLS(t, carrying(s, 50*time.Millisecond)), func(o *Options) { o.RequestTimeout = 1200 * time.Millisecond })
	st := c.Stream(testTopic, envelope.StreamID{7})
	var retries []time.Duration
	st.OnRetry = func(err error, wait time.Duration) {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("OnRetry(%v, %v)", err, wait)
		}
		retries = append(retries, wait)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // the test takes about 7.5 s
	defer cancel()
	ack, err := st.Append(ctx, 1, streamRecords(1, 64))
	if err != nil || ack.Accepted != 64 || ack.HWM != 64 {
		t.Fatalf("Append = %+v, %v", ack, err)
	}
	if len(retries) != 2 || retries[0] != 0 || retries[1] != 0 {
		t.Fatalf("OnRetry was called with waits %v, want two of 0: the batch is halved and sent again at once", retries)
	}
	for _, r := range s.seen() {
		if r.count > 16 {
			t.Fatalf("a request of %d records got through a link that carries 16 in the timeout: %+v", r.count, s.seen())
		}
	}
	// The size is kept: the next call needs no timeout to find it.
	if _, err := st.Append(ctx, 65, streamRecords(65, 32)); err != nil || len(retries) != 2 {
		t.Fatalf("the next Append: %v after %d retries in all", err, len(retries))
	}
}

// A request that timed out may have been stored. Its first half, sent again, is
// acknowledged as duplicates, and then so is its second: each record is stored once.
func TestStreamAppendAfterATimeoutOfAStoredRequestStoresEachRecordOnce(t *testing.T) {
	var stalled atomic.Bool
	r := startRelay(t, func(real http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if !stalled.Swap(true) {
				// The first request: the relay stores it, and the answer comes after the client has gone.
				real.ServeHTTP(&discard{h: http.Header{}}, req)
				<-req.Context().Done()
				return
			}
			real.ServeHTTP(w, req)
		})
	})
	c := dial(t, r.ts, func(o *Options) { o.RequestTimeout = 300 * time.Millisecond })
	id := envelope.StreamID{8}
	st := c.Stream(testTopic, id)
	retries := 0
	st.OnRetry = func(error, time.Duration) { retries++ }
	ack, err := st.Append(context.Background(), 1, streamRecords(1, 8))
	if err != nil || ack.Accepted != 0 || ack.Duplicates != 8 || ack.HWM != 8 || retries != 1 {
		t.Fatalf("Append = %+v, %v after %d retries: want 8 duplicates, the stored request's", ack, err, retries)
	}
	wantOnce(t, r.root, id, 8)
}

// A spell of slowness is not for ever: the size a timeout set doubles after a run
// of requests at it, so that the batch does not stay at what the worst moment allowed.
func TestStreamAppendGrowsTheBatchBackAfterACalmRun(t *testing.T) {
	var stalled atomic.Bool
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !stalled.Swap(true) {
			<-req.Context().Done() // the first request is never answered
			return
		}
		s.ServeHTTP(w, req)
	})), func(o *Options) { o.RequestTimeout = 300 * time.Millisecond })
	st := c.Stream(testTopic, envelope.StreamID{9})
	var sizes []int
	for call := range 6 {
		first := uint64(call*64 + 1)
		if _, err := st.Append(context.Background(), first, streamRecords(first, 64)); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range s.seen() {
		sizes = append(sizes, r.count)
	}
	// 64 timed out and left 32; eight requests of 32 (four calls) double it back to 64.
	if want := "[32 32 32 32 32 32 32 32 64 64]"; fmt.Sprint(sizes) != want {
		t.Fatalf("request sizes %v, want %s", sizes, want)
	}
}

func TestSlowLimit(t *testing.T) {
	const maxBatch = 1 << 20
	var l slowLimit
	if got := l.apply(0); got != 0 {
		t.Fatalf("no limit: %d", got)
	}
	l.timedOut(8)
	if l.apply(0) != 4 || l.apply(10) != 4 || l.apply(3) != 3 {
		t.Fatalf("apply with a slow limit of 4: %d %d %d", l.apply(0), l.apply(10), l.apply(3))
	}
	// A short batch, or one under the limit, says nothing about what the link carries at it.
	for range 100 {
		l.answered(1, maxBatch)
		l.answered(3, maxBatch)
	}
	if l.records != 4 || l.calm != 0 {
		t.Fatalf("short batches moved the limit: %+v", l)
	}
	for range calmRuns - 1 {
		l.answered(4, maxBatch)
	}
	if l.records != 4 {
		t.Fatalf("the limit moved before %d requests at it: %+v", calmRuns, l)
	}
	l.answered(4, maxBatch)
	if l.records != 8 || l.calm != 0 {
		t.Fatalf("after a calm run: %+v, want 8", l)
	}
	l.timedOut(8) // slow again, at once: the run starts over
	l.answered(4, maxBatch)
	l.timedOut(4)
	if l.records != 2 || l.calm != 0 {
		t.Fatalf("a timeout did not reset the run: %+v", l)
	}
	// Past what a batch can hold the limit is gone, so that it cannot overflow or bind for ever.
	l = slowLimit{records: maxBatch/recordOverhead - 1}
	for range calmRuns {
		l.answered(l.records, maxBatch)
	}
	if l.records != 0 {
		t.Fatalf("a limit beyond any batch is kept: %+v", l)
	}
}

// A relay that is merely slow, every request taking most of the timeout, is not
// made worse: nothing timed out, so nothing is halved and nothing is retried.
func TestStreamAppendAgainstASlowRelayIsUnchanged(t *testing.T) {
	const timeout = 500 * time.Millisecond
	s := &script{answer: ok}
	slow := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case <-time.After(timeout * 6 / 10):
		case <-req.Context().Done():
			return
		}
		s.ServeHTTP(w, req)
	})
	c := dial(t, serveTLS(t, slow), func(o *Options) {
		o.RequestTimeout = timeout
		o.MaxBatchBytes = 10 * (len(payloadFor(10)) + recordOverhead)
	})
	st := c.Stream(testTopic, envelope.StreamID{10})
	retries := 0
	st.OnRetry = func(error, time.Duration) { retries++ }
	if _, err := st.Append(context.Background(), 1, streamRecords(1, 40)); err != nil {
		t.Fatal(err)
	}
	var sizes []int
	for _, r := range s.seen() {
		sizes = append(sizes, r.count)
	}
	if retries != 0 || fmt.Sprint(sizes) != "[10 10 10 10]" {
		t.Fatalf("%d retries, request sizes %v", retries, sizes)
	}
}

// The Producer has the same trouble and the same remedy: its batches halve when
// a request times out, and are sent again without waiting for the next flush.
func TestProducerShrinksTheBatchWhenARequestTimesOut(t *testing.T) {
	s := &script{answer: ok}
	// 16 records take 800 ms and 32 take 1.6 s: the timeout is 400 ms from each, as in
	// TestStreamAppendShrinksTheBatchWhenARequestTimesOut.
	c := dial(t, serveTLS(t, carrying(s, 50*time.Millisecond)), func(o *Options) {
		o.RequestTimeout = 1200 * time.Millisecond
		o.FlushInterval = time.Hour
	})
	p := c.Topic(testTopic)
	payloads := make([][]byte, 64)
	for i := range payloads {
		payloads[i] = payloadFor(uint64(i + 1))
	}
	if _, err := p.AppendBatch(payloads); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // the test takes about 6 s
	defer cancel()
	if err := p.Sync(ctx, 64); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	for _, r := range s.seen() {
		if r.count > 16 {
			t.Fatalf("a request of %d records got through a link that carries 16 in the timeout: %+v", r.count, s.seen())
		}
	}
}

// refusingOver408 answers 408 request_timeout, as a relay whose read_timeout fired
// on the upload does, to a request of more than k records, and acknowledges the rest.
func refusingOver408(k int) *script {
	return &script{answer: func(_ int, req *wire.AppendRequest) (int, map[string]string) {
		if req.Count > k {
			return http.StatusRequestTimeout, nil
		}
		return http.StatusOK, nil
	}}
}

// A link too slow to carry a batch within the relay's read_timeout gets a 408 from
// the relay, not a timeout of its own, and a 408 at the same size fails the same way
// for ever (W5-N1). It halves the batch as the client's own timeout does, at once.
func TestStreamAppendShrinksTheBatchOnARelayRequestTimeout(t *testing.T) {
	s := refusingOver408(8)
	c := dial(t, serveTLS(t, s), nil)
	st := c.Stream(testTopic, envelope.StreamID{13})
	var waits []time.Duration
	st.OnRetry = func(err error, wait time.Duration) {
		var se *StatusError
		if !errors.As(err, &se) || se.Status != http.StatusRequestTimeout {
			t.Errorf("OnRetry(%v, %v), want the 408", err, wait)
		}
		waits = append(waits, wait)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ack, err := st.Append(ctx, 1, streamRecords(1, 64))
	if err != nil || ack.Accepted != 64 || ack.HWM != 64 {
		t.Fatalf("Append = %+v, %v; want all 64 acknowledged (%d requests)", ack, err, len(s.seen()))
	}
	var sizes []int
	for _, r := range s.seen() {
		sizes = append(sizes, r.count)
	}
	if want := "[64 32 16 8 8 8 8 8 8 8 8]"; fmt.Sprint(sizes) != want {
		t.Fatalf("request sizes %v, want %s", sizes, want)
	}
	if fmt.Sprint(waits) != "[0s 0s 0s]" {
		t.Fatalf("OnRetry waits %v, want three of 0: the batch is halved and sent again at once", waits)
	}
}

// The Producer halves on a 408 too, and delivers everything.
func TestProducerShrinksTheBatchOnARelayRequestTimeout(t *testing.T) {
	s := refusingOver408(8)
	c := dial(t, serveTLS(t, s), func(o *Options) { o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	payloads := make([][]byte, 64)
	for i := range payloads {
		payloads[i] = payloadFor(uint64(i + 1))
	}
	if _, err := p.AppendBatch(payloads); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := p.Sync(ctx, 64); err != nil || p.Acked() != 64 {
		t.Fatalf("Sync = %v with %d acknowledged; want all 64 (%d requests)", err, p.Acked(), len(s.seen()))
	}
	var sizes []int
	for _, r := range s.seen() {
		sizes = append(sizes, r.count)
	}
	if want := "[64 32 16 8 8 8 8 8 8 8 8]"; fmt.Sprint(sizes) != want {
		t.Fatalf("request sizes %v, want %s", sizes, want)
	}
}
