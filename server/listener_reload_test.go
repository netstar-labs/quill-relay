package server

import (
	"net"
	"net/netip"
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
