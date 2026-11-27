package server

import (
	"net"
	"strings"
	"testing"
	"time"
)

// dialRaw opens a TCP connection to the relay and says nothing on it: the connection
// bounds act before TLS, so a client that never starts a handshake counts as one.
func dialRaw(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// closedByRelay reports whether the relay closed c (a read ends before the deadline).
func closedByRelay(c net.Conn) bool {
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, err := c.Read(make([]byte, 1))
	return err != nil && !strings.Contains(err.Error(), "i/o timeout")
}

// A5-20 (G9): a connection closed on arrival for a connection limit is one warning a
// minute with the source, the limit that applied and the number held back, as a failed
// handshake is, so an operator whose own client sees an EOF finds the reason in the log
// and not only in the state dump.
func TestAConnectionRefusedForALimitIsLoggedOncePerMinute(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit Limits
		bound string
	}{
		{"all", Limits{Conns: 2}, "limits.conns"},
		{"one address", Limits{Conns: 10, ConnsPerAddress: 2}, "limits.conns_per_address"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			k := startKeyed(t, `{}`, func(c *Config, _ *KeysConfig) { c.Limits = tc.limit })
			kept := dialRaw(t, k.addr)
			dialRaw(t, k.addr)
			waitFor(t, "two connections to be kept", func() bool { return k.s.Stat().Conns == 2 })
			k.log.Reset()
			for range 3 {
				if !closedByRelay(dialRaw(t, k.addr)) {
					t.Fatal("a connection over the limit was kept")
				}
			}
			waitFor(t, "the refusals to be counted", func() bool { return k.s.Stat().ConnsRefused == 3 })
			// The count is bumped before the connection is closed and the notice
			// is written, so it says the third refusal began, not that its notice
			// is accounted: a clock moved now could put it in the next minute. The
			// listener takes connections one at a time, so a connection that it
			// accepts is one whose predecessors' notices are all written.
			kept.Close()
			waitFor(t, "a place to be given back", func() bool { return k.s.Stat().Conns == 1 })
			dialRaw(t, k.addr)
			waitFor(t, "the listener to take the place", func() bool { return k.s.Stat().Conns == 2 })
			out := k.log.String()
			if n := strings.Count(out, `msg="connection refused"`); n != 1 {
				t.Fatalf("three refusals logged as %d lines:\n%s", n, out)
			}
			for _, want := range []string{"level=WARN", "bound=" + tc.bound + "\n", "addr=127.0.0.1", "held_back=0"} {
				if !strings.Contains(out, want) {
					t.Errorf("the line lacks %q:\n%s", want, out)
				}
			}
			// The rest of the minute is counted, and the next line says how many.
			k.log.Reset()
			k.clock.Advance(60)
			if !closedByRelay(dialRaw(t, k.addr)) {
				t.Fatal("a connection over the limit was kept")
			}
			waitFor(t, "the next line", func() bool { return strings.Contains(k.log.String(), "held_back=2") })
		})
	}
}

// A5-20 (G9): a connection closed at Limits.AuthTimeout is one warning a minute too,
// with its source and the number held back.
func TestAConnectionClosedAtTheAuthTimeoutIsLoggedOncePerMinute(t *testing.T) {
	k := startKeyed(t, `{}`, func(c *Config, _ *KeysConfig) { c.Limits.AuthTimeout = 100 * time.Millisecond })
	for range 3 {
		if !closedByRelay(dialRaw(t, k.addr)) {
			t.Fatal("an idle connection was not closed")
		}
	}
	waitFor(t, "the connections to be counted out", func() bool { return k.s.Stat().Conns == 0 })
	out := k.log.String()
	if n := strings.Count(out, `msg="connection closed"`); n != 1 {
		t.Fatalf("three timeouts logged as %d lines:\n%s", n, out)
	}
	for _, want := range []string{"level=WARN", "bound=limits.auth_timeout\n", "addr=127.0.0.1", "held_back=0"} {
		if !strings.Contains(out, want) {
			t.Errorf("the line lacks %q:\n%s", want, out)
		}
	}
	k.log.Reset()
	k.clock.Advance(60)
	if !closedByRelay(dialRaw(t, k.addr)) {
		t.Fatal("an idle connection was not closed")
	}
	waitFor(t, "the next line", func() bool { return strings.Contains(k.log.String(), "held_back=2") })
}
