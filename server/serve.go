package server

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Serve serves the relay's API on ln over TLS 1.3 until Close, and then
// returns nil. It has no plaintext mode: tlsConfig is required, and its
// MinVersion is raised to TLS 1.3. At most Limits.Conns connections are kept;
// one that arrives beyond that is closed at once.
func (s *Server) Serve(ln net.Listener, tlsConfig *tls.Config) error {
	if tlsConfig == nil {
		return fmt.Errorf("%w: Serve needs a TLS configuration", ErrConfig)
	}
	cfg := tlsConfig.Clone()
	cfg.MinVersion = tls.VersionTLS13
	lim := &s.cfg.Limits
	srv := &http.Server{
		Handler:           s.Handler(),
		TLSConfig:         cfg,
		ReadHeaderTimeout: lim.HeaderTimeout,
		ReadTimeout:       lim.ReadTimeout,
		WriteTimeout:      lim.WriteTimeout,
		IdleTimeout:       lim.IdleTimeout,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelDebug),
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errClosed
	}
	s.servers = append(s.servers, srv)
	s.mu.Unlock()
	err := srv.ServeTLS(&limitListener{Listener: ln, max: int64(lim.Conns), refused: &s.connsRefused}, "", "")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// limitListener closes every connection that arrives while max are open.
type limitListener struct {
	net.Listener
	max     int64
	open    atomic.Int64
	refused *atomic.Uint64
}

func (l *limitListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if l.open.Add(1) > l.max {
			l.open.Add(-1)
			l.refused.Add(1)
			c.Close()
			continue
		}
		return &limitConn{Conn: c, l: l}, nil
	}
}

type limitConn struct {
	net.Conn
	l    *limitListener
	once sync.Once
}

func (c *limitConn) Close() error {
	c.once.Do(func() { c.l.open.Add(-1) })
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
