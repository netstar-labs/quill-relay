// Package server is the relay: the single writer of one quill log per declared
// topic. It deduplicates appends per stream, acknowledges only what is durable,
// serves remote reads by central sequence, and keeps named consumers for remote
// clients under an exclusive lease. Handler returns the HTTP API for embedding.
//
// Identity and access come through two seams, an Authenticator and an Authorizer.
// The ones this package ships are Keys, which knows each client by the key its
// TLS handshake proved, and Rules, the operator's access file. New refuses a nil
// value for either seam and, outside a test binary, any Authenticator but Keys,
// and the package exports nothing that trusts a header, an address or nothing
// at all.
package server

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/atomicfile"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/logbudget"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The defaults of Config.
const (
	DefaultStreamsPerPrincipal = 1024
	DefaultStreamIdle          = time.Hour
	DefaultStreamTTL           = 7 * 24 * time.Hour
	DefaultCheckpointInterval  = 10 * time.Second
)

// minCheckpointInterval is the shortest CheckpointInterval that is accepted: a
// value below it makes the checkpointer tick without pause and spin a core on
// an idle relay.
const minCheckpointInterval = time.Millisecond

// stateDir is the directory under Root that holds the relay's own files. No
// topic can have this name: a name has no dot.
const stateDir = keys.StateDir

// Topic declares one topic: a quill log the relay writes.
type Topic struct {
	// Name is the topic's name and its directory under Root: 1 to 200
	// characters of [a-z0-9_-], with no leading underscore.
	Name string
	// Log is the topic log's quill configuration: retention, caps, protected
	// consumers and the rest. Dir is set by the relay and must be empty.
	// SyncAppends and NoMaintenance must be off.
	Log quill.Config
}

// Config configures a Server.
type Config struct {
	// Root is the directory that holds one quill log per topic, <Root>/<topic>/,
	// and the relay's own state, <Root>/.relay/. It is created if missing.
	Root string
	// Topics are the topics the relay serves. Clients cannot create one.
	Topics []Topic
	// StreamsPerPrincipal bounds the streams the relay remembers per principal
	// and topic (1024).
	StreamsPerPrincipal int
	// StreamIdle is how long a stream must be unused before a new stream of the
	// same principal may take its place in a full table (1 h).
	StreamIdle time.Duration
	// StreamTTL is how long an unused stream is remembered (7 days). A stream
	// unused for that long is dropped at the next checkpoint of a topic that is
	// changing, and at a restart or a reopen; a retry that arrives after that is
	// stored again. On a topic with no other change a stream can be remembered
	// longer, and a retry for it is deduplicated.
	StreamTTL time.Duration
	// CheckpointInterval is the longest a topic's stream table goes without
	// being checkpointed while it changes (10 s). A value above zero and under
	// one millisecond is refused.
	CheckpointInterval time.Duration
	// Authenticator names the principal of each request and Authorizer says
	// what it may do. New refuses a nil value for either, and, outside a test
	// binary, an Authenticator that is not this module's own: a *Keys. The
	// Authorizer this module ships is a *Rules.
	Authenticator Authenticator
	Authorizer    Authorizer
	// Limits bounds what clients can make the relay hold.
	Limits Limits
	// Logger receives the relay's own records. Nil discards them.
	Logger *slog.Logger

	tls      *tls.Config                          // tests: what Serve listens with when the Authenticator is a fake
	open     func(quill.Config) (topicLog, error) // the storage seam; quill.Open if nil
	syncTail func(dir string) error               // makes a reopened log's newest segment durable; syncNewestSegment if nil
	syncDir  func(dir string) error               // makes a file removed from dir stay removed; atomicfile.SyncDir if nil
	now      func() time.Time                     // the clock; time.Now if nil
	mono     func() time.Duration                 // tests: time since New, as the stream table sees it; the steady part of now if nil
	drain    time.Duration                        // how long Close waits for requests in flight; 30 s if zero
}

// underTest reports whether this is a test binary: testing.Testing, behind a
// variable so that the test of the rule it guards can turn it off.
var underTest = testing.Testing

// ErrConfig reports a Config that cannot be used.
var ErrConfig = errors.New("relay: invalid config")

// The refusals of the routes. Each is one row of the status table in
// docs/protocol.md (not every row is here: classify maps the errors of quill
// and the refusals built where they arise as well); errStorage is the only one
// that is the relay's own fault.
var (
	errClosed       = errors.New("relay: closed")
	errUnknownTopic = errors.New("relay: unknown topic")
	errTooLarge     = errors.New("relay: record too large for the topic")
	errStreamsFull  = errors.New("relay: the principal's stream table is full and no stream is idle")
	errReopening    = errors.New("relay: the topic's log is being reopened")
	errStorage      = errors.New("relay: storage failure")
	errAbandoned    = errors.New("relay: the client gave up while the request waited")
	errLeaseLost    = errors.New("relay: no live lease for that token")
	errNotRewound   = errors.New("relay: the stream has no mark above that sequence")
)

// Server is a relay.
type Server struct {
	cfg    Config
	t0     time.Time // the clock when New ran, with its monotonic reading
	wall0  int64     // t0 in Unix seconds
	auth   *Keys     // the Authenticator, if it is this module's own; nil under a test's fake
	log    *slog.Logger
	topics map[string]*topic

	ctx    context.Context // cancelled by Close, after the in-flight requests have ended
	cancel context.CancelFunc
	bg     sync.WaitGroup // the checkpointer and any reopen in progress

	slots        slots           // requests being served
	enrols       attempts        // calls of /v1/enrol this minute
	rotates      rotations       // calls of /v1/keys/rotate this minute
	waiting      slots           // reads waiting for records
	ctxQuit      context.Context // cancelled when Close begins: waiting reads answer at once
	quitNow      context.CancelFunc
	budget       logbudget.Budget
	connsRefused atomic.Uint64
	liveLeases   atomic.Int64 // consumer leases held, in all: one descriptor each (limits.leases)

	lim    atomic.Pointer[Limits]
	rec    atomic.Pointer[[]ReloadPart] // the record of the reloads (NoteReload); replaced whole, never changed
	tmu    sync.RWMutex                 // the topics map; a topic has its own locks
	reload sync.Mutex                   // one Reload at a time

	mu       sync.Mutex
	closed   bool
	inflight sync.WaitGroup
	servers  []*http.Server
	listens  []*limitListener
	refusals map[string]uint64 // by code
}

// badConfig returns an ErrConfig error with a formatted reason.
func badConfig(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConfig, fmt.Sprintf(format, args...))
}

// validate is the validation New and Check share, in one order so that a
// config with several faults reports the same one from both. auth selects the
// Authenticator and Authorizer checks, which Check leaves out. It applies the
// Limits defaults to c.Limits as a side effect.
func (c *Config) validate(auth bool) error {
	if c.Root == "" {
		return badConfig("Root is required")
	}
	if auth {
		if c.Authenticator == nil || c.Authorizer == nil {
			return badConfig("an Authenticator and an Authorizer are required")
		}
		// Nothing that runs for real takes identity from anything but a key the
		// peer proved (decision 18). A test may supply a fake; a built program
		// cannot, whatever it passes.
		if k, ok := c.Authenticator.(*Keys); !ok && !underTest() {
			return badConfig("the Authenticator must be a *Keys")
		} else if ok && filepath.Clean(k.cfg.Root) != filepath.Clean(c.Root) {
			return badConfig("the Keys were opened on the root %q, not %q", k.cfg.Root, c.Root)
		}
	}
	if err := c.Limits.withDefaults(); err != nil {
		return err
	}
	if c.StreamsPerPrincipal < 0 || c.StreamIdle < 0 || c.StreamTTL < 0 || c.CheckpointInterval < 0 {
		return badConfig("a count or duration is negative")
	}
	if c.CheckpointInterval > 0 && c.CheckpointInterval < minCheckpointInterval {
		return badConfig("checkpoint_interval %v is under the floor of %v", c.CheckpointInterval, minCheckpointInterval)
	}
	return validTopics(c.Topics)
}

func (c *Config) withDefaults() error {
	if err := c.validate(true); err != nil {
		return err
	}
	c.drain = cmp.Or(c.drain, 30*time.Second)
	c.StreamsPerPrincipal = cmp.Or(c.StreamsPerPrincipal, DefaultStreamsPerPrincipal)
	c.StreamIdle = cmp.Or(c.StreamIdle, DefaultStreamIdle)
	c.StreamTTL = cmp.Or(c.StreamTTL, DefaultStreamTTL)
	c.CheckpointInterval = cmp.Or(c.CheckpointInterval, DefaultCheckpointInterval)
	if c.Logger == nil {
		c.Logger = slog.New(slog.DiscardHandler)
	}
	if c.open == nil {
		c.open = openQuill
	}
	if c.syncTail == nil {
		c.syncTail = syncNewestSegment
	}
	if c.syncDir == nil {
		c.syncDir = atomicfile.SyncDir
	}
	if c.now == nil {
		c.now = time.Now
	}
	return nil
}

// validTopics checks a list of declared topics.
func validTopics(topics []Topic) error {
	seen := map[string]bool{}
	for _, t := range topics {
		switch {
		case !codec.ValidName(t.Name):
			return badConfig("topic name %q: %s", t.Name, codec.NameRule())
		case seen[t.Name]:
			return badConfig("topic %q is declared twice", t.Name)
		case t.Log.Dir != "":
			return badConfig("topic %q: Log.Dir is set by the relay", t.Name)
		case t.Log.SyncAppends || t.Log.NoMaintenance:
			return badConfig("topic %q: SyncAppends and NoMaintenance must be off", t.Name)
		}
		seen[t.Name] = true
	}
	return nil
}

// limits returns the limits in force.
func (s *Server) limits() *Limits { return s.lim.Load() }

// topic returns a declared topic, nil if there is none of that name.
func (s *Server) topic(name string) *topic {
	s.tmu.RLock()
	defer s.tmu.RUnlock()
	return s.topics[name]
}

// allTopics returns the declared topics.
func (s *Server) allTopics() []*topic {
	s.tmu.RLock()
	defer s.tmu.RUnlock()
	return slices.Collect(maps.Values(s.topics))
}

// Reload changes the declared topics and the limits to those given, without a
// restart (decision 26). A topic that is new is opened as New opens one. A
// topic that is no longer declared stops being served: its leases end, its
// checkpoint is written if its log is in service and its log is closed, and its
// files stay on disk. A topic whose log is being reopened has no log in
// service, and no checkpoint is written for it. A
// topic that is still declared keeps its log as it was opened: a change to
// its quill configuration is logged, and takes effect at the next start.
//
// The limits apply to requests and connections that arrive from then on. The
// four timeouts are the exception: a listener keeps the ones it started with,
// and a Wait that is not shorter than the shorter of the stored limits' write
// timeout and the serving listeners' is refused. The stored value is part of
// that minimum because a listener started after a reload takes its timeouts
// from the stored limits, so a reload that raises the write timeout first
// clears a refusal that rests on a lowered stored one.
//
// If anything given cannot be used, or a new topic cannot be opened, Reload
// returns the error and nothing has changed. Once the change is made Reload
// returns nil: a removed topic whose log does not close cleanly is logged at
// error level, not returned, because the change cannot then be undone.
func (s *Server) Reload(topics []Topic, limits Limits) error {
	if err := limits.withDefaults(); err != nil {
		return err
	}
	// The timeouts of a listener that is serving do not change, so a raised wait
	// is held against the shorter of the stored limits' write timeout and the
	// serving listeners', not against the one in limits. The message below names
	// that value as the one that is running, and a lowered stored value can be
	// the one it names.
	if running := s.runningWriteTimeout(); limits.Wait >= running {
		return badConfig("limits.wait (%v) must be shorter than limits.write_timeout (%v), which is running and changes only at a restart", limits.Wait, running)
	}
	if err := validTopics(topics); err != nil {
		return err
	}
	s.reload.Lock()
	defer s.reload.Unlock()
	if s.isClosed() {
		return errClosed
	}
	declared := map[string]bool{}
	var added []*topic
	for _, tc := range topics {
		declared[tc.Name] = true
		switch old := s.topic(tc.Name); {
		case old == nil:
			// A Close that began while topics were opening is not held for the
			// rest of them: the ones opened so far are closed, none is registered.
			if s.isClosed() {
				for _, opened := range added {
					opened.close()
				}
				return errClosed
			}
			t := newTopic(s, tc)
			if err := t.load(); err != nil {
				for _, opened := range added {
					opened.close()
				}
				return fmt.Errorf("relay: topic %s: %w", tc.Name, err)
			}
			added = append(added, t)
		case !reflect.DeepEqual(old.declared, tc.Log):
			s.log.Warn("a topic's log configuration changed; it takes effect at the next start", "topic", tc.Name)
		}
	}
	var removed []*topic
	s.tmu.Lock()
	for _, t := range added {
		s.topics[t.name] = t
	}
	for name, t := range s.topics {
		if !declared[name] {
			delete(s.topics, name)
			removed = append(removed, t)
		}
	}
	s.tmu.Unlock()
	s.lim.Store(&limits)
	// The listeners are copied after the limits are stored: Serve reads the
	// limits when it registers a listener, under s.mu, so every listener is
	// either in this copy or was built from the new limits.
	s.mu.Lock()
	listens := slices.Clone(s.listens)
	s.mu.Unlock()
	for _, l := range listens {
		l.mu.Lock()
		l.max, l.perAddr, l.authTimeout = limits.Conns, limits.ConnsPerAddress, limits.AuthTimeout
		l.mu.Unlock()
	}
	for _, t := range added {
		s.log.Info("topic added", "topic", t.name)
	}
	for _, t := range removed {
		s.log.Info("topic removed; its files are left on disk", "topic", t.name)
		if err := t.close(); err != nil {
			// The change is in force and cannot be undone, so this is not
			// returned: an error from Reload means that nothing changed.
			s.log.Error("a removed topic's log did not close cleanly; the reload took effect and its checkpoint was not written", "topic", t.name, "err", err)
		}
	}
	return nil
}

// runningWriteTimeout is the shorter of the stored limits' write timeout and the
// write timeout of every listener that is serving. The stored value is always a
// term: a listener started later is built from it. Reloads reports only the
// listeners' value once one serves, so after a reload that lowered the write
// timeout the two can differ.
func (s *Server) runningWriteTimeout() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	running := s.limits().WriteTimeout
	for _, srv := range s.servers {
		running = min(running, srv.WriteTimeout)
	}
	return running
}

// Check reports whether New would accept cfg under the relay's own rules, apart
// from its Authenticator and Authorizer, without opening anything. It does not
// run quill's validation of each topic's log configuration, which happens when
// New opens the log.
func Check(cfg Config) error {
	return cfg.validate(false)
}

// New opens every declared topic's quill log, which makes this process the
// log's one writer, and rebuilds each topic's stream table from its checkpoint
// and its log. It fails if any topic cannot be opened or rebuilt, leaving none open.
func New(cfg Config) (*Server, error) {
	if err := cfg.withDefaults(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.Root, stateDir), 0o700); err != nil {
		return nil, err
	}
	t0 := cfg.now()
	s := &Server{cfg: cfg, t0: t0, wall0: t0.Unix(), log: cfg.Logger, topics: map[string]*topic{}, refusals: map[string]uint64{}}
	s.auth, _ = cfg.Authenticator.(*Keys)
	s.lim.Store(&s.cfg.Limits)
	s.ctxQuit, s.quitNow = context.WithCancel(context.Background())
	s.ctx, s.cancel = context.WithCancel(context.Background())
	for _, tc := range cfg.Topics {
		t := newTopic(s, tc)
		if err := t.load(); err != nil {
			s.cancel()
			s.quitNow()
			for _, opened := range s.allTopics() {
				opened.close()
			}
			return nil, fmt.Errorf("relay: topic %s: %w", tc.Name, err)
		}
		s.topics[tc.Name] = t
	}
	s.bg.Add(1)
	go s.checkpointer()
	return s, nil
}

// streamNow is the stream table's clock in Unix seconds: the wall clock as New
// read it, plus the time since by the monotonic clock, so that a step of the wall
// clock neither expires streams nor keeps them from idling. The marks in a
// checkpoint are on the same scale.
func (s *Server) streamNow() int64 {
	if s.cfg.mono != nil {
		return s.wall0 + int64(s.cfg.mono()/time.Second)
	}
	return s.wall0 + int64(s.cfg.now().Sub(s.t0)/time.Second)
}

// isClosed reports whether Close has begun.
func (s *Server) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// enter admits one request, unless the server is closing.
func (s *Server) enter() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.inflight.Add(1)
	return true
}

// append stores the records of req that the stream does not have yet and
// returns once every record of req is durable.
func (s *Server) append(ctx context.Context, principal string, src netip.Addr, topic string, req *wire.AppendRequest) (wire.Ack, error) {
	if !s.enter() {
		return wire.Ack{}, errClosed
	}
	defer s.inflight.Done()
	t := s.topic(topic)
	if t == nil {
		return wire.Ack{}, errUnknownTopic
	}
	return t.append(ctx, principal, src, req)
}

// checkpointer writes each changed topic's checkpoint once per interval, and
// takes out of service a log that failed while idle.
func (s *Server) checkpointer() {
	defer s.bg.Done()
	tick := time.NewTicker(s.cfg.CheckpointInterval)
	defer tick.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-tick.C:
			for _, t := range s.allTopics() {
				t.checkpoint()
				t.watch()
			}
		}
	}
}

// Close stops accepting requests and connections, waits up to the drain period
// (30 s) for the requests in flight and then cuts their connections, writes the
// checkpoint of each topic whose log closes cleanly and closes the logs. It
// returns every error a log's final flush met, joined (errors.Join), each naming
// its topic. A second Close does nothing.
func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	servers := s.servers
	s.mu.Unlock()
	s.quitNow()
	// Requests in flight get the drain period to finish; then their connections are cut.
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.drain)
	expired := false
	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			if !expired && errors.Is(err, context.DeadlineExceeded) {
				// Counted before the cut: closing the connections ends the handlers.
				expired = true
				s.log.Warn("drain expired: the requests still in flight were cut", "drain", s.cfg.drain, "cut", s.slots.held())
			}
			srv.Close()
		}
	}
	cancel()
	s.inflight.Wait()
	// A Reload that passed its closed check is still opening topics: it sees
	// closed before the next one, closes those it opened and returns errClosed,
	// and the lock is taken once it has. One that starts after this sees closed
	// and returns errClosed.
	s.reload.Lock()
	defer s.reload.Unlock()
	s.cancel()
	s.bg.Wait()
	var errs []error
	for _, t := range s.allTopics() {
		if err := t.close(); err != nil {
			errs = append(errs, fmt.Errorf("relay: topic %s: %w", t.name, err))
		}
	}
	return errors.Join(errs...)
}

// TopicStat describes one topic. Gaps counts the appends that recorded a gap in
// a stream. Resets, like Reopens and Gaps, runs from the time the relay began
// serving the topic and not from New: a topic added by a reload, or declared
// again after being removed, starts with none.
type TopicStat struct {
	Log               quill.Stats   // the topic log's own statistics; zero while Reopening. Its DiskFull, FlushFailing, BufferedRecords and LastFlushOK say whether the log can store what it is sent, and its StaleConsumers and Dropped say that retention is deleting what a consumer has not read: the stat answer and the SIGUSR1 dump carry them
	Reopening         bool          // the log failed and is being reopened; appends get 503
	Reopens           uint64        // how many times the log failed and was taken out of service to be reopened, since the relay began serving the topic, so a restart starts it at 0 and a reload that keeps the topic does not; the SIGUSR1 dump carries it, and the stat answer as the optional member reopens when it is above zero (Reopening cannot be answered: the stat of a topic whose log is absent is 503 reopening)
	DedupIncomplete   bool          // a rebuild met a gap less than StreamTTL ago: a retry for a stream last seen inside it is stored again
	Streams           int           // streams remembered
	Evicted           uint64        // streams dropped to make room, since the log was last opened; the stat answer and the SIGUSR1 dump carry it
	Expired           uint64        // streams dropped as unused for StreamTTL, since the log was last opened; the stat answer and the SIGUSR1 dump carry it
	Gaps              uint64        // appends that recorded a gap in a stream (one that skipped sequences, as when its edge deleted records before shipping them), since the relay began serving the topic, so a restart starts it at 0 and a reopening of the log does not; a rebuild does not count the gaps it meets; the SIGUSR1 dump carries it
	CheckpointAge     time.Duration // how long since the topic's checkpoint file was last known to hold its stream table, to the second: written, or found with nothing to write at a pass (so at most about checkpoint_interval on a topic that writes, unless the checkpointer is blocked: it is one goroutine that goes through the topics in turn, and a topic whose log is in a stalled fsync holds it in that topic's Sync, so every topic's age grows past the interval meanwhile, and CheckpointFailing does not rise with it, because it says only that the last attempt failed and no attempt has ended); since the relay began serving the topic if none has. It grows without bound while CheckpointFailing; the SIGUSR1 dump carries it, and the stat answer only with CheckpointFailing
	CheckpointFailing bool          // the last attempt to write the topic's checkpoint failed (the `checkpoint not written` Warn says why), so a crash or a restart now loses what the checkpoint keeps beyond the log: the marks of use, the progress of expiry, a reset no record has followed. A write that succeeds ends it; a stop that cannot write the final checkpoint still exits 0 (decision 42)
	HolesUnknown      bool          // a read met a gap that the log's own list of holes (Log.Holes) does not hold, since the log was opened: a segment vanished or was damaged under the running relay, quill lists holes when it opens a log, and so Log.Holes and Log.Records are out of date until the relay restarts (or the log is reopened). The first such read sets it (a read wholly below First is retention and does not); the SIGUSR1 dump carries it, and the stat answer as the optional member holes_unknown when it is set
	Resets            []ResetStat   // the most recent stream resets, oldest first, since the relay began serving the topic (a topic added or declared again by a reload starts with none); at most 16

	// InFlight and SyncWait are read with no lock, so they answer while a disk is stalled. InFlight is how many
	// appends are inside the topic now, from the moment one starts to the moment it returns: waiting for the topic's
	// lock or the log's, or for Sync. A principal's request holds a slot for as long as that, so a count at the
	// limit of limits.per_principal, 8 by default, is how another topic's 429 principal_busy is explained. SyncWait is the time
	// since the oldest wait of the current busy stretch began, the moment an append began to wait for Sync when none
	// was waiting, so it grows while the flush stalls, and can be longer than any one wait when waits overlap without a gap
	// (an upper bound for the oldest wait still going, not a measurement of it); when none is waiting it is how long
	// the last Sync took. The SIGUSR1 dump carries both.
	InFlight int
	SyncWait time.Duration
	// LogUnread says that Stat did not get the figures that need the topic's lock and the log's within a quarter of a
	// second, which a stalled fsync causes: quill's flush holds the log's lock through the fsync. Every other field of
	// the topic but InFlight and SyncWait is then zero and means nothing (a zero Log is not an empty log, and Reopening
	// false is not a log in service). The SIGUSR1 dump says so instead of printing them.
	LogUnread bool
}

// ResetStat is one stream reset: an operator's decision that an edge log was
// restored to an older state (decision 9).
type ResetStat struct {
	At        time.Time
	Principal string
	StreamID  [16]byte
	From, To  uint64 // the mark before and after
	Reason    string
}

// Stat describes a Server. Refusals is by error code; the key client_gone holds
// the requests whose client gave up and is not an error code.
type Stat struct {
	Topics       map[string]TopicStat
	Refusals     map[string]uint64 // requests refused, by error code, since New
	Conns        int               // connections open now
	ConnsRefused uint64            // connections closed on arrival because Limits.Conns were open, or Limits.ConnsPerAddress from their address
	// Reload says, for each part a reload changes, when it was last applied, when a reload last tried and why the last try
	// failed, the topics served and the limits the relay runs on (the timeouts being the listeners' own, which a reload does
	// not change): a failed reload keeps what was in force and logs it once, and this is how a relay that has run since then
	// is asked what it is running on. Parts holds what NoteReload was told; Topics and Limits are the server's own; the SIGUSR1 dump carries it. Stat waits up to a
	// quarter of a second for the topics' locks (TopicStat.LogUnread); Reloads returns the same value without any.
	Reload ReloadStat
}

// Stat returns the state of every topic. It does not wait on a stalled disk: a topic whose
// locked figures it could not read in a quarter of a second has TopicStat.LogUnread set.
func (s *Server) Stat() Stat {
	st := Stat{Topics: map[string]TopicStat{}, ConnsRefused: s.connsRefused.Load(), Reload: s.Reloads()}
	s.mu.Lock()
	st.Refusals = maps.Clone(s.refusals)
	listens := s.listens
	s.mu.Unlock()
	for _, l := range listens {
		l.mu.Lock()
		st.Conns += l.open
		l.mu.Unlock()
	}
	// Every topic's read starts before any is waited for, and they share one wait: a relay whose
	// disks are all stalled answers in statWait, not in statWait for each topic.
	topics := s.allTopics()
	runs := make([]*probeRun, len(topics))
	for i, t := range topics {
		runs[i] = t.startProbe()
	}
	ctx, cancel := context.WithTimeout(context.Background(), statWait)
	defer cancel()
	for i, t := range topics {
		st.Topics[t.name] = t.stat(ctx, runs[i])
	}
	return st
}
