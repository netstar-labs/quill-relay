package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// A process on the relay host that opens a topic's log with quill never meets the relay, so
// the access file does not apply to it. The guide and the scope offer that path as a way to
// read a topic; an operator who gives another account a shell on the host has to be told
// what keeps that account out. This holds both passages to the points the boundary rests on.
func TestTheDocumentsSayThatReadingATopicOnTheHostIsOutsideTheAccessFile(t *testing.T) {
	for _, d := range []struct{ file, start, end string }{
		{"../../docs/userguide.md", "**On the relay host**, a process may read a topic directly", "\n## "},
		{"../../docs/design/scope.md", "**Envelope (", "\n**"},
	} {
		b, err := os.ReadFile(d.file)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, ok := strings.Cut(string(b), d.start)
		if !ok {
			t.Fatalf("%s has no passage that starts %q", d.file, d.start)
		}
		body, _, _ := strings.Cut(rest, d.end)
		for _, p := range []struct{ what, pattern string }{
			{"the access file does not apply to it", `(?is)(outside|not (govern|apply|check)|does not (govern|apply)|never).{0,80}access file|access file.{0,80}(does not|do not|never|not) (govern|apply|check|cover)`},
			{"it sees every principal's records", `(?is)every principal`},
			{"the operating system's modes are what keep other accounts out", `(?is)(mode|permission).{0,160}(root|topic)\b.{0,40}director`},
		} {
			if !regexp.MustCompile(p.pattern).MatchString(body) {
				t.Errorf("%s: the passage does not say that %s (pattern %q)", d.file, p.what, p.pattern)
			}
		}
	}
}
