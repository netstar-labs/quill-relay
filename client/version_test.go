package client

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay that answers with a version of the ack or of the record frames this client
// does not know is still retried (the status alone decides, decision 50), but when the
// caller's context ends, the error it gets says why nothing was acknowledged.
func TestAnAnswerOfAnUnknownVersionIsNamedWhenTheContextEnds(t *testing.T) {
	var asked atomic.Int64
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.Write([]byte{2, 0, 0, 0, 0, 0, 0})
	}))
	c := dial(t, ts, nil)
	named := func(t *testing.T, what string, err error) {
		t.Helper()
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, wire.ErrVersion) {
			t.Fatalf("%s = %v, want the context's error and wire.ErrVersion", what, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := c.Stream(testTopic, [16]byte{1}).Append(ctx, 1, streamRecords(1, 1))
	t.Log("Append:", err)
	named(t, "Stream.Append", err)
	if asked.Load() < 2 {
		t.Fatalf("%d requests: an unknown version is retried, not given up on", asked.Load())
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel2()
	_, err = c.Reader(testTopic).ReadWait(ctx2, 1, 0)
	t.Log("ReadWait:", err)
	named(t, "ReadWait", err)

	p := c.Topic(testTopic)
	seq, err := p.Append([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	ctx3, cancel3 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel3()
	se := p.Sync(ctx3, seq)
	t.Log("Sync:", se)
	named(t, "Sync", se)
	err = p.Close()
	t.Log("Close:", err)
	if !errors.Is(err, ErrUndelivered) || !errors.Is(err, wire.ErrVersion) {
		t.Fatalf("Close = %v, want ErrUndelivered and wire.ErrVersion", err)
	}
}
