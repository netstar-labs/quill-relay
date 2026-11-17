package ship

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A failure to read the edge log's head at start-up is the edge's, and ends Run
// with that error. It was retried as "the relay did not take the records", and
// never surfaced: no retry against the relay changes the edge log. A relay that
// cannot be reached is still retried (TestEdgeRetentionAndTheShipper).
func TestAnEdgeLogErrorAtStartUpEndsRunAndIsNotRetriedAsARelayOutage(t *testing.T) {
	r := startRelay(t)
	dir := edgeDir(t)
	edge := openEdge(t, dir, quill.Config{})
	write(t, edge, "a", 10)
	edge.Close()
	var log keystest.Buffer
	s, err := Open(Config{Dir: dir, Client: dial(t, r.ts.URL), Topic: testTopic, Logger: slog.New(slog.NewTextHandler(&log, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := os.Remove(filepath.Join(dir, "quill.tail")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.reader.Head(); err == nil {
		t.Fatal("the edge log's head can still be read without quill.tail")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	begun := time.Now()
	err = s.Run(ctx)
	if err == nil || ctx.Err() != nil {
		t.Fatalf("Run = %v after %v: it kept retrying, %d retries\n%s", err, time.Since(begun), s.Stat().Retries, log.String())
	}
	if !errors.Is(err, quill.ErrNoLog) || !strings.Contains(err.Error(), "edge log") {
		t.Fatalf("Run = %v, want the edge log's error", err)
	}
	if s.Stat().Retries != 0 || strings.Contains(log.String(), "retrying") {
		t.Fatalf("the edge log's error was counted as a relay retry: %d\n%s", s.Stat().Retries, log.String())
	}
}
