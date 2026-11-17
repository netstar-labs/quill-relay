package wire

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

// T2 (G9): no decoder panics on any bytes, each returns only its typed errors,
// and whatever a binary decoder accepts encodes back to exactly those bytes. That
// last property is what "rejects trailing bytes" and "one encoding per value"
// mean, checked on every input the fuzzer finds.

func typed(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrMalformed) && !errors.Is(err, ErrVersion) {
		t.Fatalf("an untyped error: %v", err)
	}
}

func FuzzDecodeAppendRequest(f *testing.F) {
	f.Add(unhex(f, goldenAppendRequest))
	f.Add(request(1, 1<<62, 0))
	f.Fuzz(func(t *testing.T, b []byte) {
		q, err := DecodeAppendRequest(b)
		if err != nil {
			typed(t, err)
			return
		}
		again := AppendRequestHeader(nil, q.StreamID, q.First, q.Count)
		n, last := 0, q.First-1
		for seq, r := range q.Records() {
			if seq != last+1 || seq > MaxStreamSeq {
				t.Fatalf("sequence %d after %d", seq, last)
			}
			again = AppendRequestRecord(again, r.SourceAt, r.Payload)
			n, last = n+1, seq
		}
		if n != q.Count || n == 0 || !bytes.Equal(again, b) {
			t.Fatalf("accepted %x: %d of %d records, re-encoded %x", b, n, q.Count, again)
		}
	})
}

func FuzzDecodeAck(f *testing.F) {
	f.Add(unhex(f, goldenAck))
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := DecodeAck(b)
		if err != nil {
			typed(t, err)
			return
		}
		if again, err := AppendAck(nil, &a); err != nil || !bytes.Equal(again, b) {
			t.Fatalf("accepted %x, re-encoded %x, %v", b, again, err)
		}
	})
}

func FuzzDecodeFrames(f *testing.F) {
	f.Add(unhex(f, goldenFrames))
	f.Add([]byte{Version, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		fs, err := DecodeFrames(b)
		if err != nil {
			typed(t, err)
			return
		}
		again := AppendFramesHeader(nil, fs.Count)
		n := 0
		for fr := range fs.All() {
			again = AppendFrame(again, fr.Seq, fr.At, fr.Envelope)
			n++
		}
		if n != fs.Count || !bytes.Equal(again, b) {
			t.Fatalf("accepted %x: %d of %d frames, re-encoded %x", b, n, fs.Count, again)
		}
	})
}

func FuzzDecodeError(f *testing.F) {
	f.Add([]byte(goldenErrorGap))
	f.Add([]byte(goldenErrorLease))
	f.Add([]byte(`{"version":1,"code":"x","message":"\ud800"}`))
	f.Add([]byte(`{"version":1,"code":"gap","code":"busy","message":"m"}`))
	f.Add([]byte(`{"Version":1,"CODE":"gap","message":"m"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		e, err := DecodeError(b)
		if err != nil {
			typed(t, err)
			return
		}
		// JSON has many spellings of one value, so the check is on the value. A
		// message is cut on encoding, so only one that fits must survive.
		again, err := DecodeError(EncodeError(e))
		if err != nil {
			t.Fatalf("accepted %q but its re-encoding does not decode: %v", b, err)
		}
		if len(e.Message) <= maxErrorMessage && again != e {
			t.Fatalf("accepted %q as %+v, re-decoded as %+v", b, e, again)
		}
	})
}

func FuzzDecodeCheckpoint(f *testing.F) {
	golden := unhex(f, goldenCheckpoint)
	f.Add(golden)
	f.Add(golden[:len(golden)-4])
	f.Add(unhex(f, goldenCheckpointEmpty))
	f.Add(unhex(f, goldenCheckpointV1))
	f.Add(unhex(f, goldenCheckpointEmptyV1))
	f.Fuzz(func(t *testing.T, b []byte) {
		// The fuzzer cannot guess a checksum, so each input is tried as it is and
		// again as a body with the right checksum appended.
		for _, in := range [][]byte{b, seal(bytes.Clone(b))} {
			c, err := DecodeCheckpoint(in)
			if err != nil {
				typed(t, err)
				continue
			}
			// A version 2 file encodes back to the same bytes. A version 1 file is read and
			// written as version 2, with a last_used the file did not hold.
			again, err := AppendCheckpoint(nil, &c)
			if err != nil || (in[4] == CheckpointVersion && !bytes.Equal(again, in)) {
				t.Fatalf("accepted %x, re-encoded %x, %v", in, again, err)
			}
			if back, err := DecodeCheckpoint(again); err != nil || !reflect.DeepEqual(back, c) {
				t.Fatalf("the re-encoding decodes as %+v, %v", back, err)
			}
		}
	})
}
