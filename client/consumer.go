package client

import (
	"context"
	"errors"
	"iter"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Consumer is a named consumer of a topic, kept on the relay: a name, a
// committed offset, and this client's exclusive lease on it. Its methods have
// the shapes of quill's Consumer. Reading does not move the offset; Commit
// does. A Consumer is safe for concurrent use.
//
// The lease is renewed in the background for as long as the Consumer is open,
// so a slow handler does not lose it. If it is lost anyway (the relay
// restarted, or could not be reached for the lease's length), every method
// that asks the relay returns an error matching ErrLeaseLost: take the consumer
// again and resume from its Offset.
type Consumer struct {
	r    *Reader
	name string
	ttl  time.Duration

	ctx    context.Context // the renewing goroutine's; cancelled by Close, to end a renewal in flight
	cancel context.CancelFunc
	done   chan struct{} // closed when the renewing goroutine has ended

	renewLog logbudget.Budget // a failed renewal is logged once a minute; used by the renewing goroutine only

	cmu sync.Mutex // held across a commit's round trip, so the relay applies commits in the order their answers are taken

	mu        sync.Mutex
	token     string
	offset    uint64 // the committed offset
	protected bool
	closed    bool
}

// Consumer takes the lease on a named consumer, creating the consumer at the
// first retained sequence if it does not exist. opts are quill's: Protect sets
// or clears protection, and Rewind takes a consumer whose offset is ahead of
// the log. If another client holds the lease, the error matches ErrLeaseHeld.
func (r *Reader) Consumer(name string, opts quill.ConsumerOptions) (*Consumer, error) {
	req := wire.LeaseRequest{Rewind: opts.Rewind}
	switch opts.Protect {
	case quill.ProtectOn:
		req.Protect = wire.ProtectOn
	case quill.ProtectOff:
		req.Protect = wire.ProtectOff
	}
	c := &Consumer{r: r, name: name, done: make(chan struct{})}
	resp, err := controlOn[wire.LeaseResponse](r.c, r.c.leases(), context.Background(), http.MethodPost, c.path("/lease"), nil, "", req)
	if err != nil {
		return nil, err
	}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	c.token, c.offset, c.protected = resp.Token, resp.Offset, resp.Protected
	c.ttl = leaseTTL(resp.TTLMillis)
	go c.keep()
	return c, nil
}

// What the client takes of a lease's length, which the relay states in an answer: a
// length of 0 or below, or beyond what a Duration holds, would make the renewal loop
// spin or never run. A length that is not positive is the relay's default of 30 s
// (the answer did not say), a long one is held to maxLeaseTTL (renewing more often
// than the relay needs costs a request; less often loses the lease), and a short one
// is renewed no oftener than minRenew: a relay may be set to a lease of a few
// hundred milliseconds, and a shorter one than minRenew * 3 would be lost.
const (
	defaultLeaseTTL = 30 * time.Second
	maxLeaseTTL     = 10 * time.Minute
	minRenew        = 100 * time.Millisecond
)

// leaseTTL is the lease length the relay gave, in milliseconds, as the client takes it.
func leaseTTL(ms int64) time.Duration {
	if ms <= 0 {
		return defaultLeaseTTL
	}
	return time.Duration(min(ms, int64(maxLeaseTTL/time.Millisecond))) * time.Millisecond
}

func (c *Consumer) path(rest string) string {
	return c.r.path("/consumers/" + url.PathEscape(c.name) + rest)
}

func (c *Consumer) leaseToken() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

// usable returns the error every method gives once the Consumer is closed.
func (c *Consumer) usable() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	return nil
}

// renew makes one lease request under the token, on the lane of the leases: a
// connection that carries the lease requests of the Client's Consumers (the
// take, the renewals, the release) and nothing else.
func (c *Consumer) renew(ctx context.Context, req wire.LeaseRequest) (wire.LeaseResponse, error) {
	return controlOn[wire.LeaseResponse](c.r.c, c.r.c.leases(), ctx, http.MethodPost, c.path("/lease"), nil, c.leaseToken(), req)
}

// keep renews the lease three times in its length until Close, or until the
// relay says it is gone. A renewal is bounded by the interval between renewals,
// not by RequestTimeout (which is as long as the lease by default): one that
// went into a dead connection ends in time for the next to be made inside the
// lease. A renewal that fails for any reason but a lost lease is logged, once a
// minute, and the loop goes on.
func (c *Consumer) keep() {
	defer close(c.done)
	every := max(c.ttl/3, minRenew)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-tick.C:
			ctx, cancel := context.WithTimeout(c.ctx, every)
			var used atomic.Pointer[net.Conn] // the connection the request went on
			ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
				GotConn: func(i httptrace.GotConnInfo) { used.Store(&i.Conn) },
			})
			_, err := c.renew(ctx, wire.LeaseRequest{})
			cancel()
			if err == nil {
				continue
			}
			if errors.Is(err, ErrLeaseLost) {
				return
			}
			if c.ctx.Err() != nil {
				return // Close ended the renewal
			}
			if conn := used.Load(); conn != nil && timedOut(err) {
				// The connection may be dead without having said so, and the next renewal would
				// go into it as well: the transport keeps a connection whose request was
				// cancelled. Closing it makes the next renewal dial. It is a connection
				// that carries lease requests only (Client.leaseHTTP), so no read or commit is
				// on it.
				(*conn).Close()
			}
			if ok, held := c.renewLog.Allow("", time.Now()); ok {
				c.r.c.opt.Logger.Warn("a lease renewal failed: the lease is lost if the relay is not reached within its length",
					"topic", c.r.topic, "consumer", c.name, "err", err, "held_back", held)
			}
		}
	}
}

// Name returns the consumer's name.
func (c *Consumer) Name() string { return c.name }

// Offset returns the committed offset: the next central sequence to read.
func (c *Consumer) Offset() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.offset
}

// Protected reports the flag the relay has stored for this consumer: that its
// retention is to keep the consumer's unread segments. It is true of a stale
// consumer too, which the relay's consumer_ttl has found stale and no longer holds
// segments back for; ConsumerInfo.Stale says so.
func (c *Consumer) Protected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.protected
}

// commit sends a commit or a seek and takes the offset the relay stored. Commits
// are one at a time: the relay answers each with the offset it stored at that
// moment, and answers to overlapping commits can arrive in either order, so the
// cache would end at the last answer taken, not the relay's last commit. The
// request is bounded by the client's request timeout, so a commit waits at most
// that long behind another.
func (c *Consumer) commit(req wire.CommitRequest) error {
	c.cmu.Lock()
	defer c.cmu.Unlock()
	if err := c.usable(); err != nil {
		return err
	}
	resp, err := control[wire.OffsetResponse](c.r.c, context.Background(), http.MethodPut, c.path("/offset"), nil, c.leaseToken(), req)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.offset = resp.Offset
	c.mu.Unlock()
	return nil
}

// Commit stores next as the offset: the idiom is Commit(lastRead + 1). It has
// quill's durability: it survives a relay crash, and after the relay host's
// operating system crashes it may roll back, never forward. An error means the
// offset may or may not have been stored.
func (c *Consumer) Commit(next uint64) error { return c.commit(wire.CommitRequest{Next: &next}) }

// SeekToTime commits the first central sequence stored at or after t, taken to
// whole seconds and rounded down: the offset may be that of a record stored in
// the second before t.
func (c *Consumer) SeekToTime(t time.Time) error {
	at := t.Unix()
	return c.commit(wire.CommitRequest{Time: &at})
}

// Lag returns Head + 1 − Offset: the records not yet read, and 0 when the offset
// is above Head + 1. It is a renewal of the lease, which it extends, and it
// returns what the relay answers.
func (c *Consumer) Lag() (uint64, error) {
	if err := c.usable(); err != nil {
		return 0, err
	}
	resp, err := c.renew(context.Background(), wire.LeaseRequest{})
	return resp.Lag, err
}

// Read reads from the committed offset without committing, at most limit
// records (limit <= 0 leaves the number to the relay, up to 262,144).
func (c *Consumer) Read(limit int) ([]Record, error) {
	if err := c.usable(); err != nil {
		return nil, err
	}
	return c.r.read(context.Background(), c.Offset(), limit, 0, c)
}

// ReadWait is Read, waiting until there is a record at the offset.
func (c *Consumer) ReadWait(ctx context.Context, limit int) ([]Record, error) {
	if err := c.usable(); err != nil {
		return nil, err
	}
	return c.r.readWait(ctx, c.Offset(), limit, c)
}

// iterate is Records and Follow: from the committed offset, each call.
func (c *Consumer) iterate(ctx context.Context, wait bool) iter.Seq2[Record, error] {
	return func(yield func(Record, error) bool) {
		if err := c.usable(); err != nil {
			yield(Record{}, err)
			return
		}
		cursor := c.Offset()
		c.r.follow(ctx, &cursor, wait, c)(yield)
	}
}

// Records yields the records from the committed offset up to the head as it
// is now.
func (c *Consumer) Records(ctx context.Context) iter.Seq2[Record, error] {
	return c.iterate(ctx, false)
}

// Follow yields the records from the committed offset and then waits for
// more, until the context ends.
func (c *Consumer) Follow(ctx context.Context) iter.Seq2[Record, error] {
	return c.iterate(ctx, true)
}

// Close releases the lease, so another client can take the consumer at once.
// The consumer and its offset stay on the relay.
// A renewal in flight is cancelled, so against a relay that does not answer,
// Close takes at most RequestTimeout, for the release.
func (c *Consumer) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	c.closed = true
	c.mu.Unlock()
	c.cancel() // a renewal in flight ends; the release below is the one request Close waits for
	<-c.done
	_, err := c.renew(context.Background(), wire.LeaseRequest{Release: true})
	if errors.Is(err, ErrLeaseLost) {
		return nil // it is released either way
	}
	return err
}
