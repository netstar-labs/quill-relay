package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func names(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func TestWriteFileReplacesAndLeavesOnlyTheTarget(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		dir := t.TempDir()
		path := filepath.Join(dir, "f")
		tmp := ""
		if fixed {
			tmp = path + ".tmp"
		}
		for _, content := range []string{"first", "second, longer than the first", "3"} {
			if err := WriteFile(path, []byte(content), tmp); err != nil {
				t.Fatalf("fixed=%v: %v", fixed, err)
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != content {
				t.Fatalf("fixed=%v: read %q, %v; want %q", fixed, got, err, content)
			}
		}
		if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("fixed=%v: mode %v, %v; want 0600", fixed, fi.Mode(), err)
		}
		if n := names(t, dir); len(n) != 1 || n[0] != "f" {
			t.Fatalf("fixed=%v: directory holds %v, want only f", fixed, n)
		}
	}
}

func TestAStaleLongerTemporaryFileLeavesNoTail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	tmp := path + ".tmp"
	// A crash after the temporary file was synced and before the rename leaves it behind, complete.
	stale := make([]byte, 100)
	for i := range stale {
		stale[i] = 'x'
	}
	if err := os.WriteFile(tmp, stale, 0o600); err != nil {
		t.Fatal(err)
	}
	// The next write is shorter, so a tmp that is reused without being truncated would keep its tail.
	if err := WriteFile(path, []byte("abc"), tmp); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "abc" {
		t.Fatalf("read %d bytes %q, %v; want exactly abc", len(got), got, err)
	}
	if n := names(t, dir); len(n) != 1 || n[0] != "f" {
		t.Fatalf("directory holds %v, want only f", n)
	}
}

func TestWriteFileFailureLeavesTheOldFileAndNoTemporary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A directory at the target makes the rename fail after the temporary file is written.
	bad := filepath.Join(dir, "d")
	if err := os.MkdirAll(filepath.Join(bad, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, tmp := range []string{"", filepath.Join(dir, "fixed.tmp")} {
		if err := WriteFile(bad, []byte("new"), tmp); err == nil {
			t.Fatalf("tmp %q: renaming a file over a non-empty directory succeeded", tmp)
		}
		if n := names(t, dir); len(n) != 2 || n[0] != "d" || n[1] != "f" {
			t.Fatalf("tmp %q: directory holds %v, want d and f", tmp, n)
		}
	}
	if got, _ := os.ReadFile(path); string(got) != "old" {
		t.Fatalf("unrelated file changed: %q", got)
	}
}

func TestWriteFileKeepsTheNamedTemporaryName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	// A directory at the temporary name makes the open fail, as the checkpoint tests rely on.
	if err := os.Mkdir(path+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("x"), path+".tmp"); err == nil {
		t.Fatal("writing through a directory succeeded")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("target exists after a failed write: %v", err)
	}
}

func TestSyncDirFailsOnAMissingDirectory(t *testing.T) {
	if err := SyncDir(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("syncing a missing directory succeeded")
	}
	if err := SyncDir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
