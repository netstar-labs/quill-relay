package server

import (
	"errors"
	"math"
	"syscall"
	"testing"
)

// The default of limits.conns is half of the descriptors the process may open, or 1024 if that is
// fewer, and the default of limits.conns_per_address is 128, or all the connections if that is
// fewer (scope.md, limits): a relay run with a low `ulimit -n` must not admit more connections
// than it has descriptors for.
func TestTheDefaultConnectionLimitIsHalfTheDescriptorsUpToTheBound(t *testing.T) {
	for _, c := range []struct{ files, want int }{
		{0, 0}, {1, 0}, {100, 50}, {150, 75}, {2047, 1023}, {2048, 1024}, {4096, DefaultConns}, {1 << 30, DefaultConns},
	} {
		if got := defaultConns(c.files); got != c.want {
			t.Errorf("defaultConns(%d) = %d, want %d", c.files, got, c.want)
		}
	}
}

// The soft limit that fileLimit reads: an error, an infinite limit (the largest uint64, which as an
// int is -1) and anything above 1<<30 count as 1<<30, and anything else is itself.
func TestTheFileLimitIsTheSoftLimitClampedToABillion(t *testing.T) {
	for _, c := range []struct {
		name string
		cur  uint64
		err  error
		want int
	}{
		{"a limit", 150, nil, 150},
		{"none", 0, nil, 0},
		{"just under the bound", 1<<30 - 1, nil, 1<<30 - 1},
		{"the bound", 1 << 30, nil, 1 << 30},
		{"just over the bound", 1<<30 + 1, nil, 1 << 30},
		{"infinity", math.MaxUint64, nil, 1 << 30},
		{"unknown", 150, errors.New("getrlimit failed"), 1 << 30},
		{"unknown, with no value", 0, errors.New("getrlimit failed"), 1 << 30},
	} {
		if got := limitFrom(c.cur, c.err); got != c.want {
			t.Errorf("%s: limitFrom(%d, %v) = %d, want %d", c.name, c.cur, c.err, got, c.want)
		}
	}
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Fatal(err)
	}
	if got, want := fileLimit(), limitFrom(uint64(lim.Cur), nil); got != want {
		t.Errorf("fileLimit() = %d, the process's soft limit gives %d", got, want)
	}
}

// withDefaults gives the connection limits their derived defaults, and keeps what is set.
func TestTheConnectionLimitsTakeTheirDefaultsFromTheFileLimit(t *testing.T) {
	var l Limits
	if err := l.withDefaults(); err != nil {
		t.Fatal(err)
	}
	if want := defaultConns(fileLimit()); l.Conns != want {
		t.Errorf("Conns = %d, want %d: half of %d descriptors, at most %d", l.Conns, want, fileLimit(), DefaultConns)
	}
	if want := min(DefaultConnsPerAddress, l.Conns); l.ConnsPerAddress != want {
		t.Errorf("ConnsPerAddress = %d, want %d", l.ConnsPerAddress, want)
	}
	for _, c := range []struct{ conns, perAddr, wantPerAddr int }{
		{50, 0, 50}, // fewer connections than the per-address bound: all of them
		{DefaultConnsPerAddress, 0, DefaultConnsPerAddress}, // as many as it
		{DefaultConns, 0, DefaultConnsPerAddress},           // more: the bound
		{DefaultConns, 7, 7},                                // set: kept
	} {
		l := Limits{Conns: c.conns, ConnsPerAddress: c.perAddr}
		if err := l.withDefaults(); err != nil {
			t.Fatal(err)
		}
		if l.Conns != c.conns || l.ConnsPerAddress != c.wantPerAddr {
			t.Errorf("Conns %d, ConnsPerAddress %d: got %d and %d, want %d and %d", c.conns, c.perAddr, l.Conns, l.ConnsPerAddress, c.conns, c.wantPerAddr)
		}
	}
}

// withDefaults reads the limit on descriptors of the running process, so a relay started under a low
// `ulimit -n` gets low defaults: at 150 descriptors, 75 connections (all of them per address) and 37
// leases. The soft limit is lowered for the test and put back after; the hard limit is not touched,
// so the test does not depend on the limit the test binary was started with.
func TestTheDefaultsFollowTheDescriptorLimitOfTheProcess(t *testing.T) {
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &old); err != nil {
		t.Fatal(err)
	}
	const files = 150
	if uint64(old.Max) < files {
		t.Skipf("the hard limit on descriptors is %d, below %d", old.Max, files)
	}
	lowered := old
	lowered.Cur = files
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lowered); err != nil {
		t.Skipf("the soft limit on descriptors cannot be lowered: %v", err)
	}
	defer func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &old); err != nil {
			t.Errorf("restoring the limit on descriptors: %v", err)
		}
	}()
	if got := fileLimit(); got != files {
		t.Fatalf("fileLimit() = %d after the soft limit was set to %d", got, files)
	}
	var l Limits
	if err := l.withDefaults(); err != nil {
		t.Fatal(err)
	}
	if l.Conns != 75 || l.ConnsPerAddress != 75 || l.Leases != 37 {
		t.Errorf("at %d descriptors: Conns %d, ConnsPerAddress %d, Leases %d; want 75, 75 and 37", files, l.Conns, l.ConnsPerAddress, l.Leases)
	}
}
