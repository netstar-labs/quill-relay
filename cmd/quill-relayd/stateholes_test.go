package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The state line of a topic carries its record count and its holes (A5-25): a
// topic whose log has a hole says which range, and one without says none.
func TestTheStateLineCarriesRecordsAndHoles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	cfg := quill.Config{Retention: -1, SegmentBytes: 4096}
	for _, name := range []string{"holey", "whole"} {
		c := cfg
		c.Dir = filepath.Join(root, name)
		l, err := quill.Open(c)
		if err != nil {
			t.Fatal(err)
		}
		body := make([]byte, 100)
		for i := range 180 {
			payload, err := envelope.Append(nil, &envelope.Envelope{Principal: "edge", StreamSeq: uint64(i) + 1, Payload: body})
			if err != nil {
				t.Fatal(err)
			}
			seq, err := l.Append(payload)
			if err != nil {
				t.Fatal(err)
			}
			if i%30 == 29 { // a flush each, so that the log rolls over its segments
				if err := l.Sync(context.Background(), seq); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
	}
	names, _ := filepath.Glob(filepath.Join(root, "holey", "*.log"))
	slices.Sort(names)
	if len(names) < 4 {
		t.Fatalf("the log has %d segments, want at least 4", len(names))
	}
	if err := os.Remove(names[1]); err != nil {
		t.Fatal(err)
	}
	s, err := server.New(server.Config{
		Root: root, Authenticator: anyoneHere{}, Authorizer: anyoneHere{},
		Topics: []server.Topic{{Name: "holey", Log: cfg}, {Name: "whole", Log: cfg}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	holes := s.Stat().Topics["holey"].Log.Holes
	if len(holes) != 1 {
		t.Fatalf("the opened log lists %d holes, want 1", len(holes))
	}
	var out keystest.Buffer
	logState(slog.New(slog.NewTextHandler(&out, nil)), s, "")
	lines := map[string]string{}
	for _, l := range strings.Split(out.String(), "\n") {
		for _, name := range []string{"holey", "whole"} {
			if strings.Contains(l, "topic="+name+" ") {
				lines[name] = l
			}
		}
	}
	want := fmt.Sprintf(" holes=%d-%d ", holes[0].From, holes[0].To)
	if !strings.Contains(lines["holey"], want) || !strings.Contains(lines["holey"], " records=") {
		t.Errorf("the state line of the topic with a hole has no %q and no records:\n%s", want, lines["holey"])
	}
	if !strings.Contains(lines["whole"], " holes=none ") || !strings.Contains(lines["whole"], " records=180 ") {
		t.Errorf("the state line of the topic without one has no holes=none and records=180:\n%s", lines["whole"])
	}
	if !strings.Contains(lines["whole"], " holes_unknown=false ") {
		t.Errorf("no holes_unknown=false:\n%s", lines["whole"])
	}
}
