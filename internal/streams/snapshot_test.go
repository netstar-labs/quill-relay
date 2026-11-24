package streams

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// snapshotBySorting is Snapshot as it was: every live stream collected, then one sort over
// all of them by (principal, ID). The checkpoint's order is frozen by its golden tests, so
// Snapshot, which sorts per principal instead, must produce this order exactly.
func snapshotBySorting(t *Table, logID [16]byte, centralSeq uint64, now, ttlSeconds int64) wire.Checkpoint {
	c := wire.Checkpoint{LogID: logID, CentralSeq: centralSeq, IncompleteAt: t.IncompleteAt}
	for principal, of := range t.byPrincipal {
		for id, s := range of {
			if now-s.LastUsed >= ttlSeconds {
				delete(of, id)
				t.n--
				t.Expired++
				continue
			}
			cp := s.Stream
			cp.Gaps = slices.Clone(s.Gaps)
			c.Streams = append(c.Streams, cp)
		}
		if len(of) == 0 {
			delete(t.byPrincipal, principal)
		}
	}
	slices.SortFunc(c.Streams, func(a, b wire.Stream) int {
		return cmp.Or(strings.Compare(a.Principal, b.Principal), bytes.Compare(a.ID[:], b.ID[:]))
	})
	return c
}

// randomTable fills a table with streams of several principals, among them names that are
// prefixes of one another, with gaps and with a spread of last-use times.
func randomTable(seed uint64, streams int) *Table {
	rng := rand.New(rand.NewPCG(seed, seed))
	principals := []string{"a", "a-1", "ab", "b", "edge-1", "edge-10", "edge-2", "z", "", "Z"}
	t := New(streams, 3600)
	for i := range streams {
		var id envelope.StreamID
		binary.BigEndian.PutUint64(id[:8], rng.Uint64())
		binary.BigEndian.PutUint64(id[8:], rng.Uint64())
		t.Advance(principals[rng.IntN(len(principals))], id, 1+uint64(rng.IntN(3))*5, 1+rng.IntN(4), uint64(i+1), 1_000+rng.Int64N(1_000))
	}
	return t
}

func TestSnapshotOrderMatchesASortOverEveryStream(t *testing.T) {
	for seed := range uint64(20) {
		got, want := randomTable(seed, 3_000), randomTable(seed, 3_000)
		// Half the streams are past the TTL at now = 2,000.
		a, _ := got.Snapshot([16]byte{1}, 77, 2_000, 500)
		b := snapshotBySorting(want, [16]byte{1}, 77, 2_000, 500)
		if len(a.Streams) == 0 || len(a.Streams) == 3_000 {
			t.Fatalf("seed %d: %d streams kept of 3000: the test does not expire a part of them", seed, len(a.Streams))
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("seed %d: the checkpoint differs from the one a single sort makes", seed)
		}
		if got.Len() != want.Len() || got.Expired != want.Expired || !reflect.DeepEqual(got.byPrincipal, want.byPrincipal) {
			t.Fatalf("seed %d: the table after Snapshot differs: %d streams, %d expired; want %d, %d", seed, got.Len(), got.Expired, want.Len(), want.Expired)
		}
	}
	// Everything expired, and an empty table: an empty checkpoint, as before.
	for _, tab := range []*Table{randomTable(1, 100), New(4, 1)} {
		if c, _ := tab.Snapshot([16]byte{}, 1, 1_000_000, 1); len(c.Streams) != 0 || tab.Len() != 0 {
			t.Fatalf("%d streams kept, %d in the table", len(c.Streams), tab.Len())
		}
	}
}

func BenchmarkSnapshot(b *testing.B) {
	for _, n := range []int{10_000, 100_000, 1_000_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			t := New(1024, 3600)
			for i := range n {
				var id envelope.StreamID
				binary.BigEndian.PutUint64(id[8:], uint64(i))
				t.Advance(fmt.Sprintf("edge-%04d", i/1024), id, 1, 1, uint64(i+1), 1_000)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				// Nothing expires, so every call has the same work.
				t.Snapshot([16]byte{}, 1, 2_000, 1_000_000)
			}
		})
	}
}
