package wire

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"math"
	"runtime"
	"strings"
	"testing"
)

// request builds an append request body of n empty records.
func request(first, count uint64, n int) []byte {
	b := append([]byte{Version}, id1[:]...)
	b = binary.AppendUvarint(b, first)
	b = binary.AppendUvarint(b, count)
	for range n {
		b = AppendRequestRecord(b, 0, nil)
	}
	return b
}

// T3 (decisions 5, 8): the records of a request get first … first+n−1, and a
// range that would pass the largest stream sequence is refused whole.
func TestImplicitSequencesAndTheirCeiling(t *testing.T) {
	q, err := DecodeAppendRequest(request(MaxStreamSeq-2, 3, 3))
	if err != nil {
		t.Fatalf("a request ending exactly at the largest sequence: %v", err)
	}
	var seqs []uint64
	for seq := range q.Records() {
		seqs = append(seqs, seq)
	}
	if len(seqs) != 3 || seqs[0] != MaxStreamSeq-2 || seqs[1] != MaxStreamSeq-1 || seqs[2] != MaxStreamSeq {
		t.Errorf("sequences %v", seqs)
	}
	// A request that starts at the largest sequence holds one record: the
	// sequence itself is a stream sequence, only the one after it is not.
	if q, err := DecodeAppendRequest(request(MaxStreamSeq, 1, 1)); err != nil || q.First != MaxStreamSeq {
		t.Errorf("a request of one record at exactly the largest sequence: first %d, %v", q.First, err)
	}
	for name, b := range map[string][]byte{
		"two records from the largest": request(MaxStreamSeq, 2, 2),
		"one past the largest":         request(MaxStreamSeq-2, 4, 4),
		"first is 2^63-1":              request(MaxStreamSeq+1, 1, 1),
		"first is 2^64-1":              request(math.MaxUint64, 1, 1),
		"first + count wraps":          request(2, math.MaxUint64, 1),
		"first is 0":                   request(0, 1, 1),
		"no records":                   request(1, 0, 0),
	} {
		if _, err := DecodeAppendRequest(b); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A first sequence of 0 says that sequences start at 1; it does not say it passes the largest.
	if _, err := DecodeAppendRequest(request(0, 2, 2)); err == nil || !strings.Contains(err.Error(), "stream sequences start at 1") || strings.Contains(err.Error(), "pass the largest") {
		t.Errorf("first is 0: %v", err)
	}
	if _, err := DecodeAppendRequest(request(MaxStreamSeq, 2, 2)); err == nil || !strings.Contains(err.Error(), "pass the largest sequence") {
		t.Errorf("two records from the largest: %v", err)
	}
	// Stopping the iteration early is allowed.
	for seq := range q.Records() {
		if seq != MaxStreamSeq-2 {
			t.Errorf("first sequence %d", seq)
		}
		break
	}
}

func TestAppendRequestCountMustMatchTheRecords(t *testing.T) {
	for name, b := range map[string][]byte{
		"declares 3, holds 2":      request(1, 3, 2),
		"declares 2, holds 3":      request(1, 2, 3),
		"payload longer than body": append(request(1, 1, 0), 0, 5, 'a'),
		"padded payload length":    append(request(1, 1, 0), 0, 0x80, 0x00),
		"padded source time":       append(request(1, 1, 0), 0x80, 0x00, 0),
		"padded count":             append(append([]byte{Version}, id1[:]...), 1, 0x81, 0x00, 0, 0),
		"short stream id":          {Version, 1, 2, 3},
	} {
		if _, err := DecodeAppendRequest(b); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAckFieldsMustAgree(t *testing.T) {
	for name, a := range map[string]Ack{
		"nothing accepted but a central range": {Duplicates: 1, FirstCentral: 5, LastCentral: 5, HWM: 1},
		"nothing accepted but a gap":           {Duplicates: 1, Gap: 2, HWM: 1},
		"range shorter than accepted":          {Accepted: 3, FirstCentral: 5, LastCentral: 6, HWM: 3},
		"range longer than accepted":           {Accepted: 1, FirstCentral: 5, LastCentral: 6, HWM: 1},
		"range backwards":                      {Accepted: 1, FirstCentral: 6, LastCentral: 5, HWM: 1},
		"central sequence 0":                   {Accepted: 1, HWM: 1},
		"mark past the largest sequence":       {Accepted: 1, FirstCentral: 1, LastCentral: 1, HWM: MaxStreamSeq + 1},
	} {
		if got, err := AppendAck([]byte("keep"), &a); !errors.Is(err, ErrMalformed) || string(got) != "keep" {
			t.Errorf("%s: AppendAck = %x, %v", name, got, err)
		}
		raw := []byte{Version}
		for _, v := range []uint64{a.Accepted, a.Duplicates, a.Gap, a.FirstCentral, a.LastCentral, a.HWM} {
			raw = binary.AppendUvarint(raw, v)
		}
		if _, err := DecodeAck(raw); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: DecodeAck = %v", name, err)
		}
	}
	all := Ack{Duplicates: 4, HWM: 9}
	if b, err := AppendAck(nil, &all); err != nil {
		t.Errorf("an all-duplicate ack: %v", err)
	} else if dec, err := DecodeAck(b); err != nil || dec != all {
		t.Errorf("an all-duplicate ack decoded as %+v, %v", dec, err)
	}
	// The mark may be the largest stream sequence itself, the last a stream has.
	last := Ack{Accepted: 1, FirstCentral: 1, LastCentral: 1, HWM: MaxStreamSeq}
	if b, err := AppendAck(nil, &last); err != nil {
		t.Errorf("an ack whose mark is the largest sequence: %v", err)
	} else if dec, err := DecodeAck(b); err != nil || dec != last {
		t.Errorf("an ack whose mark is the largest sequence decoded as %+v, %v", dec, err)
	}
}

func TestFramesSequencesMustAscendFromOne(t *testing.T) {
	frames := func(seqs ...uint64) []byte {
		b := AppendFramesHeader(nil, len(seqs))
		for _, s := range seqs {
			b = AppendFrame(b, s, 0, []byte{1})
		}
		return b
	}
	if _, err := DecodeFrames(frames(1, 2, 9)); err != nil {
		t.Errorf("ascending sequences: %v", err)
	}
	for name, b := range map[string][]byte{
		"sequence 0":       frames(0),
		"repeated":         frames(4, 4),
		"descending":       frames(4, 3),
		"declares 2 of 1":  append(AppendFramesHeader(nil, 2), frames(1)[2:]...),
		"declares 0 of 1":  append(AppendFramesHeader(nil, 0), frames(1)[2:]...),
		"envelope too big": append(AppendFramesHeader(nil, 1), 1, 0, 9, 'x'),
	} {
		if _, err := DecodeFrames(b); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	f, _ := DecodeFrames(frames(1, 2, 9))
	for fr := range f.All() {
		if fr.Seq != 1 {
			t.Errorf("first frame %d", fr.Seq)
		}
		break
	}
}

func TestErrorBodyIsDecodedStrictly(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		want error
	}{
		"unknown field":     {`{"version":1,"code":"gap","message":"m","extra":1}`, ErrMalformed},
		"duplicate code":    {`{"version":1,"code":"gap","code":"busy","message":"m"}`, ErrMalformed},
		"duplicate version": {`{"version":2,"version":1,"code":"gap","message":"m"}`, ErrMalformed},
		"wrong-case member": {`{"Version":1,"CODE":"gap","message":"m"}`, ErrMalformed},
		"trailing object":   {goldenErrorGap + `{}`, ErrMalformed},
		"trailing bytes":    {goldenErrorGap + ` x`, ErrMalformed},
		"no code":           {`{"version":1,"message":"m"}`, ErrMalformed},
		"version 2":         {`{"version":2,"code":"gap","message":"m"}`, ErrVersion},
		"no version":        {`{"code":"gap","message":"m"}`, ErrVersion},
		"not an object":     {`[1]`, ErrMalformed},
		"negative from":     {`{"version":1,"code":"gap","message":"m","from":-1}`, ErrMalformed},
		"empty":             {``, ErrMalformed},
		"html":              {`<html>502 Bad Gateway</html>`, ErrMalformed},
		"too long":          {`{"version":1,"code":"gap","message":"` + strings.Repeat("m", MaxErrorBody) + `"}`, ErrMalformed},
	} {
		if _, err := DecodeError([]byte(c.body)); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if _, err := DecodeError([]byte(goldenErrorGap + "\n")); err != nil {
		t.Errorf("a trailing newline: %v", err)
	}
	// Whatever the message, the encoded body is one a client will read.
	for _, msg := range []string{strings.Repeat("\x00", 10000), strings.Repeat("é", 5000), strings.Repeat(`"`, 9000)} {
		b := EncodeError(ErrorBody{Code: CodeStorage, Message: msg})
		if _, err := DecodeError(b); err != nil || len(b) > MaxErrorBody {
			t.Errorf("a %d-byte message encodes to %d bytes: %v", len(msg), len(b), err)
		}
	}
}

// seal appends the checkpoint CRC to a hand-built body.
func seal(body []byte) []byte {
	return binary.BigEndian.AppendUint32(body, crc32.Checksum(body, crc32.MakeTable(crc32.Castagnoli)))
}

func TestCheckpointRefusals(t *testing.T) {
	good := goldenCheckpointValue
	edit := func(f func(c *Checkpoint)) Checkpoint {
		c := good
		c.Streams = append([]Stream(nil), good.Streams...)
		f(&c)
		return c
	}
	for name, c := range map[string]Checkpoint{
		"streams out of order":     edit(func(c *Checkpoint) { c.Streams[0], c.Streams[1] = c.Streams[1], c.Streams[0] }),
		"the same stream twice":    edit(func(c *Checkpoint) { c.Streams[1] = c.Streams[0] }),
		"ids out of order":         edit(func(c *Checkpoint) { c.Streams[1].Principal = "edge-07"; c.Streams[1].ID = [16]byte{} }),
		"bad principal":            edit(func(c *Checkpoint) { c.Streams[0].Principal = "Edge" }),
		"mark past the largest":    edit(func(c *Checkpoint) { c.Streams[0].HWM = MaxStreamSeq + 1 }),
		"last record past the log": edit(func(c *Checkpoint) { c.Streams[0].LastCentral = c.CentralSeq + 1 }),
		"no last record":           edit(func(c *Checkpoint) { c.Streams[0].LastCentral = 0 }),
		"gap backwards":            edit(func(c *Checkpoint) { c.Streams[0].Gaps = []Gap{{9, 8}} }),
		"gap from 0":               edit(func(c *Checkpoint) { c.Streams[0].Gaps = []Gap{{0, 8}} }),
		"gap past the largest":     edit(func(c *Checkpoint) { c.Streams[0].Gaps = []Gap{{1, MaxStreamSeq + 1}} }),
		"more gaps than the total": edit(func(c *Checkpoint) { c.Streams[0].GapsTotal = 0 }),
		"more gaps than a stream keeps": edit(func(c *Checkpoint) {
			c.Streams[0].Gaps = make([]Gap, MaxGaps+1)
			for i := range c.Streams[0].Gaps {
				c.Streams[0].Gaps[i] = Gap{1, 1}
			}
			c.Streams[0].GapsTotal = MaxGaps + 1
		}),
	} {
		if got, err := AppendCheckpoint([]byte("keep"), &c); !errors.Is(err, ErrMalformed) || string(got) != "keep" {
			t.Errorf("%s: AppendCheckpoint = %v", name, err)
		}
	}
	// The same ids in order under one principal are fine, as are MaxGaps gaps.
	ok := edit(func(c *Checkpoint) {
		c.Streams[1].Principal = "edge-07"
		c.Streams[0].Gaps = make([]Gap, MaxGaps)
		for i := range c.Streams[0].Gaps {
			c.Streams[0].Gaps[i] = Gap{uint64(i + 1), uint64(i + 1)}
		}
		c.Streams[0].GapsTotal = 99
	})
	b, err := AppendCheckpoint(nil, &ok)
	if err != nil {
		t.Fatalf("a valid checkpoint: %v", err)
	}
	if _, err := DecodeCheckpoint(b); err != nil {
		t.Fatalf("a valid checkpoint did not decode: %v", err)
	}

	raw := unhex(t, goldenCheckpoint)
	body := raw[:len(raw)-4]
	// Every single-bit change is caught, by the magic, the version or the checksum.
	for i := range raw {
		flipped := bytes.Clone(raw)
		flipped[i] ^= 0x10
		if _, err := DecodeCheckpoint(flipped); err == nil {
			t.Fatalf("a flipped bit in byte %d was accepted", i)
		}
	}
	for name, b := range map[string][]byte{
		"wrong magic":      seal(append([]byte("QRCX"), body[4:]...)),
		"a stream dropped": seal(body[:len(body)-41]), // the second stream is 41 bytes
		"a byte added":     seal(append(bytes.Clone(body), 0)),
		// The header is 25 bytes and the first stream 45: swap the two streams, then repeat one.
		"streams swapped":       seal(append(append(bytes.Clone(body[:25]), body[70:]...), body[25:70]...)),
		"the same stream twice": seal(append(append(bytes.Clone(body[:25]), body[25:70]...), body[25:70]...)),
	} {
		if _, err := DecodeCheckpoint(b); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// allocated reports the fewest bytes f allocates in any of several runs. TotalAlloc counts the whole
// process, so a goroutine that is not f (the runtime's, the race detector's, the test framework's)
// adds to one run now and then; a decoder that allocates from a declared count does it in every run,
// so the smallest is the decoder's own.
func allocated(f func()) uint64 {
	least := ^uint64(0)
	for range 9 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		f()
		runtime.ReadMemStats(&after)
		least = min(least, after.TotalAlloc-before.TotalAlloc)
	}
	return least
}

// T2 (G9): a decoder never allocates from a count or a length it read. Each
// input here is a few bytes that declare up to 2^62 of something.
func TestADeclaredCountAllocatesNothing(t *testing.T) {
	huge := binary.AppendUvarint(nil, 1<<62)
	ckHead := append([]byte("QRCK\x01"), make([]byte, 16)...)
	ckHead = append(ckHead, 0, 0)
	for name, c := range map[string]struct {
		b      []byte
		decode func([]byte) error
	}{
		"append request records": {append(append(append([]byte{Version}, id1[:]...), 1), huge...),
			func(b []byte) error { _, err := DecodeAppendRequest(b); return err }},
		"append request payload": {append(request(1, 1, 0), append([]byte{0}, huge...)...),
			func(b []byte) error { _, err := DecodeAppendRequest(b); return err }},
		"frames": {append([]byte{Version}, huge...),
			func(b []byte) error { _, err := DecodeFrames(b); return err }},
		"frame envelope": {append(append([]byte{Version, 1, 1, 0}, huge...), 'x'),
			func(b []byte) error { _, err := DecodeFrames(b); return err }},
		"checkpoint streams": {seal(append(bytes.Clone(ckHead), huge...)),
			func(b []byte) error { _, err := DecodeCheckpoint(b); return err }},
		"checkpoint principal": {seal(append(append(append(bytes.Clone(ckHead), 1), huge...), make([]byte, 64)...)),
			func(b []byte) error { _, err := DecodeCheckpoint(b); return err }},
		"checkpoint gaps": {seal(append(append(append(append(bytes.Clone(ckHead), 1, 1, 'a'), make([]byte, 16)...), 1, 0, 0, 0), huge...)),
			func(b []byte) error { _, err := DecodeCheckpoint(b); return err }},
	} {
		var err error
		if n := allocated(func() { err = c.decode(c.b) }); n > 4096 {
			t.Errorf("%s: decoding %d bytes allocated %d", name, len(c.b), n)
		}
		if !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
