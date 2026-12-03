# Format compatibility: every artifact whose bytes outlive the process or cross a version boundary

*A point-in-time record of pass A6 of the stage 2 audit ([../passes/a6-format-compatibility.md](../passes/a6-format-compatibility.md) is the
pass record; this is the reference it produced). The inventory and the skew runs examined the tree at `b171f8f`; the fixes the pass
made then landed on `main` and this file describes them at HEAD `b703eef`. Where a row says what a test pins, it says whether that
was true at `b171f8f` and what the fixes changed. Line numbers are those of HEAD, re-read for this record. The old release in every
skew experiment is `v0.1.0`; the inventory also compared against `v0.1.5` where it says so.*

Update 2026-11-18: the owner answered the held items of pass A6 on 2026-11-18, and all were applied (A6-5, A6-6, A6-9, A6-13, A6-14, A6-16, A6-17, A6-18, and A6-21, which the fixes raised in passing); the applied fixes, the commits and anything still open are in the ledger, ../decisions/stage2-owner-decisions.md. The tables below are as of the audit and are not revised; where a row or a note says that a held item is not applied, it is no longer so. The rows describe the tree as of the audit, before those fixes.

Labels: **verified** (run, or the exact lines read, by the party named), **reported** (a lens, a fix-skeptic or a document says it;
the source is named), **inferred** (constructed; the basis is given). Unless a claim says otherwise it is *reported* from the lens
that produced it: five lenses ran (A6-inventory-a, A6-inventory-b, A6-skew-a, A6-skew-b, A6-skew-c; the inventory was split in two by
what it covers) and all five returned. What the writer of this record checked is listed in section 9.

## 1. Result

**No stored or wire format was found that one version writes and the other reads wrongly and silently.** The old release (`v0.1.0`) and
HEAD pin the same quill (`v0.2.1`), carry the same wire version (1) and the same envelope version (1), and every cell of the
client-by-relay matrix, every upgrade-and-downgrade over one root and every kill-and-restart under the other version gave equal
results apart from the deliberate differences listed in section 6 (reported, lenses skew-a, skew-b and skew-c; each experiment is
summarised in section 5). A differential test of 215,000 mutated inputs through the five wire decoders against an independent
Python reference written from `docs/protocol.md` found no accept/reject disagreement (reported, lens inventory-a). What the pass did
find is in two groups, and neither is a wrong decode:

- **Formats nothing pinned by value.** Twelve error-code spellings, the member names of seven JSON bodies, the two custom header
  names, the `RecordSum` algorithm, every length and count prefix of 128 and above, the 4096-entry and eight-key limits, the absent
  `retires` of an operator token, the configuration file's names, the text of `stat`, `streams`, `consumers` and revoke, and the
  numbers of the exit statuses could each be changed with the whole suite green (mutation, reported, A6-1, A6-2, A6-3, A6-4, A6-8,
  A6-10, A6-11, A6-12). Eight fixes pin them; each fix-skeptic re-ran the mutants against the fixed tree (section 4).
- **Behaviours at the boundary that are accepted or undocumented.** A bindings file with no `version` member loads as version 1
  (A6-9); a commit body naming both `next` and `time` is accepted when `next` is 0 (A6-6); an ack or read response of an unknown
  wire version is retried until the caller's context ends (A6-5); a rotation secret that the old relay issued to a key already in
  grace is redeemed by the new relay and binds a key with no expiry (A6-17); going back to an older relay undoes a stream reset that
  no record has yet followed (A6-14). These are held for the owner or open; section 7 lists them.

The upgrade order can be stated in part (section 7): the relay's configuration has an order that is now in the user guide
(`docs/userguide.md:363-396`, fix `55c7b6f`); the wire and the stored envelope place no order on relay and clients in the
experiments run; one thing must be avoided during an upgrade (a rotation secret in flight, A6-17); and going back costs a
checkpoint-v2 rebuild whose full cost is only partly documented (A6-14, open).

**What was not done.** Nothing ran on a Linux host or in a container (none exists in this wave); every run is darwin/arm64 on
loopback with no root and no fault injection, so a power loss, a kernel crash and platform-specific fsync behaviour are untested here.
No quill newer than the pinned one exists (the sibling checkout has no commit after `v0.2.1`), so "newer quill" was simulated.
Section 8 lists everything not covered.

## 2. How to read the ledger

Each artifact has the fields the audit prompt asks for ([audit-prompt.md](../../design/audit-prompt.md), lens `A6-inventory-and-pins`):

- **Carries a version**: whether the bytes say which layout they are.
- **Unknown version refused**: what a reader does with a version it does not know, and whether that is loud.
- **Silent wrong accept**: a change that would decode as a wrong value and be accepted.
- **Blast radius**: what one bad artifact costs.
- **Mixed versions normal**: whether two builds meet this artifact in routine operation. For a relay with many clients upgraded at
  different times, the wire is always "yes".
- **Golden pins**: the test that holds the bytes by a pasted literal, and what changed since.
- **Mutations**: the mutants tried in a scratch copy of `b171f8f` and the result. *Tier 1* means `./envelope` and `./internal/wire`
  only; *tier 2* means also `./server ./client ./cmd/...` (and `./ship`, `./internal/streams`, `./internal/config` for some). A
  mutant that *survived* passed the suites named; one that was *killed* failed one of them. Mutant ids are the lens's own and the two
  inventory lenses reuse the same letters, so an id is meaningful only inside its row. One early tier-2 "kill" (checkpoint `MaxGaps`
  32) was a load flake and was re-run by hand: it survived.

Findings are cited as text (A6-3). Index of the 20 artifacts, with the findings that touch each and whether a hand-written literal
holds its bytes at HEAD:

| # | Artifact | Version carried | Unknown refused loudly | Held by a literal at HEAD | Findings |
|---|---|---|---|---|---|
| 1 | Stored envelope | yes (byte `01`) | yes | yes (two goldens, long principal added) | A6-4 |
| 2 | Append request | yes (byte `01`) | yes, as a permanent 400 with no distinct code | yes (length prefixes of 128 and above added) | A6-4 |
| 3 | Append ack | yes | client retries it, cause hidden | yes | A6-5 |
| 4 | Record frames | yes | client retries it, cause hidden | yes | A6-5 |
| 5 | Error body and codes | yes (`"version":1`) | body ignored, status decides | yes, all 22 codes | A6-1 |
| 6 | Checkpoint file | yes (v2, v1 still read) | yes, file ignored and log folded | yes (counts of 128 and the gap limit added) | A6-4, A6-14 |
| 7 | JSON control bodies | by the `/v1` path | strict requests | yes, every member of every body | A6-2, A6-6 |
| 8 | Routes, statuses, headers | by the `/v1` path | 404 `unknown_route` | yes, both header names | A6-2 |
| 9 | `last_sum` (`RecordSum`) | no | n/a | yes, two known answers | A6-3 |
| 10 | Shipper's stream ID | no | log id not 32 hex refused | by `ship/ship_test.go` | none |
| 11 | quill formats at `v0.2.1` | yes (`quill/1`) | yes, relay refuses to start | quill's own goldens | none |
| 12 | Bindings file | yes | present unknown: yes; absent: no | yes (operator token and the limits added) | A6-9, A6-12, A6-17 |
| 13 | Key file | yes | yes | yes | none |
| 14 | Enrolment token | prefix `qre1_` | yes, not named as a version | yes | A6-13 |
| 15 | Access file | yes | yes | no golden; fixtures | none |
| 16 | Daemon configuration | no | n/a (unknown member refused) | names by a literal list | A6-7, A6-8, A6-19 |
| 17 | The pin as a key name | no | n/a | in the token, key file and bindings goldens | none |
| 18 | CLI text other than records | no | n/a | partly (stat, streams, consumers, revoke) | A6-11, A6-18 |
| 19 | CLI record output (`read`, `tail`) | no | n/a | yes (text and `-json`, `time` included) | A6-11 |
| 20 | Exit statuses | no | n/a | yes, by number | A6-10 |

## 3. The ledger

### 3.1 Part a: stored and wire bytes (lens A6-inventory-a)

**1. Stored envelope** (the quill record's payload; `envelope/`).
- Carries a version: yes, byte `01` (`envelope/envelope.go:19`).
- Unknown version refused: yes, `envelope.ErrVersion`. The relay refuses to start for the whole topic on a record past the checkpoint
  it cannot read (`server/rebuild.go:108`, verified by the lens); the client's `Reader` stops permanently at it
  (`client/reader.go:144`).
- Silent wrong accept: none found in version 1. The decoder is canonical (215,000-input differential, 0 disagreements). A change of
  width for principals of 128 to 200 bytes would have been accepted by the tests at `b171f8f` (mutant E6 survived); A6-4 closed that.
- Blast radius: a topic log forever (stored data outlives binaries). A newer envelope met after a rollback stops relay start for every
  topic.
- Mixed versions normal: yes for readers (a relay writes, any client version reads); only the relay writes.
- Golden pins: `internal/envelope` golden x2 (typical; smallest with source time -1), the frames golden in `internal/wire`, and a hand
  decode of a real stored segment (the lens ran a relay in a scratch copy, decoded a quill segment by hand with its own varint and
  CRC-32 code, and found the payload equal to the example in `docs/protocol.md`; verified). Since: `TestGoldenEnvelopeLongPrincipal`
  (`envelope/envelope_test.go:60`, A6-4).
- Mutations: E1 sequence/time order, E2 version, E3 stream id before principal, E4 source time as uvarint, E5 `MaxStreamSeq`, E7
  sequence zigzag all killed at tier 1; E8 `MaxName` 255 killed at tier 2 (by the docs-sync test); **E6 principal length as one byte
  survived the full suite**. After A6-4 the fix-skeptic's re-run killed it.

**2. Append request.**
- Version: yes, byte `01` (`internal/wire/append.go:37`). Unknown: `DecodeAppendRequest` returns `ErrVersion`
  (`internal/wire/append.go:58-59`), answered 400 `malformed`; permanent, and there is no distinct code.
- Silent wrong accept: none found (215,000-input differential; `first + count` overflow is refused).
- Blast radius: one request; retry is the client's. Mixed versions normal: yes (any client version posts to any relay).
- Pins: `TestGoldenAppendRequest` (one multi-byte value only, the source time). Since: `TestGoldenLengthsOf128AndMore`
  (`internal/wire/golden_test.go:130`) and `TestGoldenCountsOf128` (`:164`).
- Mutations: A1 first/count swap, A2 length before time, A3 source time as uvarint, A4 id after first, A5 version 2 killed at tier 1;
  A6 count as one byte and A7 payload length as one byte were killed at tier 2 only, by size and status-table tests, not by a golden.

**3. Append ack.**
- Version: yes, byte `01` (`internal/wire/append.go:134`). Unknown: the client turns `DecodeAck`'s `ErrVersion` into `unusable(err)`
  (`client/client.go:431-438`) and retries it until the context ends, with the cause hidden (observed by the lens: 11 requests in 3 s;
  A6-5).
- Silent wrong accept: none found; the client also checks the counts against its request (`client/client.go:434-436`).
- Blast radius: one batch, and a blocked producer. Mixed versions normal: yes.
- Pins: `TestGoldenAck` (`01 02 01 03 e8 07 e9 07 2a`, hand-decoded by the lens). Mutations: K1 duplicate/gap swap, K2 first/last
  swap, K3 mark zigzag, all killed at tier 1.

**4. Record frames (a read response).**
- Version: yes, byte `01` (`internal/wire/frames.go:36`). Unknown: `wire.ErrVersion` (`frames.go:53-54`) is retried until the context
  ends (observed). An envelope of an unknown version inside a frame is permanent (A6-5).
- Silent wrong accept: none found; ascending-from-1 and the exact count are enforced. Blast radius: one read, a stuck reader. Mixed
  versions normal: yes.
- Pins: `TestGoldenFrames` (two frames, hand-decoded: 37 and 21 byte envelopes). Mutations: F1 sequence/time swap, F2 time uvarint
  killed at tier 1; F3 count as one byte and F4 envelope length as one byte killed at tier 2 only (not by a golden).

**5. Error body and codes** (`internal/wire/errorbody.go:23-44`, 22 codes).
- Version: yes, `"version":1` in the JSON; `DecodeError` refuses another version (`errorbody.go:82-83`). The body is then ignored and the
  status decides (documented); a code over 64 bytes is refused.
- Silent wrong accept: at `b171f8f` a renamed code string was accepted by every test for 12 codes (mutants X3, X4, B6 survived).
  `lease_lost` and `lease_held` drive `errors.Is` in the client (`client/client.go:132`) and `client/consumer.go:125` stops its renewal
  loop on `ErrLeaseLost` (A6-1). The retry decision itself is by status.
- Blast radius: every client that matches the code. Mixed versions normal: yes.
- Pins at `b171f8f`: `TestGoldenErrorBody` (`gap`, `lease_held` only), `TestStatusTableRowByRow` (append route, by constant) and a few
  literals (`unknown_topic`, `principal_busy`). Since: `TestErrorCodeSpellingsAreFrozen` (`internal/wire/errorbody_test.go:40`),
  all 22 spellings and statuses as hand-typed literals, cross-checked against the status table of `docs/protocol.md` (A6-1).
- Mutations at `b171f8f`: B1 code name, B2 field order, B3 `expires`, B4 `from`, B5 `message` killed at tier 1; B6 `lease_lost`
  survived tier 2; X1 (20 codes) killed by enrol and reload literals; X2 (14 codes) killed by `unknown_topic` and `principal_busy`
  literals; **X3 (5 codes) and X4 (7 codes) survived**; B7 to B25 (individual renames) survived at tier 1 only. The A6-1 fix-skeptic
  renamed each of the 22 constants one at a time on the fixed tree: 22 of 22 killed.

**6. Checkpoint file** (`<root>/.relay/<topic>.checkpoint`).
- Version: yes, `QRCK` then version byte 2; version 1 is still read (`internal/wire/checkpoint.go:25-27`, `:136-137`).
- Unknown refused: version 3 and any unknown version give `ErrVersion`, the file is ignored and the log is folded whole (verified for
  version 2 against the `v0.1.5` tree); a bad magic or CRC likewise.
- Silent wrong accept: none found. A version 1 file assembled byte by byte (three streams, one the log does not hold) was loaded at HEAD
  with no warning, the file's table used, `last_used` equal to `last_seen`, and the file rewritten as version 2 on close (verified by
  a scratch server test; the existing test `server/dupuse_test.go:80-115` derives its version 1 file from the encoder's own output).
- Blast radius: a longer start (a full fold) only; the file is a lower bound. Mixed versions normal: yes across a relay upgrade or a
  rollback (versions 1 and 2 both occur).
- Pins: `TestGoldenCheckpoint` (two streams, and empty), `TestGoldenCheckpointVersion1IsStillRead` (hand-built version 1 file,
  byte-identical to real `v0.1.5` output, crc `4b341033`; verified), the prefix and trailing-byte test. Since:
  `TestGoldenCheckpointLongPrincipalAndTheGapLimit` (`internal/wire/golden_test.go:254`) and `TestGoldenCheckpointOf128Streams`
  (`:288`), with the 16-gap limit (`internal/wire/checkpoint.go:34`) pinned (A6-4).
- Mutations: C1 mark/last-central swap, C3 `last_used` uvarint, C4 CRC IEEE, C5 CRC little-endian, C6 magic, C7 version 3, C8 field
  order, C9 version 1 `last_used` 0, C10 resets zigzag, C11 gap from/to swap, C13 central/incomplete order, C14 accepts version 3 all
  killed at tier 1; C2 `incomplete_at` as uvarint killed at tier 2 only (the golden has `incomplete_at` 0); **C12 `MaxGaps` 32
  survived the full suite**. What a rollback loses is in section 7 and A6-14.

**7. JSON control bodies** (lease, commit, offset, register, head, stat, topics, streams, reset, consumers, enrol, rotate).
- Version: no member; versioned by the `/v1` path (documented). Requests are strict: an unknown member is a permanent 400, so a newer
  client's new field is refused by an older relay; answers are read leniently (`client/client.go:371`).
- Silent wrong accept: `{"next":0,"time":N}` is accepted as a time seek (`server/lease.go:255`, verified; A6-6, held). Floats,
  exponents, `-0`, leading zeros, case variants, duplicate members, a BOM, trailing text and invalid surrogates are refused with
  `ErrMalformed`; `null` for a scalar is accepted as absent (verified by a scratch test of `DecodeControl`).
- Blast radius: one request. Mixed versions normal: yes.
- Pins at `b171f8f`: `TestControlBodies` (lease, commit, offset, register, head, stat, topics, streams); none for reset, rotate, enrol,
  consumers list. Since: `TestControlBodiesNamedByTheProtocol` (`internal/wire/control_test.go:96`) pins every member of every
  control body (A6-2).
- Mutations at `b171f8f`: J1 `ttl_ms`, J2 `token`, J10 `head`, J15 `next`, J16 `release`, J17 `dedup_incomplete` killed at tier 1; J7
  `reason`, J14 `to` killed at tier 2; **J5 `principal`, J11 `secret`, J12 rotate `expires`, J13 `lag` and JX1 (`was`, `grace_s`,
  `consumers`, `last_reset_at`, `last_sum`, `resets` together) survived**. The A6-2 fix-skeptic's 14 renames on the fixed tree were
  all killed.

**8. Routes, status codes and headers** (`Relay-Lease`, `Relay-Next-Pin`, `Retry-After`, `Allow`, `Connection: close`, `Content-Type`).
- Version: the path version `/v1`. Unknown route: 404 `unknown_route`. Every status/code pair in the `refuse(...)` calls of
  `server/*.go` (about 50 sites) is a row of the table in `docs/protocol.md`, and the table has no row the code cannot produce (read,
  lens); every 503 sets `Retry-After`.
- Silent wrong accept: at `b171f8f` a renamed `Relay-Lease` or `Relay-Next-Pin` was accepted by every test (H1, H2 survived).
- Blast radius: every lease client; every client following a pin change. Mixed versions normal: yes.
- Pins: `TestStatusTableRowByRow` (append route) and per-route tests; no literal header-name test at `b171f8f`. Since:
  `TestHeaderNames` (`internal/wire/control_test.go:126`, A6-2) pins `internal/wire/control.go:20` and `:169`.
- Mutations: R1 to R7 (the routes), S1 `not_rewound` 409, S2 `gap` 416, S3 `consumer_ahead` 409, H5 ack `Content-Type`, H6
  `Retry-After` name, N1 `Connection: close` on 401: all killed at tier 2; **H1 `Relay-Lease` name and H2 `Relay-Next-Pin` name
  survived**.

**9. The `last_sum` check** (`RecordSum`, `internal/wire/control.go:126-130`: CRC-32C of the source time as eight big-endian bytes,
then the payload).
- Version: none. A different algorithm would make every shipper report "rewound" and stop. Shippers and relays upgrade separately, so
  mixed versions are normal.
- Silent wrong accept: the polynomial or the byte order could change unnoticed at `b171f8f` (H3, H4 survived tier 2; `ship` was not
  re-run with them, inferred to survive because `ship/ship.go:220` and the relay (`server/read.go:299`) call the same function).
  The code agrees with `docs/protocol.md` on independent vectors `71947b67` and `48674bc7` (an independent CRC-32C in Python).
- Pin since: `TestRecordSumKnownAnswers` (`internal/wire/control_test.go:35`, A6-3). The fix-skeptic recomputed both literals with its
  own CRC-32C and mutated `RecordSum` six ways (little-endian time, IEEE polynomial, payload first, time dropped, payload dropped, time
  truncated to 32 bits); all six fail the new test (the little-endian one only on the `hello` row, because -1 is eight `ff` bytes either way).

**10. The stream ID a shipper derives** (the edge log's quill ID, hex-decoded to 16 bytes).
- No version; a derivation. A log id that is not 32 hex digits is refused (`ship` and `server/rebuild.go`). Pinned by
  `ship/ship_test.go:42` (stream ID equals `edge.ID()`); not mutated (the test compares to the log's own id, so a re-derivation fails
  it, inferred).
- Silent wrong accept (inferred, not tested): two copies of one edge directory shipping under one key would share a stream and
  dedupe each other, mitigated by the `last_sum` rewind check (decision 9) and not documented as a clone hazard. The stream id of a
  log is the same under both versions (skew-a E3, verified).

**11. quill formats at `v0.2.1`** (`quill.format` `quill/1 <id>`, frames, `quill.tail`, `quill.policy`, `consumers/<name>`).
- Version: yes. A newer format is `ErrFutureVersion` and the relay refuses to start naming it (verified by a scratch test; skew-c E6
  repeats it with both shippers and both relayd builds). Not mentioned in any relay document (inventory-a).
- The relay's name rule (`internal/codec/codec.go` `ValidName`) equals quill's `validName` (read; no test compares them, and a mismatch
  would be loud: `quill.ErrInvalidName` is mapped to 400, `server/http.go:273`).
- Mixed versions: no, one quill version is pinned in `go.mod`. Pins: none in the relay for quill's bytes (quill's own goldens,
  reported by quill's format document); the relay pins only its payload. Not mutated (quill is read-only).
- The relay's own on-disk layout, listed by a scratch run: `.relay/<topic>.checkpoint`, `<topic>/0000000000.log`, `quill.format`,
  `quill.policy`, `quill.tail`, `quill.lock`, `consumers/<name>`, `consumers/<name>.lock`.

### 3.2 Part b: files, tokens, text and numbers (lens A6-inventory-b)

**12. Bindings file** (`<root>/.relay/bindings`, with `bindings.lock`).
- Version: yes, top-level `"version": 1` (`internal/keys/file.go:27`, shared with the key file).
- Unknown refused: for a present unknown version, yes: version 2 gives a start refusal and a runtime 503 `busy` (verified). **For an
  absent version, no**: `load()` pre-fills `Version: FileVersion` before the strict decode (`internal/keys/store.go:172`; `check()` at
  `:217-221`), so `{}` loads as an empty file and every client gets 401, not 503 (verified by inventory-b end to end against the daemon; both skeptics of A6-9 reproduced the store level and read the 401
  mapping at `server/keys.go:147-150`, and neither ran the daemon). The key file (`internal/keys/file.go:86`) and the access file (`server/access.go:73`) refuse an absent version.
- Silent wrong accept: no range on `expires` or `at` (milliseconds for seconds is accepted as a far-future time); a token hash of 64
  non-hex characters, or upper-case, is accepted and never redeems; upper-case key hex is accepted and rewritten lower-case.
- Blast radius: every principal's authentication on that relay (503 for an unreadable file, 401 for `{}`). Mixed versions normal:
  partly (the daemon and the operator CLI share the file on one host and may differ for a while; both refuse an unknown member, so a
  newer writer's extra field would 503 an older relay).
- Pins: `TestGoldenBindingsFile` (pasted `goldenBindings` read and written back; an empty file written); the golden holds only a
  rotation token. Since: `TestAnOperatorTokenIsWrittenWithoutRetires` (`internal/keys/limits_test.go:73`), and the limits
  `MaxEntries = 4096` (`internal/keys/store.go:33`) and `MaxKeysPerPrincipal = 8` (`:38`) pinned by number
  (`TestTheFileHoldsFourThousandNinetySixEntries` `:43`, `TestAPrincipalHoldsEightKeys` `:20`, A6-12).
- Mutations (16): B1 at/by swap, B2 `expires` omitempty, B3 `rotated_from` rename, B5 tokens first, B6 no trailing newline, B7 hash
  rename, B10 `maxBy`, B12 `MaxPins`, B13 `StateDir`, B14 `MaxFile` 4 MiB, B15 file name, K7 version 2 killed; **B4 `retires`
  omitempty, B8 `MaxEntries` 4097, B9 `MaxKeysPerPrincipal` 9 survived**; B11 `DefaultGrace` 25h survives `internal/keys` and is
  killed only by the configuration doc test. The golden failure text printed got and want only; since A6-8 it ends with the
  frozen-format sentence.

**13. Key file** (a client's or the relay's; with `.lock`, `.new`, `.tmp*` siblings).
- Version: yes. Unknown: `version 2, want 1`, an unknown member and a mode over 0600 are all refused, with the same text from the
  `v0.1.5` and HEAD binaries (verified).
- Silent wrong accept: `relay` is not validated at `Load` (`Dial` does); `pins: []` loads (`Dial` refuses); upper-case pin hex is
  accepted and rewritten lower-case.
- Blast radius: one client identity and every program that shares the file. Mixed versions normal: yes: programs on one host share
  a key file and the client library rewrites it on a pin change or a rotation, so old and new binaries can both write it; strict
  decode makes any added member a version bump.
- Pins: `TestGoldenKeyFile` (client and relay forms, encode and `Load`). Mutations: K5 name, K6 reorder, K7 `FileVersion`, K8 tab
  indent, K9 `pins` omitempty, M1 `ID.String` upper-case, B12 `MaxPins`: all 7 killed.

**14. Enrolment token** (`qre1_` and 82 raw bytes: pin 32, secret 32, address).
- Version: the prefix `qre1_` (`internal/keys/file.go:303-304`). Unknown: a prefix `qre<N>_` with N of one to four digits, no leading zero and not 1 gives `not an enrolment token: version N, want 1`
  (`otherVersion` and `ParseToken` in `file.go`; A6-13, applied in 5e9f34e); any other string gives `not an enrolment token`. Before 5e9f34e
  every other prefix gave the bare words, with no mention of a version, and the line numbers cited then (`file.go:303-304`, `:317-320`) have moved.
- Silent wrong accept: pin and secret are both 32 bytes, so a swapped order would parse and fail later at the pin check; the
  re-encode check makes the string canonical; the address is validated by `ValidAddr`.
- Blast radius: one enrolment right, once, for an hour by default. Mixed versions normal: yes (issued by the relay host's CLI,
  redeemed by whatever client build the user runs).
- Pins: `TestGoldenToken` (pasted string equal to `docs/protocol.md`, hand-decoded with an independent Python script: pin
  `0102..1f20`, secret `a0a1..bebf`, SHA-256(secret) `00e98867...9227`; verified). Mutations: K1 pin/secret swap (killed by two
  tests), K2 prefix, K3 base64 alphabet, K4 upper-case hash: all 4 killed.

**15. Access file** (the operator's JSON, version 1).
- Version: yes. Unknown: version 2, absent and `1.0` are refused (24 forms run through `LoadRules`); a failed reload keeps the rules
  in force, a start refuses. Duplicate member and principal, another-case member, unknown member at both levels, a trailing value, a
  string for `protect`, empty and `**` consumer patterns, empty and dotted topics and an upper-case principal are all refused;
  `{"version":1}`, `principals` null or `{}`, a null entry and a null list load and grant nothing (fail closed).
- Silent wrong accept: an unknown topic is not checked (accepted, harmless). Blast radius: every principal's authorisation; on a
  reload failure the rules in force stay. Mixed versions normal: yes (operator-owned, read by whichever daemon runs).
- Pins: **no golden** (the header of `docs/protocol.md` lists three golden files and none is for the access file, although it names
  the access file among the frozen version-1 files; protocol.md lines 3-7); member names are held by behaviour fixtures in server
  tests. Mutations: A1 append/reset swap, A2 read/append swap, A3 `protect` rename, A4 version 2, A5 `principals` rename, A6 `consume`
  rename: all 6 killed (A5 slow, ten minutes of failing relay starts). skew-c ran 19 variants under `-check` of both builds: output
  and exit status byte-identical in 19 of 19.

**16. Daemon configuration** (JSON, strict).
- Version: **no member**. Unknown member, duplicate, other-case and trailing value are refused, so a new field is a refused start on
  the older daemon (`slot_wait` is new at HEAD; the older daemon says `unknown object member name "slot_wait" within "/limits"`).
  Durations are strings with units (a number is refused); a left-out or zero field takes the default.
- Silent wrong accept: three value classes that `v0.1.5` accepted are now refused, verified by running both builds: a
  `limits.wait` not shorter than `limits.write_timeout` (`server/http.go:135`, `server/server.go:285`), a `checkpoint_interval` under
  1ms, and a `listen` with no port (A1-22, A1-34, A1-33; skew-c E7 adds `limits.write_timeout` 20s under the default wait).
- Blast radius: daemon start; on `SIGHUP` the old settings stay and the failure is logged. Mixed versions normal: yes (a new binary
  reads an old operator file and an old binary reads a new one).
- Pins at `b171f8f`: none by name: the field names were held by the hand-written `full` fixture and by the generated
  `docs/reference.md`, both edited alongside the code. Renaming `stream_ttl` in code, fixture and regenerated reference passed the whole
  suite (A6-8; also reported by both of its skeptics). Since: `TestTheNamesOfTheFileAreFrozen` (`internal/config/config_test.go:414`),
  a hand-written sorted literal of all 44 names, and a reload test that ties the names the daemon reports at a reload to the file's
  fields (`cmd/quill-relayd/main_test.go:297`).
- Mutations: C1 two tags swapped, C2 `key_grace` rename, C3 `key`/`next_key` swap, C4 durations x1000 all killed by
  `TestEveryFieldOfTheFileIsUsed`, the defaults-in-docs test or the reference test; the single-sided renames die, the three-sided
  rename survived (A6-8).
- The upgrade order for this file is now written down (`docs/userguide.md:363-396`, A6-7). A reload that finds a changed restart-only
  setting the running file left out now says the default in force, not `0s` (`cmd/quill-relayd/main.go:270`, `:321-336`, A6-19).

**17. The pin as the name of a key** (`ID`, 64 lower-case hex of the Ed25519 public key; appears in the key file, the token,
`Relay-Next-Pin`, CLI arguments, logs and the `by` of a rotation).
- No version. Parsing is case-insensitive and normalised to lower-case; keys of small order are refused in every encoding
  (`smallOrderY`, read; the code's test derives the set from the curve and the lens did not re-run it: inferred correct). The `by` of
  a rotation is `rotation of <key>`, undocumented. Mixed versions normal: yes.
- Pins: the constants `goldenPin` and `goldenOther` inside the token, key-file and bindings goldens. Mutations: M1 upper-case
  `ID.String` killed by three goldens; K4 killed.

**18. CLI text other than record printing** (topics, append, stat, streams, consumers, commit, reset, enrol, rotate, keygen, enrol
issue/bind/revoke/list, version).
- No version; no document promises the shapes (`docs/reference.md` pins verbs and flags by regeneration). Mixed versions normal: yes
  (scripts run against whichever build is installed). `v0.1.5` and HEAD print identical output (md5) for `read`, `read -json`, `stat`,
  `streams`, `consumers` and `enrol list` (reported, inventory-b); skew-c found 31 of 41 cases byte-identical, the other 10 deliberate
  or state of the relay (section 6).
- Pins at `b171f8f`: partial `Contains`/`HasPrefix` assertions. 8 of 20 output-text mutants survived (J7 `bytes` label, J8 `hole`
  wording, J9 `gap A-B`, J10 `seen`, J11 `DAMAGED`, J19 revoke sentence, among them); J12 to J18 and J20 were killed. Since:
  `TestStatIsWrittenByHandWrittenLiterals`, `TestStreamsAreWrittenByHandWrittenLiterals`,
  `TestConsumersAreWrittenByHandWrittenLiterals` (`cmd/quill-relay/output_test.go:56`, `:77`, `:97`) and the full revoke sentence
  (A6-11). The formatting moved into `writeStats`, `streamLine` and `consumerLine` (`cmd/quill-relay/main.go:598`, `:629`, `:658`),
  byte-identical. The fix-skeptic's own set of 32 text mutants: 19 survived `main` and 16 of those 19 are killed on the fixed tree;
  three `enrol list` mutants still survive (section 8).
- A bad integer flag value prints the usage line only (`cmd/quill-relay/main.go:185-189` drops `fs.Parse`'s error): A6-18, held.

**19. CLI record output, text and `-json`** (`read`, `tail`).
- No version. Documented at `docs/reference.md:258-261`. Silent wrong accept at `b171f8f`: the `time` member and its format were
  unpinned (J2 `ts`, J5 RFC3339Nano survived); the payload/`payload_b64` rule and the ASCII escaping were pinned (J1, J3, J4, J6
  killed). Since: `TestRecordsAreWrittenByHandWrittenLiterals` (`cmd/quill-relay/output_test.go:29`) holds both forms, the `time`
  member included (A6-11). The RFC3339Nano mutant is equivalent in the record printer and in `enrol list` (the time there is a whole
  second, `time.Unix(sec,0)`) and is killed for `streams` only (fix-skeptic, verified).

**20. Exit statuses** (`quill-relay`, `quill-relayd` 0/1/2; `quill-ship` also 3 for a rewound edge log).
- No version. At `b171f8f` any renumbering was accepted by the tests (X1 to X5, 5 of 5 survived) because they compared to the named
  constants. The live tier pins `ship 3` end to end but is opt-in (`live/live_test.go:860`; reported by the A6-10 skeptic). Since:
  `TestExitStatusesAreTheNumbersDocumented` in each of the three `cmd/` packages and `TestRunExitsWithThreeForARestoredEdgeLog`
  (`cmd/quill-ship/exitstatus_test.go:27`, `:51`; A6-10). `exitRewound` is `cmd/quill-ship/main.go:39` and its use `:97`.

## 4. The pins: what each A6 fix holds, and the evidence that it fails without the thing it holds

Every fix is test-only except A6-19 (a logged value), A6-11 (formatting moved into three functions, output byte-identical) and A6-7
(a documentation section with a regex test). "Fails without the fix" for a test-only change means: the mutant of the production code
fails the new test and passes the old suite (fix-skeptic, verified by running, in scratch copies with their own `git init`).

| Fix | Commit | What it pins | Mutants that failed the new test | Same mutants on the tree without it |
|---|---|---|---|---|
| A6-1 | `04df542` | 22 error codes and their statuses, against the status table of `docs/protocol.md` | 22 of 22 single renames; the document row edited to another status or code | `lease_lost` to `lease_expired`: whole `go test ./...` green |
| A6-2 | `9aff744` | member names of `reset`, `rotate`, `enrol`, `consumers`, `streams` bodies; `Relay-Lease`, `Relay-Next-Pin` | 14 renames (`was`, `grace_s`, `expires`, `secret`, `principal`, `consumers`, `lag`, `resets`, `last_reset_at`, `last_sum`, `to`, `reason`, both headers) | six of them left `./internal/wire ./server ./client` green |
| A6-3 | `c37c83b` | `RecordSum` known answers `71947b67` and `48674bc7` | little-endian time (hello row only), IEEE polynomial, payload first, time dropped, payload dropped, time truncated to 32 bits | little-endian and IEEE left `./internal/wire ./server ./client ./ship` green |
| A6-4 | `e04e5e1` | length and count prefixes of 128 and above (envelope, append, frames, checkpoint) and the 16-gap limit | 11 mutants (envelope principal length, checkpoint principal length, stream count, frame count, record count, frame envelope length, payload length, `MaxGaps` 32 and 15, decode limit, encode limit) | 10 of 11 survived `./envelope ./internal/wire`; the three headline ones survived the whole suite |
| A6-8 | `ff8e85c` | the configuration's 44 names by a literal; the reload names; the frozen-format sentence in the key and reference goldens | `stream_ttl` renamed in code, fixture and regenerated reference: two tests red | the same rename left all four packages green |
| A6-10 | `8e7a4f7` | exit statuses by number in three programs; `quill-ship run` on a restored edge log exits 3 | `exitRewound` 4, `exitError` 3, `exitUsage` 64, `exitOK` 5 in each program as applicable, and `fail()` returning `exitError` for a rewound edge | `exitRewound` 4 left `./cmd/quill-ship` green |
| A6-11 | `c392df2` | record text and `-json`, `stat`, `streams`, `consumers`, the revoke sentence | 16 of the 19 mutants that survived on `main` | 19 survived the whole `cmd` suite |
| A6-12 | `4824c18` | eight keys per principal, 4096 entries, operator token without `retires` | `MaxKeysPerPrincipal` 7 and 9, `MaxEntries` 4095 and 4097, `"retires": null`, the pending-token count dropped | a combined mutant (9, 4097, `retires` without omitempty) left `./internal/keys ./server ./cmd/...` green |

## 5. The skew experiments

Old release `v0.1.0`; new `b171f8f` (section 9 reports the harness run for the same pair). Both pin the same quill. All three commands of each ref
were built with `GOWORK=off CGO_ENABLED=0 go build`, Go 1.27.4, from a `git archive` of the ref in a copy with its own `git init` (a
first build made in a copy without its own repository stamped the parent repository's revision into both binaries; skew-a E0). All
runs are on this machine's loopback on a port the kernel chose, darwin/arm64, with only PIDs the lens started signalled.
Throwaway programs built from each ref's own client library were used where the CLI cannot express a request. Each cell ran once unless
said; the kill timing is nondeterministic. All results below are **reported** from the named lens unless marked otherwise.

### 5.1 Lens skew-a: old and new clients, shippers and readers against old and new relays; SIGKILL under one version, restart under the other

- **E0 build and pins.** Both `go.mod` files require the same quill at `v0.2.1`; the module cache holds only that version; the sibling
  quill checkout has tags `v0.1.0`, `v0.2.0`, `v0.2.1`. Harness assertion: the binaries' VCS revisions differ between refs and the quill
  pins are compared.
- **E1 client x relay, four cells.** CLI append of lines of 0, 1, 10, 1000, 65536, 1000000 and 4000000 bytes; library appends of 0, 1,
  100, 4096, 65536, 1048576 and 4194270 bytes (the largest that fits); a duplicate request (`Accepted:0 Duplicates:6`); a gap
  (`Gap:3`, mark 11); an overlap (`Accepted:1 Duplicates:1`); a 4194304-byte payload refused 413 `too_large`; `streams`, `read -json`,
  `stat`, `topics`; a consumer leased, read, committed and resumed; a second principal refused 409 `lease_held`; `commit -next 2`;
  `tail -consumer`; offsets intact after a clean restart. All four cells gave identical output after masking random stream ids, **except
  the client-side text of the 413** (below).
- **E2 raw wire, old relay against HEAD relay.** Bytes built from `docs/protocol.md` alone: valid append, duplicate, gap, count 0,
  first 0, version byte 2, a trailing byte, sequence 2^63-2 accepted and 2^63-1 refused; unknown routes, `DELETE` 405 with `Allow`,
  unclean paths, bad query parameters; JSON bodies with duplicate, wrong-case or unknown keys, trailing data, an array, null, a wrong
  type. Identical statuses and bodies on both relays except: (a) a half-sent body under a 2 s read timeout, 400 `malformed` on
  `v0.1.0` and 408 `request_timeout` at HEAD (decision 94); (b) `records?from=1&limit=0` on a log holding a 4194270-byte record,
  7 records from `v0.1.0` and 6 from HEAD (decision 90); (c) the JSON error wording `cannot` against `unable to` differs between runs of the
  same binary (`encoding/json/v2` randomises it, `src/encoding/json/v2/errors.go:322-329` of the toolchain), not a divergence; (d)
  the 413 boundary is identical (payload 4194276 accepted, 4194277 refused).
- **E3 the shipper, four cells plus the other version's shipper over the same edge log.** A seven-record edge log (0 B, 1 MiB and 3 MB
  among them) shipped with identical bytes; a restart ships only the three new records; with the edge consumer removed, the other
  version's shipper adds 0 records (the stream id is the same under both versions); an edge record over `body_bytes` stops the shipper
  with exit 1 after the first record in all four cells. HEAD's shipper logs `starting version=dev` first (A4-3).
- **E4 decision 93, a relay restored from a backup.** 60 records shipped, root copied, 40 more shipped, root replaced by the copy, 10
  more written. The `v0.1.0` shipper warns and ships on, leaving a 40-record gap (`mark 110 at 70 ... gap 61-100`, 70 records); the
  HEAD shipper ships again from the mark (`mark 110 at 110`, 110 records). Run against the HEAD relay only.
- **E5 SIGKILL mid-request, restart under the other version.** 16 streams, one 4 KiB or 3 MB record per request, plus a half-sent
  request, a kill of the relay's own PID two seconds in, the other version started 0.4 s later on the same root and port, both
  directions, checkpoint interval 100 ms and the default, then the reverse kill (the downgrade). In every run `VERIFY` reported
  `dup_seqs=0 holes=0 payload_mismatch=0 out_of_order=0` and every stream's mark equalled the count the client had acknowledged; the
  half-sent request stored nothing (`unexpected EOF`); batches acknowledged before the kill came back `Accepted:0 Duplicates:n`.
  Duplicate acks during the load ranged from 0 to 15 per kill (timing). When the old relay started on a version 2 checkpoint the only
  relay lines above INFO were `checkpoint ignored ... wire: unknown version: checkpoint version 2`. A first attempt with 16 streams
  from one principal hit `limits.per_principal` 8 and 429: a harness fault, fixed.
- **E6 downgrade and a stream whose records retention deleted.** After a clean stop under the new version and a start under the old
  one, a retry of the five acknowledged records of a retention-deleted stream was **accepted as new** (`Accepted:5 Duplicates:0`),
  `stat` said `dedup incomplete`, the relay logged `checkpoint ignored` and `deduplication state is incomplete: the rebuild met a gap in
  the log ... from=1 to=7`. Every other combination answered `Duplicates:5`. This is the documented consequence of A1-17 for retention-deleted
  streams (`docs/userguide.md:444-446`); the harness allows exactly this form (section 9).
- **E7 a named consumer across a restart.** In eight cells (client old or new, relay old to new or new to old, SIGTERM and SIGKILL),
  `tail -consumer c1` printed records 1 to 3, then exited 1 with `409 lease_lost`; the relay under the other version reported the
  offset intact. The same happens across a same-version restart, so it is the lease, not skew (`docs/userguide.md:532` and
  `docs/protocol.md:266`, re-read at HEAD; the lens cited the user guide at line 499 before the A6-7 section moved it).
- **E8 short read answers (decision 90).** Records of 3000000, 3000000, 10, 3000000, 3000000, 3000000 bytes: a single
  `Reader.Read(1,100)` returned 2 records from the `v0.1.0` relay and 1 from HEAD, for either client; the iterating `Records`, `read
  -json -limit 6`, `read -from 2 -limit 100` and a consumer loop delivered all 6 records in all four cells.
- **E9 a small concurrency limit (decisions 86 and 88), direction only.** `limits.concurrent` 2, 12 streams, 5 s, four cells run
  together on one machine: acknowledged records, retries, streams that gave up: new/new 108, 34, 1; new/old 98, 40, 10; old/new 109,
  35, 0; old/old 90, 40, 10. Not a benchmark.
- **E10 oversize body, library against HTTP/1.1** (A6-16). The library path gives a clean 413 with 0 retries on 15 of 15 runs for each of
  four sizes and both versions; a raw HTTP/1.1 client saw the 413 in 12 to 18 of 20 posts and a connection error in the rest, on
  both relays.
- **E11 the deliberate divergences**, listed in section 6.
- Not run by this lens: an upgrade over a root with unredeemed tokens and keys mid-rotation, enrolment and rotation across versions,
  key and token files across versions, configuration and access files given to the other version, quill skew. SIGKILL keeps the page
  cache, so a power loss is untested.

### 5.2 Lens skew-b: in-place upgrade and downgrade over one root; enrolment, rotation and key files across versions

- **E1 upgrade in place.** A root the `v0.1.0` relay wrote (three principals enrolled by token and by hand, one unredeemed enrolment
  token, one unredeemed rotation secret, a completed rotation with the old key in grace, 13 records in four streams, two consumer
  offsets), then the HEAD relay: every mark and `at`, both consumer offsets, `stat` and `read -json` identical; a re-send of a stream
  gave `Accepted:0 Duplicates:5`, an overlapping re-send `Accepted:2 Duplicates:3`; the unredeemed token was redeemed by the new
  client; the old relay's rotation secret was redeemed by the new relay; the version 1 checkpoint was read with no warning.
- **E2 downgrade.** After four more records and two commits under HEAD, the `v0.1.0` relay logged `checkpoint ignored` and rebuilt;
  consumers, `stat` and `read -json` identical; `streams` differed only in `seen` (one second, the log's stored time against the
  relay's clock); retries gave `Duplicates:7` and `Duplicates:4`; every key still authenticated; a re-upgrade read the version 1
  checkpoint the old relay wrote.
- **E3 what the downgrade loses** (A6-14). Three streams; `reset -stream S2 -to 1` ("mark 1, was 3", `resets 1`); `reset -stream S1
  -to 2` then a new record on S1; S3 with a gap. After a clean stop (checkpoint version 2) and the old relay: S1 `mark 4 resets 1` (a
  record had followed the reset), **S2 `mark 3 resets 0` (the reset undone)**, S3 unchanged. A re-send of S2 records 2 and 3 with new
  payloads: `ack {Accepted:0 Duplicates:2 Gap:0 HWM:3}`, the log still holding the old records.
- **E4 a rotation secret across the upgrade** (A6-17). On the old relay: K1 rotated to K2 (K1 in grace); K1 asked the old relay for a
  secret, which was allowed; the HEAD relay started; K3 redeemed the secret (`redeemed`, rc 0); K1 asking for another rotation was
  refused `403 enrol_refused: rotation refused`; after the grace K1 was `401` and K3 authenticated, bound with no expiry. (The skeptic
  who reproduced it added that `enrol revoke <K1>` on the new relay still reached the chain and removed K2 and K3.)
- **E5 enrolment begun under one version and finished under the other, at each step, both directions:** all enrolled and
  authenticated; a second redeem of a spent secret gives `404 unknown_route` (the intended non-oracle answer).
- **E6 rotation begun under one version and finished under the other, at each step:** the `.new` file made by one version's library
  finished by the other's `rotate`, both orders: all rc 0, the new key authenticates, the old key in grace and not after.
- **E7 key files and tokens across versions.** `keygen` of both versions writes the same JSON layout, mode 0600 (client key 222 bytes,
  relay key 96 bytes); a key made by one version and bound by the other's `enrol bind` authenticates on either relay; a relay key from
  either version passes `-check` of both. A principal named as 64 hex digits: the old `bind` accepts it (rc 0), the new one refuses it
  (rc 1), and the new `enrol revoke` by that name finds nothing (by the key it works): deliberate (F4, `82e62d4`).
- **E8 expired links across versions.** After a rotation expires, the old CLI's next binding change prunes the expired parent link, so
  the successor's `rotated_from` points at a key no longer in the file; the new store keeps links so a chain revoke reaches them
  (A1-20 answer, `a682703`). The old behaviour reappears only after a downgrade; not a finding.
- **E9 configuration and CLI divergences,** classified against the owner's answers in section 6 (`listen`, `checkpoint_interval`,
  `limits.wait`, `limits.slot_wait`, `read -limit 0x2`, `enrol bind -init`, `quill-ship version`).
- **E10 a relay built against a second quill.** HEAD built with a scratch `replace` to a `v0.2.0` archive ran on a root the standard
  build wrote; `read -json` byte-identical, `streams` identical, two new records readable by the standard build; quill's non-test
  source differs between the two tags in `read.go`, `reader.go`, `stat.go` only. Quill's changelog says the on-disk `quill/1` is
  unchanged between `v0.2.0` and `v0.2.1` (reported). `v0.1.0` of the relay was not built against `v0.2.0`.
- **E11 mixed client and relay,** four cells: identical acknowledgements, listings and reads.
- Not run by this lens: `quill-ship` against an edge log, the access file, wire byte differences, load and timing, `SIGHUP`,
  `key_grace` at its 24 h default (30 s and 6 s were used), the relay's own key rotation (`next_key`), any Linux host.

### 5.3 Lens skew-c: configuration and access files, the CLI, and quill skew

- **E1 setup.** The two `go.mod` and `go.sum` files are identical. The sibling quill checkout has tags `v0.1.0`, `v0.2.0`, `v0.2.1` and
  `git log v0.2.1..HEAD` is empty: nothing newer exists.
- **E2 relay with the quill library substituted.** With `v0.2.0` the relay builds and runs on a root the pinned relay wrote (918
  records), serves the same head, streams and consumer table, accepts more shipped records, and the pinned build then starts again
  with nothing lost. With `v0.1.0` the build fails (`server/lease.go:151: unknown field Rewind in struct literal of type
  quill.ConsumerOptions`), which the `v0.2.1` requirement already prevents.
- **E3 quill CLI at the three tags writes an edge log** (306 records over 3 segments, including a 200000-byte and an empty record): all
  nine writer/reader combinations print identical `cat -json` and `check` HEALTHY; `quill.tail` bytes identical. Quill's own,
  documented differences (`stat -json` `holes` null against `[]`, `read -from 010`, `-limit 0x2`, `read 5`) are quill's, not the relay's.
- **E4 shipping logs written by the three quill tags** to a HEAD relay: 306 records each, one stream per log, no gaps, resets or
  duplicates; the `v0.2.1` log also by the `v0.1.0` shipper.
- **E5 a local quill reader of another version on the relay's logs:** the three CLI versions give identical `cat -json`, `stat`,
  `check`, `consumers`; a consumer registered by each appears in the others' listing and in the relay's table; throwaway programs on
  `v0.2.0` and `v0.2.1` decode all 918 stored records to the same digest.
- **E6 a quill format newer than the build** (`quill.format` edited to `quill/2`): both shippers exit 1 with `quill: log format is newer
  than this build: quill/2, this build reads up to quill/1`; both relayd builds refuse a topic log at `quill/2` at start, with the same text.
- **E7 configuration given to the other version.** `-check` results old|new: `limits.slot_wait` 1s refused|usable; `limits.wait` 3m
  usable|refused; `limits.write_timeout` 20s usable|refused; `checkpoint_interval` 500us usable|refused; `listen` `localhost`
  usable|refused; unknown field refused|refused with the same text. A `v0.1.0` relay given a file with `slot_wait` and `SIGHUP`:
  `reload: the configuration cannot be used; nothing changed`, still alive; restart on that file exits 1. The current relay given
  `wait` 3m: reload refused naming the rule; given `wait` 3m and `write_timeout` 5m: a warning that `limits.write_timeout` changes
  only at a restart, then refused; given `slot_wait` 1s and `concurrent` 10: reloaded, `complete=true`. All deliberate; the gap is
  that no document stated the order (A6-7, since fixed).
- **E8 access files:** 19 variants under `-check` of both builds: byte-identical in 19 of 19. Bindings file version 2 and an unknown
  top-level member are refused at start by both with the same message.
- **E9 key files:** same shape from both `keygen`s; a relay key from either version loads in the other; `keygen -pin 0000...` refused
  by both (small order); `keygen` onto an existing file refused by both (`file exists` against `file already exists`, A1-27).
- **E10 CLI text and exit codes, 41 cases** against the `v0.1.0` and the HEAD relay: 31 byte-identical, 10 different, all deliberate
  or the state of the relay (section 6). `append` against an unreachable relay and one `SIGTERM` exits only after the bounded delivery wait,
  about 20 s (Sync 10 s plus Close 10 s), exit 1, in both versions (A1-31 design).
- **E11 `quill-ship` CLI:** `version` prints usage and exits 2 on `v0.1.0` and prints `dev` on HEAD (A4-3); `-batch-bytes 0x10` or 0
  accepted by both (A6-20, refuted); `-batch-bytes -5`: `BatchBytes is negative`, rc 1 in both.
- **E12 downgrade and re-upgrade** (the claim at `docs/userguide.md:444-446`): the `v0.1.0` relay on a version 2 checkpoint logs
  `checkpoint ignored`, serves head 918 and the right marks, rewrites the file as version 1; HEAD then reads version 1 with no
  warning; a further 306-record log gives head 1224 with no duplicates. Observed in passing, inferred cause: after the rebuild the
  `seen` time of two streams is one second later than before (the live value is the relay's clock at admission,
  `internal/streams/streams.go:128`; the rebuilt one is the log record's time).
- **E13** checked every deliberate divergence seen against a prior record (section 6); decisions 92 to 94 behaviours and A1-11/A1-20
  bindings behaviour were left to other lenses.

## 6. The deliberate divergences between `v0.1.0` and HEAD, classified

Each was seen in at least one experiment above, and each traces to an owner decision, an owner-answered item or a named commit
(reported by the lenses; the commits were checked to exist and to be ancestors of HEAD by the writer of this record, section 9).
"Class": **wire** (bytes or statuses a peer sees), **behaviour** (same bytes, different action), **config** (a file's accepted forms),
**text** (words only), **format-file** (a stored file).

| Divergence | Decision or item | Commit | Class | What a user of the old version meets |
|---|---|---|---|---|
| A body cut by the read timeout is 408 `request_timeout`, not 400 `malformed`; the client retries it | decision 94 | `d056405` | wire | the old client treats every 4xx but 429 as permanent, so a 408 is permanent to it, as the 400 was (A6-15 skeptics); when the case arises is in decision 94 and was not re-derived |
| A read answer stops before the record that would pass `read_bytes` | decision 90 | `b3e2ab5` | wire | a single `Read(1,100)` can return fewer records; the iterator and the CLI deliver every record (E8) |
| A shipper whose relay's mark is below its offset ships again from the mark | decision 93 | `dd141e1` | behaviour | after a restore the old shipper leaves a gap, the new one refills it (E4) |
| `limits.concurrent` default 64 to 256; a bounded wait of 250 ms for a place; new field `limits.slot_wait` | decisions 86, 88 | `f070f3e` | config, behaviour | a file naming `slot_wait` is refused by the old daemon (E7) |
| The checkpoint is version 2 (`last_used`); version 1 still read | A1-17 | `d609408` | format-file | going back rebuilds from the log (E2, E6, E12); see A6-14 and A6-7 |
| `limits.wait` must be shorter than `limits.write_timeout` | A1-22 | `fb2cd44` | config | a file the old daemon started is refused at start |
| A `listen` that is not host:port is refused | A1-33 | `0da7dd2` | config | likewise |
| `checkpoint_interval` has a floor of 1 ms | A1-34 | `df0349e` | config | likewise |
| Integer flags of `quill-relay` read in base 10 only | A1-35 | `a0048b0` | text, CLI | `read -from 0x10` gives usage and exit 2 where `v0.1.0` printed record 16; `010` is 10, not 8 |
| `append` says how many records are stored after a permanent refusal | A1-39 | `6d1bc4f` | text | the 403 message differs |
| `quill-ship` has a `version` verb and logs its version on its first line | A4-3 | `cc22349` | text | usage on the old shipper |
| `enrol issue` and `enrol bind` take `-init`; a root without `.relay` is refused without it | build commit | `92c82d7` | CLI | the old CLI creates `.relay`; given `-init` it prints usage |
| A record too large for one request is named, with what to change, when its 413 stops the shipper | S2 | `a823dc1` | text | status and permanence unchanged |
| `keygen` onto an existing file says `file already exists` | A1-27, F5 | `a8eecf7` | text | wording |
| `issue` and `bind` refuse a principal name of 64 hex digits | F4 | `82e62d4` | behaviour | such a principal, made by an old CLI, is revoked by its key |
| A rotation from a retiring or retired key, and a rotation secret redeemed by the key it retires or after that key expired, are `403 enrol_refused` | A1-11 | `7ac3643` | behaviour | but see A6-17 |
| A rotation token belongs to the key that asked; links are kept so a revoke reaches the chain | A1-20 | `a682703` | behaviour | the old CLI prunes links; the old behaviour returns after a downgrade (E8) |
| A null in a key file's `pins` is the zero key and the file is refused | none named (found by a fuzz target, per the commit subject) | `f365685` | config | the old `Load` takes it as the zero pin |

Quill's own differences between `v0.1.0`, `v0.2.0` and `v0.2.1` (`stat -json` `holes`, `read` flag parsing) are quill's, reported by its
changelog, and are not the relay's.

## 7. The upgrade order, what can be stated, and what is open

**Stated and verified.**

1. *The configuration (relay side).* `docs/userguide.md:363-396` now gives the order (fix `55c7b6f`, A6-7). To upgrade: copy the
   configuration and access file; run the **new** release's `-check` on the live file before installing or restarting; install and
   restart; only then add new fields such as `limits.slot_wait` and send `SIGHUP`. To go back: put back the configuration the older
   release ran, or take out what it does not know, before the older binary starts; run the **older** release's `-check` on it; install
   and restart. Basis: skew-c E7, skew-b E9 (reported) and the fix-skeptic's own run of both binaries over the same files (verified).
   One wording imprecision is known: the section names a `listen` address with no port as something a newer relay refuses that an
   older one accepted; the older **`-check`** passes it, but the older relay's start also fails at bind (`missing port in address`),
   so it is not a case of a relay that goes down on upgrade. The user guide has not been corrected for this.
2. *Relay against clients.* No order is required by the wire or the stored envelope in any experiment: old and new producers, shippers
   and readers against old and new relays gave equal output in all four cells (E1, E3, skew-b E11), apart from section 6.
   The deliberate differences are about what an old peer sees (a 408 it treats as permanent, a read answer with fewer records than
   the limit). Decision 93's shipper behaviour was run against the HEAD relay only (E4); a HEAD shipper against a `v0.1.0` relay was not run.
3. *Enrolment and rotation straddling an upgrade.* Enrolment and rotation begun under one version and finished under the other
   worked at every step in both directions (skew-b E5, E6) **except** one case: a rotation secret that the old relay issued to a
   key already in its grace period is redeemed by the new relay and binds a key with no expiry (A6-17, held). Avoid it by not
   rotating, or by letting an issued secret expire (5 minutes), across the upgrade; and revoke the retired key by its id, which
   reaches the chain (the reproducing skeptic's run).
   *Update 2026-12-03:* A6-17 was applied in `6a24ac0` (`Redeem` refuses such a secret, 403 `enrol_refused`, and does not spend it), so the caution
   no longer applies to a relay with that commit; the client rotates again from its present key.
4. *Going back.* The checkpoint is read by an older relay as an unknown version: the topic is rebuilt from the whole log, marks and
   consumer offsets intact (skew-b E2, skew-c E12). The documented cost is a slower start and the loss of retention-deleted streams
   (a retry of their acknowledged records is stored again, `Accepted:5`, skew-a E6). **Not documented, open (A6-14):** a stream
   reset that no record has followed is undone, its reset count returns to what the log shows, and a sender then re-sending under
   the reset's numbering is told `Duplicates` and its records are not stored; a shipper that runs on across the going back counts
   the records as duplicates without stopping once the edge head has passed the old mark.

**Not stated.** An order between the relay and its clients cannot be stated beyond "either, per the experiments run". The release
notes of the release rehearsal (L4) are the place for the upgrade note the audit prompt plans; this record gives it the inputs.

## 8. What was not covered, and the gaps that remain

- **Platform.** No Linux host, container or root; nothing under fault injection or a kernel crash. Every run is darwin/arm64 on
  loopback. The script of section 9 states bash 3.2 and Linux but was run only on macOS (fix-skeptic); the Linux behaviour of `sed -E`,
  `mktemp`, `tar` and fractional `sleep` is inferred.
- **Quill.** No quill newer than the pin exists; `v0.1.0` of quill cannot build the relay. The relay was built against `v0.2.0` only
  in scratch.
- **Daemon paths.** The relay-start refusals for a newer envelope or `quill.format` were exercised in-process (inventory-a) and, for
  `quill.format`, through both relayd builds (skew-c E6); the newer *envelope* refusal at start was not run through the daemon binary.
  The live daemon's `SIGHUP` path with a bad config was run by skew-c (E7) but not by inventory-b.
- **Not mutated.** Quill's formats (read-only); the stream-ID derivation (inferred to fail any re-derivation); the individual code
  renames B7 to B25 were tier 1 only, and the tier 2 evidence for codes is B6, X1 to X4. `ship` was not re-run with H3 and H4.
- **Hand-edited files.** A hand-edited bindings file with a zero or small-order key (the store refuses it on load; the CLI cannot
  produce one) was not tested, nor a key file with `"pins":[null]` against the old build.
- **Still unpinned after the fixes** (fix-skeptic of A6-11, reported): `enrol list` key and token line wording, the `enrol` line
  wording, and `enrol issue` printing the token without a newline. The access file's member names have no golden (A6-8 left it).
  The bindings file's `Bind` limit at `store.go:484` is not pinned by number (A6-12 fix-skeptic, inferred).
- **The wire experiments the harness does not automate:** the HTTP/1.1 oversize race, a rotation secret across versions, a second quill
  version, the number of duplicate acks in a kill, a kernel crash.
- **Minor observations not filed** (inventory-b): `quill-relayd -check` prints success as plain text, config-layer failures as plain
  text and server-layer failures as a `slog` line; a client key file used as the relay's key is accepted by the daemon (only `enrol
  issue` refuses it); `config.Load` reads without the 4 MiB bound the other files use; upper-case hex is accepted by `ParseID` and
  normalised, which `docs/protocol.md` does not mention.

## 9. The harness `hack/skew.sh`, and what the writer checked

`hack/skew.sh REFA REFB [-only NAME[,NAME...]] [-keep] [-list]` (commit `b703eef`, with its helper `hack/skewprobe`, listed as part of
TLS exception 1 in [tls-exceptions.md](tls-exceptions.md) because the helper pins the relay by the key file's pins in the way the client does).

*What it does* (header of `hack/skew.sh`, read by the writer). It builds the three commands of each ref from a `git archive` copy with
its own `git init`, builds the helper from each ref's own tree so that it links that ref's client library, runs 18 experiments with
nothing but those binaries in both directions, and exits `0` (no divergence beyond the allow-list; it prints what it allowed), `1` (a
divergence, with the evidence: a diff, a log, the line that was expected) or `2` (the check could not be made: a ref does not
resolve, a build failed, usage). Standard library and quill only; ports by listening on port 0; every directory it makes is removed
and every process it started is stopped by PID, on exit, on a signal and on failure (`-keep` leaves the directory).

*What it asserts*, by experiment (`-list` prints the names; the first line of each is from the script header):

| Experiment | Asserts |
|---|---|
| `build` | each ref builds; the binaries carry that copy's revision; both pin the same quill (a difference is reported, not failed) |
| `matrix` | client x relay, four cells: every size class, a duplicate, a gap, an overlap, a 413, a consumer leased, committed and resumed, a restart; output equal |
| `wire` | bytes built from `docs/protocol.md` against each relay: status, code and error-body member names; ack bytes; payload 4194276 accepted and 4194277 refused 413; a version byte 2 is 400; 405 with `Allow`; the lease, commit, consumers, reset, rotate, stat and streams answers member by member (`hack/skew.sh:593-614`) |
| `ship` | each ref's shipper against each ref's relay and the other's over one edge log: exit codes, record count after a full resend, the stream id |
| `restore` | decision 93 under each ref's shipper |
| `kill` | SIGKILL of its own relay PID mid-request, restart under the other ref and the reverse: 16 streams finish, the pre-kill batches are `Duplicates`, three verifications clean (`dup_seqs=0 holes=0 payload_mismatch=0 out_of_order=0`), every mark equals what was acknowledged, the half-sent request stored nothing; the number of duplicate acks is not asserted (`hack/skew.sh:788-808`) |
| `retention` | a retention-deleted stream across a stop under one ref and a start under the other, in all four combinations: a read of deleted records is 416 `gap` naming the sequences; the retry is deduplicated, **except** that a start under a ref without checkpoint version 2 after a stop under one with it may store it again, which the harness allows as the documented A1-17 consequence and then requires the single `checkpoint ignored` notice (`hack/skew.sh:832-853`) |
| `follow`, `shortread`, `oversize`, `concurrency` | a consumer across a restart; every record seen through the iterator and the CLI near half of `read_bytes`; a 413 with no retries through the library; the bounded wait gives up no more streams |
| `upgrade` | a relay upgraded in place and downgraded over one root: marks, consumer offsets, stored records intact, a retry deduplicated |
| `enrol`, `rotate`, `keyfiles` | tokens issued by one ref and redeemed by the other against each relay; a key rotated by one ref's command and again by the other's (both keys in the grace, only the new one after); key files made by one ref used by the other |
| `config`, `cli`, `format` | a table of configuration and access files under `-check` of both refs; a table of command lines against one relay under both refs' commands; a log whose quill format is newer than the build refused by both |

*The allow-list* (`hack/skew.sh:162-193`): twelve features, each named by the commit that introduced it: `S2` `a823dc1`, `D88`
`f070f3e`, `D90` `b3e2ab5`, `D93` `dd141e1`, `D94` `d056405`, `A43` `cc22349`, `A117` `d609408`, `A122` `fb2cd44`, `A133` `0da7dd2`,
`A134` `df0349e`, `A135` `a0048b0`, `A139` `6d1bc4f`. A ref *has* a feature when that commit is an ancestor of it. A difference is
allowed only when the refs differ on the feature, the ref that has it shows its new form, and the ref that lacks it shows its old one;
a line is rewritten to a common word only when it has exactly the expected form, so a regressed feature or a third form stays a
divergence. It refuses to run (exit 2) if the repository does not hold one of the twelve commits. *Listed and not exercised, so not
checked* (the script prints this list): decision 86's default, decision 92, `-init`, the wording of `keygen` onto an existing file
(A1-27), the refusal of a 64-hex principal name, and the rotation rules of A1-11 and A1-20.

*Evidence that it works* (A6 skew-harness fix-skeptic, verified by running, outcome FIXED-VERIFIED): `v0.1.0` against `b171f8f` exits 0,
all 18 experiments pass, about three minutes, and prints the allowed divergences (15 lines naming the 12 features above). Against 12
mutated commits plus a comment-only control, run with the branch's unmodified script (base `b703eef`): all 12 mutations exit 1 with
evidence and the control exits 0. The mutations: the ack's duplicate and gap swapped; the envelope constant 1 to 2; the lease `ttl_ms`
renamed; the checkpoint magic changed; the request header's first and count swapped; the envelope source time as a fixed 8 bytes;
lease `lag` renamed; stat `segments` renamed; register `principal` renamed (caught only by the `enrol` experiment); reset `was`
renamed; rotate `grace_s` renamed; and the checkpoint's mark and last-central order swapped with magic, version and CRC valid (the
`kill` experiment reports a stream's mark that is not what was acknowledged, that is, an old relay silently misreads the new file).
Signals: SIGTERM gives 143, SIGINT 130, with nothing left behind; an unresolvable ref and an unknown `-only` name exit 2. The gate
(`hack/gate.sh`) ran in a copy at the base and was green, with the helper's test. Reported by the fix-skeptic, not re-run by the writer:
the previous commit's draft (`6e2fc19`, amended away) passed the `ttl_ms` and `lag` renames, which `b703eef` catches.

*Weak spots the fix-skeptic named.* (a) The script's README sentence says the run compares "the checkpoint a relay writes and the
envelope a record is stored in"; the script has no direct byte comparison of the checkpoint file (grep for `checkpoint` finds only
notices, intervals and configuration), so it is caught behaviourally, by `retention`, `upgrade` and `kill`, and every mutation made
to it was caught. (b) The first evidence block of a failed `check_has` prints only the head of the raw file; the diff block always
shows the offending line. Neither is a failure.

*What the writer of this record checked, by running or reading, while writing:* `git status --short` empty before writing; HEAD is
`b703eef`; every commit named in sections 4 and 6 exists and is an ancestor of HEAD (`git merge-base --is-ancestor`) with the subject
quoted in the pass record; every `file:line` in this record was re-read at HEAD (line numbers in the lens data were those of
`b171f8f` and several had moved: the user guide section on going back, `cmd/quill-relay/main.go`, `cmd/quill-relayd/main.go`, the
constants block of `internal/wire/errorbody.go`, the test files); the allow-list of the twelve features was read from
`hack/skew.sh`; the counts in the pass record come from a tally over the ledger of the 20 items, not from memory. Nothing else in
this file was re-run by the writer: every other claim is reported from the lens or fix-skeptic named.
