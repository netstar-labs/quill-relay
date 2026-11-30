package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Serve serves the relay's API on ln over TLS 1.3 until Close, and then
// returns nil, also when Close came first. It closes ln when it returns after serving or
// after a Close that came first. It has no plaintext mode, and its TLS configuration is the
// Keys' own (Keys.TLSConfig). At most Limits.Conns connections are kept, and
// Limits.ConnsPerAddress from one address; one that arrives beyond that is
// closed at once, and one that makes no authenticated request within
// Limits.AuthTimeout is closed then; one that sends nothing (before or after
// the handshake) or never finishes its headers is closed at the shorter of
// Limits.HeaderTimeout (10 s by default) and Limits.AuthTimeout, so at 10 s
// with the defaults.
func (s *Server) Serve(ln net.Listener) error {
	cfg := s.cfg.tls
	if s.auth != nil {
		cfg = s.auth.TLSConfig()
	}
	if cfg == nil {
		// ln is closed, as it is whenever Serve returns after being given it.
		if ln != nil {
			ln.Close()
		}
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
		ErrorLog:          log.New(serverLog{s}, "", 0),
		// The handler finds its connection here, to tell it when a request
		// has been authenticated. ServeTLS hands it a *tls.Conn, always.
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			return context.WithValue(ctx, connKey{}, c.(*tls.Conn).NetConn())
		},
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		// Close came first, as when a stop is requested before Serve has run: that is the
		// end Serve promises, not a failure. ln is closed, as when Serve returns after serving.
		ln.Close()
		return nil
	}
	// The listener's limits are read here, under s.mu, and not with the server's above:
	// Reload stores the limits and then copies s.listens under s.mu, so a listener
	// registered before that copy is updated by it and one registered after it reads
	// what was stored. Read earlier, a listener registered between the two kept stale limits.
	cur := s.limits()
	limited := &limitListener{
		Listener: ln, max: cur.Conns, perAddr: cur.ConnsPerAddress, authTimeout: cur.AuthTimeout,
		refused: &s.connsRefused, byAddr: map[netip.Addr]int{}, warn: s.connNotice,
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
	warn         func(msg string, src netip.Addr, bound string) // says a connection was closed by a bound; nil says nothing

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
		bound := ""
		if l.open >= l.max {
			bound = "limits.conns"
		} else if l.byAddr[src] >= l.perAddr {
			bound = "limits.conns_per_address"
		}
		full := bound != ""
		authTimeout := l.authTimeout // under the lock: Reload writes it there
		if !full {
			l.open++
			l.byAddr[src]++
		}
		l.mu.Unlock()
		if full {
			l.refused.Add(1)
			c.Close()
			if l.warn != nil {
				l.warn("connection refused", src, bound)
			}
			continue
		}
		lc := &limitConn{Conn: c, l: l, src: src}
		// The timer's function must not read the field it is being assigned to.
		lc.unauthenticated = time.AfterFunc(authTimeout, lc.timedOut)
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
	c.release()
	return c.Conn.Close()
}

// release gives the connection's place back, and reports whether this call was the one that did.
func (c *limitConn) release() (first bool) {
	c.once.Do(func() {
		first = true
		c.l.mu.Lock()
		c.l.open--
		if c.l.byAddr[c.src]--; c.l.byAddr[c.src] == 0 {
			delete(c.l.byAddr, c.src)
		}
		c.l.mu.Unlock()
	})
	return first
}

// timedOut closes a connection that made no authenticated request in time. It says so
// unless the connection was already closed, as when the timer fired as the peer left.
func (c *limitConn) timedOut() {
	if c.release() && c.l.warn != nil {
		c.l.warn("connection closed", c.src, "limits.auth_timeout")
	}
	c.Conn.Close()
}

// fileLimit is the process's limit on open file descriptors.
func fileLimit() int {
	var lim syscall.Rlimit
	err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim)
	return limitFrom(uint64(lim.Cur), err)
}

// limitFrom is fileLimit's answer for what Getrlimit returned: a soft limit that is
// unknown, or is infinite or larger than 1<<30 (RLIM_INFINITY is the largest uint64, which
// as an int is -1), counts as 1<<30.
func limitFrom(cur uint64, err error) int {
	if err != nil || cur > 1<<30 {
		return 1 << 30
	}
	return int(cur)
}

// notice logs one warning about principal under the budget: one line per
// (principal, kind) per minute (a refusal also by its bound), so a client cannot fill the relay's log
// (review.md, "Refusals leave a trace"). Principals are enrolled, so the
// budget's key bound is not reached in normal running.
func (s *Server) notice(principal, kind, msg string, args ...any) {
	s.noticeUnder(principal+"\x00"+kind, principal, kind, msg, args...)
}

// noticeUnder is notice under a budget key of the caller's: a kind that several bounds answer to has one
// line a minute for each.
func (s *Server) noticeUnder(key, principal, kind, msg string, args ...any) {
	if ok, held := s.budget.Allow(key, s.cfg.now()); ok {
		s.log.Warn(msg, append([]any{"principal", principal, "kind", kind, "held_back", held}, args...)...)
	}
}

// connNotice logs, under the budget, a connection that a limit closed before any request was
// authenticated, so there is no principal to key it on: one line a minute for each bound, with the
// source of the connection it was written for and the count of the others held back. Without it
// the operator's own client sees an unexplained EOF and the relay's log is silent.
func (s *Server) connNotice(msg string, src netip.Addr, bound string) {
	if ok, held := s.budget.Allow("\x00conn\x00"+bound, s.cfg.now()); ok {
		s.log.Warn(msg, "held_back", held, "addr", src, "bound", bound)
	}
}

// serverLog takes net/http's own log lines, which the server writes at Debug.
// A failed handshake is one of them, and a stranger can make any number, so
// they go through the same budget as a refusal, one line a minute for the
// handshakes and one for anything else, each with the count held back.
//
// A line is also bounded in length: when a peer's certificate does not parse,
// net/http's error quotes the peer's own strings, and a stranger who sends
// 60 KB of them would have the relay write 120 KB, at the budget's pace.
type serverLog struct{ s *Server }

// maxHTTPLogLine is the longest message kept from net/http: a handshake error
// with an address and a reason is a few hundred bytes.
const maxHTTPLogLine = 1 << 10

func (l serverLog) Write(p []byte) (int, error) {
	// Not asked for below Debug: the budget is not spent on a line nobody reads.
	if !l.s.log.Enabled(context.Background(), slog.LevelDebug) {
		return len(p), nil
	}
	msg := strings.TrimSuffix(string(p), "\n")
	msg = logbudget.Cut(msg, maxHTTPLogLine)
	kind := "http_server"
	if strings.HasPrefix(msg, "http: TLS handshake error") {
		kind = "tls_handshake"
	}
	if ok, held := l.s.budget.Allow("\x00net/http\x00"+kind, l.s.cfg.now()); ok {
		l.s.log.Debug(msg, "held_back", held)
	}
	return len(p), nil
}

// refusedGone is the key under which Stat counts a request whose client gave
// up while it waited. It is not an error code: nothing is ever sent under it.
const refusedGone = "client_gone"

// refused counts a refusal and logs it under the budget. src is where the
// request came from: callers with no principal share one budget line per
// kind, and it is the only thing in that line that says who they are.
func (s *Server) refused(principal string, src netip.Addr, r *refusal) {
	code := r.body.Code
	if r.gone {
		code = refusedGone
	}
	s.mu.Lock()
	s.refusals[code]++
	s.mu.Unlock()
	if r.gone {
		// A client that gives up is not the relay's fault: not a warning. An
		// enrolled principal can still make any number, so at Debug the line
		// is under the same budget as a refusal, and is not asked for below it.
		if s.log.Enabled(context.Background(), slog.LevelDebug) {
			if ok, held := s.budget.Allow(principal+"\x00"+refusedGone, s.cfg.now()); ok {
				s.log.Debug("request abandoned", "principal", principal, "held_back", held, "addr", src, "status", r.status, "cause", r.cause)
			}
		}
		return
	}
	args := []any{"addr", src, "status", r.status, "cause", r.cause}
	if code == wire.CodeGap {
		// The range the client was told is gone, which the line did not say.
		args = append(args, "from", r.body.From, "to", r.body.To)
	}
	kind := r.body.Code
	if r.kind != "" {
		kind = r.kind
	}
	key := principal + "\x00" + kind
	if r.bound != "" {
		// Which bound answered is in the line, and the budget is per bound: one that is hit behind
		// another in the same minute would otherwise be only a count in the first line's held_back.
		args = append(args, "bound", r.bound)
		key += "\x00" + r.bound
	}
	if r.topic != "" {
		args = append(args, "topic", r.topic)
		if r.consumer != "" {
			args = append(args, "consumer", r.consumer)
		}
	}
	s.noticeUnder(key, principal, kind, "request refused", args...)
}
