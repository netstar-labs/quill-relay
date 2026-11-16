package client

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Close of a Client closes its Producers together: each gets CloseTimeout from the
// start, so a relay that is down costs CloseTimeout, not CloseTimeout per topic.
func TestClientCloseClosesProducersTogether(t *testing.T) {
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	const closeTimeout = 400 * time.Millisecond
	c := dial(t, ts, func(o *Options) { o.CloseTimeout = closeTimeout; o.FlushInterval = time.Hour })
	topics := []string{"t1", "t2", "t3", "t4", "t5"}
	for _, name := range topics {
		if _, err := c.Topic(name).Append([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	begun := time.Now()
	err := c.Close()
	if took := time.Since(begun); took > 3*closeTimeout/2 {
		t.Fatalf("Close of five topics took %v with a CloseTimeout of %v", took, closeTimeout)
	}
	if !errors.Is(err, ErrUndelivered) {
		t.Fatalf("Close = %v", err)
	}
	prev := -1
	for _, name := range topics {
		i := strings.Index(err.Error(), "topic "+name+": ")
		if i < 0 || i < prev {
			t.Fatalf("the error does not name %s, or not in order: %v", name, err)
		}
		prev = i
	}
}
