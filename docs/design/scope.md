# quill-relay — scope

*What to build. [review.md](review.md) is what the reference relay taught; [decisions.md](decisions.md) is every
choice and its status; [auth-options.md](auth-options.md) is the authentication decision (decided 2026-11-13, built in phase 6);
[build-prompt.md](build-prompt.md) is how the build runs, phase by phase.*

## One-line purpose

A network overlay for [quill](https://github.com/netstar-labs/quill): **remote fan-in** of records from many
producers into quill logs on one host, and **remote reading** of those logs, with named consumers, by
processes on other hosts. The relay host's logs stay ordinary quill logs.

## Users

- **Producers on other hosts** that append records, one at a time or in batches, without running a log of
  their own (the *direct client*).
- **Edge hosts that already write a local quill log** and want it delivered to a central host without loss or
  duplication (the *shipper*).
- **Consumers on other hosts** that read a topic by offset, follow it, and resume where they stopped through
  a named consumer the relay keeps for them.
- **Operators** who run one relay daemon, declare topics, enrol clients and inspect state.

It is not a message broker cluster: one relay host, no replication, no consumer groups (see Non-goals).

## The model in nine lines

1. A **relay** is one process that is the **single writer of a set of quill logs**, one per **topic**, under one
   root directory (`<root>/<topic>/`). Topics are declared in configuration; they are not created by clients.
2. Records arrive on a **stream**: the pair *(principal, stream ID)*, where the principal is the authenticated
   client identity and the stream ID is 128 bits. A stream numbers its records from its first one, contiguously.
3. A **direct client** opens one stream per topic for each client instance (a new one if its Producer stops on a refusal for good: decision 50): a random stream ID, records numbered 1, 2, 3… as
   it appends. A **shipper** uses the edge log's quill log ID as the stream ID and the edge record's sequence as
   the stream sequence.
4. The relay appends each new record to the topic's log wrapped in an **envelope** carrying the principal,
   stream ID, stream sequence and source time. The central quill log assigns its own sequence and `At`.
5. **Each stream record is stored at most once.** The relay keeps a high-water mark per stream; a record at or
   below it is a duplicate and is skipped; a record above `hwm + 1` is accepted and the jump is recorded as a
   stream gap. That table is **rebuilt from the log itself** after any crash or failed flush, so it agrees with what
   is on disk, as far as the disk's error reporting can be believed (see [What G1, G2 and G3 assume of the
   disk](#what-g1-g2-and-g3-assume-of-the-disk); amended 2026-11-17 on the owner's approval of A1-15).
6. **An acknowledgement means durable**: the relay answers only after quill's `Sync` covers every record of the
   request, including records skipped as duplicates of an earlier, still-unsynced request. "Durable" is as the
   disk reports it ([limit](#what-g1-g2-and-g3-assume-of-the-disk)).
7. **Remote reading** is by central sequence: read, wait, follow, stat, head, seek by time. Gaps are reported as
   quill reports them, never skipped.
8. **Named consumers live on the relay** as ordinary quill consumer files in the topic's log. One remote client at
   a time holds a consumer through a **lease**; it commits over the network; protection, `Lag` and
   `ConsumerTTL` behave exactly as in quill.
9. **Identity and access** come through two seams, an `Authenticator` and an `Authorizer`. The model behind them
   is pinned-key mTLS with enrolment by one-time token, built in phase 6 ([auth-options.md](auth-options.md)).

## Guarantees (each one needs a test that could falsify it; T-numbers are in build-prompt.md)

| # | Guarantee |
|---|---|
| G1 | An acknowledged record is durable in the topic's log on the relay host (quill's fsync), and survives a relay process crash and a simulated power loss. G1 to G3 assume the kernel does not report success for pages a failed fsync lost: [What G1, G2 and G3 assume of the disk](#what-g1-g2-and-g3-assume-of-the-disk) (amended 2026-11-17 on the owner's approval of A1-15). |
| G2 | **Effectively-once per stream.** A stream record is in the topic log at most once, across client retries, relay crashes and restarts, a failed flush and the log's reopen (see the G1 limit), provided the stream's state has not been forgotten: expired (`StreamTTL`), or evicted from a full table after `StreamIdle` (decision 14). A forgotten stream's records are stored again (amended 2026-11-17 on the owner's approval of A1-43). |
| G3 | A request is never acknowledged unless every record it carries is durable, whether appended by this request or by an earlier one. A storage failure is a 5xx, never a 4xx. "Durable" is as the disk reports it (see the G1 limit). |
| G4 | Within a stream, and between resets and re-stores, central order is stream-sequence order. Across streams, no order is promised beyond central sequence order. A reset (decision 9) or a re-store of a forgotten stream makes the stream's sequence fall in the log (decisions 14, 34) (amended 2026-11-17 on the owner's approval of A1-43). |
| G5 | **Shipper:** every edge record is delivered to the central log, unless edge retention deletes it first. The shipper's edge consumer is **protected**, so only quill's caps (`MaxBytes`, `MinFreeBytes`, `MaxRecords`) and `ConsumerTTL` can delete unshipped records. Such a deletion is reported as a gap at both ends. A relay restored from an older backup is repaired from the edge for what the edge still holds (decision 93). |
| G6 | **Rewind is never silent.** A **wiped** edge log is a new log with a new ID, hence a new stream: nothing is skipped. An edge **restored from an old copy** keeps its ID; the shipper detects it because the relay's high-water mark for the stream is above the edge head, or the record the relay stored at its mark differs from the edge log's record at that sequence (a CRC-32C compare, decision 58). It stops with a specific error and ships nothing until an operator runs an explicit, logged stream reset (decision 9). |
| G7 | Remote reads never skip a gap: an unavailable range is returned as a typed gap `{From, To}`, as quill's `*GapError`. |
| G8 | A remote consumer's commit has quill's durability: it survives a relay process crash; after an OS crash it may roll back but never forward, so consumers are at-least-once. |
| G9 | Every resource a client can grow is bounded: body size, records per request, concurrent requests per principal and globally, connections, wait time, streams per principal and topic, leases, consumer names per topic and per principal's consume scope. Hitting a bound returns a specific, documented refusal. |
| G10 | A malformed or unauthorised request is a 4xx that tells the client not to retry. A transient or storage condition is a 5xx or 503 that tells it to retry. The classification is one table, tested row by row. |

## Library API (sketch; names are the builder's to settle and record)

**Server (`github.com/netstar-labs/quill-relay/server`)**

| Call | Purpose |
|---|---|
| `New(Config) (*Server, error)` | Open every declared topic's quill log (the relay becomes the writer), load and rebuild stream state, refuse a nil `Authenticator` or `Authorizer` |
| `(*Server).Handler() http.Handler` | The HTTP API, for embedding; the daemon serves it over TLS |
| `(*Server).Serve(net.Listener) error` | Serve the API on a listener over TLS 1.3 with the `Keys`' own certificate, with the connection bounds of `Limits` (decision 47) |
| `(*Server).Reload(topics, limits) error` | Apply a changed set of topics and limits to the running relay; on an error nothing has changed (decision 76) |
| `Check(Config) error` | Whether `New` would accept the configuration under the relay's own rules, without opening anything (the daemon's `-check`) |
| `(*Server).Close()` | Stop accepting, drain in-flight requests, release leases, write stream checkpoints, close the logs |
| `(*Server).Stat()` | Per-topic quill stats, stream count, eviction and expiry counts (also in the `SIGUSR1` dump and the stat answer), the count of gaps appends recorded (`Gaps`, also in the dump), `dedup_incomplete`, reopen state and count (`Reopening`, `Reopens`; the count is also in the dump and, when above zero, the stat answer), whether a read met a gap the log's list of holes lacks (`HolesUnknown`, also in the dump and, when set, the stat answer; the dump line also carries the log's records and holes), whether the log can store (`DiskFull`, `FlushFailing`, `BufferedRecords`, `LastFlushOK`, in the quill stats), whether retention is deleting what a consumer has not read (`StaleConsumers`, `Dropped`, in the quill stats), whether the checkpoint is being written (`CheckpointFailing`, `CheckpointAge`, also in the dump and, with a failure, the stat answer) and the most recent resets, plus connections open and refusal counts by code. Per-stream marks, gaps and leases are not in it (the topic's count of gaps is): a principal reads its own over the network |

**Client (`github.com/netstar-labs/quill-relay/client`)**

| Call | Purpose |
|---|---|
| `Dial(Options) (*Client, error)` | Endpoint, the client's key file and the relay's pins, timeouts, buffer bounds |
| `(*Client).Topic(name) *Producer` | One Producer, and so one stream, per topic for a client, until the Producer stops on a refusal that no retry can change; the next call then starts a new Producer on a new stream (decision 50) |
| `Append(payload)` / `AppendBatch(payloads)` | Buffer records into the stream; sent in batches by size and interval, as quill buffers |
| `Flush()` / `Sync(ctx, streamSeq)` / `Close()` | Send now; block until acknowledged as durable; flush and stop. `SyncAppends` makes every append synchronous |
| `Acked()` | The highest stream sequence the relay has acknowledged as durable: after a refusal for good, how many records are stored, or at least that many when `MaybeStored()` is true |
| `MaybeStored()` | Whether a request that ended with no answer or a 5xx carried records still unacknowledged, so that the relay may hold records `Acked` does not count |
| `(*Client).Reader(topic)` | `Read`, `ReadWait`, `Records`, `Follow`, `Head`, `Stat`, `OffsetForTime`: quill's `Reader` shape over the network |
| `(*Reader).Consumer(name, opts)` | Take the lease: `Offset`, `Commit`, `SeekToTime`, `Lag`, `Records`, `Follow`, `Close` (releases the lease) |

Records returned by remote reads carry the central `Seq` and `At` and the decoded envelope: `Principal`,
`StreamID`, `StreamSeq`, `SourceAt` and `Payload`.

**Envelope (`github.com/netstar-labs/quill-relay/envelope`)**: the exported encoder and decoder, so a process on the
relay host can read a topic directly with `quill.OpenReader` and decode records itself. That path is outside the
access file, which governs network requests only: it reads every principal's records, with their principals, and
what keeps other accounts on the host out is the operating system's mode and owner on the root and topic
directories, which the relay does not check.

**Shipper (`github.com/netstar-labs/quill-relay/ship` and `cmd/quill-ship`)**: tails one edge log with
`quill.OpenReader` and a protected consumer, pushes it, and commits after each acknowledgement.

## Wire protocol (normative text goes in `docs/protocol.md`, written in phase 1)

HTTP/1.1 and HTTP/2 over TLS 1.3 using `net/http`; versioned paths; binary bodies for records, JSON for control
and errors.

| Method and path | Purpose |
|---|---|
| `POST /v1/topics/{topic}/append` | A batch on one stream: the stream ID and the first stream sequence are the first bytes of the body (not HTTP header fields), then the records. The answer is the ack: accepted, duplicate and gap counts, and the central sequence range |
| `GET /v1/topics/{topic}/records?from=&limit=&max_bytes=&wait=&consumer=` | Read from a central sequence (with `consumer=NAME` the read is checked as taking that consumer, so it needs the caller's `consume` grant for that name as well as its `read` grant: decision 83, F44); with `wait`, block up to a bounded time for new records (long poll; `Follow` is a loop of these) |
| `GET /v1/topics/{topic}/head` / `stat` / `offset?time=` | As quill |
| `GET /v1/topics` | Topics this principal may see |
| `POST /v1/topics/{topic}/consumers/{name}/lease` | Take or renew a lease (exclusive, with an expiry); returns the committed offset |
| `PUT /v1/topics/{topic}/consumers/{name}/offset` | Commit (lease required) |
| `POST /v1/topics/{topic}/consumers/{name}` / `DELETE` | Register (optionally protected) / delete |
| `GET /v1/topics/{topic}/consumers` | The topic's consumers the caller may see, with their offsets, `lag` and the `stale` and `behind_first` marks (decisions 53 and 77) |
| `GET /v1/topics/{topic}/streams` | The caller's own streams: high-water marks and gaps (never another principal's) |
| `POST /v1/enrol` | Redeem a one-time token (decision 27); the only route an unenrolled key can reach |
| `POST /v1/keys/rotate` | Issue a one-time secret for a new client key of the caller's principal; the key is bound by `POST /v1/enrol`, and the old key is retired after a grace period (decision 68) |
| `POST /v1/topics/{topic}/streams/{id}/reset` | Lower a stream's high-water mark to a stated sequence after a detected rewind. It needs a reason, is logged, and is allowed only by the access rules (decision 9) |

**Envelope bytes** (version 1): `version(1) | uvarint(len principal) | principal | stream_id(16) | uvarint(stream_seq) | varint(source_at) | payload`.
It carries an explicit version byte from day one.

### What G1, G2 and G3 assume of the disk

(Added 2026-11-17 on the owner's approval of A1-15.) G1, G2 and G3 assume that when an fsync of a topic's log fails, the operating system does not afterwards report success for the pages that
failed. The relay cannot verify that assumption from inside quill's API. After a failed flush quill's log is failed for good, and the relay
reopens it in the same process: quill adopts the intact frames it had written but not synced, the relay fsyncs the newest segment on a new
descriptor, folds those records into the stream table, and acknowledges a retry of them as duplicates. That fsync proves only that the kernel
reports no error to a descriptor opened after the failure. On Linux a descriptor opened after a writeback error may not be told of it, and the
failed pages may have been marked clean, so the fsync can succeed on data the disk never received. If power is then lost before the kernel
writes those pages again, an acknowledged record is gone.

The window is narrow: it needs a data-page writeback failure that does not take the filesystem down, followed by a loss of power. The relay does
not close it. It does not stay out of service until a restart either, because a restart sees the same page cache. Not run: the kernel behaviour
is inferred from Linux's error-reporting rules, not observed (it needs a failing block device and root). A filesystem that stops writing after an
error (ext4 mounted `errors=remount-ro`, for one) may shut the window. The ledger entry A1-15 holds the request to quill that would close it.

## Configuration (daemon; strict JSON, unknown fields refused)

Listen address; the relay's key, plus the next key during a rotation; root directory; **topics**, each with its quill `Config`
(`Retention`, `MaxBytes`, `MinFreeBytes`, `ProtectedConsumers`, …); limits (table below); access rules (phase 6);
`StreamTTL`; checkpoint interval; logger level.

| Limit | Proposed default |
|---|---|
| Request body | 4 MiB (decision 48; at 256 concurrent requests, 1 GiB in the worst case) |
| Records per request | 64 Ki (65,536) |
| Concurrent requests | 256 global (decision 86), 8 per principal |
| Connections | 1024, or half of `RLIMIT_NOFILE` if lower; 128 from one source address, an IPv4 address or an IPv6 /64 (decision 70) |
| Leases | 64 per principal and topic (429 `principal_busy`); 1024 in all, or a quarter of `RLIMIT_NOFILE` if lower, since each live lease holds a descriptor (`limits.leases`; a take over it is 503 `busy`) |
| A connection with no authenticated request | closed after 20 s (a connection that sends nothing (before or after the handshake) or never finishes its headers is closed at the shorter of `limits.header_timeout` and `limits.auth_timeout`, so at 10 s with the defaults; decision 70) |
| Enrolment attempts | 5 a minute from one source address, 60 a minute in all (decision 71) |
| Key rotations | 6 a minute from one principal; the seventh is 429 `rate_limited` with `Retry-After` (decision 83, F31) |
| Long-poll `wait` | at most 30 s |
| Streams per principal and topic | 1024 (a principal can hold that many on each topic). When full, the least recently used stream idle for at least 1 h is evicted; if none is, the new stream is refused with 503 and `Retry-After` (decision 14) |
| `StreamTTL` | 7 days idle |
| Lease | 30 s, renewed by any read or commit on it |
| Server timeouts | header 10 s, read 2 min, write 2 min 30 s, fixed (it does not follow `wait`, and the relay refuses a `wait` that is not shorter than it), idle 5 min |

A request holds its topic's lock while its records are validated and stored (decision 40), for a time in proportion to their number: about 0.14 µs a record on one
measured machine, so 65,536 records hold it for about 9 ms, where 1 Mi records held it for a quarter of a second (0.15 s by that figure alone; the rest was the disk's flush and other requests, as the user guide's Sizing section says: 0.2 to 0.4 s). The default is the most a default client
sends in one request (a batch of 1 MiB, 16 bytes of accounting a record), so it refuses no default client. Where the principals that may append are not
trusted, `limits.records` is the lever to lower; it is a configuration field, and a request over it is the documented 413 `too_large`.

## Scale target (decision 19, accepted 2026-11-13)

Up to about 100 principals, tens of topics, and a sustained aggregate of tens of thousands of records per second
on one relay, with payloads typically under 1 KiB. Throughput is fsync-bound; quill's group commit
(`Sync` shares one fsync among waiters) is the design's answer, and the phase 7 baseline measures it.

## Non-goals

- Replication, several relays, failover, or a relay that forwards to another relay.
- Consumer groups, partitions, rebalancing. A consumer is a name, an offset and at most one lease.
- Exactly-once across a **direct client's** crash: records buffered in a client that dies before the ack are lost
  (use the shipper for edge durability). Exactly-once for the *consumer* side.
- Topics created by clients; transactions or atomic writes across topics; per-record keys; compaction;
  compression; transforms; push delivery (webhooks), WebSockets or browser clients.
- Compatibility with the reference relay's wire format or state files.
- Any dependency other than quill itself; platforms other than linux and darwin.

## Versioning

v0-forever, as quill: tags `v0.y.z`, breaking changes bump the minor with a migration note. The wire version
(`/v1`), the envelope version byte and the checkpoint file version are separate from the module version. Each
changes only with a golden-byte test update and a note in `docs/protocol.md`.
