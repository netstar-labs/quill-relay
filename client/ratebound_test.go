package client

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// What a relay says in its answers must not set the rate of the client's own
// work. A relay that announces a different next key with every answer changes
// the pins every time; each change is a durable rewrite of the key file, so the
// rewrites are spaced by saveRetry, and the pins that were kept in memory in
// between are saved by the first answer after that.
func TestARelayChangingItsNextKeyWithEveryAnswerCausesOneSavePerInterval(t *testing.T) {
	dir := t.TempDir()
	path, _ := testRelay.Client(dir, "https://relay.example:1")
	f, _ := keys.Load(path)
	log := &logged{}
	id, err := newIdentity(f, path, slog.New(log))
	if err != nil {
		t.Fatal(err)
	}
	nexts := []*keystest.Relay{keystest.NewRelay(t.TempDir()), keystest.NewRelay(t.TempDir())}
	inodes := map[uint64]bool{}
	inode := func() {
		t.Helper()
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		inodes[fi.Sys().(*syscall.Stat_t).Ino] = true
	}
	inode()
	const answers = 50
	for i := range answers {
		id.learn(answered(200, testRelay, nexts[i%2].Pin.String()))
		inode()
	}
	if n := len(inodes) - 1; n != 1 {
		t.Fatalf("%d answers that each changed the pins rewrote the key file %d times, want 1 within saveRetry", answers, n)
	}
	if n := len(log.all()); n != 1 {
		t.Fatalf("%d log lines for %d changes of pins within saveRetry, want 1", n, answers)
	}
	// The pins at the end are the last the relay said, and they are in memory.
	last := nexts[(answers-1)%2].Pin
	if got := *id.pins.Load(); !equal(got, []keys.ID{testRelay.Pin, last}) {
		t.Fatalf("the pins in memory are %v", got)
	}
	// saveRetry later the next answer saves them: nothing is lost, only delayed.
	id.mu.Lock()
	id.retryAt = time.Time{}
	id.mu.Unlock()
	id.learn(answered(200, testRelay, last.String()))
	got, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !equal(got.Pins, []keys.ID{testRelay.Pin, last}) {
		t.Fatalf("the key file holds %v after saveRetry, want the last pins said", got.Pins)
	}
	if id.unsaved.Load() {
		t.Fatal("the pins are saved and still marked unsaved")
	}
}

// The spacing of saves is five seconds: the document says "at least five seconds apart"
// (docs/protocol.md, "Keys"), and a test that clears retryAt by hand proves only that there
// is a spacing. A save sets retryAt that far ahead, read here from the identity itself, so
// no clock is needed: the test takes a fraction of a second, and a spacing under four
// seconds, or over five, is not the document's.
func TestASaveOfPinsHoldsTheNextOffForFiveSeconds(t *testing.T) {
	dir := t.TempDir()
	path, _ := testRelay.Client(dir, "https://relay.example:1")
	f, _ := keys.Load(path)
	id, err := newIdentity(f, path, slog.New(&logged{}))
	if err != nil {
		t.Fatal(err)
	}
	next := keystest.NewRelay(t.TempDir())
	id.learn(answered(200, testRelay, next.Pin.String()))
	if id.unsaved.Load() {
		t.Fatal("the first change of pins was not saved")
	}
	id.mu.Lock()
	wait := time.Until(id.retryAt)
	id.mu.Unlock()
	if wait <= 4*time.Second || wait > 5*time.Second {
		t.Fatalf("the next save is held off for %v after a save, want 5 s (the document: at least five seconds apart)", wait)
	}
}

// An acknowledgement with a gap is reported at Error, and counted every time;
// the log line is let through once a minute, for a relay that says it with every
// acknowledgement must not set the size of the client's log.
func TestAGapInEveryAcknowledgementIsLoggedOnceAMinuteAndCountedEveryTime(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		req, err := wire.DecodeAppendRequest(body)
		if err != nil {
			t.Error(err)
			return
		}
		ack := wire.Ack{Accepted: uint64(req.Count), Gap: 7, FirstCentral: 1, LastCentral: uint64(req.Count), HWM: req.First + uint64(req.Count) - 1}
		out, err := wire.AppendAck(nil, &ack)
		if err != nil {
			t.Error(err)
			return
		}
		w.Write(out)
	})
	log := &logged{}
	c := dial(t, serveTLS(t, h), func(o *Options) { o.Logger = slog.New(log) })
	p := c.Topic(testTopic)
	const acks = 40
	for range acks {
		seq, err := p.Append([]byte("x"))
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Sync(context.Background(), seq); err != nil {
			t.Fatal(err)
		}
	}
	if got := p.Gaps(); got != acks {
		t.Fatalf("Gaps = %d, want %d: every gap is counted", got, acks)
	}
	if n := len(log.all()); n != 1 {
		t.Fatalf("%d log lines for %d acknowledgements with a gap within a minute, want 1", n, acks)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}
