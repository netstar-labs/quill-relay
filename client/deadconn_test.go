package client

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// W5-N4: an HTTP/2 connection that goes silently dead (a NAT that lost its mapping; a path whose TCP
// retransmission timer has backed off to minutes) is closed by a health check, a ping after a silence, and
// the next request goes on a new connection. Without one, a request that times out there only resets its
// stream, and the transport sends the next ones on the same connection until the resets it has not seen
// answered fill the connection's stream limit (hundreds), so a client can stay off the relay for as long as
// the outage's TCP backoff lasts.
func TestADeadConnectionIsClosedByAPingAndTheNextRequestGoesOnANewOne(t *testing.T) {
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Write([]byte("{}"))
	}))
	bh := newBlackhole(t, strings.TrimPrefix(ts.URL, "https://"))
	c := dial(t, ts, func(o *Options) {
		o.Endpoint = "https://" + bh.addr()
		o.pingAfter, o.pingWait = 300*time.Millisecond, 300*time.Millisecond
	})
	get := func(within time.Duration) (int, error) {
		ctx, cancel := context.WithTimeout(context.Background(), within)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "GET", c.base+"/", nil)
		if err != nil {
			return 0, err
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		_, err = io.Copy(io.Discard, resp.Body)
		return resp.ProtoMajor, err
	}
	if proto, err := get(5 * time.Second); err != nil || proto != 2 {
		t.Fatalf("the first request: HTTP/%d, %v; the test needs HTTP/2", proto, err)
	}
	bh.kill()
	dead := time.Now()
	tries := 0
	for {
		tries++
		_, err := get(500 * time.Millisecond)
		if err == nil {
			t.Logf("a request reached the server %v after the connection died, at try %d", time.Since(dead).Round(time.Millisecond), tries)
			return
		}
		if time.Since(dead) > 10*time.Second {
			t.Fatalf("no request reached the server in 10 s after its connection died (%d tries): %v", tries, err)
		}
	}
}
