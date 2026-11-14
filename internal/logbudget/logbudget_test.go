package logbudget

import (
	"fmt"
	"testing"
	"time"
)

func TestOneLinePerKeyPerMinuteAndTheCountOfTheRest(t *testing.T) {
	var b Budget // the zero value is usable
	t0 := time.Unix(1_000_000, 0)
	if ok, held := b.Allow("a", t0); !ok || held != 0 {
		t.Fatalf("first line: %v, %d", ok, held)
	}
	for i := range 3 {
		if ok, _ := b.Allow("a", t0.Add(time.Duration(i+1)*10*time.Second)); ok {
			t.Fatalf("a line %d seconds in was let through", (i+1)*10)
		}
	}
	// Another key has its own minute.
	if ok, held := b.Allow("b", t0.Add(time.Second)); !ok || held != 0 {
		t.Fatalf("first line of another key: %v, %d", ok, held)
	}
	// Just inside the minute is held; the minute itself is not.
	if ok, _ := b.Allow("a", t0.Add(time.Minute-time.Millisecond)); ok {
		t.Fatal("a line just inside the minute was let through")
	}
	if ok, held := b.Allow("a", t0.Add(time.Minute)); !ok || held != 4 {
		t.Fatalf("after a minute: %v, held %d, want true, 4", ok, held)
	}
	// The count restarts.
	if ok, held := b.Allow("a", t0.Add(2*time.Minute)); !ok || held != 0 {
		t.Fatalf("next minute: %v, held %d, want true, 0", ok, held)
	}
}

func TestTheTableIsBounded(t *testing.T) {
	var b Budget
	now := time.Unix(1_000_000, 0)
	for i := range 3 * maxKeys {
		b.Allow(fmt.Sprint(i), now)
	}
	if len(b.last) > maxKeys {
		t.Fatalf("the budget holds %d keys", len(b.last))
	}
}
