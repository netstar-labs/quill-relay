package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A client that leaves while it sends a body (its connection closed or reset, or its
// HTTP/2 stream reset) did not send a malformed request: nobody reads the answer, so it
// is counted as client_gone and logged at Debug, as an append abandoned during its wait
// is, and is never a Warn with kind=malformed (W5-N3).
func TestABodyCutByTheClientLeavingIsClientGoneNotMalformed(t *testing.T) {
	const declared, sent = 1000, 100
	head := func(path string) string {
		return fmt.Sprintf("POST %s HTTP/1.1\r\nHost: relay\r\nTest-Principal: edge\r\nContent-Length: %d\r\n\r\n%s",
			path, declared, strings.Repeat("x", sent))
	}
	// dial makes an HTTP/1.1 connection to the test server, trusting its certificate.
	dial := func(t *testing.T, ts *httptest.Server) *tls.Conn {
		t.Helper()
		cfg := ts.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
		cfg.NextProtos = []string{"http/1.1"}
		c, err := tls.Dial("tcp", ts.Listener.Addr().String(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, tc := range []struct {
		what string
		cut  func(t *testing.T, s *Server, ts *httptest.Server, path string)
	}{
		{"HTTP/1.1, the connection closed", func(t *testing.T, s *Server, ts *httptest.Server, path string) {
			c := dial(t, ts)
			io.WriteString(c, head(path))
			waitFor(t, "the request to be inside the relay", func() bool { return s.slots.held() == 1 })
			c.Close() // a close_notify, then FIN: the body ends early
		}},
		{"HTTP/1.1, the connection reset", func(t *testing.T, s *Server, ts *httptest.Server, path string) {
			c := dial(t, ts)
			io.WriteString(c, head(path))
			waitFor(t, "the request to be inside the relay", func() bool { return s.slots.held() == 1 })
			c.NetConn().(*net.TCPConn).SetLinger(0)
			c.NetConn().Close() // RST
		}},
		{"HTTP/2, the stream reset", func(t *testing.T, s *Server, ts *httptest.Server, path string) {
			pr, pw := io.Pipe()
			defer pw.Close() // after the reset: the body never ends of itself
			ctx, cancel := context.WithCancel(context.Background())
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+path, pr)
			if err != nil {
				t.Fatal(err)
			}
			req.ContentLength = declared
			req.Header.Set("Test-Principal", "edge")
			done := make(chan error, 1)
			go func() {
				resp, err := ts.Client().Do(req)
				if err == nil {
					resp.Body.Close()
				}
				done <- err
			}()
			pw.Write([]byte(strings.Repeat("x", sent)))
			waitFor(t, "the request to be inside the relay", func() bool { return s.slots.held() == 1 })
			cancel() // RST_STREAM
			<-done
		}},
	} {
		t.Run(tc.what, func(t *testing.T) {
			logged := &keystest.Buffer{}
			cfg := testConfig(t)
			cfg.Logger = slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
			s := start(t, cfg)
			ts := serveHandler(t, s)
			tc.cut(t, s, ts, appendPath(testTopic))
			waitFor(t, "the cut request to be counted", func() bool {
				r := s.Stat().Refusals
				return r[wire.CodeMalformed]+r[refusedGone] > 0 && s.slots.held() == 0
			})
			if r := s.Stat().Refusals; r[refusedGone] != 1 || r[wire.CodeMalformed] != 0 {
				t.Errorf("refusals %v, want one client_gone and no malformed", r)
			}
			if lines := linesOf(logged, "kind=malformed"); len(lines) != 0 {
				t.Errorf("a cut body is logged as malformed:\n%s", logged.String())
			}
			if lines := linesOf(logged, "level=DEBUG", "request abandoned", "principal=edge"); len(lines) != 1 {
				t.Errorf("want one Debug line for the client that left:\n%s", logged.String())
			}
		})
	}
}
