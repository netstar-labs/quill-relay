package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// parkedIn reports whether a goroutine is blocked in a channel operation or a
// select inside the function named fn. It is how a test knows that a caller is
// waiting, which the test then ends by letting the relay answer, instead of
// guessing with a sleep.
func parkedIn(fn string) bool {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		head, rest, _ := strings.Cut(g, "\n")
		if (strings.Contains(head, "[select") || strings.Contains(head, "[chan receive")) && strings.Contains(rest, fn+"(") {
			return true
		}
	}
	return false
}

// refusedForGood is a relay whose first answer is held until release is closed
// and is then a 403, which no retry can change. Everything the test sets up to
// wait on the answer happens before it.
func refusedForGood(t *testing.T) (s *script, release func()) {
	t.Helper()
	held := make(chan struct{})
	var once sync.Once
	release = func() { once.Do(func() { close(held) }) }
	t.Cleanup(release)
	s = &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) {
		<-held
		return http.StatusForbidden, nil
	}}
	return s, release
}

func waitForPark(t *testing.T, what, fn string) {
	t.Helper()
	waitFor(t, what, func() bool { return parkedIn(fn) })
}

func result[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("%s never returned after the relay refused for good: it waits for a signal that does not come", what)
		panic("unreachable")
	}
}

// A Sync that is waiting when the relay refuses for good returns the refusal's
// *StatusError, which does not match ErrClosed (G10): the sender's stopping
// wakes it, and what it finds is the refusal, not a Producer that was closed.
func TestASyncWaitingWhenTheRelayRefusesForGoodReturnsTheRefusal(t *testing.T) {
	s, release := refusedForGood(t)
	c := dial(t, serveTLS(t, s), nil)
	p := c.Topic(testTopic)
	seq, err := p.Append([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- p.Sync(context.Background(), seq) }()
	waitForPark(t, "Sync to wait for the answer", "(*Producer).Sync")
	release()
	err = result(t, "Sync", done)
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusForbidden || errors.Is(err, ErrClosed) {
		t.Fatalf("Sync = %v: want the 403 refusal, not an error that matches ErrClosed", err)
	}
}

// An Append that is waiting for room when the relay refuses for good returns the
// refusal at once. Nothing but the refusal wakes it: the Producer was not closed.
func TestAnAppendWaitingForRoomWhenTheRelayRefusesForGoodReturnsTheRefusal(t *testing.T) {
	s, release := refusedForGood(t)
	c := dial(t, serveTLS(t, s), func(o *Options) { o.MaxBufferBytes = 100 })
	p := c.Topic(testTopic)
	// 44 bytes and 16 of overhead fill 60 of the 100: a second one does not fit
	// until the first is acknowledged.
	if _, err := p.Append(make([]byte, 44)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := p.Append(make([]byte, 44))
		done <- err
	}()
	waitForPark(t, "the second Append to wait for room", "(*Producer).AppendBatch")
	release()
	err := result(t, "Append", done)
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusForbidden || errors.Is(err, ErrClosed) {
		t.Fatalf("Append = %v: want the 403 refusal", err)
	}
}

// Append copies the payload (the Producer sends it later, from its own buffer): a
// caller that reuses its slice after Append returns changes nothing that was
// buffered. FlushInterval is an hour, so nothing is sent before the overwrite.
func TestAppendKeepsNothingOfTheCallersBuffer(t *testing.T) {
	r := startRelay(t, nil)
	c := dial(t, r.ts, func(o *Options) { o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	overwrite := func(b []byte) {
		for i := range b {
			b[i] = 'X'
		}
	}
	buf := payloadFor(1)
	if seq, err := p.Append(buf); err != nil || seq != 1 {
		t.Fatalf("Append = %d, %v", seq, err)
	}
	overwrite(buf)
	batch := [][]byte{payloadFor(2), payloadFor(3)}
	if first, err := p.AppendBatch(batch); err != nil || first != 2 {
		t.Fatalf("AppendBatch = %d, %v", first, err)
	}
	for _, b := range batch {
		overwrite(b)
	}
	if err := p.Sync(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	wantOnce(t, r.root, p.StreamID(), 3)
}

// The documented Close of a Producer made with an invalid topic name returns the
// error Append does, which wraps ErrConfig; it has nothing to be undelivered, and
// a Sync of it is ErrNotAppended. The Producer was never registered, so the Client
// has nothing to report.
func TestCloseOfAProducerWithAnInvalidTopicNameReturnsErrConfig(t *testing.T) {
	c := dial(t, serveTLS(t, &script{answer: ok}), nil)
	p := c.Topic("Bad Name")
	if _, err := p.Append([]byte("x")); !errors.Is(err, ErrConfig) {
		t.Fatalf("Append = %v", err)
	}
	err := p.Close()
	if !errors.Is(err, ErrConfig) || errors.Is(err, ErrUndelivered) || !strings.Contains(err.Error(), "Bad Name") {
		t.Fatalf("Close = %v: want the error that wraps ErrConfig and names the topic", err)
	}
	if err := p.Close(); !errors.Is(err, ErrConfig) {
		t.Fatalf("a second Close = %v", err)
	}
	if err := p.Sync(context.Background(), 1); !errors.Is(err, ErrNotAppended) {
		t.Fatalf("Sync = %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Client.Close = %v: the Producer with the bad name is not one of its own", err)
	}
}

// Client.Close reports the error of each Producer that Topic replaced after the
// relay refused it for good, but only 16 of them: it keeps a count of the others,
// so that a long-lived client of a relay that refuses everything does not grow
// without bound.
func TestClientCloseKeepsSixteenRetiredErrorsAndCountsTheRest(t *testing.T) {
	s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) { return http.StatusForbidden, nil }}
	c := dial(t, serveTLS(t, s), nil)
	const stopped = 20
	for i := range stopped {
		p := c.Topic(testTopic)
		if _, err := p.Append([]byte("x")); err != nil {
			t.Fatalf("producer %d: Append = %v", i, err)
		}
		waitFor(t, fmt.Sprintf("producer %d to be refused", i), func() bool { return p.Flush() != nil })
	}
	// This call replaces the twentieth, which makes the twenty-first Producer; it
	// sends nothing, so it closes cleanly.
	c.Topic(testTopic)
	err := c.Close()
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("Client.Close = %v: want a joined error", err)
	}
	errs := joined.Unwrap()
	if len(errs) != 17 {
		t.Fatalf("Client.Close joined %d errors, want 16 retired Producers and the count of the rest:\n%v", len(errs), err)
	}
	for i, e := range errs[:16] {
		var se *StatusError
		if !strings.HasPrefix(e.Error(), "topic "+testTopic+": ") || !errors.As(e, &se) || se.Status != http.StatusForbidden {
			t.Errorf("error %d = %v: want the 403 of a retired Producer with its topic", i, e)
		}
	}
	if got, want := errs[16].Error(), fmt.Sprintf("%d more producers had stopped with an error no retry can change", stopped-16); got != want {
		t.Errorf("the last error = %q, want %q", got, want)
	}
}
