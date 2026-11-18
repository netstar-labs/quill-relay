package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The configuration is decoded strictly and a release may add a field or tighten a rule, so a
// file written for one release can be refused by another, at start, in either direction. The
// user guide is where an operator learns in what order the binary and the file change; this
// holds that section to the points the order rests on.
func TestTheUserGuideSaysInWhatOrderToUpgradeAndGoBack(t *testing.T) {
	b, err := os.ReadFile("../../docs/userguide.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "\n### Upgrading and going back\n")
	if !ok {
		t.Fatal(`docs/userguide.md has no "Upgrading and going back" section`)
	}
	body, _, _ := strings.Cut(rest, "\n##")

	for _, p := range []struct{ what, pattern string }{
		{"the new binary's -check is run on the live file before the restart", `(?is)new (release|binary).{0,120}-check`},
		{"an older relay refuses a field it does not know", `(?is)older.{0,80}(unknown|does not know).{0,80}refus|refus.{0,120}(unknown|does not know)`},
		{"a newer relay can refuse a value an older one accepted", `(?is)(newer|tightened).{0,160}accepted`},
		{"going back puts the old configuration back before the old binary starts", `(?is)going back.{0,300}(configuration|file).{0,200}before`},
		{"the old binary's -check is run before it is started", `(?is)(older|old) (release|binary).{0,160}-check`},
		{"the section keeps the copy that going back needs", `(?is)cop(y|ies).{0,120}(running|current|before)`},
	} {
		if !regexp.MustCompile(p.pattern).MatchString(body) {
			t.Errorf("the section does not say that %s (pattern %q)", p.what, p.pattern)
		}
	}
}
