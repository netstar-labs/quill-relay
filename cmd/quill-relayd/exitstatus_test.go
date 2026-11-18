package main

import "testing"

// The exit statuses are an operator-facing contract (docs/reference.md, the
// user guide): a supervisor's unit file names them by number. The other tests
// compare a result to the constants, so renumbering a constant moves the code
// and the expectation together; this one compares to the numbers.
func TestExitStatusesAreTheNumbersDocumented(t *testing.T) {
	for name, c := range map[string]struct{ got, want int }{
		"exitOK":    {exitOK, 0},
		"exitError": {exitError, 1},
		"exitUsage": {exitUsage, 2},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d; the documented status is %d (changing it breaks a supervisor that names it)", name, c.got, c.want)
		}
	}
}
