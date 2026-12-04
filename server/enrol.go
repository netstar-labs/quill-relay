package server

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// tls13 reports whether the request arrived over TLS 1.3 (decision 46).
func tls13(r *http.Request) bool {
	return r.TLS != nil && r.TLS.Version >= tls.VersionTLS13
}

// wellFormed reports whether a request arrived over TLS 1.3 from a peer that
// proved it holds a usable key.
func wellFormed(r *http.Request) bool {
	if !tls13(r) {
		return false
	}
	_, err := keys.State(r.TLS)
	return err == nil
}

// source is the address a bound is counted against: an IPv4 address, or the
// /64 of an IPv6 address, which is what one host is usually given. An address
// that cannot be read is the zero Addr, so all such share one count.
func source(remote string) netip.Addr {
	ap, err := netip.ParseAddrPort(remote)
	if err != nil {
		return netip.Addr{}
	}
	addr := ap.Addr().Unmap()
	if addr.Is6() {
		p, _ := addr.Prefix(64)
		return p.Addr()
	}
	return addr
}

// attempts bounds the calls of /v1/enrol per minute: from one source address
// and in all. The minute is a fixed window.
type attempts struct {
	mu     sync.Mutex
	minute int64
	total  int
	byAddr map[netip.Addr]int // never more entries than the bound on total
}

// take counts one attempt, or returns the refusal of the bound that is full:
// 429 for the address's own, 503 for the relay's.
func (a *attempts) take(addr netip.Addr, now time.Time, perAddr, total int) *refusal {
	a.mu.Lock()
	defer a.mu.Unlock()
	if minute := now.Unix() / 60; minute != a.minute || a.byAddr == nil {
		a.minute, a.total, a.byAddr = minute, 0, map[netip.Addr]int{}
	}
	var ref *refusal
	switch {
	case a.byAddr[addr] >= perAddr:
		ref = refuse(http.StatusTooManyRequests, wire.CodeRateLimited, "more than %d enrolment attempts a minute from this address", perAddr)
		ref.bound = "limits.enrol_attempts_per_address"
		ref.cause = fmt.Errorf("enrolment attempts from this address have reached %d a minute", perAddr)
	case a.total >= total:
		ref = refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay is at its limit of %d enrolment attempts a minute", total)
		ref.bound = "limits.enrol_attempts"
		ref.cause = fmt.Errorf("enrolment attempts have reached %d a minute in all", total)
	default:
		a.byAddr[addr]++
		a.total++
		return nil
	}
	ref.retry = int(60 - now.Unix()%60)
	return ref
}

// rotationsPerMinute is how many rotations one principal may start in a
// minute. Each is a synchronous write of the bindings that every lookup waits
// behind, so it is bounded as enrolment is.
const rotationsPerMinute = 6

// rotations bounds the calls of /v1/keys/rotate per principal per minute. The
// minute is a fixed window.
type rotations struct {
	mu          sync.Mutex
	minute      int64
	byPrincipal map[string]int // only principals that were authenticated, and only this minute's
}

// take counts one rotation of principal, or returns the 429 that refuses it.
func (r *rotations) take(principal string, now time.Time) *refusal {
	r.mu.Lock()
	defer r.mu.Unlock()
	if minute := now.Unix() / 60; minute != r.minute || r.byPrincipal == nil {
		r.minute, r.byPrincipal = minute, map[string]int{}
	}
	if r.byPrincipal[principal] >= rotationsPerMinute {
		ref := refuse(http.StatusTooManyRequests, wire.CodeRateLimited, "more than %d key rotations a minute", rotationsPerMinute)
		ref.retry = int(60 - now.Unix()%60)
		return ref
	}
	r.byPrincipal[principal]++
	return nil
}

// handleEnrol redeems a one-time token: it binds the key the caller's
// handshake proved to the token's principal (decision 27). The caller has no
// principal yet. Every token that cannot be redeemed gets the same answer,
// whether it never existed, has expired or was spent, so the route tells
// nobody which tokens or principals exist.
func (s *Server) handleEnrol(c *call) error {
	lim := s.limits()
	addr := source(c.r.RemoteAddr)
	if ref := s.enrols.take(addr, s.cfg.now(), lim.EnrolAttemptsPerAddress, lim.EnrolAttempts); ref != nil {
		return ref
	}
	key, err := keys.State(c.r.TLS)
	if err != nil {
		return refuse(http.StatusUnauthorized, wire.CodeUnauthenticated, "no accepted credential")
	}
	refused := refuse(http.StatusForbidden, wire.CodeEnrolRefused, "enrolment refused")
	req, err := control[wire.EnrolRequest](c)
	if err != nil {
		return err
	}
	secret, err := keys.ParseSecret(req.Secret)
	if err != nil {
		return refused
	}
	bound, err := s.auth.store.Redeem(key, secret)
	switch {
	case errors.Is(err, keys.ErrRefused):
		// The log may say more than the answer does.
		refused.cause = errors.New("key " + key.String() + " from " + addr.String())
		return refused
	case errors.Is(err, keys.ErrUnavailable):
		return keysBusy(err)
	case err != nil:
		return errors.Join(errStorage, err)
	}
	s.log.Info("key enrolled", "principal", bound.Principal, "key", key.String(), "issued_by", bound.By, "addr", c.r.RemoteAddr)
	return c.json(wire.EnrolResponse{Principal: bound.Principal})
}

// keysBusy answers a change of the bindings that was not made because they
// could not be had in time (keys.ErrUnavailable: the file's lock is held past
// the store's wait, or the file cannot be read): 503 busy with a Retry-After, as
// a request whose key cannot be checked is answered, so that the client knows
// nothing was bound and its token is unspent.
func keysBusy(err error) *refusal {
	ref := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay cannot change keys now")
	ref.retry, ref.cause, ref.bound = retryBusy, err, boundKeyStore
	return ref
}

// handleRotate starts a key rotation for the caller: it answers with a secret
// that, redeemed at /v1/enrol over a connection made with a new key, binds
// that key to the caller's principal and retires the key this request was
// made with after the grace period. The new key is proved in that second
// handshake; this request names no key at all.
func (s *Server) handleRotate(c *call) error {
	if s.auth == nil {
		return refuse(http.StatusNotFound, wire.CodeUnknownRoute, "no such route")
	}
	old, err := keys.State(c.r.TLS)
	if err != nil {
		return refuse(http.StatusUnauthorized, wire.CodeUnauthenticated, "no accepted credential")
	}
	if ref := s.rotates.take(c.principal, s.cfg.now()); ref != nil {
		return ref
	}
	secret, err := s.auth.store.Issue(c.principal, "rotation of "+old.String(), rotateTTL, &old)
	switch {
	case errors.Is(err, keys.ErrRefused):
		// A key that is retiring, or has retired, does not start a rotation.
		refused := refuse(http.StatusForbidden, wire.CodeEnrolRefused, "rotation refused")
		refused.cause = errors.New("key " + old.String() + " is not a key that can be rotated")
		return refused
	case errors.Is(err, keys.ErrFull):
		return refuse(http.StatusTooManyRequests, wire.CodePrincipalBusy, "%v", err)
	case errors.Is(err, keys.ErrUnavailable):
		return keysBusy(err)
	case err != nil:
		return errors.Join(errStorage, err)
	}
	s.log.Info("key rotation started", "principal", c.principal, "key", old.String())
	grace := s.auth.cfg.Grace
	if grace == 0 {
		grace = DefaultGrace
	}
	return c.json(wire.RotateResponse{
		Secret:       secret.String(),
		Expires:      s.cfg.now().Add(rotateTTL).Unix(),
		GraceSeconds: int64(grace / time.Second),
	})
}
