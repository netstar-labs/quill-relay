package server

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

func topicNamed(name string) Topic { return Topic{Name: name, Log: quill.Config{Retention: -1}} }

// Decision 26: topics are added and removed, and limits changed, without a
// restart. A removed topic ends its leases and closes its log; its files
// stay, and declaring it again brings back its records and what the relay
// knew of its streams.
func TestReloadAddsAndRemovesTopics(t *testing.T) {
	k := startKeyed(t, `{"edge":{"append":["*"],"read":["*"],"consume":{"*":["*"]}}}`, nil)
	path, _ := k.client("edge")
	c := k.dial(path)
	// An append the relay does not acknowledge as it was sent is sent again, for as
	// long as its context lives: a table that holds a wrong mark would otherwise
	// hold this test to the package's timeout, with no line to read.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	send := func(topic string, first uint64, n int) (client.Ack, error) {
		recs := make([]client.StreamRecord, n)
		for i := range recs {
			recs[i].Payload = payloadFor(sid(1), first+uint64(i))
		}
		return c.Stream(topic, sid(1)).Append(ctx, first, recs)
	}
	if _, err := send("audit", 1, 1); refusalOf(err) != "404 unknown_topic" {
		t.Fatalf("before it is declared: %v", err)
	}
	both := []Topic{topicNamed(testTopic), topicNamed("audit")}
	if err := k.s.Reload(both, Limits{}); err != nil {
		t.Fatal(err)
	}
	if _, err := send("audit", 1, 5); err != nil {
		t.Fatalf("the added topic: %v", err)
	}
	if topics, _ := c.Topics(); fmt.Sprint(topics) != "[audit events]" {
		t.Fatalf("topics after the reload: %v", topics)
	}
	if !strings.Contains(k.log.String(), "topic added") {
		t.Fatalf("the addition was not logged:\n%s", k.log.String())
	}
	// A lease on the topic that is about to go.
	cons, err := c.Reader("audit").Consumer("worker", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := cons.Commit(4); err != nil {
		t.Fatal(err)
	}

	// Removed.
	if err := k.s.Reload([]Topic{topicNamed(testTopic)}, Limits{}); err != nil {
		t.Fatal(err)
	}
	if _, err := send("audit", 6, 1); refusalOf(err) != "404 unknown_topic" {
		t.Fatalf("after it was removed: %v", err)
	}
	if err := cons.Commit(5); err == nil {
		t.Fatal("a commit under a lease on a removed topic succeeded")
	}
	cons.Close()
	if _, ok := k.s.Stat().Topics["audit"]; ok {
		t.Fatal("the removed topic is still in Stat")
	}
	if _, err := send(testTopic, 1, 1); err != nil {
		t.Fatalf("the topic that stayed: %v", err)
	}
	// Its files are there, and nothing holds them: another writer can open the log.
	l, err := quill.Open(quill.Config{Dir: filepath.Join(k.root, "audit"), Retention: -1})
	if err != nil {
		t.Fatalf("the removed topic's log: %v", err)
	}
	if l.Head() != 5 {
		t.Fatalf("the removed topic's log has %d records", l.Head())
	}
	l.Close()

	// Declared again: the records, the consumer's offset and the stream's mark are back.
	if err := k.s.Reload(both, Limits{}); err != nil {
		t.Fatal(err)
	}
	if ack, err := send("audit", 1, 6); err != nil || ack.Duplicates != 5 || ack.Accepted != 1 {
		t.Fatalf("a retry on the topic declared again: %+v, %v", ack, err)
	}
	cons, err = c.Reader("audit").Consumer("worker", quill.ConsumerOptions{})
	if err != nil || cons.Offset() != 4 {
		t.Fatalf("the consumer of the topic declared again: %v", err)
	}
	cons.Close()

	// A reload that cannot be used changes nothing.
	for name, topics := range map[string][]Topic{
		"a bad name":                  {topicNamed(testTopic), topicNamed("Audit")},
		"a topic twice":               {topicNamed(testTopic), topicNamed(testTopic)},
		"a directory set":             {topicNamed(testTopic), {Name: "x", Log: quill.Config{Dir: "/tmp/x"}}},
		"a log that cannot be opened": {topicNamed(testTopic), {Name: "broken", Log: quill.Config{SegmentBytes: -1}}},
	} {
		if err := k.s.Reload(topics, Limits{}); err == nil {
			t.Errorf("%s: Reload succeeded", name)
		}
		if got := k.s.Stat().Topics; len(got) != 2 {
			t.Fatalf("%s: a failed reload left %d topics", name, len(got))
		}
	}
	if err := k.s.Reload(both, Limits{Conns: -1}); !errors.Is(err, ErrConfig) {
		t.Errorf("a negative limit: %v", err)
	}
	// A changed declaration of a topic that is open is said, not applied.
	k.log.Reset()
	changed := []Topic{topicNamed(testTopic), {Name: "audit", Log: quill.Config{Retention: time.Hour}}}
	if err := k.s.Reload(changed, Limits{}); err != nil || !strings.Contains(k.log.String(), "takes effect at the next start") {
		t.Fatalf("a changed declaration: %v\n%s", err, k.log.String())
	}
	k.s.Close()
	if err := k.s.Reload(both, Limits{}); err == nil {
		t.Fatal("Reload of a closed relay succeeded")
	}
}

// A Reload says that a topic's log configuration changed, once and for that
// topic alone, and says nothing for a topic whose declaration is as it was.
func TestAReloadWarnsOfAChangedLogConfigurationOnlyForTheTopicThatChanged(t *testing.T) {
	k := startKeyed(t, `{"edge":`+everything+`}`, nil)
	both := []Topic{topicNamed(testTopic), topicNamed("audit")}
	if err := k.s.Reload(both, Limits{}); err != nil {
		t.Fatal(err)
	}
	warnings := func() []string {
		var out []string
		for l := range strings.SplitSeq(k.log.String(), "\n") {
			if strings.Contains(l, "configuration changed") {
				out = append(out, l)
			}
		}
		return out
	}
	k.log.Reset()
	if err := k.s.Reload(both, Limits{}); err != nil {
		t.Fatal(err)
	}
	if got := warnings(); len(got) != 0 {
		t.Fatalf("a reload that changed nothing warned:\n%s", strings.Join(got, "\n"))
	}
	changed := []Topic{topicNamed(testTopic), {Name: "audit", Log: quill.Config{Retention: time.Hour}}}
	if err := k.s.Reload(changed, Limits{}); err != nil {
		t.Fatal(err)
	}
	got := warnings()
	if len(got) != 1 || !strings.Contains(got[0], "level=WARN") || !strings.Contains(got[0], "topic=audit") {
		t.Fatalf("a reload that changed the log configuration of audit alone warned:\n%s", strings.Join(got, "\n"))
	}
}

// Decision 26: new limits apply to the requests and connections that follow.
func TestReloadChangesLimits(t *testing.T) {
	k := startKeyed(t, `{"edge":`+everything+`}`, nil)
	path, _ := k.client("edge")
	h := k.http(certOf(t, path), true)
	big := encoded(sid(1), 1, 40)
	topics := []Topic{topicNamed(testTopic)}
	if status, _, body := k.call(h, "POST", base+"/append", big); status != 200 {
		t.Fatalf("before: %d %s", status, body)
	}
	if err := k.s.Reload(topics, Limits{BodyBytes: 64, Conns: 7, ConnsPerAddress: 3, AuthTimeout: time.Minute}); err != nil {
		t.Fatal(err)
	}
	if status, _, body := k.call(h, "POST", base+"/append", big); status != 413 {
		t.Fatalf("with a smaller body limit: %d %s", status, body)
	}
	l := k.s.listens[0]
	l.mu.Lock()
	if l.max != 7 || l.perAddr != 3 || l.authTimeout != time.Minute {
		t.Errorf("the listener has %d, %d, %v", l.max, l.perAddr, l.authTimeout)
	}
	l.mu.Unlock()
	// Zero values are the defaults again.
	if err := k.s.Reload(topics, Limits{}); err != nil {
		t.Fatal(err)
	}
	if status, _, body := k.call(h, "POST", base+"/append", big); status != 200 || k.s.limits().BodyBytes != DefaultBodyBytes {
		t.Fatalf("with the defaults back: %d %s", status, body)
	}
}

// A topic removed while its failed log is being reopened stays removed: the
// reopen that was in progress does not put a log back and hold its lock.
func TestATopicRemovedWhileItsLogReopensStaysClosed(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.open = f.open
	cfg.Topics = append(cfg.Topics, topicNamed("other"))
	s := start(t, cfg)
	gate := make(chan struct{})
	var gateOnce sync.Once
	letGo := func() { gateOnce.Do(func() { close(gate) }) }
	t.Cleanup(letGo) // the reopen waits for it, and so does the relay's Close
	f.mu.Lock()
	f.gate = gate // both topics are open: every later open waits
	f.mu.Unlock()
	mustAppend(t, s, "edge", sid(1), 1, 3)
	f.arm(syncFailLose)
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 4, 1)); err == nil {
		t.Fatal("the append whose flush failed was acknowledged")
	}
	waitFor(t, "the reopen to start", func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.opens == 3 })
	if err := s.Reload([]Topic{topicNamed("other")}, Limits{}); err != nil {
		t.Fatal(err)
	}
	letGo() // the reopen goes on, and must give its log up
	dir := filepath.Join(cfg.Root, testTopic)
	// Only once the reopen has its log is there anything for it to give up.
	waitFor(t, "the reopen to open the log", func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.done == 3 })
	waitFor(t, "the reopened log to be closed again", func() bool {
		l, err := quill.Open(quill.Config{Dir: dir, Retention: -1})
		if err != nil {
			return false
		}
		l.Close()
		return true
	})
	if _, ok := s.Stat().Topics[testTopic]; ok {
		t.Fatal("the removed topic came back")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the removed topic's files: %v", err)
	}
}

// A Reload that is opening a new topic's log when Close runs does not leave
// that topic behind: Close waits for the Reload, then closes what it added.
func TestAReloadInFlightDuringCloseLeavesNoLogOpen(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	cfg := testConfig(t)
	cfg.open = func(c quill.Config) (topicLog, error) {
		if filepath.Base(c.Dir) == "b" {
			close(entered)
			<-release
		}
		return openQuill(c)
	}
	s := start(t, cfg)
	var releaseOnce sync.Once
	letGo := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(letGo) // the Reload waits for it, and so does the relay's Close
	const within = 10 * time.Second
	reloaded := make(chan error, 1)
	go func() { reloaded <- s.Reload([]Topic{topicNamed(testTopic), topicNamed("b")}, Limits{}) }()
	select {
	case <-entered:
	case <-time.After(within):
		t.Fatalf("the Reload did not begin to open topic b's log within %v", within)
	}
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	// Close has begun once it has set closed; the Reload is still opening b's log.
	waitFor(t, "Close to begin", func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.closed })
	letGo()
	select {
	case err := <-reloaded:
		if err != nil {
			t.Fatalf("Reload: %v", err)
		}
	case <-time.After(within):
		t.Fatalf("the Reload did not return within %v of the log being let go", within)
	}
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("Close: %v", err)
		}
	case <-time.After(within):
		t.Fatalf("Close did not return within %v of the Reload", within)
	}
	l, err := quill.Open(quill.Config{Dir: filepath.Join(cfg.Root, "b"), Retention: -1})
	if err != nil {
		t.Fatalf("topic b's log is still held after Close: %v", err)
	}
	l.Close()
}

// Decision 53: the consumers a principal is shown are those of a topic it
// may read that the access rules let it take.
func TestTheConsumersAPrincipalIsShown(t *testing.T) {
	k := startKeyed(t, `{
		"root":   {"append":["events"],"read":["events"],"consume":{"events":["*"]},"protect":true},
		"worker": {"read":["events"],"consume":{"events":["billing","job-*"]}},
		"reader": {"read":["events"]},
		"keeper": {"consume":{"events":["*"]}}
	}`, nil)
	dial := func(principal string) *client.Client {
		path, _ := k.client(principal)
		return k.dial(path)
	}
	root, worker := dial("root"), dial("worker")
	recs := make([]client.StreamRecord, 10)
	for i := range recs {
		recs[i].Payload = payloadFor(sid(1), uint64(i+1))
	}
	// As in TestReloadAddsAndRemovesTopics, an append the relay does not acknowledge
	// as sent is sent again while its context lives.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := root.Stream(testTopic, sid(1)).Append(ctx, 1, recs); err != nil {
		t.Fatal(err)
	}
	take := func(c *client.Client, name string, protect quill.Protect, commit uint64) *client.Consumer {
		t.Helper()
		cons, err := c.Reader(testTopic).Consumer(name, quill.ConsumerOptions{Protect: protect})
		if err != nil {
			t.Fatal(err)
		}
		if commit > 0 {
			if err := cons.Commit(commit); err != nil {
				t.Fatal(err)
			}
		}
		return cons
	}
	take(root, "billing", quill.ProtectOn, 8).Close()
	take(root, "other", 0, 0).Close()
	held := take(worker, "job-1", 0, 11)
	defer held.Close()

	got, err := worker.Reader(testTopic).Consumers()
	want := "[{billing 8 3 true false false false false} {job-1 11 0 false true false false false}]"
	if err != nil || fmt.Sprint(got) != want {
		t.Fatalf("the worker's consumers: %v, %v\nwant %s", got, err, want)
	}
	if got, err := root.Reader(testTopic).Consumers(); err != nil || len(got) != 3 {
		t.Fatalf("root's consumers: %v, %v", got, err)
	}
	if got, err := dial("reader").Reader(testTopic).Consumers(); err != nil || len(got) != 0 {
		t.Fatalf("the consumers of a principal that may take none: %v, %v", got, err)
	}
	if _, err := dial("keeper").Reader(testTopic).Consumers(); refusalOf(err) != "403 forbidden" {
		t.Fatalf("the consumers of a topic the principal may not read: %v", err)
	}
	if _, err := worker.Reader("nosuch").Consumers(); refusalOf(err) != "403 forbidden" {
		t.Fatalf("the consumers of a topic that does not exist: %v", err)
	}
	// The client's list of its own streams.
	streams, err := root.Streams(testTopic)
	if err != nil || len(streams) != 1 || streams[0].ID != sid(1) || streams[0].HWM != 10 || streams[0].LastCentral != 10 || !streams[0].LastReset.IsZero() {
		t.Fatalf("root's streams: %+v, %v", streams, err)
	}
	if streams, err := worker.Streams(testTopic); refusalOf(err) != "403 forbidden" {
		t.Fatalf("the streams of a principal that may not append: %v, %v", streams, err)
	}
}

// A JSON request body is decoded strictly: a name given twice, or in another
// case, is malformed, never a silent choice.
func TestControlBodiesAreStrict(t *testing.T) {
	for name, body := range map[string]string{
		"a name twice":         `{"to":1,"reason":"x","to":0}`,
		"a name in upper case": `{"To":1,"reason":"x"}`,
		"an unknown name":      `{"to":1,"reason":"x","force":true}`,
		"bytes after":          `{"to":1,"reason":"x"} {}`,
		"an array":             `[1]`,
		"nothing":              ``,
	} {
		if _, err := wire.DecodeControl[wire.ResetRequest]([]byte(body)); !errors.Is(err, wire.ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got, err := wire.DecodeControl[wire.ResetRequest]([]byte(` {"reason":"x","to":7} `)); err != nil || got.To == nil || *got.To != 7 {
		t.Errorf("a good body: %+v, %v", got, err)
	}
	// An explicit 0 is a sequence; a body without one is read as no sequence, not as 0.
	if got, err := wire.DecodeControl[wire.ResetRequest]([]byte(`{"to":0,"reason":"x"}`)); err != nil || got.To == nil || *got.To != 0 {
		t.Errorf("an explicit zero: %+v, %v", got, err)
	}
	if got, err := wire.DecodeControl[wire.ResetRequest]([]byte(`{"reason":"x"}`)); err != nil || got.To != nil {
		t.Errorf("no to: %+v, %v", got, err)
	}
}
