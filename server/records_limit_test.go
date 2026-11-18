package server

import (
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A request holds its topic's lock for as long as it takes to validate and
// store its records, so the default for the most records in a request bounds
// how long one principal can keep the topic from the others. The test pins the
// number and that a request at it is stored and one record over is refused; it
// is not a timing test.
func TestTheDefaultRecordLimitBoundsWhatOneRequestHoldsOfATopic(t *testing.T) {
	var l Limits
	if err := l.withDefaults(); err != nil {
		t.Fatal(err)
	}
	if l.Records != 1<<16 {
		t.Errorf("the default records per request is %d, want %d", l.Records, 1<<16)
	}

	ts := serveHandler(t, start(t, testConfig(t)))
	// An empty record is 2 bytes on the wire, so the largest body here is far
	// under the body limit and only the record count can refuse it.
	body := func(first uint64, n int) []byte {
		return append(wire.AppendRequestHeader(nil, sid(1), first, n), make([]byte, 2*n)...)
	}
	n := 1 << 16
	if a := post(t, ts, "edge", body(1, n)); a.status != 200 {
		t.Fatalf("exactly the limit: got %d %q, want 200", a.status, a.err.Message)
	}
	a := post(t, ts, "edge", body(uint64(n)+1, n+1))
	if a.status != 413 || a.err.Code != wire.CodeTooLarge {
		t.Fatalf("one over the limit: got %d %q, want 413 %q", a.status, a.err.Code, wire.CodeTooLarge)
	}
}
