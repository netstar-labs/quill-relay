package server

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A change of the bindings that cannot get the file's lock in time (an operator's
// command stopped while it holds it, or another change stalled on the disk) was
// not made: enrolment and rotation answer 503 busy with a Retry-After, as a
// request whose key cannot be checked does, and not 500 storage, after which a
// client cannot know whether its token was spent. Nothing is written, and the
// same requests succeed once the lock is let go.
func TestAnEnrolmentOrRotationThatCannotGetTheBindingsLockIs503Busy(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	token, err := keys.ParseToken(k.token("edge-07", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	path, _ := k.client("edge-07")
	rotator := k.http(certOf(t, path), false)
	enrolling, _ := keystest.NewCert()
	enroller := k.http(enrolling, false)

	// The lock an operator's command holds while it changes the file.
	held, err := os.OpenFile(filepath.Join(k.root, stateDir, "bindings.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := syscall.Flock(int(held.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}

	// Both at once, so that the test waits out the store's lock wait (5 s) once.
	type answered struct {
		what   string
		status int
		header http.Header
		body   []byte
		err    error
	}
	answers := make(chan answered, 2)
	send := func(what string, c *http.Client, path string, body []byte) {
		a := answered{what: what}
		var resp *http.Response
		if resp, a.err = c.Post("https://"+k.addr+path, "application/json", bytes.NewReader(body)); a.err == nil {
			a.status, a.header = resp.StatusCode, resp.Header
			a.body, a.err = io.ReadAll(resp.Body)
			resp.Body.Close()
		}
		answers <- a
	}
	go send("enrol", enroller, "/v1/enrol", wire.EncodeControl(wire.EnrolRequest{Secret: token.Secret.String()}))
	go send("rotate", rotator, "/v1/keys/rotate", nil)
	for range 2 {
		a := <-answers
		if a.err != nil {
			t.Fatalf("%s: %v", a.what, a.err)
		}
		got, err := wire.DecodeError(a.body)
		if a.status != http.StatusServiceUnavailable || err != nil || got.Code != wire.CodeBusy || a.header.Get("Retry-After") != "1" {
			t.Errorf("%s while the bindings are locked: %d %s, Retry-After %q; want 503 %s with Retry-After 1",
				a.what, a.status, a.body, a.header.Get("Retry-After"), wire.CodeBusy)
		}
	}
	if lines := linesOf(k.log, "request refused", "kind=busy", "bound=key_store"); len(lines) != 2 {
		t.Errorf("want two lines naming the key store:\n%s", k.log.String())
	}

	held.Close()
	// Nothing was bound and no rotation was left waiting: the key bound by hand and
	// the token that was not spent are all the file holds.
	bindings, tokens, err := k.operator().List()
	if err != nil || len(bindings) != 1 || len(tokens) != 1 {
		t.Fatalf("after the refusals: %d bindings, %d tokens, %v; want 1 and 1", len(bindings), len(tokens), err)
	}
	if status, _, body := k.call(enroller, "POST", "/v1/enrol", wire.EnrolRequest{Secret: token.Secret.String()}); status != 200 {
		t.Fatalf("enrol once the lock is let go: %d %s", status, body)
	}
	if status, _, body := k.call(rotator, "POST", "/v1/keys/rotate", nil); status != 200 {
		t.Fatalf("rotate once the lock is let go: %d %s", status, body)
	}
}
