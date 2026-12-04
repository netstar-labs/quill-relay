package server

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// query reads an unsigned integer parameter. A parameter that is absent is
// def; one that is not a number is the client's error.
func (c *call) query(name string, def uint64) (uint64, error) {
	v := c.r.URL.Query().Get(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0, refuse(http.StatusBadRequest, wire.CodeMalformed, "%s=%q is not a number", name, v)
	}
	return n, nil
}

// handleRecords serves GET …/records: a read from a central sequence, with an
// optional bounded wait for records that are not there yet. A read made for a
// consumer, under its lease, renews the lease.
func (s *Server) handleRecords(c *call) error {
	lim := s.limits()
	consumer := c.r.URL.Query().Get("consumer")
	op := OpRead
	if consumer != "" {
		op = OpConsume
	}
	if err := c.allow(op, consumer, false); err != nil {
		return err
	}
	t, log, err := c.log()
	if err != nil {
		return err
	}
	from, err := c.query("from", 0)
	if err != nil {
		return err
	}
	if from == 0 {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "from is required, and sequences start at 1")
	}
	// The three sizes are cut to the relay's limits, not refused: a client asks
	// for as much as it likes and gets what the relay gives.
	limit, err := c.query("limit", uint64(lim.ReadRecords))
	if err != nil {
		return err
	}
	maxBytes, err := c.query("max_bytes", uint64(lim.ReadBytes))
	if err != nil {
		return err
	}
	waitMillis, err := c.query("wait", 0)
	if err != nil {
		return err
	}
	if limit == 0 { // the protocol's "absent or 0": the relay's limit
		limit = uint64(lim.ReadRecords)
	}
	limit = min(limit, uint64(lim.ReadRecords))
	maxBytes = min(maxBytes, uint64(lim.ReadBytes))
	wait := min(time.Duration(min(waitMillis, 1<<40))*time.Millisecond, lim.Wait)
	if consumer != "" {
		// A wait under a lease is cut short of the lease's length, so the renewal
		// when the read ends finds the lease alive; the client asks again.
		wait = min(wait, lim.Lease*2/3)
		if err := t.renew(c, consumer); err != nil {
			return err
		}
		// And again when the read ends, so a wait does not use the lease up.
		defer t.renew(c, consumer)
	}

	body, n, stopped, err := scan(log, from, int(limit), int(maxBytes))
	if err == nil && n == 0 && wait > 0 {
		// Waiting holds no request slot: a relay full of idle followers still
		// takes appends. It holds a place among the waiting, which is bounded too.
		c.release()
		if ref := s.waiting.take(c.principal, lim.WaitingPerPrincipal, lim.Waiting, "reads waiting"); ref != nil {
			return ref.bounded("limits.waiting_per_principal", "limits.waiting")
		}
		c.held = &s.waiting
		ctx, cancel := context.WithTimeout(c.r.Context(), wait)
		stop := context.AfterFunc(s.ctxQuit, cancel) // a closing relay answers its waiting reads at once
		_, err = log.ReadWait(ctx, from, 1)
		over := ctx.Err() != nil // taken before cancel: only the wait running out or the relay closing is an empty answer
		stop()
		cancel()
		switch {
		case err == nil:
			// Building the answer holds up to ReadBytes, which the waiting
			// places do not bound: it takes a request slot again, and the relay
			// being busy is the answer if none is free.
			c.release()
			if ref := s.slots.take(c.principal, lim.PerPrincipal, lim.Concurrent, "requests in flight"); ref != nil {
				return ref.bounded("limits.per_principal", "limits.concurrent")
			}
			c.held = &s.slots
			body, n, stopped, err = scan(log, from, int(limit), int(maxBytes))
		case c.r.Context().Err() != nil:
			return nil // the client has gone; there is nobody to answer
		case over:
			err = nil // the wait ran out, or the relay is closing: an empty answer
		}
		// Any other error is the log's own: a failed log reaches t.fail below and is
		// reopened, a closed one is a 503 and a gap a 416, as on every other route.
	}
	if err != nil {
		if errors.Is(err, quill.ErrFailed) {
			t.fail(log, err)
		}
		return err
	}
	if stopped != nil {
		s.notice(c.principal, "read_stopped", "a read ended at a storage error after records; the next read starts there", "topic", t.name, "cause", stopped)
	}
	c.w.Header().Set("Content-Type", "application/octet-stream")
	c.w.Write(wire.AppendFramesHeader(make([]byte, 0, 10), n)) // the header, then the frames: not copied into one buffer
	c.w.Write(body)
	return nil
}

// roomFor returns frames with room for need more bytes. A full buffer is
// reallocated at twice its capacity, not at append's 1.25x, which copies an
// answer of a few hundred records some five times over; but never to more than
// the answer can need, so its capacity stays within maxBytes (or within the first
// record, which is taken whatever its size) and the memory the answer slots are
// sized for is not exceeded.
func roomFor(frames []byte, need, maxBytes int) []byte {
	if cap(frames)-len(frames) >= need {
		return frames
	}
	want := len(frames) + need
	return append(make([]byte, 0, max(want, min(2*cap(frames), maxBytes))), frames...)
}

// scan reads up to limit records from the log into frames, stopping before the
// record that would take them past maxBytes: the first record is always taken,
// whatever its size, so the answer is never larger than the larger of maxBytes
// and one record. The next read starts with the record left behind. An
// error met after records is left for the next read, as quill's Read leaves it:
// the records are the answer, and the next read meets the error again unless it
// was a fault of the moment. A gap is left silently, since the next read answers
// it; any other such error is returned as stopped, for the caller to log. A log
// that has failed or closed is the exception: that error is returned, so the
// topic is reopened.
func scan(log topicLog, from uint64, limit, maxBytes int) (frames []byte, n int, stopped, err error) {
	err = log.Scan(from, limit, func(r quill.Record) bool {
		if n > 0 && len(frames)+len(r.Payload)+3*binary.MaxVarintLen64 > maxBytes {
			return false // this record would take the answer past maxBytes: the next read starts with it
		}
		frames = roomFor(frames, len(r.Payload)+3*binary.MaxVarintLen64, maxBytes)
		frames = wire.AppendFrame(frames, r.Seq, r.At, r.Payload)
		n++
		return len(frames) < maxBytes
	})
	if n == 0 || err == nil || errors.Is(err, quill.ErrFailed) || errors.Is(err, quill.ErrClosed) {
		return frames, n, nil, err
	}
	var gap *quill.GapError
	if !errors.As(err, &gap) {
		stopped = err
	}
	return frames, n, stopped, nil
}

func (s *Server) handleHead(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	head, err := figures(c, func(_ *topic, log topicLog) (uint64, error) {
		st, err := log.Stat()
		return st.Head, err
	})
	if err != nil {
		return err
	}
	return c.json(wire.HeadResponse{Head: head})
}

func (s *Server) handleStat(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	out, err := figures(c, func(t *topic, log topicLog) (wire.StatResponse, error) {
		st, err := log.Stat()
		if err != nil {
			return wire.StatResponse{}, err
		}
		out := wire.StatResponse{
			Head: st.Head, First: st.First, Records: st.Records, Bytes: st.Bytes, Segments: st.Segments,
			DedupIncomplete: t.dedupIncomplete(),
		}
		for _, h := range st.Holes {
			out.Holes = append(out.Holes, wire.Gap{From: h.From, To: h.To})
		}
		out.FlushFailing, out.DiskFull, out.BufferedRecords = st.FlushFailing, st.DiskFull, st.BufferedRecords
		if (st.FlushFailing || st.DiskFull) && !st.LastFlushOK.IsZero() {
			out.LastFlushOK = st.LastFlushOK.Unix()
		}
		if age, failing := t.checkpointState(); failing {
			out.CheckpointFailing, out.CheckpointAge = true, int64(age/time.Second)
		}
		out.Reopens = t.reopenCount()
		out.HolesUnknown = t.holesUnknown()
		out.DroppedSegments = st.Dropped
		out.Evicted, out.Expired = t.forgotten()
		for _, name := range st.StaleConsumers {
			if c.allow(OpConsume, name, false) == nil { // the consumers answer's rule (decision 53)
				out.StaleConsumers = append(out.StaleConsumers, name)
			}
		}
		return out, nil
	})
	if err != nil {
		return err
	}
	return c.json(out)
}

// handleOffset serves GET …/offset?time=: the first central sequence stored at
// or after a Unix time.
func (s *Server) handleOffset(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	query := c.r.URL.Query().Get("time")
	offset, err := figures(c, func(_ *topic, log topicLog) (uint64, error) {
		// Parsed here, as before, after the topic is found and in service: 404 and 503 reopening come first.
		at, err := strconv.ParseInt(query, 10, 64)
		if err != nil {
			return 0, refuse(http.StatusBadRequest, wire.CodeMalformed, "time is required, in Unix seconds")
		}
		return log.OffsetForTime(time.Unix(at, 0))
	})
	if err != nil {
		return err
	}
	return c.json(wire.OffsetResponse{Offset: offset})
}

// handleTopics lists the topics the principal may append to or read. A topic
// it may do neither with is not there for it.
func (s *Server) handleTopics(c *call) error {
	out := wire.TopicsResponse{Topics: []string{}}
	for _, t := range s.allTopics() {
		name := t.name
		c.topic = name
		if c.allow(OpRead, "", false) == nil || c.allow(OpAppend, "", false) == nil {
			out.Topics = append(out.Topics, name)
		}
	}
	slices.Sort(out.Topics)
	return c.json(out)
}

// handleStreams lists the caller's own streams in a topic, or with ?id= the
// one stream of that ID. The principal is the authenticated one: there is no
// way to name another.
func (s *Server) handleStreams(c *call) error {
	if err := c.allow(OpAppend, "", false); err != nil {
		return err
	}
	t, log, err := c.log()
	if err != nil {
		return err
	}
	var only *envelope.StreamID
	if v := c.r.URL.Query().Get("id"); v != "" {
		id, err := streamID(v)
		if err != nil {
			return err
		}
		only = &id
	}
	out := wire.StreamsResponse{Streams: []wire.StreamInfo{}}
	t.mu.Lock()
	streams := t.table.Of(c.principal)
	t.mu.Unlock()
	for _, st := range streams {
		if only != nil && st.ID != *only {
			continue
		}
		info := wire.StreamInfo{
			ID: hex.EncodeToString(st.ID[:]), HWM: st.HWM, LastCentral: st.LastCentral, LastSeen: st.LastSeen,
			GapsTotal: st.GapsTotal, Gaps: st.Gaps, Resets: st.Resets, LastResetAt: st.LastResetAt,
		}
		if only != nil {
			info.LastSum = lastSum(log, c.principal, &st)
		}
		out.Streams = append(out.Streams, info)
	}
	return c.json(out)
}

// streamID parses a stream ID as it appears in a path or a query.
func streamID(v string) (id envelope.StreamID, err error) {
	if codec.DecodeHex(id[:], v) {
		return id, nil
	}
	return envelope.StreamID{}, refuse(http.StatusBadRequest, wire.CodeMalformed, "a stream ID is 32 hex digits")
}

// lastSum is RecordSum of the record a stream's mark names, read back from the
// log, or "" when that record is not the stream's last stored one (the mark was
// reset) or is no longer in the log.
func lastSum(log topicLog, principal string, st *wire.Stream) string {
	recs, err := log.Read(st.LastCentral, 1)
	if err != nil || len(recs) != 1 || recs[0].Seq != st.LastCentral {
		return ""
	}
	e, err := envelope.Decode(recs[0].Payload)
	if err != nil || e.Principal != principal || e.StreamID != st.ID || e.StreamSeq != st.HWM {
		return ""
	}
	return wire.FormatSum(wire.RecordSum(e.SourceAt, e.Payload))
}

// handleReset serves POST …/streams/{id}/reset: lower the mark of one of the
// caller's own streams, because the edge log it comes from was restored to an
// older state and the records it now holds above that sequence are new. It is
// an operator's decision, never a default: it needs a reason, it is logged, it
// is kept in Stat, and it is durable before it is answered (decision 9).
func (s *Server) handleReset(c *call) error {
	if err := c.allow(OpReset, "", false); err != nil {
		return err
	}
	t, _, err := c.log()
	if err != nil {
		return err
	}
	id, err := streamID(c.r.PathValue("id"))
	if err != nil {
		return err
	}
	req, err := control[wire.ResetRequest](c)
	if err != nil {
		return err
	}
	if req.Reason == "" || len(req.Reason) > 200 || req.To == nil || *req.To > wire.MaxStreamSeq {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "a reset needs a reason of 1 to 200 bytes and a sequence")
	}
	now, at := s.cfg.now(), s.streamNow()
	t.mu.Lock()
	var before int64
	if st := t.table.Get(c.principal, id); st != nil {
		before = st.LastResetAt
	}
	was, ok := t.table.Reset(c.principal, id, *req.To, at)
	if !ok {
		t.mu.Unlock()
		return errNotRewound
	}
	t.dirty = true
	t.mu.Unlock()
	// Durable before it is answered: a reset that a crash undid would be asked
	// for again, but one that was half-kept would not be noticed.
	if err := t.checkpointNow(); err != nil {
		t.mu.Lock()
		t.table.Undo(c.principal, id, *req.To, at, was, before)
		t.mu.Unlock()
		return fmt.Errorf("%w: the reset could not be made durable: %w", errStorage, err)
	}
	t.mu.Lock()
	if len(t.resets) == 16 {
		t.resets = slices.Delete(t.resets, 0, 1)
	}
	t.resets = append(t.resets, ResetStat{At: now, Principal: c.principal, StreamID: id, From: was, To: *req.To, Reason: req.Reason})
	t.mu.Unlock()
	s.log.Warn("stream reset", "topic", t.name, "principal", c.principal, "stream", hex.EncodeToString(id[:]), "from", was, "to", *req.To, "reason", req.Reason)
	return c.json(wire.ResetResponse{HWM: *req.To, Was: was})
}
