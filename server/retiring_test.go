package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// retiringLines are the lines of the log that say a retiring key was used.
func retiringLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "retiring key in use") {
			out = append(out, l)
		}
	}
	return out
}

// A key in its grace period is served as before, and the relay says so once,
// the first time, so that an operator can tell a client is still on it.
func TestTheFirstUseOfARetiringKeyIsLoggedOnce(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	path, oldID := k.client("edge-07")
	oldCert := certOf(t, path)
	if err := client.Rotate(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	after, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	newID := keys.IDOf(after.Key)
	oldClient, newClient := k.http(oldCert, false), k.http(certOf(t, path), false)
	head := func(c *http.Client) int {
		status, _, _ := k.call(c, "GET", base+"/head", nil)
		return status
	}
	k.log.Reset()

	// The new key has no end: nothing to say about it.
	if head(newClient) != 200 {
		t.Fatal("the new key was refused")
	}
	if got := retiringLines(k.log.String()); len(got) != 0 {
		t.Fatalf("a key with no end was reported:\n%s", strings.Join(got, "\n"))
	}

	for range 3 {
		if head(oldClient) != 200 {
			t.Fatal("the retiring key was refused inside its grace period")
		}
	}
	got := retiringLines(k.log.String())
	if len(got) != 1 {
		t.Fatalf("three requests with the retiring key logged %d lines, want 1:\n%s", len(got), k.log.String())
	}
	ends := time.Unix(k.clock.Now().Unix()+int64(time.Hour/time.Second), 0).UTC().Format(time.RFC3339)
	for _, want := range []string{"level=INFO", "principal=edge-07", "key=" + oldID.String(), "expires=" + ends} {
		if !strings.Contains(got[0], want) {
			t.Errorf("the line lacks %q:\n%s", want, got[0])
		}
	}
	if strings.Contains(got[0], newID.String()) {
		t.Errorf("the line names the new key:\n%s", got[0])
	}

	// After the grace period the key is refused, and the refusal is the old one.
	k.clock.Advance(3600)
	if head(oldClient) != 401 {
		t.Fatal("the key worked after its grace period")
	}
	if n := len(retiringLines(k.log.String())); n != 1 {
		t.Fatalf("a refused key was reported as in use: %d lines", n)
	}
}
