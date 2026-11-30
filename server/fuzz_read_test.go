package server

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2 (G9), L2F-4: the bounds of a read, as a property of the text of its four
// numbers. from, limit, max_bytes and wait reach handleRecords as query text; the
// example tests (TestReadBounds and the reads of TestHTTP) hold a few values of
// each. This target sends any text for each of the four and holds the answer to the
// protocol, from a model written here and not from the handler:
//
//   - A value that is present (not empty) and is not an unsigned decimal number of
//     64 bits, or a from that is absent or 0, is 400 malformed; otherwise the read
//     is 200, the frames of the log from that sequence on.
//   - from is where it starts: the first frame is sequence from, and each is the next,
//     with the record the log holds; from past the head is an empty answer, not an
//     error; from at or before it gives at least one record, whatever max_bytes.
//   - The records are at most limit, an absent or 0 limit meaning the relay's, and
//     in any case at most the relay's ReadRecords: a bigger limit is cut, not refused.
//   - The frames are at most max_bytes, absent meaning the relay's ReadBytes and
//     in any case at most the relay's, with one exception: the first record is
//     taken whatever its size, so an answer of one record may be larger.
//   - A read that stops short of both bounds and of the head stops because the next
//     record would not fit: the room left is less than that record's frame, within
//     the estimate the handler makes of a frame's header (30 bytes), and no read
//     is shorter than it need be.
//   - wait is bounded: a wait of any text is cut to the relay's, which the target sets
//     to a few milliseconds, and the handler returns long before the context the
//     request carries (two seconds) ends. A wait of ten minutes, or one too long
//     for a time.Duration, that is not cut would end only with the context.
//
// The log is 24 records in two halves chosen so that each bound can bind alone: the
// first twelve are small, so that ReadRecords stops a read before ReadBytes can, and
// the last twelve are large, so that ReadBytes stops a read before ReadRecords can.
// (A first version of the lens that wrote this target had ReadBytes of 300, which
// always stopped the read first, and a mutant without the record cut survived: the
// audit record, section 4.4.) Nothing an input does changes the relay, so one
// serves every input.

const (
	readFuzzRecords = 5
	readFuzzBytes   = 1000
	readFuzzWait    = time.Nanosecond
	readFuzzCtx     = 2 * time.Second
	readFuzzSmall   = 12 // records of the first half
	readFuzzLarge   = 12
	frameSlack      = 3 * binary.MaxVarintLen64 // what the handler allows a frame beyond its payload
)

// readFuzzNum is the model of a query number: absent for an empty text, bad unless
// the text is decimal digits that fit 64 bits.
func readFuzzNum(v string) (n uint64, absent, bad bool) {
	if v == "" {
		return 0, true, false
	}
	for i := 0; i < len(v); i++ {
		d := uint64(v[i] - '0')
		if v[i] < '0' || v[i] > '9' || n > (1<<64-1-d)/10 {
			return 0, false, true
		}
		n = n*10 + d
	}
	return n, false, false
}

func FuzzReadQuery(f *testing.F) {
	// The seed with max_bytes 494 sits at the byte bound: the frame of the first large
	// record is 236 bytes and the payload of the next 228, and 236 + 228 + the handler's
	// allowance for a frame's header (30) is 494, so the second record just fits and a read
	// that stops one byte early (a ">=" for the ">" of scan) fails.
	for _, q := range [][4]string{
		{"1", "", "", ""}, {"1", "1000", "100000000", ""}, {"1", "0", "", ""}, {"1", "3", "", ""}, {"1", "", "1", ""}, {"1", "", "0", ""},
		{"13", "1000", "100000000", ""}, {"13", "", "", ""}, {"13", "", "500", ""}, {"13", "", "494", ""}, {"20", "2", "", ""}, {"24", "", "", ""},
		{"2", "4", "", ""}, {"12", "", "", ""}, {"0", "", "", ""}, {"", "", "", ""}, {"25", "", "", ""}, {"500", "", "", "5"},
		{"25", "", "", "1000000"}, {"25", "", "", "600000"}, {"25", "", "", "18446744073709551615"}, {"25", "", "", "9223372036854775808"},
		{"25", "", "", "18014398509481984"}, {"25", "", "", "1099511627776"}, {"25", "", "", "1099511627777"}, {"25", "", "", "3"},
		{"18446744073709551615", "", "", ""}, {"18446744073709551616", "", "", ""}, {"1", "18446744073709551615", "18446744073709551615", ""},
		{"x", "", "", ""}, {"-1", "", "", ""}, {"+1", "", "", ""}, {"1e3", "", "", ""}, {" 1", "", "", ""}, {"0x10", "", "", ""}, {"1_0", "", "", ""}, {"１", "", "", ""},
		{"1", "many", "", ""}, {"1", "-1", "", ""}, {"1", "", "1e3", ""}, {"1", "", "", "soon"}, {"1", "", "", "-1"},
	} {
		f.Add(q[0], q[1], q[2], q[3])
	}

	s := start(f, Config{
		Root:          filepath.Join(f.TempDir(), "relay"),
		Topics:        []Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: headerAuth{},
		Authorizer:    allowAll{},
		Limits:        Limits{ReadRecords: readFuzzRecords, ReadBytes: readFuzzBytes, Wait: readFuzzWait},
	})
	log := readFuzzLoad(f, s)
	h := s.Handler()

	f.Fuzz(func(t *testing.T, from, limit, maxBytes, wait string) {
		readFuzzCheck(t, h, log, from, limit, maxBytes, wait)
	})
}

// readFuzzCheck is one input of FuzzReadQuery.
func readFuzzCheck(t *testing.T, h http.Handler, log []readFuzzFrame, from, limit, maxBytes, wait string) {
	total := uint64(len(log))
	q := url.Values{"from": {from}, "limit": {limit}, "max_bytes": {maxBytes}, "wait": {wait}}
	ctx, cancel := context.WithTimeout(context.Background(), readFuzzCtx)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "https://relay.test/v1/topics/"+testTopic+"/records?"+q.Encode(), nil).WithContext(ctx)
	req.Header.Set("Test-Principal", "p")
	req.RemoteAddr = "192.0.2.1:4000"
	req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
	where := req.URL.RequestURI()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if ctx.Err() != nil {
		t.Fatalf("%s: the read was not answered within %v: a wait of %q is not cut to the relay's %v", where, readFuzzCtx, wait, readFuzzWait)
	}

	start, _, badFrom := readFuzzNum(from)
	lim, limAbsent, badLimit := readFuzzNum(limit)
	maxB, maxAbsent, badMax := readFuzzNum(maxBytes)
	_, _, badWait := readFuzzNum(wait)
	if badFrom || badLimit || badMax || badWait || start == 0 {
		if err := refusalOK(rec.Code, rec.Header().Get("Content-Type"), rec.Body.Bytes()); err != nil || rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: want 400 malformed, got %d: %v", where, rec.Code, err)
		}
		if e, _ := wire.DecodeError(rec.Body.Bytes()); e.Code != wire.CodeMalformed {
			t.Fatalf("%s: a 400 with code %q, want malformed", where, e.Code)
		}
		return
	}
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("%s: want 200, got %d %q: %s", where, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Bytes())
	}
	body := rec.Body.Bytes()
	fs, err := wire.DecodeFrames(body)
	if err != nil {
		t.Fatalf("%s: a 200 that is not frames: %v", where, err)
	}
	n := uint64(fs.Count)

	// The bounds: the client's, cut to the relay's.
	wantRecords := uint64(readFuzzRecords)
	if !limAbsent && lim != 0 {
		wantRecords = min(lim, wantRecords)
	}
	wantBytes := uint64(readFuzzBytes)
	if !maxAbsent {
		wantBytes = min(maxB, wantBytes)
	}
	var available uint64 // the records at and after from
	if start <= total {
		available = total - start + 1
	}
	most := min(wantRecords, available)

	if n > most {
		t.Fatalf("%s: %d records, at most min(limit %q, ReadRecords %d, the %d from %d) = %d", where, n, limit, readFuzzRecords, available, start, most)
	}
	if available > 0 && n == 0 {
		t.Fatalf("%s: no record, and %d are there from %d: the first is taken whatever max_bytes", where, available, start)
	}
	frameBytes := uint64(len(body) - len(wire.AppendFramesHeader(nil, fs.Count)))
	if n > 1 && frameBytes > wantBytes {
		t.Fatalf("%s: %d records of %d bytes, over min(max_bytes %q, ReadBytes %d) = %d, and only a first record may be", where, n, frameBytes, maxBytes, readFuzzBytes, wantBytes)
	}
	// From the log, in order, as stored.
	i := uint64(0)
	for fr := range fs.All() {
		want := log[start-1+i]
		if fr.Seq != start+i || fr.At != want.At || string(fr.Envelope) != string(want.Envelope) {
			t.Fatalf("%s: frame %d is sequence %d, want %d as the log holds it", where, i, fr.Seq, start+i)
		}
		i++
	}
	// No shorter than it need be: it stopped for the bytes, which the next record
	// would not have fitted (to the handler's allowance for a frame's header).
	if n < most {
		next := log[start-1+n]
		if frameBytes+uint64(len(next.Envelope))+frameSlack <= wantBytes {
			t.Fatalf("%s: stopped at %d records of %d bytes, the next of %d fits within %d: nothing bounds it here", where, n, frameBytes, len(next.Envelope), wantBytes)
		}
	}
}

// readFuzzFrame is a record as the log holds it, read back through the handler.
type readFuzzFrame struct {
	At       int64
	Envelope []byte
}

// readFuzzLoad appends the log of the target, 12 small records and then 12 large
// ones in one stream (central sequences 1 to 24), and returns each as the relay
// reads it back: the frames of a read with limits wide enough to give them all,
// which are then put back.
func readFuzzLoad(f testing.TB, s *Server) []readFuzzFrame {
	b := wire.AppendRequestHeader(nil, sid(1), 1, readFuzzSmall+readFuzzLarge)
	for i := range readFuzzSmall + readFuzzLarge {
		payload := []byte{'s', byte('a' + i)}
		if i >= readFuzzSmall {
			payload = append(make([]byte, 0, 200), 'L', byte('a'+i))
			for len(payload) < 200 {
				payload = append(payload, byte('0'+len(payload)%10))
			}
		}
		b = wire.AppendRequestRecord(b, 1700000000+int64(i), payload)
	}
	req, err := wire.DecodeAppendRequest(b)
	if err != nil {
		f.Fatal(err)
	}
	if _, err := s.append(context.Background(), "edge", noAddr, testTopic, &req); err != nil {
		f.Fatal(err)
	}
	lim := s.limits()
	records, bytes := lim.ReadRecords, lim.ReadBytes
	lim.ReadRecords, lim.ReadBytes = 1000, 1<<20
	defer func() { lim.ReadRecords, lim.ReadBytes = records, bytes }()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "https://relay.test/v1/topics/"+testTopic+"/records?from=1", nil)
	r.Header.Set("Test-Principal", "p")
	r.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
	s.Handler().ServeHTTP(rec, r)
	fs, err := wire.DecodeFrames(rec.Body.Bytes())
	if err != nil || fs.Count != readFuzzSmall+readFuzzLarge {
		f.Fatalf("the log read back: %d frames, %v", fs.Count, err)
	}
	var out []readFuzzFrame
	for fr := range fs.All() {
		out = append(out, readFuzzFrame{fr.At, append([]byte(nil), fr.Envelope...)})
	}
	return out
}
