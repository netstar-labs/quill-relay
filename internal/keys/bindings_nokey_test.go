package keys

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A binding with no "key" decodes to the zero key, which is of small order and so
// is no key at all (ParseID refuses it when a file names it). Such a file is
// refused whole, as any other that this version did not write; found by
// FuzzOpenStore.
func TestABindingWithNoKeyIsRefused(t *testing.T) {
	zero := "0000000000000000000000000000000000000000000000000000000000000000"
	for name, content := range map[string]string{
		"no key":               `{"version":1,"bindings":[{"principal":"edge-07","at":1,"by":"op"}],"tokens":[]}`,
		"the zero key":         `{"version":1,"bindings":[{"key":"` + zero + `","principal":"edge-07","at":1,"by":"op"}],"tokens":[]}`,
		"a null key":           `{"version":1,"bindings":[{"key":null,"principal":"edge-07","at":1,"by":"op"}],"tokens":[]}`,
		"no key, the fuzz one": `{   "version": 1,   "bindings": [     {"principal": "0"}] } `,
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if s, err := OpenStore(dir, 0, nil); !errors.Is(err, ErrUnavailable) || s != nil {
			t.Errorf("%s: OpenStore = %v, %v; want ErrUnavailable", name, s, err)
		}
	}
}
