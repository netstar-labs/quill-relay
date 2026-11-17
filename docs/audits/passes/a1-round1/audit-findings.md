# quill-relay audit: findings and ledger

*Audit of quill-relay `f235ae5`, run 2026-11-14 to 2026-11-15 as the A1 adversarial audit. Verdicts are the skeptics' (default REFUTED; every correctness and security finding reproduced on a scratch copy). 'Fixed' names the commit on `main`. The summary and the ledger are in [audit-findings.md](audit-findings.md); what was deliberately not changed is in [audit-followups.md](audit-followups.md).*

## Summary

Eight report-only auditors (A simplify, B dedup, C streams, C enrol, C status, C rest, D weighted, D rest) returned 78 candidates, which merged to 62 findings. One skeptic per finding tried to refute it, and every correctness and security finding was reproduced on a scratch copy.

- **48 CONFIRMED, 2 PLAUSIBLE, 12 REFUTED.**
- **48 fixed on `main`**, each by its own commit; every code or behaviour fix carries a regression test in the same commit (the documentation, dedup and simplify commits change no behaviour and add none). Each went through the full gate (`FUZZTIME=20s hack/gate.sh`) and the live tier (`QUILL_RELAY_LIVE_NODES=3`). The 25 gated last (F48 to F31 in the order table below) were gated under the 3-run live-tier rule of [decision 84](../../../design/decisions.md); the 23 merged before the rule was agreed were gated under a narrower one (a live failure with exactly the 'probe is blind' message in the restore scenario was re-run up to twice and forgiven if a re-run passed; any other live failure was red), so they have less live-tier evidence. Two further commits are test-only changes that the investigation found necessary and that are not audit findings: `022afd1` (the live tier's restore scenario) and `dd9f745` (`TestReadBounds`, after F48); see [audit-followups.md](audit-followups.md). `v0.1.0` is tagged on `9a4b4e8`, before `dd9f745`.
- **2 deferred**, both PLAUSIBLE and not reproduced: F02 (dedup, low) and F25 (correctness, low).
- **The one high-severity finding, F29**, was a revocation that missed rotated keys once an intermediate key had been pruned: after `revoke A`, key C of the chain A to B to C stayed authenticated. It is fixed, and was applied before the rest.
- **Two medium findings**, F34 (`scan` forgave only a gap error: any other storage error discarded frames already read and answered 500) and F44 (`consume` alone could read topic records; the docs require `read`), are fixed.

| Dimension | Findings | CONFIRMED | PLAUSIBLE | REFUTED |
|---|---|---|---|---|
| simplify | 6 | 3 | 0 | 3 |
| dedup | 15 | 11 | 1 | 3 |
| correctness | 19 | 17 | 1 | 1 |
| security | 9 | 6 | 0 | 3 |
| docs | 13 | 11 | 0 | 2 |

Per-dimension detail: [simplify](audit-simplify.md), [dedup](audit-dedup.md), [correctness and security](audit-correctness.md), [docs](audit-docs.md). Security findings are in the correctness file.

## Ledger

Every finding, its verdict, and what became of it. REFUTED findings are not work and get no issue.

| ID | Dim | Verdict | Sev | Outcome | Title |
|---|---|---|---|---|---|
| F01 | simplify | CONFIRMED | low | fixed, `f713210` | Zero-value defaulting hand-rolled; cmp.Or |
| F02 | dedup | PLAUSIBLE | low | deferred (PLAUSIBLE, not reproduced) | 32-hex-to-[16]byte parse copied five times |
| F03 | dedup | CONFIRMED | low | fixed, `7f9d07c` | Atomic write and dir fsync implemented repeatedly |
| F04 | dedup | CONFIRMED | low | fixed, `1889ef6` | Client.postAppend re-implements Client.call |
| F05 | dedup | CONFIRMED | low | fixed, `7cfb365` | Batch cutting and 413 halving duplicated in Producer and Stream |
| F06 | simplify | CONFIRMED | low | fixed, `0af6a90` | handleStat reads stats twice |
| F07 | simplify | REFUTED | low | refuted, no work | handleStreams clones whole table for one stream |
| F08 | simplify | REFUTED | low | refuted, no work | Dead ErrPayloadTooLarge mapping in topic.store |
| F09 | simplify | REFUTED | low | refuted, no work | Redundant keys.State re-check in enrol and rotate |
| F10 | dedup | CONFIRMED | low | fixed, `a298eec` | Bounded body read duplicated |
| F11 | dedup | CONFIRMED | low | fixed, `809aa5b` | server.Check duplicates Config.withDefaults validation |
| F12 | dedup | CONFIRMED | low | fixed, `c2c0cc6` | Refusal rows and TLS gate rebuilt inline |
| F13 | correctness | REFUTED | low | refuted, no work | Key rotation grace default applied twice |
| F14 | simplify | CONFIRMED | low | fixed, `cbe4c6d` | Defensive checks for impossible states |
| F15 | dedup | REFUTED | low | refuted, no work | Four backoff schedules; shipper's lacks jitter |
| F16 | dedup | CONFIRMED | low | fixed, `28a44a8` | Strict JSON decode and bounded read repeated |
| F17 | correctness | CONFIRMED | low | fixed, `a1cc8e7` | wire.DecodeError is a weaker strict decoder |
| F18 | dedup | REFUTED | low | refuted, no work | Checkpoint stream ordering defined twice |
| F19 | dedup | REFUTED | low | refuted, no work | config.Limits and server.Limits duplicated |
| F20 | dedup | CONFIRMED | low | fixed, `92991f0` | Name-rule message repeated as literals |
| F21 | dedup | CONFIRMED | low | fixed, `db3178c` | File-lock acquisition written twice |
| F22 | dedup | CONFIRMED | low | fixed, `d427114` | last_sum encoding split between server and client |
| F23 | dedup | CONFIRMED | low | fixed, `aec634a` | Rate-limited log warning written twice |
| F24 | correctness | CONFIRMED | low | fixed, `21ade62` | Adopted unfsynced tail acked as durable after reopen |
| F25 | correctness | PLAUSIBLE | low | deferred (PLAUSIBLE, not reproduced) | Ahead-of-log checkpoint removal not durable |
| F26 | correctness | CONFIRMED | low | fixed, `3c33f24` | topic.close writes checkpoint without ckmu |
| F27 | correctness | CONFIRMED | low | fixed, `5b3674a` | Reload can register a topic after Close |
| F28 | correctness | CONFIRMED | low | fixed, `e098652` | Shipper.Reset underflows on offset 0 |
| F29 | security | CONFIRMED | high | fixed, `af5c0c3` | Revoke misses rotated keys once an intermediate key is pruned |
| F30 | security | REFUTED | low | refuted, no work | Enrolment starved by shared budgets |
| F31 | security | CONFIRMED | low | fixed, `8de40e7` | Rotate spam stalls key lookups and floods logs |
| F32 | correctness | CONFIRMED | low | fixed, `3921795` | client.Enrol deletes key file on ambiguous outcomes |
| F33 | security | REFUTED | low | refuted, no work | Bindings file and directory trusted without mode/owner check |
| F34 | correctness | CONFIRMED | medium | fixed, `7b4d921` | scan drops read records on non-gap error |
| F35 | correctness | CONFIRMED | low | fixed, `5e2c7ce` | Handler panic gives no JSON body and Debug-only log |
| F36 | correctness | CONFIRMED | low | fixed, `8a33bc5` | Unclean paths get non-JSON 307 |
| F37 | correctness | CONFIRMED | low | fixed, `eae8df8` | Client cancel during fsync wait counted as 500 storage |
| F38 | docs | CONFIRMED | low | fixed, `bfa569d` | Order of checks not followed on lease/register/delete |
| F39 | correctness | CONFIRMED | low | fixed, `5b90d15` | Reader.readWait ignores Retry-After |
| F40 | correctness | CONFIRMED | low | fixed, `923a564` | limit=0 returns one record, docs say relay's limit |
| F41 | correctness | CONFIRMED | low | fixed, `badd71f` | Reset body without `to` resets mark to 0 |
| F42 | correctness | CONFIRMED | low | fixed, `0c33bf5` | Lease release without header takes a new lease |
| F43 | security | REFUTED | low | refuted, no work | DELETE of nonexistent consumer leaves lock file; ENOENT misreported |
| F44 | security | CONFIRMED | medium | fixed, `6ca60ae` | consume alone can read topic records; docs require read |
| F45 | correctness | CONFIRMED | low | fixed, `b54393f` | Full-length waiting read outlives the lease |
| F46 | correctness | CONFIRMED | low | fixed, `eb56c3c` | handleLease can store a lease on a retired log |
| F47 | security | CONFIRMED | low | fixed, `d5e9bd0` | Consumers are unbounded; quill never deletes lock files |
| F48 | security | CONFIRMED | low | fixed, `e7ba68d` | Post-wait read held outside request slots |
| F49 | security | CONFIRMED | low | fixed, `a3c7f0b` | Client preallocates from response frame count |
| F50 | correctness | CONFIRMED | low | fixed, `9e1d8f0` | signal.NotifyContext leaves CLI verbs and daemon uninterruptible |
| F51 | docs | CONFIRMED | low | fixed, `2cbbc03` | SIGHUP silently ignores stream settings and key_grace |
| F52 | docs | CONFIRMED | low | fixed, `d693476` | FlushBytes is constant 8 MiB, not tied to body limit |
| F53 | docs | CONFIRMED | low | fixed, `836307d` | Decision 47 still states Serve takes *tls.Config |
| F54 | docs | CONFIRMED | low | fixed, `9e8b6b5` | Fingerprint wording survives after decision 64 |
| F55 | docs | CONFIRMED | low | fixed, `77a7b35` | scope.md G6 and review.md omit the record-at-mark check |
| F56 | docs | CONFIRMED | low | fixed, `6300656` | Executive summary overstates exactly-once and rewind detection |
| F57 | docs | CONFIRMED | low | fixed, `a515e42` | protocol.md commit answer omits that lag may be absent |
| F58 | docs | REFUTED | low | refuted, no work | README says v0.1.0 untagged; baselines say tagged |
| F59 | docs | CONFIRMED | low | fixed, `c8d8b27` | max_payload_bytes default doc wrong; -check misses quill validation |
| F60 | docs | CONFIRMED | low | fixed, `07bc9b9` | SIGHUP topics and limits are not independent parts |
| F61 | docs | CONFIRMED | low | fixed, `c1308d1` | Baselines blame 64 request slots but benchmark lifts to 256 |
| F62 | docs | REFUTED | low | refuted, no work | README misdescribes internal/streams |

## Refuted findings, with one-line reasons

- **F07** (simplify): handleStreams clones whole table for one stream: The claim's central fact is wrong. The handler does not clone the whole table: Table.Of copies only the authenticated principal's streams, and it does so once per request. The mechanism (clone and sort that principal's streams under t.mu, then filter) is real.
- **F08** (simplify): Dead ErrPayloadTooLarge mapping in topic.store: The branch is unreachable against the pinned real quill v0.2.1, so the claim's reachability facts hold. I still refute it as a simplify. The branch is the only guard on two constants the relay hand-mirrors from quill, and no test shows that deleting it preserves behaviour.
- **F09** (simplify): Redundant keys.State re-check in enrol and rotate: The factual premise holds: the two 401 branches are unreachable through Handler. The proposed fix is not a simplification, though, because it keeps the same dead error branch and adds a context key. I refute it as a simplify finding. I did not run anything.
- **F13** (correctness): Key rotation grace default applied twice: The defaulting is written twice, but both sites use one constant, so the value the store enforces and the value rotate reports cannot differ in the current code. The claimed failure needs a future edit that nobody has made. This is duplicated code, not a reproducible correctness bug.
- **F15** (dedup): Four backoff schedules; shipper's lacks jitter: The finding fails as a dedup claim. Two of its stated facts are wrong, its server scenario does not exist, and its fix is not behaviour-preserving. One narrow part is real. ship.check has no jitter, and that is a low-severity issue, not a medium dedup.
- **F18** (dedup): Checkpoint stream ordering defined twice: The finding as stated is partly false, so it fails the all-facts-verified bar for a dedup claim. Its core is real, but it covers one site (Snapshot), not two. What holds (verified by reading the code). wire.Stream.after (internal/wire/checkpoint.go:78-83) orders by Principal, then by ID bytes.
- **F19** (dedup): config.Limits and server.Limits duplicated: The duplication is real: server.Limits (server/http.go:25-57) and config.Limits (internal/config/config.go:65-86) declare the same 20 fields, and ServerLimits (config.go:145-156) copies them one by one. But two parts of the claim fail.
- **F30** (security): Enrolment starved by shared budgets: The mechanism is real, but it is the accepted design (decision 71), documented in docs/protocol.md and pinned by tests, so it is not a defect. 12 addresses x 5 attempts = 60 does fill the global bucket, and a further enrol or rotation-redeem then gets 503 busy until the minute rolls.
- **F33** (security): Bindings file and directory trusted without mode/owner check: The missing checks are real, but the claimed failure needs the operator to loosen the state directory or the bindings file first. Nothing in the code creates that state. The relay creates the directory mode 0700 and the files mode 0600, and it already checks the state directory's owner.
- **F43** (security): DELETE of nonexistent consumer leaves lock file; ENOENT misreported: The mechanism is real, but it is not a security issue. DELETE of a missing consumer does leave an empty lock file. The same principal already has a strictly stronger way to create files with those names, so DELETE adds no capability.
- **F58** (docs): README says v0.1.0 untagged; baselines say tagged: The three texts do not contradict each other. The README is accurate about the tree today: no tag exists. Decision 82 and the baselines line state the basis on which the tag will be made. They do not claim that a tag exists now.
- **F62** (docs): README misdescribes internal/streams: The claim "it has neither" is false as stated. internal/streams contains the in-memory halves of both checkpoint and rebuild. Only the file I/O and the log scan live in server.

## Fixed, in the order merged

The order is that of the gating runs. The first two were applied before the fix phase proper; F55 and F31 were last (see the live-tier section of the followups).

| Order | ID | Commit on `main` | Sev | Behaviour changing | Title |
|---|---|---|---|---|---|
| 1 | F29 | `af5c0c3` | high | yes | Revoke misses rotated keys once an intermediate key is pruned |
| 2 | F44 | `6ca60ae` | medium | yes | consume alone can read topic records; docs require read |
| 3 | F47 | `d5e9bd0` | low | yes | Consumers are unbounded; quill never deletes lock files |
| 4 | F03 | `7f9d07c` | low | no | Atomic write and dir fsync implemented repeatedly |
| 5 | F04 | `1889ef6` | low | yes | Client.postAppend re-implements Client.call |
| 6 | F10 | `a298eec` | low | no | Bounded body read duplicated |
| 7 | F11 | `809aa5b` | low | no | server.Check duplicates Config.withDefaults validation |
| 8 | F20 | `92991f0` | low | no | Name-rule message repeated as literals |
| 9 | F21 | `db3178c` | low | no | File-lock acquisition written twice |
| 10 | F22 | `d427114` | low | no | last_sum encoding split between server and client |
| 11 | F23 | `aec634a` | low | no | Rate-limited log warning written twice |
| 12 | F01 | `f713210` | low | no | Zero-value defaulting hand-rolled; cmp.Or |
| 13 | F06 | `0af6a90` | low | no | handleStat reads stats twice |
| 14 | F14 | `cbe4c6d` | low | no | Defensive checks for impossible states |
| 15 | F38 | `bfa569d` | low | yes | Order of checks not followed on lease/register/delete |
| 16 | F51 | `2cbbc03` | low | no | SIGHUP silently ignores stream settings and key_grace |
| 17 | F52 | `d693476` | low | yes | FlushBytes is constant 8 MiB, not tied to body limit |
| 18 | F53 | `836307d` | low | no | Decision 47 still states Serve takes *tls.Config |
| 19 | F54 | `9e8b6b5` | low | no | Fingerprint wording survives after decision 64 |
| 20 | F56 | `6300656` | low | no | Executive summary overstates exactly-once and rewind detection |
| 21 | F57 | `a515e42` | low | no | protocol.md commit answer omits that lag may be absent |
| 22 | F59 | `c8d8b27` | low | no | max_payload_bytes default doc wrong; -check misses quill validation |
| 23 | F61 | `c1308d1` | low | no | Baselines blame 64 request slots but benchmark lifts to 256 |
| 24 | F48 | `e7ba68d` | low | yes | Post-wait read held outside request slots |
| 25 | F49 | `a3c7f0b` | low | no | Client preallocates from response frame count |
| 26 | F34 | `7b4d921` | medium | yes | scan drops read records on non-gap error |
| 27 | F17 | `a1cc8e7` | low | yes | wire.DecodeError is a weaker strict decoder |
| 28 | F24 | `21ade62` | low | yes | Adopted unfsynced tail acked as durable after reopen |
| 29 | F26 | `3c33f24` | low | no | topic.close writes checkpoint without ckmu |
| 30 | F27 | `5b3674a` | low | no | Reload can register a topic after Close |
| 31 | F28 | `e098652` | low | no | Shipper.Reset underflows on offset 0 |
| 32 | F32 | `3921795` | low | yes | client.Enrol deletes key file on ambiguous outcomes |
| 33 | F35 | `5e2c7ce` | low | yes | Handler panic gives no JSON body and Debug-only log |
| 34 | F36 | `8a33bc5` | low | yes | Unclean paths get non-JSON 307 |
| 35 | F37 | `eae8df8` | low | yes | Client cancel during fsync wait counted as 500 storage |
| 36 | F39 | `5b90d15` | low | yes | Reader.readWait ignores Retry-After |
| 37 | F40 | `923a564` | low | yes | limit=0 returns one record, docs say relay's limit |
| 38 | F41 | `badd71f` | low | yes | Reset body without `to` resets mark to 0 |
| 39 | F42 | `0c33bf5` | low | yes | Lease release without header takes a new lease |
| 40 | F45 | `b54393f` | low | yes | Full-length waiting read outlives the lease |
| 41 | F46 | `eb56c3c` | low | yes | handleLease can store a lease on a retired log |
| 42 | F50 | `9e1d8f0` | low | yes | signal.NotifyContext leaves CLI verbs and daemon uninterruptible |
| 43 | F05 | `7cfb365` | low | no | Batch cutting and 413 halving duplicated in Producer and Stream |
| 44 | F12 | `c2c0cc6` | low | no | Refusal rows and TLS gate rebuilt inline |
| 45 | F16 | `28a44a8` | low | no | Strict JSON decode and bounded read repeated |
| 46 | F60 | `07bc9b9` | low | no | SIGHUP topics and limits are not independent parts |
| 47 | F55 | `77a7b35` | low | no | scope.md G6 and review.md omit the record-at-mark check |
| 48 | F31 | `8de40e7` | low | yes | Rotate spam stalls key lookups and floods logs |

## Issues to open from this ledger

Per the handbook (`issues.md`): each finding not fixed in this pass becomes its own issue (`type:audit` plus a `sev:` label); the trivial fixes batch under one umbrella issue. No issue tracker was reachable from this session, so none was opened; this is the list.

- **F02** (`type:audit`, `sev:low`): the 32-hex to `[16]byte` parse is copied five times. PLAUSIBLE; not reproduced.
- **F25** (`type:audit`, `sev:low`): removing an ahead-of-log checkpoint is not durable. PLAUSIBLE; no fault injection was run.
- **Live-tier flakes** (`type:audit`, `sev:medium`): see the followups. The tier fails about half the time on an unmodified tree when the machine is loaded.
- **F48 and the woken read** (`type:audit`, `sev:low`): a read woken by its own principal's append can be refused as principal-busy if the append still holds the principal's one slot (reproduced by delaying the release). The flaky `TestReadBounds` is fixed by `dd9f745` (the test accepts the refusal); whether the refusal is the behaviour the owner wants, or the retake should wait briefly for a slot, is open.
- **`limits.concurrent` default at 100 senders** (`type:audit`, `sev:medium`; decision 86, Open): found by the Linux run, not by an auditor. The default of 64 refuses bursts with 503 `busy` and the refused senders retry together.
- **Umbrella issue** (`type:chore`, 'audit cleanup sweep'): the 22 fixed findings that are behaviour-preserving simplifications, dedups and documentation fixes: F01, F03, F05, F06, F10, F11, F12, F14, F16, F20, F21, F22, F23, F51, F53, F54, F55, F56, F57, F59, F60, F61.
- Every fixing change would close its issue (`Fixes #N`); the commits above carry no issue number because none was opened.

## Coverage: what each auditor read and did not examine

The auditors were told to list what they did not examine. A finding absent from this report may be in these gaps; none of it was audited.

### A-simplify (14 candidates)

- docs/ (architecture.md, protocol.md, reference.md, userguide.md, introduction.md, executive-summary.md, audits/): not read, so no claim here was checked against documented intent or decision numbers
- All *_test.go files: not read (one grep over them for ErrPayloadTooLarge and for the topicLog fake seam). Test-only fakes may depend on branches I call dead, e.g. topic.go:192-194 and topic.go:345
- examples/README.md and live/live_test.go
- internal/keystest/keystest.go Forged: it duplicates the certificate template in keys.Certificate, but this is a test-support helper and was not weighed
- wire package JSON stack split (encoding/json v1 in errorbody.go and EncodeControl versus encoding/json/v2 in DecodeControl and the config files): noted, not analysed for equivalence
- handleLease's repeated s.limits() loads (lease.go:74, 89, 162, 163, 171, 172) could straddle a Reload and see different limits: noticed, left out as too small to rank
- cmd/quill-relay synopsis calls flagsOf(v) once per loop iteration, so twice per verb: noticed, left out as trivial and startup-only
- The /v1 mux fallback (mux.Handler then mux.ServeHTTP in Handler, http.go:305-309) was considered for a catch-all route but not pursued, because the redirect and cleaning behaviour could change
- quill module internals beyond the AppendBatch, config, Stat and codec lines cited; no go vet or build was run, since the task was report-only

### B-dedup (15 candidates)

- All _test.go files (out of scope for this lens, and not read).
- docs/protocol.md, docs/reference.md, docs/userguide.md, docs/introduction.md, docs/executive-summary.md, docs/design/decisions.md, docs/design/review.md, docs/design/scope.md, docs/design/auth-options.md and docs/audits/ were not read; claims about documented behaviour are from code comments only.
- internal/keystest/keystest.go lines 130 onward (Forged certificate helper); its Relay.TLS roughly mirrors server Keys.TLSConfig but was not assessed as a finding.
- Possible smaller duplications I saw and dropped as too small to rank: cmd/quill-relay per-verb dial/defer-Close/openStore boilerplate (main.go:204-573, :772-839), the version/empty-body prologue in DecodeAppendRequest, DecodeAck and DecodeFrames (append.go:58, :146, frames.go:53), wire.Gap to quill.Hole conversions (client/reade [...]
- Cross-process or runtime behaviour: no go test, race run or container was started (report-only). The only executed code was a ten-line stdlib program in the scratchpad confirming the encoding/json versus jsonv2 duplicate-name and case difference (Go 1.27.4).
- go vet was not run; git history and docs/_scratch, docs/design/build-prompt.md and other repositories were not touched.

### C-streams (5 candidates)

- No test was run and no fault was injected, so every failure scenario is derived from reading code. The quill fsync-failure and power-loss behaviour behind the first finding was not exercised, because injecting it needs quill's internal fsx.
- server/lease.go, server/serve.go, server/auth.go and server/access.go: only touched where they intersect dedup, such as OpReset authorisation and dropLeases.
- cmd/quill-ship and cmd/quill-relay reset commands, and cmd/quill-relayd reload and shutdown wiring (outside the listed scope).
- internal/wire/wire.go (RecordSum, StreamsResponse) and internal/wire/control.go.
- client/consumer.go, client/reader.go and client/identity.go.
- Memory and CPU amplification: Snapshot's O(N log N) under t.mu with many principals, and lastSum reading a large record per request. I did not quantify either.
- Whether enrolment lets an unbounded number of principals exist, which would bound total stream-table memory only per principal.
- Wall-clock behaviour of Room and idle eviction under clock steps was reasoned about but not run.
- Checked and found sound, with no finding: high-water-mark overflow (DecodeAppendRequest bounds First+count-1 to 2^63-2; Advance and the ack arithmetic cannot wrap); partial-overlap accounting (accepted + duplicates = count); gap recording; the duplicate-only wait on Sync(LastCentral); the rule that Sync runs on the log the recor [...]

### C-enrol (5 candidates)

- internal/keystest/keystest.go (only grepped for tls.Config)
- cmd/quill-relayd/main.go (how it loads the access file, handles SIGHUP and calls Rekey)
- server/lease.go, topic.go, rebuild.go, storage.go and the other data-path handlers
- The fuzz and golden tests in internal/keys, which I did not run or read in full
- End-to-end behaviour against a running server: nothing was started, so every relay-level claim is read from code, apart from the scratch store measurements, which used copies of keys.go, file.go and store.go outside the repo
- Non-canonical Ed25519 y-encodings other than the small-order set (I reasoned the aliasing is not exploitable without a discrete log but did not test it)
- Windows and non-Linux builds, where syscall.Flock and Stat_t may not compile
- Token TTL truncation (Expires is floored to whole seconds, so a token can expire up to 1 s early), read but not written up as a finding

### C-status (10 candidates)

- internal/wire/append.go, frames.go and wire.go (DecodeAppendRequest and its 400-versus-413 boundary for counts)
- server/auth.go, server/storage.go, server/rebuild.go and server/server.go beyond the sentinels and Close
- internal/streams (the table's Room and eviction logic behind streams_full)
- client/identity.go (Relay-Next-Pin learning on non-200)
- ship/ (its retry decisions on StatusError)
- cmd/ (operator CLI status handling)
- HTTP/2 specific handler behaviour. I did not read h2_bundle.go, so the panic claim for h2 rests on net/http's equivalent recover
- No finding was executed. Every claim is from reading the code and GOROOT or quill source, and none was reproduced with a test, per the report-only rule

### C-rest (9 candidates)

- internal/wire/append.go, checkpoint.go and errorbody.go (other auditors' scope)
- internal/keys/* (key store, key files, tokens)
- server/keys.go, enrol.go, rebuild.go and the topic.load and append dedup path (stream dedup, recovery and enrolment belong to other C auditors)
- ship/ship.go
- client/producer.go beyond Append, client/identity.go and client/stream.go
- Runtime behaviour of any finding: no test or race run was permitted, so the lease race, the wait-versus-lease expiry and the allocation claims are inferred from code and quill source
- encoding/json/v2 internals beyond the Unmarshal entry point (trailing-data and duplicate-name behaviour taken from docs/design/decisions.md row 72 and the package comments, not re-run)

### D-weighted (12 candidates)

- docs/reference.md except the quill-ship section (generated from the verb table; a repo test, which I did not run, guards staleness)
- docs/audits/reference/test-ledger.md, live-integration.md and untestable-without-x.md beyond the lines quoted
- examples/ and live/ (including live/edgewriter), and build/quill-relay
- hack/fuzz.sh, .github/workflows/ci.yml
- Test files, golden fixtures (internal/wire/golden_test.go, internal/keys/golden_test.go): not run and not read, so the 'frozen by golden bytes' claim in protocol.md is unchecked beyond the files existing
- Byte-level re-derivation of protocol.md's worked hex examples (envelope, ack, frames, token, checkpoint): only the 28-byte smallest checkpoint length was recomputed by hand
- jsonv2 duplicate-name and case-sensitivity behaviour (decisions 72 and 78): read the call sites, did not run a ten-line test
- Decision 6/42 crash-recovery behaviour under injected storage faults and decision 41 reopen races: read the code paths only
- internal/keys/store.go flock and concurrent-writer behaviour (decision 66) and the 'a deleted bindings file reads as empty' edge, noted but not pursued
- Whether the main-branch tag v0.1.0 exists (git history excluded as evidence)

### D-rest (8 candidates)

- docs/decisions.md, docs/protocol.md (mostly) and docs/auth-options.md, out of scope as assigned to another auditor
- docs/design/build-prompt.md and docs/_scratch/, excluded by the rules
- Benchmark figures, coverage percentages (review.md says server is at 92%; untestable-without-x.md says 90.7%) and the mutation-fault counts in test-ledger.md: not checkable without running tests or benchmarks
- The live-integration.md run results (timings, pass/fail, 3 and 8 edges): need containers
- Whether the userguide memory figure (256 MiB worst case at defaults) holds once reads are counted. The read path holds frames and then copies them with append(...) (server/read.go:121), so its peak is about twice the body, but I did not measure it and did not report it
- The wire formats in docs/protocol.md against internal/wire (another auditor's scope)
- Test-ledger bracket packages were checked mechanically for function existence only, not for what each test asserts
- internal/wire/*.go, internal/keys/file.go beyond line 150, and server/reload and crash code paths, read only where a doc claim pointed at them
