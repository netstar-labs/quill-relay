package server

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// T26: a rotation that the relay has bound but whose new key could not be put into the
// key file says so, and says where the new key is. The key file is as it was and the
// working file is kept, so that running Rotate again finishes it.
func TestARotationThatCannotWriteTheKeyFileKeepsTheBoundKey(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	ctx := context.Background()
	path, _ := k.client("edge-07")
	before, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	// The relay has bound the new key, as after a Rotate that stopped before the move.
	bound, err := keys.Create(path+".new", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.operator().Bind(keys.IDOf(bound.Key), "edge-07", "test"); err != nil {
		t.Fatal(err)
	}
	// The key file cannot be updated: its lock file's name is a directory, so that the
	// lock cannot be taken, whoever runs the test.
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(path) // Rotate names the file where it really is
	if err != nil {
		t.Fatal(err)
	}
	err = client.Rotate(ctx, path)
	if err == nil || !strings.Contains(err.Error(), "the new key is bound, and still in "+real+".new") {
		t.Fatalf("Rotate with the key file locked out: %v", err)
	}
	if now, err := keys.Load(path); err != nil || !now.Key.Equal(before.Key) {
		t.Fatalf("the key file after the failed move: %+v, %v", now, err)
	}
	if kept, err := keys.Load(path + ".new"); err != nil || !kept.Key.Equal(bound.Key) {
		t.Fatalf("the new key was not kept in %s.new: %+v, %v", path, kept, err)
	}
	// Run again with the obstacle gone, the rotation finishes with the key it bound.
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := client.Rotate(ctx, path); err != nil {
		t.Fatalf("Rotate run again: %v", err)
	}
	if now, err := keys.Load(path); err != nil || !now.Key.Equal(bound.Key) || now.Relay != before.Relay {
		t.Fatalf("the key file after the rotation was finished: %+v, %v", now, err)
	}
	if !missing(path + ".new") {
		t.Fatal("the finished rotation left its working file")
	}
}

// T26: a rotation that cannot start leaves both files as they are and says why: the key
// file is not a key file, the working file is not, or the relay cannot be reached.
func TestARotationThatCannotStartChangesNothing(t *testing.T) {
	const down = "https://127.0.0.1:1" // nothing listens there
	ctx := context.Background()
	made := func(t *testing.T, relay string) string {
		// The key file pins a relay key, as an enrolled one does; nothing answers to it.
		pin, err := keys.Create(filepath.Join(t.TempDir(), "pin.key"), "", nil)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "edge.key")
		if _, err := keys.Create(path, relay, []keys.ID{keys.IDOf(pin.Key)}); err != nil {
			t.Fatal(err)
		}
		return path
	}
	snapshot := func(t *testing.T, dir string) map[string]string {
		ents, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".lock") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			files[e.Name()] = string(b)
		}
		return files
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T) string
		check func(error) bool
	}{
		{"the key file is not a key file", func(t *testing.T) string {
			path := made(t, down)
			if err := os.WriteFile(path, []byte("not a key file"), 0o600); err != nil {
				t.Fatal(err)
			}
			return path
		}, func(err error) bool { return strings.HasPrefix(err.Error(), "relay client: ") }},
		{"the working file is not a key file", func(t *testing.T) string {
			path := made(t, down)
			if err := os.WriteFile(path+".new", []byte("not a key file"), 0o600); err != nil {
				t.Fatal(err)
			}
			return path
		}, func(err error) bool { return strings.HasPrefix(err.Error(), "relay client: ") }},
		{"the relay is not https", func(t *testing.T) string { return made(t, "http://127.0.0.1:1") },
			func(err error) bool { return errors.Is(err, client.ErrInsecure) }},
		{"the relay cannot be reached", func(t *testing.T) string { return made(t, down) },
			func(err error) bool {
				var op *net.OpError
				return errors.As(err, &op) && op.Op == "dial"
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := tc.setup(t)
			dir := filepath.Dir(path)
			before := snapshot(t, dir)
			err := client.Rotate(ctx, path)
			if err == nil || !tc.check(err) {
				t.Fatalf("Rotate: %v", err)
			}
			after := snapshot(t, dir)
			// The working file Rotate makes for a new key may be there; no key file changed.
			for name, b := range before {
				if after[name] != b {
					t.Errorf("%s was changed by a rotation that did not start", name)
				}
			}
		})
	}
}
