package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
)

// stallingFirst wraps a relay so that its first n requests are never answered:
// each waits for the client to give up, as a link that carries nothing does.
func stallingFirst(n int, next http.Handler) http.Handler {
	var seen atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen.Add(1) <= int64(n) {
			<-r.Context().Done()
			return
		}
		next.ServeHTTP(w, r)
	})
}

func answeredSizes(s *script) []int {
	var sizes []int
	for _, r := range s.seen() {
		sizes = append(sizes, r.count)
	}
	return sizes
}

// The Producer's own wiring of the slow limit, apart from Stream's: a spell of
// slowness is not for ever, so the size a timeout set doubles after a run of
// requests at it. Each round is synced before the next, so the batches are the
// same on every run.
func TestProducerGrowsTheBatchBackAfterACalmRun(t *testing.T) {
	const records, payload = 64, 10
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, stallingFirst(1, s)), func(o *Options) {
		o.RequestTimeout = 300 * time.Millisecond
		o.FlushInterval = time.Hour
		o.MaxBatchBytes = records * (payload + recordOverhead) // a full round is one batch
	})
	p := c.Topic(testTopic)
	payloads := make([][]byte, records)
	for i := range payloads {
		payloads[i] = make([]byte, payload)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for round := range 6 {
		if _, err := p.AppendBatch(payloads); err != nil {
			t.Fatal(err)
		}
		if err := p.Sync(ctx, uint64((round+1)*records)); err != nil {
			t.Fatalf("round %d: Sync: %v", round, err)
		}
	}
	// 64 timed out and left 32; eight requests of 32 (the first round has two,
	// the next three four) double it back to 64.
	if want := "[32 32 32 32 32 32 32 32 64 64]"; fmt.Sprint(answeredSizes(s)) != want {
		t.Fatalf("request sizes %v, want %s", answeredSizes(s), want)
	}
}

// A request of one record that times out cannot be made smaller, and says
// nothing new of what the link carries: the limit stays at one record. Taking it
// for a timeout to halve would set the limit to none, and the next request would
// be the full batch again, on a link that has just carried nothing.
func TestAProducerTimeoutOfOneRecordDoesNotLiftTheLimit(t *testing.T) {
	s := &script{answer: ok}
	// The requests of 8, 4, 2 and 1 records time out; then the link carries what it is given.
	c := dial(t, serveTLS(t, stallingFirst(4, s)), func(o *Options) {
		o.RequestTimeout = 200 * time.Millisecond
		o.FlushInterval = time.Hour
	})
	p := c.Topic(testTopic)
	payloads := make([][]byte, 8)
	for i := range payloads {
		payloads[i] = payloadFor(uint64(i + 1))
	}
	if _, err := p.AppendBatch(payloads); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := p.Sync(ctx, 8); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if want := "[1 1 1 1 1 1 1 1]"; fmt.Sprint(answeredSizes(s)) != want {
		t.Fatalf("request sizes %v after four timeouts down to one record, want %s", answeredSizes(s), want)
	}
}

// The caller's own deadline ending a request is not a slow link: the batch is
// not halved, the smaller size is not kept for the next call, and OnRetry is not
// called for a retry that does not happen.
func TestStreamAppendCallersDeadlineDoesNotShrinkTheBatch(t *testing.T) {
	var seen atomic.Int64
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen.Add(1) == 2 {
			<-r.Context().Done() // the second request is never answered
			return
		}
		s.ServeHTTP(w, r)
	})), func(o *Options) { o.RequestTimeout = time.Minute })
	st := c.Stream(testTopic, envelope.StreamID{11})
	retries := 0
	st.OnRetry = func(error, time.Duration) { retries++ }
	// The first call makes the connection, so that the deadline below ends a request
	// that was connected and not a dial.
	if _, err := st.Append(context.Background(), 1, streamRecords(1, 1)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := st.Append(ctx, 2, streamRecords(2, 8))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Append = %v, want the caller's deadline", err)
	}
	if retries != 0 || st.slow.records != 0 {
		t.Fatalf("the caller's deadline was taken for a slow link: %d retries, slow limit %+v", retries, st.slow)
	}
}
