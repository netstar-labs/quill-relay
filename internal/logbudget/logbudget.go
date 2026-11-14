// Package logbudget lets one log line through per key per minute and counts
// the rest, so a peer that fails over and over cannot fill a log. The line that
// does go through reports how many were held back since the last one.
package logbudget

import (
	"sync"
	"time"
)

// Budget lets one line through per key per minute. The zero value is ready to
// use, and it is safe for concurrent use.
type Budget struct {
	mu   sync.Mutex
	last map[string]*entry
}

type entry struct {
	at   time.Time
	held uint64
}

// maxKeys bounds the budget's own memory. Callers key it by a small, bounded
// set (principal and kind, or one constant), so reaching it means something is
// wrong: the table is dropped and starts again.
const maxKeys = 4096

// Allow reports whether a line for key may be written at now, and how many
// were held back since the last one.
func (b *Budget) Allow(key string, now time.Time) (ok bool, held uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.last[key]
	if e == nil {
		if len(b.last) >= maxKeys || b.last == nil {
			b.last = map[string]*entry{}
		}
		b.last[key] = &entry{at: now}
		return true, 0
	}
	if now.Sub(e.at) < time.Minute {
		e.held++
		return false, 0
	}
	held, e.at, e.held = e.held, now, 0
	return true, held
}
