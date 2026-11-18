package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/envelope"
)

// The expected bytes below were worked out by hand from docs/protocol.md and a separate
// implementation of the xorshift generator, not by running the code under test.

func TestPayloadIsAFunctionOfSeedAndSize(t *testing.T) {
	for _, c := range []struct {
		seed uint64
		size int
		want string
	}{
		{1, 4, "6eb40d13"},
		{2, 4, "1bad448c"},
		{0, 2, "4141"},
		{7, 0, ""},
	} {
		if got := hex.EncodeToString(payload(c.seed, c.size)); got != c.want {
			t.Errorf("payload(%d, %d) = %s, want %s", c.seed, c.size, got, c.want)
		}
	}
	if !bytes.Equal(payload(9, 100)[:50], payload(9, 50)) {
		t.Error("a longer payload of one seed does not begin with the shorter one")
	}
}

func TestAppendBodyLayout(t *testing.T) {
	var id envelope.StreamID
	for i := range id {
		id[i] = byte(i)
	}
	// version 1, the stream id, first 1, count 2, then per record the zigzag varint of the source
	// time (1700000000 and 1700000001), the length and the payload of seed first+i.
	want := "01" + "000102030405060708090a0b0c0d0e0f" + "01" + "02" +
		"80c49fd50c" + "02" + "1bad" +
		"82c49fd50c" + "00"
	if got := hex.EncodeToString(appendBody(id, 1, []int{2, 0}, 1)); got != want {
		t.Errorf("appendBody =\n%s\nwant\n%s", got, want)
	}
	if got := hex.EncodeToString(appendBody(id, 5, nil, 1)); got != "01000102030405060708090a0b0c0d0e0f0500" {
		t.Errorf("appendBody with no records = %s", got)
	}
}

func TestParseSizes(t *testing.T) {
	got, err := parseSizes("0,1,,4096")
	if err != nil || !slices.Equal(got, []int{0, 1, 4096}) {
		t.Errorf("parseSizes = %v, %v", got, err)
	}
	if got, err := parseSizes(""); err != nil || len(got) != 0 {
		t.Errorf("parseSizes of nothing = %v, %v", got, err)
	}
	for _, bad := range []string{"x", "1,-2", "0x10", "1.5"} {
		if _, err := parseSizes(bad); err == nil {
			t.Errorf("parseSizes(%q) accepted it", bad)
		}
	}
}

func TestParseStream(t *testing.T) {
	id, err := parseStream("00112233445566778899aabbccddeeff")
	if err != nil || id[0] != 0x00 || id[15] != 0xff {
		t.Errorf("parseStream = %x, %v", id, err)
	}
	for _, bad := range []string{"", "00", "zz112233445566778899aabbccddeeff", "00112233445566778899aabbccddeeff00"} {
		if _, err := parseStream(bad); err == nil {
			t.Errorf("parseStream(%q) accepted it", bad)
		}
	}
}

func TestSummaryCarriesStatusCodeAndAckAndNoMessage(t *testing.T) {
	json := http.Header{"Content-Type": {"application/json"}}
	if got := summary(400, json, []byte(`{"version":1,"code":"malformed","message":"x"}`), true); got != "STATUS 400 code=malformed members=code,message,version" {
		t.Errorf("error summary = %q", got)
	}
	if got := summary(416, json, []byte(`{"version":1,"code":"gap","message":"x","from":1,"to":7}`), false); got != "STATUS 416 code=gap members=code,from,message,to,version from=1 to=7" {
		t.Errorf("a gap summary = %q", got)
	}
	if got := summary(502, json, []byte("<html>"), true); got != "STATUS 502 code= members=" {
		t.Errorf("a body that is not the relay's = %q", got)
	}
	ack := http.Header{"Content-Type": {"application/octet-stream"}}
	if got := summary(200, ack, []byte{1, 3, 0, 0}, true); got != "STATUS 200 ack=01030000" {
		t.Errorf("ack summary = %q", got)
	}
	// a read answer holds the version 1, then 300 records as the varint ac 02, then frames that are not read
	if got := summary(200, ack, []byte{1, 0xac, 0x02, 9, 9}, false); got != "STATUS 200 records=300" {
		t.Errorf("read answer summary = %q", got)
	}
	if got := summary(200, ack, nil, false); got != "STATUS 200 records=?" {
		t.Errorf("empty read answer summary = %q", got)
	}
	h := http.Header{"Content-Type": {"application/json"}, "Allow": {"GET"}, "Retry-After": {"1"}}
	if got := summary(405, h, []byte(`{"code":"method_not_allowed"}`), false); got != `STATUS 405 Allow="GET" Retry-After="1" code=method_not_allowed members=code` {
		t.Errorf("header summary = %q", got)
	}
	if got := summary(200, json, []byte(`{"topics":["events"]}`), false); got != `STATUS 200 body={"topics":["events"]}` {
		t.Errorf("a 2xx JSON body = %q", got)
	}
}

func TestCanonBodyKeepsNamesAndMasksOnlyVolatileValues(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// the members come out sorted, white space is gone, a number keeps its digits
		{` {"token":"00ff","ttl_ms":30000,"offset":7,"lag":3,"protected":true}`, `{"lag":3,"offset":7,"protected":true,"token":"*","ttl_ms":30000}`},
		// a renamed member is a different line
		{`{"token":"00ff","ttl_millis":30000,"offset":7,"lag":3,"protected":true}`, `{"lag":3,"offset":7,"protected":true,"token":"*","ttl_millis":30000}`},
		// a volatile value is masked inside an array too, and a large number is not rounded
		{`{"streams":[{"id":"aa","hwm":18446744073709551615,"last_seen":1700000002,"gaps":[{"from":1,"to":2}]}]}`, `{"streams":[{"gaps":[{"from":1,"to":2}],"hwm":18446744073709551615,"id":"aa","last_seen":"*"}]}`},
		{`{"a":"<&>"}`, `{"a":"<&>"}`},
		{`{"a":1} {"a":2}`, `?`},
		{`not json`, `?`},
		{``, `?`},
	} {
		if got := canonBody([]byte(c.in)); got != c.want {
			t.Errorf("canonBody(%s) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestMemberNames(t *testing.T) {
	if got := memberNames([]byte(`{"version":1,"message":"m","code":"c"}`)); got != "code,message,version" {
		t.Errorf("memberNames = %q", got)
	}
	for _, in := range []string{`[]`, `null`, `x`, ``} {
		if got := memberNames([]byte(in)); got != "" {
			t.Errorf("memberNames(%q) = %q, want none", in, got)
		}
	}
}

func TestNormalizeMasksStreamsAndChecksLengths(t *testing.T) {
	now := time.Now().Unix()
	// SHA-256("abc") begins ba7816bf; SHA-256("") begins e3b0c442. "YWJj" is "abc" in base64.
	line := func(seq int, stream string, sseq, n int, payload string, sourceAt, at int64) string {
		return fmt.Sprintf(`{"seq":%d,"principal":"p","stream":"%s","stream_seq":%d,"len":%d,%s,"at":%d,"time":"t","source_at":%d}`+"\n",
			seq, stream, sseq, n, payload, at, sourceAt)
	}
	in := line(1, "aa", 1, 3, `"payload":"abc"`, 1700000000, now) +
		line(2, "bb", 1, 3, `"payload_b64":"YWJj"`, 1700000007, now-3600) + "\n" +
		line(3, "aa", 2, 0, `"payload":""`, now, now+60) +
		line(4, "aa", 3, 9, `"payload":"abc"`, 5, 5)
	want := `1 p S1 1 3 ba7816bf sat=1700000000 at=now keys=at,len,payload,principal,seq,source_at,stream,stream_seq,time lenok
2 p S2 1 3 ba7816bf sat=1700000007 at=now keys=at,len,payload_b64,principal,seq,source_at,stream,stream_seq,time lenok
3 p S1 2 0 e3b0c442 sat=now at=now keys=at,len,payload,principal,seq,source_at,stream,stream_seq,time lenok
4 p S1 3 9 ba7816bf sat=OUT(5) at=OUT(5) keys=at,len,payload,principal,seq,source_at,stream,stream_seq,time LEN-DISAGREES(3)
`
	var out strings.Builder
	if err := normalize(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Errorf("normalize =\n%s\nwant\n%s", out.String(), want)
	}
	if err := normalize(strings.NewReader("not json\n"), &out); err == nil {
		t.Error("a line that is not JSON was accepted")
	}
}

func TestTimeClass(t *testing.T) {
	now := time.Now().Unix()
	for _, c := range []struct {
		v    int64
		want string
	}{
		{1700000000, "1700000000"}, {1700000999, "1700000999"},
		{1700001000, "OUT(1700001000)"}, {1699999999, "OUT(1699999999)"},
		{now, "now"}, {now - 86000, "now"}, {now + 86000, "now"},
		{now - 90000, fmt.Sprintf("OUT(%d)", now-90000)},
		{now / 2, fmt.Sprintf("OUT(%d)", now/2)}, {now * 2, fmt.Sprintf("OUT(%d)", now*2)}, {0, "OUT(0)"},
	} {
		if got := timeClass(c.v); got != c.want {
			t.Errorf("timeClass(%d) = %s, want %s", c.v, got, c.want)
		}
	}
}
