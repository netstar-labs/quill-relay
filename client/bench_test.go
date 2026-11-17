package client

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/server"
)

// The baselines of docs/audits/reference/benchmark-baselines.md. Everything is real: a
// relay served over TLS on loopback, authenticated by key, each principal its
// own client and connection, and quill's fsync under every acknowledgement.
//
//	GOWORK=off go test -run '^$' -bench . -benchtime 5s -count 5 ./client/

// benchRelay is a relay with n enrolled principals, edge-0 … edge-(n−1), each
// allowed everything on the test topic.
func benchRelay(b *testing.B, n int) []*Client {
	b.Helper()
	dir := b.TempDir()
	root := filepath.Join(dir, "root")
	relay := keystest.NewRelay(dir)
	rules := "{"
	for i := range n {
		if i > 0 {
			rules += ","
		}
		rules += fmt.Sprintf(`"edge-%d":{"append":["events"],"read":["events"],"consume":{"events":["*"]}}`, i)
	}
	keystest.WriteAccess(filepath.Join(dir, "access.json"), rules+"}")
	auth, err := server.OpenKeys(server.KeysConfig{Root: root, KeyFile: relay.KeyFile})
	if err != nil {
		b.Fatal(err)
	}
	authz, err := server.LoadRules(filepath.Join(dir, "access.json"))
	if err != nil {
		b.Fatal(err)
	}
	s, err := server.New(server.Config{
		Root: root, Topics: []server.Topic{{Name: testTopic, Log: quill.Config{Retention: -1}}},
		Authenticator: auth, Authorizer: authz,
		// The request bound is the thing measured at 100 streams: lifted, so that
		// what is seen is the relay and the disk, not a refusal.
		Limits: server.Limits{Concurrent: 256},
	})
	if err != nil {
		b.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	go s.Serve(ln)
	b.Cleanup(func() { s.Close(); auth.Close() })
	clients := make([]*Client, n)
	for i := range clients {
		path, id := relay.Client(dir, "https://"+ln.Addr().String())
		keystest.Bind(root, id, fmt.Sprintf("edge-%d", i))
		if clients[i], err = Dial(Options{Identity: path}); err != nil {
			b.Fatal(err)
		}
		b.Cleanup(func() { clients[i].Close() })
	}
	return clients
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(len(sorted)-1, int(float64(len(sorted))*p))]
}

// BenchmarkIngest: streams concurrent senders, one principal and one stream
// each, every one sending requests of batch records of 256 bytes and waiting
// for each acknowledgement, which means durable. It reports records per
// second in all and the time from request to acknowledgement.
func BenchmarkIngest(b *testing.B) {
	for _, streams := range []int{1, 10, 100} {
		for _, batch := range []int{1, 100} {
			b.Run(fmt.Sprintf("streams=%d/batch=%d", streams, batch), func(b *testing.B) {
				clients := benchRelay(b, streams)
				payload := make([]byte, 256)
				recs := make([]StreamRecord, batch)
				for i := range recs {
					recs[i].Payload = payload
				}
				var (
					wg        sync.WaitGroup
					next      atomic.Int64 // requests handed out
					mu        sync.Mutex
					latencies []time.Duration
				)
				requests := int64(b.N)
				b.ResetTimer()
				begun := time.Now()
				for i, c := range clients {
					wg.Add(1)
					go func() {
						defer wg.Done()
						st := c.Stream(testTopic, envelope.StreamID{byte(i), byte(i >> 8), 1})
						var mine []time.Duration
						for seq := uint64(1); next.Add(1) <= requests; seq += uint64(batch) {
							at := time.Now()
							if _, err := st.Append(context.Background(), seq, recs); err != nil {
								b.Error(err)
								return
							}
							mine = append(mine, time.Since(at))
						}
						mu.Lock()
						latencies = append(latencies, mine...)
						mu.Unlock()
					}()
				}
				wg.Wait()
				took := time.Since(begun)
				b.StopTimer()
				slices.Sort(latencies)
				b.ReportMetric(float64(len(latencies)*batch)/took.Seconds(), "records/s")
				b.ReportMetric(float64(percentile(latencies, 0.50).Microseconds())/1000, "ack-p50-ms")
				b.ReportMetric(float64(percentile(latencies, 0.99).Microseconds())/1000, "ack-p99-ms")
			})
		}
	}
}

// BenchmarkRead: one reader taking 1,000 records of 256 bytes per request
// from a topic that holds them.
func BenchmarkRead(b *testing.B) {
	c := benchRelay(b, 1)[0]
	recs := make([]StreamRecord, 1000)
	for i := range recs {
		recs[i].Payload = make([]byte, 256)
	}
	st := c.Stream(testTopic, envelope.StreamID{1})
	const stored = 50_000
	for seq := uint64(1); seq <= stored; seq += 1000 {
		if _, err := st.Append(context.Background(), seq, recs); err != nil {
			b.Fatal(err)
		}
	}
	rd := c.Reader(testTopic)
	b.ResetTimer()
	begun, n := time.Now(), 0
	for i := range b.N {
		got, err := rd.Read(uint64(i%(stored/1000))*1000+1, 1000)
		if err != nil || len(got) != 1000 {
			b.Fatalf("%d records, %v", len(got), err)
		}
		n += len(got)
	}
	b.ReportMetric(float64(n)/time.Since(begun).Seconds(), "records/s")
}

// BenchmarkFollow: the time from a record being acknowledged to its sender
// to a follower on another connection having it.
func BenchmarkFollow(b *testing.B) {
	clients := benchRelay(b, 2)
	st := clients[0].Stream(testTopic, envelope.StreamID{1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	arrived := make(chan time.Time, 1)
	go func() {
		for _, err := range clients[1].Reader(testTopic).Follow(ctx, 1) {
			if err != nil {
				return
			}
			arrived <- time.Now()
		}
	}()
	var lat []time.Duration
	b.ResetTimer()
	for i := range b.N {
		if _, err := st.Append(ctx, uint64(i+1), []StreamRecord{{Payload: make([]byte, 256)}}); err != nil {
			b.Fatal(err)
		}
		acked := time.Now()
		lat = append(lat, max((<-arrived).Sub(acked), 0))
	}
	b.StopTimer()
	slices.Sort(lat)
	b.ReportMetric(float64(percentile(lat, 0.50).Microseconds())/1000, "follow-p50-ms")
	b.ReportMetric(float64(percentile(lat, 0.99).Microseconds())/1000, "follow-p99-ms")
}
