package server

import (
	"fmt"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The three sizes a read asks for are cut to the relay's, the bytes among them:
// request slots are sized for read_bytes, so an answer larger than it is memory
// the relay did not budget (limits.read_bytes). The records limit is ample
// here, so only the byte bound can cut the answer, and a client that asks for
// more bytes than the relay allows gets the relay's.
func TestAReadAskingForMoreBytesThanReadBytesIsCutToReadBytes(t *testing.T) {
	const readBytes = 600
	cfg := testConfig(t)
	cfg.Limits = Limits{ReadBytes: readBytes, ReadRecords: 1000}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	for i := range 40 {
		b := wire.AppendRequestHeader(nil, sid(1), uint64(i+1), 1)
		b = wire.AppendRequestRecord(b, 1700000000, make([]byte, 100))
		q, err := wire.DecodeAppendRequest(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.append(t.Context(), "edge", noAddr, testTopic, &q); err != nil {
			t.Fatal(err)
		}
	}
	for _, query := range []string{"max_bytes=100000000", "max_bytes=100000000&limit=1000", ""} {
		status, _, body := rawCall(t, ts, "GET", fmt.Sprintf("%s/records?from=1&%s", base, query), "reader", "", nil)
		if status != 200 {
			t.Fatalf("%q: status %d", query, status)
		}
		fs, err := wire.DecodeFrames(body)
		if err != nil {
			t.Fatal(err)
		}
		if fs.Count < 2 || fs.Count >= 40 {
			t.Fatalf("%q: %d records of 40 against read_bytes %d: the byte bound did not cut it", query, fs.Count, readBytes)
		}
		if len(body) > readBytes {
			t.Fatalf("%q: an answer of %d bytes is over read_bytes %d", query, len(body), readBytes)
		}
	}
}
