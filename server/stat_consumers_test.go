package server

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A consumer that quill's consumer_ttl has stopped protecting is still
// protected in the file, still behind by the documented head + 1 - offset and,
// while a client holds its lease, still leased. The consumers answer marks it
// (stale, behind_first) without changing lag or protected, and the stat answer
// names the stale consumers and counts the segments deleted past a consumer.

// answerMembers decodes an answer into its members, by name.
func answerMembers(t testing.TB, body []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return m
}

// consumerMembers is the consumers answer as each consumer's members, by name.
func consumerMembers(t testing.TB, s *Server, principal string) map[string]map[string]any {
	t.Helper()
	status, _, body := rawCall(t, serveHandler(t, s), "GET", base+"/consumers", principal, "", nil)
	if status != 200 {
		t.Fatalf("consumers: %d %s", status, body)
	}
	var out struct {
		Consumers []map[string]any `json:"consumers"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	by := map[string]map[string]any{}
	for _, c := range out.Consumers {
		by[c["name"].(string)] = c
	}
	return by
}

// settledConsumers is the consumers answer with the first retained record it was
// made at. Retention and consumer_ttl run on the wall clock, so segments can be
// deleted at any moment: the answer is taken again until the log's First is the
// same before and after it, and First never goes down, so then it was that value
// when the answer was made.
func settledConsumers(t testing.TB, s *Server, principal string) (map[string]map[string]any, uint64) {
	t.Helper()
	for range 1000 {
		before := s.Stat().Topics[testTopic].Log.First
		by := consumerMembers(t, s, principal)
		if s.Stat().Topics[testTopic].Log.First == before {
			return by, before
		}
	}
	t.Fatal("the first retained record kept moving")
	return nil, 0
}

// checkBehindFirst checks that each consumer carries behind_first exactly when
// its offset is below first, the first retained record the answer was made at.
func checkBehindFirst(t testing.TB, by map[string]map[string]any, first uint64) {
	t.Helper()
	for name, c := range by {
		offset, _ := c["offset"].(float64)
		if _, has := c["behind_first"]; has != (offset < float64(first)) {
			t.Errorf("consumer %s at offset %v, with the first retained record %d: behind_first present is %v: %v", name, offset, first, has, c)
		}
	}
}

func TestAConsumerReleasedByConsumerTTLIsMarkedStaleAndBehindFirst(t *testing.T) {
	cfg := testConfig(t)
	cfg.Topics = []Topic{{Name: testTopic, Log: quill.Config{Retention: time.Second, PruneInterval: time.Second, SegmentBytes: 4096, ConsumerTTL: 2 * time.Second}}}
	cfg.Authorizer = rules{
		"admin":  {appendTo: []string{testTopic}, read: []string{testTopic}, consumerPrefix: "b", protect: true},
		"reader": {read: []string{testTopic}, consumerPrefix: "r"},
	}
	s := start(t, cfg)
	ts := serveHandler(t, s)
	get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/billing", "admin", "", wire.RegisterRequest{Protect: true})
	get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/b-plain", "admin", "", wire.RegisterRequest{})

	// A request is stored as one quill batch, and a batch lands in one
	// segment: many small requests, so that there are many segments.
	for i := range 30 {
		mustAppend(t, s, "admin", sid(1), uint64(1+i*50), 50)
	}

	// Before the release nothing is marked. How long the appends took is not
	// known: under load they can outlast retention and consumer_ttl, so that
	// segments are already gone. Then what must hold is that behind_first goes
	// with the first retained record, and "nothing was deleted" is asserted when
	// that is what the answer was made at.
	before, first := settledConsumers(t, s, "admin")
	checkBehindFirst(t, before, first)
	for name, c := range before {
		for _, key := range []string{"behind_first", "stale"} {
			if _, ok := c[key]; ok && first == 1 {
				t.Errorf("consumer %s carries %s before anything was deleted: %v", name, key, c)
			}
		}
	}

	// The segments go once ConsumerTTL has found billing stale.
	waitFor(t, "consumer_ttl to release billing and retention to delete its segments", func() bool {
		return s.Stat().Topics[testTopic].Log.First > 1
	})
	st := s.Stat().Topics[testTopic].Log
	head := st.Head

	// A consumer registered now starts at the first retained record.
	get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/b-current", "admin", "", wire.RegisterRequest{})

	by, first := settledConsumers(t, s, "admin")
	billing, plain, current := by["billing"], by["b-plain"], by["b-current"]
	if billing == nil || plain == nil || current == nil {
		t.Fatalf("consumers: %v", by)
	}
	// The released consumer: the stored flag and the documented lag as they were, and the two marks.
	if billing["protected"] != true || billing["offset"] != float64(1) || billing["lag"] != float64(head) {
		t.Errorf("billing changed what protected, offset and lag say: %v (head %d)", billing, head)
	}
	if billing["behind_first"] != true || billing["stale"] != true {
		t.Errorf("billing was released by consumer_ttl and lost records, and its entry says neither: %v", billing)
	}
	// An unprotected consumer below first lost records as well, but quill's stale check is for protected ones.
	if plain["behind_first"] != true {
		t.Errorf("b-plain is below the first retained record and is not marked behind_first: %v", plain)
	}
	if _, ok := plain["stale"]; ok {
		t.Errorf("b-plain is not protected and is marked stale: %v", plain)
	}
	// One that was registered at the first retained record carries behind_first
	// only if retention has since deleted past it, which it can, with the
	// appends over a second old; it is not protected, so it is never stale.
	checkBehindFirst(t, by, first)
	if _, ok := current["stale"]; ok {
		t.Errorf("current is not protected and is marked stale: %v", current)
	}

	// The stat answer names the stale consumers and counts the deleted segments.
	status, _, body := rawCall(t, ts, "GET", base+"/stat", "admin", "", nil)
	if status != 200 {
		t.Fatalf("stat: %d %s", status, body)
	}
	members := answerMembers(t, body)
	if names, _ := members["stale_consumers"].([]any); len(names) != 1 || names[0] != "billing" {
		t.Errorf("stale_consumers is %v: %s", members["stale_consumers"], body)
	}
	if n, _ := members["dropped_segments"].(float64); n < 1 {
		t.Errorf("dropped_segments is %v with segments deleted past two consumers: %s", members["dropped_segments"], body)
	}
	if !slices.Equal(s.Stat().Topics[testTopic].Log.StaleConsumers, []string{"billing"}) {
		t.Errorf("Server.Stat stale consumers: %v", s.Stat().Topics[testTopic].Log.StaleConsumers)
	}

	// A principal that may not take a consumer is not told it is stale: the
	// stat answer follows the consumers answer's rule (decision 53). The count
	// of segments is not about any consumer.
	if len(consumerMembers(t, s, "reader")) != 0 {
		t.Error("the reader sees consumers it may not take")
	}
	_, _, body = rawCall(t, ts, "GET", base+"/stat", "reader", "", nil)
	members = answerMembers(t, body)
	if _, ok := members["stale_consumers"]; ok {
		t.Errorf("stat names a stale consumer to a principal that may not take it: %s", body)
	}
	if n, _ := members["dropped_segments"].(float64); n < 1 {
		t.Errorf("dropped_segments is missing for the reader: %s", body)
	}
}
