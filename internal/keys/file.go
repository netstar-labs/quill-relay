package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// FileVersion is the version of the key file and of the bindings file.
const FileVersion = 1

// MaxPins is how many relay keys a client trusts at once: the one the relay
// uses and the one it has announced it will use next.
const MaxPins = 2

// File is a key file: a private key and, for a client, the relay it belongs
// to. The relay's own key file has no Relay and no Pins.
//
// A key file is created by Create and by nothing else. A file that is missing,
// or that anyone but its owner can read, is an error and never a reason to
// make a new key: a new key is a new identity.
type File struct {
	Key   ed25519.PrivateKey
	Relay string // "https://host:port", the relay this key is enrolled with
	Pins  []ID   // the relay keys this client accepts, at most MaxPins
}

// fileJSON is a key file on disk (docs/protocol.md, "Key file").
type fileJSON struct {
	Version int    `json:"version"`
	Key     string `json:"key"` // the 32-byte seed, 64 hex digits
	Relay   string `json:"relay,omitempty"`
	Pins    []ID   `json:"pins,omitempty"`
}

// decodeStrict reads one JSON value into v. It refuses an unknown field, a
// name that appears twice in one object, and anything after the value: these
// files decide who is trusted, and encoding/json would take the last of two
// values for one name without a word.
func decodeStrict(b []byte, v any) error {
	return jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true))
}

// maxFile bounds what is read of a key file or a bindings file.
const maxFile = 4 << 20

// readOwned reads a file that only its owner may read or write.
func readOwned(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s has mode %v: it must be a regular file that only its owner can read (chmod 600)", path, fi.Mode())
	}
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && len(b) > maxFile {
		err = fmt.Errorf("%s is larger than %d bytes", path, maxFile)
	}
	return b, err
}

// Load reads a key file.
func Load(path string) (File, error) {
	b, err := readOwned(path)
	if err != nil {
		return File{}, fmt.Errorf("key file: %w", err)
	}
	var j fileJSON
	if err := decodeStrict(b, &j); err != nil {
		return File{}, fmt.Errorf("key file %s: %w", path, err)
	}
	seed, err := hex.DecodeString(j.Key)
	switch {
	case j.Version != FileVersion:
		return File{}, fmt.Errorf("key file %s: version %d, want %d", path, j.Version, FileVersion)
	case err != nil || len(seed) != ed25519.SeedSize:
		return File{}, fmt.Errorf("key file %s: the key is not 64 hex digits", path)
	case len(j.Pins) > MaxPins:
		return File{}, fmt.Errorf("key file %s: %d pins, at most %d", path, len(j.Pins), MaxPins)
	}
	return File{Key: ed25519.NewKeyFromSeed(seed), Relay: j.Relay, Pins: j.Pins}, nil
}

func (f File) encode() []byte {
	b, err := json.MarshalIndent(fileJSON{Version: FileVersion, Key: hex.EncodeToString(f.Key.Seed()), Relay: f.Relay, Pins: f.Pins}, "", "  ")
	if err != nil {
		panic(err) // strings and fixed arrays: it cannot fail
	}
	return append(b, '\n')
}

// Create makes a new key and writes its file, readable by its owner only and
// synced before it returns. It fails if anything is already at path: a key is
// never overwritten.
func Create(path, relay string, pins []ID) (File, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return File{}, err
	}
	f := File{Key: priv, Relay: relay, Pins: pins}
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return File{}, fmt.Errorf("key file: %w", err)
	}
	_, err = out.Write(f.encode())
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = syncDir(filepath.Dir(path))
	}
	if err != nil {
		os.Remove(path)
		return File{}, fmt.Errorf("key file: %w", err)
	}
	return f, nil
}

// Update changes the key file at path, which must exist: it reads the file,
// applies fn, and writes the result through a temporary file, synced and
// renamed, so that a crash leaves the old file or the new one. A lock file
// beside it keeps two processes that share the key from undoing each other's
// change. If fn returns an error, or changes nothing it reports by returning
// false, the file is left alone.
func Update(path string, fn func(f *File) (changed bool, err error)) error {
	lock, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("key file: %w", err)
	}
	defer lock.Close() // which releases the lock
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("key file: %w", err)
	}
	f, err := Load(path)
	if err != nil {
		return err
	}
	if changed, err := fn(&f); err != nil || !changed {
		return err
	}
	if len(f.Pins) > MaxPins {
		return fmt.Errorf("key file %s: %d pins, at most %d", path, len(f.Pins), MaxPins)
	}
	return writeFile(path, f.encode())
}

// writeFile replaces the file at path with data, readable by its owner only:
// a temporary file beside it, synced, renamed over it, and the directory
// synced.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*") // mode 0600
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return syncDir(filepath.Dir(path))
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// Token is an enrolment token (decision 27): where the relay is, the relay's
// key, and a secret the relay will accept once. The holder checks the relay
// against Pin in the handshake, before it sends Secret.
type Token struct {
	Addr   string // "host:port"
	Pin    ID
	Secret Secret
}

// Secret is the part of a token that the relay knows only by its hash.
type Secret [32]byte

// NewSecret returns a random secret.
func NewSecret() (s Secret, err error) {
	_, err = rand.Read(s[:])
	return s, err
}

// Hash is what the relay stores of a secret: SHA-256, as 64 hex digits.
func (s Secret) Hash() string {
	sum := sha256.Sum256(s[:])
	return hex.EncodeToString(sum[:])
}

func (s Secret) String() string { return hex.EncodeToString(s[:]) }

// ParseSecret reads a secret from 64 hex digits.
func ParseSecret(v string) (s Secret, err error) {
	// The length first: hex.Decode panics on a source longer than its room.
	if len(v) != hex.EncodedLen(len(s)) {
		return Secret{}, errors.New("a secret is 64 hex digits")
	}
	if _, err := hex.Decode(s[:], []byte(v)); err != nil {
		return Secret{}, errors.New("a secret is 64 hex digits")
	}
	return s, nil
}

// tokenPrefix marks a token and its version.
const tokenPrefix = "qre1_"

// String is the token as it is handed to a client: the prefix, then
// unpadded base64url of pin, secret and address.
func (t Token) String() string {
	raw := append(append(t.Pin[:len(t.Pin):len(t.Pin)], t.Secret[:]...), t.Addr...)
	return tokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
}

// ErrToken reports a string that is not an enrolment token.
var ErrToken = errors.New("not an enrolment token")

// ParseToken reads a token.
func ParseToken(s string) (Token, error) {
	if len(s) < len(tokenPrefix) || s[:len(tokenPrefix)] != tokenPrefix || len(s) > 1024 {
		return Token{}, ErrToken
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(s[len(tokenPrefix):])
	if err != nil || len(raw) <= len(ID{})+len(Secret{}) {
		return Token{}, ErrToken
	}
	var t Token
	copy(t.Pin[:], raw)
	copy(t.Secret[:], raw[len(t.Pin):])
	t.Addr = string(raw[len(t.Pin)+len(t.Secret):])
	// One string per token: base64 decoding skips line breaks wherever they
	// are, so what was decoded is encoded again and compared.
	if smallOrder(t.Pin) || !ValidAddr(t.Addr) || t.String() != s {
		return Token{}, ErrToken
	}
	return t, nil
}

// ValidAddr reports whether addr is "host:port": a port number, and a host
// that is an IP address or a name of letters, digits, dots and hyphens.
// Nothing that could carry a path, a user or a second address gets through.
func ValidAddr(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || len(addr) > 300 {
		return false
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 || port[0] == '0' {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" // a zone names an interface of one host, and does not survive a URL
	}
	for _, c := range []byte(host) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return false
		}
	}
	return true
}
