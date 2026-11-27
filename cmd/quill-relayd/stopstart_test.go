package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// A stop requested while the relay is opening its logs ends it at once, with
// exit 0 and a line saying so, without waiting for the logs and without
// logging "serving" for a relay that was never going to.
func TestAStopWhileTheLogsAreOpeningEndsTheRelayAtOnce(t *testing.T) {
	s := newSite(t)
	entered, release := make(chan struct{}), make(chan struct{})
	defer func(was func(server.Config) (*server.Server, error)) { newServer = was }(newServer)
	newServer = func(server.Config) (*server.Server, error) {
		close(entered)
		<-release
		return nil, errors.New("released")
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	log := &keystest.Buffer{}
	exit := make(chan int, 1)
	go func() { exit <- run(ctx, []string{"-config", s.config}, log, nil, nil) }()
	<-entered
	stop()
	select {
	case code := <-exit:
		if code != exitOK {
			t.Fatalf("exit %d:\n%s", code, log.String())
		}
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatalf("a stop while the logs were opening was not acted on until they were:\n%s", log.String())
	}
	close(release)
	reaping.Wait()
	out := log.String()
	if loggedServing(out) || !strings.Contains(out, "stopping") {
		t.Fatalf("the log of a stop during start-up:\n%s", out)
	}
}

// loggedServing reports whether the log has the line the relay writes when it
// starts to serve. The text "serving" alone would also match "stopping: before
// serving", the line that says it did not.
func loggedServing(out string) bool { return strings.Contains(out, "msg=serving ") }

// A stop already pending when the relay starts ends it without "serving". The
// logs are most likely still opening when the stop is seen, so this is the
// "still opening" branch; the stop that arrives as they finish is the test below.
func TestAStopPendingAtEntryEndsTheRelayWithoutServing(t *testing.T) {
	s := newSite(t)
	for range 20 {
		ctx, stop := context.WithCancel(context.Background())
		stop()
		log := &keystest.Buffer{}
		served := false
		code := run(ctx, []string{"-config", s.config}, log, nil, func(string) { served = true })
		reaping.Wait()
		if code != exitOK || served || loggedServing(log.String()) {
			t.Fatalf("exit %d, served %v:\n%s", code, served, log.String())
		}
	}
}

// lateStop is a context whose stop is seen by Err but not yet by Done: the
// window between the logs finishing to open and the loop that hears the stop.
// Done fires only when the test closes it, so the relay is certain to take the
// logs that opened and to meet the stop only at its own check, as a stop that
// lands in that window does. A relay that did not check ends when it serves.
type lateStop struct {
	context.Context
	done chan struct{}
}

func (c lateStop) Done() <-chan struct{} { return c.done }
func (lateStop) Err() error              { return context.Canceled }

// A stop that arrives as the logs finish opening is acted on before the relay
// listens: it never logs "serving", it says that it stopped before serving, and
// it closes the logs it has opened.
func TestAStopRequestedBeforeServingIsActedOnBeforeServing(t *testing.T) {
	s := newSite(t)
	var cfg server.Config
	defer func(was func(server.Config) (*server.Server, error)) { newServer = was }(newServer)
	newServer = func(c server.Config) (*server.Server, error) { cfg = c; return server.New(c) }
	log := &keystest.Buffer{}
	served := false
	ctx := lateStop{context.Background(), make(chan struct{})}
	code := run(ctx, []string{"-config", s.config}, log, nil, func(string) { served = true; close(ctx.done) })
	out := log.String()
	if code != exitOK || served || loggedServing(out) {
		t.Fatalf("exit %d, served %v:\n%s", code, served, out)
	}
	if !strings.Contains(out, "stopping: before serving") || !strings.Contains(out, "msg=stopped") {
		t.Fatalf("no line says that the relay stopped before serving:\n%s", out)
	}
	again, err := server.New(cfg)
	if err != nil {
		t.Fatalf("the logs of a relay that stopped before serving are still held: %v", err)
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}
}

// A stop during a reload that is opening topics is acted on without waiting for
// the topics: the reload stops after the one it is on.
func TestAStopDuringAReloadIsNotHeldForTheTopicsBeingAdded(t *testing.T) {
	s := newSite(t)
	d := s.start()
	var topics strings.Builder
	topics.WriteString(`"topics":{"events":{"retention":"-1s"}`)
	for i := range 300 {
		fmt.Fprintf(&topics, `,"added%d":{"retention":"-1s"}`, i)
	}
	// checkpoint_interval changes only at a restart: reload says so before it opens the topics.
	topics.WriteString(`},"checkpoint_interval":"45s"`)
	s.write(topics.String())
	d.signals <- syscall.SIGHUP
	d.wait("setting=checkpoint_interval")
	start := time.Now()
	if code := d.end(); code != exitOK {
		t.Fatalf("exit %d:\n%s", code, d.log.String())
	}
	out := d.log.String()
	if strings.Contains(out, "topic added") || !strings.Contains(out, "reloaded complete=false") || !strings.Contains(out, "stopped") {
		t.Fatalf("a stop %v into a reload of 300 topics did not stop it:\n%.2000s", time.Since(start), out)
	}
}
