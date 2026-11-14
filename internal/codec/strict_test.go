package codec

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestDecodeStrictRefusesWhatEncodingJSONWouldTake(t *testing.T) {
	type v struct {
		A int `json:"a"`
	}
	var ok v
	if err := DecodeStrict([]byte(`{"a":1}`), &ok); err != nil || ok.A != 1 {
		t.Fatalf("a good object: %+v, %v", ok, err)
	}
	for name, in := range map[string]string{
		"an unknown field": `{"a":1,"b":2}`,
		"a field twice":    `{"a":1,"a":2}`,
		"another case":     `{"A":1}`,
		"bytes after":      `{"a":1} {}`,
		"not JSON":         `a`,
		"empty":            ``,
		"invalid UTF-8":    "{\"a\":1,\"\xff\":2}",
	} {
		var got v
		if err := DecodeStrict([]byte(in), &got); err == nil {
			t.Errorf("%s: accepted, %+v", name, got)
		}
	}
}

func TestReadLimitedStopsOneByteOverTheLimit(t *testing.T) {
	for _, tc := range []struct {
		size int
		want error
	}{{0, nil}, {9, nil}, {10, nil}, {11, ErrTooLarge}, {1000, ErrTooLarge}} {
		in := bytes.Repeat([]byte("x"), tc.size)
		b, err := ReadLimited(bytes.NewReader(in), 10)
		if !errors.Is(err, tc.want) {
			t.Errorf("%d bytes: err = %v, want %v", tc.size, err, tc.want)
		}
		if tc.want == nil && !bytes.Equal(b, in) {
			t.Errorf("%d bytes: read %q", tc.size, b)
		}
	}
	// It reads no more than limit+1 of a reader that never ends.
	var n countingReader
	if _, err := ReadLimited(&n, 10); !errors.Is(err, ErrTooLarge) || n.n != 11 {
		t.Errorf("an endless reader: err = %v after %d bytes", err, n.n)
	}
	// A short read is not the end, and a read error is the caller's.
	if b, err := ReadLimited(iotest.OneByteReader(strings.NewReader("abcdef")), 10); err != nil || string(b) != "abcdef" {
		t.Errorf("a one-byte reader: %q, %v", b, err)
	}
	boom := errors.New("boom")
	if _, err := ReadLimited(iotest.ErrReader(boom), 10); !errors.Is(err, boom) {
		t.Errorf("a failing reader: %v", err)
	}
}

// countingReader never ends, and counts what it was asked for.
type countingReader struct{ n int }

func (c *countingReader) Read(p []byte) (int, error) {
	c.n += len(p)
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}
