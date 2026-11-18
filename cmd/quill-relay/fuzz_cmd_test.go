package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// T2: what the command line takes from a person, a pipe or a log before it does
// anything on the network.
//
// FuzzEnrolToken: 'enrol' takes its token from argv or, given "-", from the first
// line of stdin (at most 4096 bytes). It never panics, and a token that is not one
// is a failed run that has made no key file. A token that parses is not run: it
// would go on to the network (enrol has no seam before it), and ParseToken, which
// decides it, has its own target. The run is given a context that is already done,
// so that no input can reach a relay in any case.
//
// FuzzPrintRecord: what 'read' and 'tail' write of a record is one line of text a
// terminal can be shown, whatever the payload holds, and the payload can be had
// back from it.

func FuzzEnrolToken(f *testing.F) {
	valid := keys.Token{Addr: "relay.example:7443", Pin: keys.ID{9}}.String()
	f.Add(valid, []byte(nil), false)
	f.Add("-", []byte(valid+"\n"), true)
	f.Add("-", []byte("  "+valid+"  \r\nsecond line"), true)
	f.Add("-", []byte(strings.Repeat("a", 5000)), true)
	f.Add("-", []byte(nil), true)
	f.Add("", []byte(nil), false)
	f.Add("qre1_", []byte(nil), false)
	f.Add("qre1_AAAA", []byte(nil), false)
	f.Add("--out=x", []byte(nil), false)
	f.Add("-x", []byte(nil), false)
	f.Add(valid[:len(valid)-1], []byte(nil), false)
	f.Add("-", []byte("\xff\xfe\n"), true)

	dir := f.TempDir()
	out := filepath.Join(dir, "key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f.Fuzz(func(t *testing.T, arg string, stdin []byte, fromStdin bool) {
		if fromStdin {
			arg = "-"
		}
		// What the token is, by a second reading of the verb's rules.
		token := arg
		if arg == "-" {
			in := stdin[:min(len(stdin), 4096)]
			if i := bytes.IndexByte(in, '\n'); i >= 0 {
				in = in[:i+1]
			}
			token = strings.TrimSpace(string(in))
		}
		if _, err := keys.ParseToken(token); err == nil {
			return
		}
		os.Remove(out)
		var stdout, stderr bytes.Buffer
		if code := run(ctx, []string{"enrol", "-out", out, arg}, bytes.NewReader(stdin), &stdout, &stderr); code == exitOK {
			t.Fatalf("enrol of %q (stdin %q) succeeded: %s", arg, stdin, stdout.String())
		}
		if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("enrol of %q (stdin %q) failed and left a key file (%v)", arg, stdin, err)
		}
	})
}

func FuzzPrintRecord(f *testing.F) {
	f.Add("edge-07", []byte("hello"), int64(1700000000), uint64(1), true)
	f.Add("edge-07", []byte("hello\x1b[31m\"\\\n\t"), int64(1700000000), uint64(300), false)
	f.Add("a", []byte("\u202e\u0085\u2028 \U0001F600"), int64(-1), uint64(1<<63), true)
	f.Add("a", []byte("\xff\xfe"), int64(1<<62), uint64(0), false)
	f.Add("a", []byte("\xed\xa0\x80"), int64(-1<<62), uint64(1), true)
	f.Add("a", []byte(nil), int64(0), uint64(0), true)
	f.Fuzz(func(t *testing.T, principal string, payload []byte, at int64, seq uint64, asJSON bool) {
		if !codec.ValidName(principal) {
			return // the envelope decoder has already refused any other
		}
		r := client.Record{Seq: seq, At: at, Principal: principal, StreamID: envelope.StreamID{1, 2, 3, 4}, StreamSeq: seq ^ 5, SourceAt: -at, Payload: payload}
		var buf bytes.Buffer
		if err := (&printer{w: &buf, json: asJSON}).print(r); err != nil {
			t.Fatal(err)
		}
		line := buf.String()
		if !strings.HasSuffix(line, "\n") || strings.Count(line, "\n") != 1 || !utf8.ValidString(line) {
			t.Fatalf("a record printed as %q: not exactly one line of valid text", line)
		}
		for _, c := range strings.TrimSuffix(line, "\n") {
			if unicode.IsControl(c) && c != '\t' || c == '\u2028' || c == '\u2029' || unicode.Is(unicode.Cf, c) || !asJSON && c > 0x7f && invisible(c) {
				t.Fatalf("a record printed as %q: it holds the control, format or invisible character %U", line, c)
			}
		}
		if asJSON {
			if strings.ContainsFunc(line, func(c rune) bool { return c > 0x7e }) {
				t.Fatalf("the JSON form is not ASCII: %q", line)
			}
			d := jsontext.NewDecoder(strings.NewReader(line))
			if _, err := d.ReadValue(); err != nil {
				t.Fatalf("not JSON: %q: %v", line, err)
			}
			if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
				t.Fatalf("something after the object in %q", line)
			}
			var got struct {
				Seq       uint64  `json:"seq"`
				At        int64   `json:"at"`
				Len       int     `json:"len"`
				Principal string  `json:"principal"`
				Stream    string  `json:"stream"`
				StreamSeq uint64  `json:"stream_seq"`
				SourceAt  int64   `json:"source_at"`
				Payload   *string `json:"payload"`
				PayloadB  *string `json:"payload_b64"`
			}
			if err := json.Unmarshal([]byte(line), &got); err != nil {
				t.Fatalf("%q: %v", line, err)
			}
			var back []byte
			switch {
			case got.Payload != nil && got.PayloadB == nil:
				back = []byte(*got.Payload)
				if !utf8.Valid(payload) {
					t.Fatalf("a payload that is not text was printed as text: %q", line)
				}
			case got.PayloadB != nil && got.Payload == nil:
				var err error
				if back, err = base64.StdEncoding.DecodeString(*got.PayloadB); err != nil {
					t.Fatalf("%q: %v", line, err)
				}
			default:
				t.Fatalf("not exactly one of payload and payload_b64: %q", line)
			}
			if !bytes.Equal(back, payload) || got.Len != len(payload) || got.Seq != seq || got.At != at || got.SourceAt != -at ||
				got.Principal != principal || got.Stream != hex.EncodeToString(r.StreamID[:]) || got.StreamSeq != r.StreamSeq {
				t.Fatalf("%q is not the record %+v", line, r)
			}
			return
		}
		cols := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(cols) != 5 || cols[0] != strconv.FormatUint(seq, 10) || cols[2] != principal {
			t.Fatalf("the text form %q has the wrong columns", line)
		}
		var back []byte
		if rest, ok := strings.CutPrefix(cols[4], "b64:"); ok && !utf8.Valid(payload) {
			var err error
			if back, err = base64.StdEncoding.DecodeString(rest); err != nil {
				t.Fatalf("%q: %v", line, err)
			}
		} else {
			s, err := strconv.Unquote(cols[4])
			if err != nil || !utf8.Valid(payload) {
				t.Fatalf("the payload column %q of %q: %v", cols[4], line, err)
			}
			back = []byte(s)
		}
		if !bytes.Equal(back, payload) {
			t.Fatalf("%q does not give back the payload %q", line, payload)
		}
	})
}
