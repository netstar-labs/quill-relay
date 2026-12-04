package server

import (
	"context"
	"net/http"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The routes that report a topic (stat, head, consumers, offset) need the log's lock,
// which a stalled flush holds. Each answers 503 busy with a Retry-After once it has
// waited statWait, and gives its request slot back; while the read it gave up on
// still waits for the disk, the topic's next reads of these routes are refused at
// once and start no read of their own; and once the flush ends they answer again
// (A1d-S3).
func TestTheReportingRoutesAnswerBusyDuringAStalledFlush(t *testing.T) {
	for _, path := range reportingRoutes {
		t.Run(path, func(t *testing.T) {
			p := stallTheSlowTopic(t)
			status, header, body := rawCallWithin(t, p.ts, 2*time.Second, "GET", "/v1/topics/slow"+path, "reader", "", nil)
			got, err := wire.DecodeError(body)
			if status != http.StatusServiceUnavailable || err != nil || got.Code != wire.CodeBusy || header.Get("Retry-After") != "1" {
				t.Fatalf("with the flush stalled: %d %s, Retry-After %q; want 503 busy with Retry-After 1", status, body, header.Get("Retry-After"))
			}
			waitFor(t, "the request's slot to be given back", func() bool { return p.s.slots.held() == p.n })
			if lines := linesOf(p.logged, "request refused", "principal=reader", "kind=busy", "bound=locked_figures", "topic=slow"); len(lines) != 1 {
				t.Errorf("want one refusal line naming the bound and the topic:\n%s", p.logged.String())
			}
			// Twenty more are refused, and none waits for the disk: only the first read does.
			for range 20 {
				if status, _, body := rawCallWithin(t, p.ts, 2*time.Second, "GET", "/v1/topics/slow"+path, "reader", "", nil); status != http.StatusServiceUnavailable {
					t.Fatalf("a later read with the flush stalled: %d %s", status, body)
				}
			}
			if n := readsLeft(); n != 1 {
				t.Errorf("%d reads wait for the stalled disk, want 1", n)
			}
			if status, _, body := rawCallWithin(t, p.ts, 2*time.Second, "GET", "/v1/topics/fine"+path, "reader", "", nil); status != http.StatusOK {
				t.Errorf("the healthy topic: %d %s", status, body)
			}

			p.finish()
			waitFor(t, "the read left waiting to end", func() bool { return readsLeft() == 0 })
			waitFor(t, "the topic to answer again", func() bool {
				status, _, _ := rawCallWithin(t, p.ts, 2*time.Second, "GET", "/v1/topics/slow"+path, "reader", "", nil)
				return status == http.StatusOK
			})
		})
	}
}

// A client that gives up on one of the reporting routes while the flush is stalled
// gives its request slot back at once, though the read it started still waits, and
// is counted as client_gone (A1d-S3).
func TestAClientThatLeavesAReportingRouteDuringAStalledFlushFreesItsSlot(t *testing.T) {
	for _, path := range reportingRoutes {
		t.Run(path, func(t *testing.T) {
			p := stallTheSlowTopic(t)
			ctx, cancel := context.WithTimeout(context.Background(), statWait/5)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.ts.URL+"/v1/topics/slow"+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Test-Principal", "reader")
			if resp, err := p.ts.Client().Do(req); err == nil {
				resp.Body.Close()
				t.Fatalf("answered %d with the flush stalled before the client gave up", resp.StatusCode)
			}
			waitFor(t, "the request's slot to be given back", func() bool { return p.s.slots.held() == p.n })
			if n := readsLeft(); n != 1 {
				t.Errorf("%d reads wait for the stalled disk after the client left, want 1", n)
			}
			waitFor(t, "the client to be counted as gone", func() bool { return p.s.Stat().Refusals[refusedGone] == 1 })
			if lines := linesOf(p.logged, "principal=reader", "kind=busy"); len(lines) != 0 {
				t.Errorf("a client that left is logged as a refusal:\n%s", p.logged.String())
			}
			p.finish()
			waitFor(t, "the read left waiting to end", func() bool { return readsLeft() == 0 })
		})
	}
}

// readsLeft counts the goroutines in a read of figures, from the goroutine profile and not from
// the count the relay keeps, so that a read the relay forgot to count is found too.
func readsLeft() int {
	var b strings.Builder
	pprof.Lookup("goroutine").WriteTo(&b, 2)
	n := 0
	for _, g := range strings.Split(b.String(), "\n\n") {
		if strings.Contains(g, "server.figures[") {
			n++
		}
	}
	return n
}

// reportingRoutes are the routes of a topic that read its figures and nothing else.
var reportingRoutes = []string{"/stat", "/head", "/consumers", "/offset?time=0"}
