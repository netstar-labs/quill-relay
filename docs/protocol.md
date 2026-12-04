# quill-relay — protocol

*Normative. This is the wire protocol version 1 (`/v1`), the envelope version 1, the checkpoint file
version 2 (version 1 is still read), and version 1 of the enrolment token, the key file, the bindings file and the access file. Every
byte layout here, other than the access file and the JSON control bodies (which have no golden bytes), is frozen by a golden test (`envelope/envelope_test.go`, `internal/wire/golden_test.go`,
`internal/keys/golden_test.go`) whose expected bytes were derived from this text, not from the code. A layout
changes only with a new version number, a golden-test update and a note in [Changes](#changes).*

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
taken from the authenticated connection and never from a header or a body: it is the one the client's TLS key
is bound to ([Keys and enrolment](#keys-and-enrolment)).

| Method and path | Purpose | Specified |
|---|---|---|
| `POST /v1/topics/{topic}/append` | Append a batch on one stream | [Append](#append) |
| `GET /v1/topics/{topic}/records` | Read from a central sequence, optionally waiting | [Reading](#reading) |
| `GET /v1/topics/{topic}/head`, `/stat`, `/offset` | As quill's `Head`, `Stat`, `OffsetForTime` | [Reading](#reading) |
| `GET /v1/topics` | The topics this principal may see | [Reading](#reading) |
| `GET /v1/topics/{topic}/streams` | The caller's own streams: marks and gaps | [Reading](#reading) |
| `POST /v1/topics/{topic}/consumers/{name}/lease` | Take, renew or release a lease | [Consumers](#consumers) |
| `PUT /v1/topics/{topic}/consumers/{name}/offset` | Commit, or seek by time; needs the lease | [Consumers](#consumers) |
| `POST`, `DELETE /v1/topics/{topic}/consumers/{name}` | Register, delete | [Consumers](#consumers) |
| `GET /v1/topics/{topic}/consumers` | The topic's consumers that the caller may use | [Consumers](#consumers) |
| `POST /v1/topics/{topic}/streams/{id}/reset` | Lower a stream's mark after a rewind | [Streams and reset](#streams-and-reset) |
| `POST /v1/enrol` | Redeem a one-time token: bind the caller's key to a principal | [Keys and enrolment](#keys-and-enrolment) |
| `POST /v1/keys/rotate` | Start replacing the caller's key with a new one | [Keys and enrolment](#keys-and-enrolment) |

**JSON bodies.** A request body is at most 4096 bytes and is decoded strictly: one object, known fields only,
each name once and in the case given here, nothing after it. In an answer the relay may add fields within `/v1`, and a client ignores those it does not
know. Integers are JSON numbers; a client must read them as 64-bit integers, not as floating point.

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

A decoder MUST refuse an ack whose fields disagree with these rules. A client that meets another `version` byte treats the
answer as unusable and tries again, and names the version when its context ends. It does not give up, because the relay may
have been rolled back. Worked example: accepted 2, duplicates 1,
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
never skips a gap: it returns the records before it, and the next read, starting at the gap, gets 416. A client that meets
another `version` byte treats the answer as unusable and tries again, and names the version when its context ends. It does
not give up, because the relay may have been rolled back.

Worked example: the two envelopes above at central 1000 (time 1700000001) and 1001 (time 1700000002):

```
01 02   e8 07  82 c4 9f d5 0c  25  <the 37-byte envelope>   e9 07  84 c4 9f d5 0c  15  <the 21-byte envelope>
```

## Reading

`GET /v1/topics/{topic}/records?from=&limit=&max_bytes=&wait=`

| Parameter | Meaning |
|---|---|
| `from` | The first central sequence wanted, from 1. Required |
| `limit` | The most records to return. Absent or 0: the relay's limit (10,000 by default). The Go client never leaves it absent: with no limit named it sends 262,144, and it refuses an answer of more records than it asked for |
| `max_bytes` | The answer stops before the record that would take its frames past this size, counting 30 bytes of room for the record's three varints (the stored envelope and the 30 bytes are what is added to the frames so far), so it can stop a little earlier than the frames alone would need; the first record is always returned, whatever its size. Absent: the relay's limit (4 MiB) |
| `wait` | Milliseconds to wait for a record at `from` if there is none. Absent or 0: do not wait |
| `consumer` | The read is made under that consumer's lease, whose token is in the `Relay-Lease` header, and renews it |

`limit`, `max_bytes` and `wait` above the relay's limits (the wait limit is 30 s) are **cut to them, not
refused**. A read made under a lease (`consumer`) is also cut to two thirds of the lease's length (20 s of the
30 s), so that the renewal when it ends finds the lease alive. The answer is [record frames](#record-frames-version-1). It holds no records when `from` is past
the head and no wait was asked, or the wait ran out, or the relay is shutting down; a client that follows a
topic asks again. If the record at `from` is unavailable the answer is 416 `gap`. Records before a gap are
returned without it; the next read, starting at the gap, gets the 416. A read that waits and finds the topic's
log failed or closed is not an empty answer: it is 503 `reopening` (a failed log is taken out of service by the
read that finds it, and reopened), and a client retries it after `Retry-After`.

A read that is waiting holds no request slot, so waiting readers do not keep appends out. It holds a place among
the waiting reads, which have their own two limits (16 for a principal, 256 overall), refused as 429 and 503
`busy`. A read that a record has woken takes a request slot again before it builds its answer, and is refused
as 429 or 503 `busy` if none is free (it does not wait for one, unlike a new request, which waits up to
`limits.slot_wait`); the client asks again. The 429 is the principal's own limit: the append that woke the read, by
the same principal, may still hold its slot.

| Route | Answer |
|---|---|
| `GET …/head` | `{"head":1001}`: the last durable central sequence, 0 if none |
| `GET …/stat` | `{"head":9,"first":4,"records":5,"bytes":512,"segments":2,"holes":[{"from":6,"to":6}],"dedup_incomplete":true}`. `first` is the first retained sequence; `holes` and `dedup_incomplete` are absent when there are none and when it is false. Four more members say that the topic's log cannot store what it is sent, and are absent when false or zero (a client ignores a member it does not know, decision 56): `flush_failing` (the log's last flush that tried to write failed, and the records it holds in memory are not durable), `disk_full` (free space is below the topic's `min_free_bytes` with nothing left to delete: every append is 500 `storage`), `buffered_records` (records acknowledged to the log and not yet durable: a healthy topic holds some for up to a flush interval after an append, so it is a fault only with `flush_failing`) and `last_flush_ok` (Unix seconds of the log's last successful write or publish, sent only with `flush_failing` or `disk_full`). Two more say that retention is deleting what a consumer has not read, and are absent when empty or zero: `stale_consumers` (the names of the protected consumers whose protection quill's `consumer_ttl` ended at its last retention pass, limited as `GET …/consumers` is to the consumers the caller may take) and `dropped_segments` (the segments deleted while some consumer's offset was below them, counted since the relay opened the topic's log: not stored, so a restart starts it at 0). Two more count the streams the relay has forgotten, and are absent when zero: `evicted` (streams dropped to make room for a new stream of a principal whose table was full, rebuild included) and `expired` (streams dropped as unused for `stream_ttl` at a checkpoint), both counted since the relay opened the topic's log (not stored, so a restart or a reopen of the log starts them at 0), over the whole topic and not the caller's streams; a retry for a forgotten stream is stored again (decision 14). Two more say that the topic's checkpoint cannot be written, and are absent when false or zero: `checkpoint_failing` (the last attempt to write the checkpoint failed; the next write that succeeds ends it) and `checkpoint_age` (whole seconds since the checkpoint file was last known to hold the topic's stream table, sent only with `checkpoint_failing`; it keeps growing while the writes fail). One more says that the topic's log has failed and been reopened, and is absent when zero: `reopens` (how many times the log failed and was taken out of service to be reopened, counted since the relay began serving the topic, so a restart starts it at 0 and a reopen of the log does not; each one was a moment of 503 `reopening` for every request of the topic, so a log that fails again and again shows here and nowhere else a client reads; the answer has no member for a reopen under way, because a topic whose log is absent answers 503 `reopening` and not stat). One more says that `holes` is out of date, and is absent when false: `holes_unknown` (a read met a gap that `holes` does not list since the relay opened the topic's log: a segment vanished or was damaged under the running relay, and the log lists its holes when it is opened, so `holes`, `records` and `bytes` are out of date until the relay restarts or reopens the topic's log, when it is false again and `holes` lists it; it is set by the first such read, which is not a read below `first`, since retention expired that range and it is no hole, and is not stored). Since 2026-11-24 |
| `GET …/offset?time=<Unix seconds>` | `{"offset":42}`: the first central sequence stored at or after that time |
| `GET /v1/topics` | `{"topics":["audit","events"]}`: the topics the principal may append to or read, sorted |
| `GET …/streams` | The caller's streams in the topic, for a principal that may append to it: `{"streams":[{"id":"<32 hex digits>","hwm":301,"last_central":1001,"last_seen":1700000002,"gaps_total":1,"gaps":[{"from":42,"to":299}]}]}`, with `resets` and `last_reset_at` when a stream has any. The principal is the authenticated one; no parameter names another |

`head`, `stat`, `offset` and `GET …/consumers` read figures that the topic's log holds
locked while a flush writes. If they cannot be read in 250 ms, as while a disk stalls, the answer is 503 `busy` with
`Retry-After: 1`; while a read that was answered so still waits for the disk, the topic's next requests on these four
routes are answered 503 `busy` at once. A client retries them.

## Streams and reset

`GET …/streams?id=<32 hex digits>` returns the one stream of that ID, if the caller has it, and adds
`"last_sum":"<8 hex digits>"`: the check of the record the relay stored at the stream's mark. The check is
CRC-32C (Castagnoli) of the record's source time as eight big-endian bytes followed by its payload. It is
absent when that record is no longer in the topic's log, and after a reset, when the record at the mark is
not the last one stored.

A sender whose records come from a log (a shipper) uses the mark and the check to tell that its log was
**rewound**, that is, restored to an older state: the relay's mark is above the log's head, or the log's
record at the mark does not have that check. A rewound sender must not send: its sequences at or below the mark
would be skipped as duplicates although they are other records. When the check is absent the sender can
compare nothing. `resets` in the same answer tells a mark that a reset lowered (no check until a record is
stored above it) from one whose record the relay deleted, which is the case where a restored log passes, only
when it is zero: a non-zero count says the relay saw the stream's sequence fall at some time, and the missing
check cannot then be read either way. When `resets` is zero, the shipper says so in one Warn at start.

**`POST …/streams/{id}/reset`**, body `{"to":40,"reason":"edge restored from backup"}`, lowers the mark of the
caller's own stream `id` to `to`. Records the stream sends above `to` are then stored as new; records at or
below it are still duplicates. `reason` is 1 to 200 bytes and is written to the relay's log with the principal,
the stream and both marks. The reset is durable before it is answered. The answer is `{"hwm":40,"was":100}`.

| Refusal | When |
|---|---|
| 409 `not_rewound` | The caller has no such stream, or its mark is not above `to` |
| 403 `forbidden` | The principal may not reset |
| 400 `malformed` | No reason, a reason over 200 bytes, no `to`, a stream ID that is not 32 hex digits |

After a reset the topic's log holds two records with the same stream sequence for every sequence the stream
sends again: one from before the rewind and one from after. A reader tells them apart by central sequence.

## Consumers

A consumer is a name, a committed offset (the next central sequence to read) and a protection flag, kept as an
ordinary quill consumer in the topic's log. A remote client uses one through a **lease**: an exclusive hold,
identified by a token, that ends 30 s (the relay's setting) after the last request made under it. While a lease
lives the relay holds the quill consumer's lock, so no other client and no process on the relay host can take
the consumer; when it ends the lock is released. Leases are not stored: a relay restart ends them all.

Every request under a lease carries the token in the header `Relay-Lease`.

**`POST …/consumers/{name}/lease`**, body `{"protect":"on","rewind":true}`, every field optional, but the body itself is required: a JSON object, of which `{}` is enough (no body at all is 400 `malformed`):

- **Without the header** it takes the lease, creating the consumer at the first retained sequence if it does
  not exist. `protect` is `"on"` or `"off"` to set the flag, and absent to leave it. `rewind` takes a consumer
  whose offset is above the head, so that it can be committed back.
- **With the header** it renews the lease, or with `{"release":true}` gives it up.

The answer is `{"token":"<32 hex digits>","ttl_ms":30000,"offset":7,"lag":3,"protected":true}`; `lag` is
`head + 1 − offset`. A release answers the same object with empty values.

**`PUT …/consumers/{name}/offset`**, body `{"next":42}` to commit that offset, or `{"time":1700000000}` to
commit the first sequence at or after that time; exactly one of the two. A member that is present counts, whatever
its value, so `{"next":0,"time":1700000000}` names both and is refused as `malformed`; a `null` reads as absent. The answer is
`{"offset":42,"lag":8}`, with `lag` as in the lease answer; it is absent when it is 0, that is when the
consumer is at `head + 1`, and a client reads a missing `lag` as 0. A commit has quill's durability: it survives a relay crash, and after the relay host's
operating system crashes it may roll back, never forward.

**`POST …/consumers/{name}`**, body `{"protect":true}` (a JSON object is required; `{}` is enough, and no body at all is 400 `malformed`), creates the consumer if it does not exist, sets the
flag if `protect` is true and leaves it otherwise, and takes no lease. The answer is
`{"offset":1,"protected":true}`. **`DELETE …/consumers/{name}`** removes it, and a consumer's protection ends with
it, so deleting a protected consumer needs `protect` as well as `consume`: a consumer is protected when a
principal registered it so or the operator declared it in `protected_consumers`, and a consumer whose file the
relay cannot read (`damaged`) counts as protected, as it does in quill. Without `protect` the answer is 403
`forbidden` and the consumer is untouched; an unprotected consumer is still deleted with `consume` alone.
Neither route is allowed while the consumer is leased.

These two routes have no method in the Go client and no `quill-relay` verb; a caller makes them as plain HTTPS
requests with its client certificate. The caller needs `read` on the topic and the consumer's name under
`consume`, and `protect` as well to register a protected consumer or to delete a protected one (the access file,
as for a lease). A consumer
is also created by its first lease, so register is rarely needed; delete is the only way to retire a consumer
from a remote client. A deleted consumer's name still counts toward the topic's limit of consumer names (503
`consumers_full`, below) until the operator removes its lock file from the topic's `consumers` directory on the
relay host. A new name is also refused with `consumers_full` when the caller's `consume` grant already covers
`limits.consumers_per_principal` names on the topic (256 by default), deleted ones included and whoever made them;
a grant of `*` is bounded by the topic's limit only.

| Refusal | When |
|---|---|
| 409 `lease_held` | Taking, registering or deleting a consumer that is leased; `expires` says until when. Also a consumer that a process on the relay host holds, with no `expires` |
| 409 `lease_lost` | A request under a token that is not the live lease's: it ended, the relay restarted, or the token is another principal's or another consumer's |
| 409 `consumer_ahead` | Taking a consumer whose offset is above the head, without `rewind` |
| 404 `unknown_consumer` | Deleting a consumer that does not exist |
| 400 `malformed` | A name that is not a name; a commit outside the first retained sequence to head + 1; both or neither of `next` and `time`; a lease release without the `Relay-Lease` header |
| 429 `principal_busy` | More than 64 leases for one principal on one topic |
| 503 `busy` | The relay is at its limit of leases in all (`limits.leases`: 1024, or a quarter of the process's descriptor limit if lower), because each live lease holds a descriptor. Only a take is refused, never a renewal. `Retry-After: 1` |
| 403 `forbidden` | The principal may not use that consumer name, or may not change protection; deleting a protected or damaged consumer is a change of protection, asked after the 409 `lease_held` check |

### `GET /v1/topics/{topic}/consumers`

Needs `read` on the topic. It lists the topic's consumers that the caller's access rules let it take; one it
may not take is not shown.

```json
{"consumers":[{"name":"billing","offset":5001,"lag":120,"protected":true,"leased":true}]}
```

| Field | Meaning |
|---|---|
| `offset` | The next central sequence the consumer will read |
| `lag` | `head + 1 − offset`; 0 if the offset is beyond the head |
| `protected`, `leased` | Present when true: the consumer holds retention back; a remote client holds its lease now |
| `damaged` | Present when true: the relay cannot read the consumer's file. quill treats such a consumer as protecting everything |
| `behind_first` | Present when true: the offset is below the log's first retained sequence (`first` of `GET …/stat`), so the records between were deleted before the consumer read them. It is not sent for a damaged consumer, whose offset is not known. `lag` still counts those records: it is `head + 1 − offset` as above, and a consumer that is `behind_first` has fewer than `lag` records left to read. Since 2026-11-24 |
| `stale` | Present when true: the consumer is `protected`, its offset is at or below the head, and quill's `consumer_ttl` found it stale at its last retention pass: it no longer holds segments back, and retention deletes what it has not read. `protected` is still the flag the consumer's file stores, and is true here; a lease on the consumer does not change `stale`. It is the entry's view as of that pass, so a consumer that commits is `stale` until the next one. Since 2026-11-24 |

## Keys and enrolment

### Keys

Each end of a connection is known by an **Ed25519 key** and by nothing else. A key is named, in files, logs,
tokens and on the command line, by its public half: 32 bytes, written as **64 hex digits**. A key of small
order (one of the eight torsion points, in any encoding) is not a key and is refused wherever one is read.

Go's TLS has no raw public keys, so each end presents its key in a self-signed X.509 certificate. **Nothing in
that certificate is trusted**: not its names, its dates or its signature. Exactly one certificate is sent; a
peer that sends none, or more than one, or a key that is not Ed25519, is refused in the handshake.

**The relay**:

- serves TLS 1.3 only, requires a client certificate, and issues no session tickets, so every connection's
  identity is proved on that connection;
- during the handshake checks only the *shape* of the client's certificate, as above. It MUST NOT test there
  whether the key is enrolled: the handshake's callbacks run before the client has proved it holds the key, so
  a different alert for a known key and an unknown one would let anyone test which keys are enrolled;
- looks the proved key up **on every request**. A key that is not bound to a principal, or whose binding has
  expired, gets 401 and `Connection: close`, on every route but `POST /v1/enrol`. A key revoked between two
  requests is refused on the second. A key is looked up once for a request, when it is admitted, and not again: a revocation does not cut
  a request that was admitted before the revocation completes, for up to `read_timeout` (an upload, 2 minutes by default) or `wait` (a long poll, 30 seconds by default); a request that starts after it is refused.

**A client**:

- holds the relay's key as a **pin**, at most two of them, and MUST complete the handshake only with a relay
  whose key is one of its pins. TLS then proves the relay holds that key before the client sends anything;
- follows the relay's key as it changes. On an answer to an authenticated request the relay may send the
  header **`Relay-Next-Pin`** with a key: its next key, while it has one; or, on a connection that was made
  before the relay moved to its present key, the present key. After a **200**, the client's pins are exactly:
  the key the relay proved on that connection, and the key in `Relay-Next-Pin` if there is one. The client
  writes a change of pins to its key file. An answer that is not a 200 changes nothing. A client does not
  hold a request for the file: if its lock is held by another process, the client keeps the pins in memory
  and writes them with a later answer. Writes are at least five seconds apart, whether the last one worked or
  not, so that a relay that changes the key it announces with every answer cannot make the client rewrite its
  file with every answer; the pins in memory are the last it said, and the file follows with the first answer
  after the interval.

So the relay's key is changed in two steps, far enough apart for every client to have made a request in
between: announce the new key as the next one; then use it. A client whose connection outlives the second
step goes on being told the new key on that connection, so it does not forget it. A client that missed the
announcement altogether no longer reaches the relay, and is given the new pin by hand or enrolled again.

**Connections.** Besides the limit on all connections, the relay keeps at most a set number from one source
address (an IPv4 address, or an IPv6 /64), and closes a connection that has made no authenticated request
within a set time of arriving (20 s by default). A connection that sends nothing (before or after the handshake)
or never finishes its headers is closed at whichever of `limits.header_timeout` (10 s by default) and `limits.auth_timeout`
(20 s by default) is the shorter, so at 10 s with the defaults; `limits.auth_timeout` alone bounds a connection that
keeps sending requests that are not authenticated.

### Enrolment token (version 1)

```
token = "qre1_" | base64url( pin(32) | secret(32) | addr )      no padding
```

| Field | Meaning |
|---|---|
| `qre1_` | The prefix; the `1` is the version |
| `pin` | The relay's key |
| `secret` | 32 random bytes. The relay stores only their SHA-256 |
| `addr` | Where the relay is reached: `host:port`, the host an IPv4 address, an IPv6 address in square brackets (with no zone), or a name of letters, digits, dots and hyphens, the port 1 to 65535 with no leading zero |

A token is at most 1024 characters. A client that is given a token whose prefix is `qre<N>_`, with `N` one to four digits, no leading zero and not 1, refuses it
with `not an enrolment token: version N, want 1`, as it refuses a key file of another version; any other string that is not a token is
refused with `not an enrolment token`. The token for pin `01 02 … 20`, secret `a0 a1 … bf` and address
`relay.example:7443` is
`qre1_AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyCgoaKjpKWmp6ipqqusra6vsLGys7S1tre4ubq7vL2-v3JlbGF5LmV4YW1wbGU6NzQ0Mw`.

A token is redeemed once, by whoever presents it first, and expires (one hour after issue by default).

### `POST /v1/enrol`

The one route a key with no principal can reach. The client makes a new key, connects to `addr` presenting it
with `pin` as its only pin, and sends:

```json
{"secret":"a0a1…bf"}
```

The relay binds **the key the handshake proved** to the token's principal, removes the token in the same step,
and answers `{"principal":"edge-07"}`. The body cannot name a key or a principal: an unknown field is 400.

- **One answer for every token that cannot be redeemed**: 403 `enrol_refused`, the same bytes whether the
  secret was never issued, has expired, was spent, is not 64 hex digits, or is redeemed by a key that another
  token bound a moment before. The relay's log, not the answer, has the caller's key and address.
- **Rate limits**, counted in whole minutes before the token is looked at: 5 attempts from one source address
  (429 `rate_limited`) and 60 in all (503 `busy`), by default. Both carry `Retry-After`, the seconds to the
  next minute.
- **Places in flight**: a key with no principal has no per-principal limit: `limits.per_principal` does not apply
  to it. Its request takes one of the relay's places before the body is read, as any request does, and what bounds
  the places such callers hold is the rate limits above, which count every request that reaches the route. A body
  withheld is closed at `limits.auth_timeout`. A caller with no principal is refused with 503 `busy` when the relay
  has no place left, and never with 429 `principal_busy`. The places of a bound principal are not touched.
- **Bindings that cannot be changed now**: when the bindings file's lock is held for 5 seconds (an operator's
  command, or a change stalled on the disk), or the file cannot be read, the answer is 503 `busy` with
  `Retry-After`, here and at `POST /v1/keys/rotate`: nothing was bound and the token is unspent.
- A key that is already bound is authenticated like any other and finds no such route (404).

If the answer is lost, the client asks the relay anything (`GET /v1/topics`) with the new key: a 200 means the
key was bound.

### `POST /v1/keys/rotate`

A client replaces its own key. With its current key it sends `POST /v1/keys/rotate`, with no body, and gets:

```json
{"secret":"…","expires":1700000300,"grace_s":86400}
```

It then connects with a **new key** and redeems `secret` at `POST /v1/enrol`. The relay binds the new key to
the same principal and sets the key that asked for the rotation to expire `grace_s` seconds later: the old key stops working at a whole
second, between one second less than the grace and the grace after the rotation is redeemed (`grace_s` is the
grace in whole seconds). The secret
lasts five minutes; the same key asking again replaces it, and a sibling key's rotation is left alone. A principal
that already has eight keys, retired ones included, counting each rotation still waiting to be redeemed as one,
gets 429 `principal_busy` until one expires; so does any principal when the bindings file already holds 4096 bindings and tokens, until an entry expires or is removed.

Only a key that is bound and has no end can start a rotation. A key that a rotation has already retired, still
working in its grace period, gets 403 `enrol_refused` and no secret. At `POST /v1/enrol` a rotation secret is
refused, with the same code, when it is redeemed over a connection made with the very key it would retire, when
that key is already retiring (a secret issued before the key was retired, as an earlier version could), or when that
key has expired by then; the secret is not spent. The retired key therefore ends at its time, and neither asks for a
successor, nor binds itself again, nor leaves a secret that binds one with no end (decision 68).

A principal may start at most six rotations a minute, counted in whole minutes and by principal, not by source
address, and counting a call whether or not it then succeeds. The seventh call in a minute gets 429
`rate_limited` with `Retry-After`, the seconds to the next minute (decision 83, F31).

A rotation is finished by redeeming its secret at `POST /v1/enrol`, and that call is counted by the enrolment limits as well (five a minute from one source address by default, `limits.enrol_attempts_per_address`). From one address, then, the sixth rotation in a minute is refused by that limit, with 429 `rate_limited`, before the per-principal count of six is reached; the secret is not spent. Measured on 2026-12-03 (nine rotations in a row after a quiet minute: one to five answered ok, the sixth 429 from the address, the seventh to ninth 429 `more than 6 key rotations a minute`).

### Key file (version 1)

A private key, readable by its owner only (mode 0600), as JSON:

```json
{
  "version": 1,
  "key": "000102…1f",
  "relay": "https://relay.example:7443",
  "pins": [
    "0102…20"
  ]
}
```

| Field | Meaning |
|---|---|
| `key` | The 32-byte Ed25519 seed, 64 hex digits |
| `relay` | A client's file: the relay's address. Absent in the relay's own key file |
| `pins` | A client's file: the relay keys it accepts, at most two. Absent in the relay's own key file |

A key file is made once and never overwritten. A reader MUST refuse a file that is missing, that anyone but its
owner can read, or that does not decode strictly (unknown fields, a name given twice, anything after the
object), and MUST NOT make a new key in its place: a new key is a new identity. A change (new pins, a rotated
key) is written to a temporary file beside it, synced and renamed, under a lock on `<file>.lock`.

### Bindings file (version 1)

`<root>/.relay/bindings`: which key is which principal, and the tokens not yet redeemed. The relay and the
operator's command both change it, each under a lock on `bindings.lock`, by writing a temporary file, syncing
it and renaming it over the old one. It is readable by its owner only.

```json
{
  "version": 1,
  "bindings": [
    {
      "key": "0102…20",
      "principal": "edge-07",
      "at": 1700000000,
      "by": "operator",
      "expires": 1700090000,
      "rotated_from": "2122…40"
    }
  ],
  "tokens": [
    {
      "hash": "00e9…9227",
      "principal": "edge-08",
      "at": 1700000000,
      "by": "operator",
      "expires": 1700003600,
      "retires": "0102…20"
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `bindings[].key`, `principal` | The key is that principal. A key appears once; a principal may have several keys |
| `at`, `by` | When it was bound, in Unix seconds, and who issued the token or bound it by hand. `by` is at most 200 bytes of printable text when it is written |
| `expires` | When the binding ends; absent for never. Set when a rotation retires the key |
| `rotated_from` | The key whose holder rotated to this one; absent otherwise. Revoking that key removes this one too |
| `tokens[].hash` | SHA-256 of the token's secret. The relay writes it as 64 lowercase hex digits. A reader takes any string of 64 bytes and compares it as written, so a token whose hash is anything else loads and can never be redeemed |
| `tokens[].expires` | When the token stops being redeemable |
| `retires` | A rotation's token: the key it will retire. Absent in an operator's token |

The file holds at most 4096 bindings and tokens together. Expired entries are dropped whenever the file is
written, except an expired binding that another binding names in `rotated_from`: it stays as a link, so that
revoking a key of a rotation chain still reaches the keys rotated from it, until no binding names it. A link is
ignored by lookup and listing, but it counts towards the 4096. Binding again a key whose expired link is kept (by `enrol bind` or by redeeming a token) replaces the link, so revoking a key further up the chain no longer reaches the keys rotated from that key. The relay reads the file again whenever it has been replaced or written to, so a change is in force on
the next request with no reload. A change that would leave the file over 4 MiB, which is as much as is read of it, is refused and the file is left as it was. **A file the relay cannot read or decode is never treated as empty**, and neither is one that was read
and is now gone (a volume unmounted, a restore that left it out): every
request then gets 503 `busy`, which clients retry, until the file is put right or put back. A file that has been replaced by an older copy is read like any other: the relay keeps no record of what an earlier file held, so keys revoked and tokens redeemed since the copy was made are in force again. A file with no `version` member, such as `{}`, is refused like one of another version. Only a relay that has never seen
the file starts with nobody enrolled.

### Access file (version 1)

The operator's file of what each principal may do. The relay reads it at start and when told to reload; only
its owner may be able to write it.

```json
{
  "version": 1,
  "principals": {
    "edge-07": {"append": ["events"], "reset": ["events"]},
    "billing": {"read": ["events"], "consume": {"events": ["billing", "job-*"]}, "protect": true}
  }
}
```

| Field | The principal may |
|---|---|
| `append` | Append to these topics, and list its own streams in them |
| `read` | Read these topics: records, head, stat, offset by time |
| `consume` | By topic: take, commit, register and delete these consumers, on a topic it may also `read`. A consumer is a name, a prefix followed by `*`, or `*` |
| `protect` | Set and clear a consumer's protection, where `consume` allows the consumer: also to delete a consumer that is protected, or damaged, since its protection ends with it |
| `reset` | Reset its own streams in these topics |

A topic is a name, or `*` for every topic. A principal that is not in the file may do nothing, and one that is
may do only what is listed: there is no default. The file is decoded strictly, and a file that fails any check
is refused whole: on a reload the rules in force stay as they were.

## Errors

Every answer the relay itself writes that is not a success has a JSON body. A request the HTTP layer cannot
parse, such as a header block over the limit (16 KiB; over HTTP/1.1 `net/http` reads `MaxHeaderBytes` plus 4096 before it refuses, and up to 4096 more on a connection already used: `net/http/server.go`; the Go client, over HTTP/2, is refused at 16 KiB by its own transport) or a malformed request line, is answered before the relay's
handler runs: with a plain-text 4xx (431, 400), or, over HTTP/2, by closing the connection with no status. A
client takes the status alone in that case, as the last paragraph of the status table says; it never needs the body.
The relay's own answers look like this:

```json
{"version":1,"code":"gap","message":"records 5 to 9 are unavailable","from":5,"to":9}
```

| Field | Meaning |
|---|---|
| `version` | 1 |
| `code` | Which row of the table below produced the answer. At most 64 bytes; a longer one is not a code and the body is refused |
| `message` | For a person. At most 512 bytes, cut between characters; never parsed |
| `from`, `to` | With `gap`: the first and last unavailable central sequence. Absent otherwise |
| `expires` | With `lease_held`: when the lease ends, Unix seconds. Absent otherwise |

The body is at most 4096 bytes. A client decodes it strictly (the fields above only, nothing after the object),
and **decides whether to retry from the status alone**: a body it cannot decode, for instance one written by a
proxy, changes nothing. One case has no status to decide from, a body refused by its declared length over
HTTP/1.1, and [its own paragraph](#a-body-refused-by-its-declared-length) says what a client does. New codes may be
added within version 1; new fields may not.

### Status table

One table, tested row by row. **A storage error is never 4xx and a client error is never 5xx.**

| Status | Code | When | Client |
|---|---|---|---|
| 200 | — | Success | — |
| 400 | `malformed` | A body or request that does not decode or breaks a rule above | Permanent |
| 401 | `unauthenticated` | No accepted credential | Permanent |
| 403 | `forbidden` | The principal may not do this | Permanent |
| 403 | `enrol_refused` | A token that cannot be redeemed, for whatever reason, a rotation secret redeemed by the key it retires, while that key is retiring, or after that key expired, or a key that is retiring or retired asking to rotate | Permanent; a new token is needed |
| 404 | `unknown_topic`, `unknown_consumer` | No such topic, or no such consumer | Permanent |
| 404 | `unknown_route` | No such path | Permanent |
| 405 | `method_not_allowed` | The path exists, for another method; `Allow` names it | Permanent |
| 409 | `lease_held` | Another client holds the consumer's lease; `expires` says until when | Retry after `expires`, or give up |
| 409 | `lease_lost` | A commit without a live lease | Take the lease again |
| 409 | `consumer_ahead` | A consumer whose offset is above the head, taken without `rewind` | Take it with `rewind`, and commit it back |
| 409 | `not_rewound` | A reset whose preconditions do not hold | Permanent |
| 408 | `request_timeout` | The body did not arrive before the relay's read timeout (a slow upload) | Halve a batch of more than one record and send it again: the link did not carry it in time. A single record: retry with backoff |
| 413 | `too_large` | The body, or its record count, is over the limit | Halve the batch; permanent for a single record. Over HTTP/1.1 the status may not arrive: [see below](#a-body-refused-by-its-declared-length) |
| 416 | `gap` | The requested position is unavailable, by retention or a hole; `from`, `to` | Resume from `to + 1` |
| 429 | `principal_busy` | The principal has too many requests in flight, reads waiting, leases, or keys. A caller with no principal, which reaches only `POST /v1/enrol`, has no such limit on its requests in flight | Retry with backoff |
| 429 | `rate_limited` | Too many enrolment attempts from this address this minute, or more than six key rotations by one principal this minute; `Retry-After` | Retry after `Retry-After` |
| 500 | `storage` | The relay could not store or read. The cause is in the relay's log, never in the answer | Retry with backoff |
| 503 | `busy` | The relay has too many requests in flight, reads waiting, leases held or enrolment attempts this minute, cannot read its key bindings (or they were read and are gone), cannot change them in time (an enrolment or a rotation that waited 5 seconds for the bindings file's lock: nothing was bound or spent), cannot read a topic's figures in 250 ms for `head`, `stat`, `offset` or `GET …/consumers` (a stalled disk), or is shutting down. `Retry-After`. A request that finds the relay at its limit of requests in flight waits up to `limits.slot_wait` (250 ms) for a place before it is refused | Retry after `Retry-After` |
| 503 | `streams_full` | The principal's stream table is full and nothing is idle. `Retry-After: 60` | Retry after `Retry-After` |
| 503 | `consumers_full` | The topic is at its limit of consumer names, or the caller's `consume` grant already covers its limit of them (`limits.consumers_per_principal`; a grant of `*` is exempt), and the name is new. A deleted consumer's name still counts, because quill keeps its lock file; only the operator frees it. `Retry-After: 60` | Retry after `Retry-After`, or give up |
| 503 | `reopening` | The topic's log is being reopened after a failure, or a read that was waiting found it failed or closed. `Retry-After: 1`. Its leases are gone | Retry after `Retry-After` |

Every 503 carries `Retry-After`. A client honours it as whole seconds and as an HTTP-date, and need not wait
longer than five minutes whatever it says. A status that is not in the table is permanent if it is 4xx, retried
with backoff if it is 5xx, and permanent if it is anything else that is not 200: a redirect is never followed.

#### A body refused by its declared length

`POST /v1/topics/{topic}/append` with a `Content-Length` over `limits.body_bytes` (4 MiB by default) is answered 413
without the relay reading the body. Over HTTP/2 the client gets the 413. Over HTTP/1.1 the relay answers with
`Connection: close` and closes the connection while the client may still be writing (the server library reads
and discards an unread body of less than 256 KiB and keeps the connection, so this is for a body larger than that).
A client that is still writing then sees a write error (broken pipe) or a reset, and no status, in some attempts and
not in others: whether the answer or the reset reaches the client first is a matter of timing. Such a client cannot
decide from a status it never saw, and sending the same body again is refused again.

A client that loses its connection while it sends a body whose declared length is over the relay's limit should
treat that as a probable 413: halve the batch, and treat a single record as refused for good, as the table says. It
can avoid the question. A client that sends `Expect: 100-continue` and waits for the answer before it sends the body
gets the 413 as the whole answer and sends none of the body: the relay sends its `100 Continue` when it begins to
read the body, which it does not do for a body it refuses by length, and a body within the limit gets the 100 and goes on
as it would without the header. A client that uses HTTP/2 does not meet the question; the Go client uses HTTP/2. A request
that does not declare its length is not covered here.

### The order of checks

A request is refused by the first of these that applies, so what a caller can learn is limited by what it has
proved:

1. **The connection limits.** A connection that arrives while the relay holds its limit, in all or from that
   address, is closed at once, before the TLS handshake, so there is no status: the client sees the connection
   end, and retries with backoff.
2. **503 `busy`, 401.** The relay cannot read its key bindings, or they were read and are gone (503); or the request did not arrive over
   TLS 1.3, or its key is not bound to a principal (401). Nothing else is checked first: an unauthenticated
   caller cannot tell a route that exists from one that does not. The one exception is `POST /v1/enrol`, which
   a key with no principal reaches, and which answers as its own section says.
3. **404 `unknown_route`, 405.**
4. **429, then 503 `busy`**: the two concurrency limits. They are taken before the body is read, so a client
   that sends its body slowly holds one of its principal's slots while it does. A caller with no principal, which
   reaches only `POST /v1/enrol`, has no per-principal limit: it is bound by the enrolment rate limits and by the
   relay's own limit (503), and a body it withholds is closed at `limits.auth_timeout`.
5. **403.** Authorisation is asked before the topic is looked up: a principal that may not use a topic gets 403
   whether or not the topic exists. On the consumer routes the consumer name is checked first (400, `malformed`),
   so a bad name gets 400 before 403. A release of a lease without the `Relay-Lease` header is 400 `malformed` before 403 too. On taking a lease and on registering a consumer, the body (413, then 400) and
   the `protect` value (400) are checked first too, because the Authorizer is asked whether the request changes
   protection and the answer is in the body: a principal that may not use the topic gets 413 or 400 there, not 403,
   for a body that is too large or not well formed. Commit and delete check the name and nothing else before 403. A delete is asked a second time, as a request that changes protection, when the consumer is protected or damaged; that comes after the topic is looked up and the lease is checked (409 `lease_held`), because it needs to see the consumer.
6. **404 `unknown_topic`.**
7. **413, 400**: the body's size, then its content.
8. **413, 503, 500** from storing it.

## Checkpoint file (version 2)

One per topic, in `<root>/.relay/`, written by the relay to a temporary file, synced and renamed. It is a
**lower bound** on what the log says, and also keeps what the log cannot give back (the marks of use, the progress of
expiry, a reset no record has followed). The relay loads it and folds the log from `central_seq + 1` to the head
over it, and it ignores a file that fails any check below, or whose `log_id` is not the topic log's, or whose `central_seq` is above the log's head, and folds
the whole log instead; a file that is ahead of the log is also removed (and the removal made durable), with a Warn.

The relay writes version 2 and reads versions 1 and 2. Version 1 is version 2 without `last_used`; each of its
streams is read with `last_used` equal to its `last_seen`. A relay that knows only version 1 meets a `version`
byte of 2, ignores the file as it does any file whose version it does not know, and folds the whole log.

```
file   = "QRCK" | version(1) | log_id(16) | uvarint(central_seq) | varint(incomplete_at)
         | uvarint(streams) | stream*streams | crc32c(4)
stream = uvarint(len(principal)) | principal | stream_id(16) | uvarint(hwm) | uvarint(last_central)
         | varint(last_seen) | uvarint(gaps_total) | uvarint(gaps) | gap*gaps
         | uvarint(resets) | varint(last_reset_at) | varint(last_used)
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
| `last_used` | When a request last named the stream, Unix seconds, even a request that stored nothing, such as a retry of records already stored. The relay evicts and expires streams by it (decisions 14 and 44). A time later than the relay's clock when it loads the file is read as that clock. Not in version 1 |

Streams are in strictly ascending order of principal, then stream ID, compared as bytes; a stream appears once.
The smallest file, for an all-zero log ID and no streams, is 28 bytes:
`51 52 43 4b 02 00×16 00 00 00 e5 15 d9 f2`.

## Changes

| Date | Change |
|---|---|
| 2026-11-13 | Wire version 1, envelope version 1 and checkpoint version 1 specified and frozen |
| 2026-11-13 | `GET /v1/topics/{topic}/consumers` specified. JSON request bodies are decoded more strictly: a name given twice, or in another case, is now 400 (decision 78). `Relay-Next-Pin` may carry the relay's present key on a connection made before the relay moved to it (decision 69) |
| 2026-11-13 | `POST /v1/enrol` and `POST /v1/keys/rotate` specified, with the `Relay-Next-Pin` header and the codes `enrol_refused` and `rate_limited`, which version 1 allows to be added. Version 1 of the enrolment token, the key file, the bindings file and the access file specified and frozen |
| 2026-11-13 | Text only, no byte changed: `resets` counts every fall in a stream's sequence, whatever caused it (owner's sign-off after phase 2) |
| 2026-11-13 | Phase 3. Codes added: `unknown_route`, `method_not_allowed`. `Retry-After` values, the order of checks, and the rule for a status outside the table stated |
| 2026-11-13 | Phase 4. Reading and Consumers specified: the read parameters, the JSON bodies, the `Relay-Lease` header. Code added: `consumer_ahead` |
| 2026-11-13 | Phase 5. Streams and reset specified: `?id=`, `last_sum`, the reset body and its refusals |
| 2026-11-14 | Code added: 503 `consumers_full`, for a topic at its limit of consumer names (decision 83, F47; entered in the status table by `d5e9bd0`, and in this table on 2026-12-02) |
| 2026-11-16 | Code added: 408 `request_timeout`, for a body that did not arrive before the relay's read timeout, which a client retries (entered in the status table by `d056405`, and in this table on 2026-12-02) |
| 2026-11-17 | Checkpoint version 2 (owner's approval of A1-17): each stream ends with `last_used`, the time a request last named it, so that a stream retried only with records already stored keeps its place after a restart. Version 1 files are still read, with `last_used` equal to `last_seen`; a relay that knows only version 1 ignores a version 2 file and folds the log. Only the checkpoint file changed; the wire, envelope and the other files are as they were |
| 2026-11-17 | Text only, no byte changed (owner's approval of A1-11): `POST /v1/keys/rotate` from a key that is retiring or has retired, and a rotation secret redeemed at `POST /v1/enrol` by the key it retires or after that key expired, are 403 `enrol_refused`; a code and status already in the table |
| 2026-11-18 | Text only, no byte changed (owner's approval of A6-13): a client refuses an enrolment token of another version with `not an enrolment token: version N, want 1` instead of the bare refusal |
| 2026-11-18 | Text only, no byte changed (owner's approval of A6-16): over HTTP/1.1 a body refused by its declared length is answered 413 and the connection closed, so a client still sending may see a write error or a reset and no status; it should treat that as a probable 413, and can send `Expect: 100-continue` or use HTTP/2 to get the status |
| 2026-11-18 | Text only, no byte changed (owner's approval of A6-17): a rotation secret redeemed at `POST /v1/enrol` while the key it would retire is already retiring is 403 `enrol_refused` and is not spent, as it already was for a key that had expired; a code and status already in the table |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-1): a caller with no principal, which reaches only `POST /v1/enrol`, is no longer bound by `limits.per_principal`, which all such callers shared; the enrolment rate limits and the relay's own limit bound them, so `POST /v1/enrol` no longer answers 429 `principal_busy`; a code and status already in the table |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-4): `DELETE …/consumers/{name}` of a protected consumer, or one whose file the relay cannot read, needs the `protect` grant as well as `consume` and is 403 `forbidden` without it (before, `consume` alone deleted it and its protection ended); a code and status already in the table. Deleting an unprotected consumer is as it was |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-5): 503 `consumers_full` is also answered to a new consumer name, by register or lease, when the caller's `consume` grant already covers `limits.consumers_per_principal` names on the topic (256 by default; deleted names included); a grant of `*` is exempt and bounded by the topic's limit only. A code and status already in the table; its `Retry-After` is as it was |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-7): a take of a consumer lease is 503 `busy` with `Retry-After: 1` when the relay already holds `limits.leases` leases in all (1024 by default, or a quarter of the process's descriptor limit if lower), where a relay out of descriptors answered 500 `storage`; a renewal is never refused. A code and status already in the table |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-8): the bindings file is read like any other when an older copy has replaced it, so keys revoked and tokens redeemed since the copy was made are in force again; stated, not changed |
| 2026-11-18 | Text only, no byte changed (owner's approval of A3-13): the Go client never leaves `limit` absent, sending 262,144 when its caller names none, and refuses an answer of more records than it asked for; a relay at its default answers as before, and one configured above 262,144 records a read is cut to it |
| 2026-11-24 | `GET …/stat` gains the optional members `flush_failing`, `disk_full`, `buffered_records` and `last_flush_ok` (owner's approval of A5-3), each omitted when false or zero and `last_flush_ok` also omitted on a topic that is neither: the answer of a healthy topic is the bytes it was, and a client that does not know them ignores them (decision 56) |
| 2026-11-24 | `GET …/consumers` gains the optional members `behind_first` and `stale` of a consumer, and `GET …/stat` the optional members `stale_consumers` and `dropped_segments` (owner's approval of A5-5), each omitted when false, empty or zero: the answer with none of them set is the bytes it was, and a client that does not know them ignores them (decision 56). `lag` and `protected` mean what they meant |
| 2026-11-24 | `GET …/stat` gains the optional members `evicted` and `expired` (owner's approval of A5-8), each omitted when zero: the answer with neither set is the bytes it was, and a client that does not know them ignores them (decision 56) |
| 2026-11-24 | `GET …/stat` gains the optional members `checkpoint_failing` and `checkpoint_age` (owner's approval of A5-18), each omitted when false or zero, and `checkpoint_age` sent only with `checkpoint_failing`: the answer with neither set is the bytes it was, and a client that does not know them ignores them (decision 56). The checkpoint file and the other routes are as they were |
| 2026-11-24 | `GET …/stat` gains the optional member `reopens` (owner's approval of A5-11), omitted when zero: the answer of a topic whose log never failed is the bytes it was, and a client that does not know it ignores it (decision 56). The 503 `reopening` of a log that is absent is as it was |
| 2026-11-24 | `GET …/stat` gains the optional member `holes_unknown` (owner's approval of A5-25), omitted when false: the answer of a topic with no such read is the bytes it was, and a client that does not know it ignores it (decision 56). The 416 `gap` answer and its `from` and `to` are as they were |
| 2026-11-28 | Text only, no byte changed (owner's approval of L2-52): a key is looked up when a request is admitted and not again, so a request admitted before a revocation completes is not cut, for up to `read_timeout` (an upload, 2 minutes by default) or `wait` (a long poll, 30 seconds by default); a request that starts after it is refused with 401; a request made under a lease and admitted before it (a poll, a commit, a renewal) renews the lease when it ends, so the lease lasts until the last such request ends and `limits.lease` more; stated, not changed |
| 2026-11-28 | Text only, no byte changed (L2-57, `6ee872d`; entered in this table on 2026-12-02): the old key of a rotation stops working at a whole second, rounded down, between one second less than the grace and the grace after the rotation is redeemed |
| 2026-11-28 | Text only, no byte changed (`1ae019c`; entered in this table on 2026-12-02): a connection that sends nothing, or never finishes its headers, is closed at the shorter of `limits.header_timeout` and `limits.auth_timeout` |
| 2026-11-30 | The enrolment token's `addr` accepts a bracketed host only if it is an IPv6 address, so that a token never names an address that cannot be dialled (L2F-1, `193815f`; entered in this table on 2026-12-02) |
| 2026-12-02 | Text only, no byte changed (owner's approval of the check of the documents against the code): the take of a lease and the register of a consumer need a JSON object as the body (`{}` is enough; no body is 400 `malformed`), as they did; `max_bytes` counts 30 bytes of room for each record's varints, so an answer can stop a little earlier than the text said; the header limit is looser than 16 KiB over HTTP/1.1, by `net/http`'s own slack; a checkpoint whose `central_seq` is above the log's head is ignored and removed; `holes_unknown` is also cleared by a reopening of the log; a lease release without its header is 400 before 403; a rotation is also 429 `principal_busy` when the bindings file is full; the access file and the JSON control bodies have no golden bytes |
| 2026-12-02 | Text only, no byte changed (a check of the documents against the code): `tokens[].hash` is written as 64 lowercase hex digits; the reader checks only that it is 64 bytes long and compares it as written, so a token with any other 64-byte hash loads and can never be redeemed |
| 2026-12-03 | Text only, no byte changed (owner's approval of W5-N1): the action for 408 `request_timeout` is to halve a batch of more than one record and send it again, as for a request that timed out at the client; a single record is retried with backoff, as before |
| 2026-12-03 | Text only, no byte changed (owner's approval of A1d-S2): `POST /v1/enrol` and `POST /v1/keys/rotate` answer 503 `busy` with `Retry-After: 1` when the relay cannot change its key bindings because their file's lock is held past its wait (5 seconds) or the file cannot be read, where they answered 500 `storage`; nothing is bound and no token is spent or issued, as for every other 503 `busy`. A code and status already in the table |
| 2026-12-03 | Text only, no byte changed (owner's approval of A1d-S3): `GET …/head`, `GET …/stat`, `GET …/offset` and `GET …/consumers` answer 503 `busy` with `Retry-After: 1` when the topic's figures cannot be read in 250 ms (a stalled disk holds the log's lock), and at once while a read that was answered so still waits, where they waited for the disk however long it took; a client that goes away no longer holds a request slot while it waits. A code and status already in the table |
