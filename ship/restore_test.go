package ship

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/server"
)

// relayOn is a relay on the given root, for a test that restores one.
func relayOn(t *testing.T, root string) *relay {
	t.Helper()
	r := &relay{root: root}
	var err error
	r.srv, err = server.New(server.Config{
		Root:          root,
		Topics:        []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: fixedPrincipal("edge-07"),
		Authorizer:    allowAll{},
		Logger:        slog.New(slog.NewTextHandler(&r.log, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	r.ts = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { r.srv.Handler().ServeHTTP(w, req) }))
	r.ts.EnableHTTP2 = true
	r.ts.TLS = testRelay.TLS()
	r.ts.StartTLS()
	t.Cleanup(func() { r.ts.Close(); r.srv.Close() })
	return r
}

// restored builds the situation of a relay restored from a backup older than
// what the edge shipped: the edge wrote 1..60 and the relay took them; a copy of
// that relay's root was kept; the edge wrote 61..100 and the first relay took
// those too and was lost; the edge wrote 101..110; the relay is the copy.
func restored(t *testing.T) (dir string, c *relay, id [16]byte) {
	t.Helper()
	dir = edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 60)

	rootA := filepath.Join(t.TempDir(), "relay")
	a := relayOn(t, rootA)
	run := start(t, a, dir, nil)
	shippedTo(t, run, 60)
	id = run.s.Stat().StreamID
	run.end()
	a.ts.Close()
	a.srv.Close()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.CopyFS(snap, os.DirFS(rootA)); err != nil {
		t.Fatal(err)
	}

	rootB := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootB, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	b := relayOn(t, rootB)
	write(t, edge, "a", 40)
	run = start(t, b, dir, nil)
	shippedTo(t, run, 100)
	run.end()
	b.ts.Close()
	b.srv.Close()

	rootC := filepath.Join(t.TempDir(), "relay")
	if err := os.CopyFS(rootC, os.DirFS(snap)); err != nil {
		t.Fatal(err)
	}
	c = relayOn(t, rootC)
	write(t, edge, "a", 10)
	return dir, c, id
}

// A relay restored from an older backup holds less than the shipper's consumer
// says was shipped. The edge still has the records the relay lost, and the shipper
// used to ship on from its own offset, so they stayed lost and the relay recorded a
// gap. It now ships again from the relay's mark (decision 93).
func TestARelayRestoredFromABackupGetsWhatTheEdgeStillHolds(t *testing.T) {
	dir, c, id := restored(t)
	run := start(t, c, dir, nil)
	shippedTo(t, run, 110)
	seqs, _ := central(t, c, id)
	if len(seqs) != 110 {
		t.Fatalf("the restored relay holds %d of 110 records (first %v, last %v)\nshipper log:\n%s", len(seqs), clip(seqs), seqs[max(0, len(seqs)-3):], run.log.String())
	}
	for i, s := range seqs {
		if s != uint64(i+1) {
			t.Fatalf("position %d holds sequence %d: not once each and in order", i+1, s)
		}
	}
	if !strings.Contains(run.log.String(), "shipping again from the relay's mark") {
		t.Errorf("the shipper did not say it was shipping again:\n%s", run.log.String())
	}
}
