package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/server"
)

const full = `{
  "listen": "0.0.0.0:7443",
  "root": "/var/lib/quill-relay",
  "key": "/etc/quill-relay/relay.key",
  "next_key": "/etc/quill-relay/next.key",
  "access": "/etc/quill-relay/access.json",
  "topics": {
    "events": {
      "retention": "168h", "segment_bytes": 1048576, "segment_max_age": "1h", "max_bytes": 1073741824,
      "max_records": 1000000, "min_free_bytes": 536870912, "max_payload_bytes": 65536, "max_batch_bytes": 2097152,
      "protected_consumers": ["billing"], "consumer_ttl": "72h"
    },
    "audit": {"retention": "-1s"}
  },
  "limits": {
    "body_bytes": 1, "records": 2, "concurrent": 3, "per_principal": 4, "slot_wait": "27s", "conns": 5, "conns_per_address": 6,
    "auth_timeout": "7s", "enrol_attempts": 8, "enrol_attempts_per_address": 9, "read_records": 10, "read_bytes": 11,
    "wait": "12s", "waiting": 13, "waiting_per_principal": 14, "lease": "15s", "leases_per_principal": 16, "leases": 28, "consumers_per_topic": 26, "consumers_per_principal": 27,
    "header_timeout": "17s", "read_timeout": "18s", "write_timeout": "19s", "idle_timeout": "20s"
  },
  "streams_per_principal": 21, "stream_idle": "22m", "stream_ttl": "23h", "checkpoint_interval": "24s",
  "key_grace": "25h", "log_level": "warn"
}`

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "relay.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// nonZero fails if any field of v, a struct, is its zero value, except those named.
func nonZero(t *testing.T, what string, v any, except ...string) {
	t.Helper()
	rv := reflect.ValueOf(v)
	for i := range rv.NumField() {
		name := rv.Type().Field(i).Name
		if rv.Type().Field(i).IsExported() && rv.Field(i).IsZero() && !strings.Contains(" "+strings.Join(except, " ")+" ", " "+name+" ") {
			t.Errorf("%s.%s was not set from the file", what, name)
		}
	}
}

// Every limit of the file reaches its own field of the server's limits: the
// example gives each of the 24 a distinct value, so a limit moved to another
// field (a pair that reads alike, such as waiting and waiting_per_principal,
// crossed) fails here, as a limit forgotten does.
func TestEveryLimitOfTheFileReachesItsOwnServerField(t *testing.T) {
	f, err := Load(write(t, full))
	if err != nil {
		t.Fatal(err)
	}
	want := server.Limits{
		BodyBytes: 1, Records: 2, Concurrent: 3, PerPrincipal: 4, SlotWait: 27 * time.Second,
		Conns: 5, ConnsPerAddress: 6, AuthTimeout: 7 * time.Second,
		EnrolAttempts: 8, EnrolAttemptsPerAddress: 9,
		ReadRecords: 10, ReadBytes: 11, Wait: 12 * time.Second, Waiting: 13, WaitingPerPrincipal: 14,
		Lease: 15 * time.Second, LeasesPerPrincipal: 16, Leases: 28,
		ConsumersPerTopic: 26, ConsumersPerPrincipal: 27,
		HeaderTimeout: 17 * time.Second, ReadTimeout: 18 * time.Second, WriteTimeout: 19 * time.Second, IdleTimeout: 20 * time.Second,
	}
	if got := f.ServerLimits(); got != want {
		t.Errorf("limits reached the server crossed or lost:\n got %+v\nwant %+v", got, want)
	}
	logger := slog.New(slog.DiscardHandler)
	if got := f.Server(logger, logger).Limits; got != want {
		t.Errorf("Server().Limits differs from ServerLimits():\n got %+v\nwant %+v", got, want)
	}
}

// Every field of the file reaches the server's configuration: a field added
// to one and forgotten in the other fails here.
func TestEveryFieldOfTheFileIsUsed(t *testing.T) {
	f, err := Load(write(t, full))
	if err != nil {
		t.Fatal(err)
	}
	nonZero(t, "File", *f)
	nonZero(t, "File.Limits", f.Limits)
	nonZero(t, "File.Topics[events]", f.Topics["events"])
	logger := slog.New(slog.DiscardHandler)
	sc := f.Server(logger, logger)
	nonZero(t, "server.Config", sc, "Authenticator", "Authorizer")
	nonZero(t, "server.Limits", sc.Limits)
	nonZero(t, "server.KeysConfig", f.Keys())
	if sc.Limits.BodyBytes != 1 || sc.Limits.IdleTimeout != 20*time.Second || sc.Limits.Lease != 15*time.Second || sc.Limits.SlotWait != 27*time.Second || sc.StreamTTL != 23*time.Hour || f.Keys().Grace != 25*time.Hour {
		t.Errorf("values moved between fields: %+v", sc.Limits)
	}
	if len(sc.Topics) != 2 {
		t.Fatalf("%d topics", len(sc.Topics))
	}
	for _, topic := range sc.Topics {
		switch topic.Name {
		case "events":
			// What the relay sets or forbids itself, and what a relay has no use for, stays zero.
			nonZero(t, "quill.Config", topic.Log, "Dir", "PruneInterval", "FlushBytes", "FlushInterval", "SyncAppends", "MaxBufferBytes", "MaxReadBytes", "Perm", "NoMaintenance")
			if topic.Log.Retention != 168*time.Hour || topic.Log.MaxRecords != 1000000 || topic.Log.ProtectedConsumers[0] != "billing" {
				t.Errorf("the topic's log: %+v", topic.Log)
			}
		case "audit":
			if topic.Log.Retention >= 0 {
				t.Errorf("a negative retention became %v", topic.Log.Retention)
			}
		}
	}
	if l, _ := f.Level(); l != slog.LevelWarn {
		t.Errorf("level %v", l)
	}
}

// The reference lists every field, each with its documentation.
func TestEveryFieldIsDocumented(t *testing.T) {
	fields := Fields()
	seen := map[string]bool{}
	for _, f := range fields {
		if f.Doc == "" || f.Type == "" || strings.HasSuffix(f.Name, ".") || f.Name == "" || seen[f.Name] {
			t.Errorf("field %+v", f)
		}
		seen[f.Name] = true
	}
	want := reflect.TypeFor[File]().NumField() + reflect.TypeFor[Limits]().NumField() + reflect.TypeFor[Topic]().NumField()
	if len(fields) != want {
		t.Errorf("%d fields listed, %d declared", len(fields), want)
	}
	for _, name := range []string{"listen", "limits.wait", "topics.NAME.retention", "key_grace"} {
		if !seen[name] {
			t.Errorf("%s is not listed", name)
		}
	}
	// Every name in the reference is one the decoder takes: the example above uses them all.
	for _, f := range fields {
		last := f.Name[strings.LastIndex(f.Name, ".")+1:]
		if !strings.Contains(full, `"`+last+`"`) {
			t.Errorf("the test's full example lacks %s", f.Name)
		}
	}
}

// The name rule is told in the topics field's documentation and in the protocol, as literals
// that cannot call codec; a change to codec.MaxName must change them too.
func TestTheNameRuleInTheDocsFollowsMaxName(t *testing.T) {
	n := strconv.Itoa(codec.MaxName)
	for _, f := range Fields() {
		if f.Name == "topics" && !strings.Contains(f.Doc, "1 to "+n+" characters of [a-z0-9_-]") {
			t.Errorf("the topics documentation does not state a name of 1 to %s characters: %q", n, f.Doc)
		}
	}
	b, err := os.ReadFile("../../docs/protocol.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := "1 to " + n + " bytes of `[a-z0-9_-]`"; !strings.Contains(string(b), want) {
		t.Errorf("docs/protocol.md does not say %q", want)
	}
}

func TestTheFileIsStrict(t *testing.T) {
	minimal := `{"listen":":7443","root":"/r","key":"/k","access":"/a"}`
	if f, err := Load(write(t, minimal)); err != nil || f.Listen != ":7443" {
		t.Fatalf("a minimal file: %v", err)
	}
	for name, content := range map[string]string{
		"not JSON":             `listen`,
		"an unknown field":     `{"listen":":7443","root":"/r","key":"/k","access":"/a","tls":false}`,
		"a field twice":        `{"listen":":7443","root":"/r","key":"/k","access":"/a","root":"/other"}`,
		"a topic twice":        `{"listen":":7443","root":"/r","key":"/k","access":"/a","topics":{"a":{},"a":{"retention":"1h"}}}`,
		"an unknown limit":     `{"listen":":7443","root":"/r","key":"/k","access":"/a","limits":{"connections":5}}`,
		"an upper-case name":   `{"Listen":":7443","root":"/r","key":"/k","access":"/a"}`,
		"a duration as number": `{"listen":":7443","root":"/r","key":"/k","access":"/a","stream_ttl":3600}`,
		"a bad duration":       `{"listen":":7443","root":"/r","key":"/k","access":"/a","stream_ttl":"a week"}`,
		"a bad level":          `{"listen":":7443","root":"/r","key":"/k","access":"/a","log_level":"loud"}`,
		"no listen":            `{"root":"/r","key":"/k","access":"/a"}`,
		"no root":              `{"listen":":7443","key":"/k","access":"/a"}`,
		"no key":               `{"listen":":7443","root":"/r","access":"/a"}`,
		"no access":            `{"listen":":7443","root":"/r","key":"/k"}`,
		"bytes after":          minimal + ` {}`,
	} {
		if _, err := Load(write(t, content)); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Load(filepath.Join(t.TempDir(), "none.json")); !errors.Is(err, ErrConfig) || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
	for level, want := range map[string]slog.Level{"": slog.LevelInfo, "info": slog.LevelInfo, "debug": slog.LevelDebug, "error": slog.LevelError} {
		if got, err := (&File{LogLevel: level}).Level(); err != nil || got != want {
			t.Errorf("level %q: %v, %v", level, got, err)
		}
	}
}

// A listen value that net.Listen would refuse for its syntax is refused when the file is read, so
// that -check and a reload say what a restart would. An empty host is the wildcard and stays valid.
// Whether the port is a number or a known service name is for the bind to say.
func TestListenIsHostAndPort(t *testing.T) {
	for listen, ok := range map[string]bool{
		":8443": true, "[::]:443": true, ":https": true, "127.0.0.1:7443": true, "0.0.0.0:7443": true, "localhost:0": true,
		"127.0.0.1": false, "nonsense": false, " ": false, ":": false, "host:": false, "[::1]": false, "::1:80": false,
	} {
		b, err := json.Marshal(map[string]string{"listen": listen, "root": "/r", "key": "/k", "access": "/a"})
		if err != nil {
			t.Fatal(err)
		}
		_, err = Load(write(t, string(b)))
		if ok && err != nil {
			t.Errorf("listen %q refused: %v", listen, err)
		}
		if !ok && !errors.Is(err, ErrConfig) {
			t.Errorf("listen %q: %v, want ErrConfig", listen, err)
		}
	}
}

// stuck is a log sink that blocks until it is released, as a full pipe does.
type stuck struct {
	mu      sync.Mutex
	release chan struct{}
	out     bytes.Buffer
}

func (s *stuck) Write(p []byte) (int, error) {
	<-s.release
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.Write(p)
}

func (s *stuck) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.String()
}

// quill calls its logger with the log's lock held. The logger the daemon
// gives it never blocks: with its output stuck, a caller still returns, and
// what could not be kept is counted and said once the output flows again.
func TestTheLoggerGivenToQuillNeverBlocks(t *testing.T) {
	sink := &stuck{release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	async, _ := Async(ctx, slog.New(slog.NewTextHandler(sink, nil)), 4)
	logger := async.With("topic", "events")
	done := make(chan struct{})
	go func() {
		for i := range 100 {
			logger.WithGroup("g").Info("record", "n", i)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("logging blocked on a stuck output")
	}
	close(sink.release)
	deadline := time.Now().Add(10 * time.Second)
	// The writer may say the count before or after the first record it took.
	for out := sink.String(); !strings.Contains(out, "log records dropped") || !strings.Contains(out, "g.n=0"); out = sink.String() {
		if time.Now().After(deadline) {
			t.Fatalf("the dropped records were not reported:\n%s", sink.String())
		}
		logger.Info("after") // a record that gets through says what did not
		time.Sleep(time.Millisecond)
	}
	out := sink.String()
	if !strings.Contains(out, "topic=events") || !strings.Contains(out, "g.n=0") || strings.Count(out, "msg=record") >= 100 {
		t.Fatalf("the records that were written:\n%s", out)
	}
	if logger.Enabled(ctx, slog.LevelDebug) {
		t.Error("the level of the logger behind it is not kept")
	}
}

// A record is written or counted as dropped, also at the end of the program:
// flush writes what is still queued and says the count not yet said, so that a
// stop with a slow output loses nothing unaccounted for.
func TestAsyncFlushWritesTheQueueAndTheDroppedCount(t *testing.T) {
	sink := &stuck{release: make(chan struct{})}
	logger, flush := Async(context.Background(), slog.New(slog.NewTextHandler(sink, nil)), 4)
	const sent = 12
	for i := range sent {
		logger.Info("record", "n", i)
	}
	close(sink.release)
	flush(10 * time.Second)
	flush(10 * time.Second) // a second call is harmless
	out := sink.String()
	written := strings.Count(out, "msg=record")
	dropped := 0
	// The count may be said more than once: the writer takes a record while the
	// sender is still sending, and what is dropped after that is said later.
	for _, part := range strings.Split(out, "dropped=")[1:] {
		n, _ := strconv.Atoi(strings.Fields(part)[0])
		dropped += n
	}
	if written+dropped != sent || written < 4 {
		t.Fatalf("%d sent: %d written and %d counted as dropped:\n%s", sent, written, dropped, out)
	}
}

// held is a log sink whose first write signals that the writer is in it, and
// then blocks until release, so that a test knows the queue is behind a stuck
// write and not one record short.
type held struct {
	stuck
	entered chan struct{}
	once    sync.Once
}

func (s *held) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.entered) })
	return s.stuck.Write(p)
}

// summary returns the attributes of the one line that says what was dropped.
func summary(t *testing.T, out string) map[string]string {
	t.Helper()
	var found map[string]string
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "log records dropped") {
			continue
		}
		if found != nil {
			t.Fatalf("more than one dropped line:\n%s", out)
		}
		found = map[string]string{}
		for _, f := range strings.Fields(line) {
			if k, v, ok := strings.Cut(f, "="); ok {
				found[k] = v
			}
		}
	}
	if found == nil {
		t.Fatalf("no dropped line:\n%s", out)
	}
	return found
}

// With the queue full, a Warn or an Error is what the operator needs most
// (quill says a consumer lost records at Warn): it is kept and a queued Info
// or Debug record is evicted for it. The dropped line says how many were lost
// at each level, and over what time.
func TestAsyncKeepsWarnAndErrorAndEvictsInfoFirst(t *testing.T) {
	sink := &held{stuck: stuck{release: make(chan struct{})}, entered: make(chan struct{})}
	logger, flush := Async(context.Background(), slog.New(slog.NewTextHandler(sink, &slog.HandlerOptions{Level: slog.LevelDebug})), 4)
	logger.Info("in-flight")
	<-sink.entered
	logger.Debug("queued-debug")
	for i := range 3 {
		logger.Info("queued-info", "n", i)
	}
	logger.Warn("loss-notice")   // evicts the Debug
	logger.Error("log-failed")   // evicts the oldest Info
	logger.Info("late-info")     // nothing lower to evict: dropped
	logger.Warn("loss-notice-2") // evicts an Info
	logger.Warn("loss-notice-3") // evicts the last Info
	logger.Warn("loss-notice-4") // only Warn and Error are queued: dropped
	logger.Info("late-info-2")
	close(sink.release)
	flush(10 * time.Second)
	out := sink.String()
	for _, want := range []string{"in-flight", "loss-notice", "log-failed", "loss-notice-2", "loss-notice-3"} {
		if !strings.Contains(out, "msg="+want+"\n") {
			t.Errorf("%q was not written:\n%s", want, out)
		}
	}
	if strings.Contains(out, "loss-notice-4") {
		t.Errorf("a Warn was kept over the queued Warn and Error records:\n%s", out)
	}
	got := summary(t, out)
	want := map[string]string{"dropped": "7", "dropped_debug": "1", "dropped_info": "5", "dropped_warn": "1", "dropped_error": "0"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s=%q, want %q\n%s", k, got[k], v, out)
		}
	}
	if got["window"] == "" {
		t.Errorf("the dropped line has no window:\n%s", out)
	}
}

// Concurrent callers, at every level, lose nothing unaccounted for: each
// record is written or counted at its level.
func TestAsyncCountsEveryRecordUnderConcurrentCallers(t *testing.T) {
	var mu sync.Mutex
	var out bytes.Buffer
	sink := writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		time.Sleep(10 * time.Microsecond) // slow enough that the queue fills
		return out.Write(p)
	})
	logger, flush := Async(context.Background(), slog.New(slog.NewTextHandler(sink, &slog.HandlerOptions{Level: slog.LevelDebug})), 8)
	const callers, each = 8, 200
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range each {
				logger.Debug("rec-debug")
				logger.Info("rec-info")
				logger.Warn("rec-warn")
				logger.Error("rec-error")
			}
		}()
	}
	wg.Wait()
	flush(10 * time.Second)
	mu.Lock()
	text := out.String()
	mu.Unlock()
	counted := map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "log records dropped") {
			for _, f := range strings.Fields(line) {
				if k, v, ok := strings.Cut(f, "="); ok && strings.HasPrefix(k, "dropped_") {
					n, _ := strconv.Atoi(v)
					counted[strings.TrimPrefix(k, "dropped_")] += n
				}
			}
		}
	}
	for _, level := range []string{"debug", "info", "warn", "error"} {
		written := strings.Count(text, "msg=rec-"+level+"\n")
		if written+counted[level] != callers*each {
			t.Errorf("%s: %d written and %d counted, want %d in all", level, written, counted[level], callers*each)
		}
	}
}

type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// A stuck output must not hold the program: flush gives up after its timeout.
func TestAsyncFlushIsBounded(t *testing.T) {
	sink := &stuck{release: make(chan struct{})}
	defer close(sink.release)
	logger, flush := Async(context.Background(), slog.New(slog.NewTextHandler(sink, nil)), 4)
	logger.Info("record")
	start := time.Now()
	flush(50 * time.Millisecond)
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("flush waited %v on a stuck output", d)
	}
}

// The default a field's documentation states, in the parentheses of its sentence, is the code's
// constant: the reference is generated from these tags, so a constant that moves alone would leave
// the operator reading a figure that is no longer in force. A quill version bump moves quill's
// constants with no edit here, which is the likeliest way to drift.
func TestTheDefaultsTheDocsStateAreTheCodesConstants(t *testing.T) {
	// dur writes a duration as the documentation does: 2m, not 2m0s; 168h, not 168h0m0s.
	dur := func(d time.Duration) string {
		s := d.String()
		if strings.HasSuffix(s, "m0s") {
			s = s[:len(s)-2]
		}
		if strings.HasSuffix(s, "h0m") {
			s = s[:len(s)-2]
		}
		return s
	}
	mib := func(n int64) string { return strconv.FormatInt(n>>20, 10) + " MiB" }
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	const maxPayloadCeiling = 64 << 20 // quill's ceiling is 64 MiB less the envelope's 32 bytes

	level, err := (&File{}).Level()
	if err != nil {
		t.Fatal(err)
	}
	defaults := map[string]string{
		"streams_per_principal": n(server.DefaultStreamsPerPrincipal),
		"stream_idle":           dur(server.DefaultStreamIdle),
		"stream_ttl":            dur(server.DefaultStreamTTL),
		"checkpoint_interval":   dur(server.DefaultCheckpointInterval),
		"key_grace":             dur(keys.DefaultGrace),
		"log_level":             strings.ToLower(level.String()),

		"topics.NAME.retention":         dur(quill.DefaultRetention),
		"topics.NAME.segment_bytes":     mib(quill.DefaultSegmentBytes),
		"topics.NAME.max_payload_bytes": mib(maxPayloadCeiling) + " minus " + n(maxPayloadCeiling-quill.MaxPayloadBytes) + " bytes, " + n(quill.MaxPayloadBytes),
		"topics.NAME.max_batch_bytes":   mib(quill.DefaultMaxBatchBytes),

		"limits.body_bytes":                 mib(server.DefaultBodyBytes),
		"limits.records":                    n(server.DefaultRecords),
		"limits.concurrent":                 n(server.DefaultConcurrent),
		"limits.per_principal":              n(server.DefaultPerPrincipal),
		"limits.slot_wait":                  dur(server.DefaultSlotWait),
		"limits.conns":                      n(server.DefaultConns),
		"limits.conns_per_address":          n(server.DefaultConnsPerAddress),
		"limits.auth_timeout":               dur(server.DefaultAuthTimeout),
		"limits.enrol_attempts":             n(server.DefaultEnrolAttempts),
		"limits.enrol_attempts_per_address": n(server.DefaultEnrolPerAddress),
		"limits.read_records":               n(server.DefaultReadRecords),
		"limits.read_bytes":                 mib(server.DefaultReadBytes),
		"limits.wait":                       dur(server.DefaultWait),
		"limits.waiting":                    n(server.DefaultWaiting),
		"limits.waiting_per_principal":      n(server.DefaultWaitingPerPrincipal),
		"limits.lease":                      dur(server.DefaultLease),
		"limits.leases_per_principal":       n(server.DefaultLeasesPerPrincipal),
		"limits.leases":                     n(server.DefaultLeases),
		"limits.consumers_per_topic":        n(server.DefaultConsumersPerTopic),
		"limits.consumers_per_principal":    n(server.DefaultConsumersPerPrincipal),
		"limits.header_timeout":             dur(server.DefaultHeaderTimeout),
		"limits.read_timeout":               dur(server.DefaultReadTimeout),
		"limits.write_timeout":              dur(server.DefaultWriteTimeout),
		"limits.idle_timeout":               dur(server.DefaultIdleTimeout),
	}
	// A field with no constant behind it: it is required, an object, or it is off or follows
	// another field when left out. A field that is in neither list fails, so that a new field
	// states its default here, tied to its constant, or says it has none.
	stated := map[string]string{
		"topics.NAME.segment_max_age": "the retention", "topics.NAME.max_bytes": "off", "topics.NAME.max_records": "off",
		"topics.NAME.min_free_bytes": "off", "topics.NAME.consumer_ttl": "off",
	}
	none := []string{"listen", "root", "key", "next_key", "access", "topics", "limits", "topics.NAME.protected_consumers"}

	for _, f := range Fields() {
		want, ok := defaults[f.Name]
		if !ok {
			want, ok = stated[f.Name]
		}
		if !ok {
			if !slices.Contains(none, f.Name) {
				t.Errorf("%s: say in this test what its default is, tied to the constant, or that it has none", f.Name)
			}
			continue
		}
		if !regexp.MustCompile(`\(` + regexp.QuoteMeta(want) + `[,)]`).MatchString(f.Doc) {
			t.Errorf("%s: the code's default is %q, which its documentation does not state in parentheses: %q", f.Name, want, f.Doc)
		}
	}
	seen := map[string]bool{}
	for _, f := range Fields() {
		seen[f.Name] = true
	}
	for name := range defaults {
		if !seen[name] {
			t.Errorf("%s is no field of the file", name)
		}
	}
}

// The configuration file is an interface operators have written files against:
// a name that changes makes the daemon refuse every one of those files at its
// next start (the decoder is strict, so an unknown field is an error). The
// names below are written out by hand, once, and are not derived from the code,
// the example above or docs/reference.md, which all move with a rename and so
// cannot catch one.
func TestTheNamesOfTheFileAreFrozen(t *testing.T) {
	want := []string{
		"access", "checkpoint_interval", "key", "key_grace", "limits", "limits.auth_timeout", "limits.body_bytes",
		"limits.concurrent", "limits.conns", "limits.conns_per_address", "limits.consumers_per_principal", "limits.consumers_per_topic",
		"limits.enrol_attempts", "limits.enrol_attempts_per_address", "limits.header_timeout", "limits.idle_timeout",
		"limits.lease", "limits.leases", "limits.leases_per_principal", "limits.per_principal", "limits.read_bytes",
		"limits.read_records", "limits.read_timeout", "limits.records", "limits.slot_wait", "limits.wait",
		"limits.waiting", "limits.waiting_per_principal", "limits.write_timeout", "listen", "log_level", "next_key",
		"root", "stream_idle", "stream_ttl", "streams_per_principal", "topics", "topics.NAME.consumer_ttl",
		"topics.NAME.max_batch_bytes", "topics.NAME.max_bytes", "topics.NAME.max_payload_bytes",
		"topics.NAME.max_records", "topics.NAME.min_free_bytes", "topics.NAME.protected_consumers",
		"topics.NAME.retention", "topics.NAME.segment_bytes", "topics.NAME.segment_max_age",
	}
	var got []string
	for _, f := range Fields() {
		got = append(got, f.Name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("the configuration file's names differ from the frozen ones: missing %q, new %q.\n"+
			"A name that is added or changed is a format change: a file an operator wrote with the old name is refused when the daemon starts. "+
			"Do not edit this list, the example or docs/reference.md to make this pass. "+
			"A change to the file needs a new version of the file and a decision recorded in docs/design/decisions.md, and the names of the settings the daemon reports at a reload (cmd/quill-relayd) follow it.",
			slices.DeleteFunc(slices.Clone(want), func(n string) bool { return slices.Contains(got, n) }),
			slices.DeleteFunc(slices.Clone(got), func(n string) bool { return slices.Contains(want, n) }))
	}
}
