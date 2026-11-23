package server

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A5-27: Close cuts the requests still in flight when the drain period is
// over, and the relay says so: one Warn line with how many were cut and how
// long it waited. A Close that has nothing to cut says nothing of the kind.
func TestCloseSaysWhenTheDrainExpiredAndWhatItCut(t *testing.T) {
	cfg := testConfig(t)
	cfg.drain = 200 * time.Millisecond
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelInfo}))
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	c := dialH1(t, addr, clientTLS)
	// The headers and half of the body: the request holds its place until the
	// rest arrives, which it never does.
	body := encoded(sid(1), 1, 1)
	head := fmt.Sprintf("POST %s HTTP/1.1\r\nHost: x\r\nTest-Principal: edge\r\nContent-Length: %d\r\n\r\n", appendPath(testTopic), len(body))
	if _, err := c.Write(append([]byte(head), body[:len(body)/2]...)); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		s.slots.mu.Lock()
		n := s.slots.total
		s.slots.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the request never took its place")
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var line string
	for l := range strings.SplitSeq(logged.String(), "\n") {
		if strings.Contains(l, "drain expired") {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("no line says the drain expired; the log is:\n%s", logged.String())
	}
	for _, want := range []string{"level=WARN", "cut=1", "drain=200ms"} {
		if !strings.Contains(line, want) {
			t.Errorf("the line %q lacks %q", line, want)
		}
	}
}

func TestCloseWithNothingInFlightDoesNotSayTheDrainExpired(t *testing.T) {
	cfg := testConfig(t)
	var logged keystest.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	s := start(t, cfg)
	serve(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logged.String(), "drain expired") {
		t.Fatalf("a clean Close said the drain expired:\n%s", logged.String())
	}
}
