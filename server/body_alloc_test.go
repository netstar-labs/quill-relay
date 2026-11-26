package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/wire"
)

// chunked serves n bytes in reads of at most 16 KiB, as a connection does, then
// ends with end.
type chunked struct {
	n   int
	end error
}

func (c *chunked) Read(p []byte) (int, error) {
	if c.n == 0 {
		return 0, c.end
	}
	k := min(len(p), 16<<10, c.n)
	clear(p[:k])
	c.n -= k
	return k, nil
}

func bodyCall(body io.Reader, declared int64) *call {
	return &call{w: httptest.NewRecorder(), r: &http.Request{Body: io.NopCloser(body), ContentLength: declared}}
}

// Decisions 48 and 86 size the relay's memory as 256 bodies of 4 MiB, 1 GiB. A body
// whose length is declared must be held once, not as the chunks io.ReadAll keeps
// until the end plus its final copy, which was 2.3 times the body at the peak.
func TestAnHonestBodyIsHeldOnce(t *testing.T) {
	const size = 4<<20 - 64
	c := bodyCall(&chunked{n: size, end: io.EOF}, size)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	body, err := c.readBody(4 << 20)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != size {
		t.Fatalf("read %d bytes, want %d", len(body), size)
	}
	got := after.TotalAlloc - before.TotalAlloc
	if limit := uint64(size) * 12 / 10; got > limit {
		t.Fatalf("reading a body of %d bytes allocated %d bytes (%.2fx), want at most %d (1.2x)", size, got, float64(got)/size, limit)
	}
}

// The way a body ends is unchanged by sizing the buffer from its declared length.
func TestReadBodyEndsAsBefore(t *testing.T) {
	for _, c := range []struct {
		name     string
		n        int
		end      error
		declared int64
		limit    int64
		want     int    // bytes, when status is 0
		status   int    // refusal status, 0 for none
		code     string // refusal code
	}{
		{"declared, as many bytes arrive", 300 << 10, io.EOF, 300 << 10, 1 << 20, 300 << 10, 0, ""},
		{"declared, fewer than the first chunk", 100, io.EOF, 100, 1 << 20, 100, 0, ""},
		{"declared exactly the first chunk", 64 << 10, io.EOF, 64 << 10, 1 << 20, 64 << 10, 0, ""},
		{"not declared", 300 << 10, io.EOF, -1, 1 << 20, 300 << 10, 0, ""},
		{"declared zero, bytes arrive", 10, io.EOF, 0, 1 << 20, 10, 0, ""},
		{"empty", 0, io.EOF, 0, 1 << 20, 0, 0, ""},
		{"fewer bytes than declared, then EOF", 100 << 10, io.EOF, 300 << 10, 1 << 20, 100 << 10, 0, ""},
		{"more bytes than declared", 300 << 10, io.EOF, 100 << 10, 1 << 20, 300 << 10, 0, ""},
		{"short body, unexpected EOF", 100 << 10, io.ErrUnexpectedEOF, 300 << 10, 1 << 20, 0, http.StatusBadRequest, wire.CodeMalformed},
		{"over the limit", 300 << 10, io.EOF, 300 << 10, 200 << 10, 0, http.StatusRequestEntityTooLarge, wire.CodeTooLarge},
		{"declared over the limit, over it", 300 << 10, io.EOF, 1 << 40, 200 << 10, 0, http.StatusRequestEntityTooLarge, wire.CodeTooLarge},
		{"declared far above any buffer made at once", 100, io.EOF, 1 << 40, 1 << 41, 100, 0, ""},
		{"declared the largest int64", 100, io.EOF, 1<<63 - 1, 1<<63 - 1, 100, 0, ""},
		{"declared over the limit, under it", 100, io.EOF, 1 << 40, 200 << 10, 100, 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			body, err := bodyCall(&chunked{n: c.n, end: c.end}, c.declared).readBody(c.limit)
			if c.status == 0 {
				if err != nil || len(body) != c.want {
					t.Fatalf("readBody = %d bytes, %v, want %d bytes", len(body), err, c.want)
				}
				return
			}
			var ref *refusal
			if !errors.As(err, &ref) || ref.status != c.status || ref.body.Code != c.code {
				t.Fatalf("readBody = %v, want %d %s", err, c.status, c.code)
			}
		})
	}
}
