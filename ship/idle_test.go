package ship

import (
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// An idle shipper writes its progress line on the interval, so that healthy and
// idle can be told from hung (decision 60). The line was written only after an
// acknowledgement, and an idle shipper has none. It is also not written faster
// than the interval: the wait for records ends when the line is due, not in a loop.
func TestAnIdleShipperWritesItsProgressLineOnTheInterval(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 5)
	const interval = 100 * time.Millisecond
	run := start(t, r, dir, func(c *Config) { c.progress = interval })
	shippedTo(t, run, 5)
	lines := func() int { return strings.Count(run.log.String(), "msg=shipping ") }
	before := lines()
	idleFrom := time.Now()
	deadline := idleFrom.Add(5 * time.Second)
	for lines() < before+3 {
		if time.Now().After(deadline) {
			t.Fatalf("%d progress lines in 5 s of idleness at a 100 ms interval\n%s", lines()-before, run.log.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Let a second pass, then count: at most one line per interval, with slack for the clock.
	time.Sleep(time.Second)
	if got, most := lines()-before, int(time.Since(idleFrom)/interval)+2; got > most {
		t.Fatalf("%d progress lines in %v at a 100 ms interval, at most %d expected", got, time.Since(idleFrom), most)
	}
	// Still shipping: what arrives after the idle is delivered, and Run ends on its context.
	write(t, edge, "a", 5)
	shippedTo(t, run, 10)
	if err := run.end(); err != nil {
		t.Fatalf("Run, stopped: %v", err)
	}
}
