package server

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// T2: the access file. LoadRules never panics on any bytes and refuses with
// ErrConfig; a file it accepts is one JSON value with no name given twice and no
// name it does not know (read again here by jsontext and encoding/json, which
// share no code with the strict struct decode), and authorises exactly what its
// entries say: every access the file's own names suggest is answered by an oracle
// written from the file's generic form (the wildcard topic, the prefix consumer,
// "consume does not imply read", "protect" only with the flag) and a principal that
// is not in the file may do nothing. A reload that fails, for bad bytes or for a
// file others can write, leaves the rules in force as they were.

func jsonValueOnly(b []byte) bool {
	d := jsontext.NewDecoder(bytes.NewReader(b))
	if _, err := d.ReadValue(); err != nil {
		return false
	}
	_, err := d.ReadToken()
	return errors.Is(err, io.EOF)
}

// accessOracle answers a from doc, an access file decoded as generic JSON.
func accessOracle(doc map[string]any, a Access) bool {
	principals, _ := doc["principals"].(map[string]any)
	e, _ := principals[a.Principal].(map[string]any)
	strs := func(v any) (out []string) {
		l, _ := v.([]any)
		for _, x := range l {
			out = append(out, x.(string))
		}
		return out
	}
	grants := func(list []string) bool { return slices.Contains(list, a.Topic) || slices.Contains(list, "*") }
	switch a.Op {
	case OpAppend:
		return grants(strs(e["append"]))
	case OpRead:
		return grants(strs(e["read"]))
	case OpReset:
		return grants(strs(e["reset"]))
	case OpConsume:
		if !grants(strs(e["read"])) {
			return false
		}
		if protect, _ := e["protect"].(bool); a.Protect && !protect {
			return false
		}
		byTopic, _ := e["consume"].(map[string]any)
		for _, topic := range []string{a.Topic, "*"} {
			for _, p := range strs(byTopic[topic]) {
				if strings.HasSuffix(p, "*") && strings.HasPrefix(a.Consumer, strings.TrimSuffix(p, "*")) || p == a.Consumer {
					return true
				}
			}
		}
	}
	return false
}

// probes are the accesses a file's own names suggest, and some it does not name.
func probes(doc map[string]any) []Access {
	principals, _ := doc["principals"].(map[string]any)
	who := []string{"ghost-principal"}
	topics := []string{"zz-topic"}
	consumers := []string{"zz-consumer", "a", "job-1"}
	for name, v := range principals {
		who = append(who, name)
		e, _ := v.(map[string]any)
		for _, k := range []string{"append", "read", "reset"} {
			l, _ := e[k].([]any)
			for _, t := range l {
				topics = append(topics, t.(string))
			}
		}
		byTopic, _ := e["consume"].(map[string]any)
		for topic, v := range byTopic {
			topics = append(topics, topic)
			l, _ := v.([]any)
			for _, c := range l {
				p := c.(string)
				consumers = append(consumers, p, strings.TrimSuffix(p, "*"), strings.TrimSuffix(p, "*")+"zz")
			}
		}
	}
	// A file of thousands of names would make every execution a million questions: the
	// probes are the fixed ones and the first few names in sorted order.
	pick := func(fixed int, l []string) []string {
		rest := slices.Compact(slices.Sorted(slices.Values(l[fixed:])))
		return append(l[:fixed:fixed], rest[:min(len(rest), 6)]...)
	}
	who, topics, consumers = pick(1, who), pick(1, topics), pick(3, consumers)
	var out []Access
	for _, p := range who {
		for _, t := range topics {
			for _, op := range []Operation{OpAppend, OpRead, OpReset} {
				out = append(out, Access{Principal: p, Topic: t, Op: op})
			}
			for _, c := range consumers {
				out = append(out, Access{Principal: p, Topic: t, Op: OpConsume, Consumer: c}, Access{Principal: p, Topic: t, Op: OpConsume, Consumer: c, Protect: true})
			}
		}
	}
	return out
}

func FuzzLoadRules(f *testing.F) {
	f.Add([]byte(`{
  "version": 1,
  "principals": {
    "edge-07": {"append": ["events"], "reset": ["events"]},
    "billing": {"read": ["events"], "consume": {"events": ["billing", "job-*"]}, "protect": true}
  }
}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":["*"],"read":["*"],"consume":{"*":["*"]}},"b":{"read":["t"],"consume":{"t":["x*"]}}}}`))
	f.Add([]byte(`{"version":1,"principals":{}}`))
	f.Add([]byte(`{"version":1,"principals":null}`))
	f.Add([]byte(`{"version":1,"principals":{"a":null}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":null,"consume":null}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":["t"]},"a":{"read":["t"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":["t"],"append":["u"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"admin":true}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"Append":["t"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"A":{"append":["t"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"_a":{"append":["t"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":["T"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":[""]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"append":["t*"]}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"read":["t"],"consume":{"t":[""]}}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"read":["t"],"consume":{"t":["*x"]}}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"read":["t"],"consume":{"t":["a**"]}}}}`))
	f.Add([]byte(`{"version":1,"principals":{"a":{"read":["t"],"consume":{"t":["_a*"]}}}}`))
	f.Add([]byte(`{"version":2,"principals":{}}`))
	f.Add([]byte(`{"principals":{}}`))
	f.Add([]byte(`{"version":1,"principals":{}} {}`))
	f.Add([]byte(`[]`))
	f.Add([]byte{})

	dir := f.TempDir()
	path := filepath.Join(dir, "access.json")
	f.Fuzz(func(t *testing.T, b []byte) {
		os.Remove(path) // a fresh file each time, so that its mode is the one written here
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		r, err := LoadRules(path)
		if err != nil {
			if !errors.Is(err, ErrConfig) {
				t.Fatalf("an untyped error: %v", err)
			}
			return
		}
		if !jsonValueOnly(b) {
			t.Fatalf("accepted %q, which is not one JSON value with distinct names", b)
		}
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("accepted %q, which encoding/json cannot read: %v", b, err)
		}
		if v, _ := doc["version"].(float64); v != accessVersion {
			t.Fatalf("accepted %q at version %v", b, doc["version"])
		}
		for k := range doc {
			if k != "version" && k != "principals" {
				t.Fatalf("accepted %q with an unknown name %q", b, k)
			}
		}
		principals, _ := doc["principals"].(map[string]any)
		for name, v := range principals {
			if !codec.ValidName(name) {
				t.Fatalf("accepted %q with principal %q", b, name)
			}
			e, _ := v.(map[string]any)
			for k, v := range e {
				if !slices.Contains([]string{"append", "read", "consume", "protect", "reset"}, k) {
					t.Fatalf("accepted %q with an unknown name %q in an entry", b, k)
				}
				switch l, _ := v.([]any); k {
				case "append", "read", "reset":
					for _, topic := range l {
						if s, ok := topic.(string); !ok || s != "*" && !codec.ValidName(s) {
							t.Fatalf("accepted %q with the topic %v", b, topic)
						}
					}
				}
			}
		}
		ps := probes(doc)
		answers := make([]bool, len(ps))
		for i, a := range ps {
			answers[i] = r.Authorize(a)
			if want := accessOracle(doc, a); answers[i] != want {
				t.Fatalf("accepted %q: Authorize(%+v) = %v, the file says %v", b, a, answers[i], want)
			}
			if a.Principal == "ghost-principal" && answers[i] {
				t.Fatalf("a principal that is not in the file may %+v", a)
			}
		}
		// A reload that fails changes nothing: for garbage, and for a file that others can write.
		same := func(what string) {
			t.Helper()
			for i, a := range ps {
				if r.Authorize(a) != answers[i] {
					t.Fatalf("%s changed the answer to %+v", what, a)
				}
			}
		}
		if err := os.WriteFile(path, []byte(`{"version":1,"principals":`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := r.Reload(); !errors.Is(err, ErrConfig) {
			t.Fatalf("a truncated file: Reload = %v", err)
		}
		same("a failed reload")
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o666); err != nil {
			t.Fatal(err)
		}
		if err := r.Reload(); !errors.Is(err, ErrConfig) {
			t.Fatalf("a file that anyone can write: Reload = %v", err)
		}
		same("a reload of a world-writable file")
	})
}
