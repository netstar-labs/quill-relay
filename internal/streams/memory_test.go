package streams

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// BenchmarkTableBytesPerStream reports the live heap a table holds for each stream, as
// "B/stream": 64 principals with 1,024 streams each, the default streams_per_principal,
// and a principal name of 16 bytes. "gaps" is how many gaps each stream records (16 is
// wire.MaxGaps, the most). "name" says whether the streams of a principal share one copy
// of its name, as when the live path hands the table the name it authenticated, or each
// hold their own, as when a rebuild hands it the name decoded from each record. It is the
// figure the user guide's sizing gives for the table (A7-O4); run it with -benchtime=1x.
func BenchmarkTableBytesPerStream(b *testing.B) {
	const principals, perPrincipal = 64, 1024
	for _, gaps := range []int{0, wire.MaxGaps} {
		for _, shared := range []bool{true, false} {
			name := map[bool]string{true: "shared", false: "own"}[shared]
			b.Run(fmt.Sprintf("gaps=%d/name=%s", gaps, name), func(b *testing.B) {
				for range b.N {
					var before, after runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&before)
					t := New(perPrincipal, 3600)
					for p := range principals {
						principal := fmt.Sprintf("principal-%06d", p)
						for i := range perPrincipal {
							var id envelope.StreamID
							binary.BigEndian.PutUint64(id[8:], uint64(p*perPrincipal+i))
							name := principal
							if !shared {
								name = strings.Clone(principal)
							}
							// Each call after the first leaves one sequence out: one gap each.
							for g := range gaps + 1 {
								t.Advance(name, id, uint64(2*g+1), 1, 1, 1_000)
							}
						}
					}
					runtime.GC()
					runtime.ReadMemStats(&after)
					if t.Len() != principals*perPrincipal {
						b.Fatalf("%d streams, want %d", t.Len(), principals*perPrincipal)
					}
					b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc)/float64(t.Len()), "B/stream")
					runtime.KeepAlive(t)
				}
			})
		}
	}
}
