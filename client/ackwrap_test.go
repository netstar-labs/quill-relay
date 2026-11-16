package client

import (
	"context"
	"math"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// An ack whose counts add up to the request's only by wrapping around 2^64 covers
// nothing, on the Producer's path and on the Stream's. Both send again.
func TestAnAckWhoseCountsWrapIsNotAnAcknowledgement(t *testing.T) {
	const n = 3
	for name, bad := range map[string]wire.Ack{
		"accepted wraps":  {Accepted: math.MaxUint64, Duplicates: n + 1, FirstCentral: 1, LastCentral: math.MaxUint64, HWM: n},
		"duplicates wrap": {Accepted: 0, Duplicates: math.MaxUint64, HWM: n},
		"both are huge":   {Accepted: 1 << 63, Duplicates: 1<<63 + n, FirstCentral: 1, LastCentral: 1 << 63, HWM: n},
	} {
		serve := func() (*script, *atomic.Int32, http.Handler) {
			s := &script{answer: ok}
			var calls atomic.Int32
			return s, &calls, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) <= 2 {
					b, err := wire.AppendAck(nil, &bad)
					if err != nil {
						t.Errorf("%s: %v", name, err)
						return
					}
					w.Write(b)
					return
				}
				s.ServeHTTP(w, r)
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		s, calls, h := serve()
		c := dial(t, serveTLS(t, h), func(o *Options) { o.FlushInterval = time.Hour })
		p := c.Topic(testTopic)
		p.AppendBatch([][]byte{{1}, {2}, {3}})
		if err := p.Sync(ctx, n); err != nil {
			t.Fatalf("%s: Producer: %v", name, err)
		}
		if seen := s.seen(); calls.Load() != 3 || len(seen) != 1 {
			t.Errorf("%s: Producer: %d requests, and the relay finally saw %+v", name, calls.Load(), seen)
		}

		s, calls, h = serve()
		c = dial(t, serveTLS(t, h), nil)
		ack, err := c.Stream(testTopic, envelope.StreamID{14}).Append(ctx, 1, streamRecords(1, n))
		if err != nil || ack.Accepted != n || calls.Load() != 3 || len(s.seen()) != 1 {
			t.Errorf("%s: Stream: %+v, %v after %d requests", name, ack, err, calls.Load())
		}
		cancel()
	}
}
