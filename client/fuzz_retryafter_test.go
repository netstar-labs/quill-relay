package client

import (
	"math/big"
	"net/http"
	"regexp"
	"testing"
	"time"
)

// T2: a Retry-After header comes from the relay, or from a proxy in front of it,
// and sets how long the client sleeps. Whatever it says, retryAfter does not
// panic and answers a delay in [0, maxRetryAfter]. The answer is also checked
// against a second derivation: a decimal number of seconds is that many seconds
// (a negative one none, however large its digits) cut to the cap, an HTTP-date is
// its distance from now cut the same way, and anything else is no delay.

var decimalSeconds = regexp.MustCompile(`^[+-]?[0-9]+$`)

func clampDelay(d time.Duration) time.Duration { return min(max(d, 0), maxRetryAfter) }

func FuzzRetryAfter(f *testing.F) {
	now := time.Unix(1_700_000_000, 0)
	f.Add("0", now.Unix())
	f.Add("7", now.Unix())
	f.Add("300", now.Unix())
	f.Add("301", now.Unix())
	f.Add("-1", now.Unix())
	f.Add("+5", now.Unix())
	f.Add("9223372036854775807", now.Unix())
	f.Add("9223372036854775808", now.Unix())
	f.Add("-9223372036854775808", now.Unix())
	f.Add("-9223372036", now.Unix())
	f.Add("-99999999999999999999", now.Unix())
	f.Add("99999999999999999999 s", now.Unix())
	f.Add(now.Add(90*time.Second).UTC().Format(http.TimeFormat), now.Unix())
	f.Add(now.Add(-90*time.Second).UTC().Format(http.TimeFormat), now.Unix())
	f.Add(now.Add(24*time.Hour).UTC().Format(http.TimeFormat), now.Unix())
	f.Add("Sun, 06 Nov 1994 08:49:37 GMT", int64(-1<<62))
	f.Add("Sunday, 06-Nov-94 08:49:37 GMT", int64(1<<62))
	f.Add("Sun Nov  6 08:49:37 1994", now.Unix())
	f.Add("", now.Unix())
	f.Add("soon", now.Unix())
	f.Fuzz(func(t *testing.T, v string, sec int64) {
		now := time.Unix(sec, 0)
		got := retryAfter(v, now)
		if got < 0 || got > maxRetryAfter {
			t.Fatalf("retryAfter(%q) = %v, outside [0, %v]", v, got, maxRetryAfter)
		}
		var want time.Duration
		if decimalSeconds.MatchString(v) {
			n, _ := new(big.Int).SetString(v, 10)
			switch {
			case n.Sign() <= 0:
				want = 0
			case n.Cmp(big.NewInt(int64(maxRetryAfter/time.Second))) > 0:
				want = maxRetryAfter
			default:
				want = time.Duration(n.Int64()) * time.Second
			}
		} else if at, err := http.ParseTime(v); err == nil {
			want = clampDelay(at.Sub(now))
		}
		if got != want {
			t.Fatalf("retryAfter(%q, %v) = %v, want %v", v, now.Unix(), got, want)
		}
	})
}
