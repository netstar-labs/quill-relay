package client

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// StreamRecord is one record sent on a Stream.
type StreamRecord struct {
	SourceAt int64 // the record's own time, whole Unix seconds
	Payload  []byte
}

// Ack is the relay's answer to records it has made durable.
type Ack struct {
	Accepted   uint64 // records stored by this call
	Duplicates uint64 // records the relay already had
	Gap        uint64 // stream sequences the relay never received, just before the first accepted record
	HWM        uint64 // the stream's high-water mark on the relay now
}

// StreamState is what the relay knows of a stream.
type StreamState struct {
	Known bool   // the relay has records of this stream
	HWM   uint64 // its high-water mark
	// LastSum, when HasSum, is the checksum (see RecordSum) of the record the
	// relay stored at HWM. The relay has none to give when that record is no
	// longer in its log, or the mark was reset below it.
	LastSum uint32
	HasSum  bool
	// Resets is how many times the relay has seen the stream's sequence fall: an
	// operator's reset, or records of a stream it had forgotten stored again. A
	// mark that was lowered by a reset has no sum until a record is stored above
	// it, so a caller that finds no sum can tell a reset mark from a record the
	// relay deleted only when this is zero.
	Resets int
}

// RecordSum is the checksum a caller compares with StreamState.LastSum to tell
// whether its record at the relay's mark is the record the relay stored.
func RecordSum(sourceAt int64, payload []byte) uint32 { return wire.RecordSum(sourceAt, payload) }

// Stream sends records on a stream whose ID and sequences the caller chooses.
// It is what a shipper uses: the ID is the edge log's and the sequences are
// the edge log's own. A Producer is the simpler way to append: it chooses both.
// A Stream is not safe for concurrent use.
type Stream struct {
	c     *Client
	topic string
	id    envelope.StreamID
	limit int       // records per request after a 413 halved it; 0 is no limit
	slow  slowLimit // records per request after a timeout or a 408 halved it; it grows back

	// OnRetry, if set, is called before each wait to send again, with the
	// error that caused it and the wait.
	OnRetry func(err error, wait time.Duration)
}

// Stream returns a Stream for a topic and a stream ID.
func (c *Client) Stream(topic string, id envelope.StreamID) *Stream {
	return &Stream{c: c, topic: topic, id: id}
}

// Append sends records with stream sequences first, first+1, … and returns
// when the relay has acknowledged all of them as durable. It retries for as
// long as the context allows: with backoff on a 5xx, a 429 or an unreachable
// relay, honouring Retry-After, and in smaller requests after a 413, after a
// request that timed out, or after a 408 (the relay's read timeout fired on the
// upload). It returns early only with the context's error or a
// refusal no retry can change. When the context ends, its error is joined with
// the relay's last answer if that was of a version this client does not know.
// The relay stores each sequence once, so the same call may be made again
// after any error.
func (s *Stream) Append(ctx context.Context, first uint64, recs []StreamRecord) (Ack, error) {
	var total Ack
	var unknown error // the last answer of a version this client does not know
	for attempt := 0; len(recs) > 0; {
		n := batchLen(len(recs), s.slow.apply(s.limit), s.c.opt.MaxBatchBytes, func(i int) int { return len(recs[i].Payload) })
		body := wire.AppendRequestHeader(nil, s.id, first, n)
		for _, r := range recs[:n] {
			body = wire.AppendRequestRecord(body, r.SourceAt, r.Payload)
		}
		ack, err := s.c.postAppend(ctx, s.topic, body, first, n)
		if err == nil {
			total.Accepted += ack.Accepted
			total.Duplicates += ack.Duplicates
			total.Gap += ack.Gap
			total.HWM = ack.HWM
			s.slow.answered(n, s.c.opt.MaxBatchBytes)
			first, recs, attempt, unknown = first+uint64(n), recs[n:], 0, nil
			continue
		}
		if errors.Is(err, wire.ErrVersion) {
			unknown = err
		}
		if ctx.Err() != nil {
			return total, stopped(ctx, unknown)
		}
		var se *StatusError
		if (timedOut(err) || errors.As(err, &se) && se.Status == http.StatusRequestTimeout) && n > 1 {
			// The caller's context is live, so this is the request's own timeout, or
			// the relay's read timeout (a 408): the link did not carry n records in
			// time, and sending them again would take as long. A request that timed
			// out here may have been stored; the relay skips what it has when the
			// first half comes again.
			s.slow.timedOut(n)
			if s.OnRetry != nil {
				s.OnRetry(err, 0)
			}
			continue
		}
		var wait time.Duration
		if errors.As(err, &se) {
			if se.Status == http.StatusRequestEntityTooLarge && n > 1 {
				s.limit = n / 2
				continue
			}
			if se.Status == http.StatusRequestEntityTooLarge {
				// n is 1: this record alone is over the limit. Sending it again or
				// skipping it changes nothing, and skipping would lose it.
				return total, fmt.Errorf("record %d, a payload of %d bytes, is too large for one request to the relay (or a proxy in front of it): "+
					"raise the relay's limits.body_bytes, or lower the edge writer's MaxPayloadBytes (the payload must fit body_bytes less about 30 bytes): %w",
					first, len(recs[0].Payload), err)
			}
			if se.Permanent() {
				return total, err
			}
			wait = se.RetryAfter
		}
		attempt++
		wait = max(wait, backoff(s.c.opt.backoff, s.c.opt.backoffTo, attempt))
		if s.OnRetry != nil {
			s.OnRetry(err, wait)
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return total, stopped(ctx, unknown)
		}
	}
	return total, nil
}

func (s *Stream) path(rest string) string {
	return "/v1/topics/" + url.PathEscape(s.topic) + "/streams" + rest
}

// State asks the relay what it holds of this stream.
func (s *Stream) State(ctx context.Context) (StreamState, error) {
	q := url.Values{"id": {hex.EncodeToString(s.id[:])}}
	resp, err := control[wire.StreamsResponse](s.c, ctx, http.MethodGet, s.path(""), q, "", nil)
	if err != nil || len(resp.Streams) == 0 {
		return StreamState{}, err
	}
	// The relay was asked for one stream by id: what it answers for another is
	// not this stream's state, and acting on it (the shipper compares the mark with
	// its offset) could skip or resend records.
	if want := hex.EncodeToString(s.id[:]); len(resp.Streams) != 1 || resp.Streams[0].ID != want {
		return StreamState{}, fmt.Errorf("relay: asked for stream %s, answered with %d streams, the first %q", want, len(resp.Streams), resp.Streams[0].ID)
	}
	st := StreamState{Known: true, HWM: resp.Streams[0].HWM, Resets: int(min(resp.Streams[0].Resets, math.MaxInt32))}
	st.LastSum, st.HasSum = wire.ParseSum(resp.Streams[0].LastSum)
	return st, nil
}

// Reset asks the relay to lower this stream's mark to to. It is for one case:
// the log the stream comes from was restored to an older state, so its records
// above to are new although their sequences are not. The relay logs the reason.
// It returns the mark as it was.
func (s *Stream) Reset(ctx context.Context, to uint64, reason string) (was uint64, err error) {
	resp, err := control[wire.ResetResponse](s.c, ctx, http.MethodPost, s.path("/"+hex.EncodeToString(s.id[:])+"/reset"), nil, "", wire.ResetRequest{To: &to, Reason: reason})
	return resp.Was, err
}
