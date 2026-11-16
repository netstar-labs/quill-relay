package client

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// 408 is the relay's read timeout firing on a slow upload: it passes, so it is
// not a permanent refusal (it was, as every 4xx but 429 is), and a Producer sends
// the request again instead of stopping for good with all it holds undelivered.
func TestA408IsNotPermanentAndTheProducerSendsAgain(t *testing.T) {
	if (&StatusError{Status: http.StatusRequestTimeout}).Permanent() {
		t.Fatal("a 408 is permanent")
	}
	for _, status := range []int{400, 401, 403, 404, 409, 413} {
		if !(&StatusError{Status: status}).Permanent() {
			t.Errorf("a %d is not permanent", status)
		}
	}
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n <= 2 {
			return http.StatusRequestTimeout, nil
		}
		return http.StatusOK, nil
	}}
	c := dial(t, serveTLS(t, s), nil)
	p := c.Topic(testTopic)
	seq, err := p.Append([]byte("one"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Sync(context.Background(), seq); err != nil {
		t.Fatalf("Sync after two 408s: %v", err)
	}
	var se *StatusError
	if err := c.Close(); err != nil || errors.As(err, &se) {
		t.Fatalf("Close = %v", err)
	}
	if n := len(s.seen()); n != 3 {
		t.Errorf("%d requests, want the two refused and the one taken", n)
	}
}
