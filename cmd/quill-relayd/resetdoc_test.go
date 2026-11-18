package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// A reset that no record has followed lives only in the checkpoint (decision 34), so an older
// relay, which does not read the newer checkpoint, folds the log and the reset is undone; so is
// any reset after a checkpoint that is lost. What an operator does about it depends on who sends:
// a shipper started after going back stops, one that kept running may not, and a direct sender
// has to ask. The user guide is where the operator learns this, and one sentence that reassures
// wrongly is worse than none, so this holds the passage to each point it rests on.
func TestTheUserGuideSaysWhatGoingBackLosesOfAReset(t *testing.T) {
	b, err := os.ReadFile("../../docs/userguide.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "\n### What the relay remembers about a stream\n")
	if !ok {
		t.Fatal(`docs/userguide.md has no "What the relay remembers about a stream" section`)
	}
	section, _, _ := strings.Cut(rest, "\n### ")
	_, bullet, ok := strings.Cut(section, "- A relay reads the checkpoints of the earlier relay versions.")
	if !ok {
		t.Fatal(`the section has no bullet on the checkpoints of the earlier relay versions`)
	}
	body, _, _ := strings.Cut(bullet, "\n- ")
	body = strings.Join(strings.Fields(body), " ") // the guide wraps its lines

	for _, p := range []struct{ what, pattern string }{
		{"the older relay rebuilds the topic and forgets what retention deleted", `(?is)whole log.{0,200}retention has deleted is forgotten`},
		{"a reset that no record has followed is undone by going back", `(?is)reset that no record has yet followed.{0,200}going back undoes it`},
		{"the mark returns to the one the log shows", `(?is)mark returns to the one the log shows`},
		{"the reset count returns to the resets the log shows", `(?is)reset count to the resets the log shows`},
		{"the last use becomes the time of the last record", `(?is)last use to the time of its last record`},
		{"records under the reset's numbering are acknowledged as duplicates and not stored", `(?is)acknowledged as duplicates and are not stored`},
		{"a reset that a record has followed is kept", `(?is)reset that a record has followed is in the log and is kept`},
		{"a lost or unreadable checkpoint does the same on any version", `(?is)lost or unreadable checkpoint does the same on any version`},
		{"a shipper started after going back stops, and why", `(?is)started after going back.{0,200}stops.{0,200}(mark is above its head|record at the mark)`},
		{"a shipper that kept running stops only while its head is below the mark", `(?is)keeps running across the going back stops only.{0,200}head is still below the mark`},
		{"once the head is past the mark it drops the records without stopping", `(?is)once the head has passed it.{0,200}duplicates without stopping`},
		{"a restart after the drop does not stop either", `(?is)restart.{0,120}(does not stop|will not stop|finds nothing)`},
		{"shippers are stopped before the relay goes back", `(?is)stop every shipper of the topic.{0,200}before the relay goes back`},
		{"the progress line's duplicates count, per process", `(?is)duplicates.{0,40}progress line.{0,200}per process`},
		{"what was dropped is brought back by a new reset and a restart, with a double store", `(?is)quill-relay reset.{0,300}ships again.{0,300}twice`},
		{"a direct sender asks for the stream's state first", `(?is)client\.Stream\.State.{0,200}before it sends`},
		{"a direct sender resets again if the mark is above where it sends from", `(?is)reset the stream again`},
	} {
		if !regexp.MustCompile(p.pattern).MatchString(body) {
			t.Errorf("the bullet does not say that %s (pattern %q)", p.what, p.pattern)
		}
	}
	for _, bad := range []string{
		"as for any rewind",
		"are not brought back by a new reset",
	} {
		if strings.Contains(body, bad) {
			t.Errorf("the bullet says %q, which a run of the scenario shows to be false", bad)
		}
	}
}
