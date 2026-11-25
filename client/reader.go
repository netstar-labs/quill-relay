package client

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// pollWait is how long one long poll of ReadWait and Follow asks the relay to
// wait. The relay cuts it to its own limit.
const pollWait = 20 * time.Second

// maxAnswerRecords is the most records one read asks for, and takes, when the
// caller names no limit. The relay's own limit is 10,000 by default; a relay
// configured for more is cut to this and asked again.
const maxAnswerRecords = 1 << 18

// Record is one record of a topic, as the relay stored it.
type Record struct {
	Seq       uint64            // central sequence: the record's position in the topic
	At        int64             // when the relay stored it, whole Unix seconds
	Principal string            // who sent it
	StreamID  envelope.StreamID // the sender's stream
	StreamSeq uint64            // the record's sequence in that stream
	SourceAt  int64             // the sender's time for it, whole Unix seconds
	Payload   []byte
}

// Stats describes a topic's log on the relay.
type Stats struct {
	Head     uint64 // the last durable central sequence
	First    uint64 // the first retained one; Head + 1 when nothing is retained
	Records  uint64 // retained records, holes excluded
	Bytes    int64
	Segments int
	Holes    []quill.Hole
	// DedupIncomplete says the relay rebuilt its stream table across a gap, so a
	// sender's retry of records older than the gap may have been stored twice.
	DedupIncomplete bool
	// FlushFailing says the topic's log could not write its last flush, so the
	// records it holds in memory are not durable. False from a relay that does
	// not report it.
	FlushFailing bool
	// DiskFull says the topic's free space is below its floor with nothing left
	// to delete, so the relay refuses every append to it. False from a relay
	// that does not report it.
	DiskFull bool
	// BufferedRecords is how many acknowledged records the log has not yet made
	// durable. A healthy topic holds some for a moment after an append; with
	// FlushFailing they are the records at risk. 0 from a relay that does not
	// report it.
	BufferedRecords int
	// LastFlushOK is when the log last wrote successfully, to the second. It is
	// set only with FlushFailing or DiskFull, and is the zero time otherwise.
	LastFlushOK time.Time
	// StaleConsumers names the protected consumers, among those this client's
	// principal may use, that the relay's consumer_ttl has found stale: they no
	// longer hold segments back, so retention deletes what they have not read.
	// Nil from a relay that does not report it.
	StaleConsumers []string
	// DroppedSegments is how many segments the relay deleted while some
	// consumer's offset was below them, since it opened the topic's log (a
	// restart starts it again at 0). 0 from a relay that does not report it.
	DroppedSegments uint64
	// Evicted is how many streams the relay dropped to make room for a new
	// stream of a principal whose table was full, since it opened the topic's
	// log (a restart starts it again at 0). A retry for one is stored again.
	// 0 from a relay that does not report it.
	Evicted uint64
	// Expired is how many streams the relay dropped as unused for its
	// stream_ttl, over the same period as Evicted. A retry for one is stored
	// again. 0 from a relay that does not report it.
	Expired uint64
	// CheckpointFailing says the last attempt to write the topic's checkpoint
	// failed, so a crash or a restart now loses what the checkpoint keeps beyond
	// the log. False from a relay that does not report it.
	CheckpointFailing bool
	// CheckpointAge is how long it is since the relay's checkpoint of the topic
	// was last known to hold its stream table, to the second. It is set only
	// with CheckpointFailing, and is 0 otherwise and from a relay that does not
	// report it.
	CheckpointAge time.Duration
	// Reopens counts the times the topic's log failed and was reopened, since
	// the relay began serving the topic: a topic that flaps leaves each client
	// a one-second 503 and no lasting error, so this is where it shows. 0 when
	// it has not, and from a relay that does not report it.
	Reopens uint64
	// HolesUnknown is true when a read met a gap that Holes does not list, since
	// the relay opened the topic's log: a segment vanished or was damaged under
	// the running relay, and the log lists its holes only when it is opened, so
	// Holes and Records are out of date until the relay restarts. False when no
	// read has, and from a relay that does not report it.
	HolesUnknown bool
}

// Reader reads one topic by central sequence. Its methods have the shapes of
// quill's Reader, and a gap is reported the same way: as a *quill.GapError,
// never skipped. A Reader is safe for concurrent use and holds nothing open.
type Reader struct {
	c     *Client
	topic string
}

// Reader returns a Reader for a topic.
func (c *Client) Reader(topic string) *Reader { return &Reader{c: c, topic: topic} }

func (r *Reader) path(rest string) string { return "/v1/topics/" + url.PathEscape(r.topic) + rest }

// read makes one records request. A 416 becomes the *quill.GapError it carries.
func (r *Reader) read(ctx context.Context, offset uint64, limit int, wait time.Duration, lease *Consumer) ([]Record, error) {
	if limit <= 0 {
		limit = maxAnswerRecords
	}
	q := url.Values{"from": {strconv.FormatUint(offset, 10)}, "limit": {strconv.Itoa(limit)}}
	if wait > 0 {
		q.Set("wait", strconv.FormatInt(wait.Milliseconds(), 10))
	}
	token := ""
	if lease != nil {
		q.Set("consumer", lease.name)
		token = lease.leaseToken()
	}
	ctx, cancel := context.WithTimeout(ctx, wait+r.c.opt.RequestTimeout)
	defer cancel()
	body, err := r.c.call(ctx, http.MethodGet, r.path("/records"), q, token, nil)
	if err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.Status == http.StatusRequestedRangeNotSatisfiable && se.To >= se.From && se.From > 0 {
			return nil, &quill.GapError{From: se.From, To: se.To}
		}
		return nil, err
	}
	frames, err := wire.DecodeFrames(body)
	if err != nil {
		return nil, unusable(err)
	}
	// The count is the relay's word, and each record built costs several times its
	// bytes on the wire: an answer of more records than were asked for is refused
	// before any is built.
	if frames.Count > limit {
		return nil, unusable(fmt.Errorf("%d records, more than the %d asked for", frames.Count, limit))
	}
	recs := make([]Record, 0, min(frames.Count, 1024))
	for f := range frames.All() {
		e, err := envelope.Decode(f.Envelope)
		if err != nil {
			// The records before it are good; the caller gets them, and meets
			// this one again at the start of its next read.
			if len(recs) > 0 {
				return recs, nil
			}
			return nil, fmt.Errorf("relay client: record %d: %w", f.Seq, err)
		}
		recs = append(recs, Record{
			Seq: f.Seq, At: f.At, Principal: e.Principal, StreamID: e.StreamID, StreamSeq: e.StreamSeq, SourceAt: e.SourceAt, Payload: e.Payload,
		})
	}
	return recs, nil
}

// Read returns the records from offset, at most limit of them (limit <= 0
// leaves the number to the relay, up to 262,144), and none when offset is past
// the head. An answer of more records than were asked for is refused. It
// makes one request; an error may be worth retrying (see StatusError.Permanent).
func (r *Reader) Read(offset uint64, limit int) ([]Record, error) {
	return r.read(context.Background(), offset, limit, 0, nil)
}

// ReadWait is Read, waiting until there is a record at offset. It asks the
// relay in long polls and retries while the relay cannot be reached, until the
// context ends; its error is then joined with the relay's last answer when that
// was of a version this client does not know. A gap, a refusal that no retry
// can change, and a record in an envelope this client cannot decode (an unknown
// version, or one that is invalid) end it at once with that error: asking again
// would meet the same record.
func (r *Reader) ReadWait(ctx context.Context, offset uint64, limit int) ([]Record, error) {
	return r.readWait(ctx, offset, limit, nil)
}

func (r *Reader) readWait(ctx context.Context, offset uint64, limit int, lease *Consumer) ([]Record, error) {
	var unknown error // the last answer of a version this client does not know
	for attempt := 0; ; {
		asked := time.Now()
		recs, err := r.read(ctx, offset, limit, pollWait, lease)
		if err == nil {
			unknown = nil
		}
		var gap *quill.GapError
		switch {
		case ctx.Err() != nil:
			return nil, stopped(ctx, unknown)
		case err == nil && len(recs) > 0:
			return recs, nil
		case err == nil:
			// An empty answer: nothing came in the wait. One that came back long before
			// the wait was up is not a long poll, and is not asked again at once.
			attempt = 0
			if time.Since(asked) < pollWait {
				select {
				case <-time.After(backoff(r.c.opt.backoff, r.c.opt.backoffTo, 1)):
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			continue
		case errors.As(err, &gap) || permanent(err) || errors.Is(err, envelope.ErrVersion) || errors.Is(err, envelope.ErrInvalid):
			return nil, err
		}
		if errors.Is(err, wire.ErrVersion) {
			unknown = err
		}
		var wait time.Duration
		var se *StatusError
		if errors.As(err, &se) {
			wait = se.RetryAfter
		}
		attempt++
		wait = max(wait, backoff(r.c.opt.backoff, r.c.opt.backoffTo, attempt))
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, stopped(ctx, unknown)
		}
	}
}

// follow yields records from *cursor on, advancing it. With wait it never ends
// by itself; without, it ends at the head as it was when the call began.
// A record below *cursor, which the relay was not asked for, ends it with an error.
func (r *Reader) follow(ctx context.Context, cursor *uint64, wait bool, lease *Consumer) iter.Seq2[Record, error] {
	return func(yield func(Record, error) bool) {
		var head uint64
		if !wait {
			var err error
			if head, err = r.Head(); err != nil {
				yield(Record{}, err)
				return
			}
		}
		for wait || *cursor <= head {
			var recs []Record
			var err error
			if wait {
				recs, err = r.readWait(ctx, *cursor, 0, lease)
			} else {
				recs, err = r.read(ctx, *cursor, 0, 0, lease)
			}
			if ctx.Err() != nil {
				return // the context ended: the sequence ends, as quill's does
			}
			if err != nil {
				yield(Record{}, err)
				return
			}
			if len(recs) == 0 {
				return // retention took the rest since Head was read
			}
			for _, rec := range recs {
				if rec.Seq < *cursor {
					// The relay was asked for records from *cursor on. Passing this one on
					// would move the cursor back, and a relay that kept on answering so
					// would keep the sequence going for ever.
					yield(Record{}, unusable(fmt.Errorf("record %d, below the position %d asked for", rec.Seq, *cursor)))
					return
				}
				if !wait && rec.Seq > head {
					return
				}
				*cursor = rec.Seq + 1
				if !yield(rec, nil) {
					return
				}
			}
		}
	}
}

// Records yields the records from offset up to the head as it is now. A gap
// ends the sequence with its *quill.GapError; resume from To + 1.
func (r *Reader) Records(ctx context.Context, offset uint64) iter.Seq2[Record, error] {
	return r.follow(ctx, &offset, false, nil)
}

// Follow yields the records from offset and then waits for more, until the
// context ends. It keeps trying while the relay cannot be reached. A gap, a
// refusal that no retry can change, or a record in an envelope this client cannot
// decode (an unknown version, or one that is invalid) ends the sequence with that
// error.
func (r *Reader) Follow(ctx context.Context, offset uint64) iter.Seq2[Record, error] {
	return r.follow(ctx, &offset, true, nil)
}

// Head returns the topic's last durable central sequence, 0 when it has none.
func (r *Reader) Head() (uint64, error) {
	resp, err := control[wire.HeadResponse](r.c, context.Background(), http.MethodGet, r.path("/head"), nil, "", nil)
	return resp.Head, err
}

// Stat returns the topic log's statistics.
func (r *Reader) Stat() (Stats, error) {
	resp, err := control[wire.StatResponse](r.c, context.Background(), http.MethodGet, r.path("/stat"), nil, "", nil)
	st := Stats{Head: resp.Head, First: resp.First, Records: resp.Records, Bytes: resp.Bytes, Segments: resp.Segments, DedupIncomplete: resp.DedupIncomplete,
		FlushFailing: resp.FlushFailing, DiskFull: resp.DiskFull, BufferedRecords: resp.BufferedRecords,
		StaleConsumers: resp.StaleConsumers, DroppedSegments: resp.DroppedSegments,
		Evicted: resp.Evicted, Expired: resp.Expired,
		CheckpointFailing: resp.CheckpointFailing, CheckpointAge: time.Duration(resp.CheckpointAge) * time.Second,
		Reopens: resp.Reopens, HolesUnknown: resp.HolesUnknown}
	if resp.LastFlushOK != 0 {
		st.LastFlushOK = time.Unix(resp.LastFlushOK, 0)
	}
	for _, h := range resp.Holes {
		st.Holes = append(st.Holes, quill.Hole{From: h.From, To: h.To})
	}
	return st, err
}

// OffsetForTime returns the smallest central sequence stored at or after t, taken
// to whole seconds and rounded down: the answer may be a record stored in the
// second before t.
func (r *Reader) OffsetForTime(t time.Time) (uint64, error) {
	q := url.Values{"time": {strconv.FormatInt(t.Unix(), 10)}}
	resp, err := control[wire.OffsetResponse](r.c, context.Background(), http.MethodGet, r.path("/offset"), q, "", nil)
	return resp.Offset, err
}

// ConsumerInfo describes one consumer of a topic.
type ConsumerInfo struct {
	Name      string
	Offset    uint64 // the next sequence it will read
	Lag       uint64 // records it has not read
	Protected bool
	Leased    bool // a remote client holds it now
	Damaged   bool // the relay cannot read its file
	// BehindFirst says the offset is below the first record the log retains:
	// the records between were deleted before the consumer read them. Lag still
	// counts them. False from a relay that does not report it.
	BehindFirst bool
	// Stale says the consumer is protected and behind, and the relay's
	// consumer_ttl has found it stale: Protected is the stored flag, and the
	// consumer no longer holds segments back. False from a relay that does not
	// report it.
	Stale bool
}

// Consumers lists the topic's consumers that this client's principal may use.
func (r *Reader) Consumers() ([]ConsumerInfo, error) {
	resp, err := control[wire.ConsumersResponse](r.c, context.Background(), http.MethodGet, r.path("/consumers"), nil, "", nil)
	out := make([]ConsumerInfo, len(resp.Consumers))
	for i, c := range resp.Consumers {
		out[i] = ConsumerInfo(c)
	}
	return out, err
}

// StreamInfo describes one of the principal's own streams in a topic.
type StreamInfo struct {
	ID          envelope.StreamID
	HWM         uint64       // the last stream sequence the relay has
	LastCentral uint64       // where the relay stored it
	LastSeen    time.Time    // when
	GapsTotal   uint64       // how many times the stream's sequence jumped
	Gaps        []quill.Hole // the most recent jumps: the stream sequences the relay never received
	Resets      uint64       // how many times the stream's sequence fell
	LastReset   time.Time    // zero if never
}

// Streams lists this client's principal's own streams in a topic: the relay
// shows nobody another principal's.
func (c *Client) Streams(topic string) ([]StreamInfo, error) {
	resp, err := control[wire.StreamsResponse](c, context.Background(), http.MethodGet, "/v1/topics/"+url.PathEscape(topic)+"/streams", nil, "", nil)
	if err != nil {
		return nil, err
	}
	out := make([]StreamInfo, 0, len(resp.Streams))
	for _, s := range resp.Streams {
		info := StreamInfo{HWM: s.HWM, LastCentral: s.LastCentral, LastSeen: time.Unix(s.LastSeen, 0), GapsTotal: s.GapsTotal, Resets: s.Resets}
		if !codec.DecodeHex(info.ID[:], s.ID) {
			return nil, fmt.Errorf("relay client: unusable answer: stream id %q", s.ID)
		}
		for _, g := range s.Gaps {
			info.Gaps = append(info.Gaps, quill.Hole{From: g.From, To: g.To})
		}
		if s.LastResetAt != 0 {
			info.LastReset = time.Unix(s.LastResetAt, 0)
		}
		out = append(out, info)
	}
	return out, nil
}
