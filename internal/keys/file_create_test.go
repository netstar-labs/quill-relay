package keys

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// A key file appears at its final name whole or not at all. A process that stops while
// the file is being made, as by a power cut before its contents are durable, used to
// leave an empty or short file there, which Create refused as existing and Load could
// not read, so that a Rotate run again to finish could not finish (decision 68).
func TestACrashWhileAKeyFileIsMadeLeavesNothingAtItsName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.key")
	var called bool
	beforePublish = func() {
		called = true
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the key file is at its final name before its contents are durable: %v", err)
		}
	}
	defer func() { beforePublish = func() {} }()
	f, err := Create(path, "https://relay.example:7443", nil)
	if err != nil {
		t.Fatal(err)
	}
	beforePublish = func() {}
	if !called {
		t.Fatal("the test never reached the point it examines")
	}
	got, err := Load(path)
	if err != nil || !got.Key.Equal(f.Key) || got.Relay != f.Relay {
		t.Fatalf("Load after Create: %+v, %v", got, err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v, %v", fi, err)
	}
	// Nothing is left beside it, and a second Create is refused as before.
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Fatalf("files left in the directory: %v", ents)
	}
	if _, err := Create(path, "", nil); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create over an existing key file: %v", err)
	}
	again, _ := Load(path)
	if !again.Key.Equal(f.Key) {
		t.Fatal("a key was overwritten")
	}
	// A dangling symlink at the name is refused too, and nothing is made through it.
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(filepath.Join(dir, "nowhere"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(link, "", nil); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create at a dangling symlink: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "nowhere")); err == nil {
		t.Fatal("Create wrote through a symlink")
	}
}
