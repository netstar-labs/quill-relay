package server

import (
	"context"
	"errors"
	"testing"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// foreignRecords are n records of another principal's stream, as a second
// writer of the log would leave them: envelopes the relay can read, so a
// rebuild folds them.
func foreignRecords(t testing.TB, n int) [][]byte {
	t.Helper()
	var out [][]byte
	for i := range n {
		seq := uint64(i + 1)
		b, err := envelope.Append(nil, &envelope.Envelope{
			Principal: "other", StreamID: sid(9), StreamSeq: seq, SourceAt: 1700000000, Payload: payloadFor(sid(9), seq),
		})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b)
	}
	return out
}

// retryAfterReopen waits for the topic to be back in service, checks that it
// reopened wantReopens times, and retries the stream's second ten records: they
// are stored once between the failed request and the retry, whatever the log
// kept (G2, G3).
func retryAfterReopen(t *testing.T, s *Server, root string, wantReopens uint64) {
	t.Helper()
	waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	if got := s.Stat().Topics[testTopic].Reopens; got != wantReopens {
		t.Fatalf("%d reopens, want %d", got, wantReopens)
	}
	if ack := mustAppend(t, s, "edge", sid(1), 11, 10); ack.Accepted+ack.Duplicates != 10 || ack.HWM != 20 {
		t.Fatalf("the retry's ack: %+v", ack)
	}
	mustAppend(t, s, "edge", sid(1), 21, 5)
	s.Close()
	wantOnce(t, stored(t, root), "edge", sid(1), 25)
}

// Decision 41: topic.store trusts the table only while the log numbers what it
// is given as the table expects. A log that answers with a sequence other than
// the tail's successor has another writer, and a log that answers an error
// beside a sequence may have stored the batch. In both the table is no longer
// the log's: the request fails as a storage failure and the topic reopens,
// which rebuilds the table from the log. Without that the relay acknowledges
// records under the wrong central sequence, or fails every later append until a
// restart.
func TestALogThatNumbersABatchOtherwiseThanTheTableExpectsIsReopened(t *testing.T) {
	for name, script := range map[string]func(t *testing.T, inner topicLog, payloads [][]byte) (uint64, error){
		"another writer stored records first": func(t *testing.T, inner topicLog, payloads [][]byte) (uint64, error) {
			if _, err := inner.AppendBatch(foreignRecords(t, 2)); err != nil {
				t.Error(err)
			}
			return inner.AppendBatch(payloads) // numbered after the tail plus two, and no error
		},
		"an error that is not a failed log, beside a sequence": func(t *testing.T, inner topicLog, payloads [][]byte) (uint64, error) {
			first, err := inner.AppendBatch(payloads)
			if err != nil {
				t.Error(err)
			}
			return first, errInjected
		},
		"a too-large error beside a sequence": func(t *testing.T, inner topicLog, payloads [][]byte) (uint64, error) {
			first, err := inner.AppendBatch(payloads)
			if err != nil {
				t.Error(err)
			}
			return first, quill.ErrPayloadTooLarge
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := &logHooks{}
			cfg := testConfig(t)
			cfg.open = h.open
			s := start(t, cfg)
			mustAppend(t, s, "edge", sid(1), 1, 10)

			h.mu.Lock()
			h.appendOnce = func(inner topicLog, payloads [][]byte) (uint64, error) { return script(t, inner, payloads) }
			h.mu.Unlock()
			ack, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 11, 10))
			if !errors.Is(err, errStorage) || errors.Is(err, errTooLarge) {
				t.Fatalf("the request returned %v (ack %+v), want a storage error and no acknowledgement", err, ack)
			}
			retryAfterReopen(t, s, cfg.Root, 1)
		})
	}
}

// A log that refuses a batch as too large, assigning nothing, has refused the
// client's request and has not failed: the topic stays in service. The relay's
// own check makes this unreachable for a batch it built, so the mapping is
// defence in depth for a log whose limit is lower than the topic's.
func TestALogThatRefusesABatchAsTooLargeIsNotFailed(t *testing.T) {
	h := &logHooks{}
	cfg := testConfig(t)
	cfg.open = h.open
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 10)

	h.mu.Lock()
	h.appendOnce = func(topicLog, [][]byte) (uint64, error) { return 0, quill.ErrPayloadTooLarge }
	h.mu.Unlock()
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 11, 10)); !errors.Is(err, errTooLarge) || errors.Is(err, errStorage) {
		t.Fatalf("a batch the log refused as too large returned %v", err)
	}
	retryAfterReopen(t, s, cfg.Root, 0)
}

// A request stored in several batches whose earlier batch fails has stored part
// of itself. The failure of an earlier batch is returned from the loop, not
// only from the last flush, and it carries the verdict that the table cannot be
// trusted: without it the log stays failed and out of service, and no later
// append is told to retry.
func TestAnEarlierBatchOfARequestThatFailsTheLogReopensIt(t *testing.T) {
	f := &faults{}
	cfg := testConfig(t)
	cfg.Topics[0].Log.MaxBatchBytes = 1024
	cfg.open = f.open
	s := start(t, cfg)

	f.arm(appendFail) // the first of the request's batches
	_, err := s.append(context.Background(), "edge", noAddr, testTopic, request(t, sid(1), 1, 100))
	if !errors.Is(err, errStorage) {
		t.Fatalf("the failed request returned %v, want a storage error", err)
	}
	waitFor(t, "the topic to be back in service", func() bool { return !s.Stat().Topics[testTopic].Reopening })
	if got := s.Stat().Topics[testTopic].Reopens; got != 1 {
		t.Fatalf("%d reopens, want 1", got)
	}
	if ack := mustAppend(t, s, "edge", sid(1), 1, 100); ack.Accepted+ack.Duplicates != 100 || ack.HWM != 100 {
		t.Fatalf("the retry's ack: %+v", ack)
	}
	s.Close()
	wantOnce(t, stored(t, cfg.Root), "edge", sid(1), 100)
}

// Decision 40: a record is refused as too large for the topic when its
// envelope, at the largest the principal and the framing make it, would pass
// MaxPayloadBytes; and the check is made for the whole request before anything
// of it is stored, which is what makes a request of several batches all or
// nothing. The bound is exact: the largest payload that fits is stored, and a
// byte more is refused.
func TestTheTooLargeBoundIsExactAndCountsThePrincipal(t *testing.T) {
	const max = 256
	for _, principal := range []string{"edge", "an-edge-shipper-with-a-long-enough-name-to-move-the-bound"} {
		t.Run(principal, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.Topics[0].Log.MaxPayloadBytes = max
			s := start(t, cfg)
			fit := max - envelopeOverhead - len(principal)
			send := func(first uint64, n int) error {
				b := wire.AppendRequestHeader(nil, sid(1), first, 1)
				b = wire.AppendRequestRecord(b, 0, make([]byte, n))
				q, err := wire.DecodeAppendRequest(b)
				if err != nil {
					t.Fatal(err)
				}
				_, err = s.append(context.Background(), principal, noAddr, testTopic, &q)
				return err
			}
			if err := send(1, fit); err != nil {
				t.Fatalf("a payload of %d bytes, the largest that fits: %v", fit, err)
			}
			if err := send(2, fit+1); !errors.Is(err, errTooLarge) || errors.Is(err, errStorage) {
				t.Fatalf("a payload of %d bytes, one over: %v", fit+1, err)
			}
		})
	}
}

// With a long principal a record is too large at a payload the short principal
// of another test would fit, and a request of several batches whose second
// record is so is refused whole: the first record, which fits, is not stored.
func TestALongPrincipalsOversizedRecordRefusesTheWholeRequest(t *testing.T) {
	principal := "an-edge-shipper-with-a-long-enough-name-to-move-the-bound"
	cfg := testConfig(t)
	cfg.Topics[0].Log.MaxPayloadBytes = 256
	cfg.Topics[0].Log.MaxBatchBytes = 64 // every record is a batch of its own
	s := start(t, cfg)
	// 200 bytes and the envelope overhead are under 256: the principal's 58 make it over.
	b := wire.AppendRequestHeader(nil, sid(1), 1, 2)
	b = wire.AppendRequestRecord(b, 0, payloadFor(sid(1), 1))
	b = wire.AppendRequestRecord(b, 0, make([]byte, 200))
	q, err := wire.DecodeAppendRequest(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.append(context.Background(), principal, noAddr, testTopic, &q); !errors.Is(err, errTooLarge) || errors.Is(err, errStorage) {
		t.Fatalf("a second record over the bound by the principal's length: %v", err)
	}
	if st := s.Stat().Topics[testTopic]; st.Log.Head != 0 || st.Log.BufferedRecords != 0 || st.Streams != 0 {
		t.Fatalf("something of a refused request was stored: %+v", st)
	}
}

// A record the relay already stored is a duplicate, never too large: the bound
// applies to what the request would store. A topic whose MaxPayloadBytes was
// lowered after a record was stored must still answer a retry of that record,
// which a request that also holds a new record reaches the check with.
func TestADuplicateAboveALoweredBoundIsNotRefused(t *testing.T) {
	cfg := testConfig(t)
	s := start(t, cfg)
	big := make([]byte, 1000)
	send := func(s *Server, n int) (wire.Ack, error) {
		b := wire.AppendRequestHeader(nil, sid(1), 1, n)
		b = wire.AppendRequestRecord(b, 0, big)
		if n == 2 {
			b = wire.AppendRequestRecord(b, 0, []byte("new"))
		}
		q, err := wire.DecodeAppendRequest(b)
		if err != nil {
			t.Fatal(err)
		}
		return s.append(context.Background(), "edge", noAddr, testTopic, &q)
	}
	if _, err := send(s, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	cfg.Topics[0].Log.MaxPayloadBytes = 256
	s = start(t, cfg)
	ack, err := send(s, 2)
	if err != nil {
		t.Fatalf("a duplicate of a stored record, above the lowered bound, with a new record behind it: %v", err)
	}
	if ack.Duplicates != 1 || ack.Accepted != 1 || ack.HWM != 2 {
		t.Fatalf("ack %+v, want the stored record a duplicate and the new one accepted", ack)
	}
}
