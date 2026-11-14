# quill-relay — benchmark baselines

*Measured 2026-11-13 at commit `7262962` plus the benchmark file, on the build machine: Apple M2 Pro, macOS,
APFS on the internal SSD, go1.27.4. Each figure is the median of 5 runs of 3 seconds, with the lowest and
highest run beside it. To repeat:*

```sh
GOWORK=off go test -run '^$' -bench . -benchtime 3s -count 5 ./client/
```

*Everything in the path is real: a relay served over TLS 1.3 on loopback, every sender its own enrolled key,
client and connection, and quill's fsync under every acknowledgement. **On macOS that fsync is `F_FULLFSYNC`**,
which waits for the drive to say the data is on the medium: about 13 ms here. It is the unit every figure
below is made of, and a Linux host with a fast NVMe drive has a much smaller one. These are a baseline for
this machine, not a claim about another.*

## Ingest

Each sender is one principal with one stream. It sends a request, waits for the acknowledgement, which means
durable, and sends the next. Records are 256 bytes.

| Senders | Records per request | Records per second | Ack, median | Ack, 99th percentile |
|---|---|---|---|---|
| 1 | 1 | 75 (75–79) | 13 ms (13–13) | 16 ms (15–19) |
| 1 | 100 | 7,500 (6,900–8,900) | 14 ms (11–14) | 16 ms (13–18) |
| 10 | 1 | 350 (350–360) | 26 ms (26–26) | 52 ms (51–52) |
| 10 | 100 | 45,000 (41,000–45,000) | 21 ms (21–22) | 45 ms (39–46) |
| 100 | 1 | 2,900 (2,800–3,100) | 33 ms (31–34) | 73 ms (68–74) |
| 100 | 100 | 114,000 (105,000–129,000) | 86 ms (61–92) | 146 ms (128–217) |

**Against the scale target** (decision 19: up to about 100 principals, tens of thousands of records a second
in all, payloads under 1 KiB): met on this machine with ten senders at 100 records a request, and exceeded
with a hundred. It is not met by senders that send one record per request and wait: a hundred of those reach
about 2,900 records a second, because each waits two fsyncs. A producer that wants throughput batches, which
`client.Producer` does on its own (it sends what has gathered, by size or every 250 ms).

**How to read the latencies.** One sender alone waits one fsync. With several, a request usually arrives
while a flush is in progress, waits for it to end, and is carried by the next: two fsyncs, 26 ms. At 100
senders of 100 records the requests also contend for the topic's lock, which is where the rest of the 86 ms
goes. (The benchmark lifts the relay's request bound to 256; a full bound refuses with 503, it does not queue.)

## Decision 7's claim, and decision 75

Decision 7 said concurrent requests would share quill's group commit, and asked for it to be measured. The
first measurement, a single run of one second at the commit before `7262962`, said they did not:

| Senders | Records per request | Before: records per second | Before: ack, median | Now |
|---|---|---|---|---|
| 10 | 1 | 170 | 56 ms | 350, 26 ms |
| 10 | 100 | 9,200 | 113 ms | 45,000, 21 ms |
| 100 | 1 | 710 | 122 ms | 2,900, 33 ms |
| 100 | 100 | 8,900 | 567 ms | 114,000, 86 ms |

quill starts a flush when the first `Sync` asks, and holds its lock until the fsync has returned, so a request
that appended a moment later missed that flush; and a batch that filled quill's 64 KiB buffer did an fsync of
its own inside the relay's topic lock. Decision 75 has a request wait up to a millisecond for those queued
behind it, and moves quill's inline flush out of the way. One sender alone is unchanged (75 records a second,
13 ms, before and after), because nothing is queued behind it. The "before" column is one short run and is
there for its order of magnitude only.

## Reading

| | |
|---|---|
| Read, 1,000 records of 256 bytes per request, one reader | 1,040,000 records per second (1,030,000–1,050,000) |
| Follow: from a sender's acknowledgement to a follower on another connection having the record | median under 0.1 ms; 99th percentile 0.2 ms (0.2–0.3) |

A follower waiting on a long poll is woken by the same flush that acknowledges the sender, so on one machine
the two happen within microseconds of each other, and the follower is sometimes first. A reader never sees a
record that is not yet durable: quill serves reads up to its durable head. Across a network the figure is the
network's.

## What is not measured here

- **A Linux host.** The live tier runs Linux in containers on this Mac, over a shared file system, and is not
  a place to measure a disk. `v0.1.0` is tagged without one (decision 82); the first run on a relay's own
  host belongs here.
- **Slow links.** No traffic shaping is available on this machine ([untestable-without-x.md](untestable-without-x.md)).
- **Many topics.** Every figure is one topic. Topics do not share a lock or a flush, so they should add up
  until the disk does not; that is an inference, not a measurement.
