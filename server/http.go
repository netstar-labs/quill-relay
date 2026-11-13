package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Limits bounds what clients can make the relay hold (G9). A zero field takes
// its default.
type Limits struct {
	BodyBytes    int64 // the largest request body (16 MiB); over it is 413
	Records      int   // the most records in one request (1 Mi); over it is 413
	Concurrent   int   // requests being served at once (64); over it is 503
	PerPrincipal int   // requests of one principal being served at once (8); over it is 429
	Conns        int   // connections Serve keeps open (1024, or half the file descriptor limit if lower); over it the connection is closed

	HeaderTimeout time.Duration // to read a request's headers (10 s)
	ReadTimeout   time.Duration // to read a whole request (2 min)
	WriteTimeout  time.Duration // to write a response, counted from the end of the headers (2 min 30 s)
	IdleTimeout   time.Duration // a kept-alive connection with no request (5 min)
}

// The defaults of Limits.
const (
	DefaultBodyBytes     = 16 << 20
	DefaultRecords       = 1 << 20
	DefaultConcurrent    = 64
	DefaultPerPrincipal  = 8
	DefaultConns         = 1024
	DefaultHeaderTimeout = 10 * time.Second
	DefaultReadTimeout   = 2 * time.Minute
	DefaultWriteTimeout  = 2*time.Minute + 30*time.Second
	DefaultIdleTimeout   = 5 * time.Minute
)

// What Retry-After says for each 503, in seconds.
const (
	retryBusy        = 1
	retryReopening   = 1
	retryStreamsFull = 60
)

func (l *Limits) withDefaults() error {
	if l.BodyBytes < 0 || l.Records < 0 || l.Concurrent < 0 || l.PerPrincipal < 0 || l.Conns < 0 ||
		l.HeaderTimeout < 0 || l.ReadTimeout < 0 || l.WriteTimeout < 0 || l.IdleTimeout < 0 {
		return fmt.Errorf("%w: a limit is negative", ErrConfig)
	}
	def := func(v *int, d int) {
		if *v == 0 {
			*v = d
		}
	}
	dur := func(v *time.Duration, d time.Duration) {
		if *v == 0 {
			*v = d
		}
	}
	if l.BodyBytes == 0 {
		l.BodyBytes = DefaultBodyBytes
	}
	def(&l.Records, DefaultRecords)
	def(&l.Concurrent, DefaultConcurrent)
	def(&l.PerPrincipal, DefaultPerPrincipal)
	def(&l.Conns, min(DefaultConns, fileLimit()/2))
	dur(&l.HeaderTimeout, DefaultHeaderTimeout)
	dur(&l.ReadTimeout, DefaultReadTimeout)
	dur(&l.WriteTimeout, DefaultWriteTimeout)
	dur(&l.IdleTimeout, DefaultIdleTimeout)
	return nil
}

// slots is the two concurrency bounds: per principal and global.
type slots struct {
	mu          sync.Mutex
	total       int
	byPrincipal map[string]int
}

// take reserves a slot for principal, or says which bound refused it.
func (s *slots) take(principal string, lim *Limits) (code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.byPrincipal[principal] >= lim.PerPrincipal:
		return wire.CodePrincipalBusy
	case s.total >= lim.Concurrent:
		return wire.CodeBusy
	}
	if s.byPrincipal == nil {
		s.byPrincipal = map[string]int{}
	}
	s.byPrincipal[principal]++
	s.total++
	return ""
}

func (s *slots) release(principal string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.total--
	if s.byPrincipal[principal]--; s.byPrincipal[principal] == 0 {
		delete(s.byPrincipal, principal)
	}
}

// refusal is one row of the status table (docs/protocol.md): what a request
// that is not served is told.
type refusal struct {
	status int
	body   wire.ErrorBody
	retry  int   // Retry-After, seconds; 0 for none
	cause  error // for the relay's log only; never sent
}

func refuse(status int, code, format string, args ...any) *refusal {
	return &refusal{status: status, body: wire.ErrorBody{Code: code, Message: fmt.Sprintf(format, args...)}}
}

// classify turns an error of the ingest path into its row. An error it does
// not know is the relay's own failure, a 500: a storage error is never 4xx.
func classify(err error) *refusal {
	var r *refusal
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
	case errors.Is(err, errClosed):
		r = refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay is shutting down")
		r.retry = retryBusy
	default:
		// The cause goes to the relay's log, not to the client.
		r = refuse(http.StatusInternalServerError, wire.CodeStorage, "the relay could not store the request")
		r.cause = err
	}
	return r
}

// send writes a refusal, counts it, and logs it under the budget.
func (s *Server) send(w http.ResponseWriter, principal string, r *refusal) {
	s.refused(principal, r)
	h := w.Header()
	h.Set("Content-Type", "application/json")
	if r.retry > 0 {
		h.Set("Retry-After", strconv.Itoa(r.retry))
	}
	w.WriteHeader(r.status)
	w.Write(wire.EncodeError(r.body))
}

// Handler returns the relay's HTTP API. It serves nothing to a request that
// did not arrive over TLS 1.3: Serve is the way to run it.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/v1/topics/{topic}/append", s.route(http.MethodPost, OpAppend, s.handleAppend))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Identity first: a caller without one learns nothing, not even which routes exist.
		principal, err := s.authenticate(r)
		if err != nil {
			ref := refuse(http.StatusUnauthorized, wire.CodeUnauthenticated, "no accepted credential")
			ref.cause = err
			s.send(w, "", ref)
			return
		}
		if _, pattern := mux.Handler(r); pattern == "" {
			s.send(w, principal, refuse(http.StatusNotFound, wire.CodeUnknownRoute, "no such route"))
			return
		}
		mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey{}, principal)))
	})
}

type principalKey struct{}

func (s *Server) authenticate(r *http.Request) (string, error) {
	if r.TLS == nil || r.TLS.Version < tls.VersionTLS13 {
		return "", errors.New("the request did not arrive over TLS 1.3")
	}
	principal, err := s.cfg.Authenticator.Authenticate(r)
	if err != nil {
		return "", err
	}
	if !envelope.ValidPrincipal(principal) {
		return "", fmt.Errorf("the authenticator returned %q, which is not a principal name", principal)
	}
	return principal, nil
}

// route wraps a topic route: the method, the two concurrency bounds, then
// authorisation, in that order, all before the body is read.
func (s *Server) route(method string, op Operation, serve func(w http.ResponseWriter, r *http.Request, principal, topic string) *refusal) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal := r.Context().Value(principalKey{}).(string)
		if r.Method != method {
			w.Header().Set("Allow", method)
			s.send(w, principal, refuse(http.StatusMethodNotAllowed, wire.CodeMethodNotAllowed, "use %s", method))
			return
		}
		switch code := s.slots.take(principal, &s.cfg.Limits); code {
		case wire.CodePrincipalBusy:
			s.send(w, principal, refuse(http.StatusTooManyRequests, code, "more than %d requests in flight for this principal", s.cfg.Limits.PerPrincipal))
			return
		case wire.CodeBusy:
			busy := refuse(http.StatusServiceUnavailable, code, "the relay is serving its limit of %d requests", s.cfg.Limits.Concurrent)
			busy.retry = retryBusy
			s.send(w, principal, busy)
			return
		}
		defer s.slots.release(principal)
		topic := r.PathValue("topic")
		if !s.cfg.Authorizer.Authorize(Access{Principal: principal, Topic: topic, Op: op}) {
			s.send(w, principal, refuse(http.StatusForbidden, wire.CodeForbidden, "not allowed"))
			return
		}
		if ref := serve(w, r, principal, topic); ref != nil {
			s.send(w, principal, ref)
		}
	})
}

func (s *Server) handleAppend(w http.ResponseWriter, r *http.Request, principal, topic string) *refusal {
	lim := &s.cfg.Limits
	if s.topics[topic] == nil { // before the body: an unknown topic costs nothing to refuse
		return classify(errUnknownTopic)
	}
	if r.ContentLength > lim.BodyBytes {
		return refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "a body of %d bytes is over the limit of %d", r.ContentLength, lim.BodyBytes)
	}
	// The buffer grows with what arrives, never from Content-Length.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, lim.BodyBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "the body is over the limit of %d bytes", lim.BodyBytes)
		}
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "the body could not be read")
	}
	req, err := wire.DecodeAppendRequest(body)
	if err != nil {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "%v", err)
	}
	if req.Count > lim.Records {
		return refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "%d records is over the limit of %d", req.Count, lim.Records)
	}
	ack, err := s.append(r.Context(), principal, topic, &req)
	if err != nil {
		return classify(err)
	}
	out, err := wire.AppendAck(nil, &ack)
	if err != nil {
		return classify(fmt.Errorf("%w: %w", errStorage, err))
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(out)
	return nil
}
