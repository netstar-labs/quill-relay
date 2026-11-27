package client

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keys"
)

// Rotate probes the new key first, and goes on to ask the relay to rotate (which
// spends one of the principal's rotations of the minute) only when the relay
// answers that probe with a 401: the new key is not bound. Any other answer is no
// proof of that (a 503 is a relay that could not say), so Rotate returns it, asks
// for no rotation, and leaves the key file and its working file as they were.
func TestRotateStopsWhenTheProbeOfTheNewKeyFailsOtherwise(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusForbidden} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var stub controlStub
			ts := serveTLS(t, stub.handler(func(seen) (int, any) { return status, nil }))
			path := filepath.Join(t.TempDir(), "client.key")
			before, err := keys.Create(path, ts.URL, []keys.ID{testRelay.Pin})
			if err != nil {
				t.Fatal(err)
			}
			// A working file left by an interrupted run: the probe is made with the key in it.
			half, err := keys.Create(path+".new", ts.URL, []keys.ID{testRelay.Pin})
			if err != nil {
				t.Fatal(err)
			}

			err = Rotate(context.Background(), path)
			var se *StatusError
			if !errors.As(err, &se) || se.Status != status {
				t.Fatalf("Rotate = %v: want the probe's refusal, status %d", err, status)
			}
			for _, in := range stub.seen() {
				if in.path == "/v1/keys/rotate" || in.path == "/v1/enrol" {
					t.Errorf("the relay was sent %s %s after a probe answered %d: want no rotation asked", in.method, in.path, status)
				}
			}
			if now, err := keys.Load(path); err != nil || !now.Key.Equal(before.Key) {
				t.Errorf("a stopped rotation changed the key file: %v", err)
			}
			if now, err := keys.Load(path + ".new"); err != nil || !now.Key.Equal(half.Key) {
				t.Errorf("a stopped rotation changed its working file: %v", err)
			}
			if _, err := os.Stat(path + ".new"); err != nil {
				t.Errorf("working file: %v", err)
			}
		})
	}
}
