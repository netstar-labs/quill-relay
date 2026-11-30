// Command skewprobe is the helper of hack/skew.sh: the few things the cross-version check
// needs that the three shipped commands cannot express. It writes an edge log, appends to a
// stream with the client library or with bytes built from docs/protocol.md, reads and verifies
// what the relay holds, and sends raw HTTP requests.
//
// hack/skew.sh copies this one file into a copy of each ref's tree and builds it there, so it
// links the library of the ref it is built from. It therefore uses only what both an old and
// a new ref export, and prints one stable line per result: nothing it prints holds a time or
// an address, so that the script can compare the output of two refs with diff.
//
// It is a test tool. It reaches a relay the way the client library does: with the key file's
// certificate, and accepting the relay only by a pinned key.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// payload is size bytes that depend only on seed and size: a xorshift stream, so that a reader can
// tell a record that was stored whole from one that was cut or swapped.
func payload(seed uint64, size int) []byte {
	b := make([]byte, size)
	x := seed*0x9E3779B97F4A7C15 + 1
	for i := range b {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		b[i] = byte(x)
	}
	return b
}

// parseSizes reads "0,1,100" as []int{0, 1, 100}; the empty string is no records.
func parseSizes(s string) ([]int, error) {
	var out []int
	for _, f := range strings.Split(s, ",") {
		if f == "" {
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("bad size %q", f)
		}
		out = append(out, n)
	}
	return out, nil
}

func parseStream(h string) (id envelope.StreamID, err error) {
	b, err := hex.DecodeString(h)
	if err != nil || len(b) != len(id) {
		return id, fmt.Errorf("bad stream id %q", h)
	}
	copy(id[:], b)
	return id, nil
}

// appendBody is the body of POST /v1/topics/{topic}/append as docs/protocol.md lays it out: the
// version byte, the stream id, the first sequence, the count, and per record the source time as
// a signed varint, the length as an unsigned one, and the payload.
func appendBody(id envelope.StreamID, first uint64, sizes []int, seed uint64) []byte {
	b := []byte{1}
	b = append(b, id[:]...)
	b = binary.AppendUvarint(b, first)
	b = binary.AppendUvarint(b, uint64(len(sizes)))
	for i, n := range sizes {
		b = binary.AppendVarint(b, 1700000000+int64(i))
		b = binary.AppendUvarint(b, uint64(n))
		b = append(b, payload(seed+first+uint64(i), n)...)
	}
	return b
}

// errorCode is the "code" of an error body, or "" for a body that is not one.
func errorCode(body []byte) string {
	var e struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(body, &e) != nil {
		return ""
	}
	return e.Code
}

// volatileMembers are the JSON members whose value is the relay's clock, a secret or a random token:
// their names are protocol and are compared, their values are not.
var volatileMembers = map[string]bool{"token": true, "last_seen": true, "last_reset_at": true, "expires": true, "secret": true, "time": true}

// maskVolatile replaces, at any depth, the value of every volatile member by "*".
func maskVolatile(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if volatileMembers[k] {
				x[k] = "*"
			} else {
				maskVolatile(e)
			}
		}
	case []any:
		for _, e := range x {
			maskVolatile(e)
		}
	}
}

// canonBody is a JSON control body as one line: member names sorted, numbers as the relay wrote them,
// the volatile members' values masked. A rename, an added or a dropped member, or another value
// changes the line; the order of members and the white space do not. "?" is a body that is not one
// JSON value.
func canonBody(body []byte) string {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil || dec.More() {
		return "?"
	}
	maskVolatile(v)
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if enc.Encode(v) != nil {
		return "?"
	}
	return strings.TrimSpace(out.String())
}

// memberNames is the sorted, comma-separated top-level member names of a JSON object, "" for anything else.
func memberNames(body []byte) string {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return ""
	}
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

// gapRange is " from=N to=M" for the error body of a 416, which names the central sequences that are gone, and
// "" for any other body.
func gapRange(body []byte) string {
	var g struct {
		From uint64 `json:"from"`
		To   uint64 `json:"to"`
	}
	if json.Unmarshal(body, &g) != nil || g.From == 0 && g.To == 0 {
		return ""
	}
	return fmt.Sprintf(" from=%d to=%d", g.From, g.To)
}

// summary is the stable line for a response: its status, the error code and the names of the members
// of an error body, the ack bytes of an append, the record count of a read answer (the records carry
// the relay's clock, so their bytes are not stable), the whole of a JSON control answer with its
// volatile values masked, and the headers the protocol names. It carries no error text: the wording
// of a message is not a protocol; the names and values of the JSON members are.
func summary(status int, h http.Header, body []byte, isAppend bool) string {
	s := fmt.Sprintf("STATUS %d", status)
	for _, k := range []string{"Allow", "Retry-After", "Relay-Next-Pin"} {
		if v := h.Get(k); v != "" {
			s += fmt.Sprintf(" %s=%q", k, v)
		}
	}
	switch {
	case status/100 == 2 && isAppend && strings.HasPrefix(h.Get("Content-Type"), "application/octet-stream"):
		s += fmt.Sprintf(" ack=%x", body)
	case status/100 == 2 && strings.HasPrefix(h.Get("Content-Type"), "application/octet-stream"):
		// a read answer: the version byte, then the number of records as an unsigned varint
		if n, w := binary.Uvarint(body[min(1, len(body)):]); w > 0 {
			s += fmt.Sprintf(" records=%d", n)
		} else {
			s += " records=?"
		}
	case status/100 == 2 && strings.HasPrefix(h.Get("Content-Type"), "application/json"):
		s += " body=" + canonBody(body)
	case status/100 != 2:
		s += " code=" + errorCode(body) + " members=" + memberNames(body) + gapRange(body)
	}
	return s
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "skewprobe:", err)
	os.Exit(1)
}

// tlsConfig presents the key file's certificate and accepts the relay by its key alone, as the
// client library does: the key the relay shows must be one the key file pins.
func tlsConfig(keyfile string) (*tls.Config, error) {
	f, err := keys.Load(keyfile)
	if err != nil {
		return nil, err
	}
	cert, err := keys.Certificate(f.Key)
	if err != nil {
		return nil, err
	}
	pinned := f.Pins
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
		// No chain and no name to verify: the relay's certificate wraps its key, and verifying the
		// pin is the whole decision (docs/audits/reference/tls-exceptions.md, exception 1).
		InsecureSkipVerify: true, // tls-exception: #1 the relay is pinned by its key
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			key, err := keys.PeerKey(rawCerts)
			if err != nil {
				return err
			}
			if !slices.Contains(pinned, key) {
				return fmt.Errorf("the relay showed %s, which the key file does not pin", key)
			}
			return nil
		},
	}, nil
}

// rawClient is an HTTP client that reaches the relay with the key file's identity and does not follow redirects.
func rawClient(keyfile string) (*http.Client, error) {
	tc, err := tlsConfig(keyfile)
	if err != nil {
		return nil, err
	}
	return &http.Client{
		Transport: &http.Transport{TLSClientConfig: tc, DisableKeepAlives: true},
		Timeout:   60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

// exchange sends one request and returns the status, the headers and (at most 1 MiB of) the body.
func exchange(c *http.Client, relay, method, path string, body []byte, hdr map[string]string) (int, http.Header, []byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, relay+path, rd)
	if err != nil {
		return 0, nil, nil, err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, resp.Header, rb, nil
}

// raw sends one HTTP/1.1 request and prints its summary.
func raw(keyfile, relay, method, path string, body []byte, hdr map[string]string) error {
	c, err := rawClient(keyfile)
	if err != nil {
		return err
	}
	status, h, rb, err := exchange(c, relay, method, path, body, hdr)
	if err != nil {
		fmt.Println("ERR request not answered")
		return nil
	}
	fmt.Println(summary(status, h, rb, strings.HasSuffix(path, "/append")))
	return nil
}

// leaseWalk takes a consumer's lease, commits under it by sequence and by time, lists the topic's
// consumers, renews the lease and gives it up, printing the summary of each answer. The token comes
// from the lease answer's own "token" member, so a renamed member stops the walk with a visible line.
func leaseWalk(a args) error {
	c, err := rawClient(a.key)
	if err != nil {
		return err
	}
	base := "/v1/topics/" + a.topic + "/consumers"
	step := func(label, method, path, body, lease string) []byte {
		h := map[string]string{}
		var b []byte
		if body != "" {
			b = []byte(body)
			h["Content-Type"] = "application/json"
		}
		if lease != "" {
			h["Relay-Lease"] = lease
		}
		status, rh, rb, err := exchange(c, a.relay, method, path, b, h)
		if err != nil {
			fmt.Printf("%s: ERR request not answered\n", label)
			return nil
		}
		fmt.Printf("%s: %s\n", label, summary(status, rh, rb, false))
		return rb
	}
	var lease struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(step("lease", "POST", base+"/"+a.name+"/lease", "{}", ""), &lease)
	tok := lease.Token
	if tok == "" {
		fmt.Println("lease: no token in the answer")
	}
	step("commit-next", "PUT", base+"/"+a.name+"/offset", `{"next":2}`, tok)
	step("commit-time", "PUT", base+"/"+a.name+"/offset", `{"time":1700000000}`, tok)
	step("commit-both", "PUT", base+"/"+a.name+"/offset", `{"next":2,"time":1700000000}`, tok)
	step("commit-no-lease", "PUT", base+"/"+a.name+"/offset", `{"next":2}`, "")
	step("consumers", "GET", base, "", "")
	step("renew", "POST", base+"/"+a.name+"/lease", "{}", tok)
	step("release", "POST", base+"/"+a.name+"/lease", `{"release":true}`, tok)
	step("commit-after-release", "PUT", base+"/"+a.name+"/offset", `{"next":2}`, tok)
	step("consumers-after", "GET", base, "", "")
	return nil
}

// slow declares a body of declen bytes and sends sendlen of them, then waits for the relay's answer, for
// 20 seconds or for hold if that is longer.
func slow(keyfile, relay, topic string, body []byte, declen, sendlen int, hold time.Duration) error {
	tc, err := tlsConfig(keyfile)
	if err != nil {
		return err
	}
	conn, err := tls.Dial("tcp", strings.TrimPrefix(relay, "https://"), tc)
	if err != nil {
		return err
	}
	defer conn.Close()
	if declen == 0 {
		declen = len(body)
	}
	if sendlen <= 0 || sendlen > len(body) {
		sendlen = len(body) - 1
	}
	fmt.Fprintf(conn, "POST /v1/topics/%s/append HTTP/1.1\r\nHost: x\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n", topic, declen)
	if _, err := conn.Write(body[:sendlen]); err != nil {
		return err
	}
	_ = conn.SetReadDeadline(time.Now().Add(max(20*time.Second, hold)))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		fmt.Println("ERR connection closed without an answer")
		return nil
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	fmt.Println(summary(resp.StatusCode, resp.Header, rb, true))
	return nil
}

func dial(keyfile, relay string, timeout time.Duration) (*client.Client, error) {
	return client.Dial(client.Options{Identity: keyfile, Endpoint: relay, RequestTimeout: timeout})
}

// args holds the flags every subcommand shares.
type args struct {
	key, relay, topic, stream, dir, name string
	first, seed                          uint64
	sizes                                string
	n                                    int
	commit, showRetries                  bool
	hold, ctx                            time.Duration
	method, path, body, lease            string
	ver, trail, declen, sendlen          int
}

func main() {
	if len(os.Args) < 2 {
		fail(errors.New("usage: skewprobe COMMAND [flags]"))
	}
	cmd := os.Args[1]
	var a args
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.StringVar(&a.key, "key", "", "key file")
	fs.StringVar(&a.relay, "relay", "", "https://host:port")
	fs.StringVar(&a.topic, "topic", "events", "topic")
	fs.StringVar(&a.stream, "stream", "", "stream id, 32 hex digits")
	fs.StringVar(&a.dir, "dir", "", "edge log directory")
	fs.StringVar(&a.name, "name", "", "consumer name")
	fs.Uint64Var(&a.first, "first", 1, "first sequence")
	fs.Uint64Var(&a.seed, "seed", 1, "payload seed")
	fs.StringVar(&a.sizes, "sizes", "", "payload sizes, comma separated")
	fs.IntVar(&a.n, "n", 0, "a count")
	fs.BoolVar(&a.commit, "commit", false, "commit after the read")
	fs.BoolVar(&a.showRetries, "retries", false, "print the number of retries")
	fs.DurationVar(&a.hold, "hold", 0, "how long to hold a lease or to load")
	fs.DurationVar(&a.ctx, "ctx", 15*time.Second, "context of a stream append")
	fs.StringVar(&a.method, "method", "GET", "HTTP method")
	fs.StringVar(&a.path, "path", "", "request path")
	fs.StringVar(&a.body, "body", "", "JSON body")
	fs.StringVar(&a.lease, "lease", "", "Relay-Lease header")
	fs.IntVar(&a.ver, "ver", 1, "version byte of an append body")
	fs.IntVar(&a.trail, "trail", 0, "extra bytes after an append body")
	fs.IntVar(&a.declen, "declen", 0, "slow: declared length")
	fs.IntVar(&a.sendlen, "sendlen", 0, "slow: bytes sent")
	_ = fs.Parse(os.Args[2:])
	if err := run(cmd, a); err != nil {
		fail(err)
	}
}

func run(cmd string, a args) error {
	sz, err := parseSizes(a.sizes)
	if err != nil {
		return err
	}
	switch cmd {
	case "normjson":
		return normalize(os.Stdin, os.Stdout)
	case "freeport":
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		defer l.Close()
		fmt.Println(l.Addr().(*net.TCPAddr).Port)
	case "edgewrite":
		return edgeWrite(a, sz)
	case "rawappend":
		id, err := parseStream(a.stream)
		if err != nil {
			return err
		}
		b := appendBody(id, a.first, sz, a.seed)
		b[0] = byte(a.ver)
		b = append(b, make([]byte, a.trail)...)
		return raw(a.key, a.relay, "POST", "/v1/topics/"+a.topic+"/append", b, map[string]string{"Content-Type": "application/octet-stream"})
	case "rawreq":
		var b []byte
		h := map[string]string{}
		if a.body != "" {
			b = []byte(a.body)
			h["Content-Type"] = "application/json"
		}
		if a.lease != "" {
			h["Relay-Lease"] = a.lease
		}
		return raw(a.key, a.relay, a.method, a.path, b, h)
	case "leasewalk":
		return leaseWalk(a)
	case "slow":
		id, err := parseStream(a.stream)
		if err != nil {
			return err
		}
		return slow(a.key, a.relay, a.topic, appendBody(id, a.first, sz, a.seed), a.declen, a.sendlen, a.hold)
	case "streamappend":
		return streamAppend(a, sz)
	case "readall":
		return readAll(a)
	case "cons":
		return consume(a)
	case "renewlog":
		return renewLog(a)
	case "verify":
		return verify(a)
	case "records":
		return records(a)
	case "load":
		return load(a, sz)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

func edgeWrite(a args, sz []int) error {
	l, err := quill.Open(quill.Config{Dir: a.dir, ProtectedConsumers: []string{"relay"}, SyncAppends: true, MaxPayloadBytes: 8 << 20})
	if err != nil {
		return err
	}
	for i, s := range sz {
		if _, err := l.Append(payload(a.seed+uint64(i), s)); err != nil {
			_ = l.Close()
			return err
		}
	}
	fmt.Println("edge head", l.Head())
	return l.Close()
}

func streamAppend(a args, sz []int) error {
	id, err := parseStream(a.stream)
	if err != nil {
		return err
	}
	c, err := dial(a.key, a.relay, 0)
	if err != nil {
		return err
	}
	defer c.Close()
	var recs []client.StreamRecord
	for i, s := range sz {
		recs = append(recs, client.StreamRecord{SourceAt: 1700000000 + int64(i), Payload: payload(a.seed+a.first+uint64(i), s)})
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.ctx)
	defer cancel()
	st := c.Stream(a.topic, id)
	retries := 0
	st.OnRetry = func(error, time.Duration) { retries++ }
	ack, err := st.Append(ctx, a.first, recs)
	fmt.Printf("ACK %+v", ack)
	if err != nil {
		fmt.Printf(" ERR %v", err)
		var se *client.StatusError
		if errors.As(err, &se) {
			fmt.Printf(" [status %d code %s]", se.Status, se.Code)
		}
	}
	if a.showRetries {
		fmt.Printf(" retries=%d", retries)
	}
	fmt.Println()
	return nil
}

// timeClass says what a Unix-seconds time is without printing a value that changes between runs: the
// probe's fixed source times (1700000000 and the thousand after it) as themselves, a time within a day
// of this machine's clock as "now", anything else as OUT(value). A time that one version wrote and
// another decoded through a different encoding lands in OUT.
func timeClass(v int64) string {
	switch d := time.Now().Unix() - v; {
	case v >= 1700000000 && v < 1700001000:
		return strconv.FormatInt(v, 10)
	case d >= -86400 && d <= 86400:
		return "now"
	default:
		return fmt.Sprintf("OUT(%d)", v)
	}
}

func readAll(a args) error {
	c, err := dial(a.key, a.relay, 0)
	if err != nil {
		return err
	}
	defer c.Close()
	r := c.Reader(a.topic)
	// A stream a command made has a random id: name streams S1, S2 in the order first met.
	streams := map[envelope.StreamID]int{}
	for off := a.first; ; {
		recs, err := r.Read(off, 50)
		if err != nil {
			fmt.Println("READERR", err)
			return nil
		}
		if len(recs) == 0 {
			return nil
		}
		for _, x := range recs {
			h := sha256.Sum256(x.Payload)
			n, ok := streams[x.StreamID]
			if !ok {
				n = len(streams) + 1
				streams[x.StreamID] = n
			}
			fmt.Printf("rec seq=%d principal=%s stream=S%d sseq=%d len=%d sha=%x sat=%s at=%s\n", x.Seq, x.Principal, n, x.StreamSeq, len(x.Payload), h[:6], timeClass(x.SourceAt), timeClass(x.At))
			off = x.Seq + 1
		}
	}
}

func consume(a args) error {
	c, err := dial(a.key, a.relay, 0)
	if err != nil {
		return err
	}
	defer c.Close()
	cs, err := c.Reader(a.topic).Consumer(a.name, quill.ConsumerOptions{Protect: quill.ProtectOn})
	if err != nil {
		var se *client.StatusError
		if errors.As(err, &se) {
			fmt.Printf("CONSERR status %d code %s\n", se.Status, se.Code)
		} else {
			fmt.Println("CONSERR", err)
		}
		return nil
	}
	defer cs.Close()
	fmt.Println("CONS offset", cs.Offset(), "protected", cs.Protected())
	recs, err := cs.Read(a.n)
	fmt.Println("CONS read", len(recs), "err", err)
	for _, x := range recs {
		fmt.Printf("  seq=%d len=%d\n", x.Seq, len(x.Payload))
	}
	if a.commit && len(recs) > 0 {
		next := recs[len(recs)-1].Seq + 1
		fmt.Println("CONS commit", next, "err", cs.Commit(next))
	}
	time.Sleep(a.hold)
	return nil
}

// renewLog takes a consumer's lease through a client whose Logger prints to standard output, with the time
// left out, and holds it for hold: what the client says while the relay it holds the lease on goes away is
// what an operator of the client sees. The hold is the script's to cut short by stopping the relay.
func renewLog(a args) error {
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(groups []string, at slog.Attr) slog.Attr {
		if len(groups) == 0 && at.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return at
	}})
	c, err := client.Dial(client.Options{Identity: a.key, Endpoint: a.relay, Logger: slog.New(h)})
	if err != nil {
		return err
	}
	defer c.Close()
	cs, err := c.Reader(a.topic).Consumer(a.name, quill.ConsumerOptions{Protect: quill.ProtectOn})
	if err != nil {
		fmt.Println("CONSERR", err)
		return nil
	}
	fmt.Println("LEASED")
	time.Sleep(a.hold)
	_ = cs.Close()
	return nil
}

// verify reads every record and checks what a relay that lost, doubled or cut a record would
// show: a sequence stored twice, a hole below a stream's highest sequence, a payload that is not
// the one payload(seed, stream sequence) makes (the writers of load use seed+sequence), and an
// order that goes backwards inside a stream.
func verify(a args) error {
	c, err := dial(a.key, a.relay, 0)
	if err != nil {
		return err
	}
	defer c.Close()
	r := c.Reader(a.topic)
	type key struct {
		principal string
		stream    envelope.StreamID
	}
	seen := map[key]map[uint64]int{}
	last := map[key]uint64{}
	total, bad, order := 0, 0, 0
	for off := uint64(1); ; {
		recs, err := r.Read(off, 100)
		if err != nil {
			fmt.Println("READERR", err)
			return nil
		}
		if len(recs) == 0 {
			break
		}
		for _, x := range recs {
			off = x.Seq + 1
			total++
			k := key{x.Principal, x.StreamID}
			if seen[k] == nil {
				seen[k] = map[uint64]int{}
			}
			seen[k][x.StreamSeq]++
			if x.StreamSeq <= last[k] {
				order++
			}
			last[k] = x.StreamSeq
			if string(payload(a.seed+x.StreamSeq, len(x.Payload))) != string(x.Payload) {
				bad++
			}
		}
	}
	dups, holes := 0, 0
	for k, m := range seen {
		var max uint64
		for seq, n := range m {
			if n > 1 {
				dups++
			}
			if seq > max {
				max = seq
			}
		}
		for i := uint64(1); i <= max; i++ {
			if m[i] == 0 {
				holes++
			}
		}
		fmt.Printf("stream %x max=%d count=%d\n", k.stream[:2], max, len(m))
	}
	fmt.Printf("VERIFY records=%d streams=%d dup_seqs=%d holes=%d payload_mismatch=%d out_of_order=%d\n", total, len(seen), dups, holes, bad, order)
	return nil
}

// records reads from a.first with one Read of 100 and with the iterator, and prints both.
func records(a args) error {
	c, err := dial(a.key, a.relay, 0)
	if err != nil {
		return err
	}
	defer c.Close()
	r := c.Reader(a.topic)
	one, err := r.Read(a.first, 100)
	fmt.Printf("single Read(%d, 100): %d records err=%v\n", a.first, len(one), err)
	var seqs []string
	for rec, err := range r.Records(context.Background(), a.first) {
		if err != nil {
			fmt.Println("RECORDS err", err)
			break
		}
		seqs = append(seqs, strconv.FormatUint(rec.Seq, 10))
	}
	fmt.Printf("Records iterator: %d records seqs=%s\n", len(seqs), strings.Join(seqs, ","))
	return nil
}

// load runs a.n streams at once for a.hold, each sending one record per request with the next
// sequence, retrying inside the client; a stream ends at its first failed append. Streams are
// named from a.first so that a second load does not reuse the first's. Output is one line per
// stream; the number of retries and duplicate acks depends on timing and is printed so that a
// reader can see it, and no check may depend on it.
func load(a args, sz []int) error {
	c, err := dial(a.key, a.relay, 3*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	psize := 4096
	if len(sz) > 0 {
		psize = sz[0]
	}
	end := time.Now().Add(a.hold)
	done := make(chan string, a.n)
	for w := 0; w < a.n; w++ {
		go func(w int) {
			id := envelope.StreamID{byte(w + int(a.first)), 0xab}
			st := c.Stream(a.topic, id)
			var acked, dups, retries uint64
			st.OnRetry = func(error, time.Duration) { retries++ }
			for seq := uint64(1); time.Now().Before(end); seq++ {
				ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
				ack, err := st.Append(ctx, seq, []client.StreamRecord{{SourceAt: 1700000000, Payload: payload(a.seed+seq, psize)}})
				cancel()
				dups += ack.Duplicates
				if err != nil {
					done <- fmt.Sprintf("stream %x acked=%d failed_at=%d err=%v retries=%d dups=%d", id[:2], acked, seq, err, retries, dups)
					return
				}
				acked = seq
			}
			done <- fmt.Sprintf("stream %x acked=%d ok retries=%d dups=%d", id[:2], acked, retries, dups)
		}(w)
	}
	for w := 0; w < a.n; w++ {
		fmt.Println(<-done)
	}
	return nil
}

// normalize reads the lines of `quill-relay read -json` and writes, for each, what a comparison
// between two versions may rely on: the sequence, the principal, the stream (named S1, S2 in the
// order first met, as a stream a command made has a random id), the stream sequence, the length,
// the first 8 hex digits of the payload's SHA-256, the names the object carries and whether its
// len agrees with its payload. Times, which differ between runs, are not printed.
func normalize(r io.Reader, w io.Writer) error {
	br := bufio.NewReaderSize(r, 1<<20)
	streams := map[string]int{}
	for {
		line, err := br.ReadBytes('\n')
		if t := strings.TrimSpace(string(line)); t != "" {
			if err := normalizeLine([]byte(t), streams, w); err != nil {
				return err
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func normalizeLine(line []byte, streams map[string]int, w io.Writer) error {
	var o struct {
		Seq       uint64  `json:"seq"`
		Principal string  `json:"principal"`
		Stream    string  `json:"stream"`
		StreamSeq uint64  `json:"stream_seq"`
		Len       int     `json:"len"`
		SourceAt  int64   `json:"source_at"`
		At        int64   `json:"at"`
		Payload   *string `json:"payload"`
		B64       *string `json:"payload_b64"`
	}
	if err := json.Unmarshal(line, &o); err != nil {
		return fmt.Errorf("not a record: %w", err)
	}
	var names map[string]json.RawMessage
	if err := json.Unmarshal(line, &names); err != nil {
		return err
	}
	var keyNames []string
	for k := range names {
		keyNames = append(keyNames, k)
	}
	sort.Strings(keyNames)
	var p []byte
	switch {
	case o.B64 != nil:
		var err error
		if p, err = base64.StdEncoding.DecodeString(*o.B64); err != nil {
			return fmt.Errorf("seq %d: payload_b64: %w", o.Seq, err)
		}
	case o.Payload != nil:
		p = []byte(*o.Payload)
	}
	n, ok := streams[o.Stream]
	if !ok {
		n = len(streams) + 1
		streams[o.Stream] = n
	}
	lenOK := "lenok"
	if len(p) != o.Len {
		lenOK = fmt.Sprintf("LEN-DISAGREES(%d)", len(p))
	}
	h := sha256.Sum256(p)
	_, err := fmt.Fprintf(w, "%d %s S%d %d %d %x sat=%s at=%s keys=%s %s\n", o.Seq, o.Principal, n, o.StreamSeq, o.Len, h[:4], timeClass(o.SourceAt), timeClass(o.At), strings.Join(keyNames, ","), lenOK)
	return err
}
