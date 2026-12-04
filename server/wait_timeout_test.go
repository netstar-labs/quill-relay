package server

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// A long poll that outlasts the write timeout is cut off with no answer, so
// the two limits are not allowed to conflict: wait must be shorter than
// write_timeout, in what Check, New and Reload each accept.
func TestWaitMustBeShorterThanTheWriteTimeout(t *testing.T) {
	conflicts := map[string]Limits{
		"wait above the write timeout":    {Wait: 5 * time.Minute},
		"wait equal to the write timeout": {Wait: time.Minute, WriteTimeout: time.Minute},
		"a short write timeout":           {WriteTimeout: 20 * time.Second}, // the default wait is 30 s
	}
	for name, lim := range conflicts {
		cfg := testConfig(t)
		cfg.Limits = lim
		if err := Check(cfg); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "limits.wait") || !strings.Contains(err.Error(), "limits.write_timeout") {
			t.Errorf("%s: Check: %v", name, err)
		}
		if s, err := New(cfg); err == nil {
			s.Close()
			t.Errorf("%s: New accepted it", name)
		}
	}
	for name, lim := range map[string]Limits{
		"the defaults":              {},
		"wait just under":           {Wait: time.Minute - time.Nanosecond, WriteTimeout: time.Minute},
		"a raised write timeout":    {Wait: 5 * time.Minute, WriteTimeout: 6 * time.Minute},
		"a short pair, wait inside": {Wait: time.Second, WriteTimeout: 2 * time.Second},
	} {
		cfg := testConfig(t)
		cfg.Limits = lim
		if err := Check(cfg); err != nil {
			t.Errorf("%s: Check: %v", name, err)
		}
	}
}

// Reload applies a new wait at once but leaves the listeners' timeouts as they
// started, so a wait is compared with the write timeout that is running, not
// with the one in the file being loaded.
func TestAReloadCannotRaiseWaitPastTheRunningWriteTimeout(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Wait: time.Second, WriteTimeout: 2 * time.Second}
	s := start(t, cfg)
	serve(t, s)
	waitServing(t, s)
	topics := cfg.Topics

	// The new file raises both, but the listener keeps 2 s: a wait of 5 s would be cut off.
	err := s.Reload(topics, Limits{Wait: 5 * time.Second, WriteTimeout: time.Minute})
	if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "limits.write_timeout") {
		t.Fatalf("a wait past the running write timeout: %v", err)
	}
	// The value it names is the one in force, which a lowered stored value can be: it is not called running.
	if !strings.Contains(err.Error(), "which is in force and changes only at a restart") {
		t.Errorf("the refusal does not say the write timeout is in force: %v", err)
	}
	if got := s.limits().Wait; got != time.Second {
		t.Errorf("a refused reload changed the wait to %v", got)
	}
	// A wait equal to the running timeout is refused too: the wait must be shorter.
	err = s.Reload(topics, Limits{Wait: 2 * time.Second, WriteTimeout: time.Minute})
	if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "limits.write_timeout") {
		t.Fatalf("a wait equal to the running write timeout: %v", err)
	}
	if got := s.limits().Wait; got != time.Second {
		t.Errorf("a refused reload changed the wait to %v", got)
	}
	// A wait just under it is accepted, which is the other side of the boundary.
	if err := s.Reload(topics, Limits{Wait: 2*time.Second - time.Nanosecond, WriteTimeout: time.Minute}); err != nil {
		t.Fatalf("a wait just under the running write timeout: %v", err)
	}
	// A wait inside the running timeout is applied, whatever the file says of the timeout.
	if err := s.Reload(topics, Limits{Wait: 1500 * time.Millisecond, WriteTimeout: time.Minute}); err != nil {
		t.Fatalf("a wait inside the running write timeout: %v", err)
	}
	if got := s.limits().Wait; got != 1500*time.Millisecond {
		t.Errorf("wait after the reload is %v", got)
	}
	// And the new limits alone must agree.
	if err := s.Reload(topics, Limits{Wait: time.Minute, WriteTimeout: time.Second}); !errors.Is(err, ErrConfig) {
		t.Errorf("a pair that conflicts in the new file: %v", err)
	}
}

// waitServing returns once Serve has registered a listener.
func waitServing(t testing.TB, s *Server) {
	t.Helper()
	waitFor(t, "Serve to register a listener", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.servers) > 0
	})
}

// The write timeout that a wait is held against is the shorter of the stored
// one and the listeners': a reload that lowered the stored timeout below the
// listener's makes the stored one the running one, because a listener started
// after it takes it. A wait the listener could carry but the stored timeout
// could not is refused, until a reload that raises the stored timeout clears it.
func TestAReloadAfterALoweredWriteTimeoutIsHeldAgainstTheLoweredOne(t *testing.T) {
	cfg := testConfig(t)
	cfg.Limits = Limits{Wait: time.Second, WriteTimeout: 2 * time.Second}
	s := start(t, cfg)
	serve(t, s)
	waitServing(t, s)
	topics := cfg.Topics

	// The stored write timeout goes below the listener's 2 s.
	if err := s.Reload(topics, Limits{Wait: 500 * time.Millisecond, WriteTimeout: 1500 * time.Millisecond}); err != nil {
		t.Fatalf("a reload that lowers the write timeout: %v", err)
	}
	// 1.8 s is inside the listener's 2 s and not inside the stored 1.5 s.
	err := s.Reload(topics, Limits{Wait: 1800 * time.Millisecond, WriteTimeout: time.Minute})
	if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "limits.write_timeout") || !strings.Contains(err.Error(), "(1.5s)") {
		t.Fatalf("a wait inside the listener's timeout and past the lowered stored one: %v", err)
	}
	if got := s.limits().Wait; got != 500*time.Millisecond {
		t.Errorf("a refused reload changed the wait to %v", got)
	}
	// Just under the lowered one is accepted, and that reload raises the stored timeout.
	if err := s.Reload(topics, Limits{Wait: 1500*time.Millisecond - time.Nanosecond, WriteTimeout: time.Minute}); err != nil {
		t.Fatalf("a wait just under the lowered stored timeout: %v", err)
	}
	// With the stored timeout raised, the listener's 2 s is the running one again.
	if err := s.Reload(topics, Limits{Wait: 1800 * time.Millisecond, WriteTimeout: time.Minute}); err != nil {
		t.Fatalf("a wait inside the listener's timeout once the stored one is raised: %v", err)
	}
}
