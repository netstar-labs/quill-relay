package server

import (
	"maps"
	"slices"
	"time"
)

// ReloadPart is what the relay knows of one part of its configuration that a
// reload changes: when it was last applied, when a reload last tried, and why
// the last try failed. A reload that cannot apply a part keeps the one in
// force and logs the failure once (decision 72), so this record is the only
// later sign that the part in force is not the one the files now say.
type ReloadPart struct {
	Name        string    // the part, as the caller that records it names it: the daemon uses access, keys and topics (the topics and the limits are one part)
	LastAttempt time.Time // when the last try to apply the part was recorded
	LastOK      time.Time // when the part was last applied: when it was first recorded as applied, or by a try that succeeded; zero if it never was
	OK          bool      // the last try applied the part
	Err         string    // why the last try failed; empty when OK
}

// ReloadStat is the record of the reloads, the topics served and the limits the
// relay runs on.
type ReloadStat struct {
	Parts  []ReloadPart // in the order each was first recorded; empty if nothing has been recorded
	Topics []string     // the topics served now, sorted: what the last reload that applied the topics set, or the topics the relay began with
	// Limits are the limits the relay is running on, with the defaults applied: what the last reload that applied the topics
	// and limits set, or the limits the relay began with, except the four timeouts. They belong to a listener and change only at
	// a restart (decision 76), so they are the ones the listeners that are serving began with, the shortest of each if there are
	// several, and the stored ones while none is serving.
	Limits Limits
}

// NoteReload records that a try to apply part has ended, now: err is why it
// failed, nil if it applied the part. The record is kept in the server, so that
// whoever reads Stat sees it, and nothing outside keeps a copy. A part not seen
// before is added after the others. It is safe to call from any goroutine; the
// daemon calls it for each part of each reload, and once for each at start.
func (s *Server) NoteReload(part string, err error) {
	now := s.cfg.now()
	for {
		old := s.rec.Load()
		var parts []ReloadPart
		if old != nil {
			parts = append(parts, *old...)
		}
		i := -1
		for j := range parts {
			if parts[j].Name == part {
				i = j
			}
		}
		if i < 0 {
			parts = append(parts, ReloadPart{Name: part})
			i = len(parts) - 1
		}
		p := &parts[i]
		p.LastAttempt, p.OK, p.Err = now, err == nil, ""
		if err != nil {
			p.Err = err.Error()
		} else {
			p.LastOK = now
		}
		if s.rec.CompareAndSwap(old, &parts) {
			return
		}
	}
}

// Reloads returns the record of the reloads, the topics served and the limits
// the relay runs on: the same value as Stat's Reload. Unlike Stat it takes no
// topic's lock, only the locks that guard the list of topics and of listeners,
// which are never held across a call into a log, so it answers while a topic's
// log call is stuck. The daemon's dump reads it first, so that what the last
// reload did is written whatever the topics are doing.
func (s *Server) Reloads() ReloadStat {
	rs := ReloadStat{Limits: *s.limits()}
	if p := s.rec.Load(); p != nil {
		rs.Parts = append([]ReloadPart(nil), *p...)
	}
	s.tmu.RLock()
	rs.Topics = slices.Sorted(maps.Keys(s.topics))
	s.tmu.RUnlock()
	// A listener keeps the timeouts it started with, whatever a reload stored.
	s.mu.Lock()
	for i, srv := range s.servers {
		if i == 0 {
			rs.Limits.HeaderTimeout, rs.Limits.ReadTimeout = srv.ReadHeaderTimeout, srv.ReadTimeout
			rs.Limits.WriteTimeout, rs.Limits.IdleTimeout = srv.WriteTimeout, srv.IdleTimeout
			continue
		}
		rs.Limits.HeaderTimeout = min(rs.Limits.HeaderTimeout, srv.ReadHeaderTimeout)
		rs.Limits.ReadTimeout = min(rs.Limits.ReadTimeout, srv.ReadTimeout)
		rs.Limits.WriteTimeout = min(rs.Limits.WriteTimeout, srv.WriteTimeout)
		rs.Limits.IdleTimeout = min(rs.Limits.IdleTimeout, srv.IdleTimeout)
	}
	s.mu.Unlock()
	return rs
}
