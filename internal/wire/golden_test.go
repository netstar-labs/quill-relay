package wire

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/envelope"
)

// T1 (decision 4): every format's bytes are frozen. The hex below was derived
// by hand from docs/protocol.md, not produced by this package, and the same
// bytes are the worked examples there. A changed byte fails here.

func unhex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var (
	id1 = envelope.StreamID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	idA = envelope.StreamID(bytes.Repeat([]byte{0xaa}, 16))
)

const (
	goldenEnvelope    = "0107656467652d3037000102030405060708090a0b0c0d0e0fac0280c49fd50c68656c6c6f"
	goldenEnvelopeMin = "010161ffffffffffffffffffffffffffffffff0101"

	goldenAppendRequest = "01000102030405060708090a0b0c0d0e0f290280c49fd50c0568656c6c6f0000"
	goldenAck           = "01020103e807e9072a"
	goldenFrames        = "0102" +
		"e80782c49fd50c25" + goldenEnvelope +
		"e90784c49fd50c15" + goldenEnvelopeMin
	goldenErrorGap   = `{"version":1,"code":"gap","message":"records 5 to 9 are unavailable","from":5,"to":9}`
	goldenErrorLease = `{"version":1,"code":"lease_held","message":"consumer billing is leased","expires":1700000030}`
	// Version 2: each stream ends with varint(last_used). The bytes are worked out by hand from
	// docs/protocol.md: the first stream's last_used is 1700000010 (zigzag 3400000020, 94c49fd50c)
	// and the second's 1700000005 (zigzag 3400000010, 8ac49fd50c).
	goldenCheckpoint = "5152434b02" + "101112131415161718191a1b1c1d1e1f" + "e907" + "00" + "02" +
		"07656467652d3037" + "000102030405060708090a0b0c0d0e0f" + "ad02" + "e907" + "84c49fd50c" + "01" + "01" + "2aab02" + "00" + "00" + "94c49fd50c" +
		"03776562" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" + "07" + "8407" + "fec39fd50c" + "00" + "00" + "01" + "e0a79ed50c" + "8ac49fd50c" +
		"efb8216d"
	goldenCheckpointEmpty = "5152434b02" + "00000000000000000000000000000000" + "00" + "00" + "00" + "e515d9f2"
	// Version 1, as the first release wrote it: no last_used. Still read, each stream's last use
	// taken to be its last_seen.
	goldenCheckpointV1 = "5152434b01" + "101112131415161718191a1b1c1d1e1f" + "e907" + "00" + "02" +
		"07656467652d3037" + "000102030405060708090a0b0c0d0e0f" + "ad02" + "e907" + "84c49fd50c" + "01" + "01" + "2aab02" + "00" + "00" +
		"03776562" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" + "07" + "8407" + "fec39fd50c" + "00" + "00" + "01" + "e0a79ed50c" +
		"4b341033"
	goldenCheckpointEmptyV1 = "5152434b01" + "00000000000000000000000000000000" + "00" + "00" + "00" + "bcd1c135"
)

var (
	// One stream whose principal is the longest a name can be, 200 bytes (length c801, two bytes),
	// with a gap list as long as a checkpoint keeps it: 16 gaps (from 2i+1 to 2i+2), and the same
	// stream with 17, which is refused. The bytes are worked out by hand from docs/protocol.md and
	// the checksums computed outside this package with hash/crc32.
	goldenCheckpointLong = "5152434b02" + "101112131415161718191a1b1c1d1e1f" + "e907" + "00" + "01" +
		"c801" + goldenLongPrincipal + "000102030405060708090a0b0c0d0e0f" + "e807" + "e907" + "84c49fd50c" + "63" + "10" +
		"0102" + "0304" + "0506" + "0708" + "090a" + "0b0c" + "0d0e" + "0f10" + "1112" + "1314" + "1516" + "1718" + "191a" + "1b1c" + "1d1e" + "1f20" +
		"00" + "00" + "84c49fd50c" +
		"1c5b98ce"
	goldenCheckpointTooManyGaps = "5152434b02" + "101112131415161718191a1b1c1d1e1f" + "e907" + "00" + "01" +
		"c801" + goldenLongPrincipal + "000102030405060708090a0b0c0d0e0f" + "e807" + "e907" + "84c49fd50c" + "63" + "11" +
		"0102" + "0304" + "0506" + "0708" + "090a" + "0b0c" + "0d0e" + "0f10" + "1112" + "1314" + "1516" + "1718" + "191a" + "1b1c" + "1d1e" + "1f20" + "2122" +
		"00" + "00" + "84c49fd50c" +
		"97686976"
)

// 200 times the byte 'a', in hex.
var goldenLongPrincipal = strings.Repeat("61", 200)

var goldenCheckpointValue = Checkpoint{
	LogID:      [16]byte{16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31},
	CentralSeq: 1001,
	Streams: []Stream{
		{Principal: "edge-07", ID: id1, HWM: 301, LastCentral: 1001, LastSeen: 1700000002, LastUsed: 1700000010, GapsTotal: 1, Gaps: []Gap{{42, 299}}},
		{Principal: "web", ID: idA, HWM: 7, LastCentral: 900, LastSeen: 1699999999, LastUsed: 1700000005, Resets: 1, LastResetAt: 1699990000},
	},
}

// What version 1's bytes decode to: the file has no last_used, so each stream's last use is its last_seen.
var goldenCheckpointV1Value = Checkpoint{
	LogID:      goldenCheckpointValue.LogID,
	CentralSeq: 1001,
	Streams: []Stream{
		{Principal: "edge-07", ID: id1, HWM: 301, LastCentral: 1001, LastSeen: 1700000002, LastUsed: 1700000002, GapsTotal: 1, Gaps: []Gap{{42, 299}}},
		{Principal: "web", ID: idA, HWM: 7, LastCentral: 900, LastSeen: 1699999999, LastUsed: 1699999999, Resets: 1, LastResetAt: 1699990000},
	},
}

func TestGoldenAppendRequest(t *testing.T) {
	want := unhex(t, goldenAppendRequest)
	got := AppendRequestHeader(nil, id1, 41, 2)
	got = AppendRequestRecord(got, 1700000000, []byte("hello"))
	got = AppendRequestRecord(got, 0, nil)
	if !bytes.Equal(got, want) {
		t.Errorf("encoded %x\nwant    %x", got, want)
	}
	q, err := DecodeAppendRequest(want)
	if err != nil || q.StreamID != id1 || q.First != 41 || q.Count != 2 {
		t.Fatalf("decoded %+v, %v", q, err)
	}
	type rec struct {
		seq uint64
		at  int64
		p   string
	}
	var recs []rec
	for seq, r := range q.Records() {
		recs = append(recs, rec{seq, r.SourceAt, string(r.Payload)})
	}
	if want := []rec{{41, 1700000000, "hello"}, {42, 0, ""}}; !reflect.DeepEqual(recs, want) {
		t.Errorf("records %+v, want %+v", recs, want)
	}
}

// A payload and an envelope of 128 bytes or more have a two-byte length: 128 is 8001. The expected
// bytes are built here from docs/protocol.md, not by this package.
func TestGoldenLengthsOf128AndMore(t *testing.T) {
	body := bytes.Repeat([]byte{'a'}, 128)
	wantReq := unhex(t, "01"+"000102030405060708090a0b0c0d0e0f"+"29"+"01"+"00"+"8001"+strings.Repeat("61", 128))
	gotReq := AppendRequestRecord(AppendRequestHeader(nil, id1, 41, 1), 0, body)
	if !bytes.Equal(gotReq, wantReq) {
		t.Errorf("append request: encoded %x\nwant    %x", gotReq, wantReq)
	}
	q, err := DecodeAppendRequest(wantReq)
	if err != nil || q.Count != 1 {
		t.Fatalf("append request: decoded %+v, %v", q, err)
	}
	for _, r := range q.Records() {
		if !bytes.Equal(r.Payload, body) {
			t.Errorf("append request: payload of %d bytes", len(r.Payload))
		}
	}
	wantFrames := unhex(t, "01"+"01"+"01"+"00"+"8001"+strings.Repeat("61", 128))
	gotFrames := AppendFrame(AppendFramesHeader(nil, 1), 1, 0, body)
	if !bytes.Equal(gotFrames, wantFrames) {
		t.Errorf("frames: encoded %x\nwant    %x", gotFrames, wantFrames)
	}
	f, err := DecodeFrames(wantFrames)
	if err != nil || f.Count != 1 {
		t.Fatalf("frames: decoded %+v, %v", f, err)
	}
	for fr := range f.All() {
		if !bytes.Equal(fr.Envelope, body) {
			t.Errorf("frames: envelope of %d bytes", len(fr.Envelope))
		}
	}
}

// The record count of an append request and the frame count of a read response are uvarints too:
// 128 records is 8001 after the first sequence (and, for frames, after the version byte).
func TestGoldenCountsOf128(t *testing.T) {
	wantReq := unhex(t, "01"+"000102030405060708090a0b0c0d0e0f"+"29"+"8001")
	if got := AppendRequestHeader(nil, id1, 41, 128); !bytes.Equal(got, wantReq) {
		t.Errorf("append request header: encoded %x\nwant    %x", got, wantReq)
	}
	wantFrames := unhex(t, "01"+"8001")
	if got := AppendFramesHeader(nil, 128); !bytes.Equal(got, wantFrames) {
		t.Errorf("frames header: encoded %x\nwant    %x", got, wantFrames)
	}
}

func TestGoldenAck(t *testing.T) {
	want := unhex(t, goldenAck)
	a := Ack{Accepted: 2, Duplicates: 1, Gap: 3, FirstCentral: 1000, LastCentral: 1001, HWM: 42}
	got, err := AppendAck(nil, &a)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("encoded %x, %v\nwant    %x", got, err, want)
	}
	if dec, err := DecodeAck(want); err != nil || dec != a {
		t.Errorf("decoded %+v, %v", dec, err)
	}
}

func TestGoldenFrames(t *testing.T) {
	want := unhex(t, goldenFrames)
	e1, e2 := unhex(t, goldenEnvelope), unhex(t, goldenEnvelopeMin)
	got := AppendFramesHeader(nil, 2)
	got = AppendFrame(got, 1000, 1700000001, e1)
	got = AppendFrame(got, 1001, 1700000002, e2)
	if !bytes.Equal(got, want) {
		t.Errorf("encoded %x\nwant    %x", got, want)
	}
	f, err := DecodeFrames(want)
	if err != nil || f.Count != 2 {
		t.Fatalf("decoded %+v, %v", f, err)
	}
	var frames []Frame
	for fr := range f.All() {
		frames = append(frames, fr)
	}
	if want := []Frame{{1000, 1700000001, e1}, {1001, 1700000002, e2}}; !reflect.DeepEqual(frames, want) {
		t.Errorf("frames %+v", frames)
	}
	// The envelopes inside are the envelope package's own golden bytes.
	if e, err := envelope.Decode(frames[0].Envelope); err != nil || e.StreamSeq != 300 {
		t.Errorf("the first frame's envelope: %+v, %v", e, err)
	}
	// An empty read is a header with no frames.
	if f, err := DecodeFrames(AppendFramesHeader(nil, 0)); err != nil || f.Count != 0 {
		t.Errorf("an empty response: %+v, %v", f, err)
	}
}

func TestGoldenErrorBody(t *testing.T) {
	for want, e := range map[string]ErrorBody{
		goldenErrorGap:   {Code: CodeGap, Message: "records 5 to 9 are unavailable", From: 5, To: 9},
		goldenErrorLease: {Code: CodeLeaseHeld, Message: "consumer billing is leased", Expires: 1700000030},
	} {
		if got := EncodeError(e); string(got) != want {
			t.Errorf("encoded %s\nwant    %s", got, want)
		}
		e.Version = Version
		if dec, err := DecodeError([]byte(want)); err != nil || dec != e {
			t.Errorf("decoded %+v, %v", dec, err)
		}
	}
}

func TestGoldenCheckpoint(t *testing.T) {
	for name, g := range map[string]struct {
		hex string
		c   Checkpoint
	}{
		"two streams": {goldenCheckpoint, goldenCheckpointValue},
		"empty":       {goldenCheckpointEmpty, Checkpoint{}},
	} {
		want := unhex(t, g.hex)
		got, err := AppendCheckpoint(nil, &g.c)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: encoded %x, %v\nwant    %x", name, got, err, want)
		}
		dec, err := DecodeCheckpoint(want)
		if err != nil || !reflect.DeepEqual(dec, g.c) {
			t.Errorf("%s: decoded %+v, %v", name, dec, err)
		}
	}
}

// A stream's principal may be 200 bytes, its length two bytes of uvarint, and a stream keeps at most 16 gaps:
// a file with 16 is read, one with 17 is refused for that and not for its checksum.
func TestGoldenCheckpointLongPrincipalAndTheGapLimit(t *testing.T) {
	want := Checkpoint{
		LogID:      goldenCheckpointValue.LogID,
		CentralSeq: 1001,
		Streams: []Stream{{
			Principal: strings.Repeat("a", 200), ID: id1, HWM: 1000, LastCentral: 1001,
			LastSeen: 1700000002, LastUsed: 1700000002, GapsTotal: 99,
		}},
	}
	for i := range 16 {
		want.Streams[0].Gaps = append(want.Streams[0].Gaps, Gap{uint64(2*i + 1), uint64(2*i + 2)})
	}
	b := unhex(t, goldenCheckpointLong)
	if got, err := AppendCheckpoint(nil, &want); err != nil || !bytes.Equal(got, b) {
		t.Errorf("encoded %x, %v\nwant    %x", got, err, b)
	}
	if dec, err := DecodeCheckpoint(b); err != nil || !reflect.DeepEqual(dec, want) {
		t.Errorf("decoded %+v, %v", dec, err)
	}
	over := want
	over.Streams = []Stream{want.Streams[0]}
	over.Streams[0].Gaps = append(append([]Gap(nil), want.Streams[0].Gaps...), Gap{33, 34})
	if _, err := AppendCheckpoint(nil, &over); !errors.Is(err, ErrMalformed) {
		t.Errorf("17 gaps were encoded: %v", err)
	}
	_, err := DecodeCheckpoint(unhex(t, goldenCheckpointTooManyGaps))
	if !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), "17 gaps") {
		t.Errorf("17 gaps: %v", err)
	}
}

// The stream count is a uvarint too: a checkpoint of 128 streams has a two-byte count, 8001. The
// expected bytes are built here from docs/protocol.md, one fixed-size stream at a time, and the
// checksum computed with hash/crc32, not by this package.
func TestGoldenCheckpointOf128Streams(t *testing.T) {
	const n = 128
	want := Checkpoint{LogID: goldenCheckpointValue.LogID, CentralSeq: 1001}
	b := unhex(t, "5152434b02"+"101112131415161718191a1b1c1d1e1f"+"e907"+"00"+"8001")
	for i := range n {
		name := fmt.Sprintf("s%03d", i)
		want.Streams = append(want.Streams, Stream{Principal: name, ID: id1, HWM: 1, LastCentral: 1})
		b = append(b, unhex(t, "04"+hex.EncodeToString([]byte(name))+"000102030405060708090a0b0c0d0e0f"+"01"+"01"+"00"+"00"+"00"+"00"+"00"+"00")...)
	}
	b = binary.BigEndian.AppendUint32(b, crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)))
	if got, err := AppendCheckpoint(nil, &want); err != nil || !bytes.Equal(got, b) {
		t.Errorf("encoded %d bytes, %v; the count and the streams differ from the bytes built by hand (%d bytes)", len(got), err, len(b))
	}
	if dec, err := DecodeCheckpoint(b); err != nil || !reflect.DeepEqual(dec, want) {
		t.Errorf("decoded %d streams, %v", len(dec.Streams), err)
	}
}

// A checkpoint of version 1, as the first release wrote it, is still read; the empty one too.
// It is never written again: encoding what it decoded to gives version 2.
func TestGoldenCheckpointVersion1IsStillRead(t *testing.T) {
	for name, g := range map[string]struct {
		hex string
		c   Checkpoint
	}{
		"two streams": {goldenCheckpointV1, goldenCheckpointV1Value},
		"empty":       {goldenCheckpointEmptyV1, Checkpoint{}},
	} {
		dec, err := DecodeCheckpoint(unhex(t, g.hex))
		if err != nil || !reflect.DeepEqual(dec, g.c) {
			t.Errorf("%s: decoded %+v, %v", name, dec, err)
		}
		if b, err := AppendCheckpoint(nil, &dec); err != nil || b[4] != CheckpointVersion {
			t.Errorf("%s: re-encoded as version %d, %v", name, b[4], err)
		}
	}
}

// Every binary format refuses each proper prefix of a valid encoding and any
// byte after it: a truncated or padded body is never read as a shorter one.
func TestEveryPrefixAndEveryTrailingByteIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		hex    string
		decode func([]byte) error
	}{
		"append request": {goldenAppendRequest, func(b []byte) error { _, err := DecodeAppendRequest(b); return err }},
		"ack":            {goldenAck, func(b []byte) error { _, err := DecodeAck(b); return err }},
		"frames":         {goldenFrames, func(b []byte) error { _, err := DecodeFrames(b); return err }},
		"checkpoint":     {goldenCheckpoint, func(b []byte) error { _, err := DecodeCheckpoint(b); return err }},
		"checkpoint v1":  {goldenCheckpointV1, func(b []byte) error { _, err := DecodeCheckpoint(b); return err }},
	} {
		good := unhex(t, c.hex)
		if err := c.decode(good); err != nil {
			t.Fatalf("%s: the golden bytes: %v", name, err)
		}
		for n := 0; n < len(good); n++ {
			if err := c.decode(good[:n]); !errors.Is(err, ErrMalformed) {
				t.Errorf("%s: a %d-byte prefix: %v", name, n, err)
			}
		}
		if err := c.decode(append(bytes.Clone(good), 0)); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: a trailing byte: %v", name, err)
		}
		bad, version := bytes.Clone(good), byte(2)
		if strings.HasPrefix(name, "checkpoint") {
			bad[4], version = 3, 3 // the checkpoint file is at version 2, and 1 is still read
		} else {
			bad[0] = 2
		}
		if err := c.decode(bad); !errors.Is(err, ErrVersion) {
			t.Errorf("%s: version %d: %v", name, version, err)
		}
	}
}
