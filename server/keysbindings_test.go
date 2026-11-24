package server

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Bindings reports the state of the store the relay authenticates against, so
// that what the operator's log says is what a request would be answered: a
// file the relay read and that is gone is an error and a 503, never "not found"
// and a 401 (decision 66).
func TestKeysBindingsSaysWhatARequestWouldFind(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)

	if found, bound, pending, err := k.auth.Bindings(); found || bound != 0 || pending != 0 || err != nil {
		t.Fatalf("Bindings before any file = %v, %d, %d, %v; want none, no error", found, bound, pending, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(k.root, ".relay")); len(entries) != 0 {
		t.Fatalf("Bindings made %v", entries)
	}

	path, _ := k.client("edge-07")
	k.token("edge-08", time.Hour)
	if found, bound, pending, err := k.auth.Bindings(); !found || bound != 1 || pending != 1 || err != nil {
		t.Fatalf("Bindings after an enrolment = %v, %d, %d, %v; want found, 1, 1", found, bound, pending, err)
	}
	c := k.http(certOf(t, path), false)
	if status, _, _ := k.call(c, "GET", base+"/head", nil); status == http.StatusServiceUnavailable || status == http.StatusUnauthorized {
		t.Fatalf("an enrolled client was refused with %d", status)
	}

	if err := os.Remove(filepath.Join(k.root, ".relay", "bindings")); err != nil {
		t.Fatal(err)
	}
	found, _, _, err := k.auth.Bindings()
	if found || err == nil {
		t.Fatalf("Bindings after the file was lost = found %v, %v; want an error", found, err)
	}
	if status, _, _ := k.call(c, "GET", base+"/head", nil); status != http.StatusServiceUnavailable {
		t.Fatalf("a request after the file was lost was answered %d, want 503, which is what Bindings says", status)
	}
}
