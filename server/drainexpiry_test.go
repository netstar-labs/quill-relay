package server

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// Close returns every error a log's final flush met, each naming its topic.
func TestCloseReturnsTheErrorsOfEveryLogsFinalFlush(t *testing.T) {
	cfg := testConfig(t)
	diskFull := errors.New("disk full")
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := openQuill(c)
		if err != nil {
			return nil, err
		}
		return failingClose{l, diskFull}, nil
	}
	cfg.Topics = append(cfg.Topics, topicNamed("audit"))
	s := start(t, cfg)
	err := s.Close()
	if !errors.Is(err, diskFull) {
		t.Fatalf("Close = %v, want the error of the final flush", err)
	}
	for _, name := range []string{testTopic, "audit"} {
		if want := "relay: topic " + name + ": "; !strings.Contains(err.Error(), want) {
			t.Errorf("Close = %q: it does not say %q", err, want)
		}
	}
	if err := s.Close(); err != nil {
		t.Errorf("a second Close = %v, want nil", err)
	}
}

// A read that is waiting when Close begins is answered at once, empty, and
// does not hold the stop for the rest of its wait or for the drain.
func TestCloseAnswersAWaitingReadAtOnce(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	addr, clientTLS := serve(t, s)
	c := dialH1(t, addr, clientTLS)
	// The log is empty, so the read waits for a record that does not come.
	if _, err := fmt.Fprintf(c, "GET %s/records?from=1&wait=10000 HTTP/1.1\r\nHost: x\r\nTest-Principal: p\r\n\r\n", base); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the read to wait", func() bool { return s.waiting.held() == 1 })
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("Close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return in 5 s: a read that waits for 10 s was not answered when it began")
	}
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatalf("the waiting read was not answered: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("the waiting read was answered %d, want an empty 200", resp.StatusCode)
	}
}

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
	// The request was cut with its connection: the client's read ends at once
	// with the connection closed, and not by its own deadline.
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("after the drain expired the connection was not cut: %v", err)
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
