# quill-relay — benchmark baselines

*The Linux figures are in the section after these; they are not comparable with the macOS ones below.*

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
its own inside the relay's topic lock. Decision 75 has a request wait for those queued behind it, up to ten
sleeps of a tenth of a millisecond (a millisecond nominal; about 1.3 ms in a bare loop on the build machine, and
about 11 ms on the Linux hosts), and moves quill's inline flush out of the way. One sender alone is unchanged
(75 records a second, 13 ms, before and after), because nothing is queued behind it. The "before" column is one
short run and is there for its order of magnitude only.

## Reading

| | |
|---|---|
| Read, 1,000 records of 256 bytes per request, one reader | 1,040,000 records per second (1,030,000–1,050,000) |
| Follow: from a sender's acknowledgement to a follower on another connection having the record | median under 0.1 ms; 99th percentile 0.2 ms (0.2–0.3) |

A follower waiting on a long poll is woken by the same flush that acknowledges the sender, so on one machine
the two happen within microseconds of each other, and the follower is sometimes first. A reader never sees a
record that is not yet durable: quill serves reads up to its durable head. Across a network the figure is the
network's.

## Linux: two 2-vCPU Linode hosts

*Measured 2026-11-15 on the tag `v0.1.0` (`9a4b4e8`): two Linodes in one data centre, each 2 vCPU (AMD EPYC), 3.9 GB, Ubuntu 24.04, kernel 6.8, ext4 on a virtual disk, go1.27.4, the host class the owner runs in production. One is the relay host; the other is the driver, on the same private VLAN and, for the public-path runs, over its public address. The relay was `quill-relayd` on port 443 (`setcap cap_net_bind_service`), each sender its own enrolled key (by `quill-relay enrol bind`; one by token, to check that path), one topic with retention off. Records are 256 bytes. The loopback benchmarks are the same command as above, medians of 5 runs of 3 seconds, with the lowest and highest beside them; every network run is one run.*

**The disk.** A probe of 3,000 `fsync`s of a small file on the relay host (3 runs; the program and the write pattern of that probe were not kept, and the pattern changes the figure, so [`fsyncprobe.go.txt`](linux-run/fsyncprobe.go.txt) is a reconstruction: an append of 256 bytes to a fresh file, then `Sync`, only the `Sync` timed, which is inferred to be the pattern recorded because the figure is of the order an append gives and an overwrite in place is faster): median 0.46 to 0.50 ms, 99th percentile 1.7 to 2.4 ms, maximum 12 to 16 ms. That is the unit the figures below are made of, against about 13 ms for `F_FULLFSYNC` on the build machine. It is a virtual disk: `fsync` returning is not proof that the data reached a medium behind the hypervisor, and nothing here tests a power loss.

**Tests.** `go test -race -count=1 ./...` on the tag: every package ok, exit 0 (the live tier needs containers and is not run on Linux, so `live` passes in about one second by skipping).

### Loopback benchmarks (client package, relay and clients on one host)

| Streams | Records per request | Records per second | Ack, median (ms) | Ack, 99th percentile (ms) | Before the audit (`f235ae5`), records per second |
|---|---|---|---|---|---|
| 1 | 1 | 532 (302–562) | 1.6 (1.6–1.8) | 4.8 (4.2–38.1) | 572 (319–627) |
| 1 | 100 | 37,900 (36,200–39,600) | 2.4 (2.3–2.5) | 7.3 (6.5–8.2) | 39,300 (36,500–41,100) |
| 10 | 1 | 1,990 (1,850–2,510) | 4.6 (3.6–5.1) | 12.3 (10.6–12.4) | 2,340 (2,180–2,430) |
| 10 | 100 | 79,200 (76,900–85,200) | 12.0 (11.3–12.6) | 24.9 (24.6–28.8) | 84,800 (82,900–102,500) |
| 100 | 1 | 4,380 (3,220–4,580) | 20.5 (19.8–21.4) | 52.3 (48.6–123.9) | 4,200 (2,110–4,950) |
| 100 | 100 | 171,000 (81,700–184,000) | 53.9 (50.8–76.1) | 200 (149–703) | 163,000 (119,000–178,000) |

Read, 1,000 records per request, one reader: 271,000 records per second (239,000–281,000); before the audit, 302,000 (273,000–325,000). Follow: median 0.01 ms, 99th percentile 0.6 ms (0.4–0.7).

The audit's fixes do not move ingest by more than the spread between runs. Read is about 10% lower in the median with the ranges nearly touching; that is the one figure to watch, and I have not looked for a cause (the read path changed in F34, F40 and F48). The Linux figures are below the build machine's for reading (a 2-vCPU host runs the relay, the TLS and the client on the same two cores) and, at one sender, above it for latency, because the fsync is 0.5 ms and not 13.

### Across the network (driver on one host, relay on the other)

The load is `qrdrive` ([source](linux-run/qrdrive.go.txt)): each sender is a principal with one stream, sends a request of records and waits for the acknowledgement, which means durable. A retry after a refusal or a lost connection is part of the request's latency. After each run a reader reads the whole topic and checks that every acknowledged record is there, **exactly once, in order, byte for byte** (stream sequences 1, 2, 3 …, payloads recomputed).

The fleet is decision 19's: 100 principals, about 30,000 records a second in all (100 senders, 30 records every 100 ms, spread over the interval). Under faults the load is the same.

| Run | Path | Relay limit | Load | Records/s | Ack p50 | p99 | p99.9 | max (ms) | Requests over 2 s | Retries | Loss check |
|---|---|---|---|---|---|---|---|---|---|---|---|
| S1 | VLAN | default (64 requests at once) | steady, spread | 29,900 | 5.5 | **185** | 1,216 | 4,284 | 45 of 59,900 | 213 | **PASS** (1,797,000 of 1,797,000) |
| S1b | VLAN | default | steady, all senders at the same instant (a burst every 100 ms) | 29,400 | 18.5 | **1,037** | 3,027 | 5,516 | 371 of 59,631 | 1,895 | **PASS** (1,788,930) |
| S1c | VLAN | `concurrent: 256` | steady, all senders at the same instant | 29,900 | 25.3 | **48.6** | 96 | 159 | 0 | 0 | **PASS** |
| S5 | public address | default | steady, spread | 29,600 | 5.7 | **40.7** | 1,016 | 1,114 | 0 | 126 | **PASS** |
| S10 | public + 40±10 ms delay, 1% loss from the driver | `concurrent: 256` | steady, spread | 29,700 | 59.7 | **339** | 1,346 | 1,531 | 0 | 0 | **PASS** |
| S4 | VLAN | default | 10 senders, 1 record, closed loop | 2,250 | 3.7 | **21.0** | 55 | 103 | 0 | 0 | **PASS** |
| S2 | VLAN | default | 100 senders × 100 records, closed loop (saturation) | 118,000 | 39.0 | **1,060** | 4,112 | 14,714 | 234 of 40,919 | 1,049 | **PASS** (4,091,900) |
| S3 | VLAN | `concurrent: 256` | the same | 159,000 | 55.9 | **204** | 314 | 371 | 0 | 0 | **PASS** (4,793,900) |

**Against the owner's thresholds** (p99 acknowledgement at most 2 s, zero loss): every run above is a **PASS** on both. The p99 is the figure that counts under a steady load; the tail is not: with the default of 64 requests in flight, 45 of 59,900 requests (0.08%) took over 2 s in S1 and 0.6% in S2, and the slowest took 4.3 s and 14.7 s.

**What the tail is** (the refusals are verified in the relay's log; the cause is inferred). The relay refused those requests with 503 `busy` because more than 64 were in flight at once, which a 100-sender fleet reaches when one `fsync` stalls for a moment. The relay answers `busy` with `Retry-After: 1` (`retryBusy`, `server/http.go`), the same for every refused request, and the client waits at least that long, so the client's own jittered backoff does not spread them: the refused senders retry together a second later and meet the limit again. In S1 the eight slowest requests took 3.3 to 4.3 s with 3 or 4 retries each (a second per round, from the code and the numbers), and five of them finished within 2.4 ms of one another (verified in the result file); that the same herd was refused each round is inferred. With `limits.concurrent: 256` there were no refusals in S1c, S3 or S10. **At about 100 principals the default of 64 is too low**; the user guide now says so. Memory is not the reason to keep it low on this host class: 256 requests of 4 MiB is 1 GiB worst case on a 3.9 GB host, and the relay's peak resident size, read in every run but S9 and S11, was under 50 MB.

### Is the tail the herd, or the number of refusals? Same-day A/B (2026-11-15)

Run after the table above (and the reason decision 86 raised the default from 64 to 256; the runs of this document that say "default" used 64), on the same two hosts, with the same fleet, `v0.1.0`'s relay as the baseline ("fixed 1 s"), and a relay with one change: a request refused at the limit of requests in flight is told `Retry-After` 1 or 2 s at random ("jittered", branch `busy-retry-jitter`, `c4b5291`, not merged: decision 87; the branch has since been deleted and the commit is kept as `docs/audits/reference/rejected-busy-retry-jitter.patch`). Each row is one run; all passed the loss check (every acknowledged record present once, in order, byte for byte). Runs alternated base, jittered, base, jittered on a fresh root. The synchronized rows are the evidence; the staggered row is one run each and the fixed-1 s relay's own S1 differs a lot between days (p99 185 ms in the table above, 47 ms here), so it shows only that the jittered relay was not better.

| Scenario | Relay | Limit | Records/s | p99 (ms) | p99.9 | max | Over 2 s | Retries |
|---|---|---|---|---|---|---|---|---|
| synchronized, 100 × 30 every 100 ms, 60 s | fixed 1 s | 64 | 29,381 | **1,033** | 3,026 | 5,720 | 389 (0.65%) | 1,851 |
| synchronized | fixed 1 s | 64 | 29,445 | **1,028** | 3,026 | 5,702 | 318 (0.53%) | 1,852 |
| synchronized | jittered 1 or 2 s | 64 | 28,976 | **2,010** | 4,019 | 9,019 | 612 (1.03%) | 1,270 |
| synchronized | jittered 1 or 2 s | 64 | 28,879 | **2,011** | 4,026 | 6,058 | 611 (1.03%) | 1,295 |
| synchronized | fixed 1 s | **256** | 29,935 | **221** | 495 | 864 | 0 | 0 |
| synchronized | fixed 1 s | **256** | 29,931 | **196** | 422 | 531 | 0 | 0 |
| saturation, 100 × 100 closed loop, 30 s | fixed 1 s | 64 | 147,115 | 1,042 | 3,076 | 14,393 | 180 (0.35%) | 1,064 |
| saturation | fixed 1 s | 64 | 172,121 | 1,045 | 3,071 | 5,756 | 214 (0.40%) | 1,046 |
| saturation | jittered 1 or 2 s | 64 | 122,672 | 736 | 4,163 | 28,923 | 297 (0.59%) | 717 |
| saturation | jittered 1 or 2 s | 64 | 168,366 | 450 | 4,048 | 11,888 | 312 (0.58%) | 722 |
| saturation | fixed 1 s | **256** | 192,174 | **160** | 480 | 540 | 0 | 0 |
| staggered, 100 × 30 every 100 ms, 60 s | fixed 1 s | 64 | 29,197 | 47 | 220 | 2,059 | 8 | 44 |
| staggered | jittered 1 or 2 s | 64 | 29,902 | 218 | 2,116 | 5,161 | 112 | 234 |

What this shows (verified from the result files unless marked):

- **Jittering the `Retry-After` made the tail worse, and with every sender sending at once it took p99 over the owner's 2 s threshold** (2,010 and 2,011 ms in both runs, 1.03% of requests over 2 s; the fixed relay had 0.53% and 0.65%). The run count is two per cell; the two runs of each relay agree closely, and the difference between the relays is far larger than the difference within either.
- **The herd did break up** (retries fell by about a third) **but the number of refusals did not fall**, and each refusal cost 1.5 s on average instead of 1 s. That reading of the mechanism is inferred from the counts; the refusal counts themselves were not read per run.
- **At saturation the median-to-p99 figures improved** (p99 450 to 736 ms against about 1,040) **but the worst request did not** (28.9 s in one run, against 14.4 s and 5.8 s). With two runs and a throughput that varied by 17% between the two fixed-1 s runs (and by 45% against the 118,000 of the day before), that is not a result in either direction.
- **`concurrent: 256` removed every refusal and retry in all three runs** (p99 160 to 221 ms, longest request 864 ms). The memory cost is unmeasured here beyond the relay's peak resident size, 48 MB at saturation; the 1 GiB figure is the worst case at 256 requests of the 4 MiB body bound.
- **The earlier reading in "What the tail is" needs one correction**: the tail is not caused by the herd's synchrony as such, since breaking it up did not shorten it; it follows the number of refusals and what each costs.

**The bounded wait (decision 88), limit 64, same hosts and fleet, later the same day** (a relay that waits up to 250 ms for a place; the "fixed 1 s" rows above are the same limit without it):

| Scenario | Records/s | p99 (ms) | p99.9 | max | Over 2 s | Retries |
|---|---|---|---|---|---|---|
| synchronized, 100 × 30 every 100 ms, 60 s | 29,933 | **186** | 407 | 1,573 | 0 | 14 |
| synchronized | 29,938 | **262** | 859 | 1,799 | 0 | 36 |
| saturation, 100 × 100 closed loop, 30 s | 178,907 | 271 | 653 | 2,841 | 3 | 39 |
| saturation | 198,811 | 109 | 159 | 239 | 0 | 0 |
| staggered, 100 × 30 every 100 ms, 60 s | 29,901 | 208 | 403 | 1,474 | 0 | 18 |

All five passed the loss check. At the same limit the synchronized p99 was about 1,030 ms and 0.5 to 0.65% of requests were over 2 s without the wait, so the wait does what 256 did (p99 196 to 221 ms, no refusals) without raising the memory bound. Two runs per synchronized and saturation cell, one staggered; the jitter and 256 rows above are from the same day.

### Faults

Under a fault only the loss threshold applies: the client backs off by design (decision 50), so a request in flight through an outage waits for it. Each fault is injected 20 s into a 60 s run (15 s into 40 s for the reboot), with `concurrent: 256`. Every run: **zero loss, PASS**.

| Run | Fault | Outage (relay unreachable) | Longest time with no acknowledgement from anyone | Requests over 2 s |
|---|---|---|---|---|
| S6 | `kill -9` of the relay, restarted 8 s later | about 8 s | 10.1 s | 100 (one per sender, the one in flight) |
| S7 | `SIGTERM` of the relay (a clean stop), restarted 6 s later | about 6 s | 5.0 s | 100 |
| S8 | the driver's packets to port 443 dropped for 12 s | 12 s | 13.4 s | 100 |
| S9 | a clean reboot of the relay host | 74 s | 70.8 s | 100 |

After each, the relay recovered from its own files with no operator step (the reboot run: the relay was started by hand after the host was up, because no service unit was installed), and the check read every acknowledged record back, once and in order: 1,797,000 records in S6 to S8 and 519,870 in S9. The longest silence is the outage plus the client's backoff (S6: 10.1 s for an outage of about 8 s; S8: 13.4 s for 12 s). The outage figures are my timings of the commands, not measured at the relay, and in S9 the relay was unreachable from part-way through the shutdown, so the silence cannot be subtracted from them.

**The shipper path.** Three edge logs on the driver host, each written at about 1,000 records a second by `edgewriter`, delivered by `quill-ship`, with `kill -9` of each shipper and writer in turn and of the relay in the middle (S11). Every killed program was restarted by a supervisor loop; after the writers were stopped, each edge log's durable head was compared with the relay's records of that edge: 71,510, 71,558 and 71,706 records, each present once, in order, with the edge's payloads. **PASS.**

### The tree after the second and third audit passes, on Linux (2026-11-16)

Run on the same two hosts after both were rebooted, with keys, bindings and configs rebuilt, the relay built from the tree that became `v0.1.2` plus two test-only commits (so the same relay code), at the default limits (`concurrent` 256, `slot_wait` 250 ms) unless marked. Each rate scenario ran three times; every run passed the loss check (every acknowledged record present once, in order, byte for byte): **17 runs, 37,506,940 records**, none lost, none stored twice.

| Scenario | Records/s (three runs) | p99 ack (ms) | Longest request (ms) | Requests over 2 s |
|---|---|---|---|---|
| S1, 100 senders x 30 records every 100 ms, spread, 60 s | 29,903 / 29,902 / 29,903 | 258 / 236 / 249 | 619 / 808 / 542 | 0 / 0 / 0 |
| S1sync, every sender at the same instant | 29,939 / 29,941 / 29,941 | 241 / 170 / 64 | 600 / 376 / 877 | 0 / 0 / 0 |
| S1sync, `concurrent: 64` (the bounded wait alone), one run | 29,943 | 54 | 240 | 0 |
| S2, 100 x 100 records closed loop (saturation), 30 s | 114,789 / 162,873 / 174,549 | 377 / 244 / 330 | 607 / 437 / 798 | 0 / 0 / 0 |
| S5, the public address | 29,905 / 29,903 / 29,903 | 215 / 129 / 91 | 683 / 427 / 210 | 0 / 0 / 0 |

Every p99 is far under the 2 s threshold and there was no retry in any of them. Two things not to over-read: S1's p99 here (236 to 258 ms) is higher than its two earlier runs on the `v0.1.0` relay (185 ms and, on another day, 47 ms), which I did not at first explain. Three more S1 runs later the same day, on a freshly rebuilt setup, gave 205, 224 and 218 ms (all passed the loss check), so the figure is reproducible on this tree at about 200 to 260 ms. The Mac that started and stopped the runs was loaded (the owner heard its fans) but was not on the measurement path: the relay and the driver both ran on the two hosts. The two lower earlier figures came from the `v0.1.0` relay at the old limit of 64; whether the 256 limit and the bounded wait account for the difference was not tested; and saturation throughput varied by 52% between runs (115,000 to 175,000 records/s), as it did before.

| Fault (20 s into a 60 s run, one run each) | Longest time with no acknowledgement | Requests over 2 s | Loss |
|---|---|---|---|
| `kill -9` of the relay, restarted 5 s later | 10.2 s | 100 (one per sender) | none |
| `SIGTERM` (a clean stop), restarted 3 s later | 4.9 s | 100 | none |
| 12 s partition (the driver's packets dropped) | 12.9 s | 100 | none |
| `sudo reboot` of the relay host, 15 s into a 40 s load | 103.2 s (the host was down about 100 s) | 100 | none |

A clean reboot is still not a power loss, and a power loss cannot be tested from here (the virtual disk's flush behaviour is the provider's). The owner chose to stay with `sudo reboot` for this.

**The read figure that looked 10% low is noise.** `f235ae5` against this tree, the client benchmarks (`-benchtime 3s -benchmem`), ten alternating rounds on the relay host (20 runs, an old and a new test binary each round, so drift cancels):

| Benchmark | `f235ae5` median ns/op | this tree | ratio |
|---|---|---|---|
| Read | 3.69e6 | 3.56e6 | 0.963 |
| Follow | 1.82e6 | 1.81e6 | 0.997 |
| Ingest, 1 stream, batch 1 | 1.72e6 | 1.64e6 | 0.955 |
| Ingest, 1 stream, batch 100 | 2.27e6 | 2.32e6 | 1.024 |
| Ingest, 10 streams, batch 1 | 4.64e5 | 4.39e5 | 0.947 |
| Ingest, 10 streams, batch 100 | 1.10e6 | 1.04e6 | 0.940 |
| Ingest, 100 streams, batch 1 | 2.06e5 | 2.04e5 | 0.988 |
| Ingest, 100 streams, batch 100 | 6.10e5 | 5.98e5 | 0.981 |

Every ratio is within 6% of 1 and the spread inside each cell is far wider (Read ran 3.3e6 to 6.9e6 in the old binary and 3.2e6 to 6.4e6 in the new, on a 2-vCPU virtual machine): no regression can be seen, and the earlier "Read about 10% lower" came from runs on different days.

### A power-off under load, the WAN, and the S1 latency question (2026-11-16)

**A clean power-off of the relay host under load (verified).** 100 senders at 30,000 records a second for 45 minutes against the final relay; the owner stopped the relay host from the provider's console 4 minutes in and booted it about a minute later. The host's own journal shows what kind of stop that was: `Reached target poweroff.target`, `Syncing filesystems and block devices`, `Sending SIGTERM to remaining processes`, `Journal stopped`, and a remount with no journal recovery on the next boot. **It was a graceful shutdown, so this is a clean-stop test, not a power-loss test** (the console's power-off is an ACPI shutdown). After the relay was started again (it was listening about a minute after the start, rebuilding the stream table of a 2.5 GB topic) the load carried on. Result: **80,997,000 acknowledged records, every one present once, in order, byte for byte; p99 190 ms; the longest silence 150 s** (100 requests over 2 s, one per sender, as in the other outages). A 12-minute run on the same setup before it, with no stop, held 21,597,000 records, none lost, p99 215 ms. An abrupt stop of the kernel under load was run afterwards; see the next paragraph.

**An abrupt stop of the relay host under load (verified, run at `v0.1.4`).** 100 senders, 30 records every 100 ms, from 21:25:05 UTC; the owner ran `echo b | sudo tee /proc/sysrq-trigger` on the relay host (the kernel's immediate reboot: no sync, no unmount, no SIGTERM). The command was entered several times (the first attempts seemed to do nothing at the owner's shell), and the host's journal shows **three stops with no shutdown marker** (none of `Reached target ... Power-Off/Reboot`, `Sending SIGTERM`, `Journal stopped`, `systemd-shutdown`, which the clean power-off above had): the boot that ran the load, whose last journal line is 21:39:18; a boot at 21:41:19 that has one journal line; and the boot of 21:42:57, whose last line is 21:44:30. The third stop came about 30 s after the relay had been started again and was listening, so the relay was also cut while the load was reconnecting. Two `.tmp-*` files of 56 bytes (the size of `quill.tail`) were left in the topic directory, with modification times 21:40:09 and 21:44:38. They are quill's own temp files: its atomic write creates `.tmp-<random>`, fsyncs, then renames, so a stop between the create and the rename leaves the temp file and the real file as it was (verified by reading `internal/atomicfile/atomicfile.go` in quill v0.2.1). Quill removes such files older than an hour when the writer opens the log (`log.go`, `removeStaleTemps`, decision 67), and scans ignore them, so they are expected and harmless; they were younger than an hour at each restart, so they stayed. The relay was started by hand after the third (21:46:17; listening 21:46:55; the log shows only its `serving` line, no warning). Result of `qrdrive verify` against the final relay: **28,266,090 acknowledged records, every one stored exactly once and in order (Stored = Acked, Missing 0, Extra 0, no violations); p50 4.4 ms, p99 171 ms, p99.9 361 ms; one request over 2 s, the longest ack gap 269.6 s** (a request that was in flight from 21:40:47 to 21:45:17, 15 retries, across the first two stops and the relay's absence; the relay was down for about 4 minutes in all, longer than the other outages because nothing restarted it between the stops). The driver counted 99 errors, the first `context deadline exceeded`; I did not trace them. They are requests that never got an acknowledgement, so they are not in the verified count; I infer, from the timing, that they were in flight when the run's time ended while the relay was down after the third stop.

**What this does and does not show about power loss.** It shows that the relay and quill lose no acknowledged record when the kernel stops without syncing, with the guest's page cache gone, including a stop in the middle of an update and one in the middle of startup. It does **not** show that the virtual disk honours `fsync`: a guest kernel reset leaves whatever the guest had already handed to the virtual disk in the hypervisor's hands, so only a host-level power loss would test that (reasoning, not tested). On ext4: no `EXT4-fs: recovery complete` line appears in the kernel log of any boot after a stop (checked in all 16 boots in the journal, the F25 crash trials too), because that is not where a replay would show: the initramfs runs `fsck -a` on the root before the kernel mounts it (systemd's `fsck-root` is skipped on every boot because the initramfs already did it), and its output is in `/run/initramfs/fsck.log`, which is a tmpfs and was gone for the earlier stops. For the third stop it reads `linode-root: clean, 121289/5169408 files`, with no `recovering journal` line, so that stop left a journal that needed no replay. Why a stop 30 s into a resumed load left none, I do not know (the filesystem's `needs_recovery` flag is set while mounted, which would normally make `fsck` replay); settling it needs another stop with `/run/initramfs/fsck.log` read after the boot, and it does not change the result above, which is about acknowledged records, not about the filesystem's own journal.

**The WAN (verified).** The driver on the owner's Mac, over the internet, to the relay host's public address: 70 ms round trip (66.7 to 73.7, 0% loss), 20 senders sending 30 records and waiting for the acknowledgement, 90 s: **408,120 records, none lost, none twice; p50 139 ms, p99 272 ms, longest 538 ms; no retries.** The rate was set by the round trip (each sender waits for its acknowledgement, so about 4,500 records a second, not the 6,000 paced). The Mac's load average was 14 to 19 at the time (the owner's own applications), which is on this measurement's path.

**Why S1's p99 was about 200 ms (the A/B).** S1 (100 senders, 30 records every 100 ms, spread), three rounds alternating three relays on the same boot of the relay host, 60 s each; every run passed the loss check:

| Relay | `limits.concurrent` | p99 (ms) | p99.9 (ms) | Longest (ms) | Requests over 2 s | Retries |
|---|---|---|---|---|---|---|
| `v0.1.0` | 64 (no wait) | 172 / 161 / 79 | 1,276 / 1,057 / 1,058 | 3,412 / 4,134 / 1,128 | 34 / 38 / 0 | 173 / 173 / 158 |
| current | 64, with the 250 ms wait | 236 / 215 / 205 | 446 / 597 / 482 | 1,824 / 1,450 / 1,508 | 0 / 0 / 0 | 18 / 26 / 27 |
| current | 256 (the default) | **29 / 15 / 19** | 83 / 52 / 60 | 116 / 92 / 106 | 0 / 0 / 0 | 0 / 0 / 0 |

Read: at the old limit the bounded wait trades the old relay's one-second refusals (a tail of 1 to 4 s, and requests over 2 s in two of three runs) for waits of up to 250 ms, which is what a p99 of 200 to 240 ms is. At the default limit nothing waits or is refused and p99 was 15 to 29 ms. **That is not what the same default gave earlier the same day: 205 to 258 ms in six runs** (D1's S1 and the S1 rerun). The relay code and configuration were the same, so the difference is the host, not the software (inferred): the relay host had been powered off and booted between the two sets, and a fsync probe (the program is not kept; see "The disk" above) on this boot gave p50 0.56 ms, p99 3.1 ms, p99.9 13 ms, max 39 ms. There is no probe from the earlier boot to compare. The practical reading: the relay's p99 at this load follows the disk's occasional stalls (a stall of 200 ms shows as a p99 of 200 ms when nothing is refused), not the version or the limit, and both stay far under the 2 s threshold.

### What these runs do and do not show

- **One run per network scenario.** The spread between runs is known only for the loopback benchmarks. S1's tail and the saturation figures in particular would move from run to run.
- **Not a WAN.** Both hosts are in one data centre; the "public" path measured 0.5 ms round trip. S10 adds delay and loss on the driver's outgoing packets only, so the return path is clean.
- **The driver is a 2-vCPU host too.** At saturation (S2, S3) it may be the limit, not the relay; the relay used about 1.5 of its 2 cores in S3 (43.7 s of CPU in 30 s).
- **A kernel stop is not a power loss.** `kill -9`, a reboot and the kernel's immediate reboot test what survives a process and a guest kernel, not whether the virtual disk honours `fsync` (the hypervisor keeps what the guest has submitted). Nothing here tests that.
- **Synthetic load**: one topic, one stream per principal, equal payloads. Decision 19's "tens of thousands of records a second" is taken as 30,000.
- **A host this size does what is shown and no more**: 160,000 records a second at saturation, 30,000 a second with p99 at 40 to 340 ms, one topic.

## What is not measured here

- **A Linux host, on the macOS figures above.** The live tier runs Linux in containers on this Mac, over a shared
  file system, and is not a place to measure a disk. `v0.1.0` was tagged without a Linux run (decision 82); the
  first, on 2-vCPU Linodes, is the section above.
- **Slow links.** No traffic shaping is available on this machine ([untestable-without-x.md](untestable-without-x.md)).
- **Many topics.** Every figure is one topic. Topics do not share a lock or a flush, so they should add up
  until the disk does not; that is an inference, not a measurement.
