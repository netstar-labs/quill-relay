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

func TestCutKeepsWholeRunesAndSaysItCut(t *testing.T) {
	for _, c := range []struct {
		in   string
		n    int
		want string
	}{
		{"", 4, ""},
		{"abcd", 4, "abcd"}, // exactly n is not cut
		{"abcde", 4, "abcd...(cut)"},
		{"abc\u00e9", 5, "abc\u00e9"},     // 5 bytes: the whole rune fits
		{"abc\u00e9", 4, "abc...(cut)"},   // n falls inside the rune: it goes whole
		{"ab\u00e9d", 3, "ab...(cut)"},    // n falls inside the rune
		{"\u00e9\u00e9", 1, "...(cut)"},   // nothing whole fits
		{"ab\xffcd", 3, "ab\xff...(cut)"}, // invalid bytes are kept as they are, up to n
		{"abc", 0, "...(cut)"},
	} {
		if got := Cut(c.in, c.n); got != c.want {
			t.Errorf("Cut(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}
