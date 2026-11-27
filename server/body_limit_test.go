package server

import (
	"bytes"
	"crypto/tls"
	"net/http/httptest"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The body bound is exact when the body has no declared length: a body of
// body_bytes is read and answered, and one byte more is 413, not a request the
// decoder is handed to refuse as malformed.
func TestABodyWithNoDeclaredLengthIsLimitedToBodyBytesExactly(t *testing.T) {
	const limit = 1024
	cfg := testConfig(t)
	cfg.Limits = Limits{BodyBytes: limit}
	s := start(t, cfg)
	h := s.Handler()
	// An append request of exactly total bytes: one record, with a payload as long as that takes.
	sized := func(id envelope.StreamID, total int) []byte {
		for n := range total {
			b := wire.AppendRequestRecord(wire.AppendRequestHeader(nil, id, 1, 1), 0, make([]byte, n))
			if len(b) == total {
				return b
			}
		}
		t.Fatalf("no append request of %d bytes", total)
		return nil
	}
	call := func(body []byte) int {
		req := httptest.NewRequest("POST", appendPath(testTopic), bytes.NewReader(body))
		req.Header.Set("Test-Principal", "edge")
		req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
		req.ContentLength = -1
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := call(sized(sid(1), limit)); got != 200 {
		t.Errorf("a body of %d bytes, the limit, with no Content-Length: %d, want 200", limit, got)
	}
	if got := call(sized(sid(2), limit+1)); got != 413 {
		t.Errorf("a body of %d bytes, one over the limit, with no Content-Length: %d, want 413", limit+1, got)
	}
}
