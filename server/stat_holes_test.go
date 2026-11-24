package server

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A5-25: a segment that vanishes under a running relay is a 416 gap to every
// read of it, and the relay's own answers said nothing of it until a restart:
// the refusal line had no range, stat kept the old count and no hole, and the
// restart that finally saw it logged only that it served. The log's own list of
// holes is read once, at open, so the first read that meets a gap marks the
// topic, and stat says that its holes are unknown.
func TestAHoleThatAppearsUnderARunningRelayIsSaidInTheLogAndInStat(t *testing.T) {
	logged := &keystest.Buffer{}
	cfg := testConfig(t)
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096}
	cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
	s := start(t, cfg)
	ts := serveHandler(t, s)
	payload := make([]byte, 100)
	for i := range 6 {
		body := wire.AppendRequestHeader(nil, sid(1), uint64(i)*30+1, 30)
		for range 30 {
			body = wire.AppendRequestRecord(body, 0, payload)
		}
		if a := post(t, ts, "edge", body); a.status != 200 {
			t.Fatalf("append %d: %d %s", i, a.status, a.err.Code)
		}
	}
	if m := statMembers(t, s); m["holes_unknown"] != nil || m["holes"] != nil {
		t.Fatalf("a topic with no hole answers stat %v", m)
	}

	// A sealed segment that is not the first one vanishes under the running relay.
	names, _ := filepath.Glob(filepath.Join(cfg.Root, testTopic, "*.log"))
	slices.Sort(names)
	if len(names) < 4 {
		t.Fatalf("the log has %d segments, want at least 4", len(names))
	}
	if err := os.Remove(names[1]); err != nil {
		t.Fatal(err)
	}

	// Read on until a read meets the gap; the answer says the range.
	var gap wire.ErrorBody
	for from := 1; gap.Code == "" && from <= 180; from++ {
		status, _, out := rawCall(t, ts, "GET", base+fmt.Sprintf("/records?from=%d", from), "edge", "", nil)
		if status == 416 {
			gap, _ = wire.DecodeError(out)
		}
	}
	if gap.Code != wire.CodeGap || gap.From == 0 || gap.To < gap.From {
		t.Fatalf("no read met the gap: %+v", gap)
	}
	lines := linesOf(logged, "request refused", "kind=gap")
	if len(lines) != 1 {
		t.Fatalf("want one gap refusal line, got %d:\n%s", len(lines), logged.String())
	}
	for _, w := range []string{fmt.Sprintf(" from=%d ", gap.From), fmt.Sprintf(" to=%d ", gap.To)} {
		if !strings.Contains(lines[0]+" ", w) {
			t.Errorf("the gap refusal line does not carry %q:\n%s", w, lines[0])
		}
	}

	// stat says that its holes are unknown, which the log's own list is not able to.
	if m := statMembers(t, s); m["holes_unknown"] != true {
		t.Errorf("after a read met a gap, stat answers %v", m)
	}
	if !s.Stat().Topics[testTopic].HolesUnknown {
		t.Errorf("Stat has no HolesUnknown after a read met a gap")
	}
	s.Close()

	// The restart that finds the hole says so, one Warn for it, and knows it.
	logged.Reset()
	s2 := start(t, cfg)
	got := linesOf(logged, "level=WARN", "topic="+testTopic, "from="+fmt.Sprint(gap.From), "to="+fmt.Sprint(gap.To), "hole")
	if len(got) != 1 {
		t.Errorf("the restart logged %d hole lines, want one with the range %d to %d:\n%s", len(got), gap.From, gap.To, logged.String())
	}
	m := statMembers(t, s2)
	if m["holes_unknown"] != nil {
		t.Errorf("a restart knows its holes and stat still says they are unknown: %v", m)
	}
	if h, _ := m["holes"].([]any); len(h) != 1 {
		t.Errorf("stat after the restart has holes %v", m["holes"])
	}
	// A read of a hole the log lists says nothing new: stat lists it already.
	if status, _, _ := rawCall(t, serveHandler(t, s2), "GET", base+fmt.Sprintf("/records?from=%d", gap.From), "edge", "", nil); status != 416 {
		t.Fatalf("a read into the listed hole: %d", status)
	}
	if m := statMembers(t, s2); m["holes_unknown"] != nil {
		t.Errorf("a read of a hole the log lists marked the topic: %v", m)
	}
}

// A5-25: quill raises the same refusal for a read below the first retained
// sequence, which is retention and no hole, so a reader that starts at 1 on a
// log that expired its prefix must not make stat say that the holes are unknown.
// Neither must a consumer that fell below first.
func TestAReadBelowTheFirstRetainedRecordDoesNotMarkTheHolesUnknown(t *testing.T) {
	for _, c := range []struct {
		row      string
		consumer bool
	}{
		{"a reader from 1", false},
		{"a consumer below first", true},
	} {
		t.Run(c.row, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 8192}
			s := start(t, cfg)
			ts := serveHandler(t, s)
			path, lease := base+"/records?from=1", ""
			if c.consumer {
				get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/billing", "edge", "", wire.RegisterRequest{})
				path, lease = path+"&consumer=billing", takeLease(t, ts, "edge", "billing", wire.LeaseRequest{}).Token
			}
			for i := range 3 { // 300 records of 100 bytes: the size cap deletes the oldest segments
				mustAppend(t, s, "edge", sid(1), uint64(i)*100+1, 100)
			}
			st := s.Stat().Topics[testTopic].Log
			if st.First <= 1 || len(st.Holes) != 0 {
				t.Fatalf("want a log that expired a prefix and has no hole: first %d, holes %v", st.First, st.Holes)
			}
			status, _, out := rawCall(t, ts, "GET", path, "edge", lease, nil)
			if e, _ := wire.DecodeError(out); status != 416 || e.Code != wire.CodeGap || e.From != 1 || e.To != st.First-1 {
				t.Fatalf("%d %s, want 416 gap from 1 to %d", status, out, st.First-1)
			}
			if m := statMembers(t, s); m["holes_unknown"] != nil {
				t.Errorf("retention expired a prefix, nothing was lost, and stat says %v", m)
			}
			if s.Stat().Topics[testTopic].HolesUnknown {
				t.Errorf("Stat has HolesUnknown for a gap that retention made")
			}
		})
	}
}
