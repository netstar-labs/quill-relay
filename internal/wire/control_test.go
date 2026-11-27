package wire

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"reflect"
	"slices"
	"testing"
)

// FormatSum and ParseSum are the one encoding of StreamInfo.LastSum: exactly
// eight hex digits, nothing else accepted.
func TestSumEncoding(t *testing.T) {
	for _, sum := range []uint32{0, 1, 0xdeadbeef, 0x0000abcd, 0xffffffff} {
		s := FormatSum(sum)
		if len(s) != 8 {
			t.Errorf("FormatSum(%#x) = %q, want eight digits", sum, s)
		}
		if got, ok := ParseSum(s); !ok || got != sum {
			t.Errorf("ParseSum(%q) = %#x, %v; want %#x, true", s, got, ok, sum)
		}
	}
	if got := FormatSum(0xabcd); got != "0000abcd" {
		t.Errorf("FormatSum(0xabcd) = %q, want 0000abcd", got)
	}
	for _, s := range []string{"", "abcdef0", "abcdef012", "+0000001", "-0000001", "0x000001", "0000000g", "0000 001", "0000_001", "ｆ0000000"} {
		if got, ok := ParseSum(s); ok || got != 0 {
			t.Errorf("ParseSum(%q) = %#x, %v; want 0, false", s, got, ok)
		}
	}
}

// RecordSum is the check a shipper and the relay each compute, so a change to
// it passes every test that compares the two. These values pin it by literal,
// computed independently of this package: CRC-32C of the source time as eight
// big-endian bytes followed by the payload (docs/protocol.md).
func TestRecordSumKnownAnswers(t *testing.T) {
	for _, tc := range []struct {
		at      int64
		payload string
		want    string
	}{
		{1700000000, "hello", "71947b67"},
		{-1, "", "48674bc7"},
	} {
		if got := FormatSum(RecordSum(tc.at, []byte(tc.payload))); got != tc.want {
			t.Errorf("RecordSum(%d, %q) = %s, want %s", tc.at, tc.payload, got, tc.want)
		}
	}
}

// The JSON control bodies, as bytes: what docs/protocol.md shows for each.
func TestControlBodies(t *testing.T) {
	at := int64(1700000000)
	for want, v := range map[string]any{
		`{}`:                             LeaseRequest{},
		`{"protect":"on","rewind":true}`: LeaseRequest{Protect: ProtectOn, Rewind: true},
		`{"release":true}`:               LeaseRequest{Release: true},
		`{"token":"00ff","ttl_ms":30000,"offset":7,"lag":3,"protected":true}`: LeaseResponse{Token: "00ff", TTLMillis: 30000, Offset: 7, Lag: 3, Protected: true},
		`{"next":42}`:                   CommitRequest{Next: u64(42)},
		`{"next":0}`:                    CommitRequest{Next: u64(0)},
		`{"time":1700000000}`:           CommitRequest{Time: &at},
		`{"offset":42,"lag":8}`:         OffsetResponse{Offset: 42, Lag: 8},
		`{"offset":42}`:                 OffsetResponse{Offset: 42},
		`{"protect":false}`:             RegisterRequest{},
		`{"offset":1,"protected":true}`: ConsumerResponse{Offset: 1, Protected: true},
		`{"head":1001}`:                 HeadResponse{Head: 1001},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"holes":[{"from":6,"to":6}],"dedup_incomplete":true}`:                  StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, Holes: []Gap{{6, 6}}, DedupIncomplete: true},
		`{"head":0,"first":1,"records":0,"bytes":0,"segments":1}`:                                                                        StatResponse{First: 1, Segments: 1},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"flush_failing":true,"buffered_records":3,"last_flush_ok":1700000000}`: StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, FlushFailing: true, BufferedRecords: 3, LastFlushOK: at},
		`{"head":0,"first":1,"records":0,"bytes":0,"segments":1,"disk_full":true,"last_flush_ok":1700000000}`:                            StatResponse{First: 1, Segments: 1, DiskFull: true, LastFlushOK: at},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"stale_consumers":["billing","tail"],"dropped_segments":3}`:            StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, StaleConsumers: []string{"billing", "tail"}, DroppedSegments: 3},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"evicted":4,"expired":2}`:                                              StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, Evicted: 4, Expired: 2},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"checkpoint_failing":true,"checkpoint_age":95}`:                        StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, CheckpointFailing: true, CheckpointAge: 95},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"reopens":3}`:                                                          StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, Reopens: 3},
		`{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"holes_unknown":true}`:                                                 StatResponse{Head: 9, First: 4, Records: 5, Bytes: 512, Segments: 2, HolesUnknown: true},
		`{"topics":["audit","events"]}`: TopicsResponse{Topics: []string{"audit", "events"}},
		`{"streams":[{"id":"000102030405060708090a0b0c0d0e0f","hwm":301,"last_central":1001,"last_seen":1700000002,"gaps_total":1,"gaps":[{"from":42,"to":299}]}]}`: StreamsResponse{Streams: []StreamInfo{{
			ID: "000102030405060708090a0b0c0d0e0f", HWM: 301, LastCentral: 1001, LastSeen: 1700000002, GapsTotal: 1, Gaps: []Gap{{42, 299}}}}},
	} {
		if got := string(EncodeControl(v)); got != want {
			t.Errorf("%T encodes as\n%s\nwant\n%s", v, got, want)
		}
	}
	if got, err := DecodeControl[CommitRequest]([]byte(` {"time":1700000000} ` + "\n")); err != nil || got.Time == nil || *got.Time != at || got.Next != nil {
		t.Errorf("a commit by time: %+v, %v", got, err)
	}
	if got, err := DecodeControl[LeaseRequest]([]byte(`{"protect":"off","release":true}`)); err != nil || got != (LeaseRequest{Protect: ProtectOff, Release: true}) {
		t.Errorf("a lease request: %+v, %v", got, err)
	}
	for name, body := range map[string]string{
		"an unknown field": `{"next":1,"force":true}`, "two objects": `{"next":1}{"next":2}`, "trailing text": `{"next":1} x`,
		"an array": `[1]`, "empty": ``, "a negative offset": `{"next":-1}`, "a string for a number": `{"next":"1"}`, "an offset past 64 bits": `{"next":18446744073709551616}`,
	} {
		if _, err := DecodeControl[CommitRequest]([]byte(body)); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The JSON members and headers that docs/protocol.md names and that no other
// test spells out. A client and a relay one version apart share nothing but
// these names, so each is a literal here, written from the protocol and not
// taken from the declarations: a rename of one is a wire change and must fail
// this test, and be made on purpose with a new version of the path.
func TestControlBodiesNamedByTheProtocol(t *testing.T) {
	to := uint64(40)
	for want, v := range map[string]any{
		`{"to":40,"reason":"edge restored from backup"}`:         ResetRequest{To: &to, Reason: "edge restored from backup"},
		`{"hwm":40,"was":100}`:                                   ResetResponse{HWM: 40, Was: 100},
		`{"secret":"a0a1","expires":1700000300,"grace_s":86400}`: RotateResponse{Secret: "a0a1", Expires: 1700000300, GraceSeconds: 86400},
		`{"secret":"a0a1"}`:                                      EnrolRequest{Secret: "a0a1"},
		`{"principal":"edge-07"}`:                                EnrolResponse{Principal: "edge-07"},
		`{"consumers":[{"name":"billing","offset":5001,"lag":120,"protected":true,"leased":true},{"name":"tail","offset":1,"lag":0,"damaged":true}]}`: ConsumersResponse{Consumers: []ConsumerInfo{
			{Name: "billing", Offset: 5001, Lag: 120, Protected: true, Leased: true},
			{Name: "tail", Offset: 1, Damaged: true}}},
		`{"consumers":[{"name":"billing","offset":1,"lag":30,"protected":true,"leased":true,"behind_first":true,"stale":true},{"name":"tail","offset":1,"lag":30,"behind_first":true}]}`: ConsumersResponse{Consumers: []ConsumerInfo{
			{Name: "billing", Offset: 1, Lag: 30, Protected: true, Leased: true, BehindFirst: true, Stale: true},
			{Name: "tail", Offset: 1, Lag: 30, BehindFirst: true}}},
		`{"streams":[{"id":"000102030405060708090a0b0c0d0e0f","hwm":40,"last_central":1001,"last_seen":1700000002,"resets":2,"last_reset_at":1700000100,"last_sum":"0000abcd"}]}`: StreamsResponse{Streams: []StreamInfo{{
			ID: "000102030405060708090a0b0c0d0e0f", HWM: 40, LastCentral: 1001, LastSeen: 1700000002, Resets: 2, LastResetAt: 1700000100, LastSum: "0000abcd"}}},
	} {
		if got := string(EncodeControl(v)); got != want {
			t.Errorf("%T encodes as\n%s\nwant\n%s\na member name is a wire name: do not re-record this test to match, change the protocol and the path version", v, got, want)
		}
	}
	// A request is read by the same names: the strict decoder takes them and
	// refuses the unknown field a renamed member would leave behind.
	if got, err := DecodeControl[ResetRequest]([]byte(`{"to":40,"reason":"r"}`)); err != nil || got.To == nil || *got.To != 40 || got.Reason != "r" {
		t.Errorf("a reset request: %+v, %v", got, err)
	}
	if got, err := DecodeControl[EnrolRequest]([]byte(`{"secret":"a0a1"}`)); err != nil || got.Secret != "a0a1" {
		t.Errorf("an enrolment request: %+v, %v", got, err)
	}
}

// The two headers of the protocol, as the bytes a peer of another version
// sends and looks for.
func TestHeaderNames(t *testing.T) {
	if LeaseHeader != "Relay-Lease" {
		t.Errorf("LeaseHeader = %q, want Relay-Lease: a header name is a wire name, do not re-record this test to match", LeaseHeader)
	}
	if NextPinHeader != "Relay-Next-Pin" {
		t.Errorf("NextPinHeader = %q, want Relay-Next-Pin: a header name is a wire name, do not re-record this test to match", NextPinHeader)
	}
}

// T2 (G9): the control decoder never panics, returns only its typed error, and
// what it accepts survives a round trip. What it accepts is also strict, read
// again by code that shares nothing with the decoder: the bytes are exactly one
// JSON value with no name given twice (jsontext), that value is null or an
// object, and every member name is one the type declares, spelt exactly.
func FuzzDecodeControl(f *testing.F) {
	f.Add([]byte(`{"protect":"on","rewind":true}`))
	f.Add([]byte(`{"next":42}`))
	f.Add([]byte(`{"time":-1}`))
	f.Add([]byte(`{"protect":true}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"Protect":true}`))
	f.Add([]byte(`{"protect":true,"protect":false}`))
	f.Add([]byte(`{"protect":true,"force":1}`))
	f.Add([]byte(`{"next":1} {}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		check(t, b, LeaseRequest{}, "protect", "rewind", "release")
		check(t, b, RegisterRequest{}, "protect")
		c, err := DecodeControl[CommitRequest](b)
		if err != nil {
			typed(t, err)
			return
		}
		strictlyRead(t, b, "next", "time")
		again, err := DecodeControl[CommitRequest](EncodeControl(c))
		if err != nil || !reflect.DeepEqual(again, c) {
			t.Fatalf("accepted %q as %+v, re-decoded as %+v, %v", b, c, again, err)
		}
	})
}

func check[T comparable](t *testing.T, b []byte, _ T, names ...string) {
	v, err := DecodeControl[T](b)
	if err != nil {
		typed(t, err)
		return
	}
	strictlyRead(t, b, names...)
	if again, err := DecodeControl[T](EncodeControl(v)); err != nil || again != v {
		t.Fatalf("accepted %q as %+v, re-decoded as %+v, %v", b, v, again, err)
	}
}

// strictlyRead fails unless an accepted body b is one JSON value with no name
// given twice and nothing after it, which is null or an object whose member
// names are all among names.
func strictlyRead(t *testing.T, b []byte, names ...string) {
	t.Helper()
	d := jsontext.NewDecoder(bytes.NewReader(b))
	if _, err := d.ReadValue(); err != nil {
		t.Fatalf("accepted %q, which is not one JSON value with no name twice: %v", b, err)
	}
	if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
		t.Fatalf("accepted %q, which has data after its value", b)
	}
	var members map[string]json.RawMessage // exact names; a null is no members
	if err := json.Unmarshal(b, &members); err != nil {
		t.Fatalf("accepted %q, which is neither null nor an object: %v", b, err)
	}
	for name := range members {
		if !slices.Contains(names, name) {
			t.Fatalf("accepted %q with a member %q, which is not one of %q", b, name, names)
		}
	}
}

// u64 is the address of n, for a CommitRequest whose Next is present.
func u64(n uint64) *uint64 { return &n }
