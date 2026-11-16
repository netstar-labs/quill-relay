package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Close after the relay refused for good still says how many records were left
// unacknowledged, and the refusal is still the error that stopped the Producer.
func TestCloseAfterAPermanentErrorSaysWhatItLeft(t *testing.T) {
	s := &script{answer: func(n int, _ *wire.AppendRequest) (int, map[string]string) {
		if n == 1 {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, nil
	}}
	c := dial(t, serveTLS(t, s), func(o *Options) { o.FlushInterval = time.Hour })
	p := c.Topic(testTopic)
	first, _ := p.Append([]byte("a"))
	if err := p.Sync(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		p.Append([]byte("b"))
	}
	p.Flush()
	waitFor(t, "the permanent error", func() bool { return p.Flush() != nil })

	err := p.Close()
	var se *StatusError
	if !errors.Is(err, ErrUndelivered) || !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Fatalf("Close = %v, want both ErrUndelivered and the 403", err)
	}
	if want := fmt.Sprintf("10 records of stream %x, from sequence 2", p.StreamID()); !strings.Contains(err.Error(), want) {
		t.Fatalf("Close = %q, want it to contain %q", err, want)
	}
}
