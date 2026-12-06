package server

import (
	"errors"
	"fmt"

	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// roomy lifts the enrolment rate limit out of a test's way.
func roomy(c *Config, _ *KeysConfig) {
	c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 10_000, 10_000
}

// refusalOf is a relay's refusal as "status code", "" if err is not one.
func refusalOf(err error) string {
	var se *client.StatusError
	if errors.As(err, &se) {
		return fmt.Sprintf("%d %s", se.Status, se.Code)
	}
	return ""
}

func missing(path string) bool {
	_, err := os.Stat(path)
	return errors.Is(err, os.ErrNotExist)
}

// T26: a client enrols with a one-time token and is then the token's
// principal. The token works once, and not after it has expired.
func TestEnrolmentByToken(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	ctx := testCtx(t)
	dir := t.TempDir()
	token := k.token("edge-07", time.Hour)
	path := filepath.Join(dir, "edge.key")
	principal, err := client.Enrol(ctx, token, path)
	if err != nil || principal != "edge-07" {
		t.Fatalf("Enrol = %q, %v", principal, err)
	}
	f, err := keys.Load(path)
	if err != nil || f.Relay != "https://"+k.addr || len(f.Pins) != 1 || f.Pins[0] != k.relay.Pin {
		t.Fatalf("the key file: %+v, %v", f, err)
	}
	id := keys.IDOf(f.Key)
	if line := k.log.String(); !strings.Contains(line, "key enrolled") || !strings.Contains(line, "principal=edge-07") ||
		!strings.Contains(line, "key="+id.String()) || !strings.Contains(line, "issued_by=operator") {
		t.Fatalf("the enrolment was logged as:\n%s", line)
	}
	if strings.Contains(k.log.String(), token) {
		t.Fatal("the token is in the log")
	}
	// The key is now edge-07, and the relay stores its records as edge-07's.
	c := k.dial(path)
	if _, err := c.Stream(testTopic, sid(1)).Append(ctx, 1, []client.StreamRecord{{Payload: payloadFor(sid(1), 1)}}); err != nil {
		t.Fatalf("an append with the enrolled key: %v", err)
	}
	if got := stored(t, k.root); len(got["edge-07/01ee"]) != 1 {
		t.Fatalf("stored: %v", got)
	}

	// Spent.
	second := filepath.Join(dir, "second.key")
	if _, err := client.Enrol(ctx, token, second); refusalOf(err) != "403 enrol_refused" {
		t.Fatalf("a spent token: %v", err)
	}
	if !missing(second) {
		t.Fatal("a refused enrolment left a key file")
	}
	// Expired, to the second.
	short := k.token("edge-07", time.Minute)
	k.clock.Advance(60)
	if _, err := client.Enrol(ctx, short, second); refusalOf(err) != "403 enrol_refused" {
		t.Fatalf("an expired token: %v", err)
	}
	// A key file is never overwritten, and a token that was not used is not spent.
	fresh := k.token("edge-07", time.Hour)
	if _, err := client.Enrol(ctx, fresh, path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("Enrol over a key file: %v", err)
	}
	if again, _ := keys.Load(path); !again.Key.Equal(f.Key) {
		t.Fatal("Enrol replaced a key")
	}
	if _, err := client.Enrol(ctx, fresh, second); err != nil {
		t.Fatalf("the token that was not used: %v", err)
	}
	if _, err := client.Enrol(ctx, "not-a-token", filepath.Join(dir, "third.key")); !errors.Is(err, keys.ErrToken) || !missing(filepath.Join(dir, "third.key")) {
		t.Fatalf("Enrol with nonsense: %v", err)
	}
	if bindings, tokens, _ := k.operator().List(); len(bindings) != 2 || len(tokens) != 0 {
		t.Fatalf("at the end: %d bindings, %d tokens", len(bindings), len(tokens))
	}
}

// T26, the oracle test of the enrolment route: a token that was never issued,
// one that expired and one that was spent get answers that are the same byte
// for byte, so the route says nothing about which tokens or principals exist.
//
// The controls: the same probe gets a different answer, a 200, with a good
// token, before the refusals and after them. A probe that could not reach the
// redemption, or a relay that refused everything, would fail them.
func TestEveryTokenThatCannotBeRedeemedGetsTheSameAnswer(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	secretOf := func(token string) string {
		tok, err := keys.ParseToken(token)
		if err != nil {
			t.Fatal(err)
		}
		return tok.Secret.String()
	}
	probe := func(secret string) string {
		cert, _ := keystest.NewCert()
		status, h, body := k.call(k.http(cert, false), "POST", "/v1/enrol", wire.EnrolRequest{Secret: secret})
		h.Del("Date")
		return fmt.Sprint(status, " ", h, " ", string(body))
	}
	spent := secretOf(k.token("edge-07", time.Hour))
	expired := secretOf(k.token("edge-07", time.Minute))
	later := secretOf(k.token("edge-07", 24*time.Hour))
	other := secretOf(k.token("billing", 24*time.Hour))
	if got := probe(spent); !strings.HasPrefix(got, "200 ") {
		t.Fatalf("control: a good token was answered %s", got)
	}
	k.clock.Advance(3600)
	never, _ := keys.NewSecret()
	want := probe(never.String())
	if !strings.HasPrefix(want, "403 ") || !strings.Contains(want, wire.CodeEnrolRefused) {
		t.Fatalf("a secret never issued: %s", want)
	}
	for name, secret := range map[string]string{
		"spent":                spent,
		"expired":              expired,
		"never issued, again":  strings.Repeat("ab", 32),
		"not a secret":         "open sesame",
		"empty":                "",
		"a secret and a half":  spent + spent[:32],
		"another's, mistyped":  other[:63] + string("0123456789abcdef"[(strings.IndexByte("0123456789abcdef", other[63])+1)%16]),
		"the right one, upper": strings.ToUpper(spent),
	} {
		if got := probe(secret); got != want {
			t.Errorf("%s is answered\n  %s\nand a secret never issued\n  %s", name, got, want)
		}
	}
	for _, good := range []string{later, other} {
		if got := probe(good); got == want || !strings.HasPrefix(got, "200 ") {
			t.Fatalf("control: after the refusals, a good token was answered %s", got)
		}
	}
	// What the relay logs says more than what it answers, under the budget.
	if n := strings.Count(k.log.String(), "kind="+wire.CodeEnrolRefused); n != 1 {
		t.Fatalf("%d lines for the refused enrolments:\n%s", n, k.log.String())
	}
	if n := k.s.Stat().Refusals[wire.CodeEnrolRefused]; n != 9 {
		t.Fatalf("%d refusals counted", n)
	}
	// The route is POST only, and it is there only for a key with no principal.
	stranger, _ := keystest.NewCert()
	if status, h, _ := k.call(k.http(stranger, true), "GET", "/v1/enrol", nil); status != 405 || h.Get("Allow") != "POST" {
		t.Errorf("GET /v1/enrol: %d", status)
	}
	path, _ := k.client("edge-07")
	unused := secretOf(k.token("billing", time.Hour))
	if status, _, body := k.call(k.http(certOf(t, path), true), "POST", "/v1/enrol", wire.EnrolRequest{Secret: unused}); status != 404 {
		t.Errorf("POST /v1/enrol with an enrolled key: %d %s", status, body)
	}
	if got := probe(unused); !strings.HasPrefix(got, "200 ") {
		t.Errorf("the token an enrolled key tried was spent: %s", got)
	}
}

// T26: one token, many clients at once: exactly one of them is enrolled.
func TestConcurrentEnrolmentsBindExactlyOneKey(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	dir := t.TempDir()
	for round := range 5 {
		token := k.token("edge-07", time.Hour)
		const racers = 8
		var (
			wg  sync.WaitGroup
			won atomic.Int32
		)
		ctx := testCtx(t)
		for i := range racers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				path := filepath.Join(dir, fmt.Sprintf("r%d-c%d.key", round, i))
				_, err := client.Enrol(ctx, token, path)
				switch {
				case err == nil:
					won.Add(1)
				case refusalOf(err) != "403 enrol_refused":
					t.Errorf("Enrol: %v", err)
				case !missing(path):
					t.Errorf("a refused enrolment left %s", path)
				}
			}()
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Fatalf("round %d: %d enrolments succeeded", round, won.Load())
		}
	}
	if bindings, _, _ := k.operator().List(); len(bindings) != 5 {
		t.Fatalf("%d keys bound by 5 tokens", len(bindings))
	}
	if files, _ := os.ReadDir(dir); len(files) != 5 {
		t.Fatalf("%d key files left by 5 tokens", len(files))
	}
}

// T26: the key that is bound is the one the TLS handshake proved. A body
// cannot name another key, or a principal: a body that tries is malformed,
// and spends nothing.
func TestTheBoundKeyIsTheHandshakeKey(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	tok, _ := keys.ParseToken(k.token("edge-07", time.Hour))
	cert, mine := keystest.NewCert()
	_, other := keystest.NewCert()
	c := k.http(cert, true)
	for _, body := range []string{
		`{"secret":"` + tok.Secret.String() + `","key":"` + other.String() + `"}`,
		`{"secret":"` + tok.Secret.String() + `","principal":"root"}`,
		`{"key":"` + other.String() + `"}`,
		`{"secret":"` + tok.Secret.String() + `"} {"key":"` + other.String() + `"}`,
		`[]`,
		``,
	} {
		status, _, answer := k.call(c, "POST", "/v1/enrol", body)
		if e, _ := wire.DecodeError(answer); status != 400 || e.Code != wire.CodeMalformed {
			t.Errorf("body %s: %d %s", body, status, answer)
		}
	}
	if bindings, tokens, _ := k.operator().List(); len(bindings) != 0 || len(tokens) != 1 {
		t.Fatalf("after the malformed bodies: %d bindings, %d tokens", len(bindings), len(tokens))
	}
	status, _, answer := k.call(c, "POST", "/v1/enrol", wire.EnrolRequest{Secret: tok.Secret.String()})
	if got, err := wire.DecodeControl[wire.EnrolResponse](answer); status != 200 || err != nil || got.Principal != "edge-07" {
		t.Fatalf("the enrolment: %d %s", status, answer)
	}
	store := k.operator()
	if b, ok, _ := store.Find(mine); !ok || b.Principal != "edge-07" {
		t.Fatal("the key of the handshake was not bound")
	}
	if _, ok, _ := store.Find(other); ok {
		t.Fatal("a key named in a body was bound")
	}
	// An oversized body is refused before it is read whole.
	if status, _, _ := k.call(k.http(cert, true), "POST", "/v1/keys/rotate", nil); status != 200 {
		t.Fatalf("the enrolled key cannot use the relay: %d", status)
	}
	big, _ := keystest.NewCert()
	if status, _, _ := k.call(k.http(big, true), "POST", "/v1/enrol", `{"secret":"`+strings.Repeat("a", 2*wire.MaxControlBody)+`"}`); status != 413 {
		t.Errorf("an oversized enrolment body: %d", status)
	}
}

// T26: a client checks the relay against the key in the token before it
// sends anything. A token taken to a relay with another key gives that relay
// nothing: not the secret, not a request.
func TestATokenForAnotherRelayKeyIsNotSentToThisOne(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	real, _ := keys.ParseToken(k.token("edge-07", time.Hour))
	elsewhere := keystest.NewRelay(t.TempDir())
	forged := keys.Token{Addr: k.addr, Pin: elsewhere.Pin, Secret: real.Secret}.String()
	path := filepath.Join(t.TempDir(), "edge.key")
	if _, err := client.Enrol(testCtx(t), forged, path); !errors.Is(err, client.ErrPin) {
		t.Fatalf("Enrol at a relay with another key: %v", err)
	}
	if !missing(path) {
		t.Fatal("the failed enrolment left a key file")
	}
	st := k.s.Stat()
	if len(st.Refusals) != 0 || strings.Contains(k.log.String(), "enrol") {
		t.Fatalf("a request reached the relay: %v\n%s", st.Refusals, k.log.String())
	}
	// The secret was not spent: the real token still works.
	if _, err := client.Enrol(testCtx(t), real.String(), path); err != nil {
		t.Fatalf("the real token, afterwards: %v", err)
	}
}

// T26: a missing key file is an error, never a reason to make a key.
func TestAMissingKeyFileIsAnErrorNotANewKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "none.key")
	if _, err := client.Dial(client.Options{Identity: path}); !errors.Is(err, client.ErrConfig) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Dial with a missing key file: %v", err)
	}
	if _, err := client.Dial(client.Options{Endpoint: "https://relay.example:1"}); !errors.Is(err, client.ErrConfig) {
		t.Fatalf("Dial with no key file: %v", err)
	}
	if err := client.Rotate(testCtx(t), path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Rotate with a missing key file: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was made: %v", entries)
	}
}

// T26: a client rotates its own key. The relay binds the new one, proved in a
// handshake of its own, to the same principal, and retires the old one after
// the grace period, to the second.
func TestAClientRotatesItsKey(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy) // grace: one hour
	ctx := testCtx(t)
	path, oldID := k.client("edge-07")
	before, _ := keys.Load(path)
	oldCert := certOf(t, path)
	works := func(c *http.Client) int {
		status, _, _ := k.call(c, "GET", base+"/head", nil)
		return status
	}
	if err := client.Rotate(ctx, path); err != nil {
		t.Fatal(err)
	}
	after, err := keys.Load(path)
	if err != nil || after.Key.Equal(before.Key) || after.Relay != before.Relay || fmt.Sprint(after.Pins) != fmt.Sprint(before.Pins) {
		t.Fatalf("the key file after the rotation: %+v, %v", after, err)
	}
	if !missing(path + ".new") {
		t.Fatal("the rotation left its working file")
	}
	newID := keys.IDOf(after.Key)
	if log := k.log.String(); !strings.Contains(log, "key rotation started") || !strings.Contains(log, "key="+oldID.String()) ||
		!strings.Contains(log, "key enrolled") || !strings.Contains(log, "key="+newID.String()) || !strings.Contains(log, "rotation of "+oldID.String()) {
		t.Fatalf("the rotation was logged as:\n%s", log)
	}
	// Both keys are edge-07 during the grace period.
	oldClient, newClient := k.http(oldCert, false), k.http(certOf(t, path), false)
	k.clock.Advance(3599)
	if works(oldClient) != 200 || works(newClient) != 200 {
		t.Fatal("a key stopped working inside the grace period")
	}
	k.clock.Advance(1)
	if got := works(oldClient); got != 401 {
		t.Fatalf("the old key after the grace period: %d", got)
	}
	if got := works(newClient); got != 200 {
		t.Fatalf("the new key after the grace period: %d", got)
	}

	// A rotation that was interrupted before the relay bound the new key is
	// finished by running it again, with the key already written.
	half, err := keys.Create(path+".new", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Rotate(ctx, path); err != nil {
		t.Fatal(err)
	}
	if now, _ := keys.Load(path); !now.Key.Equal(half.Key) || now.Relay != before.Relay || len(now.Pins) != 1 {
		t.Fatalf("the interrupted rotation did not finish with its own key: %+v", now)
	}
	// One that was interrupted after the relay bound the new key only has the file to move.
	bound, err := keys.Create(path+".new", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.operator().Bind(keys.IDOf(bound.Key), "edge-07", "test"); err != nil {
		t.Fatal(err)
	}
	k.log.Reset()
	if err := client.Rotate(ctx, path); err != nil {
		t.Fatal(err)
	}
	if now, _ := keys.Load(path); !now.Key.Equal(bound.Key) || !missing(path+".new") {
		t.Fatal("the rotation the relay had finished was not finished in the file")
	}
	if strings.Contains(k.log.String(), "key rotation started") {
		t.Fatal("a finished rotation was started again")
	}

	// G9: a principal cannot fill the bindings by rotating.
	for range keys.MaxKeysPerPrincipal {
		_, id := keystest.NewCert()
		if err := k.operator().Bind(id, "edge-07", "test"); err != nil {
			t.Fatal(err)
		}
	}
	current, _ := keys.Load(path)
	if err := client.Rotate(ctx, path); refusalOf(err) != "429 principal_busy" {
		t.Fatalf("a rotation with %d keys held: %v", keys.MaxKeysPerPrincipal+1, err)
	}
	if now, _ := keys.Load(path); !now.Key.Equal(current.Key) {
		t.Fatal("a refused rotation changed the key file")
	}
	// A key the relay no longer knows cannot start a rotation.
	if _, err := k.operator().Revoke("edge-07"); err != nil {
		t.Fatal(err)
	}
	if err := client.Rotate(ctx, path); refusalOf(err) != "401 unauthenticated" {
		t.Fatalf("a rotation by a revoked key: %v", err)
	}
}

// G9: a principal cannot make the relay write its bindings without bound by
// rotating: every rotation is a synchronous write that lookups wait behind.
// The count is per principal, in a fixed minute.
func TestTheRotationRateLimit(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`,"edge-08":`+everything+`}`, roomy)
	path, _ := k.client("edge-07")
	other, _ := k.client("edge-08")
	c, o := k.http(certOf(t, path), false), k.http(certOf(t, other), false)
	rotate := func(c *http.Client) (int, http.Header, []byte) { return k.call(c, "POST", "/v1/keys/rotate", nil) }

	// A client that rotates a few times a minute is not in the way.
	granted := 0
	var status int
	var header http.Header
	var answer []byte
	for granted < 100 {
		status, header, answer = rotate(c)
		if status != 200 {
			break
		}
		granted++
	}
	// The figure is the document's, 6 a minute (docs/design/scope.md G9: "the seventh is 429"),
	// not the constant's: the loop above stops at the first refusal, so a constant of 60 would
	// pass a comparison with itself.
	if granted != 6 {
		t.Fatalf("%d rotations were granted in a minute, then %d %s", granted, status, answer)
	}
	// The clock stands 20 seconds into its minute.
	if e, _ := wire.DecodeError(answer); status != 429 || e.Code != wire.CodeRateLimited || header.Get("Retry-After") != "40" {
		t.Fatalf("over the limit: %d %s, Retry-After %q", status, answer, header.Get("Retry-After"))
	}
	if log := k.log.String(); strings.Count(log, "key rotation started") != granted {
		t.Fatalf("%d rotations were granted, and the log says:\n%s", granted, log)
	}
	// Another principal's count is its own.
	if status, _, answer := rotate(o); status != 200 {
		t.Fatalf("another principal's rotation: %d %s", status, answer)
	}
	k.clock.Advance(39)
	if status, _, _ := rotate(c); status != 429 {
		t.Fatalf("a second before the minute ends: %d", status)
	}
	k.clock.Advance(1)
	if status, _, answer := rotate(c); status != 200 {
		t.Fatalf("in the next minute: %d %s", status, answer)
	}
}

// T26: the enrolment route's rate limit, per source address and in all. A
// good token is refused like a bad one while the limit is reached, and is not
// spent by it.
func TestTheEnrolmentRateLimit(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttemptsPerAddress = 3
	})
	ctx := testCtx(t)
	dir := t.TempDir()
	attempt := func(token string) (int, string, time.Duration) {
		path := filepath.Join(dir, "try.key")
		_, err := client.Enrol(ctx, token, path)
		// A 503 leaves the key file: the relay may have bound the key.
		os.Remove(path)
		if err == nil {
			return 200, "", 0
		}
		var se *client.StatusError
		if !errors.As(err, &se) {
			t.Fatalf("Enrol: %v", err)
		}
		return se.Status, se.Code, se.RetryAfter
	}
	never, _ := keys.NewSecret()
	bad := keys.Token{Addr: k.addr, Pin: k.relay.Pin, Secret: never}.String()
	good := k.token("edge-07", time.Hour)
	for i := range 3 {
		if status, code, _ := attempt(bad); status != 403 {
			t.Fatalf("attempt %d: %d %s", i, status, code)
		}
	}
	// The clock stands 20 seconds into its minute.
	for _, token := range []string{bad, good} {
		if status, code, retry := attempt(token); status != 429 || code != wire.CodeRateLimited || retry != 40*time.Second {
			t.Fatalf("over the limit: %d %s, retry after %v", status, code, retry)
		}
	}
	k.clock.Advance(39)
	if status, _, _ := attempt(good); status != 429 {
		t.Fatalf("a second before the minute ends: %d", status)
	}
	k.clock.Advance(1)
	if status, code, _ := attempt(good); status != 200 {
		t.Fatalf("the good token in the next minute: %d %s", status, code)
	}

	// The bound on all attempts, whatever their address.
	all := startKeyed(t, `{}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 2, 100
	})
	bad = keys.Token{Addr: all.addr, Pin: all.relay.Pin, Secret: never}.String()
	for i, want := range []int{403, 403, 503, 503} {
		status, code, retry := attempt(bad)
		if status != want || (want == 503 && (code != wire.CodeBusy || retry != 40*time.Second)) {
			t.Fatalf("attempt %d: %d %s, retry after %v", i, status, code, retry)
		}
	}

	// The counting itself: addresses are counted apart, a refused attempt
	// counts against nothing, and the table cannot outgrow the bound on all.
	var a attempts
	now := time.Unix(1_700_000_000, 0)
	addr := func(i int) netip.Addr { return netip.AddrFrom4([4]byte{10, 0, byte(i >> 8), byte(i)}) }
	for i := range 50 {
		if ref := a.take(addr(i), now, 2, 50); ref != nil {
			t.Fatalf("address %d: %v", i, ref)
		}
	}
	if ref := a.take(addr(999), now, 2, 50); ref == nil || ref.status != 503 || len(a.byAddr) != 50 {
		t.Fatalf("the 51st attempt: %v, %d addresses", ref, len(a.byAddr))
	}
	var b attempts
	for i, want := range []int{0, 0, 429, 429} {
		ref := b.take(addr(1), now, 2, 50)
		if (ref == nil) != (want == 0) || (ref != nil && ref.status != want) {
			t.Fatalf("attempt %d from one address: %v", i, ref)
		}
	}
	if b.total != 2 || b.take(addr(2), now, 2, 50) != nil {
		t.Fatal("a refused attempt was counted, or another address was held back")
	}
	if b.take(addr(1), now.Add(time.Minute), 2, 50) != nil {
		t.Fatal("the next minute did not start afresh")
	}
}

// A key that a rotation has retired is still bound during its grace, and still
// may not start a rotation of its own: it is refused as an enrolment is, with
// nothing issued, so that retiring it ends what it can do (decision 68).
func TestAKeyInItsGraceCannotStartARotation(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy) // grace: one hour
	path, _ := k.client("edge-07")
	oldCert := certOf(t, path)
	if err := client.Rotate(testCtx(t), path); err != nil {
		t.Fatal(err)
	}
	k.clock.Advance(1800)
	old := k.http(oldCert, false)
	if status, _, _ := k.call(old, "GET", base+"/head", nil); status != 200 {
		t.Fatalf("the retiring key inside its grace: %d", status)
	}
	status, _, answer := k.call(old, "POST", "/v1/keys/rotate", nil)
	if e, _ := wire.DecodeError(answer); status != 403 || e.Code != wire.CodeEnrolRefused {
		t.Fatalf("a retiring key starting a rotation: %d %s", status, answer)
	}
	if _, tokens, _ := k.operator().List(); len(tokens) != 0 {
		t.Fatalf("the refused rotation left %d tokens", len(tokens))
	}
	// The key that replaced it can.
	if status, _, _ := k.call(k.http(certOf(t, path), false), "POST", "/v1/keys/rotate", nil); status != 200 {
		t.Fatalf("the successor starting a rotation: %d", status)
	}
}

// A7 second reader, Y-128 (protocol.md, enrolment and rotation): the refusal to
// start a rotation is 403 enrol_refused and issues nothing, and it does not say
// why. Two keys of two principals, each retiring, are refused with the same
// bytes, and the message is the bare "rotation refused": no word of retiring,
// of the key, or of the grace. The document promises the code, not the message,
// so the exact message is pinned as it is now, to fail a reason being added to
// it; the status and the code are the document's.
func TestTheRefusalToStartARotationDoesNotSayWhy(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`,"edge-08":`+everything+`}`, roomy)
	// retiring returns a key of the principal that a rotation has retired and
	// that is still in its grace.
	retiring := func(principal string) *http.Client {
		t.Helper()
		path, _ := k.client(principal)
		old := certOf(t, path)
		if err := client.Rotate(testCtx(t), path); err != nil {
			t.Fatal(err)
		}
		return k.http(old, false)
	}
	rotate := func(c *http.Client) (string, string) {
		t.Helper()
		status, h, body := k.call(c, "POST", "/v1/keys/rotate", nil)
		h.Del("Date")
		e, err := wire.DecodeError(body)
		if err != nil || status != 403 || e.Code != wire.CodeEnrolRefused {
			t.Fatalf("a retiring key starting a rotation: %d %s", status, body)
		}
		return fmt.Sprint(status, " ", h, " ", string(body)), e.Message
	}
	first, message := rotate(retiring("edge-07"))
	second, _ := rotate(retiring("edge-08"))
	if first != second {
		t.Errorf("two retiring keys are refused differently:\n  %s\n  %s", first, second)
	}
	if message != "rotation refused" {
		t.Errorf("the refusal's message is %q, want %q: it must not say why", message, "rotation refused")
	}
	if _, tokens, _ := k.operator().List(); len(tokens) != 0 {
		t.Errorf("the refusals left %d tokens", len(tokens))
	}
}

// docs/protocol.md must say what the strangers' tests show: that a caller with
// no principal has no per-principal limit at /v1/enrol, and is bound by the
// enrolment limits and the relay's own.
func TestProtocolSaysStrangersHaveNoPerPrincipalLimitAtEnrol(t *testing.T) {
	b, err := os.ReadFile("../docs/protocol.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	_, rest, ok := strings.Cut(doc, "\n### `POST /v1/enrol`\n")
	if !ok {
		t.Fatal("docs/protocol.md has no section for POST /v1/enrol")
	}
	enrol, _, _ := strings.Cut(rest, "\n### ")
	if !regexp.MustCompile("(?s)Places in flight.{0,200}no per-principal limit.{0,100}`limits.per_principal` does not apply").MatchString(enrol) {
		t.Error("the POST /v1/enrol section does not say that limits.per_principal does not apply to a caller with no principal")
	}
	if !strings.Contains(enrol, "never with 429 `principal_busy`") {
		t.Error("the POST /v1/enrol section does not say that a caller with no principal is never refused with 429 principal_busy")
	}
	if strings.Contains(enrol, "share the") {
		t.Error("the POST /v1/enrol section says callers with no principal share places")
	}
	_, rest, ok = strings.Cut(doc, "### The order of checks\n")
	if !ok {
		t.Fatal("docs/protocol.md has no section on the order of checks")
	}
	order, _, _ := strings.Cut(rest, "\n## ")
	if strings.Contains(order, "one of its own slots") || strings.Contains(order, "slots that all such callers share") {
		t.Error("the order of checks says callers with no principal share slots")
	}
	if !regexp.MustCompile(`(?is)\n4\..{0,500}(no principal).{0,100}no per-principal limit.{0,200}rate limits.{0,100}relay's own limit`).MatchString(order) {
		t.Error("item 4 of the order of checks does not say that a caller with no principal has no per-principal limit and is bound by the enrolment rate limits and the relay's own")
	}
}

// source is what the per-address bounds count: an IPv4 address as it is, an
// IPv6 address by its /64, and an address that cannot be read as one zero
// Addr. Neighbouring /64s inside one /56 are different hosts.
func TestSourceGroupsAnIPv6AddressByItsSlash64(t *testing.T) {
	same := [][2]string{
		{"[2001:db8:0:1::1]:1", "[2001:db8:0:1:ffff:ffff:ffff:ffff]:2"}, // one /64, whatever the port
		{"[::ffff:10.0.0.1]:1", "10.0.0.1:2"},                           // IPv4 written as IPv6
		{"nonsense", "also nonsense"},                                   // unreadable: one count
	}
	for _, c := range same {
		if a, b := source(c[0]), source(c[1]); a != b {
			t.Errorf("source(%q) = %v, source(%q) = %v, want the same", c[0], a, c[1], b)
		}
	}
	different := [][2]string{
		{"[2001:db8:0:1::1]:1", "[2001:db8:0:2::1]:1"}, // neighbouring /64s of one /56
		{"[2001:db8:0:1::1]:1", "[2001:db8:0:101::1]:1"},
		{"10.0.0.1:1", "10.0.0.2:1"},
		{"nonsense", "10.0.0.1:1"},
	}
	for _, c := range different {
		if a, b := source(c[0]), source(c[1]); a == b {
			t.Errorf("source(%q) and source(%q) are both %v, want different", c[0], c[1], a)
		}
	}
	if got, want := source("[2001:db8:0:1:ffff::2]:1"), netip.MustParseAddr("2001:db8:0:1::"); got != want {
		t.Errorf("source of an address in 2001:db8:0:1::/64 = %v, want %v", got, want)
	}
}

// A request that did not arrive over TLS 1.3 from a peer with a usable key
// is refused 401 before enrolment is considered, so it spends none of the
// per-address or the overall budget: more of them than either bound allows
// still get 401, and a real enrolment from the same address then succeeds.
func TestAPlaintextRequestToEnrolSpendsNoBudget(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) {
		c.Limits.EnrolAttempts, c.Limits.EnrolAttemptsPerAddress = 3, 2
	})
	plain := httptest.NewServer(k.s.Handler())
	defer plain.Close()
	for i := range 8 {
		resp, err := plain.Client().Post(plain.URL+"/v1/enrol", "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatalf("plaintext enrol %d: %d, want 401", i, resp.StatusCode)
		}
	}
	if _, err := client.Enrol(testCtx(t), k.token("edge-07", time.Hour), filepath.Join(t.TempDir(), "k.key")); err != nil {
		t.Fatalf("an enrolment after the plaintext requests: %v", err)
	}
}
