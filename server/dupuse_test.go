package server

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

// A1-17: a stream that only retries batches the relay already holds is in use
// (decision 44). Its use survives a restart, so a table at its limit evicts the
// stream that was really idle, as it does without a restart.
func TestDuplicateOnlyUseOfAStreamSurvivesARestart(t *testing.T) {
	for _, restart := range []bool{false, true} {
		name := "no restart"
		if restart {
			name = "restart"
		}
		t.Run(name, func(t *testing.T) {
			c := newSteppedClock(1_700_000_000)
			cfg := steppedConfig(t, c)
			cfg.StreamsPerPrincipal = 2
			cfg.StreamIdle = 60 * time.Second
			s := start(t, cfg)
			mustAppend(t, s, "edge", sid(1), 1, 5) // A at 0
			c.pass(10)
			mustAppend(t, s, "edge", sid(2), 1, 1) // B at 10
			c.pass(40)
			if ack := mustAppend(t, s, "edge", sid(1), 1, 5); ack.Duplicates != 5 { // A retried at 50, stores nothing
				t.Fatalf("the retry at 50: %+v", ack)
			}
			if restart {
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				c.steady.Store(0)
				s = start(t, cfg)
			}
			c.pass(50)
			// At 100 A was used 50 s ago, inside the 60 s idle period, and B 90 s ago.
			mustAppend(t, s, "edge", sid(3), 1, 1)
			if ack := mustAppend(t, s, "edge", sid(1), 1, 5); ack.Duplicates != 5 || ack.Accepted != 0 {
				t.Fatalf("a retry of A at 100: %+v, want 5 duplicates: A was in use and B was the one to go", ack)
			}
			if got := s.topic(testTopic).table.Evicted; got != 1 {
				t.Fatalf("evicted %d streams, want 1", got)
			}
		})
	}
}

// The periodic checkpoint carries that use too, so a crash after it does not lose it:
// a retry that stores nothing still marks the table as changed.
func TestDuplicateOnlyUseIsWrittenByThePeriodicCheckpoint(t *testing.T) {
	c := newSteppedClock(1_700_000_000)
	cfg := steppedConfig(t, c)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	tp := s.topic(testTopic)
	if err := tp.checkpointNow(); err != nil {
		t.Fatal(err)
	}
	c.pass(50)
	if ack := mustAppend(t, s, "edge", sid(1), 1, 5); ack.Duplicates != 5 {
		t.Fatalf("the retry: %+v", ack)
	}
	if err := tp.checkpointNow(); err != nil {
		t.Fatal(err)
	}
	ck, err := readCheckpoint(checkpointPath(cfg))
	if err != nil || len(ck.Streams) != 1 || ck.Streams[0].LastUsed != 1_700_000_050 {
		t.Fatalf("the checkpoint after a duplicate-only retry: %+v, %v; want last_used 1700000050", ck.Streams, err)
	}
}

// A checkpoint of version 1, as the first release wrote it, is read by this one: the table it
// holds is used (not rebuilt from the whole log), and each stream's use is its last record's time.
func TestACheckpointOfVersion1IsStillRead(t *testing.T) {
	c := newSteppedClock(1_700_000_000)
	cfg := steppedConfig(t, c)
	s := start(t, cfg)
	mustAppend(t, s, "edge", sid(1), 1, 5)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(checkpointPath(cfg))
	if err != nil || b[4] != 2 {
		t.Fatalf("the checkpoint written by Close: version %d, %v", b[4], err)
	}
	// Version 1 is version 2 without the last varint of the one stream, and its own checksum.
	body := b[:len(b)-4]
	cut := len(body) - 1
	for cut > 0 && body[cut-1]&0x80 != 0 {
		cut--
	}
	v1 := bytes.Clone(body[:cut])
	v1[4] = 1
	v1 = binary.BigEndian.AppendUint32(v1, crc32.Checksum(v1, crc32.MakeTable(crc32.Castagnoli)))
	if err := os.WriteFile(checkpointPath(cfg), v1, 0o600); err != nil {
		t.Fatal(err)
	}

	var logged strings.Builder
	cfg.Logger = slog.New(slog.NewTextHandler(&logged, nil))
	s = start(t, cfg)
	if strings.Contains(logged.String(), "checkpoint ignored") {
		t.Fatalf("a version 1 checkpoint was ignored: %s", logged.String())
	}
	if ack := mustAppend(t, s, "edge", sid(1), 1, 5); ack.Duplicates != 5 || ack.Accepted != 0 {
		t.Fatalf("a retry after loading a version 1 checkpoint: %+v", ack)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(checkpointPath(cfg)); err != nil || b[4] != 2 {
		t.Fatalf("after Close the checkpoint is version %d, %v; want 2", b[4], err)
	}
}
