package server

import (
	"context"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keystest"
)

// A key whose grace has ended is a former client's: its refusal is logged under
// that principal's own budget, as key_expired, with the key's pin, so that a
// stranger who asked first in the minute cannot hide it. The answer on the wire
// is the stranger's, byte for byte: the log is the only place the two differ.
func TestAnEndedKeyIsLoggedUnderItsPrincipalsOwnBudget(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, nil)
	retiredPath, retiredID := k.client("edge-07")
	retired := certOf(t, retiredPath)
	retiredPin := retiredID.String()
	if err := client.Rotate(context.Background(), retiredPath); err != nil {
		t.Fatal(err)
	}
	k.clock.Advance(3600) // the test's grace is an hour
	k.log.Reset()

	stranger, strangerID := keystest.NewCert()
	answer := func(c *http.Client) (int, http.Header, string) {
		status, h, body := k.call(c, "GET", base+"/head", nil)
		h.Del("Date")
		return status, h, string(body)
	}
	// The stranger is first in the minute, and takes the strangers' line.
	sStatus, sHead, sBody := answer(k.http(stranger, false))
	eStatus, eHead, eBody := answer(k.http(retired, false))

	// No oracle: the two answers are the one the table says, exactly.
	const wantBody = `{"version":1,"code":"unauthenticated","message":"no accepted credential"}`
	if sStatus != 401 || eStatus != 401 || sBody != wantBody || eBody != wantBody {
		t.Fatalf("answers: unknown %d %q, ended %d %q; want 401 %q", sStatus, sBody, eStatus, eBody, wantBody)
	}
	wantHead := http.Header{"Content-Length": {strconv.Itoa(len(wantBody))}, "Content-Type": {"application/json"}}
	if !reflect.DeepEqual(sHead, wantHead) || !reflect.DeepEqual(eHead, wantHead) {
		t.Fatalf("headers: unknown %v, ended %v; want %v", sHead, eHead, wantHead)
	}

	var strangerLine, endedLine string
	for _, l := range strings.Split(k.log.String(), "\n") {
		switch {
		case strings.Contains(l, "kind=key_expired"):
			endedLine = l
		case strings.Contains(l, "kind=unauthenticated"):
			strangerLine = l
		}
	}
	if !strings.Contains(strangerLine, `principal=""`) || !strings.Contains(strangerLine, strangerID.String()) {
		t.Errorf("the stranger's line:\n%s", k.log.String())
	}
	if !strings.Contains(endedLine, "principal=edge-07") || !strings.Contains(endedLine, retiredPin) || !strings.Contains(endedLine, "status=401") {
		t.Errorf("no key_expired line for the ended key %s in:\n%s", retiredPin, k.log.String())
	}
	if strings.Contains(strangerLine, retiredPin) {
		t.Errorf("the strangers' line names the ended key:\n%s", strangerLine)
	}

	// Its budget is its own and bounded: a second request of the minute is only counted.
	k.log.Reset()
	answer(k.http(retired, false))
	if strings.Contains(k.log.String(), "kind=key_expired") {
		t.Errorf("a second refusal in the minute was logged:\n%s", k.log.String())
	}
	k.clock.Advance(60)
	answer(k.http(retired, false))
	if !strings.Contains(k.log.String(), "kind=key_expired held_back=1") {
		t.Errorf("after a minute:\n%s", k.log.String())
	}
	// Both are counted as the one refusal code they answer with.
	if n := k.s.Stat().Refusals["unauthenticated"]; n != 5 {
		t.Errorf("%d refusals counted as unauthenticated, want 5 (rotate's own check, stranger, 3 of the ended key)", n)
	}
	if n := k.s.Stat().Refusals["key_expired"]; n != 0 {
		t.Errorf("key_expired counted as a code: %d", n)
	}
}
