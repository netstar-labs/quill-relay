package keys

import (
	"sync/atomic"
	"testing"
	"time"
)

// L2-57: a rotation's grace ends at a whole second, rounded down (the safe
// side: a key never outlives the announced grace), where a token's expiry
// rounds up. With a clock that has a fraction of a second the old key is
// accepted until just before that second and refused at it, so it works for
// more than grace-1 and at most grace seconds after the redemption. The other
// rotation tests use a whole-second clock, where the two roundings agree.
func TestTheGraceEndsAtAWholeSecondBetweenGraceMinusOneAndGrace(t *testing.T) {
	const grace = time.Hour // what openStore gives the store
	for _, frac := range []time.Duration{0, time.Nanosecond, 500 * time.Millisecond, time.Second - time.Nanosecond} {
		var ns atomic.Int64 // the clock, in nanoseconds since the epoch
		ns.Store(newClock().at.Load()*int64(time.Second) + int64(frac))
		redeemed := time.Duration(ns.Load())
		s, err := OpenStore(t.TempDir(), grace, func() time.Time { return time.Unix(0, ns.Load()) })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		_, old := newKey(t)
		_, next := newKey(t)
		if err := s.Bind(old, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
		secret, err := s.Issue("edge-07", "rotation", time.Minute, &old)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Redeem(next, secret); err != nil {
			t.Fatal(err)
		}
		// The first whole second at or after redeemed+grace-1s is the end: the
		// redemption's own whole second plus the grace, whatever the fraction.
		end := time.Duration(ns.Load()).Truncate(time.Second) + grace
		at := func(d time.Duration) { ns.Store(int64(d)) }

		at(end - time.Nanosecond)
		wantBound(t, s, old, "edge-07") // accepted until just before the whole second
		at(end)
		wantBound(t, s, old, "") // refused at it
		if lived := end - redeemed; lived <= grace-time.Second || lived > grace {
			t.Fatalf("fraction %v: the old key lived %v, want (%v, %v]", frac, lived, grace-time.Second, grace)
		}
		wantBound(t, s, next, "edge-07")
	}
}
