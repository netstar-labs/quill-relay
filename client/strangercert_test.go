package client

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A relay's certificate is parsed by crypto/tls before the pin is looked at, so
// a peer that is no relay at all chooses the text of the error: 60 KB of URI that
// does not parse comes back as 120 KB. Whoever prints the error, a log line
// or a command's output, would print the stranger's text; it is cut where the
// error is made, and what it wraps is kept.
func TestATransportErrorDoesNotCarryAStrangersCertificateWhole(t *testing.T) {
	endpoint := keystest.ServeUnparseable(t, 60000)
	identity, _ := testRelay.Client(t.TempDir(), endpoint)
	c, err := Dial(Options{Identity: identity, RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_, err = c.Stream(testTopic, envelope.StreamID{1}).State(context.Background())
	if err == nil {
		t.Fatal("a relay with a certificate that does not parse answered")
	}
	msg := err.Error()
	if len(msg) > 4<<10 {
		t.Errorf("one stranger's certificate made an error of %d bytes; it starts %.200s", len(msg), msg)
	}
	var ue *url.Error
	if !errors.As(err, &ue) {
		t.Errorf("the error no longer wraps the transport's: %T", err)
	}
}
