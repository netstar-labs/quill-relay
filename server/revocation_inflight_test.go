package server

import (
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// Revocation is decided once for a request, when it is admitted (L2-52). What
// docs/userguide.md, docs/protocol.md and the text of `enrol revoke` say is
// that a request admitted before the revocation completes runs to its end (an
// upload, until its body has arrived or limits.read_timeout, 2 minutes by
// default; a long poll, until a record arrives or limits.wait, 30 seconds by
// default) and that a request that starts after it is refused with 401. This
// pins both halves with a real Keys store and the operator's own Revoke.
//
// The test does not wait on a clock: each request is held by a body or a wait
// that the test itself releases, after it has seen the relay admit it.

func TestARevocationDoesNotCutARequestAlreadyAdmitted(t *testing.T) {
	if DefaultReadTimeout != 2*time.Minute || DefaultWait != 30*time.Second {
		t.Fatalf("the documents say read_timeout 2 minutes and wait 30 seconds; the defaults are %v and %v", DefaultReadTimeout, DefaultWait)
	}
	k := startKeyed(t, `{"edge-07":`+everything+`,"edge-08":`+everything+`}`, nil)
	path7, id7 := k.client("edge-07")
	path8, _ := k.client("edge-08")
	cert7 := certOf(t, path7)
	c8 := k.http(certOf(t, path8), false)

	slotsHeld := func() int {
		k.s.slots.mu.Lock()
		defer k.s.slots.mu.Unlock()
		return k.s.slots.total
	}

	// An upload: the headers and half of the body are sent, and the relay has
	// admitted it (it holds a request slot, which it takes after authenticating).
	body := encoded(sid(1), 1, 3)
	pr, pw := io.Pipe()
	req, err := http.NewRequest(http.MethodPost, "https://"+k.addr+appendPath(testTopic), pr)
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = int64(len(body))
	type result struct {
		status int
		body   []byte
		err    error
	}
	upload := make(chan result, 1)
	go func() {
		resp, err := k.http(cert7, true).Do(req)
		if err != nil {
			upload <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		upload <- result{status: resp.StatusCode, body: b}
	}()
	go pw.Write(body[:len(body)/2])
	waitFor(t, "the relay to admit the upload", func() bool { return slotsHeld() == 1 })

	// A long poll by the same principal, waiting at the head of an empty log.
	poll := make(chan result, 1)
	go func() {
		resp, err := k.http(cert7, false).Get("https://" + k.addr + base + "/records?from=1&wait=20000")
		if err != nil {
			poll <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		poll <- result{status: resp.StatusCode, body: b}
	}()
	waitFor(t, "the relay to admit the long poll", func() bool { return waitingNow(k.s) == 1 })

	// The operator revokes the key, as `enrol revoke` does.
	if n, err := k.operator().Revoke(id7.String()); err != nil || n != 1 {
		t.Fatalf("Revoke = %d, %v", n, err)
	}

	// A request that starts after it is refused, on both routes.
	cNew := k.http(cert7, false)
	if status, _, _ := k.call(cNew, http.MethodPost, appendPath(testTopic), encoded(sid(2), 1, 1)); status != http.StatusUnauthorized {
		t.Errorf("an append started after the revocation: %d, want 401", status)
	}
	if status, _, _ := k.call(k.http(cert7, false), http.MethodGet, base+"/records?from=1", nil); status != http.StatusUnauthorized {
		t.Errorf("a read started after the revocation: %d, want 401", status)
	}

	// The admitted long poll is answered with a record written after the
	// revocation, by another principal.
	if status, _, b := k.call(c8, http.MethodPost, appendPath(testTopic), encoded(sid(3), 1, 1)); status != http.StatusOK {
		t.Fatalf("edge-08's append: %d %s", status, b)
	}
	select {
	case r := <-poll:
		if r.err != nil || r.status != http.StatusOK {
			t.Fatalf("the long poll admitted before the revocation: %d, %v; documented: it is answered", r.status, r.err)
		}
		if f, err := wire.DecodeFrames(r.body); err != nil || f.Count != 1 {
			t.Fatalf("the long poll's answer holds %d frames (%v), want edge-08's one record", f.Count, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the long poll admitted before the revocation was not answered")
	}

	// The admitted upload is stored: the rest of its body arrives after the
	// revocation, and it is acknowledged under the revoked principal.
	if _, err := io.Copy(pw, bytes.NewReader(body[len(body)/2:])); err != nil {
		t.Fatal(err)
	}
	pw.Close()
	select {
	case r := <-upload:
		if r.err != nil || r.status != http.StatusOK {
			t.Fatalf("the upload admitted before the revocation: %d, %v; documented: it is stored", r.status, r.err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the upload admitted before the revocation was not answered")
	}
	// Three records of the revoked principal, one of edge-08, none of the refused append.
	if head := k.s.Stat().Topics[testTopic].Log.Head; head != 4 {
		t.Errorf("%d records stored, want 4: the three of the upload admitted before the revocation and edge-08's", head)
	}
}

// An access reload that takes a principal's rights away is held to the same
// terms for the one request whose admission can be observed: a long poll that
// is waiting has been allowed (the waiting place is taken after the check), so
// the reload comes after its admission without any wait on a clock. A request
// for the topic that starts after the reload has applied is 403; what a reload
// does to an upload in flight is not pinned, because the moment its check
// passes is not observable from outside.
func TestAnAccessReloadDoesNotCutALongPollAlreadyAdmitted(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`,"edge-08":`+everything+`}`, nil)
	path7, _ := k.client("edge-07")
	path8, _ := k.client("edge-08")
	cert7 := certOf(t, path7)

	type result struct {
		status int
		body   []byte
		err    error
	}
	poll := make(chan result, 1)
	go func() {
		resp, err := k.http(cert7, false).Get("https://" + k.addr + base + "/records?from=1&wait=20000")
		if err != nil {
			poll <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		poll <- result{status: resp.StatusCode, body: b}
	}()
	waitFor(t, "the relay to admit the long poll", func() bool { return waitingNow(k.s) == 1 })

	keystest.WriteAccess(k.access(), `{"edge-07":{},"edge-08":`+everything+`}`)
	if err := k.rules.Reload(); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := k.call(k.http(cert7, false), http.MethodGet, base+"/records?from=1", nil); status != http.StatusForbidden {
		t.Errorf("a read started after the reload: %d, want 403", status)
	}
	if status, _, b := k.call(k.http(certOf(t, path8), false), http.MethodPost, appendPath(testTopic), encoded(sid(3), 1, 1)); status != http.StatusOK {
		t.Fatalf("edge-08's append: %d %s", status, b)
	}
	select {
	case r := <-poll:
		if r.err != nil || r.status != http.StatusOK {
			t.Fatalf("the long poll admitted before the reload: %d, %v; documented: it is answered", r.status, r.err)
		}
		if f, err := wire.DecodeFrames(r.body); err != nil || f.Count != 1 {
			t.Fatalf("the long poll's answer holds %d frames (%v), want edge-08's one record", f.Count, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the long poll admitted before the reload was not answered")
	}
}
