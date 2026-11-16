package client

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/netstar-labs/quill"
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
	resp, err := control[wire.LeaseResponse](r.c, context.Background(), http.MethodPost, c.path("/lease"), nil, "", req)
	if err != nil {
		return nil, err
	}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	c.token, c.offset, c.protected = resp.Token, resp.Offset, resp.Protected
	c.ttl = time.Duration(resp.TTLMillis) * time.Millisecond
	go c.keep()
	return c, nil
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

// renew makes one lease request under the token.
func (c *Consumer) renew(ctx context.Context, req wire.LeaseRequest) (wire.LeaseResponse, error) {
	return control[wire.LeaseResponse](c.r.c, ctx, http.MethodPost, c.path("/lease"), nil, c.leaseToken(), req)
}

// keep renews the lease three times in its length until Close, or until the
// relay says it is gone.
func (c *Consumer) keep() {
	defer close(c.done)
	tick := time.NewTicker(max(c.ttl/3, time.Millisecond))
	defer tick.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-tick.C:
			if _, err := c.renew(c.ctx, wire.LeaseRequest{}); errors.Is(err, ErrLeaseLost) {
				return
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

// Protected reports whether the relay's retention keeps this consumer's
// unread segments.
func (c *Consumer) Protected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.protected
}

// commit sends a commit or a seek and takes the offset the relay stored.
func (c *Consumer) commit(req wire.CommitRequest) error {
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
func (c *Consumer) Commit(next uint64) error { return c.commit(wire.CommitRequest{Next: next}) }

// SeekToTime commits the first central sequence stored at or after t.
func (c *Consumer) SeekToTime(t time.Time) error {
	at := t.Unix()
	return c.commit(wire.CommitRequest{Time: &at})
}

// Lag returns Head + 1 − Offset: the records not yet read.
func (c *Consumer) Lag() (uint64, error) {
	if err := c.usable(); err != nil {
		return 0, err
	}
	resp, err := c.renew(context.Background(), wire.LeaseRequest{})
	return resp.Lag, err
}

// Read reads from the committed offset without committing, at most limit
// records.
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
