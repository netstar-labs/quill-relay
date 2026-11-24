package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
)

// What the data verbs print is read by scripts: `read -json | jq .time`, a grep
// for `hole`, a parse of `consumers`. These tests hold every word, separator and
// order by a hand-written literal, so that a rename, a reorder or a changed time
// layout fails here and is decided on rather than shipped by accident. A changed
// line is a change to the command's output, which needs a recorded decision
// (docs/design/decisions.md): do not edit the expected text to make a test pass.

// testStream is 000102...0f.
func testStream() envelope.StreamID {
	var id envelope.StreamID
	for i := range id {
		id[i] = byte(i)
	}
	return id
}

func TestRecordsAreWrittenByHandWrittenLiterals(t *testing.T) {
	text := client.Record{Seq: 7, At: 1700000000, Principal: "edge", StreamID: testStream(), StreamSeq: 3, SourceAt: 1699999999, Payload: []byte("hi \"x\"\n")}
	binary := client.Record{Seq: 8, At: 0, Principal: "edge", StreamID: testStream(), StreamSeq: 4, Payload: []byte{0xff, 0xfe}}
	const stream = "000102030405060708090a0b0c0d0e0f"
	for _, tc := range []struct {
		name string
		json bool
		rec  client.Record
		want string
	}{
		{"text", false, text, "7\t2023-11-14T22:13:20Z\tedge\t00010203:3\t\"hi \\\"x\\\"\\n\"\n"},
		{"text, not text", false, binary, "8\t1970-01-01T00:00:00Z\tedge\t00010203:4\tb64://4=\n"},
		{"json", true, text, `{"seq":7,"at":1700000000,"time":"2023-11-14T22:13:20Z","len":7,"principal":"edge","stream":"` + stream +
			`","stream_seq":3,"source_at":1699999999,"payload":"hi \"x\"\u000a"}` + "\n"},
		{"json, not text", true, binary, `{"seq":8,"at":0,"time":"1970-01-01T00:00:00Z","len":2,"principal":"edge","stream":"` + stream +
			`","stream_seq":4,"source_at":0,"payload_b64":"//4="}` + "\n"},
	} {
		var out bytes.Buffer
		if err := (&printer{w: &out, json: tc.json}).print(tc.rec); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if out.String() != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, out.String(), tc.want)
		}
	}
}

func TestStatIsWrittenByHandWrittenLiterals(t *testing.T) {
	for _, tc := range []struct {
		name string
		st   client.Stats
		want string
	}{
		{"whole", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n"},
		{"holes and an incomplete table", client.Stats{Head: 9, First: 3, Records: 5, Bytes: 100, Segments: 1,
			Holes: []quill.Hole{{From: 4, To: 5}, {From: 8, To: 8}}, DedupIncomplete: true},
			"head 9\nfirst 3\nrecords 5\nbytes 100\nsegments 1\nhole 4 to 5\nhole 8 to 8\n" +
				"dedup incomplete: the relay rebuilt its stream table across a gap; a retry of records older than the gap may be stored twice\n"},
		// Buffered records alone are a healthy topic between an append and its flush: no line.
		{"records held for a moment", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, BufferedRecords: 2, LastFlushOK: time.Unix(1700000000, 0)},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n"},
		{"disk full", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, DiskFull: true, LastFlushOK: time.Unix(1700000000, 0)},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"disk full: the topic's free space is below its floor and every append is refused; last write 2023-11-14T22:13:20Z\n"},
		{"stale consumers and dropped segments", client.Stats{Head: 9, First: 4, Records: 6, Bytes: 100, Segments: 1, StaleConsumers: []string{"billing", "a\x1bb"}, DroppedSegments: 3},
			"head 9\nfirst 4\nrecords 6\nbytes 100\nsegments 1\n" +
				"stale consumers: billing, a\\x1bb: consumer_ttl has ended their protection, so retention deletes what they have not read\n" +
				"dropped segments: 3: deleted while a consumer was still below them, since the relay opened this topic's log\n"},
		// Each count is a line only while it is above zero; one set does not print the other.
		{"streams forgotten", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, Evicted: 4, Expired: 2},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"streams evicted: 4: dropped to make room for a new stream, since the relay opened this topic's log; a retry for one is stored again\n" +
				"streams expired: 2: unused for stream_ttl, since the relay opened this topic's log; a retry for one is stored again\n"},
		{"streams expired only", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, Expired: 1},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"streams expired: 1: unused for stream_ttl, since the relay opened this topic's log; a retry for one is stored again\n"},
		{"checkpoint failing", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, CheckpointFailing: true, CheckpointAge: 95 * time.Second},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"checkpoint failing: the relay cannot write this topic's checkpoint, so a crash or a restart now loses what it keeps beyond the log; the checkpoint is 1m35s old\n"},
		{"checkpoint failing without an age", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, CheckpointFailing: true},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"checkpoint failing: the relay cannot write this topic's checkpoint, so a crash or a restart now loses what it keeps beyond the log\n"},
		{"log reopened", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, Reopens: 3},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"reopens: 3: the log of this topic failed and was reopened, since the relay began serving it; each one refused every request with 503 reopening for a moment\n"},
		{"holes unknown", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, HolesUnknown: true},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"holes unknown, a read met a gap: a segment of this topic's log was lost or damaged since the relay opened it, so the holes and records above are out of date until the relay restarts; a read of the missing range is refused 416\n"},
		{"flush failing", client.Stats{Head: 9, First: 1, Records: 9, Bytes: 4096, Segments: 2, FlushFailing: true, BufferedRecords: 3},
			"head 9\nfirst 1\nrecords 9\nbytes 4096\nsegments 2\n" +
				"flush failing: the relay cannot write this topic's log; 3 records are held in memory and are not durable\n"},
	} {
		var out bytes.Buffer
		writeStats(&out, tc.st)
		if out.String() != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, out.String(), tc.want)
		}
	}
}

func TestStreamsAreWrittenByHandWrittenLiterals(t *testing.T) {
	// A time of another zone, with a fraction: printed in UTC, to the second.
	seen := time.Date(2023, 11, 14, 23, 13, 20, 999_000_000, time.FixedZone("x", 3600))
	for _, tc := range []struct {
		name string
		s    client.StreamInfo
		want string
	}{
		{"plain", client.StreamInfo{ID: testStream(), HWM: 3, LastCentral: 5, LastSeen: seen},
			"000102030405060708090a0b0c0d0e0f mark 3 at 5 seen 2023-11-14T22:13:20Z gaps 0 resets 0"},
		{"gaps and resets", client.StreamInfo{ID: testStream(), HWM: 12, LastCentral: 40, LastSeen: seen, GapsTotal: 2, Resets: 1,
			Gaps: []quill.Hole{{From: 4, To: 5}, {From: 9, To: 9}}},
			"000102030405060708090a0b0c0d0e0f mark 12 at 40 seen 2023-11-14T22:13:20Z gaps 2 resets 1 gap 4-5 gap 9-9"},
	} {
		if got := streamLine(tc.s); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

func TestConsumersAreWrittenByHandWrittenLiterals(t *testing.T) {
	for _, tc := range []struct {
		name string
		ci   client.ConsumerInfo
		want string
	}{
		{"plain", client.ConsumerInfo{Name: "tail-1", Offset: 6, Lag: 0}, "tail-1 offset 6 lag 0"},
		{"every mark, in this order", client.ConsumerInfo{Name: "c", Offset: 1, Lag: 2, Protected: true, Leased: true, Damaged: true},
			"c offset 1 lag 2 protected leased DAMAGED"},
		{"leased", client.ConsumerInfo{Name: "c", Offset: 1, Lag: 2, Leased: true}, "c offset 1 lag 2 leased"},
		{"damaged", client.ConsumerInfo{Name: "c", Damaged: true}, "c offset 0 lag 0 DAMAGED"},
		{"released by consumer_ttl", client.ConsumerInfo{Name: "c", Offset: 1, Lag: 30, Protected: true, Leased: true, BehindFirst: true, Stale: true},
			"c offset 1 lag 30 protected leased BEHIND-FIRST STALE"},
		{"behind first only", client.ConsumerInfo{Name: "c", Offset: 1, Lag: 30, BehindFirst: true}, "c offset 1 lag 30 BEHIND-FIRST"},
		{"stale only", client.ConsumerInfo{Name: "c", Offset: 4, Lag: 5, Protected: true, Stale: true}, "c offset 4 lag 5 protected STALE"},
	} {
		if got := consumerLine(tc.ci); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}
