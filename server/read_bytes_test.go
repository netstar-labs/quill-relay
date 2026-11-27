package server

import (
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// collect is a ResponseWriter that keeps what is written.
type collect struct {
	h http.Header
	b []byte
}

func (d *collect) Header() http.Header         { return d.h }
func (d *collect) WriteHeader(int)             {}
func (d *collect) Write(b []byte) (int, error) { d.b = append(d.b, b...); return len(b), nil }

// A read stops before the record that would take its frames past read_bytes,
// except that the first record is always returned, whatever its size. It used
// to stop only after the frames reached read_bytes, so with records of about
// half of it the answer could be nearly twice as large, and 256 such answers
// held at once were 2.7 GiB where the user guide says 1 GiB.
func TestAReadStopsBeforeTheRecordThatWouldPassReadBytes(t *testing.T) {
	for _, c := range []struct {
		name      string
		readBytes int
		payload   int
		records   int
		maxBytes  int // 0: no bound but the first record's
	}{
		{"the second record would pass the limit", 1000, 600, 1, 1000},
		{"the first record is over the limit: taken whatever its size", 100, 600, 1, 0},
		{"all three fit", 1000, 100, 3, 1000},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.Limits = Limits{ReadBytes: c.readBytes}
			s := start(t, cfg)
			for i := range 3 {
				b := wire.AppendRequestHeader(nil, envelope.StreamID{1, 0xee}, uint64(i+1), 1)
				b = wire.AppendRequestRecord(b, 1700000000, make([]byte, c.payload))
				q, err := wire.DecodeAppendRequest(b)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.append(t.Context(), "w", noAddr, testTopic, &q); err != nil {
					t.Fatal(err)
				}
			}
			req := httptest.NewRequest("GET", fmt.Sprintf("/v1/topics/%s/records?from=1", testTopic), nil)
			req.Header.Set("Test-Principal", "p")
			req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
			d := &collect{h: http.Header{}}
			s.Handler().ServeHTTP(d, req)
			f, err := wire.DecodeFrames(d.b)
			if err != nil {
				t.Fatal(err)
			}
			if int(f.Count) != c.records {
				t.Fatalf("%d records, want %d (%d bytes)", f.Count, c.records, len(d.b))
			}
			if c.maxBytes > 0 && len(d.b) > c.maxBytes {
				t.Fatalf("an answer of %d bytes is over read_bytes %d", len(d.b), c.maxBytes)
			}
		})
	}
}

// scan stops before the record that would take the frames past maxBytes, by
// the estimate of the next frame: its payload and three varints. A record
// whose estimate brings the frames to exactly maxBytes is taken; with one byte
// less room it is left for the next read.
func TestScanTakesARecordWhoseEstimateFitsMaxBytesExactly(t *testing.T) {
	s := start(t, testConfig(t))
	for i := range 2 {
		b := wire.AppendRequestHeader(nil, envelope.StreamID{1, 0xee}, uint64(i+1), 1)
		b = wire.AppendRequestRecord(b, 1700000000, make([]byte, 100))
		q, err := wire.DecodeAppendRequest(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.append(t.Context(), "w", noAddr, testTopic, &q); err != nil {
			t.Fatal(err)
		}
	}
	log := s.topics[testTopic].log
	first, n, _, err := scan(log, 1, 1, 1<<20)
	if err != nil || n != 1 {
		t.Fatalf("the first record: %d records, %v", n, err)
	}
	// The second record's estimate, added to what the first took.
	second, err := log.Read(2, 1)
	if err != nil || len(second) != 1 {
		t.Fatalf("the second record: %v, %v", second, err)
	}
	exact := len(first) + len(second[0].Payload) + 3*binary.MaxVarintLen64
	for _, c := range []struct{ maxBytes, want int }{{exact, 2}, {exact + 1, 2}, {exact - 1, 1}} {
		if _, n, _, err := scan(log, 1, 10, c.maxBytes); err != nil || n != c.want {
			t.Errorf("scan with maxBytes %d (the second record's estimate brings it to %d): %d records, %v, want %d", c.maxBytes, exact, n, err, c.want)
		}
	}
}
