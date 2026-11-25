package server

import (
	"net/http"
	"testing"
	"time"
)

// A listener keeps the timeouts it began with, and with several listeners Reloads
// gives the shortest of each, whatever order they were registered in and whatever the
// stored limits say. The listeners here have timeouts longer than any default, and
// each of the four is shorter in a different one, so that a result taken from the
// first listener, from the last, from the stored limits, or the longest of each,
// differs from the shortest of each in some field.
func TestReloadsGivesTheShortestTimeoutOfSeveralListeners(t *testing.T) {
	a := &http.Server{ReadHeaderTimeout: 2 * time.Hour, ReadTimeout: 5 * time.Hour, WriteTimeout: 8 * time.Hour, IdleTimeout: 11 * time.Hour}
	b := &http.Server{ReadHeaderTimeout: 3 * time.Hour, ReadTimeout: 4 * time.Hour, WriteTimeout: 9 * time.Hour, IdleTimeout: 10 * time.Hour}
	c := &http.Server{ReadHeaderTimeout: 1 * time.Hour, ReadTimeout: 6 * time.Hour, WriteTimeout: 7 * time.Hour, IdleTimeout: 12 * time.Hour}
	for _, tc := range []struct {
		name    string
		servers []*http.Server
		want    [4]time.Duration // header, read, write, idle
	}{
		{"one", []*http.Server{a}, [4]time.Duration{2 * time.Hour, 5 * time.Hour, 8 * time.Hour, 11 * time.Hour}},
		{"a then b", []*http.Server{a, b}, [4]time.Duration{2 * time.Hour, 4 * time.Hour, 8 * time.Hour, 10 * time.Hour}},
		{"b then a", []*http.Server{b, a}, [4]time.Duration{2 * time.Hour, 4 * time.Hour, 8 * time.Hour, 10 * time.Hour}},
		{"a, b, c", []*http.Server{a, b, c}, [4]time.Duration{1 * time.Hour, 4 * time.Hour, 7 * time.Hour, 10 * time.Hour}},
		{"c, b, a", []*http.Server{c, b, a}, [4]time.Duration{1 * time.Hour, 4 * time.Hour, 7 * time.Hour, 10 * time.Hour}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := start(t, testConfig(t))
			s.mu.Lock()
			s.servers = append(s.servers, tc.servers...)
			s.mu.Unlock()
			t.Cleanup(func() { // Close would close these listeners, which are not serving
				s.mu.Lock()
				s.servers = nil
				s.mu.Unlock()
			})
			l := s.Reloads().Limits
			got := [4]time.Duration{l.HeaderTimeout, l.ReadTimeout, l.WriteTimeout, l.IdleTimeout}
			if got != tc.want {
				t.Fatalf("header, read, write and idle timeouts %v, want %v", got, tc.want)
			}
		})
	}
}
