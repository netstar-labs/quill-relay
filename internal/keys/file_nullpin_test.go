package keys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A null in "pins" decodes to the zero ID without ParseID being asked, so a key file
// with one used to load with a pin of small order, which can never be the relay's
// key and takes one of the two places. It is refused, as a pin written out as zeros
// is. Found by FuzzLoadKeyFile.
func TestAKeyFileWithANullPinIsRefused(t *testing.T) {
	key := strings.Repeat("ab", 32)
	for name, pins := range map[string]string{
		"null":           `[null]`,
		"a valid, null":  `["` + goldenPin + `",null]`,
		"the zero key":   `["` + strings.Repeat("00", 32) + `"]`,
		"the other form": `["` + "ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f" + `"]`,
	} {
		path := filepath.Join(t.TempDir(), "key")
		if err := os.WriteFile(path, []byte(`{"version":1,"key":"`+key+`","pins":`+pins+`}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if f, err := Load(path); err == nil {
			t.Errorf("%s: Load accepted pins %v", name, f.Pins)
		}
	}
}
