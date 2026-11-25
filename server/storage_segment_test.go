package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncNewestSegment refuses a log directory that holds no segment file, so that a
// relay does not go on believing that an adopted tail it never flushed is durable:
// an empty directory, and one that holds only files that are not segments, are both
// errors that name the directory.
func TestSyncNewestSegmentWithNoSegmentIsAnError(t *testing.T) {
	dir := t.TempDir()
	check := func(what string) {
		t.Helper()
		err := syncNewestSegment(dir)
		if err == nil || !strings.Contains(err.Error(), "no segment file in "+dir) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	check("an empty directory")
	for _, name := range []string{"quill.tail", "0000000001.log.tmp", "000000001.log", "00000000001.log", "000000000a.log"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check("a directory of files that are not segments")
	// A directory that is not there has no segment either.
	if err := syncNewestSegment(filepath.Join(dir, "gone")); err == nil || !strings.Contains(err.Error(), "no segment file") {
		t.Fatalf("a missing directory: %v", err)
	}
	// With a segment beside them the same directory is synced.
	if err := os.WriteFile(filepath.Join(dir, "0000000001.log"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syncNewestSegment(dir); err != nil {
		t.Fatalf("a directory with a segment: %v", err)
	}
}
