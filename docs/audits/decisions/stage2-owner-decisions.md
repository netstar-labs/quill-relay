# Stage 2 owner decisions: items held

**Every entry of wave 1 was answered on 2026-11-17; the ones still open are listed here: none.** One answer is partial: A4-7 (applied in part; whether to rewrite the four attribution commits is still the owner's call, see its entry). The answer to each entry, and the commit that applied it, is the line "Owner's answer (2026-11-17)" under the entry; the "Answer" column of the summary says applied, applied in part or open.

This file is the ledger of the items stage 2 of the audit holds for the owner. Later waves of stage 2 append to it; each wave adds its entries
below the last one and updates the summary table and the coverage statement. This is the record of wave 1 (W1).

It examines the tree at commit `254e6d5` (v0.1.5 plus documentation commits). Records are point-in-time: later commits are not reflected.
The earlier audit passes' own records are in [passes/a1-round1/](../passes/a1-round1/) and
[passes/a1-rounds-2-and-3/](../passes/a1-rounds-2-and-3/). The index of this directory is [README.md](README.md).

**What held means.** A held item is a finding that the stage confirmed (or found plausible) and did not fix on its own, because the change
alters behaviour, a numbered guarantee, a numbered decision, a configuration rule, an exit code or an output shape, or because a fixer's change
was rejected and the correct one needs a call. Nothing here had been changed in the code or the specification when the wave wrote it (the entries are as of the wave; the owner's answers, added on 2026-11-17, record what was changed afterwards). Each entry gives the claim, the
evidence, what it would change, a recommended answer, and the fix written out (files and the change) so that approving it is a matter of saying
yes. Where the owner answers, record the answer and its date under the entry.

**Labels.** Each claim is marked *verified* (read at the exact lines in the tree at `254e6d5`, or run), *reported* (stated by an auditor or
skeptic run that was not repeated here, or by a document, which is named) or *inferred* (with what it rests on).

**Line numbers.** The auditors cited lines from the snapshot they read; several files have moved since (documentation commits landed in between).
Where I re-read a line at `254e6d5` I cite the current line; otherwise the citation is by function and file, and the number the auditor gave is
reported, not re-read.

## Protected decisions

Evidence against decisions 2, 3, 12, 18, 19, 25 or 27 is reported here and never acted on. **No held item argues against any of them**: every
item's recorded `owner_decisions_touched` is empty. Decision 27 appears once, in A1-11, as backing for the key lifecycle, not as a target.
Decisions that held items would change or amend are listed per entry (68, 75, 91 and the numbered guarantees G2 and G4 are the ones touched;
none is on the protected list).

## Summary

18 items are listed (17 held by the wave, plus A4-7, which the wave recorded only and which is listed because a public flip needs the owner's call). None was arbitrated (no skeptic disagreement on the existence of a defect was left unresolved by a vote; two items are
PLAUSIBLE where no run was possible).

| Id | Title | Kind | Filed | Skeptics (severity) | Final | Why held | Answer |
|---|---|---|---|---|---|---|---|
| A1-11 | A retired key can renew itself | security | high | medium, medium | CONFIRMED | new refusal on rotate/enrol; changes decision 68 | applied |
| A1-12 | A failed log's ReadWait error becomes an empty 200 | bug | medium | medium, medium | CONFIRMED | status 200 becomes 503 (or 416) | applied |
| A1-13 | A removed bindings file reads as empty (401, not 503) | bug | medium | medium, low | CONFIRMED | status 401 becomes 503; an existing test changes | applied |
| A1-15 | After an fsync failure the reopen counts page-cache data durable | gap | medium | low, medium | PLAUSIBLE | limit of G1/G2; touches decisions 6, 17, 42; part is quill's | applied |
| A1-17 | Duplicate-only stream activity lost at reload, then evicted | bug | low | low, low | CONFIRMED | checkpoint format change or decision 14/44 change | applied |
| A1-22 | `limits.wait` is not coupled to `write_timeout` | gap | low | low, low | CONFIRMED | new configuration rule | applied |
| A1-31 | `append` ignores the first SIGINT/SIGTERM | bug | low | low, low | CONFIRMED | changes the verb's behaviour on interrupt | applied |
| A1-33 | `-check` accepts a listen value start refuses | gap | low | low, low | CONFIRMED | configurations that load today would be refused | applied |
| A1-34 | Durations have no lower bound | perf | low | low, low | CONFIRMED | per-field floors in the configuration | applied |
| A1-35 | Integer flags parse in base 0 | bug | low | low, low | CONFIRMED | accepted CLI syntax narrows | applied |
| A1-38 | Docs advise setting `FlushBytes`, which the daemon cannot set | gap | medium | low, medium | CONFIRMED | new configuration field, or the advice is withdrawn (decision 75) | applied |
| A1-39 | `append` hedges and miscounts after a permanent refusal | degradation | low | low, low | CONFIRMED | changes CLI error output | applied |
| A1-43 | G2 and G4 are worded more broadly than the mechanism | doc | low | low, low | CONFIRMED | text of two numbered guarantees | applied |
| A1-51 | Register and delete consumer routes have no client or verb | gap | info | info, info | PLAUSIBLE | adding an API or documenting raw-HTTP only | applied |
| A4-3 | `quill-ship` carries no version | hygiene | low | low, low | CONFIRMED | new verb, flag or log line | applied |
| A4-7 | History carries 33 `Signed-off-by` and 4 attribution trailers | hygiene | info | info, info | CONFIRMED | accept the history as it is, or rewrite and re-tag before a public flip (a repository history and tag decision) | applied in part |
| A1-3 | The linger's "at most 1 ms" is nominal | doc | info | info, low | CONFIRMED | fix rejected; one doc hunk missing; decision 75 wording is the owner's | applied |
| A1-20 | One key cancels a sibling's rotation; re-binding an expired link key cuts revocation | bug | low | low, low | CONFIRMED | fix rejected (cap bypass); part 2 is decision 91 | applied |

Prior-classed items (prior-fixed, prior-refuted, prior-deliberate): none of the 17 is classed prior. Every one is class `new`. Two matched
prior records only in part and are listed with what they matched: A1-17 (decision 89 / R3, R4 made the clock steady and kept `used = LastSeen` at
load; duplicate-only activity was not considered) and A1-20 part 2 (the "replaced if their key enrols again" rule written into decision 91 is
prior-deliberate). A1-15 questions the F24 fix (`21ade62`, `syncTail`) rather than repeating it; A1-38 is an incomplete fix of F52 (`d693476`,
docs only); A1-39 is an incomplete fix of CLI-F2; A1-31 follows F50. These are reported from the findings, not re-read in the passes.

---

## A1-11 Retired key renews itself (security)

- **Claim.** Neither `Store.Issue` nor `Store.Redeem` refuses a retired or expired key as the subject of a rotation. A key inside its grace can
  mint a successor bound with no expiry; a rotation secret issued late in grace can be redeemed by the expired key itself, re-binding it
  permanently.
- **Grounds.** Verified: `internal/keys/store.go` `Issue` (retires branch, `:376-` at HEAD) counts only live keys held and never checks the
  retiring key's own `Expires`; `Redeem` (`:415-428`) refuses only a key that is bound and unexpired, deletes the key's own expired link
  (`:417`), and its retire step (`:420-427`) only shortens an existing `Expires` before binding a new `Binding` with no `Expires` and
  `RotatedFrom = *t.Retires` (`:428`). Server: `handleRotate` in `server/enrol.go` calls `Issue` with the key from the handshake; a key in grace
  is still bound and unexpired, so it authenticates. Verified by running (both skeptics, store API in scratch copies): the successor is bound
  with `Expires:0` and still valid 30 days later; an expired key redeems its own secret (`err=nil`, `Expires:0`) and is bound 90 days later.
  Reported (auditor, not re-run): the end-to-end TLS run (old cert 401 after grace, `POST /v1/enrol` with its own rotation secret 200).
- **Warrant.** Retirement works only by setting `Expires` on the old key at redemption; nothing stops a key already on its way out from starting
  or redeeming a rotation, and `Redeem` deletes the expired link and binds the same key again.
- **Backing.** Decision 68 (the old key retires after the grace period; [user guide](../../userguide.md) says programs still using it must restart
  within grace); the bindings table in [protocol.md](../../protocol.md) ("expires: when the binding ends"). Decision 27 is cited as backing for the
  lifecycle only.
- **Rebuttal.** Needs a copy of the old private key and one successful rotate call during the 24 h grace (or in the last 5 minutes for the
  self re-bind). A live key can already mint successors before the legitimate rotation, so the increment is persistence past retirement, not
  first access. Revoking the old key reaches the successor through `rotated_from` (verified by running: `Revoke(k1)` removed k2 and k3), but also
  removes the legitimate k2, so the operator must identify k3.
- **Scenario.** A copy of key file K1 exists. The client rotates K1 to K2. Within 24 h the copy-holder authenticates with K1, asks for a rotation
  and redeems it with a new key K3: K3 is bound with no expiry. After 24 h the operator sees K1 retired, assumes the copy is cut off; K3 keeps
  full access as the principal.
- **Skeptics.** REFUTE: CONFIRMED, severity medium; could not refute, ran both scenarios against the store API, found the severity overstated
  (marginality, preconditions, revocation reach). REPRODUCE: CONFIRMED, severity medium; reproduced both with a one-hour grace and a fake clock.
  No arbiter. Severity: filed high, both skeptics medium; I record **medium** as the better-supported rating (inferred from the two skeptics'
  agreement and the rebuttal's marginality), the owner may rate it on the lifecycle's purpose.
- **Disposition.** Held. Reason: the fix adds a refusal on `/v1/keys/rotate` and `/v1/enrol` and amends decision 68's rotation rules.
- **Changes.** Decision 68 (add: a retired or expired key cannot start or redeem a rotation); [protocol.md](../../protocol.md) rotate/enrol
  refusal rows; [userguide.md](../../userguide.md).
- **Recommended answer.** Yes. It makes the documented "retired after grace" true, the change is small, and it adds no capability.
- **Fix written out.**
  1. `internal/keys/store.go`, `Issue` with `retires != nil`: require the retired key's binding to exist and be live with `Expires == 0`
     (a key already on its way out may not start a rotation); otherwise `ErrRefused`.
  2. `Redeem` with `t.Retires != nil`: refuse when `key == *t.Retires`, and refuse when the binding to retire is no longer live at redemption.
  3. `server/enrol.go`: the refusal maps to the existing `enrol_refused`; no new code.
  4. Tests in `internal/keys`: (a) a key in grace calls `Issue` and is refused; (b) a secret issued before grace, redeemed after the key expired,
     is refused; (c) a key cannot redeem its own rotation secret. Then update decision 68, the protocol rotate section and the user guide.
  Alternative (not recommended): the successor inherits the retired key's `Expires`; this keeps the route open but leaves persistence bounded.
- **Reproduction.** In a scratch copy, with the package helpers `newClock`, `openStore`, `newKey` and a one-hour grace: Mint: bind k1, rotate to
  k2, advance 30 min, `Issue(..., &k1)`, `Redeem(k3)`, advance 24 days, look up k1 and k3 (k1 not live, k3 live, `Expires:0`). Self re-bind:
  rotate k1 to k2, advance 58 min, `Issue(..., &k1)`, advance 3 min, `Redeem(k1, secret)` returns nil with `Expires:0`, k1 live 90 days later.
  `GOWORK=off go test ./internal/keys -run <name> -v -count=1`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 7ac3643 (fix-skeptic: FIXED-VERIFIED).

## A1-12 A failed or closed log's error from ReadWait becomes an empty 200

- **Claim.** In `handleRecords` the arm meant for "the wait ran out or the relay is closing" is always true because `cancel()` has already run, so
  every non-disconnect error from `ReadWait` (`ErrFailed`, `ErrClosed`, a gap error) becomes `err = nil` and a 200 with count 0; the `t.fail`
  that follows is unreachable for wait errors.
- **Grounds.** Verified: `server/read.go:100-102` `ReadWait`, then `stop()`, then `cancel()`; `:116` `case ctx.Err() != nil:` sets `err = nil`;
  `:121-123` `t.fail` reached only for scan errors. Verified by running (REPRODUCE, real quill log): remove `quill.lock`, `Flush` returns
  `ErrFailed`; `GET records?from=4&wait=2000` answers 200 count 0 in 0.5-3 ms, three times, `Reopening=false Reopens=0`; only a later append
  triggers the reopen. With `over := ctx.Err() != nil` taken before `cancel()` the first read is 503 with `Reopening=true, Reopens=1`.
  Reported: 7954 answers in a second at `wait=30000`; the Reload-drops-topic variant (200 empty instead of 503).
- **Warrant.** quill's `ReadWait` returns the failure at the head instead of waiting; the relay discards it, so a reader of a dead log is told
  "no records yet" at once, repeatedly, and a read can never notice a failed log.
- **Backing.** G10 (a storage condition is a retried 5xx); [protocol.md](../../protocol.md) Reading (a gap is 416); G9 (a follower without
  backoff would spin). The comment above `scan` in `server/read.go` says a failure "is returned, so the topic is reopened".
- **Rebuttal.** No data is wrong; the next append gets 503 and starts the reopen, so a topic with a producer heals; the Go client backs off on an
  early empty answer (`client/reader.go`, reported by both the auditor and a skeptic, not read by me). Damage is for other clients, an idle failed
  topic, and `Stat`.
- **Scenario.** A topic's log fails in the background with no producer; readers loop `GET records?from=head+1&wait=30000` and get instant empty
  200s while `Stat` shows healthy.
- **Skeptics.** REFUTE: CONFIRMED, medium (by reading `$GOMODCACHE` quill: `Log.view` does not check `failed`, `Log.wait` returns it at once).
  REPRODUCE: CONFIRMED, medium (ran it, above). No arbiter.
- **Disposition.** Held. Reason: the status in these states changes from 200-empty to 503 reopening (or 416), a status-code change, though it
  restores the documented G10 row.
- **Changes.** No decision. Restores G10 and the protocol Reading row.
- **Recommended answer.** Yes.
- **Fix written out.** `server/read.go`: record `over := ctx.Err() != nil` immediately after `ReadWait`, before `stop()` and `cancel()`, and switch on
  `over` (or `errors.Is(err, context.DeadlineExceeded/Canceled)`) in place of `ctx.Err() != nil`, so other errors reach the existing
  `errors.Is(err, quill.ErrFailed) -> t.fail` path and the gap mapping. Test in `server`: a `topicLog` whose `ReadWait` returns an
  `ErrFailed`-wrapped error asserts 503 and a reopen; a second asserts a normal timeout is still a 200 empty after the full wait. The auditor
  reports `./server` passing with the change (reported, not re-run). Behaviour of `ErrClosed` while the relay is closing needs a stated answer
  in the test (inferred: 503 retry is the safe answer).
- **Reproduction.** Test `TestReproA112` in a scratch copy, outline in Grounds; `GOWORK=off go test ./server -run TestReproA112 -v -count=1`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 3eb07f9 (fix-skeptic: FIXED-VERIFIED).

## A1-13 A bindings file removed after it was loaded reads as "nobody is enrolled" (401, not 503)

- **Claim.** If the bindings file disappears while the relay runs, `Store.current` re-reads and `read` treats `ErrNotExist` as "nothing bound
  yet", so every key gets 401, which clients treat as permanent; decision 66 and protocol.md say an unreadable file is never treated as empty.
- **Grounds.** Verified: `internal/keys/store.go:180` `ErrNotExist` returns nil ("nothing bound yet"); `current` (`:239`) shortcuts only a store
  that never saw a file (`sn.info == nil`), so a vanished loaded file falls through to `load()`; `Lookup` then returns `ok=false, err=nil`;
  `server/keys.go` turns that into an unenrolled key and `server/http.go` into 401 `unauthenticated`. Verified by running (both skeptics): after
  `os.Remove` of the file `Lookup` goes from `"alice" true nil` to `"" false nil`; end to end 200 becomes
  `401 {"code":"unauthenticated","message":"no accepted credential"}`. The existing server test removes the file and writes a corrupt one at
  once, so never observes the removed state (reported by the auditor; REPRODUCE read the lines).
- **Warrant.** A file that was loaded and is now missing is a case of "cannot be read"; the code takes the first-start path and yields the 401
  decision 66 rules out.
- **Backing.** Decision 66 ("never a 401 and never 'nobody is enrolled'"), [protocol.md](../../protocol.md) ("never treated as empty"), G10.
- **Rebuttal.** A missing file is legitimate at first start; "cannot be read or decoded" arguably does not include absent; an existing store test
  deliberately asserts "Removed altogether, nobody is bound" (internal/keys store_test, reported by REPRODUCE); the relay's own writers rename over
  the file so only an operator or environment event produces the state.
- **Scenario.** The volume holding the state directory is briefly unmounted, or a restore omits the file; every producer gets 401, classified
  permanent, and stops with an error no retry can change.
- **Skeptics.** REFUTE: CONFIRMED, medium (the decision's rationale covers the case; the only argument left is reading "cannot be read").
  REPRODUCE: CONFIRMED, low (spec-versus-code inconsistency, deliberate test, operator-caused). No arbiter. Severity split medium/low.
- **Disposition.** Held. Reason: it changes the status for a state (401 to 503) and reverses a deliberate, tested choice.
- **Changes.** Decision 66's wording would need one clause ("a file that was loaded and is now absent is unreadable"); the existing test changes.
- **Recommended answer.** Yes: the decision's own rationale (a 401 means stop for good) applies, and `sn.info != nil` already tracks the difference.
- **Fix written out.** `internal/keys/store.go`: once a snapshot has loaded a file (`sn.info != nil`, or a `seen` flag on the store), a later
  `ErrNotExist` in `current`/`read` yields `ErrUnavailable`; keep "no file" valid only for a store that never saw one. Update the store test that
  asserts "Removed altogether, nobody is bound" to expect `ErrUnavailable` (and a first-start store with no file to remain empty). Add a test that
  removes the file alone and asserts 503 `busy` end to end in `server/auth_test.go`. State the clause in decision 66 and protocol.md.
- **Reproduction.** `os.Remove` of `<dir>/bindings` after `Bind`; `GOWORK=off go test ./internal/keys -run TestVanish -v -count=1` prints
  `"" false <nil>`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in eac9cd3 (fix-skeptic: FIXED-VERIFIED).

## A1-15 After an fsync failure the in-process reopen syncs page-cache data on a fresh descriptor and counts it durable

- **Claim.** After quill's fsync fails the relay reopens the log in process; quill's `Open` adopts the written but unsynced frames and
  `syncNewestSegment` fsyncs them on a new descriptor, which on Linux may succeed on data that never reached disk; the table then includes those
  records, a retry is acked as duplicate, and `Sync` returns at once.
- **Grounds.** Verified by reading: `server/topic.go` `fail` (`:260`) reopens in process; `server/rebuild.go:34` calls `syncTail`
  (`syncNewestSegment`, `server/storage.go:69`), whose comment says "make them durable itself"; quill v0.2.1 `flush.go` (fsync failure is sticky,
  frames not truncated, comment "a retried fsync can report success for lost data") and `load.go` (intact frames past the marker are adopted,
  only a torn tail is cut), read in `$GOMODCACHE`. Verified by grep: no document mentions the limit. **Not reproduced**: it needs a failing
  block device (dm-error or dm-flakey, root); the Linux errseq behaviour is inferred, not run.
- **Warrant.** Inferred from Linux errseq semantics (a descriptor opened after an error was reported sees none; failed pages may be marked
  clean) together with the relay treating the new-descriptor fsync as proof.
- **Backing.** G1, G2 ("across a failed flush and the log's reopen"), G3; decisions 6, 17, 42.
- **Rebuttal.** Rests on kernel and filesystem behaviour, not an observed run; ext4 `errors=remount-ro` may stop writes; some filesystems keep
  dirty pages so the later fsync fails again and the reopen retries; the relay cannot do better inside quill's API; staying failed until restart
  does not help either (a restart sees the same page cache, DOC skeptic).
- **Scenario.** A disk error fails an fsync; the relay reopens, re-syncs the adopted tail successfully, acks the retry as duplicates; power is
  lost before the kernel writes; an acknowledged record is gone.
- **Skeptics.** REFUTE: PLAUSIBLE, low (code path verified end to end; kernel step unrun; narrow window; recommends a documented limit and a note
  to quill). DOC: PLAUSIBLE, medium (the documents overclaim; documenting is the right and sufficient fix). No arbiter. Not CONFIRMED because no
  observed run exists; not refuted because every code-side link checks out.
- **Disposition.** Held. Reason: either remedy changes the stated limits of G1/G2 or the failure behaviour.
- **Changes.** [scope.md](../../design/scope.md) limits (G1/G2/G3 assumptions), [architecture.md](../../architecture.md), decisions 6, 17, 42 (not
  protected); this questions the F24 fix.
- **Recommended answer.** Document the limit now, and hold a finding addressed to quill. Do not add an automatic stop-until-restart.
- **Fix written out.**
  1. `docs/design/scope.md` (limits) and `docs/architecture.md`: state that after a storage fsync failure the durability of the adopted tail rests
     on the kernel's error reporting, which the relay cannot verify, and that G1/G2/G3 assume an fsync error is not followed by the kernel
     reporting success for lost pages.
  2. `server/storage.go` comment (`syncNewestSegment`): replace "make them durable itself" with a statement of what the fsync does and does not
     prove.
  3. Held finding to quill (quill is not changed): ask for a failure-class report from `Sync`/`Open` or for a failed flush's unsynced tail to be
     cut or rewritten on reopen. Reproduction for the note: the five code reads in the DOC skeptic's list plus the dm-flakey procedure below.
  4. Optional, unproven, needs a Linux fault-injection test: drop the segment's clean pages (`posix_fadvise` DONTNEED or O_DIRECT reads) before
     reopening; this needs a raw syscall, since only the standard library is allowed.
- **Reproduction (not run).** As root on a Linux host, in a scratch copy: put a topic's directory on a dm-flakey/dm-error device with a filesystem
  mounted `errors=continue`, append, error the device for one fsync, let the relay log "topic log failed; reopening" and "topic log reopened",
  retry the same stream sequence (acked as duplicate with no re-store), drop the device's write cache, remount, check whether the acknowledged
  record is present.
- **Owner's answer (2026-11-17).** Approved as recommended: the limit is documented, a finding is held for quill, and there is no automatic
  stop-until-restart. Applied in [scope.md](../../design/scope.md) ("What G1, G2 and G3 assume of the disk"), [architecture.md](../../architecture.md)
  ("When storage fails"), the user guide ("What it does not do"), decisions 6, 17 and 42 (amended), and the `syncNewestSegment` comment in
  `server/storage.go`. Fix item 4 (dropping clean pages before the reopen) is not done: it needs a raw syscall and a Linux fault-injection test.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 1520595 (fix-skeptic: FIXED-UNPROVEN).
- **Held finding, addressed to quill (quill v0.2.1; quill is not changed here).**
  - *Request.* Either (a) have `Sync` or `Open` report a failure class, so a caller can tell that the log's last flush failed in fsync and that an
    adopted tail has not been proven durable, or (b) have `Open` cut or rewrite the unsynced tail of a log whose last flush failed, so that a log
    reopened after a failed flush adopts only frames an fsync has covered. Today a caller has no call that discards or re-flushes the adopted
    tail.
  - *Why it is quill's.* quill already treats a failed fsync as fatal because "a retried fsync can report success for lost data" (`flush.go:66-67`
    in `$GOMODCACHE`); a reopen then adopts the frames that failed fsync covered and counts them durable.
  - *The five reads.* (1) `flush.go:55-70`: a write error is truncated back, an fsync error is not, and the log is failed. (2) `load.go:259-290`
    (`recoverSegment`): from the marker it keeps every intact frame and cuts only a torn tail. (3) `flush.go:299-303`: `Sync` returns nil at once
    when `head >= seq`. In this repository: (4) `server/topic.go` `fail` reopens in process; (5) `server/rebuild.go` `load` calls `syncTail`
    (`syncNewestSegment`, `server/storage.go`), which fsyncs the newest segment on a new descriptor, and then folds the adopted records into the
    stream table, so a retry is acked as a duplicate and the checkpoint claims them.
  - *Reproduction (not run; the kernel step is inferred).* As root on a Linux host, in a scratch copy: put a topic's directory on a dm-flakey or
    dm-error device with a filesystem mounted `errors=continue`. Append a batch. Make the device error for one fsync and restore it. Let the relay
    log "topic log failed; reopening" and "topic log reopened". Retry the same stream sequence: it is acked as duplicate with no re-store. Drop the
    device's write cache (power-loss stand-in), remount, and check whether the acknowledged records are in the log. If they are missing, the
    reopen's fsync succeeded for pages the disk never received.
  - *Rebuttal to weigh.* Some filesystems keep failed pages dirty, so the later fsync fails again and the reopen retries; ext4
    `errors=remount-ro` may stop writes first. The finding needs a writeback failure that does not take the filesystem down.

## A1-17 A stream touched only by duplicate retries loses that activity at a reopen or restart and can then be evicted

- **Claim.** `Stream.used` is not in the checkpoint, so `Table.Load` resets it to `LastSeen`; a stream active only through already-stored retries
  looks idle by its old `LastSeen` after any reload and, at a full table, is evicted ahead of older streams; its next retry is stored again.
- **Grounds.** Verified: `internal/streams/streams.go:169` `used: min(c.Streams[i].LastSeen, now)`; `server/topic.go:119` `st.Touch(now)` on every
  request for a known stream, duplicates included; `Room` compares `oldest.used`; `internal/wire/checkpoint.go` has no `used`. Verified by running
  (both skeptics, store and server level, fake clock, `StreamsPerPrincipal=2`, `StreamIdle=60 s`): without a reload a retry of A at t=101 gives
  accepted=0 dup=5 (B is the victim); with a close and new between t=50 and t=100 it gives accepted=5 dup=0 (A is evicted, `Evicted=1`).
- **Warrant.** The same inputs give different eviction depending on state the checkpoint drops; a stream used 51 s earlier, inside `StreamIdle`,
  is evicted and its records stored again, against "at most once per stream".
- **Backing.** Decision 14 ("eviction of an active stream must not be possible"), decision 44 ("a client retrying duplicates is active and must
  not be evicted"), G2; the limits row (LRU idle at least 1 h).
- **Rebuttal.** Needs a principal at its limit (1024), a reload, a stream active only through duplicate-only requests, and a new stream arriving
  while that stream is the oldest by `LastSeen`; decision 14 says forgotten streams are stored again and counted in `Evicted` (the re-store is
  not counted). Prior record: decision 89 (R3/R4) made the clock steady and kept `used = LastSeen` at load.
- **Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held. Reason: the complete fix is a checkpoint format change (docs/protocol.md and golden bytes); the format-free alternative
  changes eviction and 503 behaviour after a restart (decision 14).
- **Changes.** Decision 14/44 text; [protocol.md](../../protocol.md) checkpoint stream layout; version of the checkpoint format.
- **Recommended answer.** Yes, the checkpoint field, taken now rather than after release (inferred: a format change is cheapest before the first
  public release). If the owner will not change the format before release, the fallback is to state the limit in decision 44 and the scope limits
  table, not the format-free alternative, which refuses new streams from a principal at its limit for up to an hour after every restart.
- **Fix written out.** `internal/wire/checkpoint.go`: add `LastUsed` to the stream record and bump the checkpoint version; update the golden-byte
  test and the layout in `docs/protocol.md`. `internal/streams/streams.go`: `Snapshot` writes `used`, `Load` sets
  `used: min(LastUsed, now)`; a checkpoint of the old version loads with `LastSeen` as today. `server/rebuild.go`: no change beyond passing the
  new field through. Tests: the server-level test from the reproduction (stored A at 0, B at 10, duplicate retry of A at 50, new stream at 100;
  with and without a restart both keep A).
- **Reproduction.** Scratch copy; `GOWORK=off go test ./server -run TestRepro -v -count=1` (steps above), or the table-level test in
  `internal/streams`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in d609408 (fix-skeptic: FIXED-VERIFIED).

## A1-22 `limits.wait` is not constrained by `write_timeout`

- **Claim.** Nothing validates or couples `limits.wait` and `limits.write_timeout`; `Reload` applies `wait` at once while the timeouts change only
  at a restart, so a long poll longer than the write timeout is cut off with no answer.
- **Current state of the documents.** The claim as filed said [scope.md](../../design/scope.md) specified "2 min plus wait". At `254e6d5` that
  row reads "write 2 min 30 s, fixed (it does not follow `wait`)" (verified, scope.md:137, after commit `e258a41`, A1-45), so the document half is
  already corrected. What is held is the code half: the missing coupling.
- **Grounds.** Verified: `server/serve.go:47` `WriteTimeout: lim.WriteTimeout`, fixed at `Serve`; `withDefaults` (`server/http.go:103`) refuses only
  negatives and has no cross-check; `server/read.go` clamps `wait` to the live `lim.Wait` only; no `SetWriteDeadline`/`ResponseController` in
  non-test code (grep, both skeptics). [reference.md](../../reference.md) says `write_timeout` "changes only at a restart" (verified by REFUTE).
  Reported (auditor TLS run, not re-run): `Limits{Wait: 3s, WriteTimeout: 1.5s}`, `wait=3000`: an h1 client got a TLS bad record MAC after 3 s,
  an h2 client a stream INTERNAL_ERROR after 1.5 s, no 200 empty. The client-side failure is otherwise inferred from net/http's write deadline.
- **Warrant.** `net/http`'s `WriteTimeout` is a hard deadline from the end of the request headers; a handler that waits longer and then writes
  gets a failed write.
- **Backing.** [protocol.md](../../protocol.md) Reading (a wait that runs out is an empty 200); G9.
- **Rebuttal.** At the defaults nothing is wrong (2m30s against a 30 s wait); it needs `wait` above about 2.5 min or an operator lowering
  `write_timeout`; a client cannot reach it (its wait is clamped); reference.md documents `write_timeout` as separate.
- **Scenario.** An operator sets `limits.wait` to 5m (or SIGHUP raises it) with `write_timeout` at 2m30s; every poll is reset after 2m30s.
- **Skeptics.** REFUTE: CONFIRMED, low. DOC: CONFIRMED, low (both sides wrong in part: the document stated a coupling the code lacks, and the code
  lets the two limits conflict silently). No arbiter.
- **Disposition.** Held. Reason: a new configuration rule (refuse some values accepted today) or a changed default.
- **Changes.** None of the numbered decisions; adds a rule to `limits` in [reference.md](../../reference.md).
- **Recommended answer.** Yes, refuse the conflicting values.
- **Fix written out.** `server/http.go` `Limits.withDefaults` (hence `Check`, start and `Reload`): refuse `Wait >= WriteTimeout`; because
  `Reload` leaves the running `WriteTimeout` unchanged, `Reload` compares the new `Wait` against the running `WriteTimeout` and refuses a raise
  that would conflict. Tests for start, `-check` and `Reload`. [reference.md](../../reference.md): add the rule to `limits.wait` and
  `limits.write_timeout`. Alternative: in `handleRecords`, extend the deadline with `http.NewResponseController(w).SetWriteDeadline(now+wait+margin)`;
  this copes with a raised `wait` with no comparison, but needs an h1 and an h2 test (inferred, not run).
- **Reproduction (not re-run).** Relay with `limits.wait` 5m and default `write_timeout`, empty topic, `GET records?wait=300000` over mTLS.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in fb2cd44 (fix-skeptic: FIXED-VERIFIED).

## A1-31 `quill-relay append` ignores the first SIGINT/SIGTERM and keeps reading its input

- **Claim.** The first signal cancels `ctx` but `appendEach` never looks at it (only via `p.Sync` on backpressure) while `sc.Scan()` blocks, so a
  lone `append` runs until EOF; the next signal kills it by the default action and the count/stream message is never printed.
- **Grounds.** Verified: `cmd/quill-relay/main.go:135` `signal.NotifyContext`, and the goroutine that restores default handling after the first
  signal; `appendEach` (`:289`) loops on `sc.Scan()` with ctx used only at the backpressure `p.Sync` (`:303`) and the final `p.Sync` (`:262`).
  Verified by running (both skeptics, relay unreachable or live): after the first SIGTERM/SIGINT the process is alive 2 s later, a later line is
  still appended, a second signal ends it (rc -15 / -2) with empty stdout and stderr; closing stdin after the first signal exits 0.
- **Warrant.** The comment at the signal setup promises the first signal begins an orderly end (REFUTE notes no document promises this for
  `append`); for `append` it changes nothing observable and the only way out skips the report.
- **Backing.** The signal design comment; the error text that tells how many records the relay has.
- **Rebuttal.** In a pipeline the first Ctrl-C usually kills the producer, stdin hits EOF and `append` finishes gracefully; unblocking a stdin read
  is not trivial for every kind of stdin; a test (`main_test.go`) accepts that a verb which does not wait on ctx "goes on".
- **Scenario.** A service manager sends SIGTERM to `quill-relay append` alone, reading a long-lived producer; nothing happens until SIGKILL, with
  unsynced records and no report.
- **Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low (records already sent were still stored in the runs; unsynced loss not tested).
  No arbiter.
- **Disposition.** Held. Reason: it changes the verb's behaviour and exit on interrupt.
- **Changes.** None of the numbered decisions.
- **Recommended answer.** Yes.
- **Fix written out.** `cmd/quill-relay/main.go` `appendEach`: read the input in a goroutine (scanner feeding a channel) and select on `ctx.Done()`
  between lines; on cancel stop reading, `Sync` what was sent, close, and print the usual "N records are stored on stream S" line, exit status
  non-zero (the owner names it). Test: a pipe left open, SIGTERM-equivalent cancel, assert the report and exit.
- **Reproduction.** Build the commands in a scratch copy, run `append` with a held-open pipe, signal it, observe it alive; a second signal kills it
  silently.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 7c64885 (fix-skeptic: FIXED-VERIFIED).

## A1-33 `-check` accepts a listen address that start refuses

- **Claim.** `quill-relayd -check` prints "is usable" for a `listen` value that is not `host:port`; start fails at `net.Listen`.
- **Grounds.** Verified: `internal/config/config.go:105` checks `listen` only for non-empty; `net.Listen` is first called in
  `cmd/quill-relayd/main.go` after the `-check` branch has returned. Verified by running (DOC): `nonsense`, ` ` and `127.0.0.1` give "is usable"
  exit 0; start fails with "missing port in address", exit 1.
- **Warrant.** `-check` exists to catch what a restart would refuse; a `host:port` syntax error is decidable without binding.
- **Backing.** The `-check` doc comment in `cmd/quill-relayd/main.go`; [reference.md](../../reference.md) (`-check` "applies the relay's own rules").
- **Rebuttal.** A parser stricter than `net.Listen` would refuse working forms (`:8443`, `[::]:443`, `:https`); `-check` cannot bind. This fails:
  `net.SplitHostPort` accepts those forms (inferred from its documentation, not run). Residual: `host:abc` still passes it.
- **Scenario.** `listen` set to `127.0.0.1` (no port) among other edits: `-check` says usable, the restart fails and the relay stays down.
- **Skeptics.** REFUTE: CONFIRMED, low. DOC: CONFIRMED, low (the code is wrong, not the docs). No arbiter.
- **Disposition.** Held. Reason: configuration files that load today would be refused.
- **Changes.** None of the numbered decisions.
- **Recommended answer.** Yes.
- **Fix written out.** `internal/config/config.go` `Load`: call `net.SplitHostPort(f.Listen)`; refuse (wrapped in `ErrConfig`) on error or an empty
  port; accept an empty host. Table test for `:8443`, `[::]:443`, `:https`, `127.0.0.1`, `nonsense`, ` `. `Reload` goes through `Load`, so it
  refuses the same values.
- **Reproduction.** Config with `"listen": "127.0.0.1"`, valid root, key and access; `quill-relayd -config FILE -check`, then without `-check`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 0da7dd2 (fix-skeptic: FIXED-VERIFIED).

## A1-34 Durations have no lower bound

- **Claim.** Any positive duration is accepted by `-check` and start; `checkpoint_interval` of `1ns` makes the checkpointer tick without pause;
  `lease` or `header_timeout` of `1ns` make consumers or connections unusable.
- **Grounds.** Verified: `server/server.go:185` refuses only negatives; `:432` `time.NewTicker(s.cfg.CheckpointInterval)` with whatever is given;
  `server/http.go:103-109` refuses only negative `Limits` durations; `internal/config/config.go` uses `time.ParseDuration` with no range check.
  Verified by running (LOAD-BEARING, idle topic, 3 s): CPU over wall 0.00 at the default, 0.85 at `1ns`; `Check` returned nil for `1ns`.
  Reported (auditor): `lease`, `wait`, `header_timeout`, `slot_wait` of `1ns` and `stream_idle > stream_ttl` accepted (not run by skeptics; the
  reading of `http.go:103-109` supports it).
- **Warrant.** A value that burns a core or expires every lease before use is not what an operator intends; the function already validates the
  negative case.
- **Backing.** Field docs (defaults of seconds to hours); decision 6 ("at most every 10 s").
- **Rebuttal.** The operator asked for it; a floor is arbitrary and per-field. LOAD-BEARING notes the scenario as filed is wrong: a bare `10`
  fails `ParseDuration` with a missing-unit error, so only a typed `10ns` gets through.
- **Scenario.** `10s` mistyped as `10ns`: `-check` says usable, the relay burns a core with nothing in the log.
- **Skeptics.** REFUTE: CONFIRMED, low. LOAD-BEARING: CONFIRMED, low (the sound fix is narrow). No arbiter.
- **Disposition.** Held. Reason: it refuses values accepted today and sets per-field floors.
- **Changes.** None of the numbered decisions; the configuration rules in [reference.md](../../reference.md).
- **Recommended answer.** Yes, narrowly: a floor on `checkpoint_interval` of 1 ms (the largest floor that leaves every existing test unchanged;
  the smallest used in tests is 2 ms, per LOAD-BEARING). The other fields' floors are a design choice; either skip them or take the owner's
  numbers. Also refuse `stream_idle > stream_ttl` only if the owner wants it (reported, not examined by a skeptic).
- **Fix written out.** `server/server.go` `validate()`: refuse `0 < CheckpointInterval < time.Millisecond` (so `Check`, start and `Reload`
  refuse it, since `validate` is shared). Test next to `server/ingest_test.go:436`'s negative case. Document the floor in
  [reference.md](../../reference.md) `checkpoint_interval`.
- **Reproduction.** Server test building `Config` with one topic and `CheckpointInterval: time.Nanosecond`, measuring process CPU (via
  `syscall.Getrusage`) against wall time for 3 s.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in df0349e (fix-skeptic: FIXED-VERIFIED).

## A1-35 Integer flags are parsed in base 0

- **Claim.** Every integer flag of the `quill-relay` verbs (`commit -next`, `reset -to`, `read -from` and `-limit`, `tail -from`) uses the flag
  package's base-0 parse: `010` is 8, `0x10` is 16, `1_0` is 10; `commit` and `reset` change state.
- **Grounds.** Verified: `cmd/quill-relay/main.go:385,386,413,560,599` declare the flags with `fs.Uint64`, `fs.Int`, `fs.Int64`; `parse` adds no
  check. Verified by running (REPRODUCE, live relay, 103 records): `commit -next 0100` set offset 64 ("offset 64, was 100") with exit 0; `010` gave 8,
  `0x10` gave 16, `1_0` gave 10; `read -from 010` printed sequence 8; `-limit 0x2` took hex; `-next 09` was refused (invalid octal digit) while `9`
  is accepted. `reset -to` was not run (same `fs.Int64` mechanism, inferred). No document mentions base prefixes (grep).
- **Warrant.** These verbs change a consumer's offset or a stream's mark; a decimal sequence must be read as decimal, and the tool prints plain
  decimal, so users may zero-pad.
- **Backing.** The usage text says "sequence" and "number".
- **Rebuttal.** Standard Go flag behaviour; zero-padded input is rare; `commit` and `reset` refuse values past the head or above the mark, but
  in-range misparses succeed silently.
- **Scenario.** `commit -topic t -consumer c -next 0100` from a zero-padded spreadsheet sets offset 64, not 100, with no error.
- **Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held. Reason: accepted CLI syntax narrows (inputs accepted today are refused).
- **Changes.** None of the numbered decisions.
- **Recommended answer.** Yes.
- **Fix written out.** `cmd/quill-relay/main.go`: a small `flag.Value` for unsigned and signed decimal integers using
  `strconv.ParseUint(s, 10, 64)` and `strconv.ParseInt(s, 10, 64)`; use it for the five flags. Test: `0100`, `0x10`, `1_0` refused; `100`
  accepted (leading zeros: the owner chooses between refusing and reading them as decimal; recommend reading as decimal, since the tool prints
  zero-padded-compatible plain decimal and refusing would still surprise the spreadsheet user).
- **Reproduction.** Live relay in a scratch copy; commands and output in Grounds.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in a0048b0 (fix-skeptic: FIXED-VERIFIED).

## A1-38 Docs tell a daemon operator to set the topic's `FlushBytes`, which the daemon's configuration cannot set

- **Claim.** [architecture.md](../../architecture.md), [userguide.md](../../userguide.md) and decision 75 advise an operator who raises
  `limits.body_bytes` to set the topic's `FlushBytes` above the largest request; `internal/config.Topic` has no such field and the strict decoder
  rejects it, so the daemon cannot follow the advice.
- **Grounds.** Verified: the advice is at `docs/architecture.md:78`, `docs/userguide.md:225`, `docs/design/decisions.md:83` (row 75).
  `internal/config/config.go` `Topic` lists ten fields (retention, segment_bytes, segment_max_age, max_bytes, max_records, min_free_bytes,
  max_payload_bytes, max_batch_bytes, protected_consumers, consumer_ttl); `ServerTopics` builds `quill.Config` without `FlushBytes`; the config test
  asserts it stays zero; `server/topic.go` sets 8 MiB whenever it is 0. Verified by running (REFUTE, `config.Load`): `{"topics":{"events":
  {"flush_bytes":16777216}}}` returns `unknown object member name "flush_bytes"`. DOC: inferred identically from `DecodeStrict`.
- **Warrant.** The advice is addressed to someone editing the relay's config file and names a knob unreachable from it; at `body_bytes` of 8 MiB
  or more, or with several 4 MiB requests queued, quill may flush (fsync) inline under the topic lock, the degradation decision 75 says the setting
  avoids (inferred from decision 75; not measured).
- **Backing.** Decision 75 (accepted; this concerns its operator advice, not its mechanism); decision 79 (strict configuration); decision 45
  forbids `Dir`, `SyncAppends`, `NoMaintenance` but not `FlushBytes`. This is an incomplete fix of F52 (`d693476`).
- **Rebuttal.** A library embedder can set `FlushBytes`, so the advice is true for the library; the effect is throughput and tail latency, not
  correctness or durability.
- **Scenario.** An operator raises `body_bytes` to 16 MiB following the user guide and cannot raise the flush threshold.
- **Skeptics.** REFUTE: CONFIRMED, low. DOC: CONFIRMED, medium (the documents are the side that is wrong). No arbiter.
- **Disposition.** Held. Reason: the preferred fix adds a configuration field; the alternative is wording only, and which is wanted is a design call.
- **Changes.** Decision 75's operator advice; optionally decision 45/79 and the topic config fields.
- **Recommended answer.** Reword (option B) unless the owner wants daemon operators to run bodies of 8 MiB or more, which would need option A.
- **Fix written out.**
  - Option B (recommended): reword `docs/architecture.md:78`, `docs/userguide.md:225` and decision 75 so the advice is library-only (the embedder
    sets `FlushBytes` on the topic's quill config) and tell the daemon operator to keep `limits.body_bytes` below 8 MiB, noting that several
    queued 4 MiB requests can still reach the threshold and cost latency, not correctness. No code change.
  - Option A: add `flush_bytes` (and, if needed, `max_buffer_bytes`) to `internal/config` `Topic` with a `doc` tag, map it in `ServerTopics`, keep
    the relay's 8 MiB default when it is 0, update the config test's list of fields held at zero, regenerate [reference.md](../../reference.md),
    and add a load test for the field.
- **Reproduction.** Scratch copy; `config.Load` on a file with `topics.events.flush_bytes`; or `quill-relayd -config FILE -check` (inferred
  to exit 1).
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in e71da97 (fix-skeptic: FIXED-VERIFIED).

## A1-39 `append` reports a permanently refused record as "appended ... may or may not be stored" and never says how many are stored

- **Claim.** [userguide.md](../../userguide.md) says that when `append` stops on an error it says how many records are stored and on which
  stream; that holds only for a local scan error. For a relay refusal (403, 413) the message states records handed to the producer and hedges.
- **Grounds.** Verified: `cmd/quill-relay/main.go:272-273` the `syncErr` branch prints `last` (records handed to the producer) with "may or may
  not be stored"; only the `feedErr` branch (`:277-278`) prints "stored on stream"; `:267` discards `Close`'s error when it matches the sync
  error, which is the only place the acknowledged count surfaces; the user guide's statement is at `docs/userguide.md:154`. Verified by running
  (REPRODUCE): input `ok1`, `ok2`, a 2 MiB line, `after` against a 1 MiB payload limit: "4 records were appended on stream d7251b5f... may or may
  not be stored: relay: 413 too_large", while `read` shows exactly two records; with a read-only identity: "2 records were appended ... may or may
  not be stored: relay: 403 forbidden", nothing stored. REFUTE found no exported accessor for the acknowledged count.
- **Warrant.** After a permanent refusal the stored count is the stream's acknowledged high-water mark; printing a different number plus a hedge
  leads a user to rerun the whole input on a new stream and store ok1 and ok2 twice (a new stream has no dedup against the old).
- **Backing.** The user guide; `client` permanence classification (a 4xx other than 408/429 means nothing of that request was stored).
- **Rebuttal.** For transient failures the hedge is accurate; blast radius is duplicates, never loss. The hedge is not literally false after a
  refusal; it is misleading, and the promised count is missing.
- **Scenario.** A mixed file ends in a 413 line; the user retries the whole input and stores the first records twice.
- **Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held. Reason: changes CLI error output (and may need an exported accessor on the producer).
- **Changes.** None of the numbered decisions. Completes CLI-F2.
- **Recommended answer.** Yes.
- **Fix written out.** `client/producer.go`: export the acknowledged high-water mark (for example `Producer.Acked() uint64`, a new exported method,
  which the owner approves). `cmd/quill-relay/main.go`: when the producer's error is permanent print "N of M records are stored on stream S; the
  rest were refused: <status>" from that mark; keep the hedge for transient errors. Test: a mixed file ending in a 413 line, and a read-only
  identity, asserting the stored count. Without the accessor, `Close`'s joined error text could be parsed, which is not recommended.
- **Reproduction.** `TestRepro` in a scratch copy of `cmd/quill-relay` reusing `serveRelayWith`, `cmd` and `keystest`; output in Grounds.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 6d1bc4f (fix-skeptic: FIXED-VERIFIED).

## A1-43 G2 and G4 are stated more broadly than the mechanism provides

- **Claim.** G2 names `StreamTTL` expiry as the only loss of a stream's state, but eviction from a full table after 1 h idle also forgets a stream
  and its records are stored again; G4 says central order within a stream is stream-sequence order, but after a reset or a re-store the stream's
  sequence falls in the log.
- **Grounds.** Verified: `docs/design/scope.md:55` (G2, "provided the stream's state has not expired (`StreamTTL`)") and `:57` (G4);
  `internal/streams/streams.go` `Room` (`:71`) and `Advance` evict the oldest stream when idle for `StreamIdle` (default 1 h) and count `Evicted`;
  decision 14 says a forgotten stream's records are stored again; decision 34 reads resets from a fall in the sequence;
  [protocol.md](../../protocol.md) says the log can hold two records with the same stream sequence after a reset. The scope limits row for
  streams (`scope.md:134`) mentions eviction but is not tied to G2. Other documents already state it ([executive-summary.md](../../executive-summary.md)
  says "an evicted or expired stream is stored again", per REFUTE). Reported (auditor): the crash and ingest tests never evict, expire or reset.
- **Warrant.** A principal at its limit whose stream idles an hour and then resumes has its records stored again well inside `StreamTTL`; a reset
  makes the stream sequence fall.
- **Backing.** G2, G4; decisions 14, 34, 44. F56 edited the executive summary "into line with the accepted G2" and left G2's wording as the
  reference.
- **Rebuttal.** "Expired" can be read as any forgetting and G4 as "between resets"; decisions 14, 34 and 44 state the behaviour, so no behaviour is
  hidden. Both skeptics find the reading strained: the code and decision 14 keep `Expired` and `Evicted` as separate counters.
- **Scenario.** A reader relies on G2 for a stream idle over an hour at a full table and gets duplicates.
- **Skeptics.** REFUTE: CONFIRMED, low. DOC: CONFIRMED, low (document wrong, code right; the behaviour is deliberate and bounded). No arbiter.
- **Disposition.** Held. Reason: the fix is to the text of two numbered guarantees, which is the owner's.
- **Changes.** G2 and G4 in [scope.md](../../design/scope.md); no protected decision.
- **Recommended answer.** Yes, reword; no code change.
- **Fix written out.** `docs/design/scope.md:55`: "...provided the stream's state has not been forgotten: expired (`StreamTTL`), or evicted from a full
  table after `StreamIdle` (decision 14)." `:57`: "Within a stream, and between resets and re-stores, central order is stream-sequence order. Across
  streams, ...". Add a server-level test pinning the re-store after eviction (the table-level eviction behaviour is already visible in A1-17's
  reproduction).
- **Reproduction (not run).** Read the lines cited; or a streams test: `New(1, 3600)`, advance A, advance B at `+3600` (evicts A, `Evicted=1`),
  advance A again from 1 (stored again).
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 52245ec (fix-skeptic: FIXED-VERIFIED).

## A1-51 The register and delete consumer routes have no client method and no `quill-relay` verb

- **Claim.** [scope.md](../../design/scope.md), [protocol.md](../../protocol.md) and decision 53 specify `POST` and `DELETE .../consumers/{name}` and
  the server implements them; no client method or CLI verb calls them.
- **Grounds.** Verified: `server/http.go:341` mounts `POST` (`handleRegister`) and `DELETE` (`handleDelete`); grep of `client`, `ship` and `cmd`
  finds no `MethodDelete` and no register call outside tests; the CLI verb table has `consumers` (list) and `commit` only; the user guide and
  reference never mention register or delete; the build prompt phase 4 lists "register with protection, delete". Reported (auditor): the tests
  reach the routes by raw HTTP. Decision 83 (F47): a deleted consumer's name still counts toward `consumers_per_topic` until the operator removes
  its lock file.
- **Warrant.** A route no shipped client calls is reachable only by custom code, though the phase text lists it.
- **Backing.** scope.md wire table; build prompt phase 4; decisions 53 and 77.
- **Rebuttal.** The scope.md client table and the verb list omit them, so the omission may be by design; a consumer is created by the first take
  (`ConsumerOptions.Protect` covers protected register); the build prompt's client bullet lists no register or delete call (DOC).
- **Scenario.** An operator needs to remove a stale consumer and has no verb to do it.
- **Skeptics.** REFUTE: CONFIRMED, info (delete is the real gap; register is redundant). DOC: PLAUSIBLE, info (neither side wrong; the residue is
  that nothing says the routes have no shipped client). No arbiter.
- **Disposition.** Held. Reason: adding a client method or verb changes the exported API and the CLI; documenting them as raw-HTTP only changes neither.
- **Changes.** Possibly decision 53's client surface; no protected decision.
- **Recommended answer.** Document as raw-HTTP routes now; add a delete verb only if the owner wants operators to retire consumers without a file
  edit.
- **Fix written out.** Document: one paragraph in [protocol.md](../../protocol.md) (routes section) and the user guide saying register and delete
  have no shipped client method or verb, are reachable with a client certificate holding `consume`, and that a deleted name still counts until
  its lock file is removed. Alternative: `client/consumer.go` `Reader.DeleteConsumer(name)`, a `quill-relay consumers delete` verb, tests, and a
  line in decisions.md recording why.
- **Reproduction.** Read-only greps listed by both skeptics.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 2d25f36 (fix-skeptic: FIXED-VERIFIED).

## A4-3 `quill-ship` carries no version

- **Claim.** All three commands are built with `-X main.version=$version`, but only `quill-relayd` and `quill-relay` declare it; for `quill-ship`
  the stamp is a silent no-op and a deployed shipper cannot report its release.
- **Grounds.** Verified: `build/quill-relay:91` passes the same ldflags to every command (the header comment says the version is stamped into the
  three commands); `var version = "dev"` exists in `cmd/quill-relay/main.go:37` and `cmd/quill-relayd/main.go:44` only; grep of `cmd/quill-ship` and
  `ship` for "version" finds nothing in non-test code. Verified by running (REFUTE): `quill-ship --version` and `quill-ship version` print the
  usage line and exit 2. `quill-ship`'s startup logging carries no version (REFUTE and DOC).
- **Correction of the filed warrant.** REFUTE ran `go version -m` on a stamped `quill-ship` and found `build -ldflags="-X main.version=..."` and the
  VCS revision in the embedded build info, so the release is recoverable with a toolchain, and `strings` finds the stamp text in all three binaries.
  The filed statement that `go version -m` shows only a pseudo-version, and that `strings` finds the stamp in two binaries, is wrong. What stands:
  no in-binary, toolchain-free way and no startup log line.
- **Backing.** The build script's header comment.
- **Rebuttal.** The owner may have decided a shipper needs no version verb (no decision found); the version is recoverable from build info.
- **Scenario.** An edge host runs an unknown shipper release during an incident.
- **Skeptics.** REFUTE: CONFIRMED, low (narrowed as above). DOC: CONFIRMED, low (code wrong, not the build script; read, not run). No arbiter.
- **Disposition.** Held. Reason: adds a CLI verb or log line.
- **Changes.** None of the numbered decisions.
- **Recommended answer.** Yes.
- **Fix written out.** `cmd/quill-ship/main.go`: `var version = "dev"`; a `version` verb that prints it (as `quill-relay version` does, see
  [reference.md](../../reference.md)); a `version` attribute on the first `run` log line. Test next to the existing reference-versus-flags test.
  Alternative: drop the stamp for this command and say in the user guide that the shipper reports no version.
- **Reproduction.** `GOWORK=off go build -ldflags "-X main.version=v9.9.9" -o <scratch>/quill-ship ./cmd/quill-ship`, run `version` and `--version`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in cc22349 (fix-skeptic: FIXED-VERIFIED).

## A1-3 The linger's "at most 1 ms" is nominal (held after a rejected fix)

- **Claim.** `server/topic.go` adds `syncLinger/10` per iteration of the linger loop whether or not the sleep took that long, so the real bound is
  ten timer sleeps; the comments and decision 75 state it as a wall-clock bound.
- **Grounds.** Verified: `server/topic.go:170-171` `for waited := ...; waited < syncLinger; waited += syncLinger / 10 { time.Sleep(syncLinger / 10) }`
  sums nominal durations, no `time.Since`; the constant's comment (`:23`, "the longest a request waits") and the loop comment (`:166`, "for at most
  syncLinger") and decision 75 ("for at most 1 ms") all read as a wall-clock bound. Verified by running (both skeptics, a standalone copy of the
  loop, 200 runs, queue always non-empty): darwin median 1.29-1.33 ms, p90 1.34-1.37 ms, max 1.47-3.05 ms; DOC ran it on two Linux hosts
  (x86_64, kernel 6.8, 2 vCPU, idle): median about 10.9 ms, p90 about 11.1 ms, max about 11.3-13.4 ms. This contradicts the filed rebuttal that
  Linux is probably smaller. The cause on Linux is inferred (coarse timer wake-up granularity under Go's timer wait), not confirmed; the figures
  are from a bare sleep loop on idle machines, not the relay under traffic.
- **Warrant.** `time.Sleep` sleeps at least its argument; ten sleeps add ten overshoots.
- **Backing.** Decision 75 and the comments above.
- **Rebuttal.** Small next to an fsync; the loop ends early when the queue empties; making it exact is a behaviour change that needs decision
  75's measurement repeated.
- **Scenario.** An operator reading "at most 1 ms" as a hard bound (about 11x too low on the two Linux hosts tried).
- **Skeptics.** REFUTE: CONFIRMED, info. DOC: CONFIRMED, severity low (the stated bound is about 11 times wrong on the deployment platform; nothing
  breaks). No arbiter. Severity filed info; DOC low.
- **Disposition.** Held after a rejected fix. The fix landed as a doc-only change (rewording the `syncLinger` doc, the loop comment and decision
  75, no non-comment line changed) and was rejected by the fix skeptic on check 2: `docs/architecture.md:73` still says "waits, for at most a
  millisecond" (verified at `254e6d5`), so after the commit architecture.md would contradict decision 75 and the code comments. The commit is not
  in `254e6d5`: decision 75, `server/topic.go:23` and `:166` and `docs/architecture.md:73` still carry the old wording (verified). The fix
  commit's hash is not in the data this record was written from.
- **Changes.** Decision 75's wording ("at most 1 ms") is the owner's call; not on the protected list.
- **Recommended answer.** Yes to the doc-only fix with the missing hunk and the measured figures; no to making the loop exact now.
- **Fix written out.** `server/topic.go` (the `syncLinger` doc and the loop comment), `docs/design/decisions.md` row 75 and `docs/architecture.md:73`:
  say the wait is up to ten sleeps of a tenth of `syncLinger` (nominally 1 ms), that each sleep overshoots (about 1.3 ms in total on darwin and
  about 11 ms on the Linux hosts measured, idle, bare loop), and that it ends early when nothing is queued; drop "the longest a request waits".
  Making it exact (a deadline with a clamped sleep) would shorten the linger roughly 11-fold on Linux; it needs the decision 75 ingest
  measurement repeated first.
- **Reproduction.** A standalone program running the loop 200 times with `time.Since` around each, on each platform.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in 55888dc (fix-skeptic: FIXED-VERIFIED).

## A1-20 One key can cancel another key's pending rotation; re-binding an expired link key cuts revocation (held after a rejected fix)

- **Claim.** (1) `Issue` with `retires` deletes every rotation token the principal has, whichever key asked, so one key can repeatedly invalidate a
  sibling's in-flight rotation. (2) `Redeem` and `Bind` delete the expired link of the key being bound, so a later revoke of the chain's root no
  longer reaches that key's descendants.
- **Grounds.** Verified: `internal/keys/store.go:377` `DeleteFunc` on `t.Retires != nil && t.Principal == principal` (the principal, not the
  retired key); `:417` (`Redeem`) and the corresponding line in `Bind` delete the bound key's expired link; the prune keeps an expired key that is a
  parent (`:320`), so chains are meant to survive expiry. Verified by running (both skeptics, store API): with k0 and k1 bound to one principal,
  k0's rotation secret is refused ("enrolment refused") after k1 asks; chain k0 to k1 to k2, both expired, then `Bind(k1, "q")`: `Revoke(k0)`
  removes 0 and k2 stays valid (control without the re-bind: removes 1, k2 invalid). The server path is inferred from `handleRotate` calling `Issue`
  with the caller's own key.
- **Warrant.** (1) The replace rule is keyed by principal while the token belongs to a key. (2) The link is the only record that k0's chain
  includes k1's descendants; deleting it cuts the chain.
- **Backing.** Decision 68 (revoking a key removes every key rotated from it, however many steps on); decision 67 (several keys per principal).
- **Rebuttal.** (1) Rotations are rate limited to 6 a minute per principal and the same principal is involved: a nuisance, not an escalation; the
  replacement is documented per principal ([protocol.md](../../protocol.md), the `Issue` doc comment); a key already able to fill the 8-key cap can
  already block siblings. (2) Needs an operator to bind a key that was already retired and expired, which is contrived. Part 2 is the
  "replaced if their key enrols again" rule written into decision 91, prior-deliberate; part 1 is covered by no record.
- **Scenario.** (1) Two hosts share a principal; host B's cron rotates every minute and host A's rotation keeps failing `enrol_refused`.
  (2) An operator re-adds a laggard's retired key with `enrol bind`; revoking the chain's root later leaves a thief's descendant alive.
- **Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held after a rejected fix. The fixer's one-line change (replace only the token whose `Retires` equals the asking key) did what it
  said for part 1 (the regression test failed on the parent and passed) and was rejected by the fix skeptic on check 4: removing the per-principal
  replacement also removed the only thing that kept rotation from taking a principal past `MaxKeysPerPrincipal`. Reproduced by the fix skeptic in
  a scratch test against both commits: with 7 keys held, each of the 7 can get a rotation token (each `Issue` sees `held=7 < 8`) and all redeem; the
  principal ends with 14 keys after the change against 8 before. That breaks the bound stated in `store.go`, [protocol.md](../../protocol.md) and
  decision 68 ("at most 8 keys, retired ones included"); `TestTheBindingsAreBounded` covers only the sequential path. Part 2 is held under
  decision 91 and the fixer filed it separately. The fix commit's hash is not in the data. The change is not in `254e6d5`: `store.go:377` still
  matches on the principal (verified).
- **Changes.** Part 1: none of the numbered decisions (it must keep decision 68's bound). Part 2: reverses a clause of decision 91.
- **Recommended answer.** Part 1: yes, with the bound restored. Part 2: no change; keep decision 91 as written and add one sentence to decisions
  68/91 that re-binding an expired link key cuts revocation of its descendants (inferred: contrived trigger, operator-only).
- **Fix written out.** Part 1, `internal/keys/store.go` `Issue`: replace only the principal's token whose `Retires` equals the asking key, and
  count the principal's pending rotation tokens (other keys') in `held` when applying `MaxKeysPerPrincipal`, or enforce the cap at `Redeem` for
  rotation tokens; tests for the sequential and the concurrent case (7 keys, 7 tokens, redeem all: the 8th and later are refused) and for sibling
  non-cancellation. Part 2, if the owner wants it: in `Redeem` and `Bind`, keep the expired entry's link (carry its `RotatedFrom` into the new
  binding) or refuse when the expired entry is a parent of another binding; amend decision 91 and its protocol text.
- **Reproduction.** `a120_test.go` in a scratch copy of `internal/keys`: `TestA120SiblingCancel` and `TestA120LinkLost`;
  `GOWORK=off go test ./internal/keys -run A120 -v`.
- **Owner's answer (2026-11-17).** Approved as recommended. Applied in a682703 (fix-skeptic: FIXED-VERIFIED): part 1 (the code) and part 2 (one sentence in decisions 68 and 91).

---

## A4-7 History carries attribution trailers and Signed-off-by trailers (recorded only by the wave; the call is the owner's)

The wave classed this recorded-only because acting on it means rewriting tagged history, which the stage's rules forbid. It is listed here because a
public flip publishes that history, so the choice has to be made before it. The full argument is in [../passes/supply-chain.md](../passes/supply-chain.md).

- **Claim.** The history holds 33 commits with a `Signed-off-by` trailer and 4 with an attribution trailer, all inside tags `v0.1.0` to `v0.1.5`. The
  33 followed the rule in force when they were made ([build-prompt.md:30](../../design/build-prompt.md)); the 4 attribution trailers followed no rule
  then or now. None of the commits since `v0.1.5` carries either (verified for this wave's commits: none).
- **Changes.** No numbered decision. A rewrite would move six annotated tags.
- **Recommended answer.** Accept the history as it is for the 33 `Signed-off-by` commits, and either accept or rewrite the 4 attribution commits in a
  fresh clone and re-tag before the flip; in either case reconcile `build-prompt.md:30` with the current convention in one sentence.
- **Fix written out.** Documents only, for the reconciliation: change `build-prompt.md:30` to say what the audit prompt says. For a rewrite (not applied):
  in a fresh clone, `git rebase --exec` or `git filter-repo --message-callback` to drop the four trailers, re-create the six tags, compare trees
  (`git diff <old> <new>` must be empty), and publish only the clone.
- **Owner's answer (2026-11-17).** The reconciliation of the build prompt with the convention was applied (commit f41a9a3). The 33 sign-off commits are accepted. The four attribution commits are left as they are: rewriting tagged history is outside what this stage may do, so whether to rewrite them in a fresh clone before a public flip is still the owner's call.

## Coverage statement (wave 1)

- **What this file covers.** The 18 items above (17 held, and A4-7). Everything in an entry comes from the finding data the workflow supplied (the auditors' claims,
  the skeptics' verdicts and reproductions, the fix skeptics' notes for A1-3 and A1-20). I re-read at `254e6d5` the lines marked verified in the
  entries, and used them to correct citations; I did not re-run any reproduction, and I did not re-read the quill sources.
- **Differences found against the tree.** (1) Line numbers moved since the auditors read (for example `store.go` `Issue` and `Redeem`,
  `server/topic.go` linger loop, `server/server.go` ticker, `docs/userguide.md` FlushBytes note): citations here are the current ones where
  verified. (2) The document half of A1-22 is already corrected in scope.md (`e258a41`). (3) The A1-3 and A1-20 fixes are not in the tree, so those
  two items stand as findings against the current code.
- **What this file does not cover.** Which lenses ran, what each found clean, which auditor did not return, and every cap or limit applied by the
  wave are not in the data this file was written from; they belong to the wave's full record and are not claimed here. No claim of "nothing
  else found" is made. Items fixed, refuted or classed prior in W1 are in the wave's own records, not in this ledger.
- **Not run.** A1-15 (kernel behaviour; needs root and a block-device fault injector), the end-to-end TLS cases of A1-11 and A1-22, the `reset -to`
  case of A1-35, lease/wait/header_timeout/slot_wait at `1ns` for A1-34, and the Linux figures for A1-3 under relay traffic.
- **Process notes.** The REFUTE skeptic's brief for several items did not include the earlier audit passes' records, so "not covered by a prior
  record" for A1-11, A1-20 part 1 and A1-17 rests on the finding data's prior notes (reported).
