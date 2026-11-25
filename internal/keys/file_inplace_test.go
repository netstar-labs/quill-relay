package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// A directory that cannot hold a hard link still gets a key file: Create makes it at
// its final name, readable by its owner only, whole, and leaves nothing beside it. A
// second Create is refused, and a name that is taken is never overwritten.
func TestCreateWhereTheDirectoryCannotHoldALink(t *testing.T) {
	var linked []string
	link = func(oldname, newname string) error {
		linked = append(linked, newname)
		return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: errors.ErrUnsupported}
	}
	defer func() { link = os.Link }()
	dir := t.TempDir()
	path := filepath.Join(dir, "client.key")
	f, err := Create(path, "https://relay.example:7443", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(linked) != 1 || linked[0] != path {
		t.Fatalf("the test did not take the path it means to: links tried to %v", linked)
	}
	got, err := Load(path)
	if err != nil || !got.Key.Equal(f.Key) || got.Relay != f.Relay {
		t.Fatalf("Load after Create: %+v, %v", got, err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v, %v", fi, err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Fatalf("files left in the directory: %v", ents)
	}
	// The fallback opens the name exclusively: a key file that is there is refused and
	// left as it was.
	if _, err := Create(path, "", nil); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create over an existing key file: %v", err)
	}
	if again, err := Load(path); err != nil || !again.Key.Equal(f.Key) {
		t.Fatalf("the key file after a refused Create: %+v, %v", again, err)
	}
	// So is a dangling symlink, and nothing is made through it.
	dangling := filepath.Join(dir, "link.key")
	if err := os.Symlink(filepath.Join(dir, "nowhere"), dangling); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dangling, "", nil); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create at a dangling symlink: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "nowhere")); err == nil {
		t.Fatal("Create wrote through a symlink")
	}
}

// createInPlace fails without making anything when the file cannot be opened, and
// never touches a file that is already at the name.
func TestCreateInPlaceRefusesWhatItCannotOpen(t *testing.T) {
	dir := t.TempDir()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data := File{Key: priv, Relay: "https://relay.example:7443"}.encode()
	if _, err := createInPlace(filepath.Join(dir, "missing", "k.key"), data, File{}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("createInPlace in a missing directory: %v", err)
	}
	taken := filepath.Join(dir, "taken.key")
	if err := os.WriteFile(taken, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := createInPlace(taken, data, File{}); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("createInPlace over a file: %v", err)
	}
	if b, _ := os.ReadFile(taken); string(b) != "mine" {
		t.Fatalf("a file that was there was changed: %q", b)
	}
}
