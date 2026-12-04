package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net"
	"net/http"
	"os"
	"path"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Limits bounds what clients can make the relay hold (G9). A zero field takes
// its default.
type Limits struct {
	BodyBytes    int64 // the largest request body (4 MiB); over it is 413
	Records      int   // the most records in one request (64 Ki); over it is 413
	Concurrent   int   // requests being served at once (256); over it is 503
	PerPrincipal int   // requests of one principal being served at once (8); over it is 429. Not applied to a caller with no principal (at /v1/enrol)
	// SlotWait is how long a request waits for a place when the relay is at its
	// limit of requests in flight (250 ms); a request still without one then is
	// 503. It waits before its body is read, so it holds a connection and no
	// buffer.
	SlotWait time.Duration
	Conns    int // connections Serve keeps open (1024, or half the file descriptor limit if lower); over it the connection is closed
	// ConnsPerAddress is how many of those one source address may hold (128,
	// or Conns if lower); over it the connection is closed. An address is an
	// IPv4 address or an IPv6 /64. It is counted when the connection arrives,
	// before any principal is known, and a connection counts until it closes,
	// so principals and strangers behind one address share it.
	ConnsPerAddress int
	// AuthTimeout is how long a connection may live without one authenticated
	// request (20 s); then it is closed. It bounds what a peer with no
	// enrolled key can hold. A connection that sends nothing (before or
	// after the handshake) or never finishes its headers is closed at
	// whichever of HeaderTimeout (10 s by default) and AuthTimeout is the
	// shorter, so at 10 s with the defaults; AuthTimeout alone bounds a
	// connection that keeps sending requests that are not authenticated.
	AuthTimeout time.Duration
	// EnrolAttempts and EnrolAttemptsPerAddress bound the calls of /v1/enrol
	// in one minute, in all (60) and from one source address (5); over them
	// is 503 and 429.
	EnrolAttempts           int
	EnrolAttemptsPerAddress int

	ReadRecords         int           // the most records in one read response (10,000); a larger limit is cut to it
	ReadBytes           int           // the size a read response stays within, but for its first record (4 MiB); a larger max_bytes is cut to it
	Wait                time.Duration // the longest a read waits for records (30 s); a longer wait is cut to it
	Waiting             int           // reads waiting for records at once (256); over it is 503
	WaitingPerPrincipal int           // reads of one principal waiting at once (16); over it is 429
	Lease               time.Duration // how long a consumer lease lasts after the last request under it (30 s)
	LeasesPerPrincipal  int           // leases one principal holds on one topic (64); over it is 429
	ConsumersPerTopic   int           // consumer names on one topic, deleted ones included (1024); a new name over it is 503
	// ConsumersPerPrincipal is the consumer names on one topic inside one principal's consume grant, deleted ones included,
	// whoever made them (256); a new name over it is 503. A grant that covers every name is exempt.
	ConsumersPerPrincipal int
	// Leases is the consumer leases held at once, in all (1024, or a quarter of the file descriptor limit if lower). Each
	// holds one descriptor; a take over it is 503 busy.
	Leases int

	HeaderTimeout time.Duration // to read a request's headers (10 s)
	ReadTimeout   time.Duration // to read a whole request (2 min)
	WriteTimeout  time.Duration // to write a response, counted from the end of the headers (2 min 30 s)
	IdleTimeout   time.Duration // a kept-alive connection with no request (5 min)
}

// The defaults of Limits.
const (
	DefaultBodyBytes             = 4 << 20
	DefaultRecords               = 1 << 16
	DefaultConcurrent            = 256
	DefaultPerPrincipal          = 8
	DefaultSlotWait              = 250 * time.Millisecond
	DefaultConns                 = 1024
	DefaultConnsPerAddress       = 128
	DefaultAuthTimeout           = 20 * time.Second
	DefaultEnrolAttempts         = 60
	DefaultEnrolPerAddress       = 5
	DefaultReadRecords           = 10_000
	DefaultReadBytes             = 4 << 20
	DefaultWait                  = 30 * time.Second
	DefaultWaiting               = 256
	DefaultWaitingPerPrincipal   = 16
	DefaultLease                 = 30 * time.Second
	DefaultLeasesPerPrincipal    = 64
	DefaultLeases                = 1024
	DefaultConsumersPerTopic     = 1024
	DefaultConsumersPerPrincipal = 256
	DefaultHeaderTimeout         = 10 * time.Second
	DefaultReadTimeout           = 2 * time.Minute
	DefaultWriteTimeout          = 2*time.Minute + 30*time.Second
	DefaultIdleTimeout           = 5 * time.Minute
)

// defaultLeases is the default of Limits.Leases for a process allowed files open descriptors: connections may take
// half of them, leases a quarter, and the rest is for the segments, checkpoints and marker of the logs.
func defaultLeases(files int) int { return min(DefaultLeases, files/4) }

// defaultConns is the default of Limits.Conns for a process allowed files open descriptors: half of them.
func defaultConns(files int) int { return min(DefaultConns, files/2) }

// What Retry-After says for each 503, in seconds.
const (
	retryBusy          = 1
	retryReopening     = 1
	retryStreamsFull   = 60
	retryConsumersFull = 60
)

func (l *Limits) withDefaults() error {
	if l.BodyBytes < 0 || l.Records < 0 || l.Concurrent < 0 || l.PerPrincipal < 0 || l.SlotWait < 0 || l.Conns < 0 ||
		l.HeaderTimeout < 0 || l.ReadTimeout < 0 || l.WriteTimeout < 0 || l.IdleTimeout < 0 ||
		l.ConnsPerAddress < 0 || l.AuthTimeout < 0 || l.EnrolAttempts < 0 || l.EnrolAttemptsPerAddress < 0 ||
		l.ReadRecords < 0 || l.ReadBytes < 0 || l.Wait < 0 || l.Waiting < 0 || l.WaitingPerPrincipal < 0 || l.Lease < 0 || l.LeasesPerPrincipal < 0 || l.Leases < 0 || l.ConsumersPerTopic < 0 || l.ConsumersPerPrincipal < 0 {
		return fmt.Errorf("%w: a limit is negative", ErrConfig)
	}
	l.BodyBytes = cmp.Or(l.BodyBytes, DefaultBodyBytes)
	l.Records = cmp.Or(l.Records, DefaultRecords)
	l.Concurrent = cmp.Or(l.Concurrent, DefaultConcurrent)
	l.PerPrincipal = cmp.Or(l.PerPrincipal, DefaultPerPrincipal)
	l.SlotWait = cmp.Or(l.SlotWait, DefaultSlotWait)
	l.Conns = cmp.Or(l.Conns, defaultConns(fileLimit()))
	l.ConnsPerAddress = cmp.Or(l.ConnsPerAddress, min(DefaultConnsPerAddress, l.Conns))
	l.Leases = cmp.Or(l.Leases, defaultLeases(fileLimit()))
	l.EnrolAttempts = cmp.Or(l.EnrolAttempts, DefaultEnrolAttempts)
	l.EnrolAttemptsPerAddress = cmp.Or(l.EnrolAttemptsPerAddress, DefaultEnrolPerAddress)
	l.AuthTimeout = cmp.Or(l.AuthTimeout, DefaultAuthTimeout)
	l.ReadRecords = cmp.Or(l.ReadRecords, DefaultReadRecords)
	l.ReadBytes = cmp.Or(l.ReadBytes, DefaultReadBytes)
	l.Waiting = cmp.Or(l.Waiting, DefaultWaiting)
	l.WaitingPerPrincipal = cmp.Or(l.WaitingPerPrincipal, DefaultWaitingPerPrincipal)
	l.LeasesPerPrincipal = cmp.Or(l.LeasesPerPrincipal, DefaultLeasesPerPrincipal)
	l.ConsumersPerTopic = cmp.Or(l.ConsumersPerTopic, DefaultConsumersPerTopic)
	l.ConsumersPerPrincipal = cmp.Or(l.ConsumersPerPrincipal, DefaultConsumersPerPrincipal)
	l.Wait = cmp.Or(l.Wait, DefaultWait)
	l.Lease = cmp.Or(l.Lease, DefaultLease)
	l.HeaderTimeout = cmp.Or(l.HeaderTimeout, DefaultHeaderTimeout)
	l.ReadTimeout = cmp.Or(l.ReadTimeout, DefaultReadTimeout)
	l.WriteTimeout = cmp.Or(l.WriteTimeout, DefaultWriteTimeout)
	l.IdleTimeout = cmp.Or(l.IdleTimeout, DefaultIdleTimeout)
	// A long poll that is still waiting when the write deadline passes is cut off
	// with no answer, so the wait must end first.
	if l.Wait >= l.WriteTimeout {
		return badConfig("limits.wait (%v) must be shorter than limits.write_timeout (%v): a longer poll would be cut off with no answer", l.Wait, l.WriteTimeout)
	}
	return nil
}

// slots is the two concurrency bounds: per principal and global.
type slots struct {
	mu          sync.Mutex
	total       int
	byPrincipal map[string]int
	freed       chan struct{} // closed by the next release; nil when nobody has asked
}

// acquire is take, except that a request refused only because the relay is at
// its global limit waits up to wait for a release and tries again, instead of
// being sent away for a second or more. The principal's own bound (429) is
// answered at once, and so is a request whose client has gone or whose relay is
// closing (quit). Waiters do not queue in order: whichever runs first after a
// release takes the place, and one that is passed over again and again is
// refused when its wait is up.
func (s *slots) acquire(ctx, quit context.Context, principal string, perPrincipal, total int, what string, wait time.Duration) *refusal {
	ref := s.take(principal, perPrincipal, total, what)
	if ref == nil || ref.status != http.StatusServiceUnavailable || wait <= 0 {
		return ref
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		freed := s.wake() // before the next try, so that a release between the two is not missed
		if ref = s.take(principal, perPrincipal, total, what); ref == nil || ref.status != http.StatusServiceUnavailable {
			return ref
		}
		select {
		case <-freed:
		case <-timer.C:
			return ref
		case <-ctx.Done():
			return ref
		case <-quit.Done():
			return ref
		}
	}
}

// wake returns a channel that is closed by the next release.
func (s *slots) wake() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed == nil {
		s.freed = make(chan struct{})
	}
	return s.freed
}

// take reserves a slot for principal, or returns the refusal of the bound
// that is full: 429 for the principal's own, 503 for the relay's.
func (s *slots) take(principal string, perPrincipal, total int, what string) *refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.byPrincipal[principal] >= perPrincipal:
		return refuse(http.StatusTooManyRequests, wire.CodePrincipalBusy, "more than %d %s for this principal", perPrincipal, what)
	case s.total >= total:
		busy := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay is at its limit of %d %s", total, what)
		busy.retry = retryBusy
		return busy
	}
	if s.byPrincipal == nil {
		s.byPrincipal = map[string]int{}
	}
	s.byPrincipal[principal]++
	s.total++
	return nil
}

// held is how many requests hold a slot now.
func (s *slots) held() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.total
}

func (s *slots) release(principal string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.total--
	if s.byPrincipal[principal]--; s.byPrincipal[principal] == 0 {
		delete(s.byPrincipal, principal)
	}
	if s.freed != nil {
		close(s.freed)
		s.freed = nil
	}
}

// refusal is one row of the status table (docs/protocol.md): what a request
// that is not served is told.
type refusal struct {
	status int
	body   wire.ErrorBody
	retry  int   // Retry-After, seconds; 0 for none
	cause  error // for the relay's log only; never sent
	gone   bool  // the client gave up: counted under refusedGone, not its code, and logged at Debug

	// For the relay's log only, never sent. bound names which of the bounds that share a code was hit:
	// the limit to raise (limits.leases) or the state the relay is in (closing, key_store). Two bounds
	// that one principal meets in a minute are two lines under the budget, not one.
	bound string
	// topic is the topic of the request, for the log, on a refusal at its slot, at locked_figures and on lease_held and lease_lost; consumer
	// says which lease the latter two were about. A refusal at the slot names the topic that was asked for, which is
	// not the topic whose requests hold the principal's slots.
	topic, consumer string
	// kind is the log's kind and budget in place of the code's, for a refusal that is answered as the
	// code says for every cause but whose line says more: a former client's, not a stranger's.
	kind string
}

// bounded names the bound a refusal from slots.take hit, by its status: perPrincipal for the principal's
// own (429), total for the relay's (503). It returns r, which is nil when nothing was refused.
func (r *refusal) bounded(perPrincipal, total string) *refusal {
	if r == nil {
		return nil
	}
	if r.status == http.StatusTooManyRequests {
		r.bound = perPrincipal
	} else {
		r.bound = total
	}
	return r
}

// A refusal is also an error, so that a function deep in a route can return
// its row and classify passes it through.
func (r *refusal) Error() string { return r.body.Code + ": " + r.body.Message }

func refuse(status int, code, format string, args ...any) *refusal {
	return &refusal{status: status, body: wire.ErrorBody{Code: code, Message: fmt.Sprintf(format, args...)}}
}

// classify turns an error of any route into its row. An error it does
// not know is the relay's own failure, a 500: a storage error is never 4xx.
func classify(err error) *refusal {
	var (
		r   *refusal
		ref *refusal
		gap *quill.GapError
	)
	switch {
	case errors.Is(err, errUnknownTopic):
		r = refuse(http.StatusNotFound, wire.CodeUnknownTopic, "unknown topic")
	case errors.Is(err, errTooLarge):
		r = refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "%v", err)
	case errors.Is(err, errStreamsFull):
		r = refuse(http.StatusServiceUnavailable, wire.CodeStreamsFull, "%v", err)
		r.retry = retryStreamsFull
	case errors.Is(err, errReopening):
		r = refuse(http.StatusServiceUnavailable, wire.CodeReopening, "%v", err)
		r.retry = retryReopening
	case errors.Is(err, errAbandoned):
		// Nobody is left to read the answer, so the row is only the relay's own record
		// of it; it stays a 500 so that nothing on the wire changes.
		r = refuse(http.StatusInternalServerError, wire.CodeStorage, "the client gave up before the request was durable")
		r.cause, r.gone = err, true
	case errors.Is(err, errStorage):
		// A storage failure is a 500 whatever it wraps: never a 4xx.
		r = refuse(http.StatusInternalServerError, wire.CodeStorage, "the relay could not store the request")
		r.cause = err
	case errors.Is(err, errNotRewound):
		r = refuse(http.StatusConflict, wire.CodeNotRewound, "%v", err)
	case errors.Is(err, errLeaseLost):
		r = refuse(http.StatusConflict, wire.CodeLeaseLost, "%v", err)
	case errors.Is(err, quill.ErrInvalidName), errors.Is(err, quill.ErrOffsetRange):
		r = refuse(http.StatusBadRequest, wire.CodeMalformed, "%v", err)
	case errors.Is(err, quill.ErrLocked):
		r = refuse(http.StatusConflict, wire.CodeLeaseHeld, "the consumer is held by a process on the relay host")
	case errors.Is(err, quill.ErrAhead):
		r = refuse(http.StatusConflict, wire.CodeConsumerAhead, "%v", err)
	case errors.Is(err, quill.ErrClosed), errors.Is(err, quill.ErrFailed):
		// The topic's log went away under the request: it is being reopened.
		r = refuse(http.StatusServiceUnavailable, wire.CodeReopening, "%v", errReopening)
		r.retry = retryReopening
	case errors.Is(err, errClosed):
		r = refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay is shutting down")
		r.retry, r.bound = retryBusy, boundClosing
	case errors.As(err, &gap):
		r = refuse(http.StatusRequestedRangeNotSatisfiable, wire.CodeGap, "%v", err)
		r.body.From, r.body.To = gap.From, gap.To
	case errors.As(err, &ref):
		return ref
	default:
		// The cause goes to the relay's log, not to the client.
		r = refuse(http.StatusInternalServerError, wire.CodeStorage, "the relay could not store the request")
		r.cause = err
	}
	return r
}

// send writes a refusal, counts it, and logs it under the budget.
func (s *Server) send(w http.ResponseWriter, req *http.Request, principal string, r *refusal) {
	s.refused(principal, source(req.RemoteAddr), r)
	h := w.Header()
	h.Set("Content-Type", "application/json")
	if r.retry > 0 {
		h.Set("Retry-After", strconv.Itoa(r.retry))
	}
	w.WriteHeader(r.status)
	w.Write(wire.EncodeError(r.body))
}

// panicked answers a request whose handler panicked, with the value v that
// recover returned: the Authenticator and the Authorizer are the caller's code,
// and net/http would reset the stream, with a log line at Debug only. The
// request is a 500 `storage` like any failure that is the relay's own, counted
// as a refusal; the panic value and the stack go to the log at Error, never to
// the client. http.ErrAbortHandler is the handler's own way to abort, so it
// goes on to net/http, which suppresses its log.
//
// Every handler writes its answer in one step after all it can fail at, so a
// request that panics has written nothing: there is no half an answer to
// continue.
func (s *Server) panicked(w http.ResponseWriter, r *http.Request, principal string, v any) {
	if v == http.ErrAbortHandler {
		panic(v)
	}
	s.log.Error("request handler panicked", "principal", principal, "path", r.URL.Path, "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
	ref := refuse(http.StatusInternalServerError, wire.CodeStorage, "the relay could not store the request")
	ref.cause = fmt.Errorf("handler panic: %v", v)
	s.send(w, r, principal, ref)
}

// Handler returns the relay's HTTP API. It serves nothing to a request that
// did not arrive over TLS 1.3: Serve is the way to run it.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	topic, consumer := "/v1/topics/{topic}", "/v1/topics/{topic}/consumers/{name}"
	mux.Handle("/v1/topics", s.route(routes{http.MethodGet: s.handleTopics}))
	mux.Handle(topic+"/append", s.route(routes{http.MethodPost: s.handleAppend}))
	mux.Handle(topic+"/records", s.route(routes{http.MethodGet: s.handleRecords}))
	mux.Handle(topic+"/head", s.route(routes{http.MethodGet: s.handleHead}))
	mux.Handle(topic+"/stat", s.route(routes{http.MethodGet: s.handleStat}))
	mux.Handle(topic+"/offset", s.route(routes{http.MethodGet: s.handleOffset}))
	mux.Handle(topic+"/streams", s.route(routes{http.MethodGet: s.handleStreams}))
	mux.Handle(topic+"/streams/{id}/reset", s.route(routes{http.MethodPost: s.handleReset}))
	mux.Handle(topic+"/consumers", s.route(routes{http.MethodGet: s.handleConsumers}))
	mux.Handle(consumer, s.route(routes{http.MethodPost: s.handleRegister, http.MethodDelete: s.handleDelete}))
	mux.Handle(consumer+"/lease", s.route(routes{http.MethodPost: s.handleLease}))
	mux.Handle(consumer+"/offset", s.route(routes{http.MethodPut: s.handleCommit}))
	mux.Handle("/v1/keys/rotate", s.route(routes{http.MethodPost: s.handleRotate}))
	enrol := s.route(routes{http.MethodPost: s.handleEnrol})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var principal string
		defer func() {
			if v := recover(); v != nil {
				s.panicked(w, r, principal, v)
			}
		}()
		// Identity first: a caller without one learns nothing, not even which routes exist.
		principal, err := s.authenticate(r)
		switch {
		case err == nil:
		case errors.Is(err, ErrUnavailable):
			ref := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay cannot check keys now")
			ref.retry, ref.cause, ref.bound = retryBusy, err, boundKeyStore
			s.send(w, r, "", ref)
			return
		case s.auth != nil && r.URL.Path == "/v1/enrol" && wellFormed(r):
			// The one route a key with no principal can reach (decision 27).
			enrol.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey{}, "")))
			return
		default:
			ref := refuse(http.StatusUnauthorized, wire.CodeUnauthenticated, "no accepted credential")
			ref.cause = err
			// Nothing more will be served on this connection, so it is not kept.
			w.Header().Set("Connection", "close")
			// A key that has ended is answered as any other, but its line is its principal's own, under
			// that principal's budget, which a stranger's request cannot use up.
			var ended *keyEnded
			if errors.As(err, &ended) {
				ref.kind = "key_expired"
				s.send(w, r, ended.principal, ref)
				return
			}
			s.send(w, r, "", ref)
			return
		}
		c, _ := r.Context().Value(connKey{}).(*limitConn)
		if c != nil {
			c.authenticated()
		}
		if s.auth != nil {
			var shown *keys.ID
			if c != nil {
				shown = c.shown.Load()
			}
			if pin := s.auth.announce(shown); pin != "" {
				w.Header().Set(wire.NextPinHeader, pin)
			}
		}
		// The mux answers a path that is not clean with a redirect and the pattern the
		// clean path matches: a non-JSON 307 that the pattern check below lets through.
		if _, pattern := mux.Handler(r); pattern == "" || !clean(r.URL.EscapedPath()) {
			s.send(w, r, principal, refuse(http.StatusNotFound, wire.CodeUnknownRoute, "no such route"))
			return
		}
		mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey{}, principal)))
	})
}

// clean reports whether p is in the form ServeMux routes without a redirect: path.Clean
// leaves it alone, bar a trailing slash, which ServeMux keeps.
func clean(p string) bool {
	if p == "" || p[0] != '/' {
		return false
	}
	c := path.Clean(p)
	if p[len(p)-1] == '/' && c != "/" {
		c += "/"
	}
	return c == p
}

type principalKey struct{}

func (s *Server) authenticate(r *http.Request) (string, error) {
	if !tls13(r) {
		return "", errors.New("the request did not arrive over TLS 1.3")
	}
	var principal string
	var err error
	if s.auth != nil {
		principal, err = s.auth.authenticate(r, s.log)
	} else {
		principal, err = s.cfg.Authenticator.Authenticate(r)
	}
	if err != nil {
		return "", err
	}
	if !envelope.ValidPrincipal(principal) {
		return "", fmt.Errorf("the authenticator returned %q, which is not a principal name", principal)
	}
	return principal, nil
}

// call is one request past authentication, holding a request slot.
type call struct {
	s         *Server
	w         http.ResponseWriter
	r         *http.Request
	principal string
	topic     string // "" on a route with no topic
	held      *slots // the slot table the call holds a slot in; nil once released
}

// release gives the call's slot back. It is safe to call twice.
func (c *call) release() {
	if c.held != nil {
		c.held.release(c.principal)
		c.held = nil
	}
}

// allow asks the Authorizer, before the topic is looked up, so that a principal that may not use
// a topic cannot learn whether it exists. A handler checks only what the question needs first: the
// consumer name, and for lease and register the body, since Access.Protect comes from it.
func (c *call) allow(op Operation, consumer string, protect bool) error {
	if !c.s.cfg.Authorizer.Authorize(Access{Principal: c.principal, Topic: c.topic, Op: op, Consumer: consumer, Protect: protect}) {
		return refuse(http.StatusForbidden, wire.CodeForbidden, "not allowed")
	}
	return nil
}

// log returns the call's topic and its log, or the refusal for an unknown
// topic or one whose log is being reopened.
func (c *call) log() (*topic, topicLog, error) {
	t := c.s.topic(c.topic)
	if t == nil {
		return nil, nil, errUnknownTopic
	}
	t.mu.Lock()
	log := t.log
	t.mu.Unlock()
	if log == nil {
		return nil, nil, errReopening
	}
	return t, log, nil
}

// json answers 200 with a control body.
func (c *call) json(v any) error {
	c.w.Header().Set("Content-Type", "application/json")
	c.w.Write(wire.EncodeControl(v))
	return nil
}

// readBody reads the request body, bounded by limit: 413 when it is over, 408
// when the read timeout fires on a slow upload, 400 when it cannot otherwise be
// read, counted as client_gone when the client left while it sent it.
func (c *call) readBody(limit int64) ([]byte, error) {
	body, err := readSized(http.MaxBytesReader(c.w, c.r.Body, limit), min(c.r.ContentLength, limit))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "the body is over the limit of %d bytes", limit)
		}
		// The relay's own read timeout firing on a slow upload is not a malformed
		// request: it is a condition that passes, and a 4xx is permanent to every client
		// (decision 20: a transient condition is never a 4xx). The client sends it again.
		var ne net.Error
		if errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
			return nil, refuse(http.StatusRequestTimeout, wire.CodeRequestTimeout, "the body did not arrive in time")
		}
		ref := refuse(http.StatusBadRequest, wire.CodeMalformed, "the body could not be read")
		// A client that left while it sent the body (its connection closed or reset, or its
		// HTTP/2 stream reset) sent nothing malformed: net/http has ended the request's
		// context by then. Nobody reads the answer, which stays as it was; the request is
		// counted as client_gone and logged at Debug, as an abandoned wait is.
		if c.r.Context().Err() != nil {
			ref.cause, ref.gone = err, true
		}
		return nil, ref
	}
	return body, nil
}

// firstChunk is how much of a body is read before its buffer is sized from the
// length it declares.
const firstChunk = 64 << 10

// maxSized is the largest declared length readSized makes a buffer for at once. A
// body_bytes raised far above its default does not let a declared length reserve
// that much before the bytes arrive: above this the body grows as it arrives.
const maxSized = 64 << 20

// readSized reads r to its end, as io.ReadAll does, with the same errors, but holds
// a body of the declared size once. io.ReadAll keeps every chunk it grew until the end
// and then copies them into a slice of the final size, so a body of 4 MiB costs about
// 9.5 MiB at the peak, and the 256 bodies that decision 48 sizes memory against were
// 2.2 GiB, not 1 GiB. The first firstChunk bytes are read into a small buffer, so a
// declared length alone pins at most that much; once more has arrived, the buffer is made
// once at the declared size (plus one byte, so that the read that finds the end has
// room). A declared size of zero or less (none declared), or over maxSized, reads as
// io.ReadAll does; a body that is longer or shorter than it declared still reads to its end.
func readSized(r io.Reader, declared int64) ([]byte, error) {
	if declared <= 0 || declared > maxSized {
		return io.ReadAll(r)
	}
	buf := make([]byte, 0, min(declared+1, firstChunk))
	for {
		if len(buf) == cap(buf) {
			if int64(cap(buf)) < declared+1 {
				grown := make([]byte, len(buf), declared+1)
				copy(grown, buf)
				buf = grown
			} else {
				buf = append(buf, 0)[:len(buf)] // longer than declared: grow as append does
			}
		}
		n, err := r.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			return buf, err
		}
	}
}

// control reads a JSON request body, bounded and strict.
func control[T any](c *call) (T, error) {
	var zero T
	body, err := c.readBody(wire.MaxControlBody)
	if err != nil {
		return zero, err
	}
	v, err := wire.DecodeControl[T](body)
	if err != nil {
		return zero, refuse(http.StatusBadRequest, wire.CodeMalformed, "%v", err)
	}
	return v, nil
}

// routes maps a path's methods to their handlers. A handler returns nil when
// it has answered, or the error to answer with.
type routes map[string]func(c *call) error

// route wraps a path: the method, then the two concurrency bounds, both before
// the body is read. The handler authorises.
func (s *Server) route(methods routes) http.Handler {
	allow := strings.Join(slices.Sorted(maps.Keys(methods)), ", ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := &call{s: s, w: w, r: r, principal: r.Context().Value(principalKey{}).(string), topic: r.PathValue("topic")}
		serve := methods[r.Method]
		if serve == nil {
			w.Header().Set("Allow", allow)
			s.send(w, r, c.principal, refuse(http.StatusMethodNotAllowed, wire.CodeMethodNotAllowed, "use %s", allow))
			return
		}
		lim := s.limits()
		perPrincipal := lim.PerPrincipal
		if c.principal == "" {
			// A caller whose key is bound to nobody is every stranger, and a bound
			// they share would let a few of them lock the rest out of enrolment. The
			// enrolment limits count each request, so they are what bounds these, and
			// the relay's own limit: no bound of their own, so that strangers who fill
			// every place meet 503 busy and not 429 principal_busy.
			perPrincipal = math.MaxInt
		}
		if ref := s.slots.acquire(r.Context(), s.ctxQuit, c.principal, perPrincipal, lim.Concurrent, "requests in flight", lim.SlotWait); ref != nil {
			ref = ref.bounded("limits.per_principal", "limits.concurrent")
			if s.topic(c.topic) != nil { // a topic the relay serves, never text the request chose
				ref.topic = c.topic
			}
			s.send(w, r, c.principal, ref)
			return
		}
		c.held = &s.slots
		defer c.release()
		if err := serve(c); err != nil {
			ref := classify(err)
			if ref.body.Code == wire.CodeGap {
				if t := s.topic(c.topic); t != nil {
					t.noteGap(ref.body.From, ref.body.To)
				}
			}
			s.send(w, r, c.principal, c.named(ref))
		}
	})
}

// The bounds a refusal names that are not a limit: states of the relay.
const (
	boundClosing       = "closing"        // the relay is stopping
	boundKeyStore      = "key_store"      // the keys could not be checked, or changed
	boundLockedFigures = "locked_figures" // a topic's figures could not be read in statWait: its disk is stalled
)

// named adds to a lease_held or lease_lost refusal the topic and the consumer it was about, for the log: a
// principal may hold many leases. A name from the request is logged only if it is a consumer name.
func (c *call) named(ref *refusal) *refusal {
	if ref.body.Code != wire.CodeLeaseHeld && ref.body.Code != wire.CodeLeaseLost {
		return ref
	}
	name := c.r.PathValue("name")
	if name == "" {
		name = c.r.URL.Query().Get("consumer")
	}
	if codec.ValidName(name) {
		ref.topic, ref.consumer = c.topic, name
	}
	return ref
}

func (s *Server) handleAppend(c *call) error {
	if err := c.allow(OpAppend, "", false); err != nil {
		return err
	}
	lim := s.limits()
	if s.topic(c.topic) == nil { // before the body: an unknown topic costs nothing to refuse
		return errUnknownTopic
	}
	if c.r.ContentLength > lim.BodyBytes {
		return refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "a body of %d bytes is over the limit of %d", c.r.ContentLength, lim.BodyBytes)
	}
	// The buffer is made from Content-Length only after 64 KiB has arrived, and
	// the declared length is at most body_bytes, so what a slot can hold is bounded.
	body, err := c.readBody(lim.BodyBytes)
	if err != nil {
		return err
	}
	req, err := wire.DecodeAppendRequest(body)
	if err != nil {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "%v", err)
	}
	if req.Count > lim.Records {
		return refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "%d records is over the limit of %d", req.Count, lim.Records)
	}
	ack, err := s.append(c.r.Context(), c.principal, source(c.r.RemoteAddr), c.topic, &req)
	if err != nil {
		return err
	}
	out, err := wire.AppendAck(nil, &ack)
	if err != nil {
		return fmt.Errorf("%w: %w", errStorage, err)
	}
	c.w.Header().Set("Content-Type", "application/octet-stream")
	c.w.Write(out)
	return nil
}
