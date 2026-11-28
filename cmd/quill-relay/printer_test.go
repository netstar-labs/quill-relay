package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/netstar-labs/quill-relay/client"
)

// The text form of a record is what an operator reads with `read` or `tail`.
// A payload must not be able to make that line show less than it holds: a
// character that draws nothing is written as an escape, and so is every
// combining mark past the eighth in a row. The tests write characters by
// number, so that no invisible character sits in this source.

// payloadColumn prints one record in the text form and returns its payload
// column, with the newline removed.
func payloadColumn(t *testing.T, payload string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := (&printer{w: &buf}).print(client.Record{Principal: "p", Payload: []byte(payload)}); err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSuffix(buf.String(), "\n")
	cols := strings.Split(line, "\t")
	if len(cols) != 5 {
		t.Fatalf("%q has %d columns, not 5", line, len(cols))
	}
	return cols[4]
}

// The start of an escape as strconv writes it: a backslash and u, with four hex
// digits, up to U+FFFF; a backslash and U, with eight, above.
const (
	bsu = "\x5cu"
	bsU = "\x5cU"
)

// runes is the string of the code points given.
func runes(rs ...rune) string { return string(rs) }

// repeat is r written n times.
func repeat(r rune, n int) string { return strings.Repeat(string(r), n) }

func TestTextFormShowsWhatThePayloadHolds(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
		want    string
	}{
		{"two variation selectors", "ok" + runes(0xFE0F, 0xE0100), `"ok` + bsu + `fe0f` + bsU + `000e0100"`},
		{"fillers and the braille blank", runes(0x3164, 0xFFA0, 0x115F, 0x2800), `"` + bsu + `3164` + bsu + `ffa0` + bsu + `115f` + bsu + `2800"`},
		{"the combining grapheme joiner", "a" + runes(0x34F), `"a` + bsu + `034f"`},
		{"format characters stay escapes", runes(0x200B, 0x202E, 0xFEFF, 0xE0041), `"` + bsu + `200b` + bsu + `202e` + bsu + `feff` + bsU + `000e0041"`},
		{"two marks are under the cap", "ok" + runes(0xFE0F, 0xE0100, 0x3164, 0x2800, 0x301, 0x301), `"ok` + bsu + `fe0f` + bsU + `000e0100` + bsu + `3164` + bsu + `2800` + runes(0x301, 0x301) + `"`},
		{"eight marks are raw", "a" + repeat(0x301, 8), `"a` + repeat(0x301, 8) + `"`},
		{"ten marks: eight raw, two escapes", "a" + repeat(0x301, 10), `"a` + repeat(0x301, 8) + bsu + `0301` + bsu + `0301"`},
		{"the cap is per run", "a" + repeat(0x301, 8) + "b" + repeat(0x301, 8), `"a` + repeat(0x301, 8) + "b" + repeat(0x301, 8) + `"`},
		{"enclosing marks count", "a" + repeat(0x20DD, 9), `"a` + repeat(0x20DD, 8) + bsu + `20dd"`},
		{"an escape ends a run", "a" + repeat(0x301, 8) + runes(0xFE0F) + repeat(0x301, 8), `"a` + repeat(0x301, 8) + bsu + `fe0f` + repeat(0x301, 8) + `"`},
		{"accented Latin is as it is", runes('c', 'a', 'f', 0xE9), runes('"', 'c', 'a', 'f', 0xE9, '"')},
		{"Japanese is as it is", runes(0x65E5, 0x672C), runes('"', 0x65E5, 0x672C, '"')},
		{"an emoji is as it is", runes(0x1F642), runes('"', 0x1F642, '"')},
		{"e and an acute accent are as they are", runes('e', 0x301), runes('"', 'e', 0x301, '"')},
		{"a quote and a backslash", `a"b\c`, `"a\"b\\c"`},
		{"a tab and a newline", "a\tb\n", `"a\tb\n"`},
		{"the empty payload", "", `""`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := payloadColumn(t, tc.payload)
			if got != tc.want {
				t.Fatalf("payload %q printed as %s, want %s", tc.payload, got, tc.want)
			}
		})
	}
}

func TestTextFormEscapesEveryInvisibleCharacter(t *testing.T) {
	// The characters that draw nothing and are not format characters, by hand.
	invisible := []struct{ lo, hi rune }{
		{0x034F, 0x034F}, {0x115F, 0x1160}, {0x17B4, 0x17B5}, {0x180B, 0x180D}, {0x180F, 0x180F},
		{0x2800, 0x2800}, {0x3164, 0x3164}, {0xFE00, 0xFE0F}, {0xFFA0, 0xFFA0}, {0xE0100, 0xE01EF},
	}
	var buf bytes.Buffer
	p := &printer{w: &buf}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		buf.Reset()
		if err := p.print(client.Record{Principal: "p", Payload: []byte("x" + string(r) + "y")}); err != nil {
			t.Fatal(err)
		}
		col := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\t")[4]
		if got, err := strconv.Unquote(col); err != nil || got != "x"+string(r)+"y" {
			t.Errorf("%U: %s unquotes to %q, %v", r, col, got, err)
		}
		if !strings.Contains(col, string(r)) {
			continue // written as an escape
		}
		bad := unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) || unicode.Is(unicode.Zs, r) && r != ' '
		for _, rg := range invisible {
			bad = bad || r >= rg.lo && r <= rg.hi
		}
		if bad {
			t.Errorf("%U is printed raw: %s", r, col)
		}
	}
}

// The JSON form is ASCII only and has no raw control character, DEL (0x7f) among
// them: the characters either side of it are the last plain one (0x7e) and the first
// escaped one (0x80). A payload with a raw DEL is valid JSON, but it reaches a
// terminal as a control character when the output is read there.
func TestJSONFormEscapesEveryControlCharacterAndOnlyThose(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
		want    string
	}{
		{"the last control character below space", "a\x1fb", `"a\u001fb"`},
		{"space is plain", "a b", `"a b"`},
		{"tilde, the last plain character", "a~b", `"a~b"`},
		{"DEL is escaped", "a\x7fb", `"a\u007fb"`},
		{"DEL at the end of the payload", "ab\x7f", `"ab\u007f"`},
		{"the first character past DEL", "a" + runes(0x80) + "b", `"a\u0080b"`},
		{"tilde, DEL and a Latin letter", "~\x7f" + runes(0xE9), `"~` + bsu + `007f` + bsu + `00e9"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			rec := client.Record{Principal: "p", Payload: []byte(tc.payload)}
			if err := (&printer{w: &buf, json: true}).print(rec); err != nil {
				t.Fatal(err)
			}
			line := buf.String()
			if want := `,"payload":` + tc.want + "}\n"; !strings.HasSuffix(line, want) {
				t.Fatalf("payload %q printed as %q, want it to end with %s", tc.payload, line, want)
			}
			for i := range len(line) - 1 { // the last byte is the newline
				if c := line[i]; c < 0x20 || c > 0x7e {
					t.Fatalf("the line has the byte %#x at %d: %q", c, i, line)
				}
			}
		})
	}
}
