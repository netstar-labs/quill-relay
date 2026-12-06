package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// cmd runs the command and returns its exit status and what it printed.
func cmd(t *testing.T, stdin string, args ...string) (exit int, stdout, stderr string) {
	t.Helper()
	var out, errs bytes.Buffer
	exit = run(context.Background(), args, strings.NewReader(stdin), &out, &errs)
	return exit, strings.TrimSpace(out.String()), errs.String()
}

// ok runs the command, requires it to succeed, and returns its output.
func ok(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	exit, stdout, stderr := cmd(t, stdin, args...)
	if exit != exitOK {
		t.Fatalf("quill-relay %s: exit %d: %s", strings.Join(args, " "), exit, stderr)
	}
	return stdout
}

// serveRelay runs a relay with the key at keyFile, as the daemon will.
func serveRelay(t *testing.T, root, keyFile, rules string) (addr string) {
	t.Helper()
	return serveRelayWith(t, root, keyFile, rules, quill.Config{Retention: -1})
}

// serveRelayWith is serveRelay with the events topic's log configured as log.
func serveRelayWith(t *testing.T, root, keyFile, rules string, log quill.Config) (addr string) {
	t.Helper()
	return serveRelayOpts(t, root, keyFile, rules, relayOpts{log: log})
}

// relayOpts is what serveRelayOpts sets beyond serveRelayWith: the relay's limits, and a
// wrapper of its authorizer, with which a test holds or refuses a request at the relay.
type relayOpts struct {
	log    quill.Config
	limits server.Limits
	wrap   func(server.Authorizer) server.Authorizer
}

// serveRelayOpts is serveRelayWith with the options o.
func serveRelayOpts(t *testing.T, root, keyFile, rules string, o relayOpts) (addr string) {
	t.Helper()
	access := filepath.Join(t.TempDir(), "access.json")
	keystest.WriteAccess(access, rules)
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: keyFile})
	if err != nil {
		t.Fatal(err)
	}
	var authz server.Authorizer
	authz, err = server.LoadRules(access)
	if err != nil {
		t.Fatal(err)
	}
	if o.wrap != nil {
		authz = o.wrap(authz)
	}
	s, err := server.New(server.Config{
		Root: root, Topics: []server.Topic{{Name: "events", Log: o.log}},
		Authenticator: auth, Authorizer: authz, Limits: o.limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go s.Serve(ln)
	t.Cleanup(func() { s.Close(); auth.Close() })
	return ln.Addr().String()
}

// topics dials with a key file and asks the relay what the key may use.
func topicsOf(t *testing.T, identity string) ([]string, error) {
	t.Helper()
	c, err := client.Dial(client.Options{Identity: identity})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.Topics()
}

// The whole life of a key through the command: the relay's key, a client
// enrolled by token, one enrolled by hand, a rotation and a revocation.
func TestTheLifeOfAKey(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	relayKey := filepath.Join(dir, "relay.key")
	pin := ok(t, "", "keygen", "-out", relayKey)
	if _, err := keys.ParseID(pin); err != nil {
		t.Fatalf("keygen printed %q", pin)
	}
	// A key is never overwritten.
	if exit, _, stderr := cmd(t, "", "keygen", "-out", relayKey); exit != exitError || !strings.Contains(stderr, "exists") {
		t.Fatalf("keygen over a key: exit %d, %s", exit, stderr)
	}
	addr := serveRelay(t, root, relayKey, `{"edge-07":{"append":["events"]},"edge-08":{"read":["events"]}}`)

	// By token, given as an argument and on standard input.
	token := ok(t, "", "enrol", "issue", "-root", root, "-key", relayKey, "-addr", addr, "-principal", "edge-07", "-by", "tester")
	edge := filepath.Join(dir, "edge.key")
	if out := ok(t, "", "enrol", "-out", edge, token); !strings.Contains(out, "enrolled as edge-07") {
		t.Fatalf("enrol said %q", out)
	}
	token = ok(t, "", "enrol", "issue", "-root", root, "-key", relayKey, "-addr", addr, "-principal", "edge-07", "-ttl", "5m")
	second := filepath.Join(dir, "second.key")
	ok(t, token+"\n", "enrol", "-out", second, "-")
	if got, err := topicsOf(t, edge); err != nil || len(got) != 1 {
		t.Fatalf("the enrolled key: %v, %v", got, err)
	}
	// A spent token is refused, and leaves no key file.
	third := filepath.Join(dir, "third.key")
	if exit, _, stderr := cmd(t, "", "enrol", "-out", third, token); exit != exitError || !strings.Contains(stderr, "enrol_refused") {
		t.Fatalf("a spent token: exit %d, %s", exit, stderr)
	}
	if _, err := os.Stat(third); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused enrolment left a key file")
	}

	// By hand: the client makes its key knowing the relay's, the operator binds it.
	manual := filepath.Join(dir, "manual.key")
	public := ok(t, "", "keygen", "-out", manual, "-relay", "https://"+addr, "-pin", pin)
	if _, err := topicsOf(t, manual); err == nil {
		t.Fatal("a key nobody bound was accepted")
	}
	if out := ok(t, "", "enrol", "bind", "-root", root, "-principal", "edge-08", public); !strings.Contains(out, "is now edge-08") {
		t.Fatalf("bind said %q", out)
	}
	if got, err := topicsOf(t, manual); err != nil || len(got) != 1 {
		t.Fatalf("the key bound by hand: %v, %v", got, err)
	}

	// The list names every key and who bound it.
	ok(t, "", "enrol", "issue", "-root", root, "-key", relayKey, "-addr", addr, "-principal", "edge-09", "-by", "tester")
	listing := ok(t, "", "enrol", "list", "-root", root)
	edgeFile, _ := keys.Load(edge)
	for _, want := range []string{"key " + keys.IDOf(edgeFile.Key).String() + " edge-07", `by "tester"`, "key " + public + " edge-08", "token for edge-09"} {
		if !strings.Contains(listing, want) {
			t.Errorf("the list lacks %q:\n%s", want, listing)
		}
	}
	if strings.Count(listing, "\n")+1 != 4 || strings.Contains(listing, token) {
		t.Errorf("the list:\n%s", listing)
	}

	// Rotation.
	if out := ok(t, "", "rotate", "-identity", edge); !strings.Contains(out, "the key is now ") {
		t.Fatalf("rotate said %q", out)
	}
	rotated, _ := keys.Load(edge)
	if rotated.Key.Equal(edgeFile.Key) {
		t.Fatal("rotate left the key as it was")
	}
	if _, err := topicsOf(t, edge); err != nil {
		t.Fatalf("the rotated key: %v", err)
	}
	if listing := ok(t, "", "enrol", "list", "-root", root); !strings.Contains(listing, "retired, expires") {
		t.Errorf("the list does not show the retired key:\n%s", listing)
	}

	// Revocation: by key, then by principal. It needs no reload.
	if out, want := ok(t, "", "enrol", "revoke", "-root", root, public), "revoked 1 keys and tokens of "+public+"; a request that starts from now on is refused, but one already admitted is not cut: an upload for up to read_timeout (2 minutes by default), a long poll for up to wait (30 seconds by default)"; out != want {
		t.Fatalf("revoke said %q, want %q", out, want)
	}
	if _, err := topicsOf(t, manual); err == nil {
		t.Fatal("a revoked key was accepted")
	}
	// Three: the enrolled key, the key it was rotated to, and the second enrolled one.
	if out, want := ok(t, "", "enrol", "revoke", "-root", root, "edge-07"), "revoked 3 keys and tokens of edge-07; a request that starts from now on is refused, but one already admitted is not cut: an upload for up to read_timeout (2 minutes by default), a long poll for up to wait (30 seconds by default)"; out != want {
		t.Fatalf("revoke said %q, want %q", out, want)
	}
	for _, identity := range []string{edge, second} {
		if _, err := topicsOf(t, identity); err == nil {
			t.Fatalf("%s: a key of a revoked principal was accepted", identity)
		}
	}
	// Revoking nothing is an error: the operator believes something was revoked.
	if exit, _, stderr := cmd(t, "", "enrol", "revoke", "-root", root, "edge-07"); exit != exitError || !strings.Contains(stderr, "nothing is bound") {
		t.Fatalf("revoking nothing: exit %d, %s", exit, stderr)
	}
}

// A -root that exists but is not a relay's, a mistyped one, is refused by every verb that
// opens the bindings, and none of them makes a .relay there: a token issued or a key bound
// in a phantom set of bindings is one the real relay can never honour.
func TestAnExistingDirectoryThatIsNotARelaysRootIsRefused(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	_, id := relay.Client(dir, "https://127.0.0.1:1")
	wrong := filepath.Join(dir, "elsewhere")
	if err := os.Mkdir(wrong, 0o700); err != nil {
		t.Fatal(err)
	}
	// Only issue and bind take -init, so only their message offers it: a hint to run a
	// flag the verb then refuses (list and revoke only read or edit a state directory) is
	// worse than none.
	for name, c := range map[string]struct {
		args       []string
		offersInit bool
	}{
		"bind":   {[]string{"enrol", "bind", "-root", wrong, "-principal", "edge", id.String()}, true},
		"issue":  {[]string{"enrol", "issue", "-root", wrong, "-key", relay.KeyFile, "-addr", "127.0.0.1:1", "-principal", "edge"}, true},
		"list":   {[]string{"enrol", "list", "-root", wrong}, false},
		"revoke": {[]string{"enrol", "revoke", "-root", wrong, "edge"}, false},
	} {
		exit, out, stderr := cmd(t, "", c.args...)
		if exit != exitError || out != "" || !strings.Contains(stderr, "not a relay's root: no .relay inside; has the relay started?") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, exit, out, stderr)
		}
		if got := strings.Contains(stderr, "-init"); got != c.offersInit {
			t.Errorf("%s: the message mentions -init is %v, want %v: %q", name, got, c.offersInit, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(wrong, keys.StateDir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused command made %s in a directory that is not a relay's root: %v", keys.StateDir, err)
	}
}

func TestUsageAndErrors(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	// dir is a relay's root for the cases below that reach the bindings.
	if err := os.Mkdir(filepath.Join(dir, keys.StateDir), 0o700); err != nil {
		t.Fatal(err)
	}
	pin := relay.Pin.String()
	clientKey, _ := relay.Client(dir, "https://relay.example:1")
	// A client's key file names a relay and pins its key, and keygen and enrol make both
	// together; either alone still says that the file is not a relay's.
	onlyRelayKey, onlyPinKey := filepath.Join(dir, "only-relay.key"), filepath.Join(dir, "only-pin.key")
	if _, err := keys.Create(onlyRelayKey, "https://relay.example:1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := keys.Create(onlyPinKey, "", []keys.ID{relay.Pin}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "new.key")
	for name, c := range map[string]struct {
		args []string
		exit int
		says string
	}{
		"no verb":                              {nil, exitUsage, "usage:"},
		"an unknown verb":                      {[]string{"enroll"}, exitUsage, "usage:"},
		"help":                                 {[]string{"keygen", "-h"}, exitUsage, "usage:"},
		"keygen with no file":                  {[]string{"keygen"}, exitUsage, "usage:"},
		"keygen with a stray word":             {[]string{"keygen", "-out", out, "now"}, exitUsage, "usage:"},
		"keygen, a relay and no pin":           {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1"}, exitUsage, "usage:"},
		"keygen, a pin and no relay":           {[]string{"keygen", "-out", out, "-pin", pin}, exitUsage, "usage:"},
		"keygen, a bad pin":                    {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1", "-pin", "abcd"}, exitError, "-pin"},
		"keygen, a plaintext relay":            {[]string{"keygen", "-out", out, "-relay", "http://relay.example:1", "-pin", pin}, exitError, "https://host:port"},
		"keygen, a relay, no scheme":           {[]string{"keygen", "-out", out, "-relay", "127.0.0.1:1", "-pin", pin}, exitError, "https://host:port"},
		"keygen, a relay with a path":          {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1/x", "-pin", pin}, exitError, "https://host:port"},
		"enrol with no token":                  {[]string{"enrol", "-out", out}, exitUsage, "usage:"},
		"enrol with no file":                   {[]string{"enrol", "qre1_x"}, exitUsage, "usage:"},
		"enrol with nonsense":                  {[]string{"enrol", "-out", out, "nonsense"}, exitError, "not an enrolment token"},
		"enrol with another version":           {[]string{"enrol", "-out", out, "qre2_x"}, exitError, "version 2, want 1"},
		"enrol with empty input":               {[]string{"enrol", "-out", out, "-"}, exitError, "not an enrolment token"},
		"rotate with no file":                  {[]string{"rotate"}, exitUsage, "usage:"},
		"rotate with a missing file":           {[]string{"rotate", "-identity", filepath.Join(dir, "none.key")}, exitError, "no such file"},
		"issue with no root":                   {[]string{"enrol", "issue", "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge"}, exitUsage, "usage:"},
		"issue with no principal":              {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1"}, exitUsage, "usage:"},
		"issue with a mistyped root":           {[]string{"enrol", "issue", "-root", filepath.Join(dir, "rooot"), "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge"}, exitError, "not a relay's root"},
		"issue with a bad address":             {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example", "-principal", "edge"}, exitError, "host:port"},
		"issue, a bracketed IPv4 address":      {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "[192.0.2.1]:7443", "-principal", "edge"}, exitError, "host:port"},
		"keygen, a bracketed name":             {[]string{"keygen", "-out", out, "-relay", "https://[relay.example]:1", "-pin", pin}, exitError, "https://host:port"},
		"issue with a bad principal":           {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "Edge"}, exitError, "principal"},
		"issue with a missing key":             {[]string{"enrol", "issue", "-root", dir, "-key", filepath.Join(dir, "none.key"), "-addr", "relay.example:1", "-principal", "edge"}, exitError, "no such file"},
		"issue, a client's key":                {[]string{"enrol", "issue", "-root", dir, "-key", clientKey, "-addr", "relay.example:1", "-principal", "edge"}, exitError, "a client's key file"},
		"issue, a key that names only a relay": {[]string{"enrol", "issue", "-root", dir, "-key", onlyRelayKey, "-addr", "relay.example:1", "-principal", "edge"}, exitError, "a client's key file"},
		"issue, a key that pins only a key":    {[]string{"enrol", "issue", "-root", dir, "-key", onlyPinKey, "-addr", "relay.example:1", "-principal", "edge"}, exitError, "a client's key file"},
		"issue with no time":                   {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge", "-ttl", "0"}, exitError, "at least a second"},
		"issue, a name like a key":             {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", strings.Repeat("ab", 32)}, exitError, "64 hex digits"},
		"bind, a name like a key":              {[]string{"enrol", "bind", "-root", dir, "-principal", strings.Repeat("ab", 32), pin}, exitError, "64 hex digits"},
		"bind with no key":                     {[]string{"enrol", "bind", "-root", dir, "-principal", "edge"}, exitUsage, "usage:"},
		"bind with a bad key":                  {[]string{"enrol", "bind", "-root", dir, "-principal", "edge", "abcd"}, exitError, "64 hex digits"},
		"bind with no principal":               {[]string{"enrol", "bind", "-root", dir, pin}, exitUsage, "usage:"},
		"revoke with nothing":                  {[]string{"enrol", "revoke", "-root", dir}, exitUsage, "usage:"},
		"revoke with no root":                  {[]string{"enrol", "revoke", "edge"}, exitUsage, "usage:"},
		"list with a stray word":               {[]string{"enrol", "list", "-root", dir, "all"}, exitUsage, "usage:"},
	} {
		exit, _, stderr := cmd(t, "", c.args...)
		if exit != c.exit || !strings.Contains(stderr, c.says) {
			t.Errorf("%s: exit %d, stderr %q; want exit %d and %q", name, exit, stderr, c.exit, c.says)
		}
	}
	// None of it made a key file, and none of the mistakes made a root.
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Error("a failed command left a key file")
	}
	if _, err := os.Stat(filepath.Join(dir, "rooot")); !errors.Is(err, os.ErrNotExist) {
		t.Error("a mistyped root was created")
	}
	// An empty relay lists nothing.
	if got := ok(t, "", "enrol", "list", "-root", dir); got != "" {
		t.Errorf("an empty list: %q", got)
	}
	if whoami() == "" {
		t.Error("whoami is empty")
	}
}

// The data verbs, against a relay: append, read, tail, stat, streams,
// consumers, commit and reset.
func TestAppendingAndReadingThroughTheCommand(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["tail-*"]},"reset":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	with := func(verb string, rest ...string) []string {
		return append([]string{verb, "-identity", identity, "-topic", "events"}, rest...)
	}
	if got := ok(t, "", "topics", "-identity", identity); got != "events" {
		t.Fatalf("topics: %q", got)
	}
	// Three lines from standard input, one of them not text; two more from a file.
	out := ok(t, "first\nsecond \"quoted\" \x1b[31m\n\xff\xfe\n", with("append")...)
	if !strings.HasPrefix(out, "3 records appended on stream ") {
		t.Fatalf("append said %q", out)
	}
	stream := strings.TrimPrefix(out, "3 records appended on stream ")
	file := filepath.Join(dir, "lines.txt")
	os.WriteFile(file, []byte("fourth\nfifth, with é and 🙂\n"), 0o600)
	ok(t, "", with("append", file)...)
	if got := ok(t, "", with("append")...); got != "" {
		t.Fatalf("append of nothing said %q", got)
	}

	// Text: sequence, time, principal, stream and stream sequence, payload. Nothing
	// in a payload reaches the terminal raw.
	lines := strings.Split(ok(t, "", with("read")...), "\n")
	if len(lines) != 5 {
		t.Fatalf("read printed %d lines: %q", len(lines), lines)
	}
	fields := strings.Split(lines[1], "\t")
	if len(fields) != 5 || fields[0] != "2" || fields[2] != "edge" || fields[3] != stream[:8]+":2" || fields[4] != `"second \"quoted\" \x1b[31m"` {
		t.Fatalf("the second record: %q", fields)
	}
	if _, err := time.Parse(time.RFC3339, fields[1]); err != nil {
		t.Fatalf("its time: %v", err)
	}
	if !strings.HasSuffix(lines[2], "\tb64://4=") {
		t.Fatalf("the record that is not text: %q", lines[2])
	}
	// JSON: one object per line, ASCII only, quill's fields first.
	for i, line := range strings.Split(ok(t, "", with("read", "-json", "-from", "2", "-limit", "4")...), "\n") {
		var rec struct {
			Seq, StreamSeq uint64 `json:"-"`
			Raw            map[string]any
		}
		if err := json.Unmarshal([]byte(line), &rec.Raw); err != nil {
			t.Fatalf("line %d is not JSON: %v: %s", i, err, line)
		}
		for _, c := range []byte(line) {
			if c < 0x20 || c > 0x7e {
				t.Fatalf("line %d has the byte %#x: %q", i, c, line)
			}
		}
		// The first run of append is one stream, the second another, numbered from 1 again.
		wantStreamSeq := []float64{2, 3, 1, 2}[i]
		if !strings.HasPrefix(line, fmt.Sprintf(`{"seq":%d,"at":`, i+2)) || rec.Raw["principal"] != "edge" ||
			(rec.Raw["stream"] == stream) != (i < 2) || rec.Raw["stream_seq"] != wantStreamSeq {
			t.Fatalf("line %d: %s", i, line)
		}
		want := []any{`second "quoted" ` + "\x1b[31m", nil, "fourth", "fifth, with é and 🙂"}[i]
		if rec.Raw["payload"] != want || (want == nil) != (rec.Raw["payload_b64"] == "//4=") || rec.Raw["len"] == nil {
			t.Fatalf("line %d: payload %q, base64 %v", i, rec.Raw["payload"], rec.Raw["payload_b64"])
		}
	}
	if got := ok(t, "", with("read", "-limit", "2")...); strings.Count(got, "\n") != 1 {
		t.Fatalf("read -limit 2 printed:\n%s", got)
	}
	// stat and streams.
	if got := ok(t, "", with("stat")...); !strings.HasPrefix(got, "head 5\nfirst 1\nrecords 5\n") {
		t.Fatalf("stat: %q", got)
	}
	if got := ok(t, "", with("streams")...); strings.Count(got, "\n") != 1 || !strings.Contains(got, stream+" mark 3 at 3") || !strings.Contains(got, " mark 2 at 5") {
		t.Fatalf("streams: %q", got)
	}

	// tail as a consumer: from its offset, committing what it prints, until interrupted.
	tail := func(args ...string) (peek, stop func() string) {
		var buf keystest.Buffer
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan int, 1)
		go func() { done <- run(ctx, args, strings.NewReader(""), &buf, &buf) }()
		return buf.String, func() string {
			cancel()
			if code := <-done; code != exitOK {
				t.Errorf("tail exited %d: %s", code, buf.String())
			}
			return buf.String()
		}
	}
	until := func(what string, cond func() bool) {
		t.Helper()
		keystest.WaitFor(t, what, 10*time.Second, 5*time.Millisecond, cond)
	}
	_, stop := tail(with("tail", "-consumer", "tail-1")...)
	until("the consumer to read what is there", func() bool {
		return strings.Contains(ok(t, "", with("consumers")...), "tail-1 offset 6 lag 0 leased")
	})
	ok(t, "sixth\n", with("append")...)
	until("the consumer to read the new record", func() bool {
		return strings.Contains(ok(t, "", with("consumers")...), "tail-1 offset 7")
	})
	if got := stop(); strings.Count(got, "\n") != 6 || !strings.Contains(got, `"sixth"`) {
		t.Fatalf("tail as a consumer printed:\n%s", got)
	}
	// tail from a sequence, with no consumer: it prints as records arrive and commits nothing.
	peek, stop := tail(with("tail", "-json", "-from", "7")...)
	ok(t, "seventh\n", with("append")...)
	until("the tail to print the new record", func() bool { return strings.Contains(peek(), `"payload":"seventh"`) })
	if got := stop(); strings.Count(got, "\n") != 1 || !strings.HasPrefix(got, `{"seq":7,`) {
		t.Fatalf("tail printed:\n%s", got)
	}
	// With neither, it starts after the head: nothing that is already there.
	peek, stop = tail(with("tail")...)
	time.Sleep(100 * time.Millisecond)
	if got := stop(); got != "" {
		t.Fatalf("a tail from the head printed what was there:\n%s", got)
	}

	// commit: to a sequence, and to a time.
	if got := ok(t, "", with("commit", "-consumer", "tail-1", "-next", "3")...); got != "tail-1: offset 3, was 7" {
		t.Fatalf("commit said %q", got)
	}
	if got := ok(t, "", with("commit", "-consumer", "tail-1", "-time", "2000-01-01T00:00:00Z")...); got != "tail-1: offset 1, was 3" {
		t.Fatalf("commit to a time said %q", got)
	}
	if got := ok(t, "", with("consumers")...); got != "tail-1 offset 1 lag 7" {
		t.Fatalf("consumers: %q", got)
	}
	// reset: the stream's mark comes down, and the next append on it is new.
	if got := ok(t, "", with("reset", "-stream", stream, "-to", "1", "-reason", "test")...); got != "stream "+stream+": mark 1, was 3" {
		t.Fatalf("reset said %q", got)
	}
	if got := ok(t, "", with("streams")...); !strings.Contains(got, stream+" mark 1 at ") || !strings.Contains(got, "resets 1") {
		t.Fatalf("streams after the reset: %q", got)
	}
	// What the relay refuses is an error, with the relay's reason.
	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"a consumer it may not take":  {with("commit", "-consumer", "other", "-next", "1"), "403 forbidden"},
		"a reset that lowers nothing": {with("reset", "-stream", stream, "-to", "5", "-reason", "x"), "409 not_rewound"},
		"a topic that is not there":   {[]string{"stat", "-identity", identity, "-topic", "nosuch"}, "403 forbidden"},
		"a read from beyond the head": {with("read", "-from", "999"), ""},
	} {
		exit, _, stderr := cmd(t, "", c.args...)
		if c.says == "" {
			if exit != exitOK {
				t.Errorf("%s: exit %d, %s", name, exit, stderr)
			}
		} else if exit != exitError || !strings.Contains(stderr, c.says) {
			t.Errorf("%s: exit %d, %s", name, exit, stderr)
		}
	}
	if got := ok(t, "", "version"); got != "dev" {
		t.Errorf("version: %q", got)
	}
}

// An append that fails after it buffered records still delivers them, and says how many
// are stored and on which stream, so that the operator does not retry the whole input and
// store the first part twice.
func TestAnAppendThatFailsPartwayReportsWhatItStored(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	stored := func() []string {
		got := ok(t, "", "read", "-identity", identity, "-topic", "events")
		if got == "" {
			return nil
		}
		return strings.Split(got, "\n")
	}
	// A line over the scanner's limit, after three good ones.
	exit, out, stderr := cmd(t, "one\ntwo\nthree\n"+strings.Repeat("x", 5<<20)+"\nfive\n", "append", "-identity", identity, "-topic", "events")
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	lines := stored()
	if len(lines) != 3 {
		t.Fatalf("%d records stored, want the 3 before the long line: %q", len(lines), lines)
	}
	stream := strings.Fields(lines[0])[3][:8] // the first eight digits, as read prints them
	for _, want := range []string{"line 4", "too long", "3 records", "are stored", "stream " + stream} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %q", want, stderr)
		}
	}
}

// The first SIGINT or SIGTERM ends an append that is waiting for more input: what was read
// is delivered, and the error says how many records are stored and on which stream, with
// a non-zero exit, as it does for any other end before the input's. The input is left open.
func TestTheFirstSignalEndsAnAppendThatIsWaitingForInput(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pw.Close(); pr.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		exit        int
		out, stderr string
	}
	done := make(chan result, 1)
	go func() {
		var out, errs bytes.Buffer
		exit := run(ctx, []string{"append", "-identity", identity, "-topic", "events"}, pr, &out, &errs)
		done <- result{exit, out.String(), errs.String()}
	}()
	if _, err := pw.WriteString("one\ntwo\n"); err != nil {
		t.Fatal(err)
	}
	// The producer sends on its own interval: wait until the relay has both.
	var got string
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(got, "two"); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the two lines never reached the relay: %q", got)
		}
		_, got, _ = cmd(t, "", "read", "-identity", identity, "-topic", "events")
	}
	cancel()
	select {
	case r := <-done:
		if r.exit != exitError || r.out != "" {
			t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.out, r.stderr)
		}
		stream := strings.Fields(strings.Split(got, "\n")[0])[3][:8]
		for _, want := range []string{"interrupted", "2 records", "are stored", "stream " + stream} {
			if !strings.Contains(r.stderr, want) {
				t.Errorf("stderr lacks %q: %q", want, r.stderr)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("append did not end after the first signal, with its input still open")
	}
}

// A record the relay refuses for good, after good ones: the same.
func TestAnAppendThatTheRelayRefusesPartwayReportsWhatItStored(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelayWith(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, quill.Config{Retention: -1, MaxPayloadBytes: 1 << 20})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, "one\ntwo\n"+strings.Repeat("x", 2<<20)+"\nfour\n", "append", "-identity", identity, "-topic", "events")
	got := ok(t, "", "read", "-identity", identity, "-topic", "events")
	t.Logf("exit %d, stdout %q, stderr %q; stored:\n%.300s", exit, out, stderr, got)
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q", exit, out)
	}
	if got == "" {
		t.Fatal("nothing was stored: the case does not test a partial append")
	}
	// Whether the refusal came back before the loop ended is the timing of the sender, so
	// how many lines had been appended varies; the stream and the uncertainty do not.
	stream := strings.Fields(strings.Split(got, "\n")[0])[3][:8]
	for _, want := range []string{"stream " + stream, "records"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %q", want, stderr)
		}
	}
}

// After a refusal for good the command says how many records are stored, from the relay's
// acknowledgements and not from what it handed to the sender, says the rest were refused, and
// does not hedge: a user told "may or may not" reruns the whole input on a new stream and
// stores the first records twice.
func TestAnAppendThatTheRelayRefusesForGoodSaysHowManyAreStored(t *testing.T) {
	stored := func(t *testing.T, identity string) int {
		t.Helper()
		got := ok(t, "", "read", "-identity", identity, "-topic", "events")
		if got == "" {
			return 0
		}
		return len(strings.Split(got, "\n"))
	}
	// parse reads "N of M records are stored on stream S; ..." and returns N and M.
	parse := func(t *testing.T, stderr string) (n, m int) {
		t.Helper()
		msg := strings.TrimPrefix(stderr, "quill-relay append: ")
		if _, err := fmt.Sscanf(msg, "%d of %d records are stored on stream", &n, &m); err != nil {
			t.Fatalf("stderr does not begin with the count of stored records: %v: %q", err, stderr)
		}
		return n, m
	}
	t.Run("a record over the payload limit", func(t *testing.T) {
		dir := t.TempDir()
		root := filepath.Join(dir, "root")
		os.Mkdir(root, 0o700)
		relay := keystest.NewRelay(dir)
		addr := serveRelayWith(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, quill.Config{Retention: -1, MaxPayloadBytes: 1 << 20})
		identity, id := relay.Client(dir, "https://"+addr)
		keystest.Bind(root, id, "edge")
		exit, out, stderr := cmd(t, "ok1\nok2\n"+strings.Repeat("x", 2<<20)+"\nafter\n", "append", "-identity", identity, "-topic", "events")
		if exit != exitError || out != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
		}
		if got := stored(t, identity); got != 2 {
			t.Fatalf("%d records stored, want the 2 before the long line", got)
		}
		n, m := parse(t, stderr)
		if n != 2 || m < 3 || m > 4 {
			t.Errorf("says %d of %d are stored, want 2 of 3 or 4: %q", n, m, stderr)
		}
		for _, want := range []string{"the rest were refused", "413", "too_large"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr lacks %q: %q", want, stderr)
			}
		}
		for _, bad := range []string{"may or may not", "were appended"} {
			if strings.Contains(stderr, bad) {
				t.Errorf("stderr still says %q: %q", bad, stderr)
			}
		}
	})
	t.Run("an identity that may not append", func(t *testing.T) {
		dir := t.TempDir()
		root := filepath.Join(dir, "root")
		os.Mkdir(root, 0o700)
		relay := keystest.NewRelay(dir)
		addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"read":["events"]}}`)
		identity, id := relay.Client(dir, "https://"+addr)
		keystest.Bind(root, id, "edge")
		exit, out, stderr := cmd(t, "ok1\nok2\n", "append", "-identity", identity, "-topic", "events")
		if exit != exitError || out != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
		}
		if got := stored(t, identity); got != 0 {
			t.Fatalf("%d records stored, want none", got)
		}
		n, m := parse(t, stderr)
		if n != 0 || m != 2 {
			t.Errorf("says %d of %d are stored, want 0 of 2: %q", n, m, stderr)
		}
		for _, want := range []string{"the rest were refused", "403", "forbidden"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr lacks %q: %q", want, stderr)
			}
		}
		if strings.Contains(stderr, "may or may not") {
			t.Errorf("stderr still hedges: %q", stderr)
		}
	})
}

// A request that the relay stored and whose answer was lost, followed by a retry that the
// relay refuses for good, leaves the acknowledged count below the stored one. The command
// then says "at least N of M records are stored", not that N are: a user told N reruns the
// records after the first N, and the relay stores the ones of the lost answer twice. A
// proxy in front of the relay swallows what the relay says to the first request until the
// retry arrives, which the authorizer answers 403. The first request waits out the client's
// request timeout (30 s, which the command does not set).
func TestAnAppendWhoseAnswerWasLostAndWhoseRetryWasRefusedSaysAtLeast(t *testing.T) {
	if testing.Short() {
		t.Skip("waits out the client's 30 s request timeout")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	proxy := newCutProxy(t)
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`, relayOpts{
		log: quill.Config{Retention: -1},
		wrap: func(a server.Authorizer) server.Authorizer {
			return &lostAnswer{Authorizer: a, proxy: proxy}
		},
	})
	proxy.setTarget(addr)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	exit, out, stderr := cmd(t, "one\ntwo\n", "append", "-identity", identity, "-relay", "https://"+proxy.ln.Addr().String(), "-topic", "events")
	stored := 0
	if got := ok(t, "", "read", "-identity", identity, "-topic", "events"); got != "" {
		stored = len(strings.Split(got, "\n"))
	}
	t.Logf("exit %d, stdout %q, stderr %q, %d records stored", exit, out, stderr, stored)
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q", exit, out)
	}
	if stored == 0 {
		t.Fatal("nothing was stored: the case does not test a lost answer")
	}
	var n, m int
	if _, err := fmt.Sscanf(strings.TrimPrefix(stderr, "quill-relay append: "), "at least %d of %d records are stored on stream", &n, &m); err != nil {
		t.Fatalf("stderr does not begin with a lower bound of the stored records: %v: %q", err, stderr)
	}
	if m != 2 || n >= stored {
		t.Errorf("says at least %d of %d, with %d stored: the case wants a count below the stored one, of 2 records", n, m, stored)
	}
	for _, want := range []string{"403", "forbidden"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %q", want, stderr)
		}
	}
}

// lostAnswer is an authorizer that lets the first append be stored and has the proxy swallow
// its answer, and refuses every later one for good once the proxy lets answers through again.
type lostAnswer struct {
	server.Authorizer
	proxy   *cutProxy
	appends atomic.Int64
}

func (a *lostAnswer) Authorize(acc server.Access) bool {
	if acc.Op != server.OpAppend {
		return a.Authorizer.Authorize(acc)
	}
	if a.appends.Add(1) == 1 {
		a.proxy.swallow(true)
		return a.Authorizer.Authorize(acc)
	}
	a.proxy.swallow(false)
	return false
}

// cutProxy forwards TCP to target. While swallow(true) is in force, what the target sends
// on a connection that was open when it was set goes nowhere: the client sees a relay that
// took its request and never answered. Connections made later are not affected.
type cutProxy struct {
	ln net.Listener

	mu     sync.Mutex
	target string // set before the first connection
	conns  []*cutConn
}

type cutConn struct {
	client, relay net.Conn
	swallowing    atomic.Bool
}

func newCutProxy(t *testing.T) *cutProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &cutProxy{ln: ln}
	t.Cleanup(func() {
		ln.Close()
		p.mu.Lock()
		defer p.mu.Unlock()
		for _, c := range p.conns {
			c.client.Close()
			c.relay.Close()
		}
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go p.serve(c)
		}
	}()
	return p
}

func (p *cutProxy) setTarget(addr string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.target = addr
}

func (p *cutProxy) serve(client net.Conn) {
	p.mu.Lock()
	target := p.target
	p.mu.Unlock()
	relay, err := net.Dial("tcp", target)
	if err != nil {
		client.Close()
		return
	}
	c := &cutConn{client: client, relay: relay}
	p.mu.Lock()
	p.conns = append(p.conns, c)
	p.mu.Unlock()
	go func() {
		io.Copy(relay, client)
		relay.Close()
	}()
	buf := make([]byte, 32<<10)
	for {
		n, err := relay.Read(buf)
		if n > 0 && !c.swallowing.Load() {
			client.Write(buf[:n])
		}
		if err != nil {
			client.Close()
			return
		}
	}
}

// swallow sets whether the connections open now drop what the relay sends them.
func (p *cutProxy) swallow(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		c.swallowing.Store(on)
	}
}

// A client that cannot save the relay's next key works until the relay moves and is then locked
// out, so the command says so when it happens, on standard error, and says nothing otherwise.
func TestACommandSaysWhenItCannotSaveTheRelaysNextKey(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only directory")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	next := filepath.Join(dir, "next.key")
	if _, err := keys.Create(next, "", nil); err != nil {
		t.Fatal(err)
	}
	access := filepath.Join(dir, "access.json")
	keystest.WriteAccess(access, `{"edge":{"append":["events"]}}`)
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: relay.KeyFile, NextKeyFile: next})
	if err != nil {
		t.Fatal(err)
	}
	authz, err := server.LoadRules(access)
	if err != nil {
		t.Fatal(err)
	}
	s, err := server.New(server.Config{Root: root, Topics: []server.Topic{{Name: "events", Log: quill.Config{Retention: -1}}}, Authenticator: auth, Authorizer: authz})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go s.Serve(ln)
	t.Cleanup(func() { s.Close(); auth.Close() })

	identity := func(sub string, writable bool) string {
		d := filepath.Join(dir, sub)
		os.Mkdir(d, 0o700)
		p, id := relay.Client(d, "https://"+ln.Addr().String())
		keystest.Bind(root, id, "edge")
		if !writable {
			os.Chmod(d, 0o500)
			t.Cleanup(func() { os.Chmod(d, 0o700) })
		}
		return p
	}
	writable, readOnly := identity("rw", true), identity("ro", false)

	exit, _, stderr := cmd(t, "", "topics", "-identity", writable)
	if exit != exitOK || stderr != "" {
		t.Errorf("a key file that can be updated: exit %d, stderr %q", exit, stderr)
	}
	if f, err := keys.Load(writable); err != nil || len(f.Pins) != 2 {
		t.Errorf("the writable key file after the announcement: %v, %v", f.Pins, err)
	}
	exit, _, stderr = cmd(t, "", "topics", "-identity", readOnly)
	if exit != exitOK || !strings.Contains(stderr, "the key file could not be updated") || !strings.Contains(stderr, readOnly) {
		t.Errorf("a key file that cannot be updated: exit %d, stderr %q", exit, stderr)
	}
}

// A key file that is a symlink is rotated where it really is: the link stays, and the file a
// consumer reads by its real path has the new key, not the old one it would lose access with.
func TestRotateThroughASymlinkedKeyFileChangesTheTarget(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"]}}`)
	target, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	old, _ := keys.Load(target)
	ok(t, "", "rotate", "-identity", link)
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("rotate replaced the link: %v, %v", fi, err)
	}
	got, err := keys.Load(target)
	if err != nil || got.Key.Equal(old.Key) {
		t.Errorf("the target still has the old key: %v", err)
	}
	if _, err := topicsOf(t, target); err != nil {
		t.Errorf("the key in the target, read by its real path: %v", err)
	}
	if _, err := os.Stat(target + ".new"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("rotate left %s.new: %v", target, err)
	}
	// A link that leads nowhere is an error, and makes nothing.
	dangling := filepath.Join(dir, "dangling.key")
	os.Symlink(filepath.Join(dir, "nowhere.key"), dangling)
	if exit, _, stderr := cmd(t, "", "rotate", "-identity", dangling); exit != exitError || !strings.Contains(stderr, "no such file") {
		t.Errorf("rotate of a dangling link: exit %d, %s", exit, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "nowhere.key.new")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a dangling link made a key file: %v", err)
	}
}

// A consumer left ahead of its log, as a restore of the topic leaves it, can
// still be set back with commit: the command takes it with Rewind.
func TestCommitSetsBackAConsumerAheadOfItsLog(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["c"]}}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	with := func(verb string, rest ...string) []string {
		return append([]string{verb, "-identity", identity, "-topic", "events"}, rest...)
	}
	ok(t, "one\ntwo\nthree\n", with("append")...)
	if got := ok(t, "", with("commit", "-consumer", "c", "-next", "2")...); got != "c: offset 2, was 1" {
		t.Fatalf("commit said %q", got)
	}
	// The consumer's file now says 900; the log's head is 3.
	file := filepath.Join(root, "events", "consumers", "c")
	stored, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	ahead := bytes.Replace(stored, []byte(" 2 "), []byte(" 900 "), 1)
	if bytes.Equal(ahead, stored) {
		t.Fatalf("the consumer file has no offset 2 to change: %q", stored)
	}
	if err := os.WriteFile(file, ahead, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ok(t, "", with("consumers")...); !strings.HasPrefix(got, "c offset 900 ") {
		t.Fatalf("consumers, with the consumer ahead: %q", got)
	}
	if got := ok(t, "", with("commit", "-consumer", "c", "-next", "3")...); got != "c: offset 3, was 900" {
		t.Fatalf("the commit that sets it back said %q", got)
	}
	if got := ok(t, "", with("consumers")...); got != "c offset 3 lag 1" {
		t.Fatalf("consumers afterwards: %q", got)
	}
}

func TestTheDataVerbsRefuseWrongArguments(t *testing.T) {
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	for name, args := range map[string][]string{
		"topics with no key":          {"topics"},
		"append with no topic":        {"append", "-identity", identity},
		"append with two files":       {"append", "-identity", identity, "-topic", "t", "a", "b"},
		"read with no key":            {"read", "-topic", "t"},
		"read with a negative limit":  {"read", "-identity", identity, "-topic", "t", "-limit", "-1"},
		"tail from and as a consumer": {"tail", "-identity", identity, "-topic", "t", "-consumer", "c", "-from", "5"},
		"stat with a stray word":      {"stat", "-identity", identity, "-topic", "t", "now"},
		"streams with no topic":       {"streams", "-identity", identity},
		"consumers with no topic":     {"consumers", "-identity", identity},
		"commit with no target":       {"commit", "-identity", identity, "-topic", "t", "-consumer", "c"},
		"commit with two targets":     {"commit", "-identity", identity, "-topic", "t", "-consumer", "c", "-next", "1", "-time", "2026-01-01T00:00:00Z"},
		"commit with next 0 and time": {"commit", "-identity", identity, "-topic", "t", "-consumer", "c", "-next", "0", "-time", "2026-01-01T00:00:00Z"},
		"commit with no consumer":     {"commit", "-identity", identity, "-topic", "t", "-next", "1"},
		"reset with no reason":        {"reset", "-identity", identity, "-topic", "t", "-stream", strings.Repeat("ab", 16), "-to", "1"},
		"reset with a short stream":   {"reset", "-identity", identity, "-topic", "t", "-stream", "abcd", "-to", "1", "-reason", "x"},
		"reset with a long stream":    {"reset", "-identity", identity, "-topic", "t", "-stream", strings.Repeat("ab", 40), "-to", "1", "-reason", "x"},
		"reset with a bad stream":     {"reset", "-identity", identity, "-topic", "t", "-stream", strings.Repeat("zz", 16), "-to", "1", "-reason", "x"},
		"reset with no mark":          {"reset", "-identity", identity, "-topic", "t", "-stream", strings.Repeat("ab", 16), "-reason", "x"},
		"version with a word":         {"version", "now"},
	} {
		if exit, _, stderr := cmd(t, "", args...); exit != exitUsage || !strings.HasPrefix(stderr, "usage: quill-relay "+args[0]) {
			t.Errorf("%s: exit %d, %s", name, exit, stderr)
		}
	}
	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"a bad time":         {[]string{"commit", "-identity", identity, "-topic", "t", "-consumer", "c", "-time", "yesterday"}, "-time"},
		"a missing file":     {[]string{"append", "-identity", identity, "-topic", "t", "/nonexistent/lines"}, "no such file"},
		"a missing key file": {[]string{"topics", "-identity", "/nonexistent/key"}, "no such file"},
		"no relay to reach":  {[]string{"topics", "-identity", identity}, "connect"},
	} {
		if exit, _, stderr := cmd(t, "", c.args...); exit != exitError || !strings.Contains(stderr, c.says) {
			t.Errorf("%s: exit %d, %s", name, exit, stderr)
		}
	}
}

// A sequence, a count and a mark are plain decimal numbers: 0x10, 1_0 and 0b1
// are refused, not read as 16, 10 and 1, and a number with leading zeros is the
// decimal one (below), so that "0010" is ten, not eight. The refusal is the
// command's usage error, before it dials anything, and it says which flag and
// which value were refused, on a line before the usage line.
func TestIntegerFlagsAreDecimal(t *testing.T) {
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	stream := strings.Repeat("ab", 16)
	for _, form := range []string{"0x10", "0X10", "1_0", "0b1", "0o7", "1e2", "", " 1", "1 ", "+0x1", "--1", "99999999999999999999"} {
		for name, c := range map[string]struct {
			flag string
			args []string
		}{
			"commit -next": {"next", []string{"commit", "-identity", identity, "-topic", "t", "-consumer", "c", "-next", form}},
			"reset -to":    {"to", []string{"reset", "-identity", identity, "-topic", "t", "-stream", stream, "-reason", "x", "-to", form}},
			"read -from":   {"from", []string{"read", "-identity", identity, "-topic", "t", "-from", form}},
			"read -limit":  {"limit", []string{"read", "-identity", identity, "-topic", "t", "-limit", form}},
			"tail -from":   {"from", []string{"tail", "-identity", identity, "-topic", "t", "-from", form}},
		} {
			// A command that does not refuse goes on to the network, and `tail` to wait
			// there: the context ends it, so that it is a failure and not a hang.
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			var out, errs bytes.Buffer
			exit := run(ctx, c.args, strings.NewReader(""), &out, &errs)
			cancel()
			lines := strings.Split(strings.TrimSuffix(errs.String(), "\n"), "\n")
			verb := c.args[0]
			if exit != exitUsage || len(lines) != 2 ||
				!strings.HasPrefix(lines[0], fmt.Sprintf("quill-relay %s: invalid value %q for flag -%s: ", verb, form, c.flag)) ||
				!strings.HasPrefix(lines[1], "usage: quill-relay "+verb) {
				t.Errorf("%s %q: exit %d, %q", name, form, exit, errs.String())
			}
		}
	}
	// The reason is the one the value earned: too large is not "not plain decimal".
	var errs bytes.Buffer
	run(context.Background(), []string{"read", "-identity", identity, "-topic", "t", "-from", "99999999999999999999"}, strings.NewReader(""), io.Discard, &errs)
	if !strings.Contains(errs.String(), ": out of range\n") {
		t.Errorf("a value too large for the flag: %q", errs.String())
	}
	errs.Reset()
	run(context.Background(), []string{"read", "-identity", identity, "-topic", "t", "-from", "0x10"}, strings.NewReader(""), io.Discard, &errs)
	if !strings.Contains(errs.String(), ": not a plain decimal integer\n") {
		t.Errorf("a value that is not decimal: %q", errs.String())
	}
}

// A flag that the command refuses is named, then the usage line follows; a
// request for help, a missing required flag and a stray word are the usage
// line alone.
func TestFlagErrorsSayWhatWasRefused(t *testing.T) {
	relay := keystest.NewRelay(t.TempDir())
	identity, _ := relay.Client(t.TempDir(), "https://127.0.0.1:1")
	for name, c := range map[string]struct {
		args []string
		says string // the first line, when the flag is named
	}{
		"an unknown flag":      {[]string{"read", "-bogus", "1"}, "quill-relay read: flag provided but not defined: -bogus"},
		"a flag with no value": {[]string{"read", "-from"}, "quill-relay read: flag needs an argument: -from"},
		"append, unknown flag": {[]string{"append", "-bogus"}, "quill-relay append: flag provided but not defined: -bogus"},
		"help":                 {[]string{"read", "-h"}, ""},
		"a required flag":      {[]string{"read", "-identity", "K"}, ""},
		"a stray word":         {[]string{"read", "-identity", identity, "-topic", "t", "now"}, ""},
	} {
		var out, errs bytes.Buffer
		exit := run(context.Background(), c.args, strings.NewReader(""), &out, &errs)
		lines := strings.Split(strings.TrimSuffix(errs.String(), "\n"), "\n")
		want := 1
		if c.says != "" {
			want = 2
		}
		if exit != exitUsage || len(lines) != want || !strings.HasPrefix(lines[len(lines)-1], "usage: quill-relay "+c.args[0]) ||
			(c.says != "" && lines[0] != c.says) {
			t.Errorf("%s: exit %d, %q", name, exit, errs.String())
		}
	}
}

// The three integer types the flags use read the same decimal numbers, and
// refuse a value that does not fit.
func TestDecimalFlagTypes(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	u := decimalFlag(fs, "u", uint64(7), "")
	i := decimalFlag(fs, "i", 0, "")
	s := decimalFlag(fs, "s", int64(-1), "")
	if *u != 7 || *i != 0 || *s != -1 {
		t.Fatalf("defaults %d %d %d", *u, *i, *s)
	}
	if err := fs.Parse([]string{"-u", "0100", "-i", "007", "-s", "-0012"}); err != nil || *u != 100 || *i != 7 || *s != -12 {
		t.Fatalf("0100, 007, -0012: %v, %d %d %d", err, *u, *i, *s)
	}
	for _, bad := range [][]string{{"-u", "-1"}, {"-u", "18446744073709551616"}, {"-s", "9223372036854775808"}, {"-i", "0x1"}, {"-s", "0o1"}} {
		if err := fs.Parse(bad); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
	if *u != 100 || *s != -12 {
		t.Errorf("a refused value changed a flag: %d %d", *u, *s)
	}
}

// The flag of type int takes every value an int holds, the width of this build's,
// and refuses the next one: a count over 2^31-1 is a count on a 64-bit build, not a
// value that wrapped or was refused as if the int were 32 bits wide.
func TestAnIntFlagTakesTheWidthOfInt(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	i := decimalFlag(fs, "i", 0, "")
	for _, c := range []struct {
		value string
		want  int
	}{
		{strconv.Itoa(math.MaxInt32), math.MaxInt32},
		{strconv.Itoa(math.MaxInt), math.MaxInt},
		{strconv.Itoa(math.MinInt), math.MinInt},
	} {
		if err := fs.Parse([]string{"-i", c.value}); err != nil || *i != c.want {
			t.Errorf("-i %s: %v, %d", c.value, err, *i)
		}
	}
	if strconv.IntSize == 64 {
		if err := fs.Parse([]string{"-i", "4294967296"}); err != nil || *i != 1<<32 {
			t.Errorf("-i 4294967296 on a 64-bit build: %v, %d", err, *i)
		}
	}
	before := *i
	for _, over := range []string{
		strconv.FormatUint(uint64(math.MaxInt)+1, 10),
		"-" + strconv.FormatUint(uint64(math.MaxInt)+2, 10),
	} {
		err := fs.Parse([]string{"-i", over})
		if err == nil || !strings.Contains(err.Error(), "out of range") || *i != before {
			t.Errorf("-i %s: %v, %d; want out of range and the flag as it was, %d", over, err, *i, before)
		}
	}
}

// A reset to 0 is legal: the relay accepts it, and the mark of a stream that was
// never to be trusted again is exactly that. Only a negative mark, which a
// sequence cannot be, is the command's usage error.
func TestResetToZeroIsAllowed(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"reset":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	out := ok(t, "one\ntwo\n", "append", "-identity", identity, "-topic", "events")
	stream, found := strings.CutPrefix(out, "2 records appended on stream ")
	if !found {
		t.Fatalf("append said %q", out)
	}
	reset := func(to string) (int, string, string) {
		return cmd(t, "", "reset", "-identity", identity, "-topic", "events", "-stream", stream, "-reason", "test", "-to", to)
	}
	if exit, out, stderr := reset("-1"); exit != exitUsage || out != "" || !strings.Contains(stderr, "usage: quill-relay reset") {
		t.Errorf("reset -to -1: exit %d, stdout %q, stderr %q; want the usage error", exit, out, stderr)
	}
	if exit, out, stderr := reset("0"); exit != exitOK || out != "stream "+stream+": mark 0, was 2" {
		t.Errorf("reset -to 0: exit %d, stdout %q, stderr %q; want mark 0, was 2", exit, out, stderr)
	}
}

// A consumer that tails commits only what it has printed: a record whose print
// fails is not committed, so the next run prints it, and no record is lost to a
// terminal that went away or a pipe that closed.
func TestTailConsumerCommitsOnlyWhatItPrinted(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["tail-*"]}}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	with := func(verb string, rest ...string) []string {
		return append([]string{verb, "-identity", identity, "-topic", "events"}, rest...)
	}
	ok(t, "one\ntwo\nthree\n", with("append")...)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var errs bytes.Buffer
	exit := run(ctx, with("tail", "-consumer", "tail-1"), strings.NewReader(""), failingWriter{}, &errs)
	if exit != exitError || !strings.Contains(errs.String(), errClosedStdout.Error()) {
		t.Fatalf("tail with a stdout that fails: exit %d, stderr %q", exit, errs.String())
	}
	if got := ok(t, "", with("consumers")...); got != "tail-1 offset 1 lag 3" {
		t.Fatalf("consumers after a record that was not printed: %q, want tail-1 at offset 1, with all 3 to read", got)
	}
	// The next run, with a stdout that works, starts at the record that was not printed.
	var buf keystest.Buffer
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, with("tail", "-consumer", "tail-1"), strings.NewReader(""), &buf, &errs) }()
	keystest.WaitFor(t, "the consumer to print all three", 10*time.Second, 5*time.Millisecond, func() bool {
		return strings.Count(buf.String(), "\n") == 3
	})
	stop()
	if code := <-done; code != exitOK {
		t.Errorf("the second tail exited %d", code)
	}
	if got := buf.String(); !strings.Contains(got, `"one"`) {
		t.Errorf("the second run did not start at the record that was not printed:\n%s", got)
	}
}

// The first signal ends `tail -consumer` after the record it is committing, not after the
// batch it fetched: each commit is a durable round trip, and a supervisor that waits for the
// command to stop gives up on one that prints and commits a whole batch first. The relay here
// cancels the command's context while it authorizes the first commit, the moment a signal
// would arrive; what the command then prints and commits is what the signal did not stop.
func TestTailConsumerStopsAtTheFirstSignalWithoutFinishingItsBatch(t *testing.T) {
	const records = 300
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var out, errs keystest.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var canceled atomic.Int64 // unix nanoseconds
	var once sync.Once
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["tail-*"]}}}`, relayOpts{
		log: quill.Config{Retention: -1},
		wrap: func(a server.Authorizer) server.Authorizer {
			return authorizeFunc{a, func(acc server.Access) {
				// The first question about the named consumer after a record is printed is the commit of it.
				if acc.Op == server.OpConsume && acc.Consumer != "" && out.String() != "" {
					once.Do(func() { canceled.Store(time.Now().UnixNano()); cancel() })
				}
			}}
		},
	})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	with := func(verb string, rest ...string) []string {
		return append([]string{verb, "-identity", identity, "-topic", "events"}, rest...)
	}
	ok(t, strings.Repeat("r\n", records), with("append")...)

	done := make(chan int, 1)
	go func() { done <- run(ctx, with("tail", "-consumer", "tail-1"), strings.NewReader(""), &out, &errs) }()
	var code int
	select {
	case code = <-done:
	case <-time.After(60 * time.Second):
		t.Fatalf("tail -consumer did not return: %d lines printed", strings.Count(out.String(), "\n"))
	}
	took := time.Since(time.Unix(0, canceled.Load()))
	printed := strings.Count(out.String(), "\n")
	got := ok(t, "", with("consumers")...)
	t.Logf("exit %d, %d lines printed, returned %v after the signal; consumers: %q; stderr %q", code, printed, took, got, errs.String())
	if canceled.Load() == 0 {
		t.Fatal("the context was never canceled: the case does not test a signal")
	}
	if code != exitOK || errs.String() != "" {
		t.Errorf("exit %d, stderr %q: an interrupted tail ends cleanly", code, errs.String())
	}
	// The record whose commit was under way is committed; at most one more was printed and committed.
	if printed > 2 {
		t.Errorf("%d of %d records were printed: the command finished its batch after the signal", printed, records)
	}
	if want := fmt.Sprintf("tail-1 offset %d lag ", printed+1); !strings.HasPrefix(got, want) {
		t.Errorf("consumers = %q, want %q...: every record printed is committed", got, want)
	}
	if took > 5*time.Second {
		t.Errorf("returned %v after the signal", took)
	}
}

// authorizeFunc is an authorizer that calls see with each question and then answers it.
type authorizeFunc struct {
	server.Authorizer
	see func(server.Access)
}

func (a authorizeFunc) Authorize(acc server.Access) bool {
	a.see(acc)
	return a.Authorizer.Authorize(acc)
}

// errClosedStdout is what failingWriter says.
var errClosedStdout = errors.New("stdout is closed")

// failingWriter is a standard output that has gone away.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errClosedStdout }

// A consumer's lease renewal that fails, for any reason but a lost lease, is said on
// standard error, at the client's Warn level: a reader that keeps a lease learns that
// it is in danger of losing it before it does. The relay here takes its time over every
// request made under a lease once the consumer holds it, so that the renewal, which is
// bounded by the interval between renewals, ends unanswered; the lease is short, so
// that the renewal is made at once.
func TestACommandSaysWhenALeaseRenewalFails(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	var gate *holdGate
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"read":["events"],"consume":{"events":["tail-*"]}}}`, relayOpts{
		log:    quill.Config{Retention: -1},
		limits: server.Limits{Lease: 300 * time.Millisecond}, // renewed every 100 ms, the shortest interval
		wrap: func(a server.Authorizer) server.Authorizer {
			gate = &holdGate{Authorizer: a, op: server.OpConsume, release: make(chan struct{})}
			return gate
		},
	})
	t.Cleanup(gate.let) // before the relay is closed, which waits for its requests
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")

	var out, errs keystest.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{"tail", "-identity", identity, "-topic", "events", "-consumer", "tail-1"}, strings.NewReader(""), &out, &errs)
	}()
	keystest.WaitFor(t, "the consumer to hold its lease", 10*time.Second, 5*time.Millisecond, func() bool { return gate.passed.Load() > 0 })
	gate.hold.Store(true)
	keystest.WaitFor(t, "the warning that a renewal failed", 10*time.Second, 5*time.Millisecond, func() bool {
		return strings.Contains(errs.String(), "a lease renewal failed")
	})
	if got := errs.String(); !strings.Contains(got, "level=WARN") {
		t.Errorf("the warning is not at the warn level: %q", got)
	}
	// Close of the consumer waits for the release of its lease, a request the relay must answer.
	gate.let()
	cancel()
	if code := <-done; code != exitOK {
		t.Errorf("tail exited %d: %s", code, errs.String())
	}
}

// holdGate is an authorizer that, once hold is set, does not answer a question about op
// until let is called, and counts the questions it answered before.
type holdGate struct {
	server.Authorizer
	op      server.Operation
	hold    atomic.Bool
	held    atomic.Int64 // the questions waiting for let
	passed  atomic.Int64
	release chan struct{}
	once    sync.Once
}

// let ends every hold, now and later.
func (g *holdGate) let() { g.once.Do(func() { close(g.release) }) }

func (g *holdGate) Authorize(a server.Access) bool {
	// For a consumer, the relay asks too whether the principal holds a grant of "*", with no name.
	if a.Op == g.op && (a.Op != server.OpConsume || a.Consumer != "") {
		if g.hold.Load() {
			g.held.Add(1)
			<-g.release
		} else {
			g.passed.Add(1)
		}
	}
	return g.Authorizer.Authorize(a)
}

// A number with leading zeros is the decimal one, in the verbs that move a
// position and in the one that prints a range.
func TestLeadingZerosAreDecimal(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	rl := keystest.NewRelay(dir)
	addr := serveRelay(t, root, rl.KeyFile, `{"edge":{"append":["events"],"read":["events"],"consume":{"events":["c"]}}}`)
	id, key := rl.Client(dir, "https://"+addr)
	keystest.Bind(root, key, "edge")
	with := func(verb string, rest ...string) []string {
		return append([]string{verb, "-identity", id, "-topic", "events"}, rest...)
	}
	var lines strings.Builder
	for i := 1; i <= 12; i++ {
		fmt.Fprintf(&lines, "line %d\n", i)
	}
	ok(t, lines.String(), with("append")...)
	if got := ok(t, "", with("commit", "-consumer", "c", "-next", "0010")...); got != "c: offset 10, was 1" {
		t.Errorf("commit -next 0010 said %q, not offset 10", got)
	}
	got := strings.Split(ok(t, "", with("read", "-from", "009", "-limit", "02")...), "\n")
	if len(got) != 2 || !strings.HasPrefix(got[0], "9\t") || !strings.HasPrefix(got[1], "10\t") {
		t.Errorf("read -from 009 -limit 02 printed %q", got)
	}
}

// docs/reference.md is what the command prints. The quill-relay verbs, their
// flags and the daemon's configuration fields come from the declarations this
// command uses. The quill-ship and quill-relayd sections are text, which the
// tests of those two programs (reference_test.go) hold to their declarations.
func TestTheReferenceIsCurrent(t *testing.T) {
	got := ok(t, "", "reference")
	want, err := os.ReadFile("../../docs/reference.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(want)) != got {
		t.Fatal("docs/reference.md is stale: run `go run ./cmd/quill-relay reference > docs/reference.md`. " +
			"If the change was to a name in the configuration file, a verb or a flag, regenerating is not enough: that is a format change, which needs a recorded decision (see TestTheNamesOfTheFileAreFrozen in internal/config)")
	}
	for _, v := range verbs() {
		if v.where != "" && (v.summary == "" || !strings.Contains(got, "#### `"+v.name+"`")) {
			t.Errorf("%s is not in the reference", v.name)
		}
	}
	if strings.Contains(got, "reference`") && strings.Contains(got, "#### `reference`") {
		t.Error("the hidden verb is in the reference")
	}
}

// helperEnv makes the test binary run main with the arguments in it, split on
// spaces, instead of the tests: a built program for the signal test.
const helperEnv = "QUILL_RELAY_TEST_MAIN_ARGS"

func TestMain(m *testing.M) {
	if args := os.Getenv(helperEnv); args != "" {
		os.Args = append([]string{"quill-relay"}, strings.Fields(args)...)
		main()
	}
	os.Exit(m.Run())
}

// The first SIGINT or SIGTERM cancels the context, and a verb that is not
// waiting on the context goes on: stat is in a request to a relay that does
// not answer. The signal is not swallowed after that: a second one ends the
// program, as it would a program that never asked for signals.
func TestASecondSignalEndsAVerbThatIgnoresTheFirst(t *testing.T) {
	// A relay that accepts and says nothing, so the request waits for its timeout.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	accepted := make(chan struct{}, 1)
	var held []net.Conn
	heldDone := make(chan struct{})
	go func() {
		defer close(heldDone)
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			held = append(held, c)
			select {
			case accepted <- struct{}{}:
			default:
			}
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		<-heldDone
		for _, c := range held {
			c.Close()
		}
	})
	identity := filepath.Join(t.TempDir(), "id.key")
	ok(t, "", "keygen", "-out", identity, "-relay", "https://"+ln.Addr().String(), "-pin", strings.Repeat("ab", 32))

	child := exec.Command(os.Args[0])
	child.Env = append(os.Environ(), helperEnv+"=stat -identity "+identity+" -topic events")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()
	t.Cleanup(func() { child.Process.Kill() })

	select {
	case <-accepted: // main has installed its handler by now: it ran before the request.
	case err := <-exited:
		t.Fatalf("the program ended before it made its request: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("the program never made its request")
	}
	if err := child.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	// The second signal is sent until the program ends: one that arrives before
	// the first has been handled is only swallowed with the first.
	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-exited:
			return
		case <-deadline:
			t.Fatal("the program is still running 5s after SIGINT and repeated SIGTERM")
		case <-time.After(50 * time.Millisecond):
			child.Process.Signal(syscall.SIGTERM)
		}
	}
}

// A relay's keys can be enrolled before its first start: -init on bind and issue
// makes the state directory (0700, as the relay does), where without it a root that has
// none is refused as a mistyped one. It does not make a root, and it is not on the
// verbs that have nothing to seed.
func TestInitEnrolsKeysBeforeTheRelaysFirstStart(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	_, id := relay.Client(dir, "https://127.0.0.1:1")
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if exit, _, stderr := cmd(t, "", "enrol", "bind", "-root", root, "-principal", "edge", id.String()); exit != exitError || !strings.Contains(stderr, "-init") {
		t.Fatalf("bind into a root with no state directory: exit %d, stderr %q, want a refusal that names -init", exit, stderr)
	}
	if exit, out, stderr := cmd(t, "", "enrol", "bind", "-init", "-root", root, "-principal", "edge", id.String()); exit != exitOK || !strings.Contains(out, "is now edge") {
		t.Fatalf("bind -init: exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	fi, err := os.Stat(filepath.Join(root, keys.StateDir))
	if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Fatalf("the state directory after -init: %v, %v; want a directory of mode 0700", fi, err)
	}
	if exit, out, _ := cmd(t, "", "enrol", "list", "-root", root); exit != exitOK || !strings.Contains(out, "edge") {
		t.Errorf("list after bind -init: exit %d, stdout %q", exit, out)
	}
	if exit, out, stderr := cmd(t, "", "enrol", "issue", "-init", "-root", root, "-key", relay.KeyFile, "-addr", "127.0.0.1:1", "-principal", "web"); exit != exitOK || out == "" {
		t.Errorf("issue -init in a root that has one: exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	// -init makes the state directory, not the root: a mistyped path is still refused.
	if exit, _, stderr := cmd(t, "", "enrol", "bind", "-init", "-root", filepath.Join(dir, "no-such-root"), "-principal", "edge", id.String()); exit != exitError || !strings.Contains(stderr, "not a relay's root directory") {
		t.Errorf("bind -init into a root that does not exist: exit %d, stderr %q", exit, stderr)
	}
	// And the verbs that have nothing to seed do not take it.
	if exit, _, _ := cmd(t, "", "enrol", "list", "-init", "-root", root); exit != exitUsage {
		t.Errorf("list -init: exit %d, want usage", exit)
	}
}

// `append` reads lines as bufio.ScanLines does (docs/userguide.md, "Sending records"): a
// trailing carriage return is removed from each line, and a blank line is stored as an empty
// record. "a\r\n\r\nb" is three records, a, an empty one, and b.
func TestAppendStoresABlankLineAsAnEmptyRecordAndDropsTheCarriageReturns(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelay(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`)
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	if out := ok(t, "a\r\n\r\nb", "append", "-identity", identity, "-topic", "events"); !strings.HasPrefix(out, "3 records appended on stream ") {
		t.Fatalf("append said %q, want 3 records: a, an empty one, b", out)
	}
	lines := strings.Split(ok(t, "", "read", "-identity", identity, "-topic", "events", "-json"), "\n")
	if len(lines) != 3 {
		t.Fatalf("read printed %d records, want 3:\n%q", len(lines), lines)
	}
	for i, want := range []string{"a", "", "b"} {
		var rec struct {
			Payload string `json:"payload"`
			Len     *int   `json:"len"`
		}
		if err := json.Unmarshal([]byte(lines[i]), &rec); err != nil {
			t.Fatalf("record %d is not JSON: %v: %s", i+1, err, lines[i])
		}
		if rec.Payload != want || rec.Len == nil || *rec.Len != len(want) {
			t.Errorf("record %d is %s, want the payload %q of length %d", i+1, lines[i], want, len(want))
		}
	}
}

// The command's own reader takes a line of 4 MiB minus one byte and refuses one of 4 MiB:
// the user guide says it "refuses a line of 4 MiB or more". The relay here takes bodies of
// 8 MiB, so that the refusal can only be the reader's; the other long-line tests use 5 MiB,
// which leaves the boundary unpinned (A7-V8). The record before the refused line is
// stored, and what is stored is the whole line.
func TestAppendTakesALineJustUnder4MiBAndRefusesOneOf4MiB(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	os.Mkdir(root, 0o700)
	relay := keystest.NewRelay(dir)
	addr := serveRelayOpts(t, root, relay.KeyFile, `{"edge":{"append":["events"],"read":["events"]}}`,
		relayOpts{log: quill.Config{Retention: -1}, limits: server.Limits{BodyBytes: 8 << 20}})
	identity, id := relay.Client(dir, "https://"+addr)
	keystest.Bind(root, id, "edge")
	exit, out, stderr := cmd(t, strings.Repeat("x", 4<<20-1)+"\n"+strings.Repeat("y", 4<<20)+"\nafter\n", "append", "-identity", identity, "-topic", "events")
	if exit != exitError || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, out, stderr)
	}
	inOrder(t, stderr, "line 2: ", "token too long", "the 1 records before it are stored on stream ")
	lines := strings.Split(ok(t, "", "read", "-identity", identity, "-topic", "events", "-json"), "\n")
	if len(lines) != 1 {
		t.Fatalf("read printed %d records, want 1", len(lines))
	}
	var rec struct {
		Payload string `json:"payload"`
		Len     *int   `json:"len"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("the record is not JSON: %v", err)
	}
	if rec.Len == nil || *rec.Len != 4<<20-1 || rec.Payload != strings.Repeat("x", 4<<20-1) {
		t.Errorf("the stored record has length %v, want the whole line of %d bytes", rec.Len, 4<<20-1)
	}
}

// A token issued without -ttl is good for an hour after it is issued: the user guide says "good
// once and for an hour", and SECURITY.md "expires (one hour by default)". Every other test of
// the command names its own -ttl or redeems the token at once, so the default is read here from
// the listing, which prints when the token was issued and when it expires.
func TestATokenIssuedWithoutATTLExpiresAnHourAfterIssue(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	relayKey := filepath.Join(dir, "relay.key")
	ok(t, "", "keygen", "-out", relayKey)
	ok(t, "", "enrol", "issue", "-init", "-root", root, "-key", relayKey, "-addr", "relay.example:1", "-principal", "edge-01", "-by", "tester")
	listing := ok(t, "", "enrol", "list", "-root", root)
	// token for edge-01 issued 2026-12-03T10:00:00Z by "tester", expires 2026-12-03T11:00:00Z
	fields := strings.Fields(listing)
	if len(fields) != 9 || fields[0] != "token" || fields[3] != "issued" || fields[7] != "expires" {
		t.Fatalf("the listing is not one token's line:\n%s", listing)
	}
	issued, err := time.Parse(time.RFC3339, fields[4])
	if err != nil {
		t.Fatal(err)
	}
	expires, err := time.Parse(time.RFC3339, fields[8])
	if err != nil {
		t.Fatal(err)
	}
	// The expiry is the issue time plus the ttl, in whole seconds rounded up, so it is an hour
	// to an hour and a second after the issue time as the listing prints it.
	if got := expires.Sub(issued); got < time.Hour || got > time.Hour+time.Second {
		t.Fatalf("a token issued without -ttl lives %v, the documents say one hour:\n%s", got, listing)
	}
}
