package ship

import (
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// The shipper's defaults are the documents' figures, and every test that depends on one
// overrides it: a progress line once an hour (docs/design/decisions.md, decision 60), a look at
// the relay's mark after five seconds with nothing to send (docs/userguide.md, "wakes after five
// seconds with nothing to send"), and a batch that stops after 1 MiB (docs/reference.md,
// `-batch-bytes`, and decision 60). Open reads them from a Config that names none.
func TestTheShippersDefaultsAreTheDocumentedFigures(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	openEdge(t, dir, quill.Config{})
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, want := s.cfg.progress, time.Hour; got != want {
		t.Errorf("the default progress interval is %v, the documents say %v", got, want)
	}
	if got, want := s.cfg.idle, 5*time.Second; got != want {
		t.Errorf("the default idle recheck is %v, the documents say %v", got, want)
	}
	if got, want := s.cfg.BatchBytes, 1048576; got != want {
		t.Errorf("the default batch size is %d bytes, the documents say %d (1 MiB)", got, want)
	}
}
