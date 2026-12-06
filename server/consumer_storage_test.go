package server

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// consumerFailLog is a topic log whose Consumer fails with err: the storage fault
// of the routes that open a consumer, which the fault seam of the append route
// (faults) does not reach.
type consumerFailLog struct {
	topicLog
	err error
}

func (l consumerFailLog) Consumer(string, quill.ConsumerOptions) (topicConsumer, error) {
	return nil, l.err
}

// lockedBuffer is a log sink that the relay's goroutines and the test may both use.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// The rule of the status table, off the append route: a storage failure is a 500 `storage`, never
// a 4xx, and the 500 tells the client nothing of its cause, which goes to the relay's log. The
// routes that open a consumer meet a storage failure at log.Consumer, and what is not one of the
// errors classify knows is a storage failure, whatever it says (A7 second reader: Y-124, a take
// whose Consumer failed was answered 400 malformed, and every cited test injected its faults on
// the append route; Y-141, the default row of classify put the Go error in the 500's message).
func TestAStorageFailureOpeningAConsumerIs500StorageAndTheCauseIsOnlyInTheLog(t *testing.T) {
	const secret = "open /var/lib/relay/events/consumers/billing: input/output error (distinctive-cause-7f3a)"
	const fixed = "the relay could not store the request"
	for _, r := range []struct {
		name, method, path string
		body               any
	}{
		{"a lease take", "POST", leasePath("billing"), wire.LeaseRequest{}},
		{"a registration", "POST", base + "/consumers/billing", wire.RegisterRequest{}},
	} {
		t.Run(r.name, func(t *testing.T) {
			var logged lockedBuffer
			cfg := testConfig(t)
			cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
			cfg.open = func(c quill.Config) (topicLog, error) {
				l, err := openQuill(c)
				if err != nil {
					return nil, err
				}
				return consumerFailLog{topicLog: l, err: errors.New(secret)}, nil
			}
			s := start(t, cfg)
			ts := serveHandler(t, s)

			status, _, out := rawCall(t, ts, r.method, r.path, "alice", "", r.body)
			e, err := wire.DecodeError(out)
			if err != nil {
				t.Fatalf("%s: the answer is not the error format: %v: %s", r.name, err, out)
			}
			if status != 500 || e.Code != wire.CodeStorage {
				t.Fatalf("%s whose consumer cannot be opened: %d %s, want 500 %s", r.name, status, out, wire.CodeStorage)
			}
			if e.Message != fixed {
				t.Errorf("the 500's message is %q, want the fixed %q", e.Message, fixed)
			}
			if strings.Contains(string(out), "distinctive-cause-7f3a") || strings.Contains(string(out), "input/output") {
				t.Errorf("the 500 tells the client the cause: %s", out)
			}
			if !strings.Contains(logged.String(), "distinctive-cause-7f3a") {
				t.Errorf("the cause is not in the relay's log:\n%s", logged.String())
			}
			if st := s.Stat().Refusals; st[wire.CodeStorage] != 1 || st[wire.CodeMalformed] != 0 {
				t.Errorf("refusals counted: %v, want one %s and no %s", st, wire.CodeStorage, wire.CodeMalformed)
			}
		})
	}
}
