package server

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/netstar-labs/quill"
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
	lim := &s.cfg.Limits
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
	limit = min(max(limit, 1), uint64(lim.ReadRecords))
	maxBytes = min(maxBytes, uint64(lim.ReadBytes))
	wait := min(time.Duration(min(waitMillis, 1<<40))*time.Millisecond, lim.Wait)
	if consumer != "" {
		if err := t.renew(c, consumer); err != nil {
			return err
		}
		// And again when the read ends, so a wait does not use the lease up.
		defer t.renew(c, consumer)
	}

	body, n, err := scan(log, from, int(limit), int(maxBytes))
	if err == nil && n == 0 && wait > 0 {
		// Waiting holds no request slot: a relay full of idle followers still
		// takes appends. It holds a place among the waiting, which is bounded too.
		c.release()
		if ref := s.waiting.take(c.principal, lim.WaitingPerPrincipal, lim.Waiting, "reads waiting"); ref != nil {
			return ref
		}
		c.held = &s.waiting
		ctx, cancel := context.WithTimeout(c.r.Context(), wait)
		stop := context.AfterFunc(s.ctxQuit, cancel) // a closing relay answers its waiting reads at once
		_, err = log.ReadWait(ctx, from, 1)
		stop()
		cancel()
		switch {
		case err == nil:
			body, n, err = scan(log, from, int(limit), int(maxBytes))
		case c.r.Context().Err() != nil:
			return nil // the client has gone; there is nobody to answer
		case ctx.Err() != nil:
			err = nil // the wait ran out, or the relay is closing: an empty answer
		}
	}
	if err != nil {
		if errors.Is(err, quill.ErrFailed) {
			t.fail(log, err)
		}
		return err
	}
	c.w.Header().Set("Content-Type", "application/octet-stream")
	c.w.Write(append(wire.AppendFramesHeader(make([]byte, 0, len(body)+10), n), body...))
	return nil
}

// scan reads up to limit records from the log into frames, stopping once they
// reach maxBytes: at least one record if one is there, whatever its size. A gap
// met after records is left for the next read, as quill leaves it.
func scan(log topicLog, from uint64, limit, maxBytes int) (frames []byte, n int, err error) {
	err = log.Scan(from, limit, func(r quill.Record) bool {
		frames = wire.AppendFrame(frames, r.Seq, r.At, r.Payload)
		n++
		return len(frames) < maxBytes
	})
	var gap *quill.GapError
	if n > 0 && errors.As(err, &gap) {
		err = nil
	}
	return frames, n, err
}

func (s *Server) handleHead(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	_, log, err := c.log()
	if err != nil {
		return err
	}
	st, err := log.Stat()
	if err != nil {
		return err
	}
	return c.json(wire.HeadResponse{Head: st.Head})
}

func (s *Server) handleStat(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	t, log, err := c.log()
	if err != nil {
		return err
	}
	st, err := log.Stat()
	if err != nil {
		return err
	}
	out := wire.StatResponse{
		Head: st.Head, First: st.First, Records: st.Records, Bytes: st.Bytes, Segments: st.Segments,
		DedupIncomplete: t.stat().DedupIncomplete,
	}
	for _, h := range st.Holes {
		out.Holes = append(out.Holes, wire.Gap{From: h.From, To: h.To})
	}
	return c.json(out)
}

// handleOffset serves GET …/offset?time=: the first central sequence stored at
// or after a Unix time.
func (s *Server) handleOffset(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	_, log, err := c.log()
	if err != nil {
		return err
	}
	at, err := strconv.ParseInt(c.r.URL.Query().Get("time"), 10, 64)
	if err != nil {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "time is required, in Unix seconds")
	}
	offset, err := log.OffsetForTime(time.Unix(at, 0))
	if err != nil {
		return err
	}
	return c.json(wire.OffsetResponse{Offset: offset})
}

// handleTopics lists the topics the principal may append to or read. A topic
// it may do neither with is not there for it.
func (s *Server) handleTopics(c *call) error {
	out := wire.TopicsResponse{Topics: []string{}}
	for name := range s.topics {
		c.topic = name
		if c.allow(OpRead, "", false) == nil || c.allow(OpAppend, "", false) == nil {
			out.Topics = append(out.Topics, name)
		}
	}
	slices.Sort(out.Topics)
	return c.json(out)
}

// handleStreams lists the caller's own streams in a topic. The principal is
// the authenticated one: there is no way to name another.
func (s *Server) handleStreams(c *call) error {
	if err := c.allow(OpAppend, "", false); err != nil {
		return err
	}
	t, _, err := c.log()
	if err != nil {
		return err
	}
	out := wire.StreamsResponse{Streams: []wire.StreamInfo{}}
	t.mu.Lock()
	streams := t.table.Of(c.principal)
	t.mu.Unlock()
	for _, st := range streams {
		out.Streams = append(out.Streams, wire.StreamInfo{
			ID: hex.EncodeToString(st.ID[:]), HWM: st.HWM, LastCentral: st.LastCentral, LastSeen: st.LastSeen,
			GapsTotal: st.GapsTotal, Gaps: st.Gaps, Resets: st.Resets, LastResetAt: st.LastResetAt,
		})
	}
	return c.json(out)
}
