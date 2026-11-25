package streams

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
)

// The cached victim must be the stream a scan finds: this drives a table and a
// plain model of last use through random requests (clocks that go back, streams
// named again, idle expiry, a checkpoint loaded) and compares the room it
// reports and the streams it holds after every step.
func TestVictimCacheAgreesWithAScan(t *testing.T) {
	const limit, idle = 4, 50
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 200 {
		tb := New(limit, idle)
		model := map[string]map[envelope.StreamID]int64{}
		oldestOf := func(p string) int64 {
			var vid envelope.StreamID
			var vu int64
			first := true
			for sid, u := range model[p] {
				if first || u < vu || (u == vu && bytes.Compare(sid[:], vid[:]) < 0) {
					vid, vu, first = sid, u, false
				}
			}
			return vu
		}
		evictOldest := func(p string) {
			var vid envelope.StreamID
			var vu int64
			first := true
			for sid, u := range model[p] {
				if first || u < vu || (u == vu && bytes.Compare(sid[:], vid[:]) < 0) {
					vid, vu, first = sid, u, false
				}
			}
			delete(model[p], vid)
		}
		for step := range 300 {
			p := string('a' + byte(rng.IntN(2)))
			sid := id(byte(1 + rng.IntN(8)))
			now := int64(rng.IntN(400))
			where := fmt.Sprintf("round %d step %d", round, step)
			wantRoom := len(model[p]) < limit || now-oldestOf(p) >= idle
			switch op := rng.IntN(10); {
			case op < 4: // a request that names a stream, as the topic does
				if s := tb.Get(p, sid); s != nil {
					s.Touch(now)
					model[p][sid] = max(model[p][sid], now)
					break
				}
				if got := tb.Room(p, now); got != wantRoom {
					t.Fatalf("%s: Room(%s, %d) = %v, want %v", where, p, now, got, wantRoom)
				}
				if !wantRoom {
					break
				}
				if model[p] == nil {
					model[p] = map[envelope.StreamID]int64{}
				}
				if len(model[p]) >= limit {
					evictOldest(p)
				}
				model[p][sid] = now
				tb.Advance(p, sid, 1, 1, 1, now)
			case op < 6: // Room alone
				if got := tb.Room(p, now); got != wantRoom {
					t.Fatalf("%s: Room(%s, %d) = %v, want %v", where, p, now, got, wantRoom)
				}
			case op < 8: // a rebuild folds a record of any stream at any time
				if tb.Get(p, sid) == nil && len(model[p]) >= limit {
					evictOldest(p)
				}
				if model[p] == nil {
					model[p] = map[envelope.StreamID]int64{}
				}
				model[p][sid] = max(model[p][sid], now)
				tb.Advance(p, sid, 1, 1, 1, now)
			case op < 9: // expiry
				tb.Snapshot([16]byte{}, 1, now, idle*2)
				for q, of := range model {
					for k, u := range of {
						if now-u >= idle*2 {
							delete(of, k)
						}
					}
					if len(of) == 0 {
						delete(model, q)
					}
				}
			default: // a restart
				ck, _ := tb.Snapshot([16]byte{}, 1, 0, 1<<40)
				tb = New(limit, idle)
				tb.Load(&ck, 1<<40)
			}
			for q, of := range model {
				if len(tb.byPrincipal[q]) != len(of) {
					t.Fatalf("%s: principal %s holds %d streams, model %d", where, q, len(tb.byPrincipal[q]), len(of))
				}
				for k, u := range of {
					if s := tb.Get(q, k); s == nil || s.LastUsed != u {
						t.Fatalf("%s: stream %v of %s: %+v, model use %d", where, k, q, s, u)
					}
				}
			}
		}
	}
}
