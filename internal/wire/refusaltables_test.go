package wire

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tableRows returns the rows of the first Markdown table after the line that
// starts with heading in the document at docs/name, each row as its cells with
// the surrounding space trimmed, the header and the rule under it left out. The
// table ends at the first line that is not a row.
func tableRows(t *testing.T, name, heading string) [][]string {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(doc), "\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, heading) })
	if start < 0 {
		t.Fatalf("docs/%s has no line that starts %q", name, heading)
	}
	var rows [][]string
	inTable := false
	for _, l := range lines[start+1:] {
		if !strings.HasPrefix(l, "|") {
			if inTable {
				break
			}
			continue
		}
		inTable = true
		cells := strings.Split(strings.Trim(l, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		rows = append(rows, cells)
	}
	if len(rows) < 3 {
		t.Fatalf("docs/%s: the table after %q has %d lines, want a header, a rule and rows", name, heading, len(rows))
	}
	return rows[2:]
}

// backticked returns the text of each `code span` of a cell, in order.
func backticked(cell string) []string {
	var out []string
	for parts := strings.Split(cell, "`"); len(parts) >= 3; parts = parts[2:] {
		out = append(out, parts[1])
	}
	return out
}

// The user guide's table of refusals ("When something is refused") and the
// protocol's status table agree (A7 second reader, Y-103). They are two tables
// with two shapes: protocol.md's has a row for each (status, code) and the guide's
// a row for a status, with a code in front of its means only where the status
// alone does not say what to do. What they share is the status and the code,
// and that is what is compared:
//
//   - a (status, code) the guide names is a row of protocol.md's table;
//   - a code the guide's text names under a status is one that status has there;
//   - every status of protocol.md's table (but the 200) has a row in the guide;
//   - every (status, code) of protocol.md's table is covered in the guide, by a
//     row that names it or by a row of its status that names no code and so
//     speaks for them all.
//
// What it does not compare is advice: the guide's "Do" column is prose, and
// whether it says to retry is for a reader.
func TestTheUserGuidesRefusalTableAgreesWithTheProtocolsStatusTable(t *testing.T) {
	// protocol[status] is the codes the protocol's table gives that status.
	protocol := map[string][]string{}
	for _, row := range tableRows(t, "protocol.md", "### Status table") {
		if len(row) != 4 {
			t.Fatalf("docs/protocol.md status table: row %q has %d cells, want 4", row, len(row))
		}
		if row[0] == "200" {
			continue
		}
		codes := backticked(row[1])
		if len(codes) == 0 {
			t.Errorf("docs/protocol.md status table: the %s row names no code", row[0])
		}
		protocol[row[0]] = append(protocol[row[0]], codes...)
	}
	var protocolCodes []string
	for _, codes := range protocol {
		protocolCodes = append(protocolCodes, codes...)
	}
	// The table is read, not guessed at: 22 codes, as TestErrorCodeSpellingsAreFrozen
	// lists them. Fewer would mean this test reads a table that has changed shape.
	if len(protocolCodes) < 22 {
		t.Fatalf("read %d codes from docs/protocol.md's status table, want at least 22", len(protocolCodes))
	}

	// guideNamed[status] is the codes the guide names in a row's first cell;
	// guideBare is the statuses with a row that names none.
	guideNamed := map[string][]string{}
	guideBare := map[string]bool{}
	rows := tableRows(t, "userguide.md", "## When something is refused")
	if len(rows) < 15 {
		t.Fatalf("read %d rows from the user guide's refusal table, want at least 15", len(rows))
	}
	for _, row := range rows {
		if len(row) != 3 {
			t.Fatalf("docs/userguide.md refusal table: row %q has %d cells, want 3", row, len(row))
		}
		status, rest, _ := strings.Cut(row[0], " ")
		if _, known := protocol[status]; !known {
			t.Errorf("docs/userguide.md refusal table: the row %q has status %q, which docs/protocol.md's status table does not have", row[0], status)
			continue
		}
		// A code leads the first cell: "409 `lease_held`". Later spans in it
		// ("from `enrol`") are the caller's words, not codes.
		if strings.HasPrefix(rest, "`") {
			code := backticked(rest)[0]
			guideNamed[status] = append(guideNamed[status], code)
			if !slices.Contains(protocol[status], code) {
				t.Errorf("docs/userguide.md refusal table: %s `%s` is not a row of docs/protocol.md's status table (it has %s %v)", status, code, status, protocol[status])
			}
		} else {
			guideBare[status] = true
		}
		// A code the means column names is one the protocol gives this status.
		for _, span := range backticked(row[1]) {
			if slices.Contains(protocolCodes, span) && !slices.Contains(protocol[status], span) {
				t.Errorf("docs/userguide.md refusal table: the %s row says `%s`, which docs/protocol.md gives a status other than %s", status, span, status)
			}
		}
	}

	for status, codes := range protocol {
		if !guideBare[status] && len(guideNamed[status]) == 0 {
			t.Errorf("docs/userguide.md refusal table has no row for %s, which docs/protocol.md's status table has (%v)", status, codes)
			continue
		}
		for _, code := range codes {
			if !guideBare[status] && !slices.Contains(guideNamed[status], code) {
				t.Errorf("docs/userguide.md refusal table names %s %v and has no row of %s without a code, so %s `%s` of docs/protocol.md's status table is missing from it", status, guideNamed[status], status, status, code)
			}
		}
	}
}
