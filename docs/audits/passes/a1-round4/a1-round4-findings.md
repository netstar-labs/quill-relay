# A1 round 4: synthesis (with A2's four dimensions and the supply-chain pass)

*A point-in-time record. The audit examined the tree at `9be05ef` (`v0.1.5-1`, tag `v0.1.5` plus documentation commits); the fixes below then landed on `main` and this record describes HEAD `254e6d5`, which contains all 30 of them and is the tree the gate ran on; the commit that adds the records changes only `docs/audits/`. The records of the earlier A1 passes are in [../a1-round1/](../a1-round1/) (the first pass) and [../a1-rounds-2-and-3/](../a1-rounds-2-and-3/) (the second and third). This is wave W1 of stage 2 ([audit-prompt.md](../../../design/audit-prompt.md) section 5); W2 has not started.*

Update 2026-11-17: the owner answered every held item; the applied fixes and the open ones are in ../../decisions/stage2-owner-decisions.md. The tables below are as of the audit and are not revised.

Per-dimension records, each with the full argument for every finding (claim, grounds, warrant, backing, rebuttal, scenario), each skeptic's verdict and reproduction, and the arbiter where there was one:

| Dimension | Record |
|---|---|
| A simplify | [a1-round4-simplify.md](a1-round4-simplify.md) |
| B dedup | [a1-round4-dedup.md](a1-round4-dedup.md) |
| C correctness | [a1-round4-correctness.md](a1-round4-correctness.md) |
| D docs | [a1-round4-docs.md](a1-round4-docs.md) |
| Supply chain (A4) | [../supply-chain.md](../supply-chain.md) |

This file is the synthesis only: it carries ids, verdicts, dispositions and commits, and it points at those records for the arguments. It does not restate them. All five records above exist beside this file (verified by `ls` at `2f180d5`; they were written by separate tasks in parallel, so an earlier draft of this sentence, saying one was missing, was stale and is removed).

Labels: **verified** (run, or the exact lines read, by the party named), **reported** (a record or a lens says it; the source is named), **inferred** (constructed; the basis is given). Unless a claim says otherwise it is *reported* from the lens or fix-skeptic that produced it. Four things I checked myself while writing: the earlier-record lines cited in section 3; every fix commit in section 4 exists and is an ancestor of HEAD (`git merge-base --is-ancestor`); the two rejected fix commits are not; and the counts below come from a script over the ledger, not from hand tallies.

## 1. Summary

Verdicts are the skeptics' (and the arbiter's where there was one); a prior-classed item carries no new verdict. Dispositions are as of HEAD.

**58 items** from 60 raw candidates (triage merged four pairs and split two; see section 7). 54 are new, 4 matched the earlier record.

| Dimension | Items | Fixed | Held | Fix rejected, open | Not actionable | Refuted | Prior-refuted | Prior-deliberate |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| A simplify | 3 | 2 | 0 | 1 | 0 | 0 | 0 | 0 |
| B dedup | 6 | 3 | 0 | 0 | 0 | 2 | 1 | 0 |
| C correctness | 28 | 14 | 10 | 1 | 0 | 1 | 0 | 2 |
| D docs | 14 | 8 | 4 | 0 | 0 | 1 | 1 | 0 |
| S supply chain | 7 | 3 | 1 | 0 | 1 | 2 | 0 | 0 |
| **Total** | **58** | **30** | **15** | **2** | **1** | **6** | **2** | **2** |

| Dimension | Confirmed | Plausible | Refuted | Prior-classed (no verdict) |
|---|---:|---:|---:|---:|
| A simplify | 2 | 1 | 0 | 0 |
| B dedup | 3 | 0 | 2 | 1 |
| C correctness | 24 | 1 | 1 | 2 |
| D docs | 11 | 1 | 1 | 1 |
| S supply chain | 5 | 0 | 2 | 0 |
| **Total** | **45** | **3** | **6** | **4** |

| Dimension | High | Medium | Low | Info |
|---|---:|---:|---:|---:|
| A simplify | 0 | 0 | 2 | 1 |
| B dedup | 0 | 0 | 3 | 3 |
| C correctness | 2 | 5 | 20 | 1 |
| D docs | 0 | 1 | 12 | 1 |
| S supply chain | 0 | 0 | 5 | 2 |
| **Total** | **2** | **6** | **42** | **8** |

Reading the numbers:

- Both high-severity findings are in dimension C. A1-10 (a shipper that cannot start after an edge gap) is fixed. A1-11 (a retired key can renew itself; security) is **held** and is the one item that most needs the owner before a public release.
- 29 of the 30 fixes are CONFIRMED findings and 1 (A1-2) is PLAUSIBLE. Of the 15 held items, 13 are CONFIRMED and 2 (A1-15, A1-51) are PLAUSIBLE; A1-15 is medium and was inferred from kernel semantics, not reproduced.
- Two fixes were **rejected** by their fix-skeptics (A1-3 and A1-20) and are not on `main`; the findings stay open (section 4.2).
- Fix-skeptic outcome for all 30 merged fixes is FIXED-VERIFIED: five checks each (regression test fails without the fix, root cause and sibling routes, behaviour preserved, no new gap, reachable from a real request).
- No finding is unfixable, and none was classed "already" fixed.
- No finding changes a numbered decision or guarantee as an argument against it (triage: owner-decision list touched is empty throughout). Two fixes edited the wording of guarantee or decision text to match the code (A1-45, A1-46); see their rows.

## 2. The ledger

One row per item, in id order. Dimension: A simplify, B dedup, C correctness, D docs, S supply chain. Verdict is blank for a prior-classed item. Commit is the fix commit on `main`; where there is none, the cell says why. Titles are the triage titles, verbatim.

| Id | Dim | Kind | Severity | Verdict | Disposition | Commit | Title |
|---|---|---|---|---|---|---|---|
| A1-1 | A | dedup | low | CONFIRMED | fixed | `5146708` | client.Streams re-implements codec.DecodeHex (and F02's fix missed this site) |
| A1-2 | A | test | low | PLAUSIBLE | fixed | `7e59ba8` | The sync linger is load-bearing and nothing in the tests or benchmarks pins it |
| A1-3 | A | doc | info | CONFIRMED | fix rejected, open | rejected, not on main | The linger's 'at most 1 ms' is nominal: ten sleeps of a tenth, measured median 1.29 ms on darwin |
| A1-4 | B | gap | low | CONFIRMED | fixed | `e758de2` | The reference's quill-ship and quill-relayd sections are hand-typed and tied to nothing |
| A1-5 | B | dedup | low | CONFIRMED | fixed | `2d0e5e1` | Test support is repeated across packages: four mutex-guarded buffers and several polling loops |
| A1-6 | B | dedup | low | - | prior-refuted | - | The client's Retry-After-floored backoff and cancellable sleep are written out at three sites (plus two unjittered loops) |
| A1-7 | B | dedup | info | REFUTED | refuted | - | The code and status of a refusal are written together at 48 sites; the pairing lives only in comments |
| A1-8 | B | dedup | info | REFUTED | refuted | - | Flag declarations and the dial preamble repeat across quill-relay verbs, with an exit-code ordering that makes merging risky |
| A1-9 | B | test | info | CONFIRMED | fixed | `b4fb4b8` | Defaults stated in config doc tags are tied to the code's constants by no test |
| A1-10 | C | bug | high | CONFIRMED | fixed | `fcc309a` | The shipper cannot start after crossing an edge gap (or a relay restore) once the edge has deleted below the relay's mark; reset refuses |
| A1-11 | C | security | high | CONFIRMED | held | - | A retired key can renew itself: it mints a never-expiring successor during grace, or re-binds itself after grace |
| A1-12 | C | bug | medium | CONFIRMED | held | - | A failed or closed log's error from ReadWait is swallowed into an empty 200; the long poll neither waits nor reports, and the topic is not reopened |
| A1-13 | C | bug | medium | CONFIRMED | held | - | A bindings file removed after it was loaded reads as 'nobody is enrolled' and answers 401, not 503 |
| A1-14 | C | degradation | medium | CONFIRMED | fixed | `aecf604` | A stalled log sink stops a whole topic: the stream-eviction notice is logged while the topic mutex is held |
| A1-15 | C | gap | medium | PLAUSIBLE | held | - | After an fsync failure the in-process reopen syncs page-cache data on a fresh descriptor and counts it durable |
| A1-16 | C | degradation | medium | - | prior-deliberate | - | Expired rotation links are kept for as long as a descendant is bound, so a rotating fleet can fill the 4096-entry file (rotations then answer 429 principal_busy) |
| A1-17 | C | bug | low | CONFIRMED | held | - | A stream touched only by duplicate retries loses that activity at a reopen or restart and can then be evicted |
| A1-18 | C | bug | low | REFUTED | refuted | - | The relay permanently refuses a record whose real envelope fits max_payload_bytes, by up to 19 bytes |
| A1-19 | C | bug | low | CONFIRMED | fixed | `0878dcd` | A successful ack followed by edge retention overtaking the batch aborts Run on the commit, and the restart reports acknowledged records as lost |
| A1-20 | C | bug | low | CONFIRMED | fix rejected, open | rejected, not on main | One key of a principal can cancel another key's pending rotation (and re-enrolling an expired link key cuts revocation of its old ancestors) |
| A1-21 | C | degradation | low | CONFIRMED | fixed | `d37605f` | A topic log that fails while idle is not noticed until an append arrives; Stat and head report it healthy |
| A1-22 | C | gap | low | CONFIRMED | held | - | limits.wait is not constrained by write_timeout: a long poll longer than the write timeout is cut off with no answer |
| A1-23 | C | degradation | low | CONFIRMED | fixed | `391079b` | Bindings writers wait for the file lock without bound while holding the store mutex; Keys.Close and shutdown hang behind them |
| A1-24 | C | bug | low | CONFIRMED | fixed | `9244b51` | Concurrent Consumer.Commit calls can leave the client's cached offset behind the relay's |
| A1-25 | C | bug | low | CONFIRMED | fixed | `a0c0bad` | A Serve that starts during Reload can keep the old limits on its listener |
| A1-26 | C | doc | low | CONFIRMED | fixed | `0374fd6` | Reload's doc says 'nothing has changed' on error, but a failure to close a removed topic is returned after the change took effect; the daemon then logs 'not changed' |
| A1-27 | C | degradation | low | CONFIRMED | fixed | `e8b8c31` | A crash during key-file creation leaves an empty key file at its final name; Create refuses it and Rotate's run-it-again recovery fails |
| A1-28 | C | hygiene | low | CONFIRMED | fixed | `f636ccf` | A library user who sets MaxBufferBytes below 8 MiB and not FlushBytes gets a topic that will not open, with an error naming a field they did not set |
| A1-29 | C | hygiene | low | CONFIRMED | fixed | `e792af8` | The bindings writer has no size check against the reader's 4 MiB limit, and 'by' is unbounded; one change can leave a file the CLI cannot repair |
| A1-30 | C | bug | low | - | prior-deliberate | - | quill-relay read exits 0 after an interrupt with a truncated result; control calls ignore the first signal for up to 30 s |
| A1-31 | C | bug | low | CONFIRMED | held | - | quill-relay append ignores the first SIGINT/SIGTERM and keeps reading its input; the second kills it without the stored-count message |
| A1-32 | C | degradation | low | CONFIRMED | fixed | `5f59a3b` | quill-relayd start-up and reload are not interruptible: the first SIGTERM is swallowed until they finish |
| A1-33 | C | gap | low | CONFIRMED | held | - | -check accepts a listen address that start refuses |
| A1-34 | C | perf | low | CONFIRMED | held | - | Durations have no lower bound: checkpoint_interval 1ns is accepted and pins a core on an idle relay |
| A1-35 | C | bug | low | CONFIRMED | held | - | Integer flags are parsed in base 0: '-next 010' is 8, '0x10' is 16, '1_0' is 10 |
| A1-36 | C | gap | low | CONFIRMED | fixed | `3a26e93` | SIGHUP applies a change of the relay's key that no client was announced, with 'complete=true' and no warning |
| A1-37 | C | degradation | info | CONFIRMED | fixed | `0e3cda9` | The async logger discards its queue and never reports its drop count at exit |
| A1-38 | D | gap | medium | CONFIRMED | held | - | Docs tell a quill-relayd operator to set the topic's FlushBytes, but the daemon's configuration cannot set it (the F52 fix left the advice unreachable) |
| A1-39 | D | degradation | low | CONFIRMED | held | - | quill-relay append reports a permanently refused record as 'appended ... may or may not be stored' and never says how many are stored, contrary to the user guide |
| A1-40 | D | degradation | low | REFUTED | refuted | - | append (and any Producer) retries forever and silently when the relay's key is not pinned or the stream table is full |
| A1-41 | D | doc | low | CONFIRMED | fixed | `4537556` | Five statements in the user docs, README examples and architecture differ from the code (line limit, status table, 408, examples, 'limits checked before the body') |
| A1-42 | D | doc | low | CONFIRMED | fixed | `3bd9344` | The per-principal limit of 6 key rotations a minute (429 rate_limited) is in no normative document |
| A1-43 | D | doc | low | CONFIRMED | held | - | G2 and G4 are stated more broadly than the mechanism provides |
| A1-44 | D | doc | low | CONFIRMED | fixed | `40043ff` | scope.md describes Server.Stat as carrying per-stream marks, gaps and leases; it does not |
| A1-45 | D | doc | low | CONFIRMED | fixed | `e258a41` | scope.md limits table: 'streams per principal' is per principal and topic, and 'write 2 min plus wait' is a fixed 2m30s |
| A1-46 | D | doc | low | CONFIRMED | fixed | `39addaa` | Decisions 48 and 52 still give the 64-slot, 256 MiB figures that decision 86 replaced with 256 slots and 1 GiB |
| A1-47 | D | test | low | CONFIRMED | fixed | `dca4ebf` | The status table is 'tested row by row' only for the append route: the 416 gap code and the write and idle timeouts are never asserted |
| A1-48 | D | doc | low | CONFIRMED | fixed | `dad9795` | protocol.md says every non-success answer has a JSON body, but net/http answers some malformed requests in plain text before the handler runs |
| A1-49 | D | doc | low | CONFIRMED | fixed | `7e40abc` | protocol.md says expired entries are dropped whenever the bindings file is written; decision 91 keeps expired links for as long as a descendant is bound |
| A1-50 | D | doc | low | - | prior-refuted | - | README says internal/streams has 'rebuild by scan' |
| A1-51 | D | gap | info | PLAUSIBLE | held | - | The register and delete consumer routes have no client method and no quill-relay verb |
| A4-1 | S | supply-chain | low | CONFIRMED | fixed | `d76daac` | The release build is not isolated from the builder's GOFLAGS or GOEXPERIMENT |
| A4-2 | S | hygiene | low | CONFIRMED | fixed | `89c5c2d` | The release version is any tag: unvalidated, lightweight tags accepted, interpolated unescaped into file names and the SBOM JSON |
| A4-3 | S | hygiene | low | CONFIRMED | held | - | quill-ship carries no version: the build stamps -X main.version into it but it has no such variable and no verb prints one |
| A4-4 | S | hygiene | low | REFUTED | refuted | - | Two tracked documents refer to an internal handbook and one of its files by name |
| A4-5 | S | hygiene | low | CONFIRMED | fixed | `afe7f3c` | CI runs govulncheck only on Linux while macOS binaries ship; pr-issue-link fails dependabot PRs unless their text has a closing keyword |
| A4-6 | S | supply-chain | info | REFUTED | refuted | - | No LICENSE, SECURITY.md or THIRD-PARTY-NOTICES exist, so release archives would ship without the licence texts the binaries need |
| A4-7 | S | hygiene | info | CONFIRMED | not actionable | - | History carries 4 attribution trailers and 33 Signed-off-by trailers, against the 'no attribution lines, no Signed-off-by' convention |

Refuted items (A1-7, A1-8, A1-18, A1-40, A4-4, A4-6): each was refuted by its skeptic; the refutation, with its reproduction, is in the dimension record named at the top of this file. The data handed to this synthesis carries the verdict and not the refutation text, so I do not restate any of it here.

## 3. Items that matched the earlier record

Four items were classed against the earlier passes (A1-6, A1-16, A1-30, A1-50). None is a pure regression of a fix; no item was classed prior-fixed. Where an earlier fix was incomplete, the new item is filed as **new** with a note, not as prior-fixed (triage). Earlier-record paths are as they are now after the layout move.

| Id | Class | What it matched | Where (reported by triage) |
|---|---|---|---|
| A1-6 | prior-refuted | F15 (refuted): client backoff duplication, filed again for the Retry-After-floored backoff and cancellable sleep. Also related to F05 (batch cutting, fixed) and F39 (readWait Retry-After, fixed). Triage notes F15 was refuted on facts and A1-6 is a narrower client-only proposal that a later stage may reopen. | [audit-dedup.md](../a1-round1/audit-dedup.md) line 217 (F15 heading verified by me) |
| A1-16 | prior-deliberate | Decision 91 (a retired key stays in the bindings file while a bound key was rotated from it) and R1 of the second pass. The cost A1-16 describes (the 4096-entry file filling, rotations answering 429 `principal_busy`) is stated in decision 91. | [decisions.md](../../../design/decisions.md) line 99 (verified by me), [audit-second-pass.md](../a1-rounds-2-and-3/audit-second-pass.md) R1 (verified present) |
| A1-30 | prior-deliberate | "What is open on purpose": the CLI's minor items (some verbs cannot be interrupted for 30 s; `read` and `tail` exit differently on Ctrl-C), and F50 (fixed: a second signal ends the program). Triage notes the "exit 0 with a partial dump" framing is sharper than the earlier record describes. | [audit-second-pass.md](../a1-rounds-2-and-3/audit-second-pass.md) line 93 (verified by me) |
| A1-50 | prior-refuted | F62 (refuted): the README's description of `internal/streams`. | [audit-docs.md](../a1-round1/audit-docs.md) line 217 (F62 heading verified by me) |

Related, but filed as new because an earlier fix was incomplete (triage): A1-1 (F02's fix missed one site), A1-38 (F52's fix left the advice unreachable), A1-49 (the protocol sentence that decision 91 left stale).

## 4. The fixes, in order


### 4.1 Merged fixes

Order is the order of the commits on `main` (`git log --reverse 9be05ef..HEAD`, verified). Each was made in its own worktree and passed the per-fix gate with the fuzz step skipped (`FUZZTIME=0`, which ends the gate as PARTIAL by design); the fuzz targets of each touched package were run for 20 s separately by the fix-skeptic where the package has any (reported). "Rung" is the least-code rung the fixer reached. "Residual" is what the fix-skeptic left open; none of these is a new finding.

| Order | Id | Commit | Rung | What changed | Residual |
|---:|---|---|---|---|---|
| 1 | A1-10 | `fcc309a` | minimum that works (reuse quill's `Reader.Stat().First`; one `max()`) | Run clamps the commit-back to the larger of the relay's mark+1 and the edge's first retained sequence, so the lost range becomes a recorded gap instead of `ErrOffsetRange` on every start. | The relay-lost-records warning still fires in the purely local gap-crossing case, where it is a false alarm (pre-existing). If more segments go between Stat and Commit the next start re-reads First, so it cannot wedge (inferred). |
| 2 | A1-14 | `aecf604` | minimum that works (a local flag; the notice moved after Unlock) | The stream-eviction notice is written after the topic mutex is released. | The lease-table logging under the lease lock is untouched (not demonstrated by the audit). |
| 3 | A1-19 | `0878dcd` | minimum that works (one helper, `commitAfterAck`) | After an ack, if edge retention passed the batch, commit to the first retained record and log the gap as last+1..first-1; Run no longer stops. | The gap path's own commit can hit the same error if retention moves between the gap read and the commit; the restart then reports the right range, so it does not over-report. |
| 4 | A1-21 | `d37605f` | minimum that works (a 9-line `watch` on the checkpoint tick, reusing the failure path) | An idle failed log is taken out of service within one checkpoint interval. | Up to one interval of delay is inherent. The first append after a failure answering 500 rather than 503 is a separate observation, untouched. Decision 41's wording is now slightly behind (decisions are on the stop list). |
| 5 | A1-23 | `391079b` | reuse (`lockFileWithin`, `ErrUnavailable`) | Store changes take the bindings file lock first, for at most 5 s, and the mutex only after. | Operator commands now fail after 5 s on a held lock; a burst of ~64 simultaneous changes could give a 500 after 5 s. Not a fair queue any more (inferred). |
| 6 | A1-24 | `9244b51` | minimum that works (one commit-only mutex) | Consumer commits go one at a time, so the cached offset ends at the relay's last. | A code comment understates the wait when many commits queue (each is bounded by the request timeout). |
| 7 | A1-25 | `a0c0bad` | minimum that works | Serve reads its limits under the server mutex at registration; Reload copies the listeners after storing the limits. | The regression test is a 1500-round stress test, not deterministic (it failed at round 0 before the fix). |
| 8 | A1-27 | `e8b8c31` | minimum that works (temp file plus hard link, stdlib) | A key file is written and synced under a temporary name and linked into place, so a crash leaves nothing, or the whole file, at the final name. | The no-hard-link fallback keeps the old behaviour (not run). A `.new` already torn by an older binary is not healed by Rotate. A crash was simulated by a test hook, not induced. |
| 9 | A1-32 | `5f59a3b` | minimum that works | A stop during start-up or a reload is acted on and logged at once (exit 0). `Reload` aborts between topics once `Close` has begun. Docs and the generated reference updated. | One huge topic's open or rebuild inside Reload is still not interruptible. Runs were at reduced scale (300 and 200 topics) on one macOS host. |
| 10 | A1-37 | `0e3cda9` | minimum that works | `config.Async` returns a `flush(timeout)`; the daemon drains the queue and the dropped count before exit. | Records logged by an abandoned background open after the flush are still lost; a stderr stuck longer than 2 s still loses the tail. |
| 11 | A1-2 | `7e59ba8` | minimum that works (a test through existing seams, plus comments) | A test fails when the sync linger is removed (16 queued requests must share the first flush). | Throughput on Linux and the 4 to 30 times figure were not reproduced by anyone. |
| 12 | A1-47 | `dca4ebf` | minimum that works (tests only) | Three tests assert the 416 gap code and range, the idle-connection cut and the late-response cut. | One wait in the late-response test has no timeout, so a regression would hang until the test deadline. |
| 13 | A1-9 | `b4fb4b8` | minimum that works (one test) | A test ties every default stated in a config doc tag to the code's constant, with a guard that fails on an unclassified new field. | Quill-owned rows were exercised by doc-tag edits and by a skeptic's scratch module copy, not by the fixer. |
| 14 | A1-1 | `5146708` | reuse (`codec.DecodeHex`) | `Client.Streams` decodes a stream id with the shared helper. | No client test calls Streams with a bad id; equivalence rests on a 500,000-string comparison. |
| 15 | A1-5 | `2d0e5e1` | reuse (the existing `keystest` package) | One shared locked buffer and one poll helper replace four buffers and several polls. | Dedup is partial on purpose: some polls (log on failure, stop on another channel, different shape) keep their own loops, and the package doc says why. |
| 16 | A1-26 | `0374fd6` | minimum that works (log inside Reload and return nil) | A removed topic's failed close is logged at error level and Reload returns nil, so the daemon no longer logs "not changed" for a change that is live. | After a close failure the daemon reports `complete=true` plus an error line (accurate, since the change is live). The failure was injected through a wrapper, not a failing disk. |
| 17 | A1-28 | `f636ccf` | minimum that works (one `min()`) | `FlushBytes` defaults to the smaller of 8 MiB and a `MaxBufferBytes` the topic sets. | Decision 75 and architecture.md still say a fixed 8 MiB unless the topic sets one; slightly loose for a library embedder. The config file cannot reach this case. |
| 18 | A1-29 | `e792af8` | minimum that works | The bindings writer refuses an encoding over the reader's 4 MiB limit; `by` is limited to 200 bytes of printable UTF-8. protocol.md states both. | The `by` cap alone does not bound the file (JSON escapes `<`, `>`, `&`), so the size guard is load-bearing. The `MaxEntries` doc claim that a token can always be redeemed may be false for a file near 4 MiB (inferred). The CLI now refuses a long or non-printable `-by`. |
| 19 | A1-36 | `3a26e93` | minimum that works (kept in the daemon's reload; `Rekey` has no logger and changing it would change the exported API) | A SIGHUP that moves the relay to an unannounced key logs a warning and `key_announced=false`. The swap is not refused. userguide.md updated. | Best-effort: a swap by restart with `next_key` removed is not detected. The lockout still happens; the warning states the cost. |
| 20 | A1-4 | `e758de2` | minimum that works | The quill-ship and quill-relayd reference sections are held to the flags and signals those programs declare, by new tests. | Not tied: per-verb synopsis lines, flag usage text against the Meaning column, exit-code prose, package-doc comments. A signal added inline in `main` rather than through the named values is not caught. |
| 21 | A1-41 | `4537556` | minimum that works (wording) | Line limit, refusal table (405 and 409 rows; 408 excluded from "4xx"), examples README and the order of limit checks corrected. | The architecture sentence that the body size is checked before the body is read holds only for a declared Content-Length; a chunked body is bounded during the read. The roughly 30-byte framing figure was not re-measured. |
| 22 | A1-42 | `3bd9344` | minimum that works | The six-rotations-a-minute limit (429 `rate_limited`) is stated in protocol.md and scope.md. | userguide.md still lists the 429 causes without rotations (loose, not false). |
| 23 | A1-44 | `40043ff` | minimum that works (one row) | scope.md describes `Server.Stat` as built. | The row says "refusal counts by code" without naming the connection-refusal counter. |
| 24 | A1-45 | `e258a41` | minimum that works (four wording edits) | G9, the limits row and decision 14 say "per principal and topic"; the write timeout is a fixed 2 min 30 s. | Edited numbered decision and guarantee text as a wording correction (stop-list judgement call: revert the decisions.md hunk and the G9 hunk if the owner reads the rule strictly). "Fixed" is loose for an operator-configurable default. |
| 25 | A1-46 | `39addaa` | minimum that works | Decisions 48 and 52 state 256 slots and 1 GiB (and 256 idle followers); decision 83's list of reworded rows includes 48. | Historical records under docs/audits keep the old figures, as intended. |
| 26 | A1-48 | `dad9795` | minimum that works | protocol.md says a request the HTTP layer cannot parse is answered before the handler runs, with a plain-text 4xx or, over HTTP/2, a closed connection. | A comment in `internal/wire` still says every response that is not a success has a JSON body. |
| 27 | A1-49 | `7e40abc` | minimum that works (one sentence) | protocol.md says an expired binding stays as a link while another binding was rotated from it, and counts toward 4096. | No link count was added to `enrol list` (a CLI output change). |
| 28 | A4-1 | `d76daac` | minimum that works | The release script unsets `GOFLAGS` and `GOEXPERIMENT`, exports `GOFIPS140=off`, and refuses a `GOFLAGS` or `GOEXPERIMENT` held in the go env file. | `GOROOT`, `GOARM`, `CGO_*` and `GODEBUG` left unpinned (inert for the four targets; inferred, not run). |
| 29 | A4-2 | `89c5c2d` | one line | The release script refuses a version that is not `v0.y.z` (optional pre-release suffix) or whose tag is lightweight. | None noted. All real tags v0.1.0 to v0.1.5 are annotated, so none becomes unbuildable. |
| 30 | A4-5 | `afe7f3c` | minimum that works (one shell loop; one job-level `if`) | CI runs govulncheck for all four shipped targets; the issue-link check is skipped for the dependabot actor. | The exemption keys on the actor, not the PR author. The dependabot-body premise is inferred, and the new CI steps have not run on GitHub yet. |

Test and doc fixes carry no failing-before regression test; for those the fix-skeptic shows equivalence (the diff touches no production file) and, for test-only fixes, that mutating the production code makes the new test fail. Fixes of production code each name the failing-before test in the commit and in the dimension record.

A1-4, A1-5, A1-9, A1-32, A1-41 and A4-1 were redone after a first attempt was rejected by a fix-skeptic check (reported by the fixers); the first attempts survive on unmerged local branches (verified present, not examined). Only the reworks reached `main`.

### 4.2 Fix rejected; the finding stays open

The rejected commits are the tips of `a1r4-a1-20-rework` and `a1r4-a1-3-rework`; those and the first-attempt branches `a1r4-a1-20` and `a1r4-a1-3` exist locally and none is an ancestor of HEAD (verified).

| Id | Rejected commit (not on `main`) | Why |
|---|---|---|
| A1-20 | `9a94d15` | The one-line change fixes the sibling-cancel half, and its test fails before and passes after. But removing the per-principal replacement also removes the only bound on rotation. With 7 keys held, all 7 can each get a rotation token and all 7 redeem, so the principal ends with 14 keys (reproduced against both commits: 8 before, 14 after). That breaks the stated bound of at most 8 keys including retired ones (store.go:30-33, protocol.md:375, decision 68). A proper fix counts pending rotation tokens in `held` at Issue, or enforces the cap at Redeem for rotation tokens, with a test for the concurrent case. Part 2 of the finding (the expired-link loss) is held under decision 91 and should be filed separately. |
| A1-3 | `f6a3de5` | The doc-only rewrite of the syncLinger comments and decision 75 is right (the loop adds a nominal tenth of the limit per pass and does not measure elapsed time), but docs/architecture.md:73 still says the linger "waits, for at most a millisecond". The fix needs one more hunk there. Otherwise the claim holds: only comments changed, no exported change, and the measured 1.3 ms matches. |

### 4.3 Not actionable

A4-7: history carries 4 attribution trailers and 33 `Signed-off-by` trailers, against the convention of no attribution lines and no `Signed-off-by`. Triage classed it not actionable (rewriting history is outside this wave; inferred). Note the contradiction in the prompts that explains it (section 8, item 2): the build prompt required `Signed-off-by`, and the last such commit is dated 2026-11-14 (reported by the supply-chain lens).

## 5. Held items

15 items are held: confirmed or plausible, not fixed in this wave. The owner-decisions ledger, [../../decisions/stage2-owner-decisions.md](../../decisions/stage2-owner-decisions.md), holds **17**: these 15 plus A1-3 and A1-20, whose fixes were rejected (section 4.2). It gives, for each, the claim, the evidence, what a fix would change, a recommended answer and the fix written out; read it for those. It was written by a separate task and carries its own labels (reported by that file; I did not re-read each entry). What it says about why each is held is condensed in the last column below. Its definition: the change alters behaviour, a numbered guarantee or decision, a configuration rule, an exit code or an output shape, or a fixer's change was rejected and the right one needs a call. None of them argues against a protected decision (reported by that file).

Ordered by severity, then id:

| Id | Severity | Kind | Verdict | Title | Why held (reported by the owner-decisions ledger) |
|---|---|---|---|---|---|
| A1-11 | high | security | CONFIRMED | A retired key can renew itself: it mints a never-expiring successor during grace, or re-binds itself after grace | new refusal on rotate or enrol; changes decision 68 |
| A1-12 | medium | bug | CONFIRMED | A failed or closed log's error from ReadWait is swallowed into an empty 200; the long poll neither waits nor reports, and the topic is not reopened | status 200 becomes 503 (or 416) |
| A1-13 | medium | bug | CONFIRMED | A bindings file removed after it was loaded reads as 'nobody is enrolled' and answers 401, not 503 | status 401 becomes 503; an existing test changes |
| A1-15 | medium | gap | PLAUSIBLE | After an fsync failure the in-process reopen syncs page-cache data on a fresh descriptor and counts it durable | a limit of G1 and G2; touches decisions 6, 17, 42; part is quill's |
| A1-38 | medium | gap | CONFIRMED | Docs tell a quill-relayd operator to set the topic's FlushBytes, but the daemon's configuration cannot set it (the F52 fix left the advice unreachable) | new configuration field, or the advice is withdrawn (decision 75) |
| A1-17 | low | bug | CONFIRMED | A stream touched only by duplicate retries loses that activity at a reopen or restart and can then be evicted | checkpoint format change, or a change to decisions 14 and 44 |
| A1-22 | low | gap | CONFIRMED | limits.wait is not constrained by write_timeout: a long poll longer than the write timeout is cut off with no answer | new configuration rule |
| A1-31 | low | bug | CONFIRMED | quill-relay append ignores the first SIGINT/SIGTERM and keeps reading its input; the second kills it without the stored-count message | changes the verb's behaviour on interrupt |
| A1-33 | low | gap | CONFIRMED | -check accepts a listen address that start refuses | configurations that load today would be refused |
| A1-34 | low | perf | CONFIRMED | Durations have no lower bound: checkpoint_interval 1ns is accepted and pins a core on an idle relay | per-field floors in the configuration |
| A1-35 | low | bug | CONFIRMED | Integer flags are parsed in base 0: '-next 010' is 8, '0x10' is 16, '1_0' is 10 | accepted CLI syntax narrows |
| A1-39 | low | degradation | CONFIRMED | quill-relay append reports a permanently refused record as 'appended ... may or may not be stored' and never says how many are stored, contrary to the user guide | changes CLI error output |
| A1-43 | low | doc | CONFIRMED | G2 and G4 are stated more broadly than the mechanism provides | text of two numbered guarantees |
| A4-3 | low | hygiene | CONFIRMED | quill-ship carries no version: the build stamps -X main.version into it but it has no such variable and no verb prints one | new verb, flag or log line |
| A1-51 | info | gap | PLAUSIBLE | The register and delete consumer routes have no client method and no quill-relay verb | adding an API or documenting raw HTTP only |

Also owner-relevant: A1-3 and A1-20 (section 4.2; the owner-decisions ledger holds them as "fix rejected": A1-3 needs one more doc hunk and the owner's call on decision 75's wording; A1-20 needs the cap kept, and its second half is decision 91), and the prior-deliberate items A1-16 and A1-30 (section 3).

Addressed to quill: none held. C6 and the gate notes report no finding that is quill's, and the supply-chain lens found no quill release after the pinned v0.2.1. C5 noted a possible quill side effect before its closed check (a consumer lock file created on a closed log); the window is microseconds, was not forced and was not filed.

## 6. Coverage

Eleven lens records came back, none marked missing. Each entry says what the lens checked and found clean, then what it did not cover. Detailed clean-check lists are in the lens records; here they are condensed. Claims are the lens's own (reported) unless marked.

### 6.1 Lens by lens

**A-simplify (dimension A; 3 items).** Read every non-test Go file (about 9,600 lines) by itself. Clean and kept: the sync linger (load-bearing, measured 4 to 30 times on one macOS host, not reproduced elsewhere); the bindings snapshot size-and-mtime compare (mutation fails a golden test); the split of `limitConn.Close` and `end` (mutation panics a timer goroutine); the `errStorage` case in `classify` (looks like a duplicate of the default, is not); `go build`, `go vet`, `gofmt -s`, `staticcheck` all clean; `deadcode` lists only exported client methods and `keystest`; every `Limits` field and test seam is read. Tried and dropped: removing the stream table's counter (+1 line, no saving). Did not cover: the Linux hosts (all timings are darwin arm64); scope.md and protocol.md only by grep; quill's source (statements about quill's Scan and Sync are inferred from the relay's comments and from mutation outcomes); concurrency beyond what a simplification touches; the live tier, hack/, build/ and the docs.

**B-dedup (dimension B; 6 items).** Static lens. Clean: the temp-fsync-rename write is already one package with three callers; shipper state is quill's consumer file; bounded read plus strict decode is shared (a merged helper was not recommended); name and ID validation is shared; one `classify` maps every ingest error; `control[T]` serves the JSON handlers; key-store mutation goes through one `change`; checkpoint encode and decode share validation; the config-to-server mapping is guarded by a test; exactly three TLS config constructions, which differ in nearly every field; one client request path. Considered and not recommended: nine items, among them moving the test fakes into a shared package (would change decision 18), one shared real-relay test harness, a shared signal preamble, a merged fixed-window limiter. Did not cover: dynamic behaviour (no full suite, `-race`, or live run by this lens); `internal/streams`, `logbudget`, `limitListener` skimmed, not read line by line; fuzz and golden files not compared; docs not compared for duplicated tables; line savings are counted estimates, not prototypes.

**C1-ingest-and-rebuild (dimension C; 4 candidates).** Clean: duplicate acknowledgement waits on the original's sync; the mark advances only after a successful append; racing copies serialise on the topic lock; a multi-batch partial store cannot return too-large from quill; sequence overflow near 2^63 (scratch run); gap recording; checkpoint older, ahead, foreign, damaged or removed; rebuild across a retention gap (cannot spin; 2,000,000 records of 200 B in 0.67 s warm); linger bounded; close and remove mid-request; stream-table snapshot cost (88 ms at 1M streams, under 10 ms at the scale target); parsers' length checks. Full `-race` run of the listed packages passed. Did not cover: fault injection on real hardware (the fsync-failure item, A1-15, is inferred from kernel semantics); client and shipper concurrency discipline (two in-flight requests per stream; follows decision 5, not filed); lease, read, auth and enrol code; append throughput under concurrency (benchmark abandoned as uninformative on that host); a topic removed while its reopen goroutine retries (reading only).

**C2-reads-leases-limits (dimension C).** Clean: reads never return past the durable head and never skip a gap; extreme `from` and `wait` values; long-poll cancellation and release under client disconnect; waiting-read bound and slot accounting; lease invariants under a 3 s, 12-goroutine, `-race` storm; the quill consumer lock released on expiry, release, Reload removal and Close; no goroutine, timer or connection left after Close; connection accounting; limits checked before the body; authorization before topic lookup; Reload failure and Close ordering. Full `./server` suite passed with `-race`, run alone. Did not cover: enrolment limits beyond reading (the shared empty-principal slot bucket was read, not reproduced, not filed); HTTP/2 under many streams; clock stepping against lease expiry (existing tests read, not re-run); the Linux hosts and containers; no soak or load run to the limits; a Serve racing Reload was noted in reading and not filed by this lens (C5 filed it as A1-25, fixed).

**C3-clients-and-shipper (dimension C; 2 candidates).** Clean: the Producer's retry per answer (200, 4xx, 413, 429, 503, Retry-After in both forms); cut connection before and after the ack; 413 halving; buffer bound and backpressure; Close racing Append and Sync; the shipper commits only after an ack; wiped and restored edge logs; reset; Reader and Follow after a gap; the consumer's lease handling; key-file save and pin acceptance; the CLI's exit codes. `go test -race ./client ./ship` passed alone; one crash test with a throughput floor failed under load and passed alone. Did not cover: server-side dedup and lease enforcement (rests on protocol.md); the Linux hosts and containers; real network fault injection beyond the in-process cuts; clock skew on HTTP-date Retry-After; stream expiry seen by a long-idle producer (left to the server lens); `Reader.Records` ending silently on an empty non-waiting answer (not shown reachable); fuzz targets and benchmarks not run.

**C4-keys-enrolment-access (dimension C; 5 candidates).** Clean: only `*Keys` can authenticate outside a test; token single use under 32-way concurrent redemption across two Store instances; no lost update between relay and CLI; reload after an edit; token expiry and canonical parsing; identical refusals for every refused redemption; revoke follows `rotated_from`; access-rule table (11 cases), strict decoder, authorization order; handshake shape-only check; the two-step relay key rotation (reading); client Enrol and Rotate (reading); key and bindings file handling. Did not cover: real clients and relays on the Linux hosts or in containers (everything in-process or by reading); the CLI verbs and SIGHUP sequence (read only for how they call the Store); the full 4096-entry path (run at 200 and at a patched 100; the 4096 size is estimated); NFS or other filesystems where flock is not honoured, a crash between rename and directory sync, an in-place edit with a coarse mtime; a stale in-flight response re-adding a retired relay pin (inferred by design, not filed); long requests after revocation; timing side channels of the enrolment route. Note: this lens's returned record had its prompt-issue list embedded in its coverage note (see section 7).

**C5-concurrency-and-crash (dimension C; 5 candidates).** Clean: server chaos under `-race` (8 runs of 5 s: injected faults, Reload loop, retries racing originals, Close and restart; no acknowledged record missing or doubled); lease chaos through real TLS; Close under load (27 to 77 ms); a producer API hammer (5 runs); lock order read end to end (no cycle); checkpoint versus Close versus Reset; lease lifecycle; reopen versus Reload removal versus Close; dedup under concurrency; check-then-act against the filesystem; other shared state; goroutine, timer and channel lifecycles in client and ship. Baseline `-race` of the main packages passed apart from three tests that failed under load (port exhaustion; a throughput floor) and passed alone. Did not cover: Linux hosts and containers (flock, fsync and rename ordering under real power loss); file-descriptor exhaustion (each lease holds a handle; bounded by reading, not tested); HTTP/2 specifics; wire parsers and the CLI; the edge writer; a shipper against a crashing edge writer (reading only); a stale write by a request that found its log before it closed (microsecond window, not forced, not filed; if real it is a quill side effect before its closed check and would be held for quill).

**C6-daemon-and-commands (dimension C; 9 candidates).** Clean: configuration strictness (duplicate and escaped names, unknown and wrong-case members, trailing data, BOM, comments, invalid UTF-8, numbers for durations, overflow; all refused); negative values; `-check` touching the root (it does not; nothing is created); SIGHUP with each of the four files bad; quill-relayd exit codes; record output over every Unicode scalar value and every byte (ASCII-only JSON, exact round trip, no raw control or bidi character in text); time and ttl parsing; interrupted enrol and rotate; the async logger during a run; the relay's own logger call sites (none holds a topic or server lock). Did not cover: a second signal during a long drain (the harness ignores the second SIGINT, so use SIGTERM or a pty); a stalled stderr against the relay's synchronous logger; quill-ship verbs and the request paths; Linux behaviour (the 105 s start-up of 1500 topics is a macOS/APFS figure); the octal reading of `-next 010` (inferred from `strconv` base 0); a real kill inside key-file creation (simulated by creating the file).

**D1-user-docs (dimension D; 4 candidates).** Clean: docs/reference.md regenerated and identical; every default in the reference's configuration table against the constants; introduction.md run top to bottom; user-guide flows (check, SIGHUP add and remove, SIGUSR1, SIGTERM, enrolment, rotation, revocation, relay key change, commit, paging, gaps, reset); quill-ship run, reset and the 413 case; the examples; the Go snippets compile; every relative link in README, docs and examples resolves; `build/quill-relay --dev` makes four archives, `SHA256SUMS` and an SBOM; exit codes; access-rule table; refusal-table statuses; client library claims. Did not cover: the Linux hosts and containers (everything on one macOS host); everything under docs/audits (the README status paragraph and the benchmark figures in the user guide are reported, not reproduced); items needing long runs or hosts (1024-stream default, 30 s revocation bound, a lease timing out, 4 MiB by 256 memory arithmetic, restore from backup, the dedup-incomplete stat after a rebuild across a gap); protocol.md and design docs only to resolve a cited statement; unexported comments in `internal/` not read systematically.

**D2-design-docs (dimension D; 9 candidates).** Clean: protocol worked examples re-derived with an independent script (envelope, record frames, ack, enrolment token); append, ack, frames, checkpoint, envelope against protocol.md field by field; JSON control bodies; status table rows and Retry-After values; the order of checks 1 to 8; scope limits table defaults (all match apart from the two rows fixed as A1-45); decision rows 5 to 94 spot-checked; the build prompt's out-of-scope list (no replication, groups, streaming, client-created topics, compression; only quill as a dependency); every guarantee has a named test (T1 to T26); three mutation runs showing G3's duplicate clause and G5's protected-consumer clause are asserted, the latter by the delivery test and not by T19; rewind tests; access rules; keys and bindings. Did not cover: the live tier and the full gate (only `-short` runs inside mutation runs; no claim that the unmodified suite is green at HEAD); threat-model and timing properties, quill, fuzz quality and benchmarks (other lenses); auth-options.md and review.md; whether the user guide already states G2's eviction caveat; the Linux hosts and containers. **Independence limit:** a grep exclusion pattern failed and about 12 lines of an earlier FlushBytes finding under docs/audits were displayed; the lens had formed A1-38 from the config source and the decisions before that and verified it by its own run, but A1-38 may not be independent of the earlier record. An observation not filed (inferred): unenrolled keys share one request-slot bucket for the empty principal, so a few addresses holding slow enrolment requests could keep new enrolments at 429; for the W2 threat-model lens to confirm or dismiss.

**supply-chain (dimension S; 7 items).** Clean: `go mod verify`; the module graph is this module plus quill v0.2.1 and `go.sum` matches the public checksum database; no import outside the standard library and quill; quill v0.2.1 is the newest tag and the sibling checkout is byte-identical to the cache copy; govulncheck v1.9.0 clean for host darwin/arm64 and for linux/amd64, linux/arm64 and darwin/amd64 (go1.27.4 is the newest stable release); toolchain pin agrees across go.mod, the gate script, the release script and CI (CI by reading setup-go's source, not a CI run); the release script refuses a dirty, untracked or untagged tree; `-trimpath`, `CGO_ENABLED=0`, `GOAMD64=v1` and the version stamp are in the binaries; two builds of one tag at different paths gave identical `SHA256SUMS` and SBOM; the SBOM validates against the CycloneDX 1.5 schema (a deliberately broken copy gave errors, so the validator works); action pins equal the upstream tags and are ancestors of upstream main; workflow permissions are read-only; dependabot scope; no addresses, e-mail, local paths, tokens or keys in tracked files or the 163 commit messages by the heuristic screen; only fuzz corpora in testdata; file modes. Did not cover: running CI or reading the repository ruleset; cross-host reproducibility (one macOS arm64 host, two paths; a Linux or container build was not compared, nor a build without `.git`); the gate, the tests and the live tier; the built Linux binaries were not executed; the "names the project never uses" screen used a heuristic list (the prompt gives none) and may miss a name; GitHub-side state; macOS signing and notarisation; licence compliance (left to the owner).

### 6.2 What no lens covered, and every cap or limit applied

- **The two remote Linux hosts were not used by any lens or by the gate in this wave** (reported by each lens; the live tier ran in local containers only). Every timing and every flock, fsync and signal result is from one macOS arm64 host with Go 1.27.4, except the container runs below. The ext4 durability statements, Linux signal behaviour and the file-descriptor default are therefore unchecked (inferred gap; the user made the hosts available, and no lens task told its auditor to use them).
- **Lens count.** The task asked for coverage of 12 lenses. Eleven entries exist in the data (A, B, C1 to C6, D1, D2, supply-chain), and the prompt's W1 section defines the same eleven (ten headings, D1 and D2 sharing one). I cannot identify a twelfth. No lens is marked missing; if a twelfth was intended it did not run, and it is listed as an open question rather than as covered.
- **No silent caps.** Caps and limits applied, all stated by their lens: A1-32's fix check ran 300-topic start-up and 200-topic reload against the auditor's 1500-topic scale; the 4096-entry bindings path exercised at 200 and at a patched 100 (C4); `-short` for server, client, command and ship tests inside D2's mutation runs; a 3 s lease storm and 5 s chaos runs (C2, C5); the per-fix gate with the fuzz step skipped (`FUZZTIME=0`) and 20 s fuzz per touched package instead; five `-race` repeats per touched package, except where a fix-skeptic notes it ran a package fewer than five times.
- **Triage checked by reading, not by running** (triage notes): about 35 of the 60 candidates (counted from triage's list) were re-read at `9be05ef`; auditor reproductions (scratch tests, timing runs, container and ssh runs) were **not** re-run by triage and are labelled reported. Fix-skeptics did re-run their own fixes (verified by them).
- **Auditor behaviour to know when weighing independence.** C1 saw five subject lines of git log that mention earlier audits (not used). C6 ran a pattern-based `pkill` twice before switching to PID-targeted kills, and printed 30 characters of one unredeemed token, which hold only the public pin. D2's exposure is in section 6.1.
- **Lens returns with a malformed record:** the C4 and D2 coverage notes carry their prompt-issue lists inside the note text rather than in the prompt-issues field. I have taken those lists from the notes (section 7).

### 6.3 Gate and live tier (reported by the driving session's gate runs)

- Gate A: green; the data records `green: true` with no per-step results, so the step list is not reproduced here. No containers touched.
- Gate B, live tier (T25), under decision 84's rule (green if one of up to three consecutive runs passes in full): **3 edges passed first try** (112 s) and **8 edges passed first try** (333 s). `container ls -a` was empty before and after each run. All eleven scenarios passed in both. One observation, no finding filed: the follower scenario took 213 s at 8 edges against 1.2 s at 3, reading 9,842 records against 536 (about 46 records a second; inferred to be the backlog, not a hang, and not profiled). A W2 look at remote-read throughput is suggested. A two-for-two pass is weak evidence of stability given decision 84 was written after the tier flaked on an unmodified tree.
- Layout commit `254e6d5` moved the earlier records to the house layout (passes, reference, decisions); reported verified: 115 relative links checked, two reported breaks are false positives in prose that contains Go code, no stale old path in any tracked file. Not strictly documents-only (three Go files, the gate script and the CI workflow changed, comments only; no test reads an audit file by path).

## 7. How the 58 items were made

60 candidates came back from the lenses. Triage merged four pairs (c1 and c6 into A1-1; c9 and c38 into A1-27; c19 and c31 into A1-26; c41 and c45 into A1-38), split two (c24 into A1-16 and A1-49; c44 into A1-41 and A1-50), and c18 and c49 share the write-timeout defect (A1-22 lists both sources; c49 also gave the separate doc item A1-45). That gives 51 items numbered A1-1 to A1-51 and 7 numbered A4-1 to A4-7, 58 in all. Which merged candidate became which id is as triage reported it; I have not re-derived the mapping. The arithmetic holds: 60 candidates, less four merges, plus two splits, is 58.

Triage rulings it flagged as uncertain, for the owner (candidate numbers are triage's; I map a number to an id only where the item is unambiguous, otherwise I leave the number):

- c5 as prior-refuted: F15 was refuted on facts, but c5 is a narrower, client-only helper proposal that a later stage may reopen. I read this as A1-6 (inferred).
- c22, kept at high (this is A1-11): the retired key's authority outliving retirement is real (read at the Store's change and prune code, triage), but a live key can already mint successors before the legitimate rotation, so the increment is persistence past retirement.
- c24, split: A1-16 (prior-deliberate; decision 91 states the cost verbatim) and A1-49 (only the protocol sentence is new).
- c26 (A1-20), one item: its second part is the "replaced if their key enrols again" clause of decision 91.
- c32, prior-deliberate (A1-30): the owner accepted the CLI items on 2026-11-16, but the "exit 0 with a partial dump" framing is sharper than the earlier record.
- c33 and c34, new: F50 fixed only the second signal.
- c43, downgraded from medium to low; c14, kept medium on low confidence (inferred from kernel behaviour, not reproduced; I read this as A1-15).
- c8 and c10 marked not actionable (the candidates themselves advise against); c7 and c11 actionable.

## 8. What proved wrong in the audit prompt, or did not fit it

Reported by the lenses, the fix and gate tasks and the layout task, and verified by me where marked.

1. **Lens count.** The task text says 12 lenses; the prompt defines 11 (section 6.2). Verified against the prompt's W1 headings.
2. **Signed-off-by.** build-prompt.md line 30 requires `Signed-off-by` ("Commit in small steps with Conventional Commits and `Signed-off-by`", verified) while the audit rules say no `Signed-off-by` and no attribution lines. History has 33 `Signed-off-by` and 4 attribution trailers (A4-7). The convention changed partway and the prompts do not say which side governs the history.
3. **The "do not read docs/audits" rule is not enforced by the recipe.** `git archive HEAD` copies docs/audits into every scratch copy, and a grep exclusion that works in one shell (a glob or a leading `./`) fails in another. Two lenses saw earlier-audit text (D2, C1). The reliable form is `grep -r --exclude-dir=audits --exclude-dir=_scratch`, with quoted globs; suggest putting it in the prompt. Listing a parent directory from a scratch copy also shows other agents' scratch names (A-simplify): list only the label directory.
4. **"Never create a git tag"** cannot hold for the release-script checks (they refuse an untagged tree and build one tag twice). Tags were created only in a throwaway scratch copy with its own repository; none in the real one.
5. **"No path or file name" against "cite file:line".** Read as: repository-relative paths are allowed, absolute and home paths are not. Also, the commit identity "that git log shows" cannot be had in a fresh `git init`; lenses passed an explicit name and address on the command line, touching no configuration.
6. **Update every reference against point-in-time records** (layout task): where an earlier record quotes an old path as an anchor, both cannot hold. Paths were updated and a sentence was added to docs/audits/README.md.
7. **No list of the names the project never uses.** The prompt (decision 22) does not name them, so the screen in the supply-chain lens is heuristic. The owner's list is needed for a complete screen.
8. **No scratch path on the remote hosts and no instruction to use them** in the lens tasks, although section 0a makes them available. None were used.
9. **No ledger mapping G1 to G10 to tests outside docs/audits** (D2): the mapping was rebuilt from T-number comments in test headers. Either put the mapping in docs/design or say a lens can rebuild it.
10. **Output schema gaps:** no field for "lines saved" or for load-bearing call-outs (A-simplify put them in the claim and in the clean-check list); the `semantic` flag's meaning is unclear for a doc-only wording change to a guarantee (D2 set it true); "lines saved" cannot be exact without prototyping (B).
11. **Tooling on this host:** no `timeout` and a BSD `sed -i`; zsh fails an unquoted `--include=*.go`; `GOWORK=off` must be exported on every call because the shell does not persist and a `go.work` exists above the repository; a bare `go doc` fails without it. A long foreground test (5000 rotations) overruns the tool timeout. Running several full `./server` suites at once exhausts ephemeral ports ("can't assign requested address"), and `client/crash_test.go` asserts a throughput floor that fails under load; the re-run-alone rule resolved every case. A wave should not run the full server suite in parallel.
12. **"Run every command and example"** (D1) includes items that need long runs or the hosts; those are listed as uncovered, not faked.
13. **The environment banner says the working directory is not a git repository.** It is one (verified: `git rev-parse` prints its root, HEAD `254e6d5`). Several lenses noted it.
14. **Process residue:** first-attempt fix branches (`a1r4-a1-*`, ten present, some still checked out in other worktrees) were not removed and forced `-rework` and `-r2` suffixes on later attempts. Verified present: ten local branches matching `a1r4*` and eleven worktrees listed (including the main checkout). The housekeeping the user asked for is the driving session's.
