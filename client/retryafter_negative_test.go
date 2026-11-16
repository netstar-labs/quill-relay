package client

import (
	"testing"
	"time"
)

// A negative number of seconds is no delay however large it is. Below about
// -9.2e9 seconds the conversion to a Duration wraps, and "Retry-After:
// -10000000000" made the client wait the cap, five minutes. Found by
// FuzzRetryAfter.
func TestRetryAfterOfAnyNegativeNumberIsNoDelay(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	for _, v := range []string{
		"-1", "-9223372036", "-9223372037", "-10000000000", "-9223372036854775807", "-9223372036854775808", "-9223372036854775809",
	} {
		if got := retryAfter(v, now); got != 0 {
			t.Errorf("retryAfter(%q) = %v, want no delay", v, got)
		}
	}
}
