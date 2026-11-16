package client

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

// The Producer is failing only after an attempt has failed, so against a relay that
// accepts the request and never answers, an Append into a full buffer waits for the
// request to time out, up to RequestTimeout, before it returns ErrBackpressure. The
// docs say so; this is what they describe.
func TestAppendIntoAFullBufferWaitsOutARequestToAHungRelay(t *testing.T) {
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	const requestTimeout = 600 * time.Millisecond
	c := dial(t, ts, func(o *Options) { o.MaxBufferBytes = 100; o.RequestTimeout = requestTimeout })
	p := c.Topic(testTopic)
	if _, err := p.Append(make([]byte, 60)); err != nil {
		t.Fatal(err)
	}
	begun := time.Now()
	_, err := p.Append(make([]byte, 60))
	took := time.Since(begun)
	if !errors.Is(err, ErrBackpressure) {
		t.Fatalf("the second Append = %v after %v", err, took)
	}
	if took < requestTimeout/2 || took > 3*requestTimeout {
		t.Fatalf("the second Append returned after %v, want about RequestTimeout (%v)", took, requestTimeout)
	}
}
