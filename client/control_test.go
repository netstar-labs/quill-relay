package client

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The control calls of the package that no other test of it makes (they ran only
// from the tests of server, ship and cmd, so that a break in one was found far
// from it): each is made here against a server that answers as the relay does,
// and what it sent and what it returned are checked.

// seen is one request a control stub was sent.
type seen struct {
	method, path, query string
	body                []byte
	key                 keys.ID
}

// controlStub records every request and answers each by handle, which returns
// the body of a 200.
type controlStub struct {
	mu   sync.Mutex
	reqs []seen
}

func (s *controlStub) handler(handle func(r seen) (status int, body any)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		key, _ := keys.State(r.TLS)
		in := seen{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, body: body, key: key}
		s.mu.Lock()
		s.reqs = append(s.reqs, in)
		s.mu.Unlock()
		status, out := handle(in)
		if status != http.StatusOK {
			w.WriteHeader(status)
			w.Write(wire.EncodeError(wire.ErrorBody{Code: "scripted", Message: "as the test asked"}))
			return
		}
		w.Write(wire.EncodeControl(out))
	})
}

func (s *controlStub) seen() []seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reqs)
}

// The checksum is the one the relay computes (the literals are those that pin
// wire.RecordSum, computed independently of it).
func TestRecordSumIsTheRelaysChecksum(t *testing.T) {
	for _, tc := range []struct {
		at      int64
		payload string
		want    uint32
	}{
		{1700000000, "hello", 0x71947b67},
		{-1, "", 0x48674bc7},
	} {
		if got := RecordSum(tc.at, []byte(tc.payload)); got != tc.want {
			t.Errorf("RecordSum(%d, %q) = %08x, want %08x", tc.at, tc.payload, got, tc.want)
		}
	}
}

func TestStreamsListsThePrincipalsStreams(t *testing.T) {
	id := envelope.StreamID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	var stub controlStub
	ts := serveTLS(t, stub.handler(func(seen) (int, any) {
		return http.StatusOK, wire.StreamsResponse{Streams: []wire.StreamInfo{
			{ID: hex.EncodeToString(id[:]), HWM: 90, LastCentral: 120, LastSeen: 1700000000, GapsTotal: 3, Gaps: []wire.Gap{{From: 5, To: 9}, {From: 20, To: 21}}, Resets: 2, LastResetAt: 1700000500},
			{ID: strings.Repeat("00", 16), HWM: 1},
		}}
	}))
	c := dial(t, ts, nil)
	got, err := c.Streams("a/b")
	if err != nil {
		t.Fatal(err)
	}
	reqs := stub.seen()
	if len(reqs) != 1 || reqs[0].method != http.MethodGet || reqs[0].path != "/v1/topics/a%2Fb/streams" {
		t.Fatalf("the request was %+v: want one GET with the topic escaped in the path", reqs)
	}
	if len(got) != 2 {
		t.Fatalf("%d streams, want 2: %+v", len(got), got)
	}
	first := got[0]
	if first.ID != id || first.HWM != 90 || first.LastCentral != 120 || !first.LastSeen.Equal(time.Unix(1700000000, 0)) ||
		first.GapsTotal != 3 || first.Resets != 2 || !first.LastReset.Equal(time.Unix(1700000500, 0)) ||
		!slices.Equal(first.Gaps, []quill.Hole{{From: 5, To: 9}, {From: 20, To: 21}}) {
		t.Errorf("the first stream = %+v", first)
	}
	if second := got[1]; second.HWM != 1 || !second.LastReset.IsZero() || second.Gaps != nil {
		t.Errorf("the second stream = %+v: want a mark of 1, no gaps and no reset", second)
	}

	// An id that is not 32 hex digits is an unusable answer, not a stream with a zero id.
	bad := serveTLS(t, stub.handler(func(seen) (int, any) {
		return http.StatusOK, wire.StreamsResponse{Streams: []wire.StreamInfo{{ID: "not hex"}}}
	}))
	if _, err := dial(t, bad, nil).Streams(testTopic); err == nil || !strings.Contains(err.Error(), "unusable answer") {
		t.Errorf("Streams with a bad id = %v", err)
	}
	refused := serveTLS(t, stub.handler(func(seen) (int, any) { return http.StatusForbidden, nil }))
	var se *StatusError
	if _, err := dial(t, refused, nil).Streams(testTopic); !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Errorf("Streams refused = %v", err)
	}
}

func TestConsumersListsWhatTheRelayShows(t *testing.T) {
	var stub controlStub
	ts := serveTLS(t, stub.handler(func(seen) (int, any) {
		return http.StatusOK, wire.ConsumersResponse{Consumers: []wire.ConsumerInfo{
			{Name: "billing", Offset: 8, Lag: 3, Protected: true},
			{Name: "job-1", Offset: 11, Leased: true, Damaged: true, BehindFirst: true, Stale: true},
		}}
	}))
	c := dial(t, ts, nil)
	got, err := c.Reader("a b").Consumers()
	if err != nil {
		t.Fatal(err)
	}
	reqs := stub.seen()
	if len(reqs) != 1 || reqs[0].method != http.MethodGet || reqs[0].path != "/v1/topics/a%20b/consumers" {
		t.Fatalf("the request was %+v: want one GET with the topic escaped in the path", reqs)
	}
	want := []ConsumerInfo{
		{Name: "billing", Offset: 8, Lag: 3, Protected: true},
		{Name: "job-1", Offset: 11, Leased: true, Damaged: true, BehindFirst: true, Stale: true},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Consumers = %+v, want %+v", got, want)
	}
	refused := serveTLS(t, stub.handler(func(seen) (int, any) { return http.StatusForbidden, nil }))
	var se *StatusError
	if _, err := dial(t, refused, nil).Reader(testTopic).Consumers(); !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Errorf("Consumers refused = %v", err)
	}
}

func TestStreamResetAsksForTheMarkAndReturnsWhatItWas(t *testing.T) {
	id := envelope.StreamID{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	var stub controlStub
	ts := serveTLS(t, stub.handler(func(seen) (int, any) { return http.StatusOK, wire.ResetResponse{HWM: 40, Was: 90} }))
	c := dial(t, ts, nil)
	was, err := c.Stream("a b", id).Reset(context.Background(), 40, "the log was restored")
	if err != nil || was != 90 {
		t.Fatalf("Reset = %d, %v: want the mark as it was, 90", was, err)
	}
	reqs := stub.seen()
	if len(reqs) != 1 || reqs[0].method != http.MethodPost || reqs[0].path != "/v1/topics/a%20b/streams/"+hex.EncodeToString(id[:])+"/reset" {
		t.Fatalf("the request was %+v: want one POST to the stream's reset route", reqs)
	}
	body, err := wire.DecodeControl[wire.ResetRequest](reqs[0].body)
	if err != nil || body.To == nil || *body.To != 40 || body.Reason != "the log was restored" {
		t.Fatalf("the body was %s (%v): want to 40 and the reason", reqs[0].body, err)
	}
	// A mark of 0 is sent as 0: the relay requires the member, so that a body without it is not a reset.
	if _, err := c.Stream(testTopic, id).Reset(context.Background(), 0, "r"); err != nil {
		t.Fatal(err)
	}
	if body := stub.seen()[1].body; !strings.Contains(string(body), `"to":0`) {
		t.Errorf("a reset to 0 sent %s", body)
	}
	refused := serveTLS(t, stub.handler(func(seen) (int, any) { return http.StatusConflict, nil }))
	var se *StatusError
	if was, err := dial(t, refused, nil).Stream(testTopic, id).Reset(context.Background(), 1, "r"); !errors.As(err, &se) || se.Status != http.StatusConflict || was != 0 {
		t.Errorf("Reset refused = %d, %v", was, err)
	}
}

// rotationRelay stands in for a relay that rotates keys: the key the file held at
// first (old) is bound; the new one is bound when it redeems the secret that old
// was given. With bound set the new key is known already, as after a rotation that
// was interrupted.
type rotationRelay struct {
	stub     controlStub
	old      keys.ID
	secret   string
	mu       sync.Mutex
	boundKey keys.ID // the key that redeemed
	bound    bool
}

func (r *rotationRelay) handle(in seen) (int, any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case in.path == "/v1/topics" && (in.key == r.old || r.bound && in.key == r.boundKey):
		return http.StatusOK, wire.TopicsResponse{Topics: []string{testTopic}}
	case in.path == "/v1/topics":
		return http.StatusUnauthorized, nil
	case in.path == "/v1/keys/rotate" && in.key == r.old:
		secret, err := keys.NewSecret()
		if err != nil {
			panic(err)
		}
		r.secret = secret.String()
		return http.StatusOK, wire.RotateResponse{Secret: r.secret, Expires: 1, GraceSeconds: 3600}
	case in.path == "/v1/enrol" && in.key != r.old:
		req, err := wire.DecodeControl[wire.EnrolRequest](in.body)
		if err != nil || r.secret == "" || req.Secret != r.secret {
			return http.StatusForbidden, nil
		}
		r.bound, r.boundKey = true, in.key
		return http.StatusOK, wire.EnrolResponse{Principal: "edge"}
	}
	return http.StatusNotFound, nil
}

func (r *rotationRelay) count(path string) (n int) {
	for _, in := range r.stub.seen() {
		if in.path == path {
			n++
		}
	}
	return n
}

// Rotate asks the relay, with the old key, for a secret; redeems it with the new
// key, written beside the file first; and only then moves the new key into the file,
// which keeps the relay and the pins it had.
func TestRotateReplacesTheKeyOnceTheRelayHasBoundTheNewOne(t *testing.T) {
	dir := t.TempDir()
	relay := &rotationRelay{}
	ts := serveTLS(t, relay.stub.handler(relay.handle))
	path := filepath.Join(dir, "client.key")
	before, err := keys.Create(path, ts.URL, []keys.ID{testRelay.Pin})
	if err != nil {
		t.Fatal(err)
	}
	relay.old = keys.IDOf(before.Key)

	if err := Rotate(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	after, err := keys.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !relay.bound || keys.IDOf(after.Key) != relay.boundKey || after.Key.Equal(before.Key) {
		t.Fatalf("the key file holds %s; the relay bound %s (bound: %v), and the old key was %s", keys.IDOf(after.Key), relay.boundKey, relay.bound, relay.old)
	}
	if after.Relay != before.Relay || !slices.Equal(after.Pins, before.Pins) {
		t.Errorf("the key file after the rotation: %+v, before: %+v: the relay and the pins must stay", after, before)
	}
	if _, err := os.Stat(path + ".new"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the rotation left its working file: %v", err)
	}
	if relay.count("/v1/keys/rotate") != 1 || relay.count("/v1/enrol") != 1 {
		t.Errorf("the relay was asked %v", relay.stub.seen())
	}

	// A refusal of the rotation leaves the file as it was, and the working file for the next run.
	refusing := serveTLS(t, relay.stub.handler(func(in seen) (int, any) {
		if in.path == "/v1/topics" {
			return http.StatusUnauthorized, nil
		}
		return http.StatusForbidden, nil
	}))
	other := filepath.Join(dir, "other.key")
	kept, err := keys.Create(other, refusing.URL, []keys.ID{testRelay.Pin})
	if err != nil {
		t.Fatal(err)
	}
	var se *StatusError
	if err := Rotate(context.Background(), other); !errors.As(err, &se) || se.Status != http.StatusForbidden {
		t.Fatalf("Rotate refused = %v", err)
	}
	if now, err := keys.Load(other); err != nil || !now.Key.Equal(kept.Key) {
		t.Errorf("a refused rotation changed the key file: %v", err)
	}
	if _, err := os.Stat(other + ".new"); err != nil {
		t.Errorf("a refused rotation did not keep its working file to be finished: %v", err)
	}
}

// A Rotate that was interrupted after the relay bound the new key has only the file
// to move, and asks for no second secret. A key file that is a symlink is rotated
// where it really is, and the link stays.
func TestRotateFinishesAnInterruptedRunAndFollowsASymlink(t *testing.T) {
	dir := t.TempDir()
	relay := &rotationRelay{}
	ts := serveTLS(t, relay.stub.handler(relay.handle))
	target := filepath.Join(dir, "target.key")
	before, err := keys.Create(target, ts.URL, []keys.ID{testRelay.Pin})
	if err != nil {
		t.Fatal(err)
	}
	relay.old = keys.IDOf(before.Key)
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	half, err := keys.Create(target+".new", ts.URL, []keys.ID{testRelay.Pin})
	if err != nil {
		t.Fatal(err)
	}
	relay.bound, relay.boundKey = true, keys.IDOf(half.Key) // bound before the run was interrupted

	if err := Rotate(context.Background(), link); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link is gone: %v", err)
	}
	if now, err := keys.Load(target); err != nil || !now.Key.Equal(half.Key) {
		t.Fatalf("the target did not take the key the relay had bound: %v", err)
	}
	if _, err := os.Stat(link + ".new"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a working file was made beside the link: %v", err)
	}
	if _, err := os.Stat(target + ".new"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the rotation left its working file beside the target: %v", err)
	}
	if n := relay.count("/v1/keys/rotate") + relay.count("/v1/enrol"); n != 0 {
		t.Errorf("a bound key was bound again: %d requests", n)
	}
	if err := Rotate(context.Background(), filepath.Join(dir, "missing.key")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Rotate with a missing key file = %v", err)
	}
}
