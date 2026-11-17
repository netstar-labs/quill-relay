package server

import (
	"testing"

	"github.com/netstar-labs/quill"
)

// The relay's FlushBytes default (decision 75) must never make a pair quill
// refuses out of a MaxBufferBytes the topic did set: an embedder that bounds the
// buffer below the relay's default and leaves FlushBytes alone gets a topic that
// opens, with the flush at the bound.
func TestTheFlushBytesDefaultYieldsToAMaxBufferBytesTheTopicSet(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		log                   quill.Config
		wantFlush, wantBuffer int
	}{
		{"neither set", quill.Config{}, relayFlushBytes, relayFlushBytes},
		{"buffer below the default", quill.Config{MaxBufferBytes: 1 << 20}, 1 << 20, 1 << 20},
		{"buffer at the default", quill.Config{MaxBufferBytes: relayFlushBytes}, relayFlushBytes, relayFlushBytes},
		{"buffer above the default", quill.Config{MaxBufferBytes: 4 * relayFlushBytes}, relayFlushBytes, 4 * relayFlushBytes},
		{"flush set", quill.Config{FlushBytes: 64 << 10}, 64 << 10, 0},
		{"both set", quill.Config{FlushBytes: 64 << 10, MaxBufferBytes: 1 << 20}, 64 << 10, 1 << 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.log.Retention = -1
			cfg := testConfig(t)
			cfg.Topics = []Topic{{Name: testTopic, Log: tc.log}}
			if err := Check(cfg); err != nil {
				t.Fatalf("Check: %v", err)
			}
			s := start(t, cfg)
			got := s.topic(testTopic).cfg
			if got.FlushBytes != tc.wantFlush || got.MaxBufferBytes != tc.wantBuffer {
				t.Fatalf("FlushBytes %d, MaxBufferBytes %d; want %d and %d", got.FlushBytes, got.MaxBufferBytes, tc.wantFlush, tc.wantBuffer)
			}
		})
	}
}
