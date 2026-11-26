package server

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// tableOf returns the topic's stream table as a checkpoint would hold it, with
// the times cleared: the live path stamps a stream with the relay's clock and a
// rebuild with the record's, which may be a second apart.
func tableOf(s *Server) []wire.Stream {
	t := s.topics[testTopic]
	t.mu.Lock()
	defer t.mu.Unlock()
	ck, _ := t.table.Snapshot(t.logID, t.tail, 0, 1<<62)
	for i := range ck.Streams {
		ck.Streams[i].LastSeen, ck.Streams[i].LastUsed = 0, 0
	}
	return ck.Streams
}

func checkpointPath(cfg Config) string {
	return filepath.Join(cfg.Root, stateDir, testTopic+".checkpoint")
}

// T7 (decision 6): whatever the checkpoint is (older than the head, missing,
// damaged, another log's, or ahead of the log), the stored marks and sequences
// after a restart are the ones the log gives. A checkpoint is never trusted
// beyond the log. What only a checkpoint keeps (the marks of use, the progress
// of expiry, a reset no record has followed) is not in question here.
func TestTheTableIsRebuiltFromTheLogWhateverTheCheckpointSays(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 10)
	mustAppend(t, s, "edge", sid(2), 1, 5)
	s.topics[testTopic].checkpoint()
	old, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatalf("no checkpoint after a checkpoint pass: %v", err)
	}
	if ck, err := wire.DecodeCheckpoint(old); err != nil || ck.CentralSeq != 15 || len(ck.Streams) != 2 {
		t.Fatalf("the first checkpoint: %+v, %v", ck, err)
	}
	mustAppend(t, s, "edge", sid(1), 11, 10)
	mustAppend(t, s, "web", sid(3), 7, 3)  // a gap from 1 to 6
	mustAppend(t, s, "edge", sid(2), 9, 1) // a gap from 6 to 8
	want := tableOf(s)
	logID := s.topics[testTopic].logID
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	final, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if ck, err := wire.DecodeCheckpoint(final); err != nil || ck.CentralSeq != 29 || ck.LogID != logID {
		t.Fatalf("the checkpoint written by Close: %+v, %v", ck, err)
	}

	forged := func(id [16]byte, central uint64) []byte {
		b, err := wire.AppendCheckpoint(nil, &wire.Checkpoint{LogID: id, CentralSeq: central, Streams: []wire.Stream{
			{Principal: "edge", ID: sid(1), HWM: 1 << 40, LastCentral: central},
		}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	damaged := bytes.Clone(final)
	damaged[len(damaged)/2] ^= 1
	for name, c := range map[string]struct {
		file    []byte
		warning string
	}{
		"the checkpoint Close wrote":    {final, ""},
		"a checkpoint older than head":  {old, ""},
		"no checkpoint":                 {nil, ""},
		"a damaged checkpoint":          {damaged, "checkpoint ignored"},
		"a truncated checkpoint":        {final[:len(final)-9], "checkpoint ignored"},
		"another log's checkpoint":      {forged([16]byte{1}, 20), "belongs to another log"},
		"a checkpoint ahead of the log": {forged(logID, 30), "ahead of the log"},
	} {
		if c.file == nil {
			os.Remove(checkpointPath(cfg))
		} else if err := os.WriteFile(checkpointPath(cfg), c.file, 0o600); err != nil {
			t.Fatal(err)
		}
		var logged bytes.Buffer
		cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
		s, err := New(cfg)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := os.Stat(checkpointPath(cfg)); strings.Contains(c.warning, "ahead") && !os.IsNotExist(err) {
			t.Errorf("%s: the checkpoint was left in place: %v", name, err)
		}
		if got := tableOf(s); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the table after the restart is\n%+v\nwant\n%+v", name, got, want)
		}
		if c.warning != "" && !strings.Contains(logged.String(), c.warning) {
			t.Errorf("%s: no %q warning in:\n%s", name, c.warning, logged.String())
		}
		if c.warning == "" && logged.Len() != 0 {
			t.Errorf("%s: logged:\n%s", name, logged.String())
		}
		if st := s.Stat().Topics[testTopic]; st.DedupIncomplete || st.Log.Head != 29 {
			t.Errorf("%s: stat %+v", name, st)
		}
		// Retries of everything are duplicates; nothing is stored twice.
		for _, a := range []wire.Ack{
			mustAppend(t, s, "edge", sid(1), 1, 20), mustAppend(t, s, "edge", sid(2), 1, 5),
			mustAppend(t, s, "edge", sid(2), 9, 1), mustAppend(t, s, "web", sid(3), 7, 3),
		} {
			if a.Accepted != 0 {
				t.Errorf("%s: a retry was stored again: %+v", name, a)
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if got := stored(t, cfg.Root); len(got["edge/01ee"]) != 20 || len(got["edge/02ee"]) != 6 || len(got["web/03ee"]) != 3 {
		t.Fatalf("stored after all restarts: %v", got)
	}
}

// T8 (decision 6): a rebuild that meets a gap in the log, because retention
// deleted records the checkpoint does not cover, warns, marks the topic
// dedup_incomplete, and starts. The mark survives a restart and ends after
// StreamTTL, when the lost streams would have been forgotten anyway.
func TestARebuildAcrossARetentionGapIsMarkedIncomplete(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096, MaxBytes: 8192}
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 10)
	s.topics[testTopic].checkpoint()
	early, err := os.ReadFile(checkpointPath(cfg))
	if err != nil {
		t.Fatal(err)
	}
	mustAppend(t, s, "edge", sid(2), 1, 3) // stored after the checkpoint, deleted before the restart
	for first := uint64(1); first < 2000; first += 100 {
		mustAppend(t, s, "web", sid(3), first, 100)
	}
	st := s.Stat().Topics[testTopic]
	if st.Log.First <= 14 {
		t.Fatalf("the cap deleted nothing: first retained %d", st.Log.First)
	}
	first := st.Log.First
	s.Close()
	if err := os.WriteFile(checkpointPath(cfg), early, 0o600); err != nil {
		t.Fatal(err)
	}

	var logged bytes.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s = start(t, cfg)
	if st := s.Stat().Topics[testTopic]; !st.DedupIncomplete || st.Streams != 2 {
		t.Fatalf("after a rebuild across the gap: %+v", st)
	}
	if !strings.Contains(logged.String(), "deduplication state is incomplete") || !strings.Contains(logged.String(), "from=11") {
		t.Fatalf("no warning naming the gap (first retained %d):\n%s", first, logged.String())
	}
	// The stream the checkpoint knew is still known; the stream in the gap is
	// not, and its retry is stored again: that is what the mark says.
	if ack := mustAppend(t, s, "edge", sid(1), 1, 10); ack.Duplicates != 10 {
		t.Fatalf("a stream from the checkpoint: %+v", ack)
	}
	if ack := mustAppend(t, s, "edge", sid(2), 1, 3); ack.Accepted != 3 {
		t.Fatalf("a stream lost in the gap: %+v", ack)
	}
	if ack := mustAppend(t, s, "web", sid(3), 1901, 100); ack.Duplicates != 100 {
		t.Fatalf("a stream whose last record survived: %+v", ack)
	}
	// The mark is in the checkpoint: it survives a clean restart.
	s.Close()
	s = start(t, cfg)
	if !s.Stat().Topics[testTopic].DedupIncomplete {
		t.Fatal("the mark did not survive a restart")
	}
	clock.Advance(int64(DefaultStreamTTL.Seconds()) - 1)
	if !s.Stat().Topics[testTopic].DedupIncomplete {
		t.Fatal("the mark ended before StreamTTL")
	}
	clock.Advance(1)
	if s.Stat().Topics[testTopic].DedupIncomplete {
		t.Fatal("the mark outlived StreamTTL")
	}
}

// A rebuild that meets a hole after it has folded records, inside one batch,
// keeps what it folded, resumes after the hole and says that the state is
// incomplete: a stream whose last record is in the hole is forgotten, and every
// other stream is known (decision 6). The hole is a sealed segment that is not
// the first, so the records before it are delivered by the same scan that
// meets it, and no checkpoint is there to cover them.
func TestARebuildThatMeetsAHoleAfterProgressKeepsWhatItFolded(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics[0].Log = quill.Config{Retention: -1, SegmentBytes: 4096}
	s := start(t, cfg)
	const streams, per = 6, 60
	for i := range streams {
		mustAppend(t, s, "edge", sid(byte(i+1)), 1, per) // stream i+1 holds records per*i+1 to per*(i+1)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	names, _ := filepath.Glob(filepath.Join(cfg.Root, testTopic, "*.log"))
	slices.Sort(names)
	if len(names) < 4 {
		t.Fatalf("the log has %d segments, want at least 4", len(names))
	}
	if err := os.Remove(names[1]); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checkpointPath(cfg)); err != nil {
		t.Fatal(err)
	}

	var logged bytes.Buffer
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s = start(t, cfg)
	st := s.Stat().Topics[testTopic]
	if len(st.Log.Holes) != 1 {
		t.Fatalf("holes %+v, want one", st.Log.Holes)
	}
	hole := st.Log.Holes[0]
	if hole.From <= per || hole.To >= streams*per {
		t.Fatalf("the hole %+v does not leave records of the first stream before it and of the last after it", hole)
	}
	if !st.DedupIncomplete {
		t.Fatalf("a rebuild across a hole is not marked incomplete: %+v", st)
	}
	if want := fmt.Sprintf("from=%d to=%d", hole.From, hole.To); !strings.Contains(logged.String(), "deduplication state is incomplete") || !strings.Contains(logged.String(), want) {
		t.Fatalf("no warning naming the hole, want %q in:\n%s", want, logged.String())
	}
	known := 0
	for i := range streams {
		last := uint64(per * (i + 1))
		kept := last < hole.From || last > hole.To
		ack := mustAppend(t, s, "edge", sid(byte(i+1)), 1, per)
		switch {
		case kept && ack.Duplicates != per:
			t.Errorf("stream %d, last record %d outside the hole %+v: %+v", i+1, last, hole, ack)
		case !kept && ack.Accepted != per:
			t.Errorf("stream %d, last record %d inside the hole %+v: %+v", i+1, last, hole, ack)
		}
		if kept {
			known++
		}
	}
	if known == 0 || known == streams {
		t.Fatalf("the hole %+v hid %d of %d streams: the test would prove nothing", hole, streams-known, streams)
	}
}

// A record in a topic's log that is not an envelope means the directory is not
// the relay's, or was written by a newer relay. New refuses it and says which
// record, and leaves the log closed.
func TestALogThatIsNotTheRelaysIsRefused(t *testing.T) {
	for name, payload := range map[string][]byte{
		"not an envelope":       []byte("plain record"),
		"a newer envelope":      {2, 1, 'a'},
		"an envelope cut short": {1, 1, 'a', 0, 0},
	} {
		cfg := testConfig(t)
		dir := filepath.Join(cfg.Root, testTopic)
		l, err := quill.Open(quill.Config{Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := l.Append(payload); err != nil {
			t.Fatal(err)
		}
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = New(cfg)
		if err == nil || !strings.Contains(err.Error(), "record 1 is not an envelope") {
			t.Fatalf("%s: New returned %v", name, err)
		}
		if l, err = quill.Open(quill.Config{Dir: dir}); err != nil {
			t.Fatalf("%s: the refused log was left locked: %v", name, err)
		}
		l.Close()
	}
}

// The checkpoint is written by rename, and a failure to write it costs a longer
// rebuild and, until the next write that succeeds, what only a checkpoint keeps
// (the marks of use, the progress of expiry, a reset no record has followed). It
// is a warning that Stat reports (decision 42), and it does not stop the relay.
func TestACheckpointThatCannotBeWrittenIsOnlyAWarning(t *testing.T) {
	var logged bytes.Buffer
	cfg := testConfig(t)
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	// A directory where the temporary file should go.
	if err := os.Mkdir(checkpointPath(cfg)+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	s.topics[testTopic].checkpoint()
	if !strings.Contains(logged.String(), "checkpoint not written") {
		t.Fatalf("no warning:\n%s", logged.String())
	}
	if _, err := os.Stat(checkpointPath(cfg)); !os.IsNotExist(err) {
		t.Fatalf("a checkpoint exists: %v", err)
	}
	mustAppend(t, s, "edge", sid(1), 4, 3)
	if err := s.Close(); err != nil {
		t.Fatalf("Close with an unwritable checkpoint: %v", err)
	}
	os.Remove(checkpointPath(cfg) + ".tmp")
	s = start(t, cfg)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 6); ack.Duplicates != 6 {
		t.Fatalf("after a restart with no checkpoint: %+v", ack)
	}
	// The next pass succeeds and leaves no temporary file.
	mustAppend(t, s, "edge", sid(1), 7, 1)
	s.topics[testTopic].checkpoint()
	entries, _ := os.ReadDir(filepath.Join(cfg.Root, stateDir))
	if len(entries) != 1 || entries[0].Name() != testTopic+".checkpoint" {
		t.Fatalf("state directory holds %v", entries)
	}
}

// close writes the topic's final checkpoint while the checkpointer, or a reset
// request, may still be writing one: Reload closes a removed topic with both
// possible. The two writers share one temporary name, so the final write has to
// wait its turn, or it renames a file the other writer has already renamed.
func TestCloseWritesItsCheckpointOnlyWhenTheCheckpointerIsDone(t *testing.T) {
	for i := range 40 {
		logged := new(keystest.Buffer)
		cfg := testConfig(t)
		cfg.Logger = slog.New(slog.NewTextHandler(logged, nil))
		s := start(t, cfg)
		mustAppend(t, s, "edge", sid(1), 1, 1)
		tp := s.topics[testTopic]
		// A table big enough that the checkpoint write takes a moment.
		tp.mu.Lock()
		for n := range 3000 {
			tp.table.Advance("edge", envelope.StreamID{byte(n), byte(n >> 8), 0xdd}, 1, 1, 1, 1700000000)
		}
		tp.dirty = true
		tp.mu.Unlock()

		var wg sync.WaitGroup
		var ckErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := tp.checkpointNow(); err != nil && !errors.Is(err, errReopening) {
				ckErr = err
			}
		}()
		go func() {
			defer wg.Done()
			if err := tp.close(); err != nil {
				t.Errorf("run %d: close: %v", i, err)
			}
		}()
		wg.Wait()
		if ckErr != nil {
			t.Fatalf("run %d: checkpointNow: %v", i, ckErr)
		}
		if strings.Contains(logged.String(), "checkpoint not written") {
			t.Fatalf("run %d: close lost its checkpoint to a concurrent writer:\n%s", i, logged.String())
		}
		if _, err := readCheckpoint(checkpointPath(cfg)); err != nil {
			t.Fatalf("run %d: the checkpoint left behind: %v", i, err)
		}
	}
}

// F25 (decision 42): a checkpoint that is ahead of the log is removed, and the
// removal must be made durable (the directory synced) before the log serves.
// After a power loss an unsynced removal can be undone; the checkpoint, valid
// again once the log had grown past it, would make the retries of records it
// never saw be dropped as duplicates. The call must come after the file is
// gone, and a failure of it must keep the log out of service.
func TestTheRemovalOfAnAheadCheckpointIsMadeDurable(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 10)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	logID := s.topics[testTopic].logID
	forged := func(id [16]byte, central uint64) []byte {
		b, err := wire.AppendCheckpoint(nil, &wire.Checkpoint{LogID: id, CentralSeq: central, Streams: []wire.Stream{
			{Principal: "edge", ID: sid(1), HWM: 1 << 40, LastCentral: central},
		}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if err := os.WriteFile(checkpointPath(cfg), forged(logID, 30), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls []string
	var goneAtTheCall []bool
	cfg.syncDir = func(dir string) error {
		_, err := os.Stat(checkpointPath(cfg))
		calls, goneAtTheCall = append(calls, dir), append(goneAtTheCall, os.IsNotExist(err))
		return nil
	}
	s = start(t, cfg)
	if want := filepath.Dir(checkpointPath(cfg)); len(calls) != 1 || calls[0] != want || !goneAtTheCall[0] {
		t.Fatalf("directory syncs: %v (checkpoint gone at the call: %v), want one of %s after the removal", calls, goneAtTheCall, want)
	}
	s.Close()

	// A checkpoint that is not ahead is not removed, so nothing is synced.
	calls = nil
	s = start(t, cfg)
	s.Close()
	if len(calls) != 0 {
		t.Errorf("a directory was synced without a removal: %v", calls)
	}

	// A sync that fails keeps the log out of service.
	boom := errors.New("injected directory fsync error")
	if err := os.WriteFile(checkpointPath(cfg), forged(logID, 30), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.syncDir = func(string) error { return boom }
	if s, err := New(cfg); err == nil {
		s.Close()
		t.Fatal("New served a log whose checkpoint removal was not made durable")
	} else if !errors.Is(err, boom) {
		t.Fatalf("New: %v, want the fsync error", err)
	}
}
