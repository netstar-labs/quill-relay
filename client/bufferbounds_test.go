package client

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// MaxBufferBytes is a bound that is reached, not one kept short of: a record
// that makes the buffer exactly full is accepted, and the next one, with the
// relay failing, is refused.
func TestRecordsExactlyFillingTheBufferAreAccepted(t *testing.T) {
	s := &script{answer: func(int, *wire.AppendRequest) (int, map[string]string) { return http.StatusServiceUnavailable, nil }}
	c := dial(t, serveTLS(t, s), func(o *Options) { o.MaxBufferBytes = 2 * (4 + recordOverhead) })
	p := c.Topic(testTopic)
	if seq, err := p.Append([]byte("abcd")); err != nil || seq != 1 {
		t.Fatalf("first Append = %d, %v", seq, err)
	}
	// Only a relay known to be failing is refused for want of room: until then Append waits.
	waitFor(t, "the producer to be failing", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.failing })
	if seq, err := p.Append([]byte("efgh")); err != nil || seq != 2 {
		t.Fatalf("the Append that fills the buffer exactly = %d, %v", seq, err)
	}
	if _, err := p.Append([]byte("i")); !errors.Is(err, ErrBackpressure) {
		t.Fatalf("an Append into the full buffer: %v", err)
	}
}

// A buffer that has reached FlushBytes exactly is sent at once, not at the next
// FlushInterval.
func TestTheBufferReachingFlushBytesIsSentAtOnce(t *testing.T) {
	s := &script{answer: ok}
	c := dial(t, serveTLS(t, s), func(o *Options) {
		o.FlushInterval = time.Hour
		o.FlushBytes = 4 + recordOverhead
	})
	if _, err := c.Topic(testTopic).Append([]byte("abcd")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a request at exactly FlushBytes", func() bool { return len(s.seen()) == 1 })
}
