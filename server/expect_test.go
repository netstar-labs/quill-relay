package server

import (
	"bufio"
	"crypto/tls"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// expecting sends the headers of a POST of an append body of n bytes, with
// Expect: 100-continue, over HTTP/1.1 and TLS 1.3, and returns the first line
// of the relay's answer and whether the body was sent after it.
func expecting(t *testing.T, k *keyed, cfg *tls.Config, n int) (line string, sent bool) {
	t.Helper()
	cfg = cfg.Clone()
	cfg.NextProtos = []string{"http/1.1"}
	conn, err := tls.Dial("tcp", k.addr, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := conn.Write([]byte("POST " + appendPath(testTopic) + " HTTP/1.1\r\nHost: relay\r\nContent-Type: application/octet-stream\r\n" +
		"Content-Length: " + strconv.Itoa(n) + "\r\nExpect: 100-continue\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(conn)
	line, err = br.ReadString('\n')
	if err != nil {
		t.Fatalf("no answer to the headers: %v", err)
	}
	if !strings.Contains(line, " 100 ") {
		return strings.TrimSpace(line), false
	}
	if _, err := br.ReadString('\n'); err != nil { // the blank line that ends the 100
		t.Fatal(err)
	}
	if _, err := conn.Write(make([]byte, n)); err != nil {
		t.Fatalf("the relay asked for the body and then refused it: %v", err)
	}
	line, err = br.ReadString('\n')
	if err != nil {
		t.Fatalf("no answer to the body: %v", err)
	}
	return strings.TrimSpace(line), true
}

// A6-16. protocol.md tells an HTTP/1.1 client that sends Expect: 100-continue
// that it gets the 413 for a body over the limit before it has sent the body,
// so that it cannot see a reset, and that a body within the limit goes on as
// it would without the header. net/http holds back its 100 until the handler
// reads the body, and the handler refuses by the declared length without
// reading it: this is that, run.
func TestAnOversizeBodyIsRefusedBeforeAClientThatExpectsSendsIt(t *testing.T) {
	const limit = 1 << 10
	k := startKeyed(t, `{"edge-07":`+everything+`}`, func(c *Config, _ *KeysConfig) { c.Limits.BodyBytes = limit })
	path, _ := k.client("edge-07")
	cfg := k.relay.ClientTLS(certOf(t, path))
	for i := range 20 {
		if line, sent := expecting(t, k, cfg, limit+1); sent || !strings.HasPrefix(line, "HTTP/1.1 413 ") {
			t.Fatalf("attempt %d, a body over the limit: answer %q, body sent %v; want 413 and no body", i, line, sent)
		}
		// Within the limit the relay asks for the body and reads it: the zeros are not a request, so 400.
		if line, sent := expecting(t, k, cfg, limit); !sent || !strings.HasPrefix(line, "HTTP/1.1 400 ") {
			t.Fatalf("attempt %d, a body within the limit: answer %q, body sent %v; want 100, the body and 400", i, line, sent)
		}
	}
}

// The text of protocol.md that A6-16 asks for: where the status is not
// enough to decide a retry, what a client then sees, and what it can do.
func TestProtocolSaysAnOversizeBodyOverHTTP1MayShowNoStatus(t *testing.T) {
	b, err := os.ReadFile("../docs/protocol.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	_, rest, ok := strings.Cut(doc, "### Status table\n")
	if !ok {
		t.Fatal("docs/protocol.md has no status table")
	}
	table, _, _ := strings.Cut(rest, "\n### The order of checks")
	for _, want := range []string{
		"HTTP/1.1", "closes the connection", "without the relay reading the body", "write error", "no status",
		"probable 413", "`Expect: 100-continue`", "HTTP/2",
	} {
		if !strings.Contains(table, want) {
			t.Errorf("the status table section does not say %q about a body refused by its declared length", want)
		}
	}
	var row string
	for _, l := range strings.Split(table, "\n") {
		if strings.HasPrefix(l, "| 413 ") {
			row = l
		}
	}
	if !strings.Contains(row, "HTTP/1.1") {
		t.Errorf("the 413 row does not point at HTTP/1.1, where the status may never arrive: %q", row)
	}
	_, rest, ok = strings.Cut(doc, "**decides whether to retry from the status alone**")
	if !ok {
		t.Fatal("docs/protocol.md no longer says a client decides from the status alone")
	}
	sentence, _, _ := strings.Cut(rest, "\n\n")
	if !strings.Contains(sentence, "no status") {
		t.Error("the sentence that a client decides from the status alone does not name the case where there is none")
	}
}
