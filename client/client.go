// Package client is the network client of a relay: a Producer that buffers
// records into one stream and retries until they are acknowledged as durable, and
// a Reader and Consumer with the shapes of quill's own, over the network.
//
// A client is known to the relay by its key, and knows the relay by the
// relay's key: both are in the client's key file, which Enrol writes. It
// refuses any endpoint that is not https.
package client

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Options configures a Client. The zero value of every field but Identity is
// its default.
type Options struct {
	// Identity is the path of the client's key file, written by "quill-relay
	// enrol" or "quill-relay keygen": the client's key, the relay's address
	// and the relay keys the client accepts. Only its owner may be able to
	// read it. A missing file is an error; the client never makes a key.
	Identity string
	// Endpoint is the relay's address, "https://host:port", if it is not the
	// one in the key file. Any other scheme is refused: there is no plaintext
	// mode.
	Endpoint string
	// Logger is told when the relay's keys change, and, at Error and at most
	// once a minute for each Producer, when an acknowledgement reports a gap
	// (see Producer.Gaps, which counts every one, and for what a gap does and
	// does not show), and, at Warn and at most
	// once a minute for each Consumer, when a renewal of its lease fails for a
	// reason other than the lease being lost. Nil discards.
	Logger *slog.Logger
	// MaxBufferBytes bounds the records a Producer holds that the relay has
	// not acknowledged (16 MiB); each record counts its payload and 16 bytes
	// more. They are in memory only: a process that dies
	// loses them. A producer that must not lose records writes a local quill
	// log and ships it.
	MaxBufferBytes int
	// FlushBytes is the buffer size at which a Producer sends without waiting
	// for FlushInterval (64 KiB).
	FlushBytes int
	// FlushInterval is the longest a buffered record waits to be sent (250 ms).
	FlushInterval time.Duration
	// MaxBatchBytes bounds one request's records (1 MiB), well under a relay's
	// default body limit of 4 MiB, except that a request always carries at least
	// one record, however large: a record over this goes alone. A relay that
	// answers 413 makes the Producer halve its batches, whatever this says, and so,
	// until the link carries the larger batches again, do a request that times out
	// and a 408 (the relay's read timeout fired on the upload).
	MaxBatchBytes int
	// RequestTimeout bounds one request, from sending it to reading the answer (30 s).
	RequestTimeout time.Duration
	// CloseTimeout is how long Close keeps trying to deliver what is buffered (10 s).
	CloseTimeout time.Duration
	// SyncAppends makes Append and AppendBatch return only when the relay has
	// acknowledged the records as durable.
	SyncAppends bool

	now       func() time.Time // the clock; time.Now if nil
	backoff   time.Duration    // the first retry delay; 100 ms if zero
	backoffTo time.Duration    // the longest retry delay; 30 s if zero
	pingAfter time.Duration    // a connection that has received nothing for this long is pinged; defaultPingAfter if zero
	pingWait  time.Duration    // and closed if the ping is not answered within this; defaultPingWait if zero
}

// The defaults of Options.
const (
	DefaultMaxBufferBytes = 16 << 20
	DefaultFlushBytes     = 64 << 10
	DefaultFlushInterval  = 250 * time.Millisecond
	DefaultMaxBatchBytes  = 1 << 20
	DefaultRequestTimeout = 30 * time.Second
	DefaultCloseTimeout   = 10 * time.Second
)

const (
	defaultBackoff   = 100 * time.Millisecond
	defaultBackoffTo = 30 * time.Second
	maxRetryAfter    = 5 * time.Minute // a relay cannot park a client for longer
	defaultPingAfter = 10 * time.Second
	defaultPingWait  = 10 * time.Second
)

var (
	// ErrInsecure reports an endpoint that is not https.
	ErrInsecure = errors.New("relay client: the endpoint must be https")
	// ErrBackpressure reports a full buffer while the relay is not taking
	// records. Nothing was buffered; the caller decides what to drop or when to try again.
	ErrBackpressure = errors.New("relay client: buffer full and the relay is not acknowledging")
	// ErrTooLarge reports a record or batch that can never fit the buffer. Each
	// record counts its payload and 16 bytes more.
	ErrTooLarge = errors.New("relay client: larger than MaxBufferBytes")
	// ErrClosed reports a call on a closed Producer or Consumer, and a second
	// Consumer.Close. A Producer taken from a closed Client returns it from Append;
	// no method of the Client itself does.
	ErrClosed = errors.New("relay client: closed")
	// ErrNotAppended reports a Sync of a sequence Append has not returned.
	ErrNotAppended = errors.New("relay client: sequence not appended")
	// ErrUndelivered reports records still unacknowledged when Close gave up.
	// They may or may not have been stored.
	ErrUndelivered = errors.New("relay client: records not acknowledged")
	// ErrLeaseHeld reports a consumer another client holds, or a process on the
	// relay host. The *StatusError that matches it says when the lease ends in
	// its Expires, which is 0 when the holder is a process on the relay host: its
	// lock has no end time, so 0 is not a time and the caller backs off.
	ErrLeaseHeld = errors.New("relay client: the consumer is leased to another client")
	// ErrLeaseLost reports a Consumer whose lease ended under it: it was not
	// renewed in time, or the relay restarted. Take the consumer again.
	ErrLeaseLost = errors.New("relay client: the lease was lost")
	// ErrConfig reports Options, a key file, or a topic name that cannot be
	// used.
	ErrConfig = errors.New("relay client: invalid options")
)

// StatusError is a relay's refusal. Permanent says whether sending the same
// request again could ever succeed. Expires, with a 409 lease_held, is 0 when the
// holder is a process on the relay host, whose lock has no end time: 0 is not a
// time, and the caller backs off.
type StatusError struct {
	Status     int           // the HTTP status
	Code       string        // the error code, "" if the body was not the relay's
	Message    string        // for a person
	RetryAfter time.Duration // what the relay asked for, 0 if nothing
	From, To   uint64        // with 416: the unavailable central sequences
	Expires    int64         // with 409 lease_held: when the lease ends, Unix seconds
}

// Is makes errors.Is(err, ErrLeaseHeld) and errors.Is(err, ErrLeaseLost) true
// for the refusals they name.
func (e *StatusError) Is(target error) bool {
	return e.Status == http.StatusConflict &&
		(target == ErrLeaseHeld && e.Code == wire.CodeLeaseHeld || target == ErrLeaseLost && e.Code == wire.CodeLeaseLost)
}

// Error formats the status, and the relay's code and message when the body was
// the relay's.
func (e *StatusError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("relay: status %d", e.Status)
	}
	return fmt.Sprintf("relay: %d %s: %s", e.Status, e.Code, e.Message)
}

// Permanent reports whether the status tells the client not to retry (G10): any
// 4xx but 429 and 408 (the relay's read timeout fired on a slow upload), and
// anything that is neither a success nor a 5xx. The status
// alone decides; the body never does.
func (e *StatusError) Permanent() bool {
	return e.Status != http.StatusTooManyRequests && e.Status != http.StatusRequestTimeout && (e.Status < 500 || e.Status > 599)
}

// Client is a connection pool to one relay.
type Client struct {
	opt  Options
	id   *identity
	base string
	http *http.Client
	conn connGate

	// leaseHTTP, with its own gate, carries the lease requests of the Consumers
	// (the take, the renewals, the release) and nothing else. A renewal that times out closes the
	// connection it used (Consumer.keep), and over HTTP/2 every request of one
	// transport shares one connection: on the transport of the reads and commits
	// that close would end them too.
	leaseHTTP *http.Client
	leaseConn connGate

	mu        sync.Mutex
	producers map[string]*Producer
	closed    bool
	retired   []error // how the Producers Topic replaced had stopped, for Close
	dropped   int     // retired Producers beyond maxRetired, whose errors are not kept
}

// maxRetired bounds what a Client keeps of the Producers Topic replaced.
const maxRetired = 16

// Dial reads the key file, checks the options and returns a Client. It does
// not connect: the first request does.
func Dial(opt Options) (*Client, error) {
	if opt.Identity == "" {
		return nil, fmt.Errorf("%w: Identity, the key file, is required", ErrConfig)
	}
	f, err := keys.Load(opt.Identity)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfig, err)
	}
	return dialWith(opt, f, opt.Identity)
}

// dialWith is Dial with the key file already read. An empty path keeps changes to
// the pins in memory only.
func dialWith(opt Options, f keys.File, path string) (*Client, error) {
	if opt.Endpoint == "" {
		opt.Endpoint = f.Relay
	}
	if opt.Logger == nil {
		opt.Logger = slog.New(slog.DiscardHandler)
	}
	id, err := newIdentity(f, path, opt.Logger)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(opt.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("%w: endpoint: %v", ErrConfig, err)
	}
	if u.Scheme != "https" {
		return nil, fmt.Errorf("%w: got %q", ErrInsecure, opt.Endpoint)
	}
	if u.Host == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil {
		return nil, fmt.Errorf("%w: endpoint %q must be https://host:port", ErrConfig, opt.Endpoint)
	}
	if opt.MaxBufferBytes < 0 || opt.FlushBytes < 0 || opt.FlushInterval < 0 || opt.MaxBatchBytes < 0 || opt.RequestTimeout < 0 || opt.CloseTimeout < 0 {
		return nil, fmt.Errorf("%w: a size or duration is negative", ErrConfig)
	}
	opt.MaxBufferBytes = cmp.Or(opt.MaxBufferBytes, DefaultMaxBufferBytes)
	opt.FlushBytes = cmp.Or(opt.FlushBytes, DefaultFlushBytes)
	opt.MaxBatchBytes = cmp.Or(opt.MaxBatchBytes, DefaultMaxBatchBytes)
	opt.FlushInterval = cmp.Or(opt.FlushInterval, DefaultFlushInterval)
	opt.RequestTimeout = cmp.Or(opt.RequestTimeout, DefaultRequestTimeout)
	opt.CloseTimeout = cmp.Or(opt.CloseTimeout, DefaultCloseTimeout)
	opt.backoff = cmp.Or(opt.backoff, defaultBackoff)
	opt.backoffTo = cmp.Or(opt.backoffTo, defaultBackoffTo)
	opt.pingAfter = cmp.Or(opt.pingAfter, defaultPingAfter)
	opt.pingWait = cmp.Or(opt.pingWait, defaultPingWait)
	if opt.now == nil {
		opt.now = time.Now
	}
	return &Client{
		opt:       opt,
		id:        id,
		base:      "https://" + u.Host,
		http:      newHTTP(id, opt),
		leaseHTTP: newHTTP(id, opt),
		producers: map[string]*Producer{},
	}, nil
}

// newHTTP returns an http.Client with a transport of its own, to the relay, with the ping timings of opt.
func newHTTP(id *identity, opt Options) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = id.tlsConfig()
	tr.Proxy = nil // the relay is reached directly; a proxy would end the TLS session somewhere else
	// A connection that has received nothing for pingAfter is pinged, and closed if the ping is not
	// answered within pingWait. Without it, an HTTP/2 connection that went silently dead keeps taking
	// requests: one that times out resets only its stream (W5-N4).
	tr.HTTP2 = &http.HTTP2Config{SendPingTimeout: opt.pingAfter, PingTimeout: opt.pingWait}
	return &http.Client{
		Transport: tr,
		// A redirect could lead anywhere, plaintext included. The answer is taken as it is.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// lane is a transport and the gate ahead of it: where a request goes.
type lane struct {
	http *http.Client
	gate *connGate
}

// main is the lane of every request but those of leases.
func (c *Client) main() lane { return lane{c.http, &c.conn} }

// leases is the lane of the lease requests of Consumers.
func (c *Client) leases() lane { return lane{c.leaseHTTP, &c.leaseConn} }

// Close closes every Producer, which delivers what it can within
// CloseTimeout, and the connections. The Producers close together, so Close
// takes about CloseTimeout however many topics there are. It returns the
// producers' errors, those of a topic's replaced Producers first, then the
// others in the order of their topics' names.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	producers := c.producers
	c.producers = nil
	errs := slices.Clone(c.retired)
	if c.dropped > 0 {
		errs = append(errs, fmt.Errorf("%d more producers had stopped with an error no retry can change", c.dropped))
	}
	c.mu.Unlock()
	names := slices.Sorted(maps.Keys(producers))
	closed := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			if err := producers[name].Close(); err != nil {
				closed[i] = fmt.Errorf("topic %s: %w", name, err)
			}
		})
	}
	wg.Wait()
	errs = append(errs, closed...) // Join drops the nils
	c.http.CloseIdleConnections()
	c.leaseHTTP.CloseIdleConnections()
	return errors.Join(errs...)
}

// statusError builds the error for an answer that is not a 200.
func (c *Client) statusError(resp *http.Response, body []byte) *StatusError {
	e := &StatusError{Status: resp.StatusCode, RetryAfter: retryAfter(resp.Header.Get("Retry-After"), c.opt.now())}
	if b, err := wire.DecodeError(body); err == nil {
		e.Code, e.Message, e.From, e.To, e.Expires = b.Code, b.Message, b.From, b.To, b.Expires
	}
	return e
}

// retryAfter reads a Retry-After header in either of its forms, whole seconds
// or an HTTP-date, as a delay from now. Anything else, and a time in the past,
// is no delay; a delay beyond maxRetryAfter is cut to it.
func retryAfter(v string, now time.Time) time.Duration {
	var d time.Duration
	secs, err := strconv.ParseInt(v, 10, 64)
	if errors.Is(err, strconv.ErrRange) && !strings.ContainsFunc(strings.TrimPrefix(v, "+"), func(r rune) bool { return r < '0' || r > '9' }) {
		// A number too big for an int64 is a long delay, not none. (ParseInt reports
		// the range before it reads on to a stray character, hence the check of v. A
		// minus sign is such a character, so a number too small for an int64 is no
		// delay, like any negative number.)
		return maxRetryAfter
	}
	if err == nil {
		if secs > int64(maxRetryAfter/time.Second) {
			return maxRetryAfter
		}
		// A negative number is no delay, and is not multiplied: below -9223372036 seconds
		// the product wraps, and a Retry-After of "-10000000000" would be a long delay.
		d = time.Duration(max(secs, 0)) * time.Second
	} else if at, err := http.ParseTime(v); err == nil {
		d = at.Sub(now)
	}
	return min(max(d, 0), maxRetryAfter)
}

// maxResponse bounds what the client reads of one answer: a read's records,
// which the relay cuts at a few MiB plus at most one large record.
const maxResponse = 128 << 20

// call makes one request and returns the body of a 200. Any other status is a
// *StatusError; a failure to reach the relay is the transport's error.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, lease string, body []byte) ([]byte, error) {
	return c.callOn(c.main(), ctx, method, path, query, lease, body)
}

// callOn is call on a lane.
func (c *Client) callOn(l lane, ctx context.Context, method, path string, query url.Values, lease string, body []byte) ([]byte, error) {
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	if lease != "" {
		req.Header.Set(wire.LeaseHeader, lease)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	answer, err := c.doOn(l, req, maxResponse)
	if err != nil {
		return nil, err
	}
	if len(answer) > maxResponse {
		return nil, fmt.Errorf("relay client: an answer of more than %d bytes", int64(maxResponse))
	}
	return answer, nil
}

// do sends req and returns the body of a 200, read up to okLimit+1 bytes: a
// longer body is the caller's to refuse. Any other status is a *StatusError,
// read from at most wire.MaxErrorBody bytes of its body. The relay's identity
// is learned from every answer.
func (c *Client) do(req *http.Request, okLimit int64) ([]byte, error) {
	return c.doOn(c.main(), req, okLimit)
}

// doOn is do on a lane.
func (c *Client) doOn(l lane, req *http.Request, okLimit int64) ([]byte, error) {
	req, connected := l.gate.enter(req)
	resp, err := l.http.Do(req)
	connected()
	if err != nil {
		return nil, shortened(err)
	}
	defer resp.Body.Close()
	c.id.learn(resp)
	limit := okLimit
	if resp.StatusCode != http.StatusOK {
		limit = wire.MaxErrorBody
	}
	answer, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.statusError(resp, answer)
	}
	return answer, nil
}

// connGate lets requests that begin together share the connection that the
// first of them makes. The transport dials once for each request that finds no
// connection, so K goroutines that start or reconnect together made K full TLS
// handshakes (a session cannot be resumed) and, from one address, could reach
// the relay's bound on connections per address. The gate holds the others
// until the first has its connection, which is the one HTTP/2 shares among
// them, and then lets every one of them go at once. It waits for the connection
// and not for the answer, so a long poll holds nobody. If that request fails to
// connect, the others go on to try for themselves, all together, so that a
// relay that cannot be reached costs them one more attempt and no more, not one
// attempt after another. Over HTTP/1.1, which cannot share, they dial as they
// always did.
type connGate struct {
	mu   sync.Mutex
	busy chan struct{} // open while a request is making its connection
}

// enter returns req and a function that the caller calls once the request has
// been answered or has failed. A request that finds none ahead of it is the one
// whose connection the others wait for; it traces the request so that they are
// let go when the transport has a connection for it, and the returned function
// lets them go if it never has one. Any other request returns when the first
// has its connection, or when its own context ends, and then goes to the
// transport, which gives it the shared connection or the error of its context.
func (g *connGate) enter(req *http.Request) (*http.Request, func()) {
	g.mu.Lock()
	if wait := g.busy; wait != nil {
		g.mu.Unlock()
		select {
		case <-wait:
		case <-req.Context().Done():
		}
		return req, func() {}
	}
	ch := make(chan struct{})
	g.busy = ch
	g.mu.Unlock()
	var once sync.Once
	release := func() {
		once.Do(func() {
			g.mu.Lock()
			g.busy = nil
			g.mu.Unlock()
			close(ch)
		})
	}
	trace := &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { release() }}
	return req.WithContext(httptrace.WithClientTrace(req.Context(), trace)), release
}

// maxTransportText is the longest message kept of a transport's error. They are
// a few hundred bytes, except that crypto/tls reads the relay's certificate
// before the pin is checked, and its parse error quotes the peer's own strings:
// a peer that is no relay sends 60 KB of URI and the error is 120 KB, for a
// shipper's log line or a command's output to carry.
const maxTransportText = 1 << 10

// cutError is an error whose message was cut. It wraps the original, so errors.Is
// and errors.As see what they did.
type cutError struct {
	err error
	msg string
}

func (e *cutError) Error() string { return e.msg }
func (e *cutError) Unwrap() error { return e.err }

// shortened returns err, or, if its message is longer than maxTransportText, an
// error that wraps it with the message cut.
func shortened(err error) error {
	if msg := err.Error(); len(msg) > maxTransportText {
		return &cutError{err, logbudget.Cut(msg, maxTransportText)}
	}
	return err
}

// control makes a request whose answer is a JSON body, within RequestTimeout.
// The relay may add fields within /v1; the client ignores those it does not know.
func control[T any](c *Client, ctx context.Context, method, path string, query url.Values, lease string, body any) (T, error) {
	return controlOn[T](c, c.main(), ctx, method, path, query, lease, body)
}

// controlOn is control on a lane.
func controlOn[T any](c *Client, l lane, ctx context.Context, method, path string, query url.Values, lease string, body any) (T, error) {
	var out T
	var raw []byte
	if body != nil {
		raw = wire.EncodeControl(body)
	}
	ctx, cancel := context.WithTimeout(ctx, c.opt.RequestTimeout)
	defer cancel()
	answer, err := c.callOn(l, ctx, method, path, query, lease, raw)
	// A GET answered 503 busy with a Retry-After was not processed (a relay whose
	// log did not answer in time, A1d-S3): it is asked again after the wait the
	// relay named, within RequestTimeout, and the last answer is returned when that
	// ends. A POST is the caller's to retry.
	for method == http.MethodGet {
		var se *StatusError
		if !errors.As(err, &se) || !se.notProcessed() {
			break
		}
		wait := time.NewTimer(se.RetryAfter)
		select {
		case <-ctx.Done():
			wait.Stop()
			return out, err
		case <-wait.C:
		}
		answer, err = c.callOn(l, ctx, method, path, query, lease, raw)
	}
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(answer, &out); err != nil {
		return out, unusable(err)
	}
	return out, nil
}

// unusable is the error for a 200 whose body the client cannot use.
func unusable(err error) error {
	return fmt.Errorf("relay client: unusable answer: %w", err)
}

// stopped is what a call that retries returns when its context ends. Where the
// attempts before had been answered with a version of the ack or of the record
// frames this client does not know, the answer is the cause worth naming, and it
// is joined to the context's error; errors.Is finds the context's error. Only
// Producer also keeps a refusal that is retried (a 5xx, a 429), so that
// errors.As finds its *StatusError; Reader and Stream keep only the unknown
// version.
func stopped(ctx context.Context, answer error) error {
	if answer == nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w (the relay's last answer: %w)", ctx.Err(), answer)
}

// permanent reports whether an error from call says not to try again.
func permanent(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Permanent()
}

// Topics returns the topics this client's principal may append to or read.
func (c *Client) Topics() ([]string, error) {
	resp, err := control[wire.TopicsResponse](c, context.Background(), http.MethodGet, "/v1/topics", nil, "", nil)
	return resp.Topics, err
}

// notConnected is the error of a request that failed before it had a connection: in
// the dial, the TLS handshake or the wait for one. That says the relay is not
// reachable, and nothing of what the link carries.
type notConnected struct{ error }

func (e notConnected) Unwrap() error { return e.error }

// timedOut reports whether err is a request that timed out on a connection it had
// made: the link did not carry the request and its answer in RequestTimeout. A
// dial that times out is a context.DeadlineExceeded to errors.Is as well, but a
// smaller request would not have been connected any sooner.
func timedOut(err error) bool {
	var nc notConnected
	return errors.Is(err, context.DeadlineExceeded) && !errors.As(err, &nc)
}

// postAppend sends one append request, already encoded, carrying n records
// from stream sequence first, and returns its ack. A refusal is a *StatusError.
// A 200 whose body is not an ack of exactly this request acknowledges nothing,
// and is an error worth retrying, which names its cause when the context ends.
func (c *Client) postAppend(ctx context.Context, topic string, body []byte, first uint64, n int) (wire.Ack, error) {
	ctx, cancel := context.WithTimeout(ctx, c.opt.RequestTimeout)
	defer cancel()
	var connected atomic.Bool // the hook runs on the transport's goroutine
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { connected.Store(true) }})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/v1/topics/"+url.PathEscape(topic)+"/append", bytes.NewReader(body))
	if err != nil {
		return wire.Ack{}, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	answer, err := c.do(req, wire.MaxErrorBody)
	if err != nil {
		if !connected.Load() {
			err = notConnected{err}
		}
		return wire.Ack{}, err
	}
	ack, err := wire.DecodeAck(answer)
	// Each count is checked against n before the sum: two huge counts can add up to
	// n by wrapping around 2^64.
	if err == nil && (ack.Accepted > uint64(n) || ack.Duplicates > uint64(n) || ack.Accepted+ack.Duplicates != uint64(n) || ack.HWM < first+uint64(n)-1) {
		err = fmt.Errorf("the ack %+v does not cover sequences %d to %d", ack, first, first+uint64(n)-1)
	}
	if err != nil {
		return wire.Ack{}, unusable(err)
	}
	return ack, nil
}
