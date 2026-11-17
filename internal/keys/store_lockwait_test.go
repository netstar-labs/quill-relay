package keys

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// A change waits for the bindings file's lock for a bounded time, and not while
// holding the Store's mutex: a holder that never lets go (an operator command
// that was stopped) must neither keep a redemption waiting for ever nor make
// Close, which the relay runs when it stops, wait behind it.
func TestAChangeThatCannotGetTheFileLockGivesUpAndDoesNotBlockClose(t *testing.T) {
	defer func(d time.Duration) { lockWait = d }(lockWait)
	lockWait = 300 * time.Millisecond
	dir := t.TempDir()
	s, err := OpenStore(dir, time.Hour, newClock().now)
	if err != nil {
		t.Fatal(err)
	}
	holder, err := lockFile(filepath.Join(dir, "bindings"))
	if err != nil {
		t.Fatal(err)
	}

	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	var id ID
	id[0] = 7
	redeemed := make(chan error, 1)
	start := time.Now()
	go func() { _, err := s.Redeem(id, secret); redeemed <- err }()
	time.Sleep(50 * time.Millisecond) // the redemption is waiting for the lock

	closed := make(chan struct{})
	go func() { s.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(150 * time.Millisecond):
		holder.Close() // let the blocked goroutines end
		t.Fatal("Close is blocked behind a change that is waiting for the file lock")
	}

	select {
	case err := <-redeemed:
		if !errors.Is(err, ErrUnavailable) {
			t.Errorf("a redemption that could not get the lock returned %v, want ErrUnavailable", err)
		}
		if took := time.Since(start); took < lockWait || took > 5*lockWait {
			t.Errorf("the redemption gave up after %v, want about %v", took, lockWait)
		}
	case <-time.After(3 * time.Second):
		holder.Close()
		t.Fatal("a redemption waits for a held file lock without a bound")
	}
	holder.Close()
}
