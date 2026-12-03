# quill-relay — review of the reference relay

*Review of an existing, private network layer that quill-relay starts from: a mutual-TLS fan-in from many edge
logs to one central log, with a collector daemon and a shipper daemon. Read from its source, audits and issues
on 2026-11-13. Claims are marked **verified** (read in the source), **reported** (stated by its own audits or
docs) or **inferred** (reasoned from those, not run). The figures this page once took from the reference
were replaced in phase 7 with quill-relay's own measurements, or removed (decision 22).*

## What the reference is

| Part | What it does |
|---|---|
| Batch encoding | `version(1) \| uvarint(count) \| record*count`. Each record keeps its edge sequence, time and topic, because the edge log's sequences have gaps and a receiver cannot rebuild them from a range (verified) |
| Origin envelope | `uvarint(len(sensor)) \| sensor \| record`, stored as the central payload. **No version byte** (verified) |
| Transport | `POST /ingest` and `GET /status` over HTTP/1.1 or HTTP/2 on TLS 1.3, with a ladder of statuses: 401, 405, 413, 400, 503 with `Retry-After`, 500 (verified) |
| Identity | A raw Ed25519 key per sensor inside a throwaway self-signed certificate. The enrolment file maps name to key and allowed topics. Membership is checked **after** the handshake (verified) |
| Collector deduplication | A watermark file per (sensor, topic), deliberately separate from consumer offsets so it cannot hold back retention (verified) |
| Shipper | Reads the edge log read-only and keeps its own fsynced offset file beside the data directory. It halves on 413, treats any other 4xx as permanent, and backs off on 5xx (verified) |

## Keep

- **Records travel whole, with their source sequence and time**: the only basis for deduplication (verified).
- **Identity from the authenticated connection, never from the body.** A self-asserted name lets any peer write
  any other peer's stream (verified).
- **Validate the whole request before appending any of it.** The reference re-stored the valid half of a
  mixed batch on every retry until this was fixed (reported).
- **Compare and advance under one lock.** With the watermark compared outside the lock, concurrent copies of
  a request were each stored (reported). quill-relay's test sends 16 copies at once and requires the records
  to be stored once (T4).
- **The 4xx/5xx boundary is a correctness boundary.** A malformed record answered 5xx wedged a sender forever;
  a storage failure answered 4xx would make the sender skip, which is silent loss (reported). quill-relay keeps
  one classification table, tested row by row (G10).
- **Bounds learnt the hard way**: per-batch topic fan-out held the lock for as long as a batch had topics; unscoped
  senders exhausted file descriptors; slow-body dribble; one sender holding every ingest slot; unbounded
  log lines for unenrolled keys. Each became a bound (reported). quill-relay starts with all of them (scope.md,
  Limits).
- **Refusals leave a trace**: one log line per (principal, kind) per minute, with a held-back count (verified).
- **Oracle tests with a positive control.** The test first rebuilds the vulnerable configuration and fails if it
  cannot reproduce the leak, so a probe that has gone blind cannot pass (verified). The same goes for
  golden-byte tests of every format and a fault seam under storage (verified; reported to have raised its handler's
  coverage substantially). quill-relay was built on such a seam from phase 2: its `server` package was at 92% of
  statements (94.1% when measured again in the audit's second pass, and 97.6% on 2026-12-02 by `go test -cover ./server/`), and what is not covered is listed with the reason in `docs/audits/reference/untestable-without-x.md`.
- **The live topology tier**: one collector and 3 and 8 edges in containers, real kills, partitions and
  connection floods, every fault asserted in effect before recovery is claimed (reported). One sensor hides
  isolation bugs.

## Change

- **Duplicates after a crash.** In the reference, a crash between flush and watermark write stores a batch
  twice, and consumers must deduplicate (verified; accepted as a decision). quill-relay makes the **central log
  the source of truth**: each record's envelope names its stream and stream sequence, and the high-water marks
  are rebuilt by scanning forward from a checkpoint, which is only a lower bound, as quill treats `quill.tail`.
  No window is left in which a durable record is unknown to the table (decisions 5, 6).
- **Rewind skipped with a 200.** A wiped or restored edge resends sequences at or below the watermark, the
  collector skips them as duplicates, and the loss is reported only as a warning (verified; mitigated, not
  fixed). In quill-relay **the stream ID is the edge log's ID**: a wiped edge is a new log, hence a new stream,
  and nothing is skipped. A copy restored from backup keeps its ID. The shipper detects it from the stream's
  high-water mark, which is then above the edge head, or from a checksum of the record at the mark when the
  head has passed it (decision 58), and stops until an explicit, logged reset (decision 9).
- **First contact can blackhole a stream.** A first record with a huge sequence sets the watermark there
  (reported; open). In quill-relay a bad high-water mark only affects one stream, and the sender can always
  start a new stream, so no stream can be locked out (inferred; decision 8).
- **A collector outage longer than edge retention is silent loss** (reported). The quill-relay shipper is a
  **protected** quill consumer of the edge log, so edge retention waits for it except under quill's caps and
  `ConsumerTTL`, and each such deletion is reported as a gap (decision 10).
- **The collector ignores a consumer registered on the central log** (reported; open). In quill-relay the relay
  is an ordinary quill writer, so a protected consumer on a topic is honoured by quill itself (decision 11).
- **One global ingest lock with an fsync inside it**, so every sender waited for every other's fsync
  (reported). quill-relay holds a per-topic lock only for compare-and-append, then waits on quill's group
  commit outside it (decision 7). Measured in phase 7, that alone was not enough, and decision 75 made it so:
  on the build machine, where one fsync takes about 13 ms, 100 senders of 100 records each are acknowledged
  in a median of 86 ms at about 114,000 records a second (`docs/audits/reference/benchmark-baselines.md`).
- **Revocation needs a restart**, and a missing key path silently mints a new identity (reported). Both are
  inputs to phase 6 (auth-options.md).
- **The envelope and the ack have no version.** quill-relay versions both (decision 4).
- **`Retry-After` is honoured only in whole seconds**, ignoring HTTP-date (verified). quill-relay honours both.
- **The library shipper accepts an `http://` URL** while the command refuses it (reported; open). In quill-relay
  the client refuses a non-TLS URL in the library, and the daemon has no plaintext listener (decision 16).

## Cut

- **The fixed watermark file and its separate durability step**: replaced by the checkpoint and scan.
- **The shipper's private offset file**: replaced by a quill consumer on the edge log.
- **Auto-created topics** for unscoped senders: topics are declared in configuration (decision 13).

## Add

- **Remote reading and named consumers.** The reference deliberately exposed no topic or consumer API over the
  network (verified; its docs give scope as the only reason). This is quill-relay's second purpose.
- **A direct client** that appends without a local log (decision 2).
- **An exported envelope decoder** for processes reading a topic locally with `quill.OpenReader`.
