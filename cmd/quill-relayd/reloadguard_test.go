package main

import (
	"context"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// A reload that changes log_level takes effect: the daemon logs at the level of
// the file it has read last, in either direction. The reload line is an Info, so
// it is written only once the level has dropped to info; the state line is
// written at the lowest of Info, Warn and Error that the level keeps, so it
// shows the level that was set.
func TestAReloadAppliesTheLogLevelOfTheFile(t *testing.T) {
	s := newSite(t)
	const topics = `"topics":{"events":{"retention":"-1s"}}`
	s.write(topics + `,"log_level":"error"`)
	d := s.start()

	// error to info: the Info line that ends the reload is now written.
	s.write(topics + `,"log_level":"info"`)
	d.signals <- syscall.SIGHUP
	d.wait("msg=reloaded ")

	// info to warn: the next state is dumped at WARN. SIGUSR1 waits in the
	// channel until the reload has ended, so it is read after the new level.
	s.write(topics + `,"log_level":"warn"`)
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	d.signals <- syscall.SIGUSR1
	d.wait("level=WARN msg=state")
	if out := d.log.String(); strings.Contains(out, "level=INFO") {
		t.Fatalf("a line at INFO after the reload to warn:\n%s", out)
	}
}

// Two reloads never run at once: while one is running a signal waits, and is
// read when it has ended. Concurrent reloads would write the pin they announced
// and reload the rules together. The signals channel does not buffer, so that a
// signal is taken only when the loop reads it.
func TestReloadsDoNotOverlap(t *testing.T) {
	var inFlight, most, entries atomic.Int32
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	releaseAll := func() { once.Do(func() { close(release) }) }
	oldStat, oldBound := statServer, statBound
	statServer = func(s *server.Server) server.Stat {
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		if entries.Add(1) == 1 {
			close(held)
			<-release
		}
		return s.Stat()
	}
	statBound = time.Minute // the reload waits for the count: it is in flight while the count is held
	t.Cleanup(func() { statServer, statBound = oldStat, oldBound })

	s := newSite(t)
	log := &keystest.Buffer{}
	sigs := make(chan os.Signal)
	ctx, stop := context.WithCancel(context.Background())
	serving, exit := make(chan struct{}), make(chan int, 1)
	go func() {
		exit <- run(ctx, []string{"-config", s.config}, log, sigs, func(string) { close(serving) })
	}()
	t.Cleanup(func() {
		releaseAll() // lets a held count end before the daemon is closed
		stop()
		if code := <-exit; code != exitOK {
			t.Errorf("exit %d:\n%s", code, log.String())
		}
	})
	select {
	case <-serving:
	case code := <-exit:
		t.Fatalf("the daemon exited %d:\n%s", code, log.String())
	}

	sigs <- syscall.SIGHUP // returns when the loop has taken it
	<-held                 // the reload is running, and stays in its count
	second := make(chan struct{})
	go func() { sigs <- syscall.SIGHUP; close(second) }()
	// A loop that does not read while a reload runs cannot take the second signal
	// before the first reload has ended. The wait is for the failure to show: a
	// loop that does read takes it at once, and the test fails however long this
	// is, so only the pass has to wait it out.
	select {
	case <-second:
		t.Error("a second reload was started while the first was still running")
	case <-time.After(200 * time.Millisecond):
	}
	releaseAll()
	<-second
	for deadline := time.Now().Add(10 * time.Second); strings.Count(log.String(), "msg=reloaded ") < 2; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the two reloads did not both end:\n%s", log.String())
		}
	}
	if got := most.Load(); got != 1 {
		t.Errorf("%d reloads were counting the topics at once; want 1", got)
	}
}

// An opening that ends after a stop is closed: the logs it opened do not stay
// locked in a process that goes on, such as a test, or an embedder, that opens
// the same root again.
func TestALogOpenedAfterAStopIsClosed(t *testing.T) {
	s := newSite(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var cfg server.Config
	defer func(was func(server.Config) (*server.Server, error)) { newServer = was }(newServer)
	newServer = func(c server.Config) (*server.Server, error) {
		cfg = c
		close(entered)
		<-release
		return server.New(c)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	log := &keystest.Buffer{}
	exit := make(chan int, 1)
	go func() { exit <- run(ctx, []string{"-config", s.config}, log, nil, nil) }()
	<-entered
	stop()
	code := <-exit
	close(release)
	reaping.Wait()
	if code != exitOK {
		t.Fatalf("exit %d:\n%s", code, log.String())
	}
	again, err := server.New(cfg)
	if err != nil {
		t.Fatalf("the log that was opened after the stop is still held: %v\n%s", err, log.String())
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}
}
