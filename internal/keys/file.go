package keys

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/netstar-labs/quill-relay/internal/atomicfile"
	"github.com/netstar-labs/quill-relay/internal/codec"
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

// readOwned reads a file that only its owner may read or write.
func readOwned(path string) ([]byte, error) {
	f, err := codec.OpenFile(path)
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
	b, err := codec.ReadLimited(f, codec.MaxFile)
	if errors.Is(err, codec.ErrTooLarge) {
		err = fmt.Errorf("%s is larger than %d bytes", path, codec.MaxFile)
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
	if err := codec.DecodeStrict(b, &j); err != nil {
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
	for _, p := range j.Pins {
		// A pin that is null is the zero ID, not an error: ID.UnmarshalText is not asked
		// about a null, so the refusal of a key of small order (ParseID) is made here too.
		if smallOrder(p) {
			return File{}, fmt.Errorf("key file %s: a pin that is null or a key of small order", path)
		}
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

// beforePublish is called, in tests, once the new file is durable under a temporary
// name and before it is given its own.
var beforePublish = func() {}

// link makes the hard link that Create publishes a key file with. It is os.Link,
// except in tests, which use it to stand for a directory that cannot hold a link.
var link = os.Link

// Create makes a new key and writes its file, readable by its owner only and
// synced before it returns. It fails if anything is already at path: a key is
// never overwritten.
//
// Create does not check pins: they must be what Load accepts (at most MaxPins,
// none null or of small order). Otherwise Create writes a file that Load
// refuses and that a second Create at path cannot replace, since a key is never
// overwritten. The keygen command and the client take their pins from ParseID,
// ParseToken or Load, which refuse them.
//
// The file is written and synced under a temporary name beside path and then linked
// to path, which fails if anything is there, so that a crash leaves nothing at path
// or the whole file, never an empty or short one that Create would refuse as existing
// and Load could not read. A crash leaves at most the temporary file, holding a key
// that was never given to anyone. Where the directory cannot hold a hard link, the
// file is made at path itself.
func Create(path, relay string, pins []ID) (File, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return File{}, err
	}
	f := File{Key: priv, Relay: relay, Pins: pins}
	data := f.encode()
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*") // mode 0600
	if err != nil {
		return File{}, fmt.Errorf("key file: %w", err)
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return File{}, fmt.Errorf("key file: %w", err)
	}
	beforePublish()
	err = link(tmp.Name(), path)
	os.Remove(tmp.Name())
	switch {
	case errors.Is(err, fs.ErrExist):
		return File{}, fmt.Errorf("key file: %w", &fs.PathError{Op: "open", Path: path, Err: fs.ErrExist})
	case err != nil:
		return createInPlace(path, data, f)
	}
	if err := atomicfile.SyncDir(filepath.Dir(path)); err != nil {
		os.Remove(path)
		return File{}, fmt.Errorf("key file: %w", err)
	}
	return f, nil
}

// createInPlace writes the file at path itself, for a directory that cannot hold a
// hard link.
func createInPlace(path string, data []byte, f File) (File, error) {
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return File{}, fmt.Errorf("key file: %w", err)
	}
	_, err = out.Write(data)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = atomicfile.SyncDir(filepath.Dir(path))
	}
	if err != nil {
		os.Remove(path)
		return File{}, fmt.Errorf("key file: %w", err)
	}
	return f, nil
}

// lockPoll is how often lockFileWithin retries a lock that is held.
const lockPoll = 5 * time.Millisecond

// lockFileWithin takes an exclusive flock on the lock file beside path,
// creating it if need be; closing the returned file releases the lock. It gives
// up when ctx is done, with ctx's error, so that a holder that never lets go
// cannot hold the caller with it. With a ctx that can end it tries the lock
// without blocking, and again every lockPoll; it tries once before it looks at
// ctx, so a free lock is taken even by a caller whose ctx is done. A ctx that
// cannot end waits as long as it takes.
func lockFileWithin(ctx context.Context, path string) (*os.File, error) {
	lock, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	how := syscall.LOCK_EX
	if ctx.Done() != nil {
		how |= syscall.LOCK_NB
	}
	for {
		err := syscall.Flock(int(lock.Fd()), how)
		if err == nil {
			return lock, nil
		}
		if how == syscall.LOCK_EX || err != syscall.EWOULDBLOCK {
			lock.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			lock.Close()
			return nil, ctx.Err()
		case <-time.After(lockPoll):
		}
	}
}

// Update changes the key file at path, which must exist: it reads the file,
// applies fn, and writes the result through a temporary file, synced and
// renamed, so that a crash leaves the old file or the new one. A lock file
// beside it keeps two processes that share the key from undoing each other's
// change. If fn returns an error, or changes nothing it reports by returning
// false, the file is left alone.
func Update(path string, fn func(f *File) (changed bool, err error)) error {
	return UpdateContext(context.Background(), path, fn)
}

// UpdateContext is Update, except that it stops waiting for the file's lock
// when ctx is done, and returns ctx's error. Once it holds the lock it does
// not look at ctx again: a change is made whole or not at all.
func UpdateContext(ctx context.Context, path string, fn func(f *File) (changed bool, err error)) error {
	// A key file may be a symlink. The change is made to the file it leads to, so that the
	// link stays and a program that reads the real path sees the change; renaming a new
	// file over the link would leave the target as it was. A link that leads nowhere, or
	// in a circle, is an error. Load then checks the target's mode.
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("key file: %w", err)
	}
	lock, err := lockFileWithin(ctx, path)
	if err != nil {
		return fmt.Errorf("key file: %w", err)
	}
	defer lock.Close() // which releases the lock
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
	return atomicfile.WriteFile(path, f.encode(), "")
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
	if !codec.DecodeHex(s[:], v) {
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

// otherVersion reports the version in a prefix of the form "qre<N>_", N one to
// four digits with no leading zero, and whether it is not 1. Only the digits
// are returned, never any of the rest of the token, which is a secret.
func otherVersion(s string) (string, bool) {
	rest, ok := strings.CutPrefix(s, "qre")
	if !ok {
		return "", false
	}
	n := 0
	for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
		n++
	}
	if n == 0 || n > 4 || rest[0] == '0' || n >= len(rest) || rest[n] != '_' {
		return "", false
	}
	return rest[:n], rest[:n] != "1"
}

// ParseToken reads a token. A token of another version is refused with an
// error that is ErrToken and names the version, as a key file of another
// version is.
func ParseToken(s string) (Token, error) {
	if len(s) > 1024 {
		return Token{}, ErrToken
	}
	if v, ok := otherVersion(s); ok {
		return Token{}, fmt.Errorf("%w: version %s, want 1", ErrToken, v)
	}
	if len(s) < len(tokenPrefix) || s[:len(tokenPrefix)] != tokenPrefix {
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
// that is an IPv4 address, an IPv6 address in brackets (with no zone), or a name
// of letters, digits, dots and hyphens. Nothing that could carry a path, a user
// or a second address gets through. Brackets hold an IPv6 address and nothing
// else, so that url.Parse("https://"+addr) takes the whole of addr as its host.
func ValidAddr(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || len(addr) > 300 {
		return false
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 || port[0] == '0' {
		return false
	}
	if addr[0] == '[' {
		ip, err := netip.ParseAddr(host)
		return err == nil && ip.Is6() && ip.Zone() == "" // a zone names an interface of one host, and does not survive a URL
	}
	for _, c := range []byte(host) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return false
		}
	}
	return true
}
