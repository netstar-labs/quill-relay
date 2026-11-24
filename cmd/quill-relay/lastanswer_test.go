package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay that keeps answering 500 storage is retried, and the command, when its context
// ends, says what the relay last answered instead of only the context's error, which is
// all a network outage says too.
func TestAnAppendThatTheRelayDoesNotAcknowledgeNamesTheRelaysLastAnswer(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	var healed atomic.Bool
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !healed.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(wire.EncodeError(wire.ErrorBody{Code: "storage", Message: "the log could not be written"}))
			return
		}
		req, err := wire.DecodeAppendRequest(body)
		if err != nil {
			t.Errorf("malformed request: %v", err)
			return
		}
		out, _ := wire.AppendAck(nil, &wire.Ack{Accepted: uint64(req.Count), FirstCentral: 1, LastCentral: uint64(req.Count), HWM: req.First + uint64(req.Count) - 1})
		w.Write(out)
	}))
	ts.TLS = relay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	identity, _ := relay.Client(dir, ts.URL)

	// The command's own deadline ends its wait; the relay recovers just after, so that
	// the command's final attempt in Close does not wait for CloseTimeout.
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	go func() {
		<-ctx.Done()
		time.Sleep(20 * time.Millisecond)
		healed.Store(true)
	}()
	var out, errs bytes.Buffer
	exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, strings.NewReader("one\n"), &out, &errs)
	stderr := errs.String()
	t.Log("stderr:", stderr)
	if exit != exitError || out.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out.String(), stderr)
	}
	for _, want := range []string{"may or may not be stored", "context deadline exceeded", "(the relay's last answer: relay: 500 storage: the log could not be written)"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %q", want, stderr)
		}
	}
}
