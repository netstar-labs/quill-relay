package server

import (
	"crypto/tls"
	"net"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"
)

// pipeListener hands out in-memory connections until closed.
type pipeListener struct{ closed chan struct{} }

func (p *pipeListener) Accept() (net.Conn, error) {
	select {
	case <-p.closed:
		return nil, net.ErrClosed
	default:
	}
	a, b := net.Pipe()
	go func() { <-p.closed; b.Close() }()
	return a, nil
}
func (p *pipeListener) Close() error   { close(p.closed); return nil }
func (p *pipeListener) Addr() net.Addr { return &net.TCPAddr{} }

// Reload writes a listener's limits under its lock; Accept must read them
// there too. Under -race this failed with a read of authTimeout outside the lock.
func TestAcceptReadsTheAuthTimeoutUnderTheLockReloadWritesItUnder(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	pl := &pipeListener{closed: make(chan struct{})}
	l := &limitListener{Listener: pl, max: 1 << 20, perAddr: 1 << 20, authTimeout: time.Hour,
		refused: &s.connsRefused, byAddr: map[netip.Addr]int{}}
	s.mu.Lock()
	s.listens = append(s.listens, l)
	s.mu.Unlock()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 2000 {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	for i := range 200 {
		if err := s.Reload(cfg.Topics, Limits{AuthTimeout: time.Duration(i+1) * time.Second}); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	pl.Close()
}

// A Serve that registers its listener while a Reload runs must end with the
// limits Reload stored, whichever of them got there first. Serve read the
// limits before it registered the listener, and Reload updated only the
// listeners it had copied before it stored them, so a listener registered
// between the two kept the old limits until the next Reload. The window is
// narrow: the two are released together, many times, and the new listener is
// checked once both have returned.
func TestServeStartedDuringReloadGetsTheNewLimits(t *testing.T) {
	cfg := testConfig(t)
	cfg.tls = &tls.Config{} // no certificate: ServeTLS fails once the listener is registered
	s := start(t, cfg)
	for i := range 1500 {
		want := Limits{Conns: 100 + i, ConnsPerAddress: 50 + i, AuthTimeout: time.Duration(i+1) * time.Second}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		before := len(listenersOf(s))
		release := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); <-release; s.Serve(ln) }()
		go func() {
			defer wg.Done()
			<-release
			if err := s.Reload(cfg.Topics, want); err != nil {
				t.Error(err)
			}
		}()
		close(release)
		wg.Wait()
		ls := listenersOf(s)
		if len(ls) != before+1 {
			t.Fatalf("round %d: %d listeners registered, want %d", i, len(ls), before+1)
		}
		l := ls[len(ls)-1]
		l.mu.Lock()
		got := Limits{Conns: l.max, ConnsPerAddress: l.perAddr, AuthTimeout: l.authTimeout}
		l.mu.Unlock()
		if got != want {
			t.Fatalf("round %d: the new listener has limits %+v, Reload stored %+v", i, got, want)
		}
	}
}

func listenersOf(s *Server) []*limitListener {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.listens)
}
