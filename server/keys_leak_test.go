package server

import (
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// OpenKeys that cannot use the relay's key returns no Keys, so nothing can Close
// the bindings it opened: it must close them itself. The collector would close
// them in time, and is stopped here so that it cannot be what does.
func TestOpenKeysThatRefusesTheKeyLeavesNoDescriptorOpen(t *testing.T) {
	fds := func() int {
		es, err := os.ReadDir("/dev/fd")
		if err != nil {
			t.Skip("no /dev/fd to count descriptors with")
		}
		return len(es)
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	relay := keystest.NewRelay(dir)
	bad := filepath.Join(dir, "bad.key")
	if err := os.WriteFile(bad, []byte("not a key file"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A key file that is there and cannot be read is not what Check refuses, so
	// that the bindings are opened first. They hold a file to keep open once a token
	// has been issued.
	op, err := keys.OpenStore(filepath.Join(root, stateDir), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := op.Issue("edge-07", "operator", time.Hour, nil); err != nil {
		t.Fatal(err)
	}
	op.Close()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	before := fds()
	for range 300 {
		for _, kc := range []KeysConfig{{Root: root, KeyFile: bad}, {Root: root, KeyFile: relay.KeyFile, NextKeyFile: bad}} {
			if k, err := OpenKeys(kc); !errors.Is(err, ErrConfig) {
				if err == nil {
					k.Close()
				}
				t.Fatalf("OpenKeys with a key file that is not one: %v", err)
			}
		}
	}
	if after := fds(); after > before+10 {
		t.Fatalf("%d descriptors open before 600 refusals and %d after: OpenKeys leaves the bindings it opened open", before, after)
	}
}
