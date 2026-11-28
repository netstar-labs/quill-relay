package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// What a relay says, and a command prints, is the relay's choice: a topic name,
// a consumer name, the principal enrol reports, the code and message of a
// refusal. A relay that is not the operator's friend, or a token that names one,
// must not be able to send the operator's terminal an escape sequence through
// any of them. (A record's principal is checked when it is decoded, and its
// payload is quoted; this is the rest.)

// hostile is ESC ] 0 ; PWNED BEL (set the window title), ESC [ 2 J (clear the
// screen), U+009B 3 1 m (a C1 control sequence introducer) and U+202E (right-to-left
// override); hostileShown is what the commands write instead.
const (
	hostile      = "\x1b]0;PWNED\a\x1b[2J\u009b31m\u202e"
	hostileShown = `\x1b]0;PWNED\a\x1b[2J\u009b31m\u202e`
)

func noRawControl(t *testing.T, what, got string) {
	t.Helper()
	for _, bad := range []string{"\x1b", "\a", "\u009b", "\u202e"} {
		if strings.Contains(got, bad) {
			t.Errorf("%s holds %q raw: %q", what, bad, got)
		}
	}
}

func TestWhatARelaySaysIsEscapedBeforeItReachesTheTerminal(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(status int, body []byte) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			w.Write(body)
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/topics":
			b, _ := json.Marshal(wire.TopicsResponse{Topics: []string{"ok", hostile + "evil"}})
			reply(http.StatusOK, b)
		case "GET /v1/topics/events/consumers":
			b, _ := json.Marshal(wire.ConsumersResponse{Consumers: []wire.ConsumerInfo{{Name: hostile + "evil", Offset: 1, Lag: 2}}})
			reply(http.StatusOK, b)
		case "GET /v1/topics/events/stat":
			reply(http.StatusForbidden, wire.EncodeError(wire.ErrorBody{Code: "denied" + hostile, Message: "denied " + hostile}))
		case "POST /v1/enrol":
			b, _ := json.Marshal(wire.EnrolResponse{Principal: hostile + "root"})
			reply(http.StatusOK, b)
		default:
			reply(http.StatusNotFound, wire.EncodeError(wire.ErrorBody{Code: "not_found", Message: "no such route"}))
		}
	}))
	ts.TLS = relay.TLS()
	ts.StartTLS()
	t.Cleanup(ts.Close)
	identity, _ := relay.Client(dir, ts.URL)

	exit, stdout, stderr := cmd(t, "", "topics", "-identity", identity)
	noRawControl(t, "topics", stdout+stderr)
	if want := "ok\n" + hostileShown + "evil"; exit != exitOK || stdout != want {
		t.Errorf("topics: exit %d, stdout %q, want %q", exit, stdout, want)
	}

	exit, stdout, stderr = cmd(t, "", "consumers", "-identity", identity, "-topic", "events")
	noRawControl(t, "consumers", stdout+stderr)
	if want := hostileShown + "evil offset 1 lag 2"; exit != exitOK || stdout != want {
		t.Errorf("consumers: exit %d, stdout %q, want %q", exit, stdout, want)
	}

	exit, stdout, stderr = cmd(t, "", "stat", "-identity", identity, "-topic", "events")
	noRawControl(t, "stat", stdout+stderr)
	want := "quill-relay stat: relay: 403 denied" + hostileShown + ": denied " + hostileShown + "\n"
	if exit != exitError || stdout != "" || stderr != want {
		t.Errorf("stat: exit %d, stdout %q, stderr %q, want %q", exit, stdout, stderr, want)
	}

	secret, err := keys.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	token := keys.Token{Addr: strings.TrimPrefix(ts.URL, "https://"), Pin: relay.Pin, Secret: secret}.String()
	out := filepath.Join(dir, "enrolled.key")
	exit, stdout, stderr = cmd(t, "", "enrol", "-out", out, token)
	noRawControl(t, "enrol", stdout+stderr)
	if want := "enrolled as " + hostileShown + "root; the key file is " + out; exit != exitOK || stdout != want {
		t.Errorf("enrol: exit %d, stdout %q, stderr %q, want %q", exit, stdout, stderr, want)
	}
}

func TestPrintableChangesNothingAPrinterWouldShow(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"empty", "", ""},
		{"a plain name", "events-2_x", "events-2_x"},
		{"a sentence", "denied: no grant for topic events", "denied: no grant for topic events"},
		{"accented text", "caf\u00e9 \u00fcber", "caf\u00e9 \u00fcber"},
		{"CJK text", "\u65e5\u672c\u8a9e", "\u65e5\u672c\u8a9e"},
		{"a replacement character that was sent as one", "a\ufffdb", "a\ufffdb"},
		{"a no-break space", "a\u00a0b", "a\u00a0b"},
		{"ESC", "a\x1b[2Jb", `a\x1b[2Jb`},
		{"newline", "a\nb", `a\nb`},
		{"tab", "a\tb", `a\tb`},
		{"DEL", "a\x7fb", `a\x7fb`},
		{"a byte that is not UTF-8", "a\xffb", `a\xffb`},
		{"an overlong start byte", "a\xc0b", `a\xc0b`},
		{"a truncated sequence", "a\xe6\x97", `a\xe6\x97`},
		{"a C1 control", "a\u0085b", `a\u0085b`},
		{"a line separator", "a\u2028b", `a\u2028b`},
		{"a right-to-left override", "a\u202eb", `a\u202eb`},
		{"a zero-width space", "a\u200bb", `a\u200bb`},
		{"a literal backslash", `a\x1bb`, `a\x1bb`},
		{"an emoji variation selector", "a\ufe0fb", `a\ufe0fb`},
		{"a braille blank", "a\u2800b", `a\u2800b`},
		{"a Hangul filler", "a\u3164b", `a\u3164b`},
		{"a combining grapheme joiner", "a\u034fb", `a\u034fb`},
		{"a variation selector of the supplement", "a\U000e0100b", `a\U000e0100b`},
		{"an emoji with no variation selector", "a\U0001f600b", "a\U0001f600b"},
	} {
		if got := printable(tc.in); got != tc.want {
			t.Errorf("%s: printable(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
	if got, want := printableLines("one\ntwo\x1b\n\nthree"), "one\ntwo\\x1b\n\nthree"; got != want {
		t.Errorf("printableLines = %q, want %q", got, want)
	}
	if got, want := printableLines("one\u3164\ntwo"), "one\\u3164\ntwo"; got != want {
		t.Errorf("printableLines(a filler) = %q, want %q", got, want)
	}
	if got := printableLines("a\tb"); got != `a\tb` {
		t.Errorf("printableLines(tab) = %q", got)
	}
}
