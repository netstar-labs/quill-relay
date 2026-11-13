// Package client is the network client of a relay: a Producer that buffers
// records into one stream and retries until they are acknowledged as durable, and
// a Reader and Consumer with the shapes of quill's own, over the network.
//
// It refuses any endpoint that is not https.
package client

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Options configures a Client. The zero value of every field but Endpoint is
// its default.
type Options struct {
	// Endpoint is the relay's address, "https://host:port". Any other scheme
	// is refused: there is no plaintext mode.
	Endpoint string
	// MaxBufferBytes bounds the records a Producer holds that the relay has
	// not acknowledged (16 MiB). They are in memory only: a process that dies
	// loses them. A producer that must not lose records writes a local quill
	// log and ships it.
	MaxBufferBytes int
	// FlushBytes is the buffer size at which a Producer sends without waiting
	// for FlushInterval (64 KiB).
	FlushBytes int
	// FlushInterval is the longest a buffered record waits to be sent (250 ms).
	FlushInterval time.Duration
	// MaxBatchBytes bounds one request's records (1 MiB), well under a relay's
	// default body limit of 4 MiB. A relay that answers 413 makes the Producer
	// halve its batches, whatever this says.
	MaxBatchBytes int
	// RequestTimeout bounds one request, from sending it to reading the answer (30 s).
	RequestTimeout time.Duration
	// CloseTimeout is how long Close keeps trying to deliver what is buffered (10 s).
	CloseTimeout time.Duration
	// SyncAppends makes Append and AppendBatch return only when the relay has
	// acknowledged the records as durable.
	SyncAppends bool

	tlsConfig *tls.Config      // tests; the client's key and the relay's pins arrive with authentication
	now       func() time.Time // the clock; time.Now if nil
	backoff   time.Duration    // the first retry delay; 100 ms if zero
	backoffTo time.Duration    // the longest retry delay; 30 s if zero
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
)

var (
	// ErrInsecure reports an endpoint that is not https.
	ErrInsecure = errors.New("relay client: the endpoint must be https")
	// ErrBackpressure reports a full buffer while the relay is not taking
	// records. Nothing was buffered; the caller decides what to drop or when to try again.
	ErrBackpressure = errors.New("relay client: buffer full and the relay is not acknowledging")
	// ErrTooLarge reports a record or batch that can never fit the buffer.
	ErrTooLarge = errors.New("relay client: larger than MaxBufferBytes")
	// ErrClosed reports a call on a closed Producer or Client.
	ErrClosed = errors.New("relay client: closed")
	// ErrNotAppended reports a Sync of a sequence Append has not returned.
	ErrNotAppended = errors.New("relay client: sequence not appended")
	// ErrUndelivered reports records still unacknowledged when Close gave up.
	// They may or may not have been stored.
	ErrUndelivered = errors.New("relay client: records not acknowledged")
	// ErrConfig reports Options that cannot be used.
	ErrConfig = errors.New("relay client: invalid options")
)

// StatusError is a relay's refusal. Permanent says whether sending the same
// request again could ever succeed.
type StatusError struct {
	Status     int           // the HTTP status
	Code       string        // the error code, "" if the body was not the relay's
	Message    string        // for a person
	RetryAfter time.Duration // what the relay asked for, 0 if nothing
}

func (e *StatusError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("relay: status %d", e.Status)
	}
	return fmt.Sprintf("relay: %d %s: %s", e.Status, e.Code, e.Message)
}

// Permanent reports whether the status tells the client not to retry (G10): any
// 4xx but 429, and anything that is neither a success nor a 5xx. The status
// alone decides; the body never does.
func (e *StatusError) Permanent() bool {
	return e.Status != http.StatusTooManyRequests && (e.Status < 500 || e.Status > 599)
}

// Client is a connection pool to one relay.
type Client struct {
	opt  Options
	base string
	http *http.Client

	mu        sync.Mutex
	producers map[string]*Producer
	closed    bool
}

// Dial checks the options and returns a Client. It does not connect: the first
// request does.
func Dial(opt Options) (*Client, error) {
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
	def(&opt.MaxBufferBytes, DefaultMaxBufferBytes)
	def(&opt.FlushBytes, DefaultFlushBytes)
	def(&opt.MaxBatchBytes, DefaultMaxBatchBytes)
	dur(&opt.FlushInterval, DefaultFlushInterval)
	dur(&opt.RequestTimeout, DefaultRequestTimeout)
	dur(&opt.CloseTimeout, DefaultCloseTimeout)
	dur(&opt.backoff, defaultBackoff)
	dur(&opt.backoffTo, defaultBackoffTo)
	if opt.now == nil {
		opt.now = time.Now
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{}
	if opt.tlsConfig != nil {
		tr.TLSClientConfig = opt.tlsConfig.Clone()
	}
	tr.TLSClientConfig.MinVersion = tls.VersionTLS13
	tr.Proxy = nil // the relay is reached directly; a proxy would end the TLS session somewhere else
	return &Client{
		opt:  opt,
		base: "https://" + u.Host,
		http: &http.Client{
			Transport: tr,
			// A redirect could lead anywhere, plaintext included. The answer is taken as it is.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		producers: map[string]*Producer{},
	}, nil
}

// Close closes every Producer, which delivers what it can within
// CloseTimeout, and the connections. It returns the producers' errors.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	producers := c.producers
	c.producers = nil
	c.mu.Unlock()
	var errs []error
	for _, p := range producers {
		if err := p.Close(); err != nil {
			errs = append(errs, fmt.Errorf("topic %s: %w", p.topic, err))
		}
	}
	c.http.CloseIdleConnections()
	return errors.Join(errs...)
}

// statusError builds the error for an answer that is not a 200.
func (c *Client) statusError(resp *http.Response, body []byte) *StatusError {
	e := &StatusError{Status: resp.StatusCode, RetryAfter: retryAfter(resp.Header.Get("Retry-After"), c.opt.now())}
	if b, err := wire.DecodeError(body); err == nil {
		e.Code, e.Message = b.Code, b.Message
	}
	return e
}

// retryAfter reads a Retry-After header in either of its forms, whole seconds
// or an HTTP-date, as a delay from now. Anything else, and a time in the past,
// is no delay; a delay beyond maxRetryAfter is cut to it.
func retryAfter(v string, now time.Time) time.Duration {
	var d time.Duration
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		if secs > int64(maxRetryAfter/time.Second) {
			return maxRetryAfter
		}
		d = time.Duration(secs) * time.Second
	} else if at, err := http.ParseTime(v); err == nil {
		d = at.Sub(now)
	}
	return min(max(d, 0), maxRetryAfter)
}
