package server

import (
	"fmt"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// The keys already reported are kept per principal, at most as many as a
// principal can hold, so the set cannot grow with the keys a principal rotates
// through over the life of the process.
func TestTheRetiringKeysReportedAreBounded(t *testing.T) {
	var s reported
	p := "edge-07"
	var ids []keys.ID
	for range 3 * keys.MaxKeysPerPrincipal {
		_, id := keystest.NewCert()
		ids = append(ids, id)
		if !s.first(p, id) {
			t.Fatalf("key %d was reported before", len(ids))
		}
		if s.first(p, id) {
			t.Fatalf("key %d was reported twice in a row", len(ids))
		}
		if n := len(s.byPrincipal[p]); n > keys.MaxKeysPerPrincipal {
			t.Fatalf("%d keys held for one principal, the bound is %d", n, keys.MaxKeysPerPrincipal)
		}
	}
	// A key of another principal is its own.
	if !s.first("other", ids[0]) {
		t.Fatal("the bound of one principal took in another's")
	}
	// The newest keys are still known.
	for _, id := range ids[len(ids)-keys.MaxKeysPerPrincipal:] {
		if s.first(p, id) {
			t.Fatal(fmt.Sprint("a key reported recently was reported again: ", id))
		}
	}
}
