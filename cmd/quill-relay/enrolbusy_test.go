package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A relay at its limit of enrolment attempts answers 503 busy with a Retry-After before it
// reads the token. The command says that the token is unspent and when to try again, leaves
// no key file, and exits as it does for any refusal.
func TestEnrolRefusedByTheRelaysBudgetSaysTheTokenIsUnspent(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "12")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write(wire.EncodeError(wire.ErrorBody{Code: wire.CodeBusy, Message: "the relay is at its limit of 1 enrolment attempts a minute"}))
	}))
	ts.TLS = relay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	secret, err := keys.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	token := keys.Token{Addr: strings.TrimPrefix(ts.URL, "https://"), Pin: relay.Pin, Secret: secret}.String()
	out := filepath.Join(dir, "edge.key")
	var stdout, stderr bytes.Buffer
	exit := run(context.Background(), []string{"enrol", "-out", out, "-"}, strings.NewReader(token+"\n"), &stdout, &stderr)
	t.Log("stderr:", stderr.String())
	if exit != exitError || stdout.Len() != 0 {
		t.Fatalf("exit %d, stdout %q", exit, stdout.String())
	}
	for _, want := range []string{"the token is unspent and can be tried again after 12 seconds", "relay: 503 busy"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr lacks %q", want)
		}
	}
	if strings.Contains(stderr.String(), "unknown") || strings.Contains(stderr.String(), "new token") {
		t.Errorf("stderr calls the outcome unknown or asks for a new token: %q", stderr.String())
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("the key file was kept")
	}
}
