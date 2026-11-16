package client

import (
	"testing"
	"time"
)

// A Retry-After in seconds is cut to maxRetryAfter however many digits it has: a
// number too big for an int64 is not "no delay".
func TestRetryAfterCutsAnyNumberOfSecondsToTheCap(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	for v, want := range map[string]time.Duration{
		"0":                      0,
		"7":                      7 * time.Second,
		"300":                    maxRetryAfter,
		"301":                    maxRetryAfter,
		"9223372036854775807":    maxRetryAfter, // the largest int64
		"9223372036854775808":    maxRetryAfter, // one more
		"99999999999999999999":   maxRetryAfter,
		"+99999999999999999999":  maxRetryAfter,
		"-99999999999999999999":  0,
		"-1":                     0,
		"":                       0,
		"soon":                   0,
		"99999999999999999999 s": 0,
	} {
		if got := retryAfter(v, now); got != want {
			t.Errorf("retryAfter(%q) = %v, want %v", v, got, want)
		}
	}
}
