package client

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// recordOverhead is what a buffered record counts beside its payload.
const recordOverhead = 16

// batchLen is how many of count buffered records go into one request: at most
// limit when limit is not zero, and as many as fit maxBytes counting
// recordOverhead beside each payload, but always at least one. payload gives
// the size of record i.
func batchLen(count, limit, maxBytes int, payload func(i int) int) int {
	n, size := 0, 0
	for n < count && (limit == 0 || n < limit) {
		size += payload(n) + recordOverhead
		if n > 0 && size > maxBytes {
			break
		}
		n++
	}
	return n
}

// slowLimit is the batch size a request that timed out teaches. A link too slow
// to carry a full batch in RequestTimeout never answers it, however often it is
// sent again (a timeout before the connection was made is not that: see timedOut), so the batch is halved and sent again at once. A 408, the
// relay's read_timeout firing on the upload, is the same slow link seen from the
// relay's end, and teaches the same. The relay stores
// each sequence once, so a halved batch whose records the timed-out request had
// stored is acknowledged as duplicates. It is kept apart from the limit a 413
// sets, which is the relay's refusal and sticks: this is a spell of the link and
// grows back, doubling after calmRuns requests that the limit itself held down.
type slowLimit struct {
	records int // records per request; 0 is no limit
	calm    int // requests at the limit answered since it last changed
}

// calmRuns is how many requests at the limit must be answered before it doubles.
const calmRuns = 8

// apply returns limit, the sticky one, lowered to the slow limit if that is lower.
func (l *slowLimit) apply(limit int) int {
	if l.records > 0 && (limit == 0 || l.records < limit) {
		return l.records
	}
	return limit
}

// timedOut records that a request of n records got no answer in time. n is at
// least 2: a single record cannot be made smaller.
func (l *slowLimit) timedOut(n int) { l.records, l.calm = n/2, 0 }

// answered records that a request of n records was acknowledged. A request
// below the limit says nothing of what the link carries at it, so a short last
// batch counts for nothing and does not lift the limit. The limit goes when it
// reaches more records than a batch of maxBatchBytes can hold.
func (l *slowLimit) answered(n, maxBatchBytes int) {
	if l.records == 0 || n < l.records {
		return
	}
	if l.calm++; l.calm < calmRuns {
		return
	}
	l.calm = 0
	if l.records *= 2; l.records > maxBatchBytes/recordOverhead {
		l.records = 0
	}
}

type record struct {
	at      int64
	payload []byte
}

// Producer appends records to one topic on one stream. The stream has a random
// ID and numbers its records from 1, so the relay stores each record once
// however often a request is retried. A Producer is safe for concurrent use.
type Producer struct {
	c     *Client
	topic string
	id    envelope.StreamID

	ctx    context.Context // cancelled when Close gives up
	cancel context.CancelFunc
	wake   chan struct{} // tells the sender there is work; buffered, never blocks
	quit   chan struct{} // closed by the first Close, to wake a sender asleep in a backoff
	done   chan struct{} // closed when the sender has stopped

	mu      sync.Mutex
	recs    []record      // not yet acknowledged; recs[0] is sequence acked+1
	bytes   int           // their size
	next    uint64        // the next sequence Append assigns
	acked   uint64        // every sequence up to here is durable on the relay
	err     error         // permanent: the relay refused, and no retry can help
	failing bool          // the last attempt did not get an acknowledgement
	unsure  bool          // a request ended with no acknowledgement and may have been stored, and records are still unacknowledged
	answer  error         // the relay's last answer that was retried (a 5xx, a 429, a version this client does not know, a key not pinned), until an acknowledgement
	closing bool          // Close was called
	limit   int           // records per request after a 413 halved it; 0 is no limit
	slow    slowLimit     // records per request after a timeout or a 408 halved it; it grows back
	gaps    uint64        // acknowledgements that reported a gap
	changed chan struct{} // closed and replaced whenever acked, err or failing change

	gapLog logbudget.Budget // a gap is logged once a minute; every one is counted in gaps
}

// Topic returns the Producer for a topic, creating it on the first call. A
// Client has one Producer, and so one stream, per topic, until that Producer
// stops with an error no retry can change (the relay refused it for good): Topic
// then returns a new Producer, on a new stream, and the old one stays as it was,
// unusable, with the error that stopped it. Close of the Client reports that error
// too. Topic has no error: on a closed Client, or with an invalid topic name, it
// returns a Producer that is already stopped. On a closed Client its Append
// returns ErrClosed and its Close returns nil; with an invalid name its Append
// returns an error wrapping ErrConfig and its Close returns that error. Neither
// ever has records to be ErrUndelivered, and a Sync of either returns
// ErrNotAppended, since no sequence was returned.
func (c *Client) Topic(name string) *Producer {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.producers[name]; p != nil {
		if !p.stopped() {
			return p
		}
		c.retire(p)
	}
	p := &Producer{c: c, topic: name, next: 1, wake: make(chan struct{}, 1), quit: make(chan struct{}), done: make(chan struct{}), changed: make(chan struct{})}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	crand.Read(p.id[:])
	switch {
	case c.closed:
		p.err = ErrClosed
	case !codec.ValidName(name):
		p.err = fmt.Errorf("%w: topic name %q", ErrConfig, name)
	}
	if p.err != nil {
		close(p.done)
		return p
	}
	c.producers[name] = p
	go p.run()
	return p
}

// stopped reports whether the Producer has stopped with an error that no retry
// can change. Only a Producer that was made to run can be in that state: one made
// closed or with a bad name is never handed out twice.
func (p *Producer) stopped() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err != nil
}

// retire closes a Producer that has stopped, and keeps the error that Close of it
// gives, for Close of the Client. The caller holds c.mu. The sender has stopped or
// is about to, so Close does not wait for long, and the old Producer is left
// closed: Append and Sync on it return the error that stopped it, as before.
func (c *Client) retire(p *Producer) {
	if err := p.Close(); err != nil {
		if len(c.retired) < maxRetired {
			c.retired = append(c.retired, fmt.Errorf("topic %s: %w", p.topic, err))
		} else {
			c.dropped++
		}
	}
}

// Gaps returns how many acknowledgements have reported a gap: stream sequences the
// relay never received before the first record it stored from a request. A Producer
// sends each record only after every one before it was acknowledged, so a gap says
// the relay's mark for this stream is below the first sequence sent. Either it
// lost records it had acknowledged as durable (for instance a log restored from a
// backup), or it forgot the stream, idle past its stream_ttl or evicted from a
// full table (decision 14), and nothing was lost: the records are in its log, and
// the gap is the trace of the forgetting. A gap does not tell which; the relay's
// stat counts of evicted and expired streams may, but they count only since the
// relay opened the topic's log, so a restart resets them. Every one is counted
// here. The Producer logs at Error through the client's Logger the first, and
// then at most one a minute, with the number held back since the last line in
// its held_back attribute, so a relay that reports a gap with every
// acknowledgement does not set the size of the log; delivery goes on as it did.
func (p *Producer) Gaps() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.gaps
}

// Acked returns the highest stream sequence the relay has acknowledged as
// durable, which is how many records of the stream are known to be stored. It
// counts only what the relay has acknowledged: records of an earlier request
// that the relay stored but whose answer was lost are not counted until a
// later answer covers them. Once the Producer has stopped because the relay
// refused for good, a request refused for good stored nothing, but Acked can
// still be lower than the number stored, by the records of such an earlier
// request, which the refusal did not cover; MaybeStored says whether there can be any.
func (p *Producer) Acked() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.acked
}

// MaybeStored reports whether the relay may hold records that Acked does not count:
// a request carrying records that are still unacknowledged was sent and ended with no
// answer (a timeout, a dropped connection) or a 5xx, which do not say that nothing was
// stored. After a refusal for good, Acked is then a lower bound of the records stored,
// not their number. It is false again once every record sent has been acknowledged.
func (p *Producer) MaybeStored() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.unsure
}

// StreamID returns the producer's stream ID.
func (p *Producer) StreamID() envelope.StreamID { return p.id }

// Append buffers one record and returns its stream sequence. The record is
// durable on the relay once Sync of that sequence returns nil. When the buffer
// is full, Append waits for room while the relay is acknowledging, and fails
// at once with ErrBackpressure once an attempt to send has failed and none
// has been acknowledged since: nothing is dropped silently. A relay that takes
// a request and does not answer is not known to be failing until that request
// times out, so against one Append can wait up to RequestTimeout before it
// returns ErrBackpressure. It has no context to cancel it; a caller that
// cannot wait appends from a goroutine of its own.
func (p *Producer) Append(payload []byte) (uint64, error) {
	return p.AppendBatch([][]byte{payload})
}

// AppendBatch buffers records with consecutive sequences and returns the
// first. Either all of them are buffered or none. With SyncAppends the records
// are buffered before the wait for their acknowledgement, so it can return first
// together with an error, which is Sync's: the records are then buffered, and
// may yet be delivered. Each record counts its payload and 16 bytes more against
// MaxBufferBytes.
func (p *Producer) AppendBatch(payloads [][]byte) (uint64, error) {
	size := 0
	for _, pl := range payloads {
		n := len(pl) + recordOverhead
		size += n
	}
	if size > p.c.opt.MaxBufferBytes {
		return 0, fmt.Errorf("%w: %d bytes of records, and MaxBufferBytes is %d", ErrTooLarge, size, p.c.opt.MaxBufferBytes)
	}
	p.mu.Lock()
	for {
		switch {
		case p.err != nil:
			p.mu.Unlock()
			return 0, p.err
		case p.closing:
			p.mu.Unlock()
			return 0, ErrClosed
		}
		if p.bytes+size <= p.c.opt.MaxBufferBytes {
			break
		}
		if p.failing {
			p.mu.Unlock()
			return 0, ErrBackpressure
		}
		changed := p.changed
		p.mu.Unlock()
		p.kick() // room comes only from an acknowledgement
		<-changed
		p.mu.Lock()
	}
	if len(payloads) == 0 {
		p.mu.Unlock()
		return 0, nil
	}
	first, now := p.next, p.c.opt.now().Unix()
	for _, pl := range payloads {
		p.recs = append(p.recs, record{at: now, payload: bytes.Clone(pl)})
	}
	p.next += uint64(len(payloads))
	p.bytes += size
	full := p.bytes >= p.c.opt.FlushBytes
	p.mu.Unlock()
	if p.c.opt.SyncAppends {
		return first, p.Sync(context.Background(), first+uint64(len(payloads))-1)
	}
	if full {
		p.kick()
	}
	return first, nil
}

func (p *Producer) kick() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Flush sends what is buffered now, without waiting for FlushInterval, and
// returns without waiting for the answer. It returns the error that stopped
// the Producer, if one has.
func (p *Producer) Flush() error {
	p.kick()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}

// Sync sends what is buffered and waits until the relay has acknowledged every
// record up to seq as durable. An error means unknown, not lost: the records
// may be stored, and the Producer keeps retrying after a cancelled context. The
// context's error is joined with the relay's last answer when that was a retried
// refusal (a 5xx or a 429, as a *StatusError), of a version this client does not
// know, or a relay whose key is not pinned (ErrPin), and no acknowledgement has
// come since. A seq that Append has not returned
// is a caller's mistake, not an unknown: Sync returns ErrNotAppended. A Producer
// that the relay refused for good returns that refusal's *StatusError, which does
// not match ErrClosed. A Producer that was closed with seq unacknowledged returns
// an error that wraps ErrClosed.
func (p *Producer) Sync(ctx context.Context, seq uint64) error {
	p.kick()
	for {
		p.mu.Lock()
		acked, next, err, changed := p.acked, p.next, p.err, p.changed
		p.mu.Unlock()
		switch {
		case seq == 0 || seq >= next:
			return fmt.Errorf("%w: %d", ErrNotAppended, seq)
		case acked >= seq:
			return nil
		case err != nil:
			return err
		}
		select {
		case <-changed:
		case <-ctx.Done():
			p.mu.Lock()
			answer := p.answer
			p.mu.Unlock()
			return stopped(ctx, answer)
		case <-p.done:
			// The sender stopped; one more look, then the records are undelivered.
			p.mu.Lock()
			acked, err = p.acked, p.err
			p.mu.Unlock()
			if acked >= seq {
				return nil
			}
			return errors.Join(ErrClosed, err)
		}
	}
}

// Close delivers what is buffered, for at most CloseTimeout, and stops the
// Producer. A sender waiting out a backoff or a Retry-After tries again at once
// instead, so that a relay that has come back is not missed. It returns nil
// when everything was acknowledged. Otherwise the error wraps ErrUndelivered,
// with the number of records left and the sequence of the first, if any were;
// and, if the relay refused for good, is that error joined with the first, so
// that errors.Is finds ErrUndelivered and errors.As the *StatusError. The
// ErrUndelivered error is joined with the relay's last answer when that was a
// retried refusal (a 5xx or a 429), of a version this client does not know, or a
// relay whose key is not pinned, and no acknowledgement has come since: errors.As
// finds the *StatusError of a refusal, and errors.Is finds ErrPin.
func (p *Producer) Close() error {
	p.mu.Lock()
	already := p.closing
	p.closing = true
	if !already {
		close(p.quit)
	}
	p.signal() // an Append waiting for room returns ErrClosed
	p.mu.Unlock()
	if !already {
		p.kick()
		t := time.AfterFunc(p.c.opt.CloseTimeout, p.cancel)
		defer t.Stop()
	}
	<-p.done
	p.cancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	var undelivered error
	if n := len(p.recs); n > 0 {
		undelivered = fmt.Errorf("%w: %d records of stream %x, from sequence %d", ErrUndelivered, n, p.id, p.acked+1)
		if p.answer != nil {
			undelivered = fmt.Errorf("%w (the relay's last answer: %w)", undelivered, p.answer)
		}
	}
	if p.err != nil && !errors.Is(p.err, ErrClosed) {
		if undelivered == nil {
			return p.err
		}
		return errors.Join(p.err, undelivered)
	}
	return undelivered
}

// signal wakes everything waiting on a state change. The caller holds p.mu.
func (p *Producer) signal() {
	close(p.changed)
	p.changed = make(chan struct{})
}

// run is the sender. It waits for a kick or for FlushInterval, then sends
// until the buffer is empty, so nothing is sent before one of the two.
func (p *Producer) run() {
	defer close(p.done)
	tick := time.NewTicker(p.c.opt.FlushInterval)
	defer tick.Stop()
	for {
		select {
		case <-p.wake:
		case <-tick.C:
		case <-p.ctx.Done():
			return
		}
		if !p.drain() {
			return
		}
	}
}

// drain sends until the buffer is empty, retrying as long as it takes. It
// returns false when the Producer is finished: closed and empty, refused for
// good, or given up on by Close.
func (p *Producer) drain() bool {
	attempt := 0
	quit := p.quit
	for {
		p.mu.Lock()
		pending, closing := len(p.recs), p.closing
		p.mu.Unlock()
		if pending == 0 {
			return !closing
		}
		wait, shrunk, err := p.send()
		p.mu.Lock()
		var se *StatusError
		switch {
		case err == nil:
			attempt = 0
			p.answer = nil
			if p.failing {
				p.failing = false
				p.signal()
			}
		case errors.As(err, &se) && se.Permanent():
			p.err = err
			p.signal()
			p.mu.Unlock()
			return false
		default:
			// The relay is unreachable or asked for a retry, or a request timed out.
			// The records stay buffered, and a full buffer now refuses instead of waiting.
			if se != nil || errors.Is(err, wire.ErrVersion) || errors.Is(err, ErrPin) {
				p.answer = err // kept to be named when Sync or Close gives up
			}
			if se == nil || se.Status >= 500 { // no answer, or one that does not say nothing was stored
				p.unsure = true
			}
			if !p.failing {
				p.failing = true
				p.signal()
			}
			if !shrunk { // a halved batch is sent at once, and is no further attempt
				attempt++
				wait = max(wait, backoff(p.c.opt.backoff, p.c.opt.backoffTo, attempt))
			}
		}
		p.mu.Unlock()
		if wait > 0 {
			select {
			case <-time.After(wait):
			case <-quit:
				// Close was called: the relay may be back, and CloseTimeout may be
				// shorter than this wait. Try once more now, whatever the relay
				// asked; the waits after that are kept.
				quit = nil
			case <-p.ctx.Done():
				return false
			}
		}
	}
}

// backoff is the delay before retry number attempt: doubling from base to
// limit, with up to a quarter taken off at random so that clients that failed
// together do not return together.
func backoff(base, limit time.Duration, attempt int) time.Duration {
	d := base
	for i := 1; i < attempt && d < limit; i++ {
		d *= 2
	}
	d = min(d, limit)
	return d - time.Duration(rand.Int64N(int64(d)/4+1))
}

// send posts one request, the oldest buffered records that fit a batch, and
// applies the answer. It returns a delay the relay asked for and the error
// that says the records were not acknowledged. shrunk says the error was a
// request that timed out, or a 408, and the batch was halved for the next one,
// which is sent at once: the link is slow, not down.
func (p *Producer) send() (wait time.Duration, shrunk bool, err error) {
	p.mu.Lock()
	first := p.acked + 1
	n := batchLen(len(p.recs), p.slow.apply(p.limit), p.c.opt.MaxBatchBytes, func(i int) int { return len(p.recs[i].payload) })
	body := wire.AppendRequestHeader(nil, p.id, first, n)
	for _, r := range p.recs[:n] {
		body = wire.AppendRequestRecord(body, r.at, r.payload)
	}
	p.mu.Unlock()

	ack, err := p.c.postAppend(p.ctx, p.topic, body, first, n)
	var se *StatusError
	if errors.As(err, &se) {
		if se.Status == http.StatusRequestEntityTooLarge && n > 1 {
			// The batch is too big for this relay: halve it and send again at
			// once. A single record that is too large is permanent.
			p.mu.Lock()
			p.limit = n / 2
			p.mu.Unlock()
			return 0, false, nil
		}
		if se.Status == http.StatusRequestTimeout && n > 1 {
			// The relay's read timeout fired on the upload: the link did not carry n
			// records in it. The same slow link as the request's own timeout below, and
			// the same remedy: the relay stored nothing, and a smaller batch may arrive.
			p.mu.Lock()
			p.slow.timedOut(n)
			p.mu.Unlock()
			return 0, true, se
		}
		return se.RetryAfter, false, se
	}
	if timedOut(err) && n > 1 {
		// The request's own timeout (p.ctx has no deadline): the link did not carry
		// n records in RequestTimeout. Halve the batch, as for a 413. The records
		// are still unacknowledged, so the Producer is failing until one is.
		p.mu.Lock()
		p.slow.timedOut(n)
		p.mu.Unlock()
		return 0, true, err
	}
	if err != nil {
		return 0, false, err
	}
	if ack.Gap > 0 {
		// The records are stored, but the relay never received the sequences just before
		// them, which this Producer had been told were durable. Either the relay lost
		// them or it forgot the stream (decision 14), when nothing was lost; the text
		// below names both. Said before the acknowledgement is applied, so that a
		// Sync that returns has it in the log.
		// Once a minute: a relay that says it with every acknowledgement does not set
		// the size of the log.
		if ok, held := p.gapLog.Allow("", time.Now()); ok {
			p.c.opt.Logger.Error("the relay reports a gap before records of a producer's stream: records it acknowledged earlier may be missing: the relay lost them or forgot the stream",
				"topic", p.topic, "stream", fmt.Sprintf("%x", p.id), "gap", ack.Gap, "before", first+ack.Duplicates, "hwm", ack.HWM, "held_back", held)
		}
	}
	p.mu.Lock()
	if ack.Gap > 0 {
		p.gaps++
	}
	p.slow.answered(n, p.c.opt.MaxBatchBytes)
	for i := range p.recs[:n] {
		p.bytes -= len(p.recs[i].payload) + recordOverhead
	}
	p.recs = slices.Delete(p.recs, 0, n)
	p.acked += uint64(n)
	if len(p.recs) == 0 {
		p.unsure = false
	}
	p.signal()
	p.mu.Unlock()
	return 0, false, nil
}
