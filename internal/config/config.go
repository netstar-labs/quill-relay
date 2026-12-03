// Package config is the relay daemon's configuration file: strict JSON, every
// field documented where it is declared, so that the command reference is
// generated from the same declarations the daemon reads.
package config

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/server"
)

// Duration is a time.Duration written as Go writes one: "30s", "24h", "1h30m".
type Duration time.Duration

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(string(b))
	*d = Duration(v)
	return err
}

// File is the configuration file. A field left out takes its default.
type File struct {
	Listen  string           `json:"listen" doc:"The address to listen on, host:port; the host may be left out (\":7443\"). Required; one that is not host:port is refused at start, under -check and on a reload. It changes only at a restart."`
	Root    string           `json:"root" doc:"The directory that holds one quill log per topic and the relay's own state in .relay/. Required. It changes only at a restart."`
	Key     string           `json:"key" doc:"The relay's key file, made by 'quill-relay keygen'. Required."`
	NextKey string           `json:"next_key" doc:"The key file the relay will use next. While it is set, the relay announces that key to its clients; see the user guide, 'Changing the relay's key'."`
	Access  string           `json:"access" doc:"The access file: what each principal may do. Required. A reload reads the file again, so its rules change with no restart; its path changes only at a restart."`
	Topics  map[string]Topic `json:"topics" doc:"The topics, by name. A name is 1 to 200 characters of [a-z0-9_-] and does not start with an underscore."`
	Limits  Limits           `json:"limits" doc:"The bounds on what clients can make the relay hold."`

	StreamsPerPrincipal int      `json:"streams_per_principal" doc:"Streams remembered per principal and topic (1024). It changes only at a restart."`
	StreamIdle          Duration `json:"stream_idle" doc:"How long a stream must be unused before a new stream may take its place in a full table (1h). It changes only at a restart."`
	StreamTTL           Duration `json:"stream_ttl" doc:"How long an unused stream is remembered (168h). A retry that arrives later is stored again, but a stream is dropped only when a checkpoint is written for a topic that is changing, or at a restart, so on a topic with no other change it can be remembered longer, and a retry for it is deduplicated. It changes only at a restart."`
	CheckpointInterval  Duration `json:"checkpoint_interval" doc:"The longest a topic's stream table goes without a checkpoint while it changes (10s). At least 1ms; a smaller value is refused at start and under -check. It changes only at a restart."`
	KeyGrace            Duration `json:"key_grace" doc:"How long a client's old key works after the client rotated to a new one (24h). The old key stops working at a whole second, between the grace minus 1 s and the grace after the rotation is redeemed. It changes only at a restart."`
	LogLevel            string   `json:"log_level" doc:"debug, info, warn or error (info)."`
}

// Topic is one topic's quill log. Every field is quill's own, with quill's
// default when left out.
type Topic struct {
	Retention          Duration `json:"retention" doc:"Sealed segments at least this old are deleted (24h). A negative duration, as \"-1s\", keeps everything. It changes only at a restart for a topic that is already declared."`
	SegmentBytes       int64    `json:"segment_bytes" doc:"The size at which a segment is sealed (8 MiB). It changes only at a restart for a topic that is already declared."`
	SegmentMaxAge      Duration `json:"segment_max_age" doc:"A quiet segment is sealed at this age, so that retention can delete it (the retention). It changes only at a restart for a topic that is already declared."`
	MaxBytes           int64    `json:"max_bytes" doc:"A cap on the topic's bytes (off). It deletes the oldest segments whatever any consumer has read. It changes only at a restart for a topic that is already declared."`
	MaxRecords         int64    `json:"max_records" doc:"Keep roughly the newest N records (off). It overrides consumer protection too. It changes only at a restart for a topic that is already declared."`
	MinFreeBytes       int64    `json:"min_free_bytes" doc:"A floor on the filesystem's free space (off). Below it the oldest segments are deleted, protected or not. It changes only at a restart for a topic that is already declared."`
	MaxPayloadBytes    int      `json:"max_payload_bytes" doc:"The largest record, envelope included (64 MiB minus 32 bytes, 67108832, which is also the ceiling). It changes only at a restart for a topic that is already declared."`
	MaxBatchBytes      int      `json:"max_batch_bytes" doc:"The largest batch stored in one write (16 MiB). It changes only at a restart for a topic that is already declared."`
	ProtectedConsumers []string `json:"protected_consumers" doc:"Consumers created protected when the relay starts: retention by age waits for them. It changes only at a restart for a topic that is already declared."`
	ConsumerTTL        Duration `json:"consumer_ttl" doc:"A protected consumer this far behind stops protecting (off). It changes only at a restart for a topic that is already declared."`
}

// Limits is server.Limits.
type Limits struct {
	BodyBytes               int64    `json:"body_bytes" doc:"The largest request body (4 MiB)."`
	Records                 int      `json:"records" doc:"The most records in one request (65536). A request holds its topic's lock while it is validated and stored, for a time in proportion to its records (about 0.14 microseconds a record on the machine measured), so lower this where the principals that may append are not trusted."`
	Concurrent              int      `json:"concurrent" doc:"Requests served at once (256)."`
	PerPrincipal            int      `json:"per_principal" doc:"Requests of one principal served at once (8). Not applied to callers with no bound key at the enrolment route; the enrolment limits bound them."`
	SlotWait                Duration `json:"slot_wait" doc:"How long a request waits for a place when the relay is at its limit of requests served at once, before it is refused with 503 (250ms)."`
	Conns                   int      `json:"conns" doc:"Connections kept open (1024, or half the file descriptor limit if lower)."`
	ConnsPerAddress         int      `json:"conns_per_address" doc:"Connections kept from one source address (128)."`
	AuthTimeout             Duration `json:"auth_timeout" doc:"How long a connection may live without an authenticated request (20s). A connection that sends nothing (before or after the handshake) or never finishes its headers is closed at whichever of limits.header_timeout (10s by default) and this one is the shorter, so at 10s with the defaults; this one alone bounds a connection that keeps sending requests that are not authenticated."`
	EnrolAttempts           int      `json:"enrol_attempts" doc:"Enrolment attempts a minute, in all (60)."`
	EnrolAttemptsPerAddress int      `json:"enrol_attempts_per_address" doc:"Enrolment attempts a minute from one source address (5)."`
	ReadRecords             int      `json:"read_records" doc:"The most records in one read (10000). The Go client asks for at most 262,144 when its caller names no limit."`
	ReadBytes               int      `json:"read_bytes" doc:"The size a read's answer stays within, except that its first record is always returned (4 MiB)."`
	Wait                    Duration `json:"wait" doc:"The longest a read waits for records (30s). It must be shorter than limits.write_timeout; a reload that raises it past the write timeout that is running is refused."`
	Waiting                 int      `json:"waiting" doc:"Reads waiting for records at once (256)."`
	WaitingPerPrincipal     int      `json:"waiting_per_principal" doc:"Reads of one principal waiting at once (16)."`
	Lease                   Duration `json:"lease" doc:"How long a consumer lease lasts after the last request under it (30s)."`
	LeasesPerPrincipal      int      `json:"leases_per_principal" doc:"Leases one principal holds on one topic (64)."`
	Leases                  int      `json:"leases" doc:"Consumer leases held at once, in all (1024, or a quarter of the file descriptor limit if lower). Each lease holds one file descriptor; a take over it is refused with 503 busy."`
	ConsumersPerTopic       int      `json:"consumers_per_topic" doc:"Consumer names on one topic, a deleted consumer's name included (1024)."`
	ConsumersPerPrincipal   int      `json:"consumers_per_principal" doc:"Consumer names on one topic inside one principal's consume grant, a deleted consumer's name included and whoever made it (256). A grant that covers every name is bounded by consumers_per_topic only."`
	HeaderTimeout           Duration `json:"header_timeout" doc:"To read a request's headers (10s). It changes only at a restart."`
	ReadTimeout             Duration `json:"read_timeout" doc:"To read a whole request (2m). It changes only at a restart."`
	WriteTimeout            Duration `json:"write_timeout" doc:"To write an answer (2m30s). It must be longer than limits.wait, or a long read is cut off with no answer; the relay refuses a configuration where it is not. It changes only at a restart."`
	IdleTimeout             Duration `json:"idle_timeout" doc:"A kept-alive connection with no request (5m). It changes only at a restart."`
}

// ErrConfig reports a configuration file that cannot be used.
var ErrConfig = errors.New("invalid configuration")

// Load reads a configuration file. It is decoded strictly: an unknown field,
// a name given twice and anything after the object are errors.
func Load(path string) (*File, error) {
	b, err := readFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfig, err)
	}
	var f File
	if err := codec.DecodeStrict(b, &f); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrConfig, path, err)
	}
	for _, need := range []struct{ name, value string }{{"listen", f.Listen}, {"root", f.Root}, {"key", f.Key}, {"access", f.Access}} {
		if need.value == "" {
			return nil, fmt.Errorf("%w: %s: %q is required", ErrConfig, path, need.name)
		}
	}
	// Only the syntax: whether the port is free, or a service name is known, is for the bind to say.
	if _, port, err := net.SplitHostPort(f.Listen); err != nil || port == "" {
		if err == nil {
			err = errors.New("missing port")
		}
		return nil, fmt.Errorf("%w: %s: listen %q: want host:port: %v", ErrConfig, path, f.Listen, err)
	}
	if _, err := f.Level(); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrConfig, path, err)
	}
	return &f, nil
}

// readFile reads a configuration file. The file is opened without waiting for
// a writer and its mode tested once it is open, so that a FIFO, which would
// otherwise hold the open for ever, is refused at once.
func readFile(path string) ([]byte, error) {
	f, err := codec.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s has mode %v: it must be a regular file", path, fi.Mode())
	}
	return io.ReadAll(f)
}

// Level is the logger's level.
func (f *File) Level() (slog.Level, error) {
	switch f.LogLevel {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("log_level %q: want debug, info, warn or error", f.LogLevel)
}

// ServerTopics returns the declared topics. Their quill logs write to logger,
// through a handler that never blocks.
func (f *File) ServerTopics(logger *slog.Logger) []server.Topic {
	out := make([]server.Topic, 0, len(f.Topics))
	for name, t := range f.Topics {
		out = append(out, server.Topic{Name: name, Log: quill.Config{
			Retention: time.Duration(t.Retention), SegmentBytes: t.SegmentBytes, SegmentMaxAge: time.Duration(t.SegmentMaxAge),
			MaxBytes: t.MaxBytes, MaxRecords: t.MaxRecords, MinFreeBytes: t.MinFreeBytes,
			MaxPayloadBytes: t.MaxPayloadBytes, MaxBatchBytes: t.MaxBatchBytes,
			ProtectedConsumers: t.ProtectedConsumers, ConsumerTTL: time.Duration(t.ConsumerTTL),
			Logger: logger.With("topic", name),
		}})
	}
	return out
}

// ServerLimits returns the limits.
func (f *File) ServerLimits() server.Limits {
	l := f.Limits
	return server.Limits{
		BodyBytes: l.BodyBytes, Records: l.Records, Concurrent: l.Concurrent, PerPrincipal: l.PerPrincipal, SlotWait: time.Duration(l.SlotWait),
		Conns: l.Conns, ConnsPerAddress: l.ConnsPerAddress, AuthTimeout: time.Duration(l.AuthTimeout),
		EnrolAttempts: l.EnrolAttempts, EnrolAttemptsPerAddress: l.EnrolAttemptsPerAddress,
		ReadRecords: l.ReadRecords, ReadBytes: l.ReadBytes, Wait: time.Duration(l.Wait), Waiting: l.Waiting,
		WaitingPerPrincipal: l.WaitingPerPrincipal, Lease: time.Duration(l.Lease), LeasesPerPrincipal: l.LeasesPerPrincipal, Leases: l.Leases,
		ConsumersPerTopic: l.ConsumersPerTopic, ConsumersPerPrincipal: l.ConsumersPerPrincipal, HeaderTimeout: time.Duration(l.HeaderTimeout), ReadTimeout: time.Duration(l.ReadTimeout),
		WriteTimeout: time.Duration(l.WriteTimeout), IdleTimeout: time.Duration(l.IdleTimeout),
	}
}

// Server returns the server configuration, without its authenticator and
// authorizer.
func (f *File) Server(logger, quillLogger *slog.Logger) server.Config {
	return server.Config{
		Root: f.Root, Topics: f.ServerTopics(quillLogger), Limits: f.ServerLimits(), Logger: logger,
		StreamsPerPrincipal: f.StreamsPerPrincipal, StreamIdle: time.Duration(f.StreamIdle),
		StreamTTL: time.Duration(f.StreamTTL), CheckpointInterval: time.Duration(f.CheckpointInterval),
	}
}

// Keys returns the configuration of the relay's keys.
func (f *File) Keys() server.KeysConfig {
	return server.KeysConfig{Root: f.Root, KeyFile: f.Key, NextKeyFile: f.NextKey, Grace: time.Duration(f.KeyGrace)}
}

// Field is one field of the configuration file, for the reference.
type Field struct {
	Name string // as written in the file, with its section: "limits.wait"
	Type string
	Doc  string
}

// Fields lists every field of the file, in the order they are declared.
func Fields() []Field {
	var out []Field
	var walk func(t reflect.Type, prefix string)
	walk = func(t reflect.Type, prefix string) {
		for i := range t.NumField() {
			f := t.Field(i)
			name := prefix + f.Tag.Get("json")
			kind := f.Type.Kind().String()
			switch f.Type {
			case reflect.TypeFor[Duration]():
				kind = "duration"
			case reflect.TypeFor[[]string]():
				kind = "list of names"
			case reflect.TypeFor[Limits]():
				kind = "object"
			case reflect.TypeFor[map[string]Topic]():
				kind = "object, by topic"
			}
			kind = strings.NewReplacer("int64", "integer", "int", "integer").Replace(kind)
			out = append(out, Field{Name: name, Type: kind, Doc: f.Tag.Get("doc")})
			switch f.Type {
			case reflect.TypeFor[Limits]():
				walk(f.Type, name+".")
			case reflect.TypeFor[map[string]Topic]():
				walk(reflect.TypeFor[Topic](), name+".NAME.")
			}
		}
	}
	walk(reflect.TypeFor[File](), "")
	return out
}

// Async returns a logger that hands each record to next from another
// goroutine and never blocks its caller: when more than buffer records are
// waiting, a record is dropped and counted. quill calls its logger with the
// log's lock held, so a logger that could block, on a full pipe for one,
// would stop every append (quill.Config.Logger). A record at Warn or above is
// the one an operator must not lose, so with the queue full it is kept and the
// oldest queued record of the lowest level below Warn is dropped in its place;
// a Warn or an Error is dropped only when everything queued is Warn or above.
// When records flow again the drops are logged at Warn, with the count at each
// level (dropped_debug, dropped_info, dropped_warn, dropped_error), their total
// (dropped) and the time since the first of them (window). Records are written
// until ctx ends.
//
// The function it returns is for the end of the program: while ctx has not
// ended it writes the records still waiting and the dropped count not yet said,
// then stops the goroutine, waiting no longer than timeout for that, so that a
// stuck output does not hold the program. After ctx has ended the goroutine has
// stopped and the function writes nothing more, so it is to be called before
// ctx is cancelled. Without it the tail of the queue is lost when the program
// exits. It may be called more than once.
func Async(ctx context.Context, next *slog.Logger, buffer int) (*slog.Logger, func(timeout time.Duration)) {
	st := &asyncState{max: buffer, queue: list.New(), wake: make(chan struct{}, 1)}
	h := &asyncHandler{next: next.Handler(), st: st}
	stop, done := make(chan struct{}), make(chan struct{})
	reportDropped := func() {
		d, window := st.takeDropped()
		if d.total() == 0 {
			return
		}
		next.Warn("log records dropped: the log's output was not keeping up",
			"dropped", d.total(), "dropped_debug", d[levelDebug], "dropped_info", d[levelInfo],
			"dropped_warn", d[levelWarn], "dropped_error", d[levelError], "window", window)
	}
	write := func(q *queued) {
		reportDropped()
		q.h.Handle(ctx, q.r)
	}
	go func() {
		defer close(done)
		for ctx.Err() == nil {
			if q := st.pop(); q != nil {
				write(q)
				continue
			}
			select {
			case <-ctx.Done():
				return
			case <-stop:
				// Everything queued before flush was called is in the queue by now.
				for q := st.pop(); q != nil; q = st.pop() {
					write(q)
				}
				reportDropped()
				return
			case <-st.wake:
			}
		}
	}()
	var once sync.Once
	flush := func(timeout time.Duration) {
		once.Do(func() { close(stop) })
		t := time.NewTimer(timeout)
		defer t.Stop()
		select {
		case <-done:
		case <-t.C:
		}
	}
	return slog.New(h), flush
}

type queued struct {
	h slog.Handler
	r slog.Record
}

// The levels a drop is counted at: the ones slog names, with anything between
// them counted at the one below it.
const (
	levelDebug = iota
	levelInfo
	levelWarn
	levelError
)

func levelIndex(l slog.Level) int {
	switch {
	case l >= slog.LevelError:
		return levelError
	case l >= slog.LevelWarn:
		return levelWarn
	case l >= slog.LevelInfo:
		return levelInfo
	}
	return levelDebug
}

type dropCount [4]uint64

func (d dropCount) total() uint64 { return d[0] + d[1] + d[2] + d[3] }

// asyncState is the queue and the drop counts, shared by a handler and every
// handler made from it with WithAttrs or WithGroup.
type asyncState struct {
	max   int
	wake  chan struct{} // holds a signal when the queue may have a record; capacity one
	mu    sync.Mutex
	queue *list.List // of *queued, oldest first
	drops dropCount
	first time.Time // the first drop not yet said
}

// push queues q, or drops a record, and counts what it dropped.
func (s *asyncState) push(q *queued) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queue.Len() >= s.max {
		victim := q
		var evict *list.Element
		if q.r.Level >= slog.LevelWarn {
			low := levelWarn
			for e := s.queue.Front(); e != nil; e = e.Next() {
				if l := levelIndex(e.Value.(*queued).r.Level); l < low {
					low, evict = l, e
				}
			}
		}
		if evict != nil {
			victim = s.queue.Remove(evict).(*queued)
		}
		if s.first.IsZero() {
			s.first = time.Now()
		}
		s.drops[levelIndex(victim.r.Level)]++
		if victim == q {
			return
		}
	}
	s.queue.PushBack(q)
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// pop returns the oldest queued record, or nil.
func (s *asyncState) pop() *queued {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.queue.Front(); e != nil {
		return s.queue.Remove(e).(*queued)
	}
	return nil
}

// takeDropped returns the drops not yet said and the time since the first of
// them, and starts a new count.
func (s *asyncState) takeDropped() (dropCount, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, first := s.drops, s.first
	s.drops, s.first = dropCount{}, time.Time{}
	if d.total() == 0 {
		return d, 0
	}
	return d, time.Since(first).Round(time.Millisecond)
}

type asyncHandler struct {
	next slog.Handler
	st   *asyncState
}

func (h *asyncHandler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }

func (h *asyncHandler) Handle(_ context.Context, r slog.Record) error {
	h.st.push(&queued{h.next, r.Clone()})
	return nil
}

func (h *asyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &asyncHandler{next: h.next.WithAttrs(attrs), st: h.st}
}

func (h *asyncHandler) WithGroup(name string) slog.Handler {
	return &asyncHandler{next: h.next.WithGroup(name), st: h.st}
}
