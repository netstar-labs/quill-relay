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

// A stop that arrives as the logs finish opening is acted on before the relay
// listens: it never logs "serving".
func TestAStopRequestedBeforeServingIsActedOnBeforeServing(t *testing.T) {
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
