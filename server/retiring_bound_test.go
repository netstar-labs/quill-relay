package server

import (
	"fmt"
	"sync"
	"sync/atomic"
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

// Requests on a retiring key reach first from many goroutines at once: it
// must report each (principal, key) exactly once however they interleave,
// and its map and slices must never be touched unlocked. Run under -race.
func TestTheRetiringKeysReportedAreReportedOnceUnderConcurrency(t *testing.T) {
	var r reported
	const goroutines = 64
	principals := []string{"edge-07", "edge-08", "edge-09", "edge-10"}
	var ids []keys.ID
	for range 3 {
		_, id := keystest.NewCert()
		ids = append(ids, id)
	}
	var firsts atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for _, id := range ids {
				if r.first(principals[i%len(principals)], id) {
					firsts.Add(1)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if want := int64(len(principals) * len(ids)); firsts.Load() != want {
		t.Fatalf("%d keys were reported first, want %d: one for each of %d principals and %d keys", firsts.Load(), want, len(principals), len(ids))
	}
}
