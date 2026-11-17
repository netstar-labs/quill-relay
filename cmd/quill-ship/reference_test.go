package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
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

// The reference's quill-ship section is typed by hand, so it is held to the
// flags the program declares: a row for each, the defaults as the program has
// them, and each flag in the synopsis and in the usage line.
func TestTheReferenceSaysWhatTheFlagsAre(t *testing.T) {
	ref := section(t, "quill-ship")
	fs := flag.NewFlagSet("quill-ship", flag.ContinueOnError)
	declare(fs)
	var declared, rows []string
	fs.VisitAll(func(f *flag.Flag) { declared = append(declared, f.Name) })
	for _, line := range strings.Split(ref, "\n") {
		if name, ok := strings.CutPrefix(line, "| `-"); ok {
			name, _, _ = strings.Cut(name, "`")
			rows = append(rows, name)
		}
	}
	slices.Sort(rows)
	if !slices.Equal(declared, rows) {
		t.Errorf("the reference's flag table has %q; the program declares %q", rows, declared)
	}
	var usage bytes.Buffer
	run(context.Background(), nil, nil, &usage)
	// The version verb is in both, and is no flag.
	if !strings.Contains(ref, "\nquill-ship version\n") || !strings.Contains(usage.String(), "quill-ship version") {
		t.Error("the reference's synopsis and the usage line must both show the version verb")
	}
	synopsis, _, _ := strings.Cut(ref, "| Flag")
	for _, name := range declared {
		for what, text := range map[string]string{"the reference's synopsis": synopsis, "the usage line": usage.String()} {
			if !strings.Contains(text, "-"+name+" ") && !strings.Contains(text, "-"+name+"]") {
				t.Errorf("-%s is not in %s", name, what)
			}
		}
	}
	// A default is in the row of its flag, in the words the reference uses:
	// a number of bytes as MiB, a name in backquotes.
	fs.VisitAll(func(f *flag.Flag) {
		if f.DefValue == "" {
			return
		}
		shown := "`" + f.DefValue + "`"
		if n, err := strconv.Atoi(f.DefValue); err == nil {
			if n%(1<<20) != 0 {
				t.Errorf("-%s defaults to %d, which this test cannot say in MiB: teach it", f.Name, n)
			}
			shown = fmt.Sprintf("(%d MiB)", n>>20)
		}
		for _, line := range strings.Split(ref, "\n") {
			if strings.HasPrefix(line, "| `-"+f.Name+"`") && !strings.Contains(line, shown) {
				t.Errorf("-%s defaults to %s; its row in the reference says %q", f.Name, f.DefValue, line)
			}
		}
	})
}
