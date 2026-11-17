package main

import (
	"bytes"
	"context"
	"flag"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// section is the part of docs/reference.md under the "## name" heading.
func section(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/reference.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "\n## "+name+"\n")
	if !ok {
		t.Fatalf("docs/reference.md has no %q section", name)
	}
	body, _, _ := strings.Cut(rest, "\n## ")
	return body
}

// The reference's quill-relayd section is typed by hand, so it is held to the
// flags the program declares (each in the synopsis and in the usage line) and
// to the signals it handles (one row each).
func TestTheReferenceSaysWhatTheDaemonTakes(t *testing.T) {
	ref := section(t, "quill-relayd")
	fs := flag.NewFlagSet("quill-relayd", flag.ContinueOnError)
	declare(fs)
	var usage bytes.Buffer
	run(context.Background(), nil, &usage, nil, nil)
	synopsis, _, _ := strings.Cut(ref, "\n| Signal")
	fs.VisitAll(func(f *flag.Flag) {
		for what, text := range map[string]string{"the reference's synopsis": synopsis, "the usage line": usage.String()} {
			if !strings.Contains(text, "-"+f.Name+" ") && !strings.Contains(text, "-"+f.Name+"]") {
				t.Errorf("-%s is not in %s", f.Name, what)
			}
		}
	})

	name := func(s any) string {
		switch s {
		case os.Interrupt:
			return "SIGINT"
		case syscall.SIGTERM:
			return "SIGTERM"
		case syscall.SIGHUP:
			return "SIGHUP"
		case syscall.SIGUSR1:
			return "SIGUSR1"
		}
		t.Fatalf("signal %v is handled but this test has no name for it: teach it", s)
		return ""
	}
	var handled []string
	for _, s := range stopSignals {
		handled = append(handled, name(s))
	}
	handled = append(handled, name(reloadSignal), name(stateSignal))
	slices.Sort(handled)

	var documented []string
	_, table, _ := strings.Cut(ref, "\n| Signal")
	for _, line := range strings.Split(table, "\n") {
		if !strings.HasPrefix(line, "| `SIG") {
			continue
		}
		cell, _, _ := strings.Cut(strings.TrimPrefix(line, "| "), " |")
		for _, n := range strings.Split(cell, ", ") {
			documented = append(documented, strings.Trim(n, "`"))
		}
	}
	slices.Sort(documented)
	if !slices.Equal(handled, documented) {
		t.Errorf("the daemon handles %q; the reference's signal table has %q", handled, documented)
	}
}
