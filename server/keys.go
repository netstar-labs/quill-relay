package server

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
)

// DefaultGrace is how long a client's old key keeps working after the client
// rotated to a new one.
const DefaultGrace = keys.DefaultGrace

// rotateTTL is how long a client has to redeem the secret a rotation gave it.
const rotateTTL = 5 * time.Minute

// KeysConfig configures a Keys.
type KeysConfig struct {
	// Root is the relay's root directory, the same as Config.Root. The key
	// bindings are in <Root>/.relay/bindings.
	Root string
	// KeyFile is the relay's key file, made by "quill-relay keygen". Its
	// public half is what clients pin.
	KeyFile string
	// NextKeyFile, if set, is the key the relay will use after this one. Its
	// public half is announced to every authenticated client, so that moving
	// to it later (Rekey) locks nobody out.
	NextKeyFile string
	// Grace is how long a client's old key works after a rotation (24 h).
	Grace time.Duration

	now func() time.Time // the clock; time.Now if nil
}

// Keys is the relay's Authenticator: mutual TLS in which each end is known by
// its Ed25519 key and by nothing else (decision 18). A client's principal is
// the one its key is bound to in the relay's bindings file, by enrolment with
// a one-time token or by hand (decision 27).
//
// A key is looked up on every request, after the handshake has proved the
// client holds it, and the bindings are read again whenever their file has
// been replaced: a revoked key is refused on every request that starts after the
// revocation; a request already admitted is not cut.
type Keys struct {
	cfg   KeysConfig
	store *keys.Store
	cur   atomic.Pointer[relayKey]

	retiring reported // the retiring keys whose first use was logged
}

// reported is a bounded memory of the keys a log line was written for: at most
// keys.MaxKeysPerPrincipal for each principal, the number of keys a principal
// can hold at once, the oldest forgotten first. A principal that rotates through
// more keys than that in the life of the process can have an old one reported
// again, which is a repeated line and not a lost one.
type reported struct {
	mu          sync.Mutex
	byPrincipal map[string][]keys.ID
}

// first reports whether key of principal was not reported yet, and remembers it.
func (r *reported) first(principal string, key keys.ID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	known := r.byPrincipal[principal]
	for _, k := range known {
		if k == key {
			return false
		}
	}
	if len(known) >= keys.MaxKeysPerPrincipal {
		known = known[1:]
	}
	if r.byPrincipal == nil {
		r.byPrincipal = map[string][]keys.ID{}
	}
	r.byPrincipal[principal] = append(known, key)
	return true
}

// relayKey is what Reload read from the key files.
type relayKey struct {
	cert tls.Certificate
	pin  keys.ID
	next string // the next key's public half, "" if there is none
}

// Check reports whether OpenKeys would accept the configuration, apart from
// reading the key files and opening the bindings.
func (cfg KeysConfig) Check() error {
	if cfg.Root == "" || cfg.KeyFile == "" || cfg.Grace < 0 {
		return fmt.Errorf("%w: Keys needs Root and KeyFile, and Grace must not be negative", ErrConfig)
	}
	return nil
}

// OpenKeys reads the relay's key and opens the bindings.
func OpenKeys(cfg KeysConfig) (*Keys, error) {
	if err := cfg.Check(); err != nil {
		return nil, err
	}
	store, err := keys.OpenStore(filepath.Join(cfg.Root, stateDir), cfg.Grace, cfg.now)
	if err != nil {
		return nil, err
	}
	k := &Keys{cfg: cfg, store: store}
	if err := k.Rekey(cfg.KeyFile, cfg.NextKeyFile); err != nil {
		store.Close()
		return nil, err
	}
	return k, nil
}

// Rekey reads the relay's key from keyFile and, if nextKeyFile is not empty,
// the key it will use next, and uses them from now on in place of KeyFile and
// NextKeyFile: connections made from then on are answered with the new key.
// If a file cannot be used, nothing changes.
//
// Changing the relay's key is two calls, far enough apart for every client to
// have made a request in between: first with the new key as the next one,
// which announces it; then with the new key as the key.
func (k *Keys) Rekey(keyFile, nextKeyFile string) error {
	f, err := keys.Load(keyFile)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrConfig, err)
	}
	rk := &relayKey{pin: keys.IDOf(f.Key)}
	if rk.cert, err = keys.Certificate(f.Key); err != nil {
		return err
	}
	if nextKeyFile != "" {
		next, err := keys.Load(nextKeyFile)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrConfig, err)
		}
		rk.next = keys.IDOf(next.Key).String()
	}
	k.cur.Store(rk)
	return nil
}

// announce returns what to put in Relay-Next-Pin on an answer over a
// connection that was shown the key shown, "" for nothing: the key the client
// should accept besides the one its connection proved. That is the relay's
// next key; or, for a connection made before the relay moved to its present
// key, the present key, without which the client could not connect again.
func (k *Keys) announce(shown *keys.ID) string {
	rk := k.cur.Load()
	if shown != nil && *shown != rk.pin {
		return rk.pin.String()
	}
	return rk.next
}

// Close releases the bindings file.
func (k *Keys) Close() { k.store.Close() }

// Bindings reports the bindings the relay authenticates against, as the next
// request would find them: whether a bindings file was found, how many keys
// are bound and how many tokens are waiting to be redeemed (what has expired
// is not counted), and why the bindings cannot be read, if they cannot.
//
// found is false for a relay that has never seen a bindings file, which starts
// with nobody enrolled and answers 401 to every key. A file that the relay read
// and that is gone is not "not found": err is set, every request is answered
// 503, and bound and pending are zero and mean nothing. Bindings reads the file when it has changed, as a request does,
// and opens, creates and writes nothing: it is for the operator's log, which
// must say what the relay itself would decide.
func (k *Keys) Bindings() (found bool, bound, pending int, err error) {
	return k.store.Status()
}

// Pin returns the relay's public key as 64 hex digits: what a client pins.
func (k *Keys) Pin() string { return k.cur.Load().pin.String() }

// ErrUnavailable is what an Authenticator's error wraps when it could not
// decide: the relay then answers 503, which a client retries, and not 401,
// which it would take as final.
var ErrUnavailable = errors.New("relay: authentication is unavailable")

// Authenticate returns the principal the request's TLS key is bound to.
func (k *Keys) Authenticate(r *http.Request) (string, error) {
	return k.authenticate(r, nil)
}

// authenticate is Authenticate. If log is not nil it also writes one Info line
// the first time in the life of this Keys that a retiring key (one a rotation
// gave an end to) authenticates: before its grace period is over, that is the
// only sign an operator can have that a client is still on its old key.
func (k *Keys) authenticate(r *http.Request, log *slog.Logger) (string, error) {
	key, err := keys.State(r.TLS)
	if err != nil {
		return "", err
	}
	b, ok, err := k.store.Find(key)
	switch {
	case err != nil:
		return "", fmt.Errorf("%w: %w", ErrUnavailable, err)
	case !ok:
		if p, ended := k.store.Ended(key); ended {
			return "", &keyEnded{principal: p, key: key}
		}
		return "", fmt.Errorf("the key %s is not enrolled", key)
	}
	if log != nil && b.Expires != 0 && k.retiring.first(b.Principal, key) {
		log.Info("retiring key in use", "principal", b.Principal, "key", key.String(),
			"expires", time.Unix(b.Expires, 0).UTC().Format(time.RFC3339))
	}
	return b.Principal, nil
}

// keyEnded is Authenticate's refusal of a key that was enrolled and has
// expired: the end of a rotation's grace. The client is told what any
// unenrolled key is told; the relay's log names the principal, so that the
// refusal is not lost among strangers' (see Server.Handler). It is not
// exported: it is for the relay's own log.
type keyEnded struct {
	principal string
	key       keys.ID
}

func (e *keyEnded) Error() string { return fmt.Sprintf("the key %s has expired", e.key) }

// TLSConfig returns the configuration Serve listens with: TLS 1.3 only, a
// client certificate required and judged by its shape alone, and no session
// tickets. An embedder that serves Handler itself must use it unchanged.
func (k *Keys) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			rk := k.cur.Load()
			// The connection remembers which key it was shown: see announce.
			if c, ok := hello.Conn.(*limitConn); ok {
				c.shown.Store(&rk.pin)
			}
			return &rk.cert, nil
		},
		// Any certificate, because the certificate is only a wrapper for a key
		// and no authority signed it. keys.WellFormed says why enrolment is
		// not checked in the handshake; Authenticate checks it after.
		ClientAuth:            tls.RequireAnyClientCert,
		VerifyPeerCertificate: keys.WellFormed,
		// A resumed session would skip the certificate exchange, and identity
		// here is exactly what that exchange proves, on this connection.
		SessionTicketsDisabled: true,
	}
}
