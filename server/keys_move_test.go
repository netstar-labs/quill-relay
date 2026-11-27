package server

import (
	"net/http"
	"net/http/httptrace"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A connection that was made before the relay moved to its present key proved
// the key it was shown then. The relay tells it, on that connection, the key it
// shows now, because a client that kept only the old one could not connect again;
// a connection made after the move is told nothing, as the relay has no next key.
func TestAConnectionMadeBeforeTheMoveIsToldTheKeyTheRelayNowShows(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	path, _ := k.client("edge-07")
	h := k.http(certOf(t, path), false)
	// get makes one request and says whether it went over a connection already used.
	get := func(h *http.Client) (reused bool, status int, pin string) {
		t.Helper()
		req, err := http.NewRequest("GET", "https://"+k.addr+"/v1/topics", nil)
		if err != nil {
			t.Fatal(err)
		}
		req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
			GotConn: func(i httptrace.GotConnInfo) { reused = i.Reused },
		}))
		resp, err := h.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return reused, resp.StatusCode, resp.Header.Get(wire.NextPinHeader)
	}
	if _, status, pin := get(h); status != 200 || pin != "" {
		t.Fatalf("before the move: %d, Relay-Next-Pin %q, want 200 and none", status, pin)
	}
	next := keystest.NewRelay(t.TempDir())
	if err := k.auth.Rekey(next.KeyFile, ""); err != nil {
		t.Fatal(err)
	}
	reused, status, pin := get(h)
	if !reused {
		t.Fatal("the request after the move did not use the connection made before it")
	}
	if status != 200 || pin != next.Pin.String() {
		t.Fatalf("on the connection made before the move: %d, Relay-Next-Pin %q, want 200 and %q", status, pin, next.Pin.String())
	}
	fresh := &http.Transport{TLSClientConfig: next.ClientTLS(certOf(t, path))}
	t.Cleanup(fresh.CloseIdleConnections)
	if _, status, pin := get(&http.Client{Transport: fresh}); status != 200 || pin != "" {
		t.Fatalf("on a connection made after the move: %d, Relay-Next-Pin %q, want 200 and none", status, pin)
	}
}
