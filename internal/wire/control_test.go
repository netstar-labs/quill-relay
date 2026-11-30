package wire

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"math"
	"math/big"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"unicode/utf8"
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

// T2 (G9), L2F-5: the two request bodies FuzzDecodeControl does not reach. An
// EnrolRequest is the one body the relay reads before the caller has a principal;
// a ResetRequest names the one number (the new high-water mark) a body may not
// leave out. Each goes through the same DecodeControl, and what it accepts is held
// to the same strictness (strictlyRead) and, beyond it, to its values: read again
// by encoding/json and math/big, which share no code with the decoder, the member
// "secret" is the string the request holds (or empty when the member is absent or
// null), "to" is nil exactly when the member is absent or null and otherwise the
// integer the JSON number is, and "reason" is as "secret" is. What it accepts
// survives a round trip. And the other way: a body that is plainly one of these
// requests (one JSON object whose members are all the type's own, each a value
// of its kind written in the simple form) is accepted, so a decoder that refuses
// what the protocol gives fails here and not only one that takes too much.
func FuzzDecodeRequests(f *testing.F) {
	f.Add([]byte(`{"secret":"00ff"}`))
	f.Add([]byte(`{"secret":"` + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + `"}`))
	f.Add([]byte(`{"secret":null}`))
	f.Add([]byte(`{"Secret":"00"}`))
	f.Add([]byte(`{"secret":"00","secret":"01"}`))
	f.Add([]byte(`{"secret":"00","key":"ab"}`))
	f.Add([]byte(`{"secret":"\u00e9\ud800"}`))
	f.Add([]byte(`{"to":40,"reason":"edge restored from backup"}`))
	f.Add([]byte(`{"to":0,"reason":"r"}`))
	f.Add([]byte(`{"to":18446744073709551615,"reason":"r"}`))
	f.Add([]byte(`{"to":18446744073709551616,"reason":"r"}`))
	f.Add([]byte(`{"to":-1,"reason":"r"}`))
	f.Add([]byte(`{"to":1e2,"reason":"r"}`))
	f.Add([]byte(`{"to":1.5,"reason":"r"}`))
	f.Add([]byte(`{"to":"5","reason":"r"}`))
	f.Add([]byte(`{"to":null,"reason":"r"}`))
	f.Add([]byte(`{"reason":"r"}`))
	f.Add([]byte(`{"to":5,"reason":7}`))
	f.Add([]byte(`{"to":5,"to":6,"reason":"r"}`))
	f.Add([]byte(`{"to":5,"reason":"r"} {}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Add([]byte(``))
	f.Fuzz(func(t *testing.T, b []byte) {
		e, err := DecodeControl[EnrolRequest](b)
		if err != nil {
			typed(t, err)
			if plainRequest(b, map[string]func(json.RawMessage) bool{"secret": plainString}) {
				t.Fatalf("refused %q, which is an enrolment request: %v", b, err)
			}
		} else {
			strictlyRead(t, b, "secret")
			m := memberValues(b)
			if want := stringMember(t, b, m["secret"]); e.Secret != want {
				t.Fatalf("accepted %q with secret %q, the member reads %q", b, e.Secret, want)
			}
			if again, err := DecodeControl[EnrolRequest](EncodeControl(e)); err != nil || again != e {
				t.Fatalf("accepted %q as %+v, re-decoded as %+v, %v", b, e, again, err)
			}
		}
		r, err := DecodeControl[ResetRequest](b)
		if err != nil {
			typed(t, err)
			if plainRequest(b, map[string]func(json.RawMessage) bool{"to": plainCount, "reason": plainString}) {
				t.Fatalf("refused %q, which is a reset request: %v", b, err)
			}
			return
		}
		strictlyRead(t, b, "to", "reason")
		m := memberValues(b)
		if want := stringMember(t, b, m["reason"]); r.Reason != want {
			t.Fatalf("accepted %q with reason %q, the member reads %q", b, r.Reason, want)
		}
		switch raw := m["to"]; {
		case len(raw) == 0 || string(raw) == "null":
			if r.To != nil {
				t.Fatalf("accepted %q with to %d, but the member is absent or null", b, *r.To)
			}
		case r.To == nil:
			t.Fatalf("accepted %q with no to, but the member is %s", b, raw)
		default:
			// The number as an exact rational: an integer from 0 to 2^64-1 and this one.
			q, ok := new(big.Rat).SetString(string(raw))
			if !ok || !q.IsInt() || q.Sign() < 0 || q.Num().Cmp(new(big.Int).SetUint64(math.MaxUint64)) > 0 ||
				q.Num().Cmp(new(big.Int).SetUint64(*r.To)) != 0 {
				t.Fatalf("accepted %q with to %d, the member is %s", b, *r.To, raw)
			}
		}
		if again, err := DecodeControl[ResetRequest](EncodeControl(r)); err != nil || !reflect.DeepEqual(again, r) {
			t.Fatalf("accepted %q as %+v, re-decoded as %+v, %v", b, r, again, err)
		}
	})
}

// plainRequest reports whether b is, in the simple spellings, a request whose
// members are among kinds, each by name with the test of its value: one JSON value
// (jsontext, which refuses a name twice and text that is not UTF-8) with nothing
// after it, which is null or an object.
func plainRequest(b []byte, kinds map[string]func(json.RawMessage) bool) bool {
	d := jsontext.NewDecoder(bytes.NewReader(b))
	if _, err := d.ReadValue(); err != nil {
		return false
	}
	if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil {
		return false
	}
	for name, raw := range m {
		ok := kinds[name]
		if ok == nil || !(string(raw) == "null" || ok(raw)) {
			return false
		}
	}
	return true
}

// plainString is a JSON string with no escape in it.
func plainString(raw json.RawMessage) bool {
	return len(raw) >= 2 && raw[0] == '"' && !bytes.ContainsRune(raw, '\\') && utf8.Valid(raw)
}

// plainCount is an integer of 64 bits in decimal digits, with no sign, fraction or exponent.
func plainCount(raw json.RawMessage) bool {
	n, err := strconv.ParseUint(string(raw), 10, 64)
	return err == nil && strconv.FormatUint(n, 10) == string(raw)
}

// memberValues is the members of an accepted body (which strictlyRead has shown to
// be null or an object) by exact name, each as the JSON text of its value; absent
// for a null body.
func memberValues(b []byte) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	json.Unmarshal(b, &m)
	return m
}

// stringMember is the string a member holds: empty if it is absent or null, and a
// failure if it is anything but a string.
func stringMember(t *testing.T, b []byte, raw json.RawMessage) string {
	t.Helper()
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("accepted %q, whose member %s is not a string: %v", b, raw, err)
	}
	return s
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
