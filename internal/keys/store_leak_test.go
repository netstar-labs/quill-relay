package keys

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

// OpenStore that refuses the bindings file returns no Store, so nothing can Close
// the file it opened to read it: it must close it itself. Under a loop of refusals
// (the fuzz target) the descriptors used to pile up until the collector ran, and the
// system's table of open files filled.
func TestOpenStoreThatRefusesTheFileLeavesNoDescriptorOpen(t *testing.T) {
	fds := func() int {
		es, err := os.ReadDir("/dev/fd")
		if err != nil {
			t.Skip("no /dev/fd to count descriptors with")
		}
		return len(es)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte(`{"version":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	defer debug.SetGCPercent(debug.SetGCPercent(-1)) // so that the collector cannot be what closes them
	before := fds()
	for range 300 {
		if s, err := OpenStore(dir, 0, nil); err == nil {
			s.Close()
			t.Fatal("OpenStore accepted a bindings file of version 9")
		}
	}
	if after := fds(); after > before+10 {
		t.Fatalf("%d descriptors open before 300 refusals and %d after: OpenStore leaves the file it refused open", before, after)
	}
}
