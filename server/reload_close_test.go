package server

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
)

// A Close during a Reload that is opening topics stops the Reload after the
// topic it is on, rather than waiting for every added topic: the stop of a
// relay is not held for as long as the rebuild of the topics it was adding.
func TestACloseDuringAReloadStopsItAfterTheTopicItIsOn(t *testing.T) {
	cfg := testConfig(t)
	var opened atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	cfg.open = func(c quill.Config) (topicLog, error) {
		if opened.Add(1) == 2 { // the first topic the Reload adds
			close(entered)
			<-release
		}
		return openQuill(c)
	}
	s := start(t, cfg)
	topics := []Topic{cfg.Topics[0]}
	for _, n := range []string{"a", "b", "c", "d"} {
		topics = append(topics, Topic{Name: n, Log: quill.Config{Retention: -1}})
	}
	reloaded := make(chan error, 1)
	go func() { reloaded <- s.Reload(topics, Limits{}) }()
	<-entered
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	// Close marks the relay closed before it waits for the Reload.
	for deadline := time.Now().Add(5 * time.Second); !s.isClosed(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("Close did not mark the server closed")
		}
	}
	close(release)
	if err := <-reloaded; !errors.Is(err, errClosed) {
		t.Fatalf("Reload after a Close: %v, want errClosed", err)
	}
	if err := <-closed; err != nil {
		t.Fatalf("Close: %v", err)
	}
	if n := opened.Load(); n != 2 {
		t.Fatalf("%d logs opened: the Reload went on past the topic it was on after the Close (want 2)", n)
	}
	if n := len(s.allTopics()); n != 1 {
		t.Fatalf("%d topics registered, want only the declared one", n)
	}
}
