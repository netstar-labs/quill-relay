package keystest

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBufferConcurrentWritesAndReset(t *testing.T) {
	var b Buffer
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				fmt.Fprintf(&b, "w%d\n", i)
				_ = b.String()
			}
		}()
	}
	wg.Wait()
	if got := strings.Count(b.String(), "\n"); got != 8*200 {
		t.Fatalf("%d lines written, want %d", got, 8*200)
	}
	b.Reset()
	if got := b.String(); got != "" {
		t.Fatalf("after Reset: %q", got)
	}
	fmt.Fprint(&b, "again")
	if got := b.String(); got != "again" {
		t.Fatalf("after Reset and a Write: %q", got)
	}
}

// recorder is a testing.TB that records Fatalf instead of stopping the test.
type recorder struct {
	testing.TB
	msg string
}

func (r *recorder) Helper() {}
func (r *recorder) Fatalf(format string, args ...any) {
	r.msg = fmt.Sprintf(format, args...)
	panic(r)
}

// fatalOf runs f and returns the message of the Fatalf it ends in, and whether it did.
func fatalOf(f func(t testing.TB)) (msg string, failed bool) {
	r := &recorder{}
	defer func() {
		if v := recover(); v != nil {
			if v != r {
				panic(v)
			}
			msg, failed = r.msg, true
		}
	}()
	f(r)
	return "", false
}

func TestWaitFor(t *testing.T) {
	calls := 0
	WaitFor(t, "the third call", time.Second, time.Millisecond, func() bool { calls++; return calls == 3 })
	if calls != 3 {
		t.Fatalf("cond called %d times, want 3", calls)
	}
	WaitFor(t, "a condition already true", 0, time.Hour, func() bool { return true })

	msg, failed := fatalOf(func(t testing.TB) {
		WaitFor(t, "a thing that never happens", 20*time.Millisecond, time.Millisecond, func() bool { return false })
	})
	if !failed || msg != "timed out waiting for a thing that never happens" {
		t.Fatalf("failed %v, message %q", failed, msg)
	}
}
