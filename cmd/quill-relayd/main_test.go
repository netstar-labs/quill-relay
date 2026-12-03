package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/config"
	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// site is a relay's files: its key, its access file, its configuration.
type site struct {
	t                         *testing.T
	dir, root, config, access string
	relay                     *keystest.Relay
}

func newSite(t *testing.T) *site {
	s := &site{t: t, dir: t.TempDir()}
	s.root, s.config, s.access = filepath.Join(s.dir, "root"), filepath.Join(s.dir, "relay.json"), filepath.Join(s.dir, "access.json")
	s.relay = keystest.NewRelay(s.dir)
	keystest.WriteAccess(s.access, `{"edge":{"append":["events"],"read":["events"]}}`)
	s.write(`"topics":{"events":{"retention":"-1s"}}`)
	return s
}

// write writes the configuration: the fixed part and rest.
func (s *site) write(rest string) {
	s.t.Helper()
	content := fmt.Sprintf(`{"listen":"127.0.0.1:0","root":%q,"key":%q,"access":%q,%s}`, s.root, s.relay.KeyFile, s.access, rest)
	if err := os.WriteFile(s.config, []byte(content), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

// daemon is a running quill-relayd.
type daemon struct {
	t       *testing.T
	addr    string
	log     *keystest.Buffer
	signals chan os.Signal
	stop    context.CancelFunc
	exit    chan int
	done    chan struct{} // closed when run has returned
}

func (s *site) start() *daemon {
	s.t.Helper()
	log := &keystest.Buffer{}
	return s.startOn(log, log)
}

// startOn starts the daemon with its standard error going to out. log is where
// the test reads what out kept.
func (s *site) startOn(out io.Writer, log *keystest.Buffer) *daemon {
	s.t.Helper()
	d := &daemon{t: s.t, log: log, signals: make(chan os.Signal, 4), exit: make(chan int, 1), done: make(chan struct{})}
	var ctx context.Context
	ctx, d.stop = context.WithCancel(context.Background())
	addr := make(chan string, 1)
	go func() {
		defer close(d.done)
		d.exit <- run(ctx, []string{"-config", s.config}, out, d.signals, func(a string) { addr <- a })
	}()
	select {
	case d.addr = <-addr:
	case code := <-d.exit:
		s.t.Fatalf("the daemon exited %d:\n%s", code, d.log.String())
	}
	// The daemon writes its checkpoints as it closes: the test's directory
	// is removed only after it has.
	s.t.Cleanup(func() { d.stop(); <-d.done })
	return d
}

func (d *daemon) wait(what string) {
	d.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(d.log.String(), what); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			d.t.Fatalf("the daemon never logged %q:\n%s", what, d.log.String())
		}
	}
}

func (d *daemon) end() int {
	d.stop()
	return <-d.exit
}

func (s *site) client(d *daemon, principal string) (*client.Client, string) {
	s.t.Helper()
	path, id := s.relay.Client(s.dir, "https://"+d.addr)
	keystest.Bind(s.root, id, principal)
	c, err := client.Dial(client.Options{Identity: path, RequestTimeout: 5 * time.Second})
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { c.Close() })
	return c, path
}

func appendTo(c *client.Client, topic string, first uint64, n int) (client.Ack, error) {
	recs := make([]client.StreamRecord, n)
	for i := range recs {
		recs[i].Payload = fmt.Appendf(nil, "record %d", first+uint64(i))
	}
	return c.Stream(topic, [16]byte{1}).Append(context.Background(), first, recs)
}

// The daemon's life: it serves, reloads on SIGHUP what can change without a
// restart, says its state on SIGUSR1, and stops cleanly; started again, it
// has what it had.
func TestTheDaemonServesReloadsAndStops(t *testing.T) {
	s := newSite(t)
	d := s.start()
	d.wait("serving")
	if log := d.log.String(); !strings.Contains(log, "key="+s.relay.Pin.String()) || !strings.Contains(log, "topics=1") {
		t.Fatalf("the start line:\n%s", log)
	}
	c, identity := s.client(d, "edge")
	if _, err := appendTo(c, "events", 1, 3); err != nil {
		t.Fatal(err)
	}
	d.signals <- syscall.SIGUSR1
	d.wait("topic=events head=3")
	d.wait("connections=1")

	// SIGHUP: a topic, the access rules, the relay's next key and the log level.
	if _, err := appendTo(c, "audit", 1, 1); err == nil {
		t.Fatal("a topic that is not declared took a record")
	}
	next := keystest.NewRelay(t.TempDir())
	keystest.WriteAccess(s.access, `{"edge":{"append":["events","audit"],"read":["events"]}}`)
	s.write(fmt.Sprintf(`"topics":{"events":{"retention":"-1s"},"audit":{}},"next_key":%q,"log_level":"debug","limits":{"read_records":2}`, next.KeyFile))
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=true topics=2")
	if _, err := appendTo(c, "audit", 1, 1); err != nil {
		t.Fatalf("the added topic: %v", err)
	}
	if recs, err := c.Reader("events").Read(1, 100); err != nil || len(recs) != 2 {
		t.Fatalf("a read under the new limit: %d records, %v", len(recs), err)
	}
	if f, _ := keys.Load(identity); len(f.Pins) != 2 || f.Pins[1] != next.Pin {
		t.Fatalf("the client's pins after the next key was announced: %v", f.Pins)
	}

	// A configuration that cannot be used changes nothing, and the relay goes on.
	good, _ := os.ReadFile(s.config)
	os.WriteFile(s.config, []byte(`{"listen":`), 0o600)
	d.signals <- syscall.SIGHUP
	d.wait("nothing changed")
	// One part that cannot be applied leaves that part alone and applies the rest.
	keystest.WriteAccess(s.access, `{"edge":{"append":["events"],"read":["events"]},"edge":{}}`)
	os.WriteFile(s.config, []byte(fmt.Sprintf(`{"listen":"127.0.0.1:0","root":"/elsewhere","key":%q,"access":%q,"topics":{"events":{"retention":"-1s"}}}`, s.relay.KeyFile, s.access)), 0o600)
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=false topics=1")
	d.wait("the access rules were not changed")
	d.wait("setting=root")
	if _, err := appendTo(c, "events", 4, 1); err != nil {
		t.Fatalf("after reloads that failed: %v", err)
	}
	if _, err := appendTo(c, "audit", 2, 1); err == nil {
		t.Fatal("the topic that was removed took a record")
	}
	os.WriteFile(s.config, good, 0o600)

	if code := d.end(); code != exitOK || !strings.Contains(d.log.String(), "stopped") {
		t.Fatalf("stopping: exit %d\n%s", code, d.log.String())
	}
	// Started again: the records are there and a retry is still a duplicate.
	keystest.WriteAccess(s.access, `{"edge":{"append":["events","audit"],"read":["events"]}}`)
	d = s.start()
	c, _ = s.client(d, "edge")
	if ack, err := appendTo(c, "events", 1, 5); err != nil || ack.Duplicates != 4 || ack.Accepted != 1 {
		t.Fatalf("a retry after the restart: %+v, %v", ack, err)
	}
	if ack, err := appendTo(c, "audit", 1, 1); err != nil || ack.Duplicates != 1 {
		t.Fatalf("the topic that was removed and declared again: %+v, %v", ack, err)
	}
	if code := d.end(); code != exitOK {
		t.Fatalf("stopping again: exit %d", code)
	}
}

func TestUsageCheckAndStartupErrors(t *testing.T) {
	s := newSite(t)
	run := func(args ...string) (int, string) {
		var out bytes.Buffer
		return run(context.Background(), args, &out, nil, nil), out.String()
	}
	for name, args := range map[string][]string{"no flags": nil, "a stray word": {"-config", s.config, "now"}, "an unknown flag": {"-conf", s.config}} {
		if code, out := run(args...); code != exitUsage || !strings.Contains(out, "usage:") {
			t.Errorf("%s: exit %d, %s", name, code, out)
		}
	}
	if code, out := run("-config", s.config, "-check"); code != exitOK || !strings.Contains(out, "is usable") || !strings.Contains(out, s.relay.Pin.String()) {
		t.Errorf("-check of a good configuration: exit %d, %s", code, out)
	}
	if _, err := os.Stat(s.root); err == nil {
		t.Error("-check made the root")
	}
	bad := func(name, says string, edit func()) {
		t.Helper()
		edit()
		for _, args := range [][]string{{"-config", s.config, "-check"}, {"-config", s.config}} {
			if code, out := run(args...); code != exitError || !strings.Contains(out, says) {
				t.Errorf("%s %v: exit %d, %s; want %q", name, args[1:], code, out, says)
			}
		}
		keystest.WriteAccess(s.access, `{}`)
		s.write(`"topics":{"events":{}}`)
	}
	bad("an unknown field", "unknown", func() { s.write(`"topic":{}`) })
	bad("a bad topic name", "topic name", func() { s.write(`"topics":{"Events":{}}`) })
	bad("a negative limit", "negative", func() { s.write(`"limits":{"conns":-1}`) })
	bad("a negative key grace", "Grace must not be negative", func() { s.write(`"topics":{"events":{}},"key_grace":"-1h"`) })
	bad("a bad access file", "access file", func() { os.WriteFile(s.access, []byte("{"), 0o600) })
	bad("a missing key", "no such file", func() { s.write(`"next_key":"/nonexistent/next.key"`) })
	// A port that is taken.
	d := s.start()
	os.WriteFile(s.config, []byte(fmt.Sprintf(`{"listen":%q,"root":%q,"key":%q,"access":%q}`, d.addr, filepath.Join(s.dir, "root2"), s.relay.KeyFile, s.access)), 0o600)
	if code, out := run("-config", s.config); code != exitError || !strings.Contains(out, "listening") {
		t.Errorf("a port that is taken: exit %d, %s", code, out)
	}
}

// -check refuses a listen value that is not host:port, as a start does.
func TestCheckRefusesAListenValueThatStartRefuses(t *testing.T) {
	s := newSite(t)
	for _, listen := range []string{"127.0.0.1", "nonsense", " "} {
		content := fmt.Sprintf(`{"listen":%q,"root":%q,"key":%q,"access":%q}`, listen, s.root, s.relay.KeyFile, s.access)
		if err := os.WriteFile(s.config, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"-config", s.config, "-check"}, {"-config", s.config}} {
			var out bytes.Buffer
			if code := run(context.Background(), args, &out, nil, nil); code != exitError || !strings.Contains(out.String(), "host:port") {
				t.Errorf("listen %q %v: exit %d, %s", listen, args[2:], code, out.String())
			}
		}
	}
}

// Decision 18, on a built program: server.New refuses an authenticator that
// is not Keys when the program is not a test. The program is written here,
// built with the go command and run; it exists nowhere else.
func TestABuiltProgramCannotUseAFakeAuthenticator(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir, err := os.MkdirTemp(".", "zz-fake-auth-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	program := `package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/netstar-labs/quill-relay/server"
)

type anyone struct{}

func (anyone) Authenticate(*http.Request) (string, error) { return "anyone", nil }
func (anyone) Authorize(server.Access) bool               { return true }

func main() {
	s, err := server.New(server.Config{Root: os.Args[1], Authenticator: anyone{}, Authorizer: anyone{}})
	if err != nil {
		fmt.Println("refused:", err)
		return
	}
	s.Close()
	fmt.Println("started")
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(program), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./"+dir, t.TempDir())
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "refused:") || !strings.Contains(string(out), "*Keys") {
		t.Fatalf("a built program with a fake authenticator: %v\n%s", err, out)
	}
}

// A reload that cannot apply a setting must say so, whichever setting it is: the
// ones the configuration's documentation says change only at a restart used to be
// ignored without a word while the log said the reload was complete.
func TestAReloadNamesEverySettingThatChangesOnlyAtARestart(t *testing.T) {
	was := &config.File{Listen: "a:1", Root: "/r", Access: "/a", StreamsPerPrincipal: 10, KeyGrace: config.Duration(time.Hour)}
	now := *was
	if got := changedAtRestart(was, &now); len(got) != 0 {
		t.Fatalf("an unchanged file reports %+v", got)
	}
	now = *was
	now.Listen, now.Root, now.Access = "b:2", "/s", "/b"
	now.StreamsPerPrincipal, now.StreamIdle, now.StreamTTL = 11, config.Duration(time.Minute), config.Duration(time.Hour)
	now.CheckpointInterval, now.KeyGrace = config.Duration(time.Second), config.Duration(2*time.Hour)
	now.Limits.HeaderTimeout, now.Limits.ReadTimeout, now.Limits.WriteTimeout, now.Limits.IdleTimeout = 1, 2, 3, 4
	got := map[string]bool{}
	for _, c := range changedAtRestart(was, &now) {
		got[c.name] = true
	}
	fields := map[string]bool{}
	for _, f := range config.Fields() {
		fields[f.Name] = true
	}
	for _, name := range []string{"listen", "root", "access", "streams_per_principal", "stream_idle", "stream_ttl", "checkpoint_interval", "key_grace",
		"limits.header_timeout", "limits.read_timeout", "limits.write_timeout", "limits.idle_timeout"} {
		if !got[name] {
			t.Errorf("a change of %s at a reload is not reported", name)
		}
		// The name is what the operator reads in the log and then looks for in the file.
		if !fields[name] {
			t.Errorf("a reload reports %s, which is not a field of the configuration file", name)
		}
	}
	if len(got) != 12 {
		t.Errorf("reported %v", got)
	}
}

// A setting the running file left out is running at its default, and that is what
// the reload's warning must say is in force: it used to print the raw field, "0s",
// which reads as "no time at all" and is not what runs. By the same account a file
// that now spells the default out has not changed the setting, and one that now
// leaves out what the running file set changes it to the default.
func TestAReloadSaysTheValueInForceForASettingTheRunningFileLeftOut(t *testing.T) {
	dur := func(d time.Duration) config.Duration { return config.Duration(d) }
	byName := func(was, now *config.File) map[string]setting {
		got := map[string]setting{}
		for _, c := range changedAtRestart(was, now) {
			got[c.name] = c
		}
		return got
	}
	base := config.File{Listen: "a:1", Root: "/r", Access: "/a"}
	now := base
	now.StreamsPerPrincipal = 5
	now.StreamIdle, now.StreamTTL, now.CheckpointInterval, now.KeyGrace = dur(time.Minute), dur(48*time.Hour), dur(time.Second), dur(time.Hour)
	now.Limits.HeaderTimeout, now.Limits.ReadTimeout, now.Limits.WriteTimeout, now.Limits.IdleTimeout = dur(time.Second), dur(time.Minute), dur(5*time.Minute), dur(time.Minute)
	for name, inForce := range map[string]string{
		"streams_per_principal": "1024", "stream_idle": "1h0m0s", "stream_ttl": "168h0m0s", "checkpoint_interval": "10s", "key_grace": "24h0m0s",
		"limits.header_timeout": "10s", "limits.read_timeout": "2m0s", "limits.write_timeout": "2m30s", "limits.idle_timeout": "5m0s",
	} {
		c, ok := byName(&base, &now)[name]
		if !ok {
			t.Errorf("%s: a file that sets what the running file left out is not reported", name)
			continue
		}
		if c.was != inForce {
			t.Errorf("%s: in force is reported as %q, want the default %q", name, c.was, inForce)
		}
	}

	// Spelling the default out changes nothing, either way round.
	spelled := base
	spelled.StreamsPerPrincipal = 1024
	spelled.StreamIdle, spelled.StreamTTL, spelled.CheckpointInterval, spelled.KeyGrace = dur(time.Hour), dur(168*time.Hour), dur(10*time.Second), dur(24*time.Hour)
	spelled.Limits.HeaderTimeout, spelled.Limits.ReadTimeout, spelled.Limits.WriteTimeout, spelled.Limits.IdleTimeout = dur(10*time.Second), dur(2*time.Minute), dur(150*time.Second), dur(5*time.Minute)
	if got := changedAtRestart(&base, &spelled); len(got) != 0 {
		t.Errorf("a file that spells out the defaults the running file left out reports %+v", got)
	}
	if got := changedAtRestart(&spelled, &base); len(got) != 0 {
		t.Errorf("a file that leaves out what the running file spelled as the defaults reports %+v", got)
	}

	// A running value that is not the default, left out of the file now: the restart brings the default.
	was := base
	was.StreamTTL = dur(48 * time.Hour)
	if c := byName(&was, &base)["stream_ttl"]; c.was != "48h0m0s" || c.now != "168h0m0s" {
		t.Errorf("stream_ttl left out after 48h: %+v", c)
	}
}

// Moving the relay's key is two steps, the first of which announces the new key
// (docs/userguide.md). A reload that moves to a key that was not announced first
// is not refused, since it may be deliberate, but it must not look like the
// planned step: it warns that clients holding only the old key will not accept
// the relay, and its summary says so.
//
// The planned step 2 warns as well, once, that a client which made no request
// since the announcement will not accept the relay (the relay does not know
// which have), and the serving and reloaded lines and the SIGUSR1 dump say which
// key is announced as next (A5-12): never two warnings for one change of key.
func TestAReloadToAKeyThatWasNotAnnouncedWarns(t *testing.T) {
	const topics = `"topics":{"events":{"retention":"-1s"}}`
	const warning = "was not announced as next_key"
	const stepTwo = "the relay's key changed to the key announced as next_key; a client that has made no request since the announcement"
	warns := func(log string) int { return strings.Count(log, "level=WARN") }
	dumped := func(d *daemon) string {
		t.Helper()
		d.log.Reset()
		d.signals <- syscall.SIGUSR1
		d.wait("topic=events ")
		for _, l := range strings.Split(d.log.String(), "\n") {
			if strings.Contains(l, "msg=state part=keys ") {
				return l
			}
		}
		t.Fatalf("the dump has no keys line:\n%s", d.log.String())
		return ""
	}
	reloaded := func(d *daemon, want string) string {
		t.Helper()
		d.log.Reset()
		d.signals <- syscall.SIGHUP
		d.wait(want)
		return d.log.String()
	}
	t.Run("a swap in one step", func(t *testing.T) {
		s := newSite(t)
		d := s.start()
		d.wait("serving")
		if log := d.log.String(); !strings.Contains(log, " next_key=none") {
			t.Fatalf("the serving line of a relay with no next key:\n%s", log)
		}
		s.relay = keystest.NewRelay(t.TempDir())
		s.write(topics)
		log := reloaded(d, "reloaded complete=true")
		if !strings.Contains(log, "level=WARN") || !strings.Contains(log, warning) || !strings.Contains(log, "key_announced=false") || !strings.Contains(log, " key="+s.relay.Pin.String()) {
			t.Fatalf("a key that was not announced:\n%s", log)
		}
		// One warning for the one event: the planned step's is not added to it.
		if n := warns(log); n != 1 || strings.Contains(log, stepTwo) || !strings.Contains(log, " next_key=none") {
			t.Fatalf("a swap that was not announced: %d warnings, want 1 (the one above), and next_key=none:\n%s", n, log)
		}
	})
	t.Run("the two steps", func(t *testing.T) {
		s := newSite(t)
		d := s.start()
		d.wait("serving")
		next := keystest.NewRelay(t.TempDir())
		s.write(fmt.Sprintf(`%s,"next_key":%q`, topics, next.KeyFile))
		log := reloaded(d, "reloaded complete=true")
		if strings.Contains(log, warning) || warns(log) != 0 || !strings.Contains(log, " next_key="+next.Pin.String()) {
			t.Fatalf("announcing the next key warns, or the reloaded line does not name it:\n%s", log)
		}
		if l := dumped(d); !strings.Contains(l, " next_key="+next.Pin.String()) {
			t.Fatalf("the dump does not name the next key:\n%s", l)
		}
		// A reload in the half-done state (the next key still announced, no key
		// changed) warns of nothing and still names the next key.
		if log := reloaded(d, "reloaded complete=true"); warns(log) != 0 || !strings.Contains(log, " next_key="+next.Pin.String()) {
			t.Fatalf("a reload between the two steps warns, or no longer names the next key:\n%s", log)
		}
		s.relay = next
		s.write(topics)
		log = reloaded(d, "reloaded complete=true")
		if strings.Contains(log, warning) || strings.Contains(log, "key_announced") || !strings.Contains(log, " key="+next.Pin.String()) {
			t.Fatalf("moving to the key that was announced:\n%s", log)
		}
		// The planned step 2 warns, once, and the lines say that nothing is announced now.
		if n := warns(log); n != 1 || !strings.Contains(log, stepTwo) || !strings.Contains(log, " next_key=none") {
			t.Fatalf("step 2: %d warnings, want 1 (that a client which made no request since the announcement will not accept the relay), and next_key=none:\n%s", n, log)
		}
		if l := dumped(d); !strings.Contains(l, " next_key=none") {
			t.Fatalf("the dump after step 2:\n%s", l)
		}
		// A reload that changes no key says nothing about keys.
		if log := reloaded(d, "reloaded complete=true"); strings.Contains(log, warning) || warns(log) != 0 {
			t.Fatalf("a reload with the same key warns:\n%s", log)
		}
	})
	t.Run("the next key was in the file at the start", func(t *testing.T) {
		s := newSite(t)
		next := keystest.NewRelay(t.TempDir())
		s.write(fmt.Sprintf(`%s,"next_key":%q`, topics, next.KeyFile))
		d := s.start()
		d.wait("serving")
		if log := d.log.String(); !strings.Contains(log, " next_key="+next.Pin.String()) {
			t.Fatalf("the serving line does not name the next key from the file:\n%s", log)
		}
		s.relay = next
		s.write(topics)
		log := reloaded(d, "reloaded complete=true")
		if strings.Contains(log, warning) {
			t.Fatalf("moving to the key that was announced before the start:\n%s", log)
		}
		if n := warns(log); n != 1 || !strings.Contains(log, stepTwo) {
			t.Fatalf("step 2 of a rotation announced before the start: %d warnings, want 1:\n%s", n, log)
		}
	})
}

// SIGUSR1 is answered at every log level: the state is written at the lowest
// of Info, Warn and Error that the log's level lets through, so a relay
// logging only warnings or errors still shows its connections, refusals and
// topics (decision 79). With the level at info or below, nothing changes.
func TestTheStateIsLoggedAtTheLowestLevelTheLogKeeps(t *testing.T) {
	for _, tc := range []struct{ level, want string }{{"debug", "INFO"}, {"info", "INFO"}, {"warn", "WARN"}, {"error", "ERROR"}} {
		t.Run(tc.level, func(t *testing.T) {
			s := newSite(t)
			s.write(fmt.Sprintf(`"topics":{"events":{"retention":"-1s"}},"log_level":%q`, tc.level))
			d := s.start()
			c, _ := s.client(d, "edge")
			if _, err := appendTo(c, "events", 1, 3); err != nil {
				t.Fatal(err)
			}
			d.signals <- syscall.SIGUSR1
			d.wait("topic=events head=3")
			d.wait("connections=1")
			var lines []string
			for _, l := range strings.Split(d.log.String(), "\n") {
				if strings.Contains(l, "msg=state") {
					lines = append(lines, l)
				}
			}
			if len(lines) != 5 {
				t.Fatalf("want the connections line, the three reload lines and one topic line, got %d:\n%s", len(lines), d.log.String())
			}
			for _, l := range lines {
				if !strings.Contains(l, "level="+tc.want+" ") {
					t.Errorf("at log_level %s the state line is not at %s: %s", tc.level, tc.want, l)
				}
			}
		})
	}
}

// The reloaded line's topics= is the number of topics the relay serves after
// the reload, not the number the file declares: when the topics and limits
// cannot be applied, the old topics are still the ones served.
func TestTheReloadedLineCountsTheTopicsServed(t *testing.T) {
	s := newSite(t)
	s.write(`"topics":{"events":{"retention":"-1s"}},"limits":{"write_timeout":"1m"}`)
	d := s.start()
	d.wait("serving")
	d.log.Reset()
	// Valid as a file, but a wait that is not shorter than the write timeout that
	// is running is refused, so the two new topics are not opened.
	s.write(`"topics":{"events":{"retention":"-1s"},"a":{},"b":{}},"limits":{"write_timeout":"2m","wait":"90s"}`)
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=false")
	log := d.log.String()
	if !strings.Contains(log, "the topics and limits were not changed") {
		t.Fatalf("the reload was expected to refuse the topics and limits:\n%s", log)
	}
	if !strings.Contains(log, "reloaded complete=false topics=1 ") {
		t.Fatalf("the reloaded line does not say the one topic served:\n%s", log)
	}
}

// A topic whose log call is stuck holds the lock Stat waits for. The reload
// still writes its line, with topics unknown, and ends: a later reload is read.
func TestTheReloadedLineIsWrittenWhileATopicIsStuck(t *testing.T) {
	held, release := make(chan struct{}), make(chan struct{})
	oldStat, oldBound := statServer, statBound
	statServer = func(s *server.Server) server.Stat {
		close(held)
		<-release
		return s.Stat()
	}
	statBound = 50 * time.Millisecond
	t.Cleanup(func() { statServer, statBound = oldStat, oldBound })

	s := newSite(t)
	d := s.start()
	t.Cleanup(func() { close(release) }) // runs before the daemon closes: lets the stuck count end
	d.wait("serving")
	d.log.Reset()
	d.signals <- syscall.SIGHUP
	<-held
	d.wait("reloaded complete=true topics=unknown ")
	if !strings.Contains(d.log.String(), "the topics served could not be counted") {
		t.Fatalf("no warning that the topics could not be counted:\n%s", d.log.String())
	}
	// The reload goroutine returned: the loop reads the next signal.
	d.log.Reset()
	statServer = func(s *server.Server) server.Stat { return s.Stat() }
	d.signals <- syscall.SIGHUP
	d.wait("reloaded complete=true topics=1 ")
}

// The daemon's two waits at a stop and a reload are the user guide's figures: a stop "waits at
// most 2 seconds for the queued lines" to be written, and a reload counts the topics served
// within two seconds or says topics=unknown (docs/userguide.md). The tests that exercise them
// replace both, so the defaults are read here.
func TestTheStopAndTheReloadWaitTwoSeconds(t *testing.T) {
	flush, stat := flushLogWait, statBound
	if want := 2 * time.Second; flush != want {
		t.Errorf("a stop waits %v for the queued log lines, the user guide says %v", flush, want)
	}
	if want := 2 * time.Second; stat != want {
		t.Errorf("a reload waits %v for the topics' count, the user guide says %v", stat, want)
	}
}
