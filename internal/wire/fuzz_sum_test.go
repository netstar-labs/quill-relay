package wire

import (
	"strings"
	"testing"
)

// T2: ParseSum reads the last_sum a relay reports for a stream, which the client
// compares with its own record's sum to decide whether to resend. It never
// panics; it accepts exactly eight hex digits, of either case, and nothing else
// (no sign, no prefix, no underscore, no space); what it accepts is the value
// FormatSum prints back, in lowercase; and what it refuses is (0, false).
func FuzzParseSum(f *testing.F) {
	f.Add(FormatSum(0))
	f.Add(FormatSum(0xdeadbeef))
	f.Add("DEADBEEF")
	f.Add("deadbee")
	f.Add("deadbeef0")
	f.Add("+deadbee")
	f.Add("0xdeadbe")
	f.Add("dead_eef")
	f.Add("deadbeé")
	f.Add(" 0000000")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := ParseSum(s)
		hex8 := len(s) == 8 && strings.Trim(s, "0123456789abcdefABCDEF") == ""
		if ok != hex8 {
			t.Fatalf("ParseSum(%q) = %d, %v; eight hex digits: %v", s, v, ok, hex8)
		}
		if !ok {
			if v != 0 {
				t.Fatalf("ParseSum(%q) refused but returned %d", s, v)
			}
			return
		}
		if got := FormatSum(v); got != strings.ToLower(s) {
			t.Fatalf("ParseSum(%q) = %d, which FormatSum prints as %q", s, v, got)
		}
	})
}
