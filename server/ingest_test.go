package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func TestAppendStoresAcknowledgesAndCountsGaps(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 3); ack != (wire.Ack{Accepted: 3, FirstCentral: 1, LastCentral: 3, HWM: 3}) {
		t.Fatalf("first request: %+v", ack)
	}
	// Overlap: 2 and 3 are duplicates, 4 and 5 are new.
	if ack := mustAppend(t, s, "edge", sid(1), 2, 4); ack != (wire.Ack{Accepted: 2, Duplicates: 2, FirstCentral: 4, LastCentral: 5, HWM: 5}) {
		t.Fatalf("overlapping request: %+v", ack)
	}
	// A jump: 6 to 9 were never sent.
	if ack := mustAppend(t, s, "edge", sid(1), 10, 1); ack != (wire.Ack{Accepted: 1, Gap: 4, FirstCentral: 6, LastCentral: 6, HWM: 10}) {
		t.Fatalf("request after a jump: %+v", ack)
	}
	// An old request again: all duplicates, and the mark is the stream's, not the request's.
	if ack := mustAppend(t, s, "edge", sid(1), 1, 3); ack != (wire.Ack{Duplicates: 3, HWM: 10}) {
		t.Fatalf("old request: %+v", ack)
	}
	// The same stream ID under another principal is another stream.
	if ack := mustAppend(t, s, "web", sid(1), 1, 1); ack.Accepted != 1 || ack.FirstCentral != 7 {
		t.Fatalf("another principal: %+v", ack)
	}
	if _, err := s.append(context.Background(), "edge", noAddr, "nope", request(t, sid(1), 1, 1)); !errors.Is(err, errUnknownTopic) {
		t.Fatalf("unknown topic: %v", err)
	}
	st := s.Stat().Topics[testTopic]
	if st.Streams != 2 || st.Log.Head != 7 || st.Reopening || st.DedupIncomplete {
		t.Fatalf("stat: %+v", st)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 11, 1)); !errors.Is(err, errClosed) {
		t.Fatalf("append after Close: %v", err)
	}
	got := stored(t, cfg.Root)
	if seqs := got["edge/01ee"]; fmt.Sprint(seqs) != "[1 2 3 4 5 10]" {
		t.Fatalf("stored for edge: %v", seqs)
	}
	wantOnce(t, got, "web", sid(1), 1)
}

// T4 (G2, decision 7): the same request sent again, one after the other and
// sixteen at once, stores each record exactly once, and every sender is
// acknowledged.
func TestDuplicateRequestsAreStoredOnce(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	for range 3 {
		mustAppend(t, s, "edge", sid(1), 1, 50)
	}
	const senders, rounds, batch = 16, 20, 25
	for round := range rounds {
		var wg sync.WaitGroup
		acks := make([]wire.Ack, senders)
		for i := range senders {
			wg.Go(func() { acks[i] = mustAppend(t, s, "edge", sid(2), uint64(round*batch+1), batch) })
		}
		wg.Wait()
		accepted := 0
		for _, a := range acks {
			if a.Accepted+a.Duplicates != batch || a.HWM != uint64((round+1)*batch) {
				t.Fatalf("round %d: ack %+v", round, a)
			}
			accepted += int(a.Accepted)
		}
		if accepted != batch {
			t.Fatalf("round %d: %d records accepted across %d identical requests, want %d", round, accepted, senders, batch)
		}
	}
	s.Close()
	got := stored(t, cfg.Root)
	wantOnce(t, got, "edge", sid(1), 50)
	wantOnce(t, got, "edge", sid(2), rounds*batch)
}

// A request is split into as many quill batches as the topic's MaxBatchBytes
// needs, and its central sequences stay consecutive.
func TestALargeRequestIsStoredInSeveralBatches(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics[0].Log.MaxBatchBytes = 1024
	s := start(t, cfg)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 500); ack != (wire.Ack{Accepted: 500, FirstCentral: 1, LastCentral: 500, HWM: 500}) {
		t.Fatalf("ack %+v", ack)
	}
	s.Close()
	wantOnce(t, stored(t, cfg.Root), "edge", sid(1), 500)
}

// A record that cannot fit the topic's log is refused before anything of the
// request is stored, and as the client's error.
func TestARecordTooLargeForTheTopicIsRefusedWhole(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics[0].Log.MaxPayloadBytes = 256
	cfg.Topics[0].Log.MaxBatchBytes = 64 // every record is a batch of its own: the first two would be stored before the third is met
	s := start(t, cfg)
	b := wire.AppendRequestHeader(nil, sid(1), 1, 3)
	b = wire.AppendRequestRecord(b, 0, payloadFor(sid(1), 1))
	b = wire.AppendRequestRecord(b, 0, payloadFor(sid(1), 2))
	b = wire.AppendRequestRecord(b, 0, make([]byte, 256))
	q, err := wire.DecodeAppendRequest(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, &q); !errors.Is(err, errTooLarge) || errors.Is(err, errStorage) {
		t.Fatalf("an oversized third record: %v", err)
	}
	if st := s.Stat().Topics[testTopic]; st.Log.Head != 0 || st.Log.BufferedRecords != 0 || st.Streams != 0 {
		t.Fatalf("something of a refused request was stored: %+v", st)
	}
	// The records that fit are not lost to the sender: it can send them alone.
	mustAppend(t, s, "edge", sid(1), 1, 2)
}

// T5 (G2, G3): storage fails after the append and before Sync returns. The
// client is not acknowledged, retries, and the record is stored once and
// acknowledged only when durable. Each fault is one way the failure can fall.
func TestAStorageFailureBetweenAppendAndSyncStoresOnce(t *testing.T) {
	for name, c := range map[string]struct {
		fault   fault
		reopens uint64
	}{
		"Sync fails, the log is healthy":                {syncError, 0},
		"Sync fails the log and the records are lost":   {syncFailLose, 1},
		"Sync fails the log but the records are stored": {syncFailKeep, 1},
		"AppendBatch fails the log after assigning":     {appendFail, 1},
		"AppendBatch refuses, the log is healthy":       {appendRefuse, 0},
	} {
		t.Run(name, func(t *testing.T) {
			f := &faults{}
			cfg := testConfig(t)
			cfg.open = f.open
			s := start(t, cfg)
			mustAppend(t, s, "edge", sid(1), 1, 10)

			f.arm(c.fault)
			_, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 11, 10))
			if !errors.Is(err, errStorage) {
				t.Fatalf("the failed request returned %v, want a storage error", err)
			}
			// G3: nothing durable was acknowledged, and nothing undurable either: the
			// records of the failed request are on disk or not, but never visible as acknowledged.
			waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
			if got := s.Stat().Topics[testTopic].Reopens; got != c.reopens {
				t.Fatalf("%d reopens, want %d", got, c.reopens)
			}
			ack := mustAppend(t, s, "edge", sid(1), 11, 10)
			if ack.Accepted+ack.Duplicates != 10 || ack.HWM != 20 {
				t.Fatalf("the retry's ack: %+v", ack)
			}
			if head := s.Stat().Topics[testTopic].Log.Head; head != 20 {
				t.Fatalf("after the retry was acknowledged the durable head is %d, want 20", head)
			}
			mustAppend(t, s, "edge", sid(1), 21, 5)
			s.Close()
			wantOnce(t, stored(t, cfg.Root), "edge", sid(1), 25)
		})
	}
}

// T9 (G2, G3): a topic log fails under requests in flight on several streams.
// Each gets a storage error, never a client error; the relay reopens the log and
// rebuilds the table from it; while it does, appends are told so; and every
// retry is stored once.
func TestAFailedLogIsReopenedAndRetriesAreStoredOnce(t *testing.T) {
	for _, fault := range []fault{syncFailLose, syncFailKeep} {
		f := &faults{gate: make(chan struct{})}
		cfg := testConfig(t)
		cfg.open = f.open
		s := start(t, cfg)
		// Registered after start's, so it runs first: a failed test must not
		// leave the reopen held, and the relay's Close waiting for it.
		release := sync.OnceFunc(func() { close(f.gate) })
		t.Cleanup(release)
		const streams = 8
		for i := range streams {
			mustAppend(t, s, "edge", sid(byte(i)), 1, 5)
		}
		f.arm(fault)
		var wg sync.WaitGroup
		errs := make([]error, streams)
		for i := range streams {
			wg.Go(func() {
				_, errs[i] = s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(byte(i)), 6, 5))
			})
		}
		wg.Wait()
		failed, acked := 0, 0
		for i, err := range errs {
			// One request met the failure; the others were waiting on the same
			// log, or arrived after it was taken out of service. A request is
			// acknowledged only if its records did reach the disk, which they can
			// have done in the flush that failed the log.
			switch {
			case errors.Is(err, errStorage), errors.Is(err, errReopening):
				failed++
			case err == nil && fault == syncFailKeep:
				acked++
			default:
				t.Fatalf("fault %d, stream %d: in-flight request returned %v", fault, i, err)
			}
		}
		if failed == 0 {
			t.Fatalf("fault %d: no request met the failure (%d acknowledged)", fault, acked)
		}
		// The reopen is held at the gate: the topic says so, to Stat and to senders.
		if st := s.Stat().Topics[testTopic]; !st.Reopening || st.Reopens != 1 {
			t.Fatalf("fault %d: while the reopen is held: %+v", fault, st)
		}
		if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(0), 6, 5)); !errors.Is(err, errReopening) {
			t.Fatalf("fault %d: an append during the reopen returned %v", fault, err)
		}
		release()
		waitFor(t, "the reopen", func() bool { return !s.Stat().Topics[testTopic].Reopening })
		// The table was rebuilt from what is on disk: lost records are unknown
		// again, kept ones are known.
		for i := range streams {
			if ack := mustAppend(t, s, "edge", sid(byte(i)), 6, 5); ack.HWM != 10 || ack.Accepted+ack.Duplicates != 5 {
				t.Fatalf("fault %d, stream %d: retry ack %+v", fault, i, ack)
			}
		}
		s.Close()
		got := stored(t, cfg.Root)
		for i := range streams {
			wantOnce(t, got, "edge", sid(byte(i)), 10)
		}
	}
}

// A request cancelled while it waits for durability is not acknowledged, and
// its retry is deduplicated once the records are durable.
func TestACancelledWaitIsNotAnAcknowledgement(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := f.open(c)
		return &cancelOnSync{topicLog: l}, err
	}
	s := start(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.append(ctx, "edge", noAddr, testTopic, request(t, sid(1), 1, 4)); !errors.Is(err, errAbandoned) || errors.Is(err, errStorage) || !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled append returned %v", err)
	}
	if ack := mustAppend(t, s, "edge", sid(1), 1, 4); ack.Duplicates != 4 {
		t.Fatalf("the retry: %+v", ack)
	}
}

// A client that gives up while its request waits for durability is not a
// storage failure: it is counted on its own, and the storage count is for the
// relay's own faults.
func TestAClientThatGivesUpIsNotAStorageFailure(t *testing.T) {
	cfg := testConfig(t)
	cfg.open = func(c quill.Config) (topicLog, error) {
		l, err := (&faults{}).open(c)
		return &stallOnSync{topicLog: l}, err
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+appendPath(testTopic), bytes.NewReader(encoded(sid(1), 1, 3)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Test-Principal", "edge")
	if resp, err := ts.Client().Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("the stalled request was answered: %d", resp.StatusCode)
	}
	waitFor(t, "the abandoned request to be counted", func() bool {
		r := s.Stat().Refusals
		return r["storage"]+r[refusedGone] > 0
	})
	if r := s.Stat().Refusals; r["storage"] != 0 || r[refusedGone] != 1 {
		t.Fatalf("refusals %v, want one client_gone and no storage", r)
	}
}

// stallOnSync holds every Sync until its context ends, as quill does while a flush stalls.
type stallOnSync struct{ topicLog }

func (l *stallOnSync) Sync(ctx context.Context, seq uint64) error {
	<-ctx.Done()
	return ctx.Err()
}

// cancelOnSync makes Sync honour a cancelled context before anything else, as quill does.
type cancelOnSync struct{ topicLog }

func (l *cancelOnSync) Sync(ctx context.Context, seq uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.topicLog.Sync(ctx, seq)
}

// T12 (decision 14): a principal's full table admits a new stream only when one
// is idle; an active stream is never evicted; with none idle the new stream is
// refused, and another principal is unaffected.
func TestAFullStreamTableEvictsOnlyIdleStreams(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.StreamsPerPrincipal = 4
	cfg.now = clock.Now
	s := start(t, cfg)
	for i := range 4 {
		mustAppend(t, s, "edge", sid(byte(i)), 1, 1)
		clock.Advance(10 * 60)
	}
	// 40 minutes on, the first stream has been unused for 40 minutes: not idle.
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(9), 1, 1)); !errors.Is(err, errStreamsFull) {
		t.Fatalf("a fifth stream with none idle: %v", err)
	}
	mustAppend(t, s, "web", sid(9), 1, 1)
	// A duplicate-only request still counts as use: stream 0 stays active.
	clock.Advance(15 * 60)
	if ack := mustAppend(t, s, "edge", sid(0), 1, 1); ack.Duplicates != 1 {
		t.Fatalf("ack %+v", ack)
	}
	// At 70 minutes stream 1 (used at 10) is idle; stream 0 (used at 55) is not.
	clock.Advance(15 * 60)
	mustAppend(t, s, "edge", sid(9), 1, 1)
	st := s.Stat().Topics[testTopic]
	if st.Streams != 5 || st.Evicted != 1 {
		t.Fatalf("after one eviction: %+v", st)
	}
	// Stream 0 was not the one evicted: its record is still a duplicate. Stream 1
	// was: its retry is stored again, which is the documented cost (decision 14).
	if ack := mustAppend(t, s, "edge", sid(0), 1, 1); ack.Duplicates != 1 {
		t.Fatalf("the active stream was evicted: %+v", ack)
	}
	clock.Advance(60 * 60)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 1); ack.Accepted != 1 {
		t.Fatalf("the evicted stream's retry: %+v", ack)
	}
}

// G2 and G4 hold while the relay remembers a stream. A stream forgotten by
// eviction from a full table, well inside StreamTTL, is stored again when it
// returns (decision 14): the log then holds its sequences twice, and the
// stream's sequence falls where the second copy begins. Within each
// remembered stretch the order is the stream's own.
func TestAnEvictedStreamIsStoredAgain(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.StreamsPerPrincipal = 1
	cfg.now = clock.Now
	s := start(t, cfg)

	mustAppend(t, s, "edge", sid(1), 1, 3)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 3); ack.Duplicates != 3 || ack.Accepted != 0 {
		t.Fatalf("a retry of a remembered stream: %+v", ack)
	}
	clock.Advance(60 * 60) // idle for StreamIdle, a small part of StreamTTL
	mustAppend(t, s, "edge", sid(2), 1, 1)
	clock.Advance(60 * 60)
	ack := mustAppend(t, s, "edge", sid(1), 1, 3) // evicts stream 2, which had evicted stream 1
	if ack.Accepted != 3 || ack.Duplicates != 0 {
		t.Fatalf("the evicted stream's retry: %+v", ack)
	}
	if st := s.Stat().Topics[testTopic]; st.Evicted != 2 || st.Expired != 0 {
		t.Fatalf("evicted and expired: %+v", st)
	}
	s.Close()
	got := stored(t, cfg.Root)
	if seqs := got["edge/01ee"]; fmt.Sprint(seqs) != "[1 2 3 1 2 3]" {
		t.Fatalf("stream 1 stored as %v, want [1 2 3 1 2 3]", seqs)
	}
	wantOnce(t, got, "edge", sid(2), 1)
}

// Streams unused for StreamTTL are dropped at a checkpoint, and counted.
func TestStreamsExpireAtTheCheckpoint(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	cfg.StreamTTL = 100 * 1e9
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 1)
	clock.Advance(99)
	mustAppend(t, s, "edge", sid(2), 1, 1)
	clock.Advance(1)
	s.topics[testTopic].checkpoint()
	if st := s.Stat().Topics[testTopic]; st.Streams != 1 || st.Expired != 1 {
		t.Fatalf("after the checkpoint: %+v", st)
	}
}

func TestNewRefusesABadConfig(t *testing.T) {
	root := t.TempDir()
	topic := func(name string, log quill.Config) []Topic { return []Topic{{Name: name, Log: log}} }
	for name, cfg := range map[string]Config{
		"no root":            {Authenticator: headerAuth{}, Authorizer: allowAll{}},
		"no authenticator":   {Root: root, Authorizer: allowAll{}},
		"no authorizer":      {Root: root, Authenticator: headerAuth{}},
		"negative body":      {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Limits: Limits{BodyBytes: -1}},
		"negative limit":     {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, StreamsPerPrincipal: -1},
		"negative ttl":       {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, StreamTTL: -1},
		"bad topic name":     {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic(".relay", quill.Config{})},
		"reserved name":      {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("_x", quill.Config{})},
		"path in topic name": {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a/b", quill.Config{})},
		"topic twice":        {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: append(topic("a", quill.Config{}), topic("a", quill.Config{})...)},
		"dir set":            {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a", quill.Config{Dir: "/tmp/x"})},
		"sync appends":       {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a", quill.Config{SyncAppends: true})},
		"no maintenance":     {Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a", quill.Config{NoMaintenance: true})},
	} {
		if s, err := New(cfg); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
			if s != nil {
				s.Close()
			}
		}
	}
	// A topic quill refuses fails New and leaves the topics before it closed:
	// the same root opens again at once.
	bad := Config{Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: append(topic("a", quill.Config{}), topic("b", quill.Config{FlushBytes: -1})...)}
	if _, err := New(bad); !errors.Is(err, quill.ErrConfig) {
		t.Fatalf("a topic quill refuses: %v", err)
	}
	s, err := New(Config{Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a", quill.Config{})})
	if err != nil {
		t.Fatalf("the first topic's log was left locked: %v", err)
	}
	defer s.Close()
	// The relay is each log's one writer: a second relay on the same root is refused.
	if _, err := New(Config{Root: root, Authenticator: headerAuth{}, Authorizer: allowAll{}, Topics: topic("a", quill.Config{})}); !errors.Is(err, quill.ErrLocked) {
		t.Fatalf("a second relay on the root: %v", err)
	}
}

// Check is New's validation without the Authenticator and Authorizer: for any
// config that has both, it reports the very error New does, and a config with
// several faults reports the same one from each.
func TestCheckReportsWhatNewDoes(t *testing.T) {
	root := t.TempDir()
	topics := func(names ...string) []Topic {
		var ts []Topic
		for _, n := range names {
			ts = append(ts, Topic{Name: n})
		}
		return ts
	}
	for name, cfg := range map[string]Config{
		"valid":               {Root: root, Topics: topics("a")},
		"no root":             {},
		"negative limit":      {Root: root, Limits: Limits{BodyBytes: -1}},
		"negative count":      {Root: root, StreamsPerPrincipal: -1},
		"negative interval":   {Root: root, CheckpointInterval: -1},
		"bad topic":           {Root: root, Topics: topics(".relay")},
		"topic twice":         {Root: root, Topics: topics("a", "a")},
		"limit and count":     {Root: root, Limits: Limits{BodyBytes: -1}, StreamIdle: -1},
		"count and topic":     {Root: root, StreamTTL: -1, Topics: topics("a/b")},
		"no root, everything": {Limits: Limits{BodyBytes: -1}, StreamTTL: -1, Topics: topics("a/b")},
	} {
		full := cfg
		full.Authenticator, full.Authorizer = headerAuth{}, allowAll{}
		want := full.withDefaults()
		got := Check(cfg)
		if (got == nil) != (want == nil) || (got != nil && got.Error() != want.Error()) {
			t.Errorf("%s: Check: %v; New's validation: %v", name, got, want)
		}
		if got != nil && !errors.Is(got, ErrConfig) {
			t.Errorf("%s: Check: %v is not an ErrConfig", name, got)
		}
	}
	// New names the missing Authenticator before it looks at the limits; Check
	// has no Authenticator to name and goes on to the limits.
	cfg := Config{Root: root, StreamTTL: -1}
	if err := cfg.withDefaults(); err == nil || !strings.Contains(err.Error(), "Authenticator") {
		t.Errorf("withDefaults without an Authenticator: %v", err)
	}
	if err := Check(cfg); err == nil || !strings.Contains(err.Error(), "negative") {
		t.Errorf("Check of a negative duration: %v", err)
	}
}

// A checkpoint interval under a millisecond makes the checkpointer tick without
// pause and spin a core on an idle relay: Check and New (one validation) refuse
// it, and take the floor itself and the default (zero). A reload does not take
// the setting, which changes only at a restart.
func TestCheckpointIntervalHasAFloor(t *testing.T) {
	root := t.TempDir()
	for _, d := range []time.Duration{time.Nanosecond, 10 * time.Nanosecond, 999 * time.Microsecond, time.Millisecond - 1} {
		cfg := Config{Root: root, CheckpointInterval: d}
		if err := Check(cfg); !errors.Is(err, ErrConfig) {
			t.Errorf("Check with a checkpoint interval of %v: %v", d, err)
		}
		cfg.Authenticator, cfg.Authorizer = headerAuth{}, allowAll{}
		if _, err := New(cfg); !errors.Is(err, ErrConfig) {
			t.Errorf("New with a checkpoint interval of %v: %v", d, err)
		}
	}
	for _, d := range []time.Duration{0, time.Millisecond, 2 * time.Millisecond, DefaultCheckpointInterval} {
		if err := Check(Config{Root: root, CheckpointInterval: d}); err != nil {
			t.Errorf("Check with a checkpoint interval of %v: %v", d, err)
		}
	}
}

type fakeClock struct {
	mu  sync.Mutex
	now int64
}

func newFakeClock() *fakeClock { return &fakeClock{now: 1_700_000_000} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Unix(c.now, 0)
}

func (c *fakeClock) Advance(seconds int64) {
	c.mu.Lock()
	c.now += seconds
	c.mu.Unlock()
}

// A log that quill fails with no request in flight (its retention pass finds
// the lock gone) is taken out of service by the relay's own timer, not by the
// next append: until then Stat and head would report a failed topic as healthy
// (G3, decision 41; its text does not describe this timer path).
func TestAnIdleLogThatFailsIsReopenedWithoutARequest(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.CheckpointInterval = 5 * time.Millisecond
	cfg.open = f.open
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 3)
	tp := s.topic(testTopic)
	waitFor(t, "the checkpoint, so that the topic is idle", func() bool {
		tp.mu.Lock()
		defer tp.mu.Unlock()
		return !tp.dirty
	})
	tp.mu.Lock()
	fl := tp.log.(*faultLog)
	tp.mu.Unlock()
	fl.mu.Lock()
	fl.dead = true // the log failed on its own, as quill fails one in the background
	fl.mu.Unlock()

	waitFor(t, "the idle failed log to be reopened", func() bool { return s.Stat().Topics[testTopic].Reopens == 1 })
	waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	if ack := mustAppend(t, s, "edge", sid(1), 4, 1); ack.Accepted != 1 || ack.HWM != 4 {
		t.Fatalf("after the reopen: %+v", ack)
	}
}
