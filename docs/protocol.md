# quill-relay — protocol

*Normative. This is the wire protocol version 1 (`/v1`), the envelope version 1 and the checkpoint file
version 1. Every byte layout here is frozen by a golden test (`envelope/envelope_test.go`,
`internal/wire/golden_test.go`) whose expected bytes were derived from this text, not from the code. A layout
changes only with a new version number, a golden-test update and a note in [Changes](#changes).*

*The formats are complete. The routes are specified as the build reaches them: a route marked **(phase N)**
has its path, purpose and statuses fixed here, and its parameters and JSON bodies are added in that phase.*

## Conventions

- **`uvarint(x)`** is the unsigned base-128 varint of Go's `binary.AppendUvarint` (protobuf's `uint64`): seven
  bits per byte, least significant group first, the high bit set on every byte but the last.
- **`varint(x)`** is the zigzag form of a signed 64-bit integer, `uvarint((x << 1) ^ (x >> 63))`, as Go's
  `binary.AppendVarint`.
- **Canonical encoding.** A value has exactly one encoding. A decoder MUST refuse a varint that is longer than
  necessary (`80 00` for zero) or that overflows 64 bits, a body that ends early, and **any byte after the end**
  of a body. Everything a decoder accepts re-encodes to the same bytes.
- **Counts and lengths are claims.** A decoder MUST NOT allocate from a count or length it read; it compares
  the claim with the bytes that are present.
- **A name** (a principal, a topic, a consumer) is 1 to 200 bytes of `[a-z0-9_-]` and does not start with `_`.
- **A stream sequence** is an integer from 1 to **2^63 − 2**.
- **A time** is whole Unix seconds, signed.
- `x(n)` is a field of exactly *n* bytes; `x*count` is *count* repetitions.

## Envelope (version 1)

The relay stores every record in a topic's quill log as one envelope, which is that quill record's whole payload.
A process on the relay host can read the log with `quill.OpenReader` and decode it with the `envelope` package.

```
envelope = version(1) | uvarint(len(principal)) | principal | stream_id(16)
           | uvarint(stream_seq) | varint(source_at) | payload
```

| Field | Meaning |
|---|---|
| `version` | `01`. A reader that meets another value reports an unknown version, not damage |
| `principal` | The authenticated identity that sent the record; a name |
| `stream_id` | 16 bytes identifying the stream within the principal |
| `stream_seq` | The record's sequence in its stream |
| `source_at` | The producer's time for the record. The time the relay stored it is the quill record's own `At` |
| `payload` | The producer's bytes: everything to the end of the quill record. It may be empty |

An envelope has no record kind. A **stream gap** is a jump in `stream_seq` between two consecutive envelopes of
one stream, and a **stream reset** is a fall; both are read from the log itself.

Worked example: principal `edge-07`, stream ID `00 01 … 0f`, sequence 300, source time 1700000000, payload `hello`:

```
01  07 65 64 67 65 2d 30 37  00 01 02 03 04 05 06 07 08 09 0a 0b 0c 0d 0e 0f  ac 02  80 c4 9f d5 0c  68 65 6c 6c 6f
```

The smallest envelope (principal `a`, stream ID all `ff`, sequence 1, source time −1, no payload) is
`01 01 61 ff×16 01 01`.

## Transport

HTTP/1.1 or HTTP/2 over TLS 1.3. There is no plaintext listener, and a client MUST refuse a URL that is not
`https`. Binary bodies are `application/octet-stream`; JSON bodies are `application/json`. The principal is
taken from the authenticated connection and never from a header or a body.

| Method and path | Purpose | Specified |
|---|---|---|
| `POST /v1/topics/{topic}/append` | Append a batch on one stream | Below |
| `GET /v1/topics/{topic}/records` | Read from a central sequence, optionally waiting | Response below; parameters phase 4 |
| `GET /v1/topics/{topic}/head`, `/stat`, `/offset` | As quill's `Head`, `Stat`, `OffsetForTime` | Phase 4 |
| `GET /v1/topics` | The topics this principal may see | Phase 4 |
| `GET /v1/topics/{topic}/streams` | The caller's own streams: marks and gaps | Phase 4 |
| `POST /v1/topics/{topic}/consumers/{name}/lease` | Take or renew a lease | Phase 4 |
| `PUT /v1/topics/{topic}/consumers/{name}/offset` | Commit; needs the lease | Phase 4 |
| `POST`, `DELETE /v1/topics/{topic}/consumers/{name}` | Register, delete | Phase 4 |
| `POST /v1/topics/{topic}/streams/{id}/reset` | Lower a stream's mark after a rewind | Phase 5 |
| `POST /v1/enrol`, `POST /v1/keys/rotate` | Enrolment and key rotation | Phase 6 |

## Append

### Append request (version 1)

```
request = version(1) | stream_id(16) | uvarint(first) | uvarint(count) | record*count
record  = varint(source_at) | uvarint(len(payload)) | payload
```

The records' stream sequences are `first`, `first + 1`, …, `first + count − 1`. They are not on the wire, so a
request cannot carry sequences that are out of order or repeated. The relay MUST refuse, with 400 and before
storing anything:

- a `version` other than `01`;
- `count = 0`, or `first = 0`;
- `first + count − 1 > 2^63 − 2`;
- a body that does not hold exactly `count` records and nothing else.

Worked example: stream ID `00 01 … 0f`, first 41, two records, (1700000000, `hello`) and (0, empty):

```
01  00 01 02 03 04 05 06 07 08 09 0a 0b 0c 0d 0e 0f  29  02  80 c4 9f d5 0c  05  68 65 6c 6c 6f  00  00
```

### What the relay does with it

Let `hwm` be the high-water mark of the stream *(principal, stream_id)* in this topic, 0 for a stream the relay
has not seen.

1. The whole request is validated before any record is stored.
2. A record whose sequence is at or below `hwm` is a **duplicate** and is not stored.
3. If the first record above `hwm` has a sequence above `hwm + 1`, the sequences between are a **gap**: it is
   recorded, and the record is stored.
4. Every record above `hwm` is stored, in order, as an envelope, and `hwm` becomes the last one's sequence.
5. The relay answers **only when every record of the request is durable**, whether this request stored it or an
   earlier one did.

A client may therefore resend a request, or any request with the same stream sequences, until it is acknowledged.

### Ack (version 1)

The body of a 200 answer to an append.

```
ack = version(1) | uvarint(accepted) | uvarint(duplicates) | uvarint(gap)
      | uvarint(first_central) | uvarint(last_central) | uvarint(hwm)
```

| Field | Meaning |
|---|---|
| `accepted` | Records of the request stored by it |
| `duplicates` | Records of the request that were already stored. `accepted + duplicates = count` |
| `gap` | Stream sequences skipped just before the first accepted record; 0 if none or if nothing was accepted |
| `first_central`, `last_central` | The central sequences of the accepted records, which are consecutive: `last_central − first_central + 1 = accepted`. Both 0 if nothing was accepted |
| `hwm` | The stream's high-water mark after the request |

A decoder MUST refuse an ack whose fields disagree with these rules. Worked example: accepted 2, duplicates 1,
gap 3, central 1000 to 1001, mark 42: `01 02 01 03 e8 07 e9 07 2a`.

## Record frames (version 1)

The body of a 200 answer to a read.

```
response = version(1) | uvarint(count) | frame*count
frame    = uvarint(seq) | varint(at) | uvarint(len(envelope)) | envelope
```

`seq` and `at` are the central log's sequence and time. Sequences start at 1 or above and are strictly ascending. The
envelope is carried exactly as stored; a client decodes each one, and an envelope of an unknown version does
not make the response malformed. A response with `count = 0` (`01 00`) means no record was available. A read
never skips a gap: it returns the records before it, and the next read, starting at the gap, gets 416.

Worked example: the two envelopes above at central 1000 (time 1700000001) and 1001 (time 1700000002):

```
01 02   e8 07  82 c4 9f d5 0c  25  <the 37-byte envelope>   e9 07  84 c4 9f d5 0c  15  <the 21-byte envelope>
```

## Errors

Every answer that is not a success has a JSON body:

```json
{"version":1,"code":"gap","message":"records 5 to 9 are unavailable","from":5,"to":9}
```

| Field | Meaning |
|---|---|
| `version` | 1 |
| `code` | Which row of the table below produced the answer |
| `message` | For a person. At most 512 bytes; never parsed |
| `from`, `to` | With `gap`: the first and last unavailable central sequence. Absent otherwise |
| `expires` | With `lease_held`: when the lease ends, Unix seconds. Absent otherwise |

The body is at most 4096 bytes. A client decodes it strictly (the fields above only, nothing after the object),
and **decides whether to retry from the status alone**: a body it cannot decode, for instance one written by a
proxy, changes nothing. New codes may be added within version 1; new fields may not.

### Status table

One table, tested row by row. **A storage error is never 4xx and a client error is never 5xx.**

| Status | Code | When | Client |
|---|---|---|---|
| 200 | — | Success | — |
| 400 | `malformed` | A body or request that does not decode or breaks a rule above | Permanent |
| 401 | `unauthenticated` | No accepted credential | Permanent |
| 403 | `forbidden` | The principal may not do this | Permanent |
| 404 | `unknown_topic`, `unknown_consumer` | No such topic, or no such consumer | Permanent |
| 404 | `unknown_route` | No such path | Permanent |
| 405 | `method_not_allowed` | The path exists, for another method; `Allow` names it | Permanent |
| 409 | `lease_held` | Another client holds the consumer's lease; `expires` says until when | Retry after `expires`, or give up |
| 409 | `lease_lost` | A commit without a live lease | Take the lease again |
| 409 | `not_rewound` | A reset whose preconditions do not hold | Permanent |
| 413 | `too_large` | The body, or its record count, is over the limit | Halve the batch; permanent for a single record |
| 416 | `gap` | The requested position is unavailable, by retention or a hole; `from`, `to` | Resume from `to + 1` |
| 429 | `principal_busy` | The principal has too many requests in flight | Retry with backoff |
| 500 | `storage` | The relay could not store or read. The cause is in the relay's log, never in the answer | Retry with backoff |
| 503 | `busy` | The relay has too many requests in flight, or is shutting down. `Retry-After: 1` | Retry after `Retry-After` |
| 503 | `streams_full` | The principal's stream table is full and nothing is idle. `Retry-After: 60` | Retry after `Retry-After` |
| 503 | `reopening` | The topic's log is being reopened after a failure. `Retry-After: 1` | Retry after `Retry-After` |

Every 503 carries `Retry-After`. A client honours it as whole seconds and as an HTTP-date, and need not wait
longer than five minutes whatever it says. A status that is not in the table is permanent if it is 4xx, retried
with backoff if it is 5xx, and permanent if it is anything else that is not 200: a redirect is never followed.

### The order of checks

A request is refused by the first of these that applies, so what a caller can learn is limited by what it has
proved:

1. **The connection limit.** A connection that arrives while the relay holds its limit is closed at once, before
   the TLS handshake, so there is no status: the client sees the connection end, and retries with backoff.
2. **401.** The request did not arrive over TLS 1.3, or carries no accepted credential. Nothing else is checked
   first: an unauthenticated caller cannot tell a route that exists from one that does not.
3. **404 `unknown_route`, 405.**
4. **429, then 503 `busy`**: the two concurrency limits. They are taken before the body is read, so a client
   that sends its body slowly holds one of its own slots while it does.
5. **403.** Authorisation is asked before the topic is looked up: a principal that may not use a topic gets 403
   whether or not the topic exists.
6. **404 `unknown_topic`.**
7. **413, 400**: the body's size, then its content.
8. **413, 503, 500** from storing it.

## Checkpoint file (version 1)

One per topic, in `<root>/.relay/`, written by the relay to a temporary file, synced and renamed. It is a cache of
what the log says: a **lower bound**. The relay loads it and folds the log from `central_seq + 1` to the head
over it, and it ignores a file that fails any check below, or whose `log_id` is not the topic log's, and folds
the whole log instead.

```
file   = "QRCK" | version(1) | log_id(16) | uvarint(central_seq) | varint(incomplete_at)
         | uvarint(streams) | stream*streams | crc32c(4)
stream = uvarint(len(principal)) | principal | stream_id(16) | uvarint(hwm) | uvarint(last_central)
         | varint(last_seen) | uvarint(gaps_total) | uvarint(gaps) | gap*gaps
         | uvarint(resets) | varint(last_reset_at)
gap    = uvarint(from) | uvarint(to)
```

| Field | Meaning |
|---|---|
| `log_id` | The topic log's quill ID, as 16 bytes |
| `central_seq` | Every central record up to here is reflected in the streams |
| `incomplete_at` | When a rebuild last met a retention gap, so that streams may be missing; 0 if never |
| `crc32c` | CRC-32C (Castagnoli) of every byte before it, big-endian |
| `hwm` | The stream's high-water mark, 0 to 2^63 − 2 |
| `last_central`, `last_seen` | The central sequence and time of the stream's last stored record; `1 ≤ last_central ≤ central_seq` |
| `gaps_total`, `gaps` | Every gap ever recorded, as a count, and the most recent of them, oldest first, at most 16. `1 ≤ from ≤ to ≤ 2^63 − 2` |
| `resets`, `last_reset_at` | How many times the stream's sequence fell in the log, and when last: an operator's reset, or records stored again after the relay had forgotten the stream. Advisory |

Streams are in strictly ascending order of principal, then stream ID, compared as bytes; a stream appears once.
The smallest file, for an all-zero log ID and no streams, is 28 bytes:
`51 52 43 4b 01 00×16 00 00 00 bc d1 c1 35`.

## Changes

| Date | Change |
|---|---|
| 2026-11-13 | Wire version 1, envelope version 1 and checkpoint version 1 specified and frozen |
| 2026-11-13 | Text only, no byte changed: `resets` counts every fall in a stream's sequence, whatever caused it (owner's sign-off after phase 2) |
| 2026-11-13 | Phase 3. Codes added: `unknown_route`, `method_not_allowed`. `Retry-After` values, the order of checks, and the rule for a status outside the table stated |
