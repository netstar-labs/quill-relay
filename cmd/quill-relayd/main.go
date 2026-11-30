// Command quill-relayd is the relay daemon.
//
//	quill-relayd -config FILE [-check]
//
// It serves the topics its configuration file declares, over TLS 1.3, to
// clients whose keys are bound to principals (docs/userguide.md). -check
// reads the configuration, the key files and the access file, applies the
// relay's own rules, says what is wrong, and exits. It opens no log, so
// quill's per-log limits are checked when each log opens at start.
//
// Signals:
//
//	SIGHUP   read the configuration, the access file and the key files again:
//	         topics are added and removed; limits other than the four timeouts,
//	         access rules and the relay's keys change, with no restart; listen,
//	         root, the access file's path, a declared topic's log configuration,
//	         the four timeouts and the stream and key settings change only at
//	         a restart (a reload that finds one changed says so)
//	SIGUSR1  log the relay's state: topics, connections, refusals and what the
//	         last reload did to each part, at the lowest of Info, Warn and
//	         Error that log_level lets through
//	SIGTERM, SIGINT   stop: finish the requests in flight, write the
//	         checkpoints, close the logs. While the logs are still opening at
//	         start, the stop ends the process at once, without waiting for them;
//	         during a reload, it stops the reload after the topic it is opening
package main

import (
	"time"

	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/netstar-labs/quill-relay/internal/config"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/server"
)

// version is stamped by the build script.
var version = "dev"

// newServer opens the topics; the tests replace it with one that waits.
var newServer = server.New

// statServer and statBound are how a reload counts the topics served: Stat waits
// at most a quarter of a second for the topics' locks, and the bound here guards
// the reload against anything else that stops it; the dump takes its Stat through statServer too, after it has written
// what the reload record says. The tests replace them.
var (
	statServer = (*server.Server).Stat
	statBound  = 2 * time.Second
)

// reloadParts are the parts a reload applies one by one, as the record of the
// reloads (server.ReloadPart) names them, in the order the dump lists them. The
// topics and the limits are one part.
var reloadParts = []string{partAccess, partKeys, partTopics}

const (
	partAccess = "access"
	partKeys   = "keys"
	partTopics = "topics"
)

// reaping counts the openings run left behind on a stop, each closing what it
// opens; the process is ending, so only a test waits for it.
var reaping sync.WaitGroup

// flushLogWait is the longest a stop waits for the queued log records to be
// written to stderr.
const flushLogWait = 2 * time.Second

// The exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// The signals the daemon handles. docs/reference.md has a row for each, and a
// test holds it to these.
var (
	stopSignals  = []os.Signal{os.Interrupt, syscall.SIGTERM}
	reloadSignal = syscall.SIGHUP
	stateSignal  = syscall.SIGUSR1
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), stopSignals...)
	defer stop()
	// The first signal ends ctx and gives the signals back: a second one ends the
	// program, even while it is closing or in a request that ignores ctx.
	go func() { <-ctx.Done(); stop() }()
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, reloadSignal, stateSignal)
	os.Exit(run(ctx, os.Args[1:], os.Stderr, signals, nil))
}

// declare declares the flags on fs. It is the one declaration of them: a test
// holds the "quill-relayd" section of docs/reference.md to it.
func declare(fs *flag.FlagSet) (path *string, check *bool) {
	return fs.String("config", "", "the configuration file"),
		fs.Bool("check", false, "check the configuration and exit")
}

// run is the daemon. It serves until ctx ends. serving, if not nil, is told
// the address once the relay is listening.
func run(ctx context.Context, args []string, stderr io.Writer, signals <-chan os.Signal, serving func(addr string)) int {
	fs := flag.NewFlagSet("quill-relayd", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path, check := declare(fs)
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 || *path == "" {
		fmt.Fprintln(stderr, "usage: quill-relayd -config FILE [-check]")
		return exitUsage
	}
	cfg, err := config.Load(*path)
	if err != nil {
		fmt.Fprintf(stderr, "quill-relayd: %v\n", err)
		return exitError
	}
	level := new(slog.LevelVar)
	setLevel := func(c *config.File) { l, _ := c.Level(); level.Set(l) }
	setLevel(cfg)
	// One logger for the relay and for quill's logs, and it never blocks its
	// caller: a stderr that stops draining, a pipe nobody reads, must not hold
	// the loop that hears a stop, nor a request that is being refused.
	logCtx, stopLog := context.WithCancel(context.Background())
	defer stopLog()
	logger, flushLog := config.Async(logCtx, slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level})), 1024)
	quillLogger := logger
	// Deferred after stopLog, so it runs first: the queue is written, and the
	// count of what was dropped said, before logCtx ends the writer. The wait is
	// bounded so that a stuck stderr cannot hold a stop.
	defer flushLog(flushLogWait)
	fail := func(what string, err error) int {
		logger.Error(what, "err", err)
		return exitError
	}

	if *check {
		// Nothing is opened or made: a running relay holds the logs and the bindings.
		pin, err := checkFiles(cfg, logger, quillLogger)
		if err != nil {
			return fail("the configuration", err)
		}
		fmt.Fprintf(stderr, "quill-relayd: %s is usable; the relay's key is %s\n", *path, pin)
		return exitOK
	}
	auth, err := server.OpenKeys(cfg.Keys())
	if err != nil {
		return fail("the relay's keys", err)
	}
	defer auth.Close()
	announced := nextPin(cfg.NextKey)
	rules, err := server.LoadRules(cfg.Access)
	if err != nil {
		return fail("the access file", err)
	}
	sc := cfg.Server(logger, quillLogger)
	sc.Authenticator, sc.Authorizer = auth, rules
	// Opening the logs is not interruptible: server.New takes no context. A stop
	// during it ends the process without waiting, as a kill would, which quill's
	// logs survive; nothing is in flight, and nothing but the logs is open.
	opened := make(chan opening, 1)
	go func() { s, err := newServer(sc); opened <- opening{s, err} }()
	var s *server.Server
	select {
	case o := <-opened:
		if o.err != nil {
			return fail("starting", o.err)
		}
		s = o.s
		// What the start applied is the first entry of the record; the dump says
		// of a part that no reload has touched that it is as the start left it.
		for _, part := range reloadParts {
			s.NoteReload(part, nil)
		}
	case <-ctx.Done():
		logger.Info("stopping: the logs were still opening; not waiting for them")
		reaping.Add(1)
		go func() {
			defer reaping.Done()
			if o := <-opened; o.s != nil {
				o.s.Close()
			}
		}()
		return exitOK
	}
	if ctx.Err() != nil {
		logger.Info("stopping: before serving")
		if err := s.Close(); err != nil {
			return fail("closing", err)
		}
		logger.Info("stopped")
		return exitOK
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		s.Close()
		return fail("listening", err)
	}
	logger.Info("serving", append([]any{"version", version, "addr", ln.Addr().String(), "root", cfg.Root, "topics", len(cfg.Topics), "key", auth.Pin(), "next_key", nextKey(announced)}, bindingsState(logger, auth)...)...)
	served := make(chan error, 1)
	go func() { served <- s.Serve(ln) }()
	if serving != nil {
		serving(ln.Addr().String())
	}
	// A reload runs beside the loop, so that a stop is heard while it opens
	// topics: Close makes the reload stop after the topic it is on.
	var reloading chan struct{}
	for {
		in := signals
		if reloading != nil {
			in = nil // one reload at a time; a signal waits in the channel
		}
		select {
		case <-ctx.Done():
			logger.Info("stopping: finishing the requests in flight")
			err := s.Close()
			if reloading != nil {
				<-reloading
			}
			if err != nil {
				return fail("closing", err)
			}
			if err := <-served; err != nil {
				return fail("serving", err)
			}
			logger.Info("stopped")
			return exitOK
		case err := <-served:
			s.Close()
			if reloading != nil {
				<-reloading
			}
			return fail("serving", errors.Join(err, errors.New("the listener ended")))
		case <-reloading:
			reloading = nil
		case sig := <-in:
			if sig == stateSignal {
				logState(logger, s, announced)
				continue
			}
			reloading = make(chan struct{})
			go func(done chan struct{}) {
				defer close(done)
				reload(logger, *path, cfg, s, auth, &announced, rules, quillLogger, setLevel)
			}(reloading)
		}
	}
}

// opening is what server.New returned.
type opening struct {
	s   *server.Server
	err error
}

// checkFiles reads everything the daemon would read at start, and returns
// the relay's key.
func checkFiles(cfg *config.File, logger, quillLogger *slog.Logger) (keys.ID, error) {
	if err := cfg.Keys().Check(); err != nil {
		return keys.ID{}, err
	}
	key, err := keys.Load(cfg.Key)
	if err != nil {
		return keys.ID{}, err
	}
	if cfg.NextKey != "" {
		if _, err := keys.Load(cfg.NextKey); err != nil {
			return keys.ID{}, err
		}
	}
	if _, err := server.LoadRules(cfg.Access); err != nil {
		return keys.ID{}, err
	}
	return keys.IDOf(key.Key), server.Check(cfg.Server(logger, quillLogger))
}

// reload reads the configuration again and applies what can change without a
// restart. The access rules, the keys, and the topics together with the limits
// stand alone: one that cannot be applied is logged and leaves that part as it
// was. The topics and the limits are one part, so neither changes if either
// cannot be applied. announced is the pin of the next key the clients were last
// told, "" for none: it is kept between reloads.
//
// Each part's try is recorded in s (NoteReload), whether it applied or not: the
// record is the relay's own state, which the dump reads back from Stat, and the
// daemon keeps no copy of it.
func reload(logger *slog.Logger, path string, was *config.File, s *server.Server, auth *server.Keys, announced *string, rules *server.Rules, quillLogger *slog.Logger, setLevel func(*config.File)) {
	cfg, err := config.Load(path)
	if err != nil {
		logger.Error("reload: the configuration cannot be used; nothing changed", "err", err)
		// No part was tried, and none was applied: each one's last try failed with this.
		for _, part := range reloadParts {
			s.NoteReload(part, err)
		}
		return
	}
	for _, fixed := range changedAtRestart(was, cfg) {
		logger.Warn("reload: this setting changes only at a restart", "setting", fixed.name, "in_force", fixed.was, "in_file", fixed.now)
	}
	setLevel(cfg)
	failed := false
	step := func(part, what string, err error) {
		s.NoteReload(part, err)
		if err != nil {
			failed = true
			logger.Error("reload: "+what+" not changed", "err", err)
		}
	}
	step(partAccess, "the access rules were", rules.Reload())
	pinWas := auth.Pin()
	rekeyed := auth.Rekey(cfg.Key, cfg.NextKey)
	step(partKeys, "the relay's keys were", rekeyed)
	summary := []any{"complete", nil, "topics", 0, "key", auth.Pin()}
	if rekeyed == nil {
		if pin := auth.Pin(); pin != pinWas {
			// One Warn for a change of key, whichever it is: both say what it costs.
			if pin != *announced {
				// Not refused: a swap after a compromise is deliberate. But it is not the
				// planned step, and the operator should hear what it costs.
				logger.Warn("reload: the relay's key changed to a key that was not announced as next_key first; a client that has made no request since holds only the old key and will not accept the relay until it is given the new one",
					"was", pinWas, "now", pin)
				summary = append(summary, "key_announced", false)
			} else {
				// The planned step 2. The relay does not know which clients have made a
				// request since the announcement, so it says what the step costs those.
				logger.Warn("reload: the relay's key changed to the key announced as next_key; a client that has made no request since the announcement holds only the old key and will not accept the relay until it is given the new one",
					"was", pinWas, "now", pin)
			}
		}
		*announced = nextPin(cfg.NextKey)
	}
	summary = append(summary, "next_key", nextKey(*announced))
	step(partTopics, "the topics and limits were", s.Reload(cfg.ServerTopics(quillLogger), cfg.ServerLimits()))
	// topics is what the relay serves now, which is not what the file declares
	// when the topics and limits could not be applied. Stat waits up to a
	// quarter of a second for the topics' locks, which a stuck log call holds: the count is bounded too, so that
	// the line that summarises the reload is written either way.
	summary[1], summary[3] = !failed, servedTopics(logger, s)
	logger.Info("reloaded", append(summary, bindingsState(logger, auth)...)...)
}

// bindingsState says what the relay's own bindings are, as auth reports them,
// and returns the attributes for the line that summarises a start or a reload:
// bound_keys and pending_tokens, or bindings_err when they cannot be read. The
// daemon keeps no second reader: a file that is read and made, or lost, between
// two of its looks would read as something the relay does not decide.
//
// No file found is a legitimate first start, so it is an Info and claims only
// what was found. Bindings that cannot be read are a guarantee that has
// stopped (decision 66), so that is a Warn with the error.
func bindingsState(logger *slog.Logger, auth *server.Keys) []any {
	found, bound, pending, err := auth.Bindings()
	switch {
	case err != nil:
		logger.Warn("the bindings cannot be read: every request is answered 503 until they can", "err", err)
		return []any{"bindings_err", err.Error()}
	case !found:
		logger.Info("no bindings file found: no key is bound and no token is pending")
	}
	return []any{"bound_keys", bound, "pending_tokens", pending}
}

// servedTopics is the number of topics s serves, or "unknown" when a topic does
// not answer within statBound.
func servedTopics(logger *slog.Logger, s *server.Server) any {
	count := make(chan int, 1) // buffered: the goroutine ends when Stat does, read or not
	go func() { count <- len(statServer(s).Topics) }()
	timer := time.NewTimer(statBound)
	defer timer.Stop()
	select {
	case n := <-count:
		return n
	case <-timer.C:
		logger.Warn("reload: the topics served could not be counted: a topic did not answer; topics is unknown", "waited", statBound.String())
		return "unknown"
	}
}

// nextKey is how a log line names the next key the relay announces: its pin, or
// "none" when no next key is announced.
func nextKey(announced string) string {
	if announced == "" {
		return "none"
	}
	return announced
}

// nextPin returns the pin of the key in file, "" if file is empty or cannot be read.
func nextPin(file string) string {
	if file == "" {
		return ""
	}
	f, err := keys.Load(file)
	if err != nil {
		return ""
	}
	return keys.IDOf(f.Key).String()
}

// setting is one setting that differs between the file the relay started with and the file now.
type setting struct{ name, was, now string }

// changedAtRestart lists the settings that differ and that only a restart applies:
// the listener, the root and the access file's path, and the ones the
// configuration's documentation says "change only at a restart". A reload that
// logs "complete" while ignoring one of these leaves the operator believing it took.
// A setting a file leaves out runs at its default, so that is the value compared
// and reported: "0s" is what the file says, not what is in force.
func changedAtRestart(was, now *config.File) []setting {
	var out []setting
	add := func(name string, a, b any) {
		if sa, sb := fmt.Sprint(a), fmt.Sprint(b); sa != sb {
			out = append(out, setting{name, sa, sb})
		}
	}
	both := func(name string, a, b, def time.Duration) {
		add(name, cmp.Or(a, def), cmp.Or(b, def))
	}
	add("listen", was.Listen, now.Listen)
	add("root", was.Root, now.Root)
	add("access", was.Access, now.Access)
	add("streams_per_principal", cmp.Or(was.StreamsPerPrincipal, server.DefaultStreamsPerPrincipal), cmp.Or(now.StreamsPerPrincipal, server.DefaultStreamsPerPrincipal))
	both("stream_idle", time.Duration(was.StreamIdle), time.Duration(now.StreamIdle), server.DefaultStreamIdle)
	both("stream_ttl", time.Duration(was.StreamTTL), time.Duration(now.StreamTTL), server.DefaultStreamTTL)
	both("checkpoint_interval", time.Duration(was.CheckpointInterval), time.Duration(now.CheckpointInterval), server.DefaultCheckpointInterval)
	both("key_grace", time.Duration(was.KeyGrace), time.Duration(now.KeyGrace), server.DefaultGrace)
	both("limits.header_timeout", time.Duration(was.Limits.HeaderTimeout), time.Duration(now.Limits.HeaderTimeout), server.DefaultHeaderTimeout)
	both("limits.read_timeout", time.Duration(was.Limits.ReadTimeout), time.Duration(now.Limits.ReadTimeout), server.DefaultReadTimeout)
	both("limits.write_timeout", time.Duration(was.Limits.WriteTimeout), time.Duration(now.Limits.WriteTimeout), server.DefaultWriteTimeout)
	both("limits.idle_timeout", time.Duration(was.Limits.IdleTimeout), time.Duration(now.Limits.IdleTimeout), server.DefaultIdleTimeout)
	return out
}

// logState writes the relay's state to its log, at the lowest of Info, Warn
// and Error that the log's level lets through: the state is what the signal
// asks for, so it is not hidden by a level that keeps only warnings or errors,
// and it is not raised to Error beyond what the level needs, where an alert on
// errors would take it for a fault. announced is the pin of the next key the
// relay announces, "" for none.
func logState(logger *slog.Logger, s *server.Server, announced string) {
	ctx := context.Background()
	level := slog.LevelError
	for _, l := range []slog.Level{slog.LevelInfo, slog.LevelWarn} {
		if logger.Handler().Enabled(ctx, l) {
			level = l
			break
		}
	}
	// What the last reload did to each part, from the relay's own record: a part
	// whose last try failed is still the one that was in force before it. It is
	// read before Stat, which waits up to a quarter of a second for the topics'
	// locks, so that what a reload did is said first.
	rs := s.Reloads()
	for _, p := range rs.Parts {
		appliedAt := "never"
		if !p.LastOK.IsZero() {
			appliedAt = p.LastOK.UTC().Format(time.RFC3339)
		}
		errText := "none"
		if p.Err != "" {
			errText = p.Err
		}
		attrs := []any{"part", p.Name, "applied_at", appliedAt, "last_attempt", p.LastAttempt.UTC().Format(time.RFC3339), "ok", p.OK, "err", errText}
		if p.Name == partKeys {
			attrs = append(attrs, "next_key", nextKey(announced))
		}
		if p.Name == partTopics {
			// The limits are the ones the relay runs on: the four timeouts are
			// the listener's own, which a reload does not change.
			attrs = append(attrs, "topics", strings.Join(rs.Topics, ","), "limits", fmt.Sprintf("%+v", rs.Limits))
		}
		logger.Log(ctx, level, "state", attrs...)
	}
	st := statServer(s)
	logger.Log(ctx, level, "state", "connections", st.Conns, "connections_refused", st.ConnsRefused, "refusals", fmt.Sprint(st.Refusals))
	for name, t := range st.Topics {
		if t.LogUnread {
			// A stalled fsync holds the log's lock, so Stat did not get the figures that need it, and
			// the zeros of the rest would read as an empty topic. What needs no lock is what shows
			// the stall: how many appends are inside the topic and how long Sync has been waited for.
			logger.Log(ctx, level, "state", "topic", name, "locked_figures", "not_read", "in_flight", t.InFlight, "sync_wait", t.SyncWait)
			continue
		}
		lastOK := "none"
		if !t.Log.LastFlushOK.IsZero() {
			lastOK = t.Log.LastFlushOK.UTC().Format(time.RFC3339)
		}
		staleList := "none"
		if len(t.Log.StaleConsumers) > 0 {
			staleList = strings.Join(t.Log.StaleConsumers, ",")
		}
		holeList := "none"
		if len(t.Log.Holes) > 0 {
			ranges := make([]string, len(t.Log.Holes))
			for i, h := range t.Log.Holes {
				ranges[i] = fmt.Sprintf("%d-%d", h.From, h.To)
			}
			holeList = strings.Join(ranges, ",")
		}
		// While the log is being reopened it is absent, and the zeros of its
		// statistics would read as an empty topic: reopening=true stands in for
		// head, first, bytes, records and holes.
		attrs := []any{"topic", name}
		if !t.Reopening {
			attrs = append(attrs, "head", t.Log.Head, "first", t.Log.First, "bytes", t.Log.Bytes, "records", t.Log.Records, "holes", holeList)
		}
		attrs = append(attrs, "holes_unknown", t.HolesUnknown,
			"streams", t.Streams, "evicted", t.Evicted, "expired", t.Expired, "gaps", t.Gaps, "checkpoint_age", t.CheckpointAge, "checkpoint_failing", t.CheckpointFailing, "reopening", t.Reopening, "reopens", t.Reopens, "dedup_incomplete", t.DedupIncomplete, "resets", len(t.Resets),
			"disk_full", t.Log.DiskFull, "flush_failing", t.Log.FlushFailing, "buffered_records", t.Log.BufferedRecords, "last_flush_ok", lastOK,
			"stale_consumers", staleList, "dropped_segments", t.Log.Dropped,
			"locked_figures", "read", "in_flight", t.InFlight, "sync_wait", t.SyncWait)
		logger.Log(ctx, level, "state", attrs...)
	}
}
