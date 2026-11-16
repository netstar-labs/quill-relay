package client

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// holdLock takes the key file's lock as another process would, and keeps it
// until the test ends or release is called.
func holdLock(t *testing.T, path string) (release func()) {
	t.Helper()
	lock, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	release = func() { lock.Close() }
	t.Cleanup(release)
	return release
}

// A holder of the key file's lock that does not let go (a Rotate that hung)
// must not stop requests: learn keeps the pins in memory and returns.
func TestLearnDoesNotWaitLongForAStuckKeyFileLock(t *testing.T) {
	dir := t.TempDir()
	path, _ := testRelay.Client(dir, "https://relay.example:1")
	f, _ := keys.Load(path)
	id, err := newIdentity(f, path, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	next := keystest.NewRelay(t.TempDir())
	holdLock(t, path)
	done := make(chan struct{})
	go func() { id.learn(answered(200, testRelay, next.Pin.String())); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("learn is still waiting for the key file's lock after 3 s")
	}
	if got := *id.pins.Load(); !equal(got, []keys.ID{testRelay.Pin, next.Pin}) {
		t.Fatalf("the pins in memory are %v", got)
	}
}

// The pins a stuck lock kept out of the key file are saved by a later answer
// once the lock is free, and a request whose context is already done does not
// wait at all.
func TestPinsKeptOutOfTheFileAreSavedLater(t *testing.T) {
	dir := t.TempDir()
	path, _ := testRelay.Client(dir, "https://relay.example:1")
	f, _ := keys.Load(path)
	id, err := newIdentity(f, path, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	id.retry = 0
	next := keystest.NewRelay(t.TempDir())
	release := holdLock(t, path)
	inFile := func() []keys.ID {
		f, err := keys.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return f.Pins
	}
	// A request that is over: the lock is held, and learn returns at once.
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	resp := answered(200, testRelay, next.Pin.String())
	resp.Request = httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ended)
	start := time.Now()
	id.learn(resp)
	if d := time.Since(start); d > saveWait/2 {
		t.Fatalf("learn waited %v for a lock with its request's context done", d)
	}
	if got := inFile(); !equal(got, []keys.ID{testRelay.Pin}) {
		t.Fatalf("the file changed under a held lock: %v", got)
	}
	// The lock is free again: the next answer, which has nothing new in it, saves.
	release()
	id.learn(answered(200, testRelay, next.Pin.String()))
	if got := inFile(); !equal(got, []keys.ID{testRelay.Pin, next.Pin}) {
		t.Fatalf("the pins were not saved by the next answer: file %v", got)
	}
	if id.unsaved.Load() {
		t.Fatal("the pins are saved and still marked unsaved")
	}
}
