package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A refusal no retry can change (a record over the relay's body limit is one) stops
// that Producer, and Topic must not hand it out again: the next Append would fail for
// ever. It makes a new Producer, a new stream, and the old one stays as it was: unusable,
// with the error that stopped it, which Client.Close still reports.
func TestTopicReplacesAProducerThatStoppedWithAPermanentError(t *testing.T) {
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n == 1 {
			return http.StatusRequestEntityTooLarge, nil
		}
		return http.StatusOK, nil
	}}
	c := dial(t, serveTLS(t, s), nil)
	old := c.Topic(testTopic)
	if _, err := old.Append([]byte("refused")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the first producer to stop", func() bool { return old.Flush() != nil })

	p := c.Topic(testTopic)
	if p == old || p.StreamID() == old.StreamID() {
		t.Fatal("Topic returned the Producer that stopped with a permanent error")
	}
	if c.Topic(testTopic) != p {
		t.Fatal("a second Topic call made a third Producer")
	}
	if seq, err := p.Append([]byte("valid")); err != nil || seq != 1 {
		t.Fatalf("Append on the new Producer = %d, %v", seq, err)
	}
	if err := p.Sync(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	var se *StatusError
	if _, err := old.Append([]byte("x")); !errors.As(err, &se) || se.Status != http.StatusRequestEntityTooLarge {
		t.Fatalf("Append on the old Producer = %v", err)
	}
	if err := old.Close(); !errors.As(err, &se) || se.Status != http.StatusRequestEntityTooLarge {
		t.Fatalf("Close of the old Producer = %v", err)
	}
	// Close reports the old Producer's error once, with its topic; the new one closed cleanly.
	err := c.Close()
	if !errors.As(err, &se) || se.Status != http.StatusRequestEntityTooLarge || !strings.Contains(err.Error(), "topic "+testTopic) {
		t.Fatalf("Client.Close = %v", err)
	}
}
