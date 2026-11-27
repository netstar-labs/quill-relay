package main

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// T2: printable and printableLines write text a relay chose, which is never to be
// trusted with the operator's terminal. Whatever the bytes, the output is UTF-8
// that holds no control character, no format character and no line or paragraph
// separator (the three of which a terminal acts on, or an operator misreads), and
// printing it again changes nothing. printableLines keeps every newline and is
// printable on each line; printable itself writes a newline as an escape.
//
// The assertion that no invisible character is written as it is waits for the L2-45 fix.
func FuzzPrintable(f *testing.F) {
	for _, s := range []string{
		"", "events-2_x", "café über", "日本語", "a\ufffdb", "a\u00a0b",
		"a\x1b[2Jb", "a\nb", "a\tb", "a\x7fb", "a\xffb", "a\xc0b", "a\xe6\x97",
		"a\u0085b", "a\u2028b", "a\u2029b", "a\u202eb", "a\u200bb", `a\x1bb`, `\`,
		"one\ntwo\x1b\n\nthree", "\n", "\n\n", "a\r\nb", "\U0001f600", "\U000e0001",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		p := printable(s)
		if bad := unsafeRune(p, false); bad != "" {
			t.Fatalf("printable(%q) = %q: %s", s, p, bad)
		}
		if again := printable(p); again != p {
			t.Fatalf("printable(%q) = %q, printed again %q", s, p, again)
		}

		pl := printableLines(s)
		if bad := unsafeRune(pl, true); bad != "" {
			t.Fatalf("printableLines(%q) = %q: %s", s, pl, bad)
		}
		if again := printableLines(pl); again != pl {
			t.Fatalf("printableLines(%q) = %q, printed again %q", s, pl, again)
		}
		in, out := strings.Split(s, "\n"), strings.Split(pl, "\n")
		if len(in) != len(out) {
			t.Fatalf("printableLines(%q) = %q: %d lines from %d", s, pl, len(out), len(in))
		}
		for i := range in {
			if want := printable(in[i]); out[i] != want {
				t.Fatalf("printableLines(%q) line %d = %q, printable of it is %q", s, i, out[i], want)
			}
		}
	})
}

// unsafeRune says what is wrong with s, or "" if it is valid UTF-8 with no
// control character, format character or line or paragraph separator, other than
// newlines when newlines is true.
func unsafeRune(s string, newlines bool) string {
	if !utf8.ValidString(s) {
		return "not valid UTF-8"
	}
	for _, r := range s {
		switch {
		case r == '\n' && newlines:
		case unicode.IsControl(r):
			return "a control character is written as it is"
		case unicode.Is(unicode.Cf, r), unicode.Is(unicode.Zl, r), unicode.Is(unicode.Zp, r):
			return "a format character or separator is written as it is"
		}
	}
	return ""
}
