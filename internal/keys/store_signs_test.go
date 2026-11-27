package keys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/atomicfile"
)

// A store notices that the bindings file changed by three signs: it is not the
// file that was read (identity), or its size or its modification time is not what
// was read. Each sees a kind of change the other two miss, as an edit in place
// that keeps the size and is made within the clock's tick, or a file put in place
// of the old one with the old size and time. Each case changes exactly one sign,
// the others pinned with Chtimes, and the new principal must be seen.
func TestEachSignOfAnInPlaceEditOfTheBindingsFileIsSeenOnItsOwn(t *testing.T) {
	const old, same, longer = "edge-07", "edge-08", "edge-007"
	for _, tc := range []struct {
		name string
		edit func(t *testing.T, path string, before os.FileInfo)
	}{
		{"same file and size, new modification time", func(t *testing.T, path string, before os.FileInfo) {
			rewriteInPlace(t, path, same)
			pin(t, path, before.ModTime().Add(time.Second))
		}},
		{"same file and modification time, new size", func(t *testing.T, path string, before os.FileInfo) {
			rewriteInPlace(t, path, longer)
			pin(t, path, before.ModTime())
		}},
		{"same size and modification time, new file", func(t *testing.T, path string, before os.FileInfo) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// The store holds the old file open, so the new one cannot take its identity.
			if err := atomicfile.WriteFile(path, []byte(strings.ReplaceAll(string(data), old, same)), ""); err != nil {
				t.Fatal(err)
			}
			pin(t, path, before.ModTime())
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s := openStore(t, dir, newClock())
			_, k := newKey(t)
			if err := s.Bind(k, old, "op"); err != nil {
				t.Fatal(err)
			}
			wantBound(t, s, k, old) // the snapshot is taken
			path := filepath.Join(dir, "bindings")
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(t, path, before)

			after, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			changed := 0
			for _, differs := range []bool{!os.SameFile(before, after), before.Size() != after.Size(), !before.ModTime().Equal(after.ModTime())} {
				if differs {
					changed++
				}
			}
			if changed != 1 {
				t.Fatalf("the edit changed %d of the three signs (identity, size, modification time), want exactly 1", changed)
			}
			want := same
			if tc.name == "same file and modification time, new size" {
				want = longer
			}
			wantBound(t, s, k, want)
		})
	}
}

// rewriteInPlace writes the file's own inode, so that its identity is kept.
func rewriteInPlace(t *testing.T, path, principal string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "edge-07", principal)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func pin(t *testing.T, path string, mtime time.Time) {
	t.Helper()
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}
