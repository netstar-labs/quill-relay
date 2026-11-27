package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// readOnlyState makes the directory of the bindings file one that no file can be
// created in, so that the write of a change fails after the change was accepted,
// and returns the function that undoes it. The lock file exists already, as any
// verb leaves it, so that taking the lock still works.
func readOnlyState(t *testing.T, k *keyed) (restore func()) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only directory")
	}
	dir := filepath.Join(k.root, stateDir)
	restore = func() {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if f, err := os.CreateTemp(dir, "probe"); err == nil {
		f.Close()
		os.Remove(f.Name())
		restore()
		t.Skip("a read-only directory can still be written here")
	}
	return restore
}

// A bindings file that cannot be written is the relay's storage failing, so that
// enrolment and rotation answer 500 storage, never a 403 that tells the client
// its token is bad or a 200 that tells it a key is bound that is not. The token is
// not spent, and the same request succeeds once the file can be written.
func TestAnEnrolmentOrRotationThatCannotWriteTheBindingsIs500Storage(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	token, err := keys.ParseToken(k.token("edge-07", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	path, _ := k.client("edge-07")
	rotator := k.http(certOf(t, path), false)
	enrolling, _ := keystest.NewCert()
	enroller := k.http(enrolling, false)
	restore := readOnlyState(t, k)

	wantStorage := func(what string, status int, body []byte) {
		t.Helper()
		got, err := wire.DecodeError(body)
		if status != 500 || err != nil || got.Code != wire.CodeStorage {
			t.Fatalf("%s: %d %s; want 500 %s", what, status, body, wire.CodeStorage)
		}
	}
	status, _, body := k.call(enroller, "POST", "/v1/enrol", wire.EnrolRequest{Secret: token.Secret.String()})
	wantStorage("enrol", status, body)
	status, _, body = k.call(rotator, "POST", "/v1/keys/rotate", nil)
	wantStorage("rotate", status, body)

	restore()
	// Nothing was bound and no rotation was left waiting: the key bound by hand and
	// the token that was not spent are all the file holds.
	bindings, tokens, err := k.operator().List()
	if err != nil || len(bindings) != 1 || len(tokens) != 1 {
		t.Fatalf("after the failures: %d bindings, %d tokens, %v; want 1 and 1", len(bindings), len(tokens), err)
	}
	status, _, body = k.call(enroller, "POST", "/v1/enrol", wire.EnrolRequest{Secret: token.Secret.String()})
	if status != 200 {
		t.Fatalf("enrol once the file can be written: %d %s", status, body)
	}
	status, _, body = k.call(rotator, "POST", "/v1/keys/rotate", nil)
	if status != 200 {
		t.Fatalf("rotate once the file can be written: %d %s", status, body)
	}
}
