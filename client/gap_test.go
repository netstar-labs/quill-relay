package client

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// logged is a slog handler that keeps what it is given.
type logged struct {
	mu      sync.Mutex
	records []slog.Record
}

func (l *logged) Enabled(context.Context, slog.Level) bool { return true }
func (l *logged) Handle(_ context.Context, r slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.records = append(l.records, r)
	return nil
}
func (l *logged) WithAttrs([]slog.Attr) slog.Handler { return l }
func (l *logged) WithGroup(string) slog.Handler      { return l }

func (l *logged) all() []slog.Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]slog.Record(nil), l.records...)
}

// A Producer sends from the sequence after the last one acknowledged, so an
// acknowledgement with a gap says the relay's mark for the stream is below the
// first sequence sent: it lost sequences it had acknowledged before, or forgot
// the stream. The records in hand are acknowledged all the same; the Producer says
// so, loudly, and counts it.
func TestAProducerReportsAGapInAnAcknowledgement(t *testing.T) {
	var mu sync.Mutex
	gap := uint64(0)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		req, err := wire.DecodeAppendRequest(body)
		if err != nil {
			t.Error(err)
			return
		}
		mu.Lock()
		g := gap
		mu.Unlock()
		ack := wire.Ack{Accepted: uint64(req.Count), Gap: g, FirstCentral: 1, LastCentral: uint64(req.Count), HWM: req.First + uint64(req.Count) - 1}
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

	send := func(want uint64) {
		t.Helper()
		seq, err := p.Append([]byte("x"))
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Sync(context.Background(), seq); err != nil {
			t.Fatalf("Sync = %v: a gap must not change delivery", err)
		}
		if got := p.Gaps(); got != want {
			t.Fatalf("Gaps = %d, want %d", got, want)
		}
	}
	send(0)
	if n := len(log.all()); n != 0 {
		t.Fatalf("%d log lines for acknowledgements without a gap", n)
	}
	mu.Lock()
	gap = 7
	mu.Unlock()
	send(1)
	lines := log.all()
	if len(lines) != 1 || lines[0].Level != slog.LevelError {
		t.Fatalf("log lines %v, want one at Error", lines)
	}
	attrs := map[string]any{}
	lines[0].Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value.Any(); return true })
	if want := "the relay reports a gap before records of a producer's stream: records it acknowledged earlier may be missing: the relay lost them or forgot the stream"; lines[0].Message != want {
		t.Fatalf("message %q, want %q", lines[0].Message, want)
	}
	if attrs["topic"] != testTopic || attrs["gap"] != uint64(7) || attrs["before"] != uint64(2) || attrs["held_back"] != uint64(0) {
		t.Fatalf("attributes %v", attrs)
	}
	send(2)
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}
