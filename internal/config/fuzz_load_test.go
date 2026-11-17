package config

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/server"
)

// T2: the daemon's configuration file. Load never panics on any bytes and refuses
// with ErrConfig; a file it accepts is one JSON value with no name given twice and
// no name it does not know, and every value in it is what the file says (read again
// with encoding/json, durations with time.ParseDuration, not by Load's decoder). What
// the file becomes is judged by server.Check, which never panics and answers with
// server.ErrConfig: a negative limit, count or duration is refused there, a topic
// whose name is not a name is refused there, and a negative size in a topic is
// refused by quill when its log is opened (what quill.Open does first, before it
// touches the disk).

// sameAsRaw reports where v, a value decoded from a configuration file, is not what
// raw, the same file decoded as generic JSON, says; "" if it is.
func sameAsRaw(path string, v reflect.Value, raw any) string {
	bad := func(format string, args ...any) string { return path + ": " + fmt.Sprintf(format, args...) }
	switch v.Type() {
	case reflect.TypeFor[Duration]():
		switch r := raw.(type) {
		case nil:
			return orBad(v.Int() == 0, bad("%v, the file has none", time.Duration(v.Int())))
		case string:
			d, err := time.ParseDuration(r)
			return orBad(err == nil && d == time.Duration(v.Int()), bad("%v, the file says %q", time.Duration(v.Int()), r))
		}
		return bad("a duration written as %T", raw)
	}
	switch v.Kind() {
	case reflect.String:
		if raw == nil {
			return orBad(v.String() == "", bad("%q, the file has none", v.String()))
		}
		r, ok := raw.(string)
		return orBad(ok && v.String() == r, bad("%q, the file says %v", v.String(), raw))
	case reflect.Int, reflect.Int64:
		switch r := raw.(type) {
		case nil:
			return orBad(v.Int() == 0, bad("%d, the file has none", v.Int()))
		case float64:
			// encoding/json reads a number as a float64: exact only below 2^53.
			return orBad(math.Abs(r) >= 1<<53 || float64(v.Int()) == r, bad("%d, the file says %v", v.Int(), r))
		}
		return bad("a number written as %T", raw)
	case reflect.Slice:
		l, ok := raw.([]any)
		if raw != nil && !ok || len(l) != v.Len() {
			return bad("%d elements, the file says %v", v.Len(), raw)
		}
		for i := range l {
			if s, _ := l[i].(string); s != v.Index(i).String() {
				return bad("element %d is %q, the file says %v", i, v.Index(i).String(), l[i])
			}
		}
		return ""
	case reflect.Map:
		m, ok := raw.(map[string]any)
		if raw != nil && !ok || len(m) != v.Len() {
			return bad("%d entries, the file says %v", v.Len(), raw)
		}
		for k, rv := range m {
			e := v.MapIndex(reflect.ValueOf(k))
			if !e.IsValid() {
				return bad("no entry %q, the file has one", k)
			}
			if msg := sameAsRaw(path+"."+k, e, rv); msg != "" {
				return msg
			}
		}
		return ""
	case reflect.Struct:
		m, ok := raw.(map[string]any)
		if raw != nil && !ok {
			return bad("an object written as %T", raw)
		}
		known := map[string]bool{}
		for i := range v.NumField() {
			name := v.Type().Field(i).Tag.Get("json")
			known[name] = true
			if msg := sameAsRaw(path+"."+name, v.Field(i), m[name]); msg != "" {
				return msg
			}
		}
		for k := range m {
			if !known[k] {
				return bad("the file has a name %q that the struct does not", k)
			}
		}
		return ""
	}
	return bad("a %v that this test does not know", v.Type())
}

func orBad(ok bool, msg string) string {
	if ok {
		return ""
	}
	return msg
}

func FuzzLoad(f *testing.F) {
	f.Add([]byte(full))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a"}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"events":{},"audit":{"retention":"-1s"}}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"Bad Name":{}}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"_x":{}}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"t":{"segment_bytes":-1}}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"t":{"max_records":-1,"consumer_ttl":"-5s"}}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","topics":{"t":null}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","limits":{"records":-1}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","limits":{"wait":"-1s"}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","limits":{"wait":"9999999999h"}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","limits":{"wait":30}}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","limits":null}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","streams_per_principal":-1}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","stream_ttl":"-1h"}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","log_level":"trace"}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","log_level":"WARN"}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a","extra":1}`))
	f.Add([]byte(`{"listen":":1","listen":":2","root":"/r","key":"/k","access":"/a"}`))
	f.Add([]byte(`{"Listen":":1","root":"/r","key":"/k","access":"/a"}`))
	f.Add([]byte(`{"listen":":1","root":"/r","key":"/k","access":"/a"} {}`))
	f.Add([]byte(`{"listen":"","root":"/r","key":"/k","access":"/a"}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`null`))
	f.Add([]byte{})

	dir := f.TempDir()
	path := filepath.Join(dir, "relay.json")
	quiet := slog.New(slog.DiscardHandler)
	f.Fuzz(func(t *testing.T, b []byte) {
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			if !errors.Is(err, ErrConfig) || cfg != nil {
				t.Fatalf("a refused file gave %v, error %v", cfg, err)
			}
			return
		}
		// One JSON value, distinct names, nothing after it.
		d := jsontext.NewDecoder(bytes.NewReader(b))
		if _, err := d.ReadValue(); err != nil {
			t.Fatalf("accepted %q, which is not JSON: %v", b, err)
		}
		if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
			t.Fatalf("accepted %q with something after the value", b)
		}
		var raw any
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatalf("accepted %q, which encoding/json cannot read: %v", b, err)
		}
		if msg := sameAsRaw("file", reflect.ValueOf(*cfg), raw); msg != "" {
			t.Fatalf("accepted %q: %s", b, msg)
		}
		for _, need := range []string{cfg.Listen, cfg.Root, cfg.Key, cfg.Access} {
			if need == "" {
				t.Fatalf("accepted %q without a required field", b)
			}
		}
		if _, port, err := net.SplitHostPort(cfg.Listen); err != nil || port == "" {
			t.Fatalf("accepted %q with a listen value that is not host:port", b)
		}
		if _, err := cfg.Level(); err != nil {
			t.Fatalf("accepted %q with a log level that is none: %v", b, err)
		}

		// What it becomes is judged by the server without opening anything.
		sc := cfg.Server(quiet, quiet)
		err = server.Check(sc)
		if err != nil && !errors.Is(err, server.ErrConfig) {
			t.Fatalf("Check of %q: an untyped error: %v", b, err)
		}
		negative := cfg.StreamsPerPrincipal < 0 || cfg.StreamIdle < 0 || cfg.StreamTTL < 0 || cfg.CheckpointInterval < 0
		l := reflect.ValueOf(cfg.Limits)
		for i := range l.NumField() {
			negative = negative || l.Field(i).Int() < 0
		}
		if negative && err == nil {
			t.Fatalf("accepted %q with a negative limit, count or duration, and server.Check took it", b)
		}
		for name := range cfg.Topics {
			if !codec.ValidName(name) && err == nil {
				t.Fatalf("server.Check took %q, with the topic %q", b, name)
			}
		}
		if lim := cfg.ServerLimits(); lim.Wait != time.Duration(cfg.Limits.Wait) || lim.BodyBytes != cfg.Limits.BodyBytes {
			t.Fatalf("accepted %q, but its limits are %+v", b, lim)
		}
		// A negative size in a topic is quill's to refuse, and it does so before it opens anything.
		// (A negative retention or segment age is allowed: it means never.)
		for _, tp := range sc.Topics {
			c := tp.Log
			if c.SegmentBytes < 0 || c.MaxBytes < 0 || c.MaxRecords < 0 || c.MinFreeBytes < 0 || c.MaxPayloadBytes < 0 || c.MaxBatchBytes < 0 || c.ConsumerTTL < 0 {
				c.Dir = filepath.Join(t.TempDir(), tp.Name)
				if lg, err := quill.Open(c); !errors.Is(err, quill.ErrConfig) {
					if lg != nil {
						lg.Close()
					}
					t.Fatalf("accepted %q; quill.Open of the topic %s with a negative size gave %v", b, tp.Name, err)
				}
			}
		}
	})
}
