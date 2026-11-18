package wire

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A code is a short token. The fuzz test found a body of 738 bytes whose code was
// 650 bytes of '&': it decoded, and its re-encoding, with every '&' escaped to six
// bytes, was over MaxErrorBody and did not decode. The code is bounded, as the message is.
func TestACodeLongerThanTheBoundIsNotACode(t *testing.T) {
	long := strings.Repeat("&", maxErrorCode+1)
	if _, err := DecodeError([]byte(`{"version":1,"code":"` + long + `"}`)); !errors.Is(err, ErrMalformed) {
		t.Errorf("a code of %d bytes: %v, want ErrMalformed", len(long), err)
	}
	ok := strings.Repeat("&", maxErrorCode)
	if e, err := DecodeError([]byte(`{"version":1,"code":"` + ok + `"}`)); err != nil || e.Code != ok {
		t.Errorf("a code of %d bytes: %+v, %v", len(ok), e, err)
	}
	// Whatever is encoded decodes: the worst code and message together fit MaxErrorBody.
	body := EncodeError(ErrorBody{Code: long, Message: strings.Repeat("&", 2*maxErrorMessage)})
	if len(body) > MaxErrorBody {
		t.Fatalf("an encoded body of %d bytes is over MaxErrorBody", len(body))
	}
	if _, err := DecodeError(body); err != nil {
		t.Errorf("the encoding of the largest body does not decode: %v", err)
	}
}

// (decision 4) The spelling of every error code is frozen. A deployed client
// matches lease_lost and lease_held by string, and every other code is what an
// operator greps for and a partner's tooling keys on. The spellings and statuses
// below are typed by hand from the status table in docs/protocol.md, not taken
// from the constants, so a renamed constant fails here instead of moving the
// server and its tests together. The table is also read back from the document,
// so the document and the code cannot part.
func TestErrorCodeSpellingsAreFrozen(t *testing.T) {
	frozen := []struct {
		got    string
		want   string
		status string
	}{
		{CodeMalformed, "malformed", "400"},
		{CodeUnauthenticated, "unauthenticated", "401"},
		{CodeForbidden, "forbidden", "403"},
		{CodeEnrolRefused, "enrol_refused", "403"},
		{CodeUnknownTopic, "unknown_topic", "404"},
		{CodeUnknownConsumer, "unknown_consumer", "404"},
		{CodeUnknownRoute, "unknown_route", "404"},
		{CodeMethodNotAllowed, "method_not_allowed", "405"},
		{CodeLeaseHeld, "lease_held", "409"},
		{CodeLeaseLost, "lease_lost", "409"},
		{CodeConsumerAhead, "consumer_ahead", "409"},
		{CodeNotRewound, "not_rewound", "409"},
		{CodeRequestTimeout, "request_timeout", "408"},
		{CodeTooLarge, "too_large", "413"},
		{CodeGap, "gap", "416"},
		{CodePrincipalBusy, "principal_busy", "429"},
		{CodeRateLimited, "rate_limited", "429"},
		{CodeStorage, "storage", "500"},
		{CodeBusy, "busy", "503"},
		{CodeStreamsFull, "streams_full", "503"},
		{CodeConsumersFull, "consumers_full", "503"},
		{CodeReopening, "reopening", "503"},
	}
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "protocol.md"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(string(doc), "\n")
	seen := map[string]bool{}
	for _, c := range frozen {
		if c.got != c.want {
			t.Errorf("the code spelled %q on the wire is %q in the table of docs/protocol.md", c.got, c.want)
		}
		if seen[c.want] {
			t.Errorf("%q is listed twice", c.want)
		}
		seen[c.want] = true
		found := false
		for _, row := range rows {
			if strings.HasPrefix(row, "| "+c.status+" | ") && strings.Contains(row, "`"+c.want+"`") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("docs/protocol.md has no status-table row for %s %q", c.status, c.want)
		}
	}
}
