package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// ErrPin reports a relay whose key is not one the client's key file pins. The
// client sent it nothing.
var ErrPin = errors.New("relay client: the relay's key is not pinned")

// ErrEnrolUnknown reports an enrolment whose outcome is not known: the relay
// may have bound the key, and the client could not find out. Enrol keeps the
// key file then.
var ErrEnrolUnknown = errors.New("relay client: the outcome of the enrolment is unknown")

// identity is a client's key and the relay keys it accepts, from a key file.
type identity struct {
	path string // the key file, "" if changes to the pins are not to be saved
	cert tls.Certificate
	log  *slog.Logger

	pins atomic.Pointer[[]keys.ID]
	mu   sync.Mutex // one change to the pins at a time; guards retryAt
	// unsaved is set when the pins in memory are not yet in the key file, because
	// the file's lock was held too long, the write failed, or the last save was
	// too recent. The next 200 saves them, once retryAt has passed.
	unsaved atomic.Bool
	retryAt time.Time
	retry   time.Duration // how long after a save, done or failed, the next may be tried
}

const (
	// saveWait is the longest a request waits for the key file's lock to save a
	// change of pins: the holder may be another process, such as a Rotate that
	// hung, and no request may wait on it for long. The pins are kept in memory
	// meanwhile.
	saveWait = 200 * time.Millisecond
	// saveRetry is how long after a save the next is tried, so that a lock that
	// stays held costs one request in saveRetry saveWait, not all, and a relay
	// that changes the pins with every answer causes one durable rewrite of the
	// key file in saveRetry, not one per request. A change of pins that is held
	// back is in memory at once and in the file with the first answer after it.
	saveRetry = 5 * time.Second
)

func newIdentity(f keys.File, path string, log *slog.Logger) (*identity, error) {
	if len(f.Pins) == 0 {
		return nil, fmt.Errorf("%w: the key file pins no relay key", ErrConfig)
	}
	cert, err := keys.Certificate(f.Key)
	if err != nil {
		return nil, err
	}
	id := &identity{path: path, cert: cert, log: log, retry: saveRetry}
	id.pins.Store(&f.Pins)
	return id, nil
}

// tlsConfig is how the client talks to the relay: TLS 1.3, presenting its own
// key, and accepting the relay by its key alone.
func (id *identity) tlsConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return &id.cert, nil
		},
		// The relay's certificate is a wrapper for its key and no authority
		// signed it, so there is no chain and no name to verify. verify is the
		// whole decision: the key must be pinned. TLS itself then checks that
		// the relay holds that key, before anything is sent.
		InsecureSkipVerify:    true, // tls-exception: #1 the relay is pinned by its key (docs/audits/reference/tls-exceptions.md)
		VerifyPeerCertificate: id.verify,
	}
}

// verify accepts the relay if its key is pinned. A client pins keys it was
// given, so refusing here tells a stranger nothing it did not already know.
func (id *identity) verify(rawCerts [][]byte, _ [][]*x509.Certificate) error {
	key, err := keys.PeerKey(rawCerts)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPin, err)
	}
	if !slices.Contains(*id.pins.Load(), key) {
		return fmt.Errorf("%w: it showed %s", ErrPin, key)
	}
	return nil
}

// learn keeps the pins in step with the relay (docs/protocol.md, "Keys"). After
// an answer to an authenticated request the client accepts exactly two keys:
// the one the relay proved on that connection, and the one it announced as its
// next, if any. The change is written to the key file, so that a client
// restarted after the relay moved to its next key still knows it. The pins
// take effect in memory at once; saving them waits at most saveWait for the key
// file's lock, and a save that did not happen is tried again with a later answer.
// Saves are at least saveRetry apart, whether or not the last one worked.
func (id *identity) learn(resp *http.Response) {
	if resp.StatusCode != http.StatusOK {
		return // an answer that may not have come from past authentication announces nothing
	}
	used, err := keys.State(resp.TLS)
	if err != nil {
		return
	}
	want := []keys.ID{used}
	if next, err := keys.ParseID(resp.Header.Get(wire.NextPinHeader)); err == nil && next != used {
		want = append(want, next)
	}
	if slices.Equal(*id.pins.Load(), want) && !id.unsaved.Load() {
		return
	}
	id.mu.Lock()
	defer id.mu.Unlock()
	if !slices.Equal(*id.pins.Load(), want) {
		id.pins.Store(&want)
		id.unsaved.Store(id.path != "")
	}
	if !id.unsaved.Load() || time.Now().Before(id.retryAt) {
		return
	}
	ctx := context.Background()
	if resp.Request != nil {
		ctx = resp.Request.Context() // a request that is over does not wait at all
	}
	ctx, cancel := context.WithTimeout(ctx, saveWait)
	defer cancel()
	err = keys.UpdateContext(ctx, id.path, func(f *keys.File) (bool, error) {
		if slices.Equal(f.Pins, want) {
			return false, nil
		}
		f.Pins = want
		return true, nil
	})
	id.retryAt = time.Now().Add(id.retry)
	if err != nil {
		// Not fatal now, but it will be after a restart once the relay has moved on.
		id.log.Error("the relay's keys changed and the key file could not be updated", "file", id.path, "pins", want, "err", err)
		return
	}
	id.unsaved.Store(false)
	id.log.Info("the relay's keys changed; the key file was updated", "file", id.path, "pins", want)
}

// Enrol redeems a one-time enrolment token (decision 27): it makes a new key,
// writes the key file at path, and has the relay bind the key to the token's
// principal, which it returns. The file must not exist: a key is never
// overwritten.
//
// The token names the relay's key. Enrol checks the relay against it in the
// TLS handshake and sends the token's secret only after that, so a token
// taken to the wrong host gives nothing away. If the relay refuses with a 4xx
// status, or the request was never sent (the connection was not made, or the
// TLS handshake failed before any of the request was written), the key file is
// removed again. If the relay answers 503 with its code busy and a Retry-After,
// it refused before it bound anything: the key file is removed, nothing is
// probed, and the error says that the token is unspent and when to try it again.
// If the relay answers any other 5xx, or its answer is lost, the relay
// may have bound the key all the same, so Enrol asks the relay whether the key
// is now known: if it is, it returns "" and no error. If it cannot find out, it
// keeps the key file and returns an error that is ErrEnrolUnknown. The file is
// never overwritten, so it must be removed before enrolling again.
func Enrol(ctx context.Context, token, path string) (principal string, err error) {
	t, err := keys.ParseToken(token)
	if err != nil {
		return "", fmt.Errorf("relay client: %w", err)
	}
	f, err := keys.Create(path, "https://"+t.Addr, []keys.ID{t.Pin})
	if err != nil {
		return "", fmt.Errorf("relay client: %w", err)
	}
	c, err := dialWith(Options{}, f, "")
	if err != nil {
		os.Remove(path)
		return "", err
	}
	defer c.Close()
	// A failure inside the TLS handshake is a request that was never sent, with one
	// condition: that nothing of the request was written, on this connection or any other
	// the transport tried. Where that cannot be told, the file is kept.
	var handshakeFailed, written atomic.Bool
	wrote := func() { written.Store(true) }
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err != nil {
				handshakeFailed.Store(true)
			}
		},
		WroteHeaders:         wrote,
		WroteRequest:         func(httptrace.WroteRequestInfo) { wrote() },
		GotFirstResponseByte: wrote,
	})
	resp, err := redeem(ctx, c, t.Secret)
	var refused *StatusError
	switch {
	case err == nil:
		return resp.Principal, nil
	case errors.As(err, &refused) && refused.Status >= 400 && refused.Status < 500, unsent(err), handshakeFailed.Load() && !written.Load():
		// Refused before anything was bound, or never sent.
		os.Remove(path)
		return "", err
	case errors.As(err, &refused) && refused.notProcessed():
		// The relay's own 503 busy, with the time to try again: its budget or its shutdown
		// refused the request before the token was read, and nothing was bound.
		os.Remove(path)
		return "", fmt.Errorf("relay client: the relay did not process the enrolment, so the token is unspent and can be tried again after %d seconds (%w)",
			int((refused.RetryAfter+time.Second-1)/time.Second), err)
	}
	// A 5xx or no answer. The relay may have bound the key all the same.
	if _, probe := c.Topics(); probe == nil {
		return "", nil
	}
	return "", fmt.Errorf("%w: the relay may hold the key in %s (%w); run Topics with it, or `enrol list` on the relay, to see whether it does, then remove the file or enrol again with a new token",
		ErrEnrolUnknown, path, err)
}

// notProcessed reports whether the refusal is the relay's own 503 busy with a
// Retry-After: the relay answers so only before it has read the request, or
// when its key bindings could not be changed, and never after it has bound a
// key. The code and the header tell it from any other 5xx, which may follow a
// binding; the status alone does not.
func (e *StatusError) notProcessed() bool {
	return e.Status == http.StatusServiceUnavailable && e.Code == wire.CodeBusy && e.RetryAfter > 0
}

// unsent reports whether err shows that the enrolment request never reached
// the relay: the connection was not made, or the relay's key was not pinned.
func unsent(err error) bool {
	var op *net.OpError
	return errors.Is(err, ErrPin) || errors.As(err, &op) && op.Op == "dial"
}

func redeem(ctx context.Context, c *Client, secret keys.Secret) (wire.EnrolResponse, error) {
	return control[wire.EnrolResponse](c, ctx, http.MethodPost, "/v1/enrol", nil, "", wire.EnrolRequest{Secret: secret.String()})
}

// Rotate replaces the key in the key file at path with a new one, which the
// relay binds to the same principal. The old key keeps working for the
// relay's grace period, so that processes still running with it have time to
// restart.
//
// The new key is first written beside the key file, as path + ".new", and
// moved into it only once the relay has bound it. A Rotate that was
// interrupted is finished by running it again.
func Rotate(ctx context.Context, path string) error {
	// A key file that is a symlink is rotated where it really is: path + ".new" is made
	// beside the file it leads to, and that file takes the new key, so the link survives.
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("relay client: key file: %w", err)
	}
	old, err := keys.Load(path)
	if err != nil {
		return fmt.Errorf("relay client: %w", err)
	}
	next, err := keys.Load(path + ".new")
	if errors.Is(err, os.ErrNotExist) {
		next, err = keys.Create(path+".new", old.Relay, old.Pins)
	}
	if err != nil {
		return fmt.Errorf("relay client: %w", err)
	}
	next.Relay, next.Pins = old.Relay, old.Pins
	with, err := dialWith(Options{}, next, "")
	if err != nil {
		return err
	}
	defer with.Close()
	// An interrupted Rotate may have bound the new key already.
	if _, err := with.Topics(); err != nil {
		var refused *StatusError
		if !errors.As(err, &refused) || refused.Status != http.StatusUnauthorized {
			return err
		}
		c, err := dialWith(Options{}, old, "")
		if err != nil {
			return err
		}
		defer c.Close()
		r, err := control[wire.RotateResponse](c, ctx, http.MethodPost, "/v1/keys/rotate", nil, "", nil)
		if err != nil {
			return err
		}
		secret, err := keys.ParseSecret(r.Secret)
		if err != nil {
			return unusable(err)
		}
		if _, err := redeem(ctx, with, secret); err != nil {
			return err
		}
	}
	err = keys.Update(path, func(f *keys.File) (bool, error) {
		f.Key = next.Key
		return true, nil
	})
	if err != nil {
		return fmt.Errorf("relay client: the new key is bound, and still in %s.new: %w", path, err)
	}
	return os.Remove(path + ".new")
}
