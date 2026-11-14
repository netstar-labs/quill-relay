package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
)

// Serve serves the relay's API on ln over TLS 1.3 until Close, and then
// returns nil. It has no plaintext mode, and its TLS configuration is the
// Keys' own (Keys.TLSConfig). At most Limits.Conns connections are kept, and
// Limits.ConnsPerAddress from one address; one that arrives beyond that is
// closed at once, and one that makes no authenticated request within
// Limits.AuthTimeout is closed then.
func (s *Server) Serve(ln net.Listener) error {
	cfg := s.cfg.tls
	if s.auth != nil {
		cfg = s.auth.TLSConfig()
	}
	if cfg == nil {
		return fmt.Errorf("%w: Serve needs the Keys authenticator, which has the relay's key", ErrConfig)
	}
	cfg = cfg.Clone()
	cfg.MinVersion = tls.VersionTLS13
	lim := s.limits()
	srv := &http.Server{
		Handler:           s.Handler(),
		TLSConfig:         cfg,
		ReadHeaderTimeout: lim.HeaderTimeout,
		ReadTimeout:       lim.ReadTimeout,
		WriteTimeout:      lim.WriteTimeout,
		IdleTimeout:       lim.IdleTimeout,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelDebug),
		// The handler finds its connection here, to tell it when a request
		// has been authenticated.
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			if tc, ok := c.(*tls.Conn); ok {
				c = tc.NetConn()
			}
			return context.WithValue(ctx, connKey{}, c)
		},
	}
	limited := &limitListener{
		Listener: ln, max: lim.Conns, perAddr: lim.ConnsPerAddress, authTimeout: lim.AuthTimeout,
		refused: &s.connsRefused, byAddr: map[netip.Addr]int{},
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errClosed
	}
	s.servers = append(s.servers, srv)
	s.listens = append(s.listens, limited)
	s.mu.Unlock()
	err := srv.ServeTLS(limited, "", "")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

type connKey struct{}

// limitListener closes every connection that arrives while max are open, or
// perAddr from its address, and every connection that goes authTimeout
// without an authenticated request.
type limitListener struct {
	net.Listener
	max, perAddr int
	authTimeout  time.Duration
	refused      *atomic.Uint64

	mu     sync.Mutex
	open   int
	byAddr map[netip.Addr]int
}

func (l *limitListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		src := source(c.RemoteAddr().String())
		l.mu.Lock()
		full := l.open >= l.max || l.byAddr[src] >= l.perAddr
		if !full {
			l.open++
			l.byAddr[src]++
		}
		l.mu.Unlock()
		if full {
			l.refused.Add(1)
			c.Close()
			continue
		}
		lc := &limitConn{Conn: c, l: l, src: src}
		// The timer's function must not read the field it is being assigned to.
		lc.unauthenticated = time.AfterFunc(l.authTimeout, func() { lc.end() })
		return lc, nil
	}
}

type limitConn struct {
	net.Conn
	l               *limitListener
	src             netip.Addr
	shown           atomic.Pointer[keys.ID] // the relay key this connection's handshake was answered with
	unauthenticated *time.Timer             // closes the connection unless a request is authenticated first
	once            sync.Once
}

// authenticated says a request on the connection named a principal.
func (c *limitConn) authenticated() { c.unauthenticated.Stop() }

func (c *limitConn) Close() error {
	c.unauthenticated.Stop()
	return c.end()
}

// end closes the connection and gives its place back, once.
func (c *limitConn) end() error {
	c.once.Do(func() {
		c.l.mu.Lock()
		c.l.open--
		if c.l.byAddr[c.src]--; c.l.byAddr[c.src] == 0 {
			delete(c.l.byAddr, c.src)
		}
		c.l.mu.Unlock()
	})
	return c.Conn.Close()
}

// fileLimit is the process's limit on open file descriptors.
func fileLimit() int {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil || lim.Cur > 1<<30 {
		return 1 << 30
	}
	return int(lim.Cur)
}

// budget lets one line through per key per minute, and counts the rest, so a
// client cannot fill the relay's log (review.md, "Refusals leave a trace").
type budget struct {
	mu   sync.Mutex
	last map[string]*budgetEntry
}

type budgetEntry struct {
	at   time.Time
	held uint64
}

// budgetKeys bounds the budget's own memory. Keys are (principal, kind), and
// principals are enrolled, so reaching it means something is wrong: the table
// is dropped and starts again.
const budgetKeys = 4096

// allow reports whether a line for key may be written at now, and how many
// were held back since the last one.
func (b *budget) allow(key string, now time.Time) (ok bool, held uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.last[key]
	if e == nil {
		if len(b.last) >= budgetKeys || b.last == nil {
			b.last = map[string]*budgetEntry{}
		}
		b.last[key] = &budgetEntry{at: now}
		return true, 0
	}
	if now.Sub(e.at) < time.Minute {
		e.held++
		return false, 0
	}
	held, e.at, e.held = e.held, now, 0
	return true, held
}

// notice logs one warning about principal under the budget.
func (s *Server) notice(principal, kind, msg string, args ...any) {
	if ok, held := s.budget.allow(principal+"\x00"+kind, s.cfg.now()); ok {
		s.log.Warn(msg, append([]any{"principal", principal, "kind", kind, "held_back", held}, args...)...)
	}
}

// refused counts a refusal and logs it under the budget.
func (s *Server) refused(principal string, r *refusal) {
	s.mu.Lock()
	s.refusals[r.body.Code]++
	s.mu.Unlock()
	s.notice(principal, r.body.Code, "request refused", "status", r.status, "cause", r.cause)
}
