# quill-relay — architecture

*How the relay is built and why. The contract is in [scope.md](design/scope.md), the bytes in
[protocol.md](protocol.md), every choice with its reason in [decisions.md](design/decisions.md). This page is
the map between them and the code.*

## The shape

```
   producer ── client.Producer ──┐                                    ┌── client.Reader / Consumer ── consumer
   (no local log; one stream)    │   TLS 1.3, each end known          │   (read, follow, commit under a lease)
                                 ▼   by its key                       │
   edge quill log ── ship ────► relay (server) ───────────────────────┘
   (stream = edge log ID)        │  per stream: skip what is at or below the high-water mark,
                                 │  append the rest in an envelope, acknowledge after Sync
                                 ▼
                    <root>/<topic>/        one ordinary quill log per declared topic
                    <root>/.relay/         stream checkpoints and key bindings
```

One process is the single writer of a set of quill logs. Everything the relay knows that is not in those logs
is either rebuilt from them (the stream table) or is a small file it replaces whole (a checkpoint, the key
bindings). There is no database and no second copy of anything.

| Package | Is |
|---|---|
| `envelope` | The wrapper around every stored record. Exported, so a process on the relay host can decode records it reads with quill |
| `internal/wire` | The request, the ack, record frames, the error body, the checkpoint file, the JSON control bodies |
| `internal/codec` | Canonical varints, a bounds-checked reader, the rule for names, strict JSON decoding of control bodies and files, and bounded reads |
| `internal/atomicfile` | Replace a file whole: write beside it, sync, rename, sync the directory (decisions 42 and 66) |
| `internal/logbudget` | One log line per key per minute, with a count of those held back, and a bound on a line's length |
| `internal/streams` | The stream table: marks, gaps, eviction, snapshot and load |
| `internal/keys` | Keys and their names, the key file, the enrolment token, the bindings file |
| `internal/config` | The daemon's configuration file |
| `internal/keystest` | Real keys for this module's tests (test support, not linked into a command) |
| `server` | The relay: topics, ingest, rebuild, reads, leases, limits, `Keys` and `Rules` |
| `client` | `Producer`, `Stream`, `Reader`, `Consumer`, `Enrol`, `Rotate` |
| `ship` | An edge quill log delivered through a `client.Stream` |
| `cmd/…` | `quill-relayd`, `quill-ship`, `quill-relay` |

## Streams, and why a retry is never stored twice

A record belongs to a **stream**: the pair *(principal, 128-bit stream ID)*. The principal comes from the
connection, never from the request. A request carries the stream ID, the sequence of its first record and the
records; the sequences of the rest are implied, so they cannot be wrong.

The relay keeps one number per stream, its **high-water mark**: the last stream sequence it has stored.

| The request's records are | The relay |
|---|---|
| at or below the mark | skips them: duplicates |
| the next after the mark | stores them |
| further on | stores them, and records the jump as a **gap** in the stream |

That is all of deduplication. It needs no record of individual sequences and no window, and it is exact as
long as the mark is right. So the design is about keeping the mark right.

**The mark is derived from the log, never the other way round.** Each stored record is an envelope that names
its principal, stream and stream sequence. After any start, and after any storage failure, the relay rebuilds
the table: it loads the checkpoint, which says "every central record up to N is reflected here", and folds
every record after N into it. A record that is durable is therefore always in the table, and a record that
was never durable is never in it, as far as the disk's error reporting can be believed (see "When storage
fails"). The checkpoint is a lower bound on what the log says, so a missing or failed one costs a longer fold
and, until the next write, what only a checkpoint keeps (the marks of use, the progress of expiry, a reset no
record has followed; decisions 42 and 44). It is written after a sync, through
a temporary file and a rename, and one that is damaged, another log's, or ahead of the log is ignored and the
whole log is folded instead.

**One lock, held briefly.** Per topic, one mutex covers compare, append and advance, so two copies of a
request cannot both find the mark behind them. The wait for durability is outside it.

## An acknowledgement means durable

The relay answers a request only after quill's `Sync` has covered every record of it: those it appended, and
those it skipped as duplicates of an earlier request that may itself still be unsynced.

`Sync` is where throughput comes from. quill shares one fsync among everyone waiting, but it starts the flush
when the first waiter asks and holds its lock until the fsync is done. A request a few microseconds behind
would miss that flush and wait out the next. So a request that has appended waits, up to ten sleeps of a tenth of a
millisecond and ending early when none is queued, while the requests already queued behind it append too; then they
all ask for the same flush. Each sleep overshoots, so the wait is not a hard millisecond: ten sleeps took about 1.2 to 1.3 ms
on a darwin machine and about 11 ms on the Linux hosts measured, in a bare loop on idle machines. For the same
reason the relay sets quill's inline flush threshold to a fixed 8 MiB, twice the default body limit and not
derived from `limits.body_bytes`, so that normally no append does an fsync of its own while holding the topic's
lock. One default-sized request stays below it; several queued requests, or a `body_bytes` of 8 MiB or more,
can still reach it, and quill then flushes inline under the lock, which costs latency and not correctness or
durability. The daemon's configuration has no field for the threshold, so an operator of `quill-relayd` should
keep `limits.body_bytes` below 8 MiB. A program that embeds the server package can set `FlushBytes` on the
topic's quill configuration, and should set it above the largest request plus whatever is queued behind it.
The effect is measured in
[benchmark-baselines.md](audits/reference/benchmark-baselines.md).

**When storage fails.** A failed flush leaves the log in a state quill will not continue from. The relay
takes the log out of service (a request that meets the failure does it, and so does the checkpoint timer, for a log
that quill fails while no request is in flight), answers 503 while it is away, closes it, opens it again and rebuilds the table
from what is actually on disk. Requests in flight get an error unless their records did reach the disk. Their
senders retry, and the rebuilt table tells duplicates from new records. A storage error is always a 5xx: a
4xx would tell the sender to drop the records.

**What the reopen cannot prove** (amended 2026-11-17 on the owner's approval of A1-15). quill adopts the
intact frames a failed flush had written but not synced, and the relay fsyncs the newest segment on a new
descriptor before it folds them into the table. That fsync shows only that the kernel reports no error to a
descriptor opened after the failure. G1, G2 and G3 assume the kernel does not report success for pages that
failed to reach the disk, and the relay cannot check it from inside quill's API: where the kernel does, a
retry of those records is acknowledged as a duplicate, and a power loss before the pages are written again
loses acknowledged records. The relay does not stay out of service until a restart, because a restart sees
the same page cache. [scope.md](design/scope.md) states the limit.

## Reading and consumers

Reads go straight to the topic's log by central sequence. A read may wait, bounded, for records to arrive;
following is a loop of such reads. A range that is gone is a typed gap with both ends, as in quill.

A named consumer is an ordinary quill consumer file in the topic's log, which is why quill's protection and
`ConsumerTTL` apply unchanged. What the relay adds is the **lease**: quill allows one holder of a consumer per
host, by a file lock, and the lease is how a remote client becomes that holder. It is a random token held in
memory with a timer. The relay holds the consumer's lock while the lease lives and releases it when the lease
ends, is given up, or the relay stops. Leases are not persisted: after a restart every client takes its
consumer again and finds its committed offset where it left it.

## The shipper

The shipper makes the edge log's own identity the stream's: the stream ID is the log's quill ID and the stream
sequence is the record's sequence in that log. Its position is a protected quill consumer in the edge log,
committed only after the relay's ack. Three consequences:

- A crash between the ack and the commit sends a batch again, and the relay skips it.
- A **wiped** log has a new ID, so it is a new stream. Nothing can be mistaken for a duplicate.
- A **restored** log has the old ID and sequences the relay has seen. The shipper compares the relay's mark
  with the log's head, and a checksum of the record at the mark with its own record there; either mismatch
  stops it until an operator resets the stream. That is deliberate: the alternative is skipping records
  silently, with a 200.

## Keys, and where each check runs

Each end is an Ed25519 key in a throwaway certificate; nothing in the certificate is trusted.

| Check | Where | Why there |
|---|---|---|
| The client's certificate is one Ed25519 key, not of small order | In the handshake | It does not depend on who the key is |
| The key is bound to a principal | After the handshake, on every request | The handshake's callbacks run before the client proves it holds the key. A refusal there would differ for known and unknown keys, and anyone could test which keys are enrolled |
| The relay's key is one of the client's pins | In the client's handshake | A client pins keys it was given, so refusing early tells a stranger nothing |
| What the principal may do | In each handler, before the topic is looked up | So a principal cannot learn whether a topic it may not use exists |

A client's key is bound by redeeming a one-time token over a connection made with that key, so the key that is
bound is always one whose holder proved it. The bindings and the unredeemed tokens are one file, replaced
whole under a file lock by the relay and by the operator's command. The relay notices the replacement on the
next request, which is what makes revocation take effect with no signal, for every request that starts after it (a request already admitted is not cut: docs/userguide.md, "Revoking").

## Bounds

Everything a client can make the relay hold has a limit and a documented refusal: the size of a request and
the records in it, requests in flight per principal and in all, connections in all and per address, the time
a connection may stay unauthenticated, the wait of a read and the number of reads waiting, streams per
principal, leases, consumer names per topic and per principal's consume scope, keys per principal, enrolment attempts per minute. The requests in flight and the size of a body are
checked before the body is read, and the number of records in it after. Refusals are logged at most once a minute per principal, kind and bound (the limit that was hit, for the kinds that several limits share).

## What is not here, on purpose

No replication and no second relay: the logs are on one host and their durability is that host's disk. No
consumer groups: a consumer is a name, an offset and one lease. No topics made by clients: a topic costs a
directory and open files, so it is declared. No streaming responses: a long poll is bounded, survives idle
timeouts and reuses the read path. The full list is in [scope.md](design/scope.md).
