package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	access := filepath.Join(t.TempDir(), "access.json")
	keystest.WriteAccess(access, rules)
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: keyFile})
	if err != nil {
		t.Fatal(err)
	}
	authz, err := server.LoadRules(access)
	if err != nil {
		t.Fatal(err)
	}
	s, err := server.New(server.Config{
		Root: root, Topics: []server.Topic{{Name: "events", Log: quill.Config{Retention: -1}}},
		Authenticator: auth, Authorizer: authz,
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
func topics(t *testing.T, identity string) ([]string, error) {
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
	if got, err := topics(t, edge); err != nil || len(got) != 1 {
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
	if _, err := topics(t, manual); err == nil {
		t.Fatal("a key nobody bound was accepted")
	}
	if out := ok(t, "", "enrol", "bind", "-root", root, "-principal", "edge-08", public); !strings.Contains(out, "is now edge-08") {
		t.Fatalf("bind said %q", out)
	}
	if got, err := topics(t, manual); err != nil || len(got) != 1 {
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
	if _, err := topics(t, edge); err != nil {
		t.Fatalf("the rotated key: %v", err)
	}
	if listing := ok(t, "", "enrol", "list", "-root", root); !strings.Contains(listing, "retired, expires") {
		t.Errorf("the list does not show the retired key:\n%s", listing)
	}

	// Revocation: by key, then by principal. It needs no reload.
	if out := ok(t, "", "enrol", "revoke", "-root", root, public); !strings.Contains(out, "revoked 1 ") {
		t.Fatalf("revoke said %q", out)
	}
	if _, err := topics(t, manual); err == nil {
		t.Fatal("a revoked key was accepted")
	}
	ok(t, "", "enrol", "revoke", "-root", root, "edge-07")
	for _, identity := range []string{edge, second} {
		if _, err := topics(t, identity); err == nil {
			t.Fatalf("%s: a key of a revoked principal was accepted", identity)
		}
	}
	// Revoking nothing is an error: the operator believes something was revoked.
	if exit, _, stderr := cmd(t, "", "enrol", "revoke", "-root", root, "edge-07"); exit != exitError || !strings.Contains(stderr, "nothing is bound") {
		t.Fatalf("revoking nothing: exit %d, %s", exit, stderr)
	}
}

func TestUsageAndErrors(t *testing.T) {
	dir := t.TempDir()
	relay := keystest.NewRelay(dir)
	pin := relay.Pin.String()
	out := filepath.Join(dir, "new.key")
	for name, c := range map[string]struct {
		args []string
		exit int
		says string
	}{
		"no verb":                     {nil, exitUsage, "usage:"},
		"an unknown verb":             {[]string{"enroll"}, exitUsage, "usage:"},
		"help":                        {[]string{"keygen", "-h"}, exitUsage, "usage:"},
		"keygen with no file":         {[]string{"keygen"}, exitUsage, "usage:"},
		"keygen with a stray word":    {[]string{"keygen", "-out", out, "now"}, exitUsage, "usage:"},
		"keygen, a relay and no pin":  {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1"}, exitUsage, "usage:"},
		"keygen, a pin and no relay":  {[]string{"keygen", "-out", out, "-pin", pin}, exitUsage, "usage:"},
		"keygen, a bad pin":           {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1", "-pin", "abcd"}, exitError, "-pin"},
		"keygen, a plaintext relay":   {[]string{"keygen", "-out", out, "-relay", "http://relay.example:1", "-pin", pin}, exitError, "https://host:port"},
		"keygen, a relay with a path": {[]string{"keygen", "-out", out, "-relay", "https://relay.example:1/x", "-pin", pin}, exitError, "https://host:port"},
		"enrol with no token":         {[]string{"enrol", "-out", out}, exitUsage, "usage:"},
		"enrol with no file":          {[]string{"enrol", "qre1_x"}, exitUsage, "usage:"},
		"enrol with nonsense":         {[]string{"enrol", "-out", out, "nonsense"}, exitError, "not an enrolment token"},
		"enrol with empty input":      {[]string{"enrol", "-out", out, "-"}, exitError, "not an enrolment token"},
		"rotate with no file":         {[]string{"rotate"}, exitUsage, "usage:"},
		"rotate with a missing file":  {[]string{"rotate", "-identity", filepath.Join(dir, "none.key")}, exitError, "no such file"},
		"issue with no root":          {[]string{"enrol", "issue", "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge"}, exitUsage, "usage:"},
		"issue with no principal":     {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1"}, exitUsage, "usage:"},
		"issue with a mistyped root":  {[]string{"enrol", "issue", "-root", filepath.Join(dir, "rooot"), "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge"}, exitError, "not a relay's root"},
		"issue with a bad address":    {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example", "-principal", "edge"}, exitError, "host:port"},
		"issue with a bad principal":  {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "Edge"}, exitError, "principal"},
		"issue with a missing key":    {[]string{"enrol", "issue", "-root", dir, "-key", filepath.Join(dir, "none.key"), "-addr", "relay.example:1", "-principal", "edge"}, exitError, "no such file"},
		"issue with no time":          {[]string{"enrol", "issue", "-root", dir, "-key", relay.KeyFile, "-addr", "relay.example:1", "-principal", "edge", "-ttl", "0"}, exitError, "at least a second"},
		"bind with no key":            {[]string{"enrol", "bind", "-root", dir, "-principal", "edge"}, exitUsage, "usage:"},
		"bind with a bad key":         {[]string{"enrol", "bind", "-root", dir, "-principal", "edge", "abcd"}, exitError, "64 hex digits"},
		"bind with no principal":      {[]string{"enrol", "bind", "-root", dir, pin}, exitUsage, "usage:"},
		"revoke with nothing":         {[]string{"enrol", "revoke", "-root", dir}, exitUsage, "usage:"},
		"revoke with no root":         {[]string{"enrol", "revoke", "edge"}, exitUsage, "usage:"},
		"list with a stray word":      {[]string{"enrol", "list", "-root", dir, "all"}, exitUsage, "usage:"},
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
