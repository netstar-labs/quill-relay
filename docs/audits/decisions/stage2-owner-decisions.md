# Stage 2 owner decisions: items held

**Every entry of wave 1 was answered on 2026-11-17; the ones still open from wave 1 are listed here: none. Wave 2 (A3 and A6) held 17 entries on 2026-11-18, and the owner answered all 17 the same day ("fix everything this wave finds", "take the recommendations for the held item fixes"); five items raised in passing by the fixes of the wave (A3-18, A3-19, A3-20, A3-21 and A6-21) were added to the ledger with their answers. Entries of waves 1 and 2: 40 (18 of wave 1, 22 of wave 2); answered: 40. Wave 3 (A5, silent degradation) held 16 entries (15 held items and A5-21, whose fix was rejected after a rework). On 2026-11-24 the owner took the recommended answer of every one of the 16 and asked for the fixes. 14 of them were applied, each in its own commit (A5-17 in two, so 15 commits) and each FIXED-VERIFIED by its fix-skeptic (A5-2 only on its third attempt, after two rejections for its documents); 2 were not: A5-26, whose fix its fix-skeptic REJECTED, and A5-12, which came back HOLD. Those 2 stay open for the owner. Entries in all: 56; answered: 56; applied: 54 (A4-7 in part); not applied and open: 2, both of wave 3 (A5-12, A5-26).** **Wave 4 part 1 (L1, verification and optimisation) held 6 more entries on 2026-11-25 (L1-12, L1-18, L1-20, L1-36, L1-37, L1-38) and wave 4 part 2 (L2, test, benchmark and hardening) held 5 more on 2026-11-27 (L2-45, L2-50, L2-52, L2-57, L2-75). On 2026-11-28 the owner took the recommended answer of all 11 ("take recommended"): 9 were applied, each in its own commit except L1-37, which took two, each with its fix-skeptic's outcome (FIXED-VERIFIED; the edits the driving session made after a verdict are named in the entries and were not re-verified); 2 are answers that change nothing: L1-18 is closed as not applied and L1-20 is accepted with the relay unchanged (the request to quill that it recommends is not yet filed: an action of the owner, outside this repository). The closeout also added one entry, L2-93 (wording that the approved fixes left stale), whose answer was then open. As of 2026-11-28, entries in all, with wave 4: 68; answered: 67; applied: 63 (A4-7 in part); answered with no change to make: 2 (L1-18, L1-20); answered and not applied, still open for the owner: 2, both of wave 3 (A5-12, A5-26); not answered: 1 (L2-93); open in all: 3.** **Update 2026-11-30 (the owner's instruction of that day, "take the recommendations / address the findings", for every open item; the counts are of the ledger as it stands, recounted from its entry headings, which are 68): entries in all, with wave 4: 68; answered: 68; applied: 66 (the 63 of 2026-11-28, which include A4-7 in part, plus L2-93 in `f2e0ef1`, A5-26 in `decd27c` and A5-12 in part in `5d8b7ea` and `cc86082`), of which two are applied in part (A4-7 and A5-12); answered with no change to make: 2 (L1-18, L1-20); not answered: 0; open for the owner: 1, A5-12, for the two parts of its recommended answer that were not done (the elapsed-time Warn, which needs a documented minimum, and the count of clients behind, which needs a design). A4-7 stays "applied in part", the rewrite of the four attribution commits being the owner's call as before; it was not counted open on 2026-11-28 and is not now. The decisions the owner should still make are listed at the end of the "Wave 4 (L2)" section.** Wave 4 part 1 also left two items open that need no owner answer (L1-10 and L1-54; L1-11 and L1-17 landed afterwards, in `39707ed` and `6c9d085`), listed in its section; wave 4 part 2 left 11 test gaps (10 landed on 2026-11-28, L2-58 in part, and three new gaps, L2-90 to L2-92, were found: 4 were open) and 7 candidates of the fuzz re-run open without an entry (the lens gave 8; L2F-2 was fixed afterwards in `e8fd842`), one of them, L2F-1, flagged semantic, listed in its section. Of the 11 test gaps, 10 were landed on 2026-11-28 (`d8a53fd`, `3c27de4`) and L2-58 in part (`bbeb8ef`, remainder open); three new test gaps (L2-90, L2-91, L2-92) were found in the work: 4 test gaps were open then, as the L2 section's table said. *Update 2026-11-30: none of those items is open. L1-10 landed (`0aeb4ed`, `6cde44a`); L1-54 is closed as not done, by decision; L2-58's contexts were converted (`ed2e024`, closed only for those); L2-90 to L2-92 landed (`a319a7c`); L2F-1 was fixed (`193815f`); L2F-3 to L2F-7 are in the tree as fuzz targets (`bee4214`, `42e8e78`); L2F-8 was decided (no seam). Two ids were added and landed: L2-94 (`34a2725`) and L2-95 (`8531dee`). The fuzz targets in the tree are 29 (`go test -list '^Fuzz' ./...`).* L1 and L2 are separate records and separate sections. All 22 of wave 2 were applied, each in one commit, and every fix-skeptic said FIXED-VERIFIED; no fix of wave 2 was rejected and none was left unapplied. One answer is partial, from wave 1: A4-7 (applied in part; whether to rewrite the four attribution commits is still the owner's call, see its entry). Small points the fix-skeptics left because the entry did not authorise them are named in the entries (A6-6, A6-13, A6-17, A3-7). The answer to each entry, and the commit that applied it, is the line "Owner's answer" under the entry (dated 2026-11-17 for wave 1 and 2026-11-18 for wave 2); the "Answer" column of the summary says applied, applied in part, or, for the two entries of wave 3 that were answered and not applied (on 2026-11-24; both rows now say what was applied on 2026-11-30), taken and not applied. For wave 3 the date is 2026-11-24 and for wave 4 it is 2026-11-28. The eleven entries of wave 4 (six of L1, five of L2) are answered; the line of L2-93, the one entry still unanswered on 2026-11-28, read "Owner's answer: open" and was answered and applied on 2026-11-30 (its entry says how).

This file is the ledger of the items stage 2 of the audit holds for the owner. Later waves of stage 2 append to it; each wave adds its entries
below the last one and updates the summary table and the coverage statement. This is the record of wave 1 (W1) first; the record of wave 2 (W2) follows it, after the wave 1 coverage statement, and the record of wave 3 (W3, pass A5) follows that, after the wave 2 coverage statement; the record of wave 4 part 1 (W4, L1) follows that, after the wave 3 coverage statement; the record of wave 4 part 2 (W4, L2) follows that, after the wave 4 (L1) coverage statement.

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

---

## Wave 2 (A3 and A6)

Wave 2 (W2) ran pass A3 (the threat model and six lenses) and pass A6 (format compatibility between versions). It examined the tree at commit `b171f8f`
(`v0.1.5-60`). Its full records are [../passes/a3-threat-model.md](../passes/a3-threat-model.md) and
[../passes/a6-format-compatibility.md](../passes/a6-format-compatibility.md). **The wave held 17 items. The owner answered all 17 on 2026-11-18, and all 17 are
applied** (verified: each commit is on `main` and carries its finding id in the subject; `main` is at `84dd72f`, a descendant of `7655dfc` with 22 commits after it,
one for each of the 17 and one for each of the five below). Each entry carries the "Owner's answer (2026-11-18)" line with the commit and the fix-skeptic's outcome (reported by
the driving session from the fix-skeptics' runs; not re-run for this ledger), and the "Answer" column of the summary is changed. The text of each entry below, from its claim to its
"Fix written out", is as the wave wrote it and is not revised; where a fix differs from what an entry wrote out, the answer line says how.

Five items that had no id in the wave's ledger came up while the fixes were written and checked: A3-18, A3-19, A3-20, A3-21 and A6-21. They are entered below
(A6-21 after A6-18, the others after A3-16) with their answers, and are fixed under the owner's "fix everything this wave finds".

Two of the 17 (A6-14 and A6-16) were held because the fix the wave wrote was rejected by its fix skeptic, or because no fix could be written without
a held change; they are marked "fix rejected". The owner took the recommendations for both: A6-14 was applied as a corrected note (the drafted text was wrong in one place) and A6-16 as documentation, not a drain (see their answer lines). The other 15 are held because the change they need touches a held-list item (a default limit, a
status or error code, an exported API, the configuration, access or bindings file, CLI output, a numbered decision); each entry names which.

**Labels** follow wave 1. *Verified* means read at the cited lines, or run, by the named auditor, skeptic or writer of this wave, with the tree at
`b171f8f`; *reported* is a document or a run not repeated; *inferred* names what it rests on. I re-ran nothing for this ledger. Citations are
the ones the wave gave at `b171f8f`; see the coverage statement for the lines I re-read in the checkout as it is now.

**Protected decisions in this wave.** Evidence against decisions 2, 3, 12, 18, 19, 25 or 27 is reported and never acted on. One item carries such
evidence: **A3-8** (a restore of the root re-arms a spent one-time token) is evidence about **decision 27**, recorded as evidence only; nothing is
changed or proposed against decision 27. No other item argues against a protected decision. Decisions that held items would change or amend: 40
(wording only), 50, 55, 66, 68, 70, 71, 75 (no change), 80, 83; guarantee G9 (wording); none of them is on the protected list.

### Summary of wave 2

Filed is the severity the auditor gave; "Skeptics" is each skeptic's rating, REFUTE first. Where the two skeptics disagreed on whether a defect
exists, "Final" says "split"; the wave recorded CONFIRMED for all 17 and arbitrated none by vote, and the entry says what the dissent was.

| Id | Title | Kind | Filed | Skeptics (severity) | Final | Why held | Answer |
|---|---|---|---|---|---|---|---|
| A6-5 | An ack or read answer of an unknown version is retried until the context ends, cause hidden | compat | low | info at most (refuted as a defect), low | CONFIRMED low (split) | error text of a call that `quill-relay append` prints; one clause of decision 50; the terminal alternative is an exported API and decision 50 | applied |
| A6-6 | A commit body naming both `next` and `time` is accepted when `next` is 0 | gap | low | low, low | CONFIRMED low | one body moves from 200 to the documented 400 (a status code, strictly read) | applied |
| A6-9 | A bindings file with no `version` loads as version 1; `{}` gives every client a permanent 401 | compat | low | low, low | CONFIRMED low | narrows which bindings files load; 200 or 401 becomes 503 | applied |
| A6-13 | A token with an unknown version prefix is refused as "not an enrolment token" | doc | info | info, info | CONFIRMED info | text printed by `quill-relay enrol` | applied |
| A6-14 | The downgrade note omits that an unfollowed reset, and the reset counts, are undone | doc | low | low, low | CONFIRMED low | fix rejected; the text is the owner's to approve | applied (corrected text) |
| A6-16 | An oversize body over HTTP/1.1 is often answered 413 and the connection closed, so the client sees a reset | bug | low | low, low | CONFIRMED low | fix rejected; every code fix is a new default limit or a changed refusal | applied (documented, not drained) |
| A6-17 | A rotation secret issued by the old relay for a key in grace is redeemed by the new relay and binds a successor with no expiry | security | low | low (refuted as a defect of this tree), low | CONFIRMED low (split) | refusal rule at `POST /v1/enrol` goes beyond the owner's A1-11 answer and decision 68 | applied |
| A6-18 | `quill-relay` reports a bad integer flag value with the usage line only | hygiene | low | low, info (refuted as a defect) | CONFIRMED low (split) | stderr text of every verb on a flag error | applied |
| A6-21 | The user guide says a newer relay refuses a listen address with no port that an older one accepted | doc | raised in passing | not rated | not rated (raised after the audit) | documentation only; the sentence is true at start only for an empty port | applied |
| A3-1 | All strangers share one 8-slot request bucket on `/v1/enrol` | security | medium | low, not stated | CONFIRMED low | a default limit stops applying to one principal; decisions 70, 71 | applied (bound lifted, not set to `limits.concurrent`) |
| A3-4 | DELETE on a consumer clears its protection without the `protect` grant | security | high | low to medium (refuted as a defect), medium | CONFIRMED medium (split) | 200 becomes 403; widens the documented meaning of `protect`; decision 55 | applied |
| A3-5 | One principal with a consume prefix can exhaust the topic-wide consumer-name bound, permanently | security | medium | low, low | CONFIRMED low | a new default limit and configuration key; refusal text; G9 and decision 83 | applied |
| A3-6 | One principal's tiny-record appends hold a topic's lock for 0.2 to 0.4 s each | degradation | medium | low, medium (top of range) | CONFIRMED low | a default limit (`limits.records`) | applied |
| A3-7 | Each live consumer lease holds a file descriptor the connection limit does not budget | degradation | low | low, low | CONFIRMED low | a new relay-wide limit and configuration key; 500 becomes 503 | applied |
| A3-8 | A restore of the root brings back revoked keys and spent one-time tokens, and the guide does not say so | doc | medium | low, medium | CONFIRMED low | evidence about protected decision 27; a code fix would change the bindings format | applied |
| A3-12 | The `quill-relay` CLI prints relay-supplied strings to the terminal unescaped | security | medium | low, low | CONFIRMED low | CLI output; decision 80 | applied |
| A3-13 | A read answer is decoded into memory with no check against the limit asked for | security | medium | low, low | CONFIRMED low | a client default limit; the request now carries a limit | applied |
| A3-16 | The text-mode record printer still emits some invisible printable characters raw | hygiene | low | low, low | CONFIRMED low | CLI output; decision 80 | applied |
| A3-18 | A FIFO given as `-config` hangs `quill-relayd -check` and start | gap | raised in passing | not rated | not rated (raised after the audit) | error text and exit of a path that used to hang | applied |
| A3-19 | A FIFO named `bindings` hangs `OpenStore` | gap | raised in passing | not rated | not rated (raised after the audit) | refusal as 503 of a path that used to hang; decision 66 | applied |
| A3-20 | Three statements that every producer gap is logged at Error are stale after A3-15 | doc | raised in passing | not rated | not rated (raised after the audit) | comments and one document bullet | applied |
| A3-21 | The Debug line "request abandoned" has no `addr` and no budget | hygiene | raised in passing | not rated | not rated (raised after the audit) | a Debug log line | applied |

Severity notes. For A3-1, A3-5, A3-6, A3-8, A3-12 and A3-13 the wave rated the item below its filing (medium to low) on the skeptics' reasoning
(preconditions an operator grants, bounded effect, no loss); the owner may rate them on the deployment. A3-8 is the one where the second skeptic
kept medium (an operator following the guide's own restore advice silently revives a stolen key); the wave recorded low. A3-4 is recorded medium, not
the filed high: the first skeptic found the same loss reachable through a lease and a commit past the head by the same principal (inferred, not run),
the second reproduced the DELETE path and rated it medium.

Prior-classed items: none of the 17 is classed prior. A6-13, A6-9 and A6-5 are about the same rule (decision 4: every format is versioned and a reader
that meets another version says so); they are separate defects in three readers.

---

### A6-5 An ack or record-frames answer of an unknown version is retried until the caller's context ends, and the cause is hidden

- **Claim.** Decoding an ack or a record-frames response whose version byte is not 1 returns `wire.ErrVersion`, which the client treats as a
  transient failure: it resends or re-reads with backoff until the caller's context ends, and the error the caller sees is only the context's.
  An envelope of an unknown version is handled the other way (permanent, `ErrVersion` shown).
- **Grounds.** Verified by running (REPRODUCE, a scratch test against a TLS stub answering every request with a body that starts 0x02):
  `Stream.Append` gave "context deadline exceeded" after 3 s and 11 requests; `Reader.ReadWait` the same. The held-writer's run: `Append`, `ReadWait`
  and `Sync` return only the context error, `Close` only `ErrUndelivered`. Verified by reading: `client/client.go:430-438` (a failed `DecodeAck`
  becomes `unusable(err)`, not a `*StatusError`); `client/reader.go:84-86` (the same for `DecodeFrames`); `client/reader.go:144` (the terminal
  list names `envelope.ErrVersion` and `envelope.ErrInvalid`, not `wire.ErrVersion`; re-read at the current checkout, unchanged);
  `client/stream.go:92-93` and `:133` (`Append` returns a bare `ctx.Err()`); `client/producer.go:395-418` (the default branch sets `failing` and logs
  nothing, so `Close` returns only `ErrUndelivered`). A grep of `ErrVersion` over non-test files finds no other client handling. Reported (from
  reading, not run): `quill-ship` logs the cause at most once a minute (`ship/ship.go:163-171`). New fact, verified by running `DecodeAck` and
  `DecodeFrames`: a 200 whose body starts with an HTML tag (byte 0x3c) also decodes as `ErrVersion` ("ack version 60"); the client checks only the
  200 status (`client/client.go:344`, `:351`), so "unknown version" is not only "a newer relay".
- **Scenario.** The relay as an older client sees it. If a future relay changed the ack inside `/v1`, every producer would resend each batch (stored
  once, acknowledged as duplicates) for the life of its context, ending in `ErrUndelivered` with nothing naming the version. The realistic case
  today (inferred, from `docs/protocol.md:7`: a changed layout needs a new version) is a relay upgraded and rolled back, a mismatched binary, or a proxy
  that replaced a body.
- **Skeptics.** REFUTE: REFUTED. The mechanism is real, but it is the documented rule: decision 50 ("the status alone decides a retry", "an ack that
  does not cover the request acknowledges nothing") and decision 35; an undecodable 200 is by design a retry because append is idempotent; the envelope
  comparison does not hold (a stored record re-reads the same, a transient answer does not); the scenario is unreachable against a conforming relay;
  the cause is visible to `Stream.OnRetry` and to `quill-ship`; at most info. REPRODUCE: CONFIRMED, low, with the run above; case unreachable today.
  No arbiter. The writer's recommendation keeps the retry the REFUTE skeptic defends and only names the cause, so the two readings are not in
  conflict about behaviour.
- **Disposition.** Held. The terminal fix (make an unknown version permanent) needs a new exported error or changed `Append`, `ReadWait` and `Producer`
  results (permanence is recognised only through `*StatusError`, `client/client.go:146-148`, `:383-386`, `client/stream.go:117-119`,
  `client/producer.go:396`) and reinterprets decision 50. The recommended fix changes only the text of one error value, in the unknown-version case;
  `quill-relay append` prints that text, so it sits at the edge of "CLI output". It adds one clause to decision 50 and one sentence to `docs/protocol.md`.
- **Changes.** Decision 50: one clause ("and neither does one of a version the client does not know; it is retried, and named when the context ends").
  `docs/protocol.md` (Ack and Record frames, version 1) and `docs/userguide.md` get one sentence each. If the owner answers "terminal", decision 50's
  rule itself changes. Decisions 4 and 35 are cited, not changed. No protected decision.
- **Recommended answer.** Do not make it permanent. Keep the retry and name the cause when the context ends: the returned error joins the context
  error (`ErrUndelivered` for `Close`) with the last answer's error, if that was of an unknown version. Example: `context deadline exceeded (the relay's
  last answer: relay client: unusable answer: wire: unknown version: ack version 2)`. `errors.Is` still finds `context.DeadlineExceeded` and
  `ErrUndelivered`. Confidence moderate to high that it is the better choice (it is a policy call). Why retry stays right (inferred, from the
  single-writer design and decision 50): on a rollback a producer heals itself and delivers its buffer with nothing stored twice, whereas a permanent
  error would stop the `Producer` (`producer.go:394-400`) and the next `Client.Topic` would abandon the old buffer. Runner-up: terminal handling with an
  unexported sentinel plus a new exported error; it lost because it turns a recoverable rollback into a dead `Producer` and abandoned records. Rival
  not ruled out (inferred): an operator may prefer fail-fast on a version mismatch; if so, answer "terminal instead" and this entry is re-cut.
- **Fix written out.** Files: `client/client.go`, `client/stream.go`, `client/reader.go`, `client/producer.go`, a new `client/version_test.go`,
  `docs/protocol.md`, `docs/userguide.md`, `docs/design/decisions.md`. Nothing in `internal/wire`, `server`, `ship` or `cmd`. A prototype was written and
  run in a scratch copy of `b171f8f`; its diff is `docs/_scratch/w2-hold-a6-5/a6-5-prototype.patch` and its test
  `docs/_scratch/w2-hold-a6-5/a6-5-version_test.go.txt` (copy to `client/version_test.go`); scratch is gitignored, so if they are gone the change in
  words is:
  1. `client/client.go`, after `unusable`: `func stopped(ctx context.Context, unknown error) error` returns `ctx.Err()` when `unknown == nil`, else
     `fmt.Errorf("%w (the relay's last answer: %w)", ctx.Err(), unknown)`.
  2. `client/stream.go`, `Append`: a `var unknown error` before the loop; set to nil on success together with `first, recs, attempt`; after the
     success branch and before the `ctx.Err() != nil` test, `if errors.Is(err, wire.ErrVersion) { unknown = err }`; both `return total, ctx.Err()`
     (lines 92-93 and 133) become `return total, stopped(ctx, unknown)`.
  3. `client/reader.go`, `readWait`: `var unknown error`; nil after a successful `r.read`; after the terminal `switch` (a permanent error still
     returns unchanged) set it from `wire.ErrVersion`; the `ctx.Err()` returns at line 129 and at the final backoff wait (157) become
     `stopped(ctx, unknown)`; the one at 140 (pacing after an empty answer) stays.
  4. `client/producer.go`: a field `unknown error` (guarded by `mu`) beside `failing`; nil in `drain`'s `case err == nil`; set in the default
     branch on `wire.ErrVersion`; `Sync`'s `<-ctx.Done()` arm returns `stopped(ctx, unknown)` (read under `p.mu`); `Close` wraps `undelivered` as
     `fmt.Errorf("%w (the relay's last answer: %w)", undelivered, p.unknown)` when `p.unknown != nil`.
  5. Doc comments: `Stream.Append` (stream.go:64-72), `ReadWait`, `Producer.Sync`, `Producer.Close` gain "(joined with the relay's last answer when that
     was of a version this client does not know)"; the `postAppend` comment (about client.go:404) says "an error worth retrying, which names its cause
     when the context ends".
  6. Test `TestAnAnswerOfAnUnknownVersionIsNamedWhenTheContextEnds` (uses `serveTLS`, `dial`, a handler answering 200 with `{2,0,0,0,0,0,0}`; a
     300 ms context): `Stream.Append`, `Reader.ReadWait` and `Producer.Sync` return `errors.Is` `DeadlineExceeded` and `wire.ErrVersion` with at least
     2 requests seen (the retry is kept); `Producer.Close` returns `ErrUndelivered` and `wire.ErrVersion`. It takes about 3 s (Close waits
     `CloseTimeout`, 2 s). Verified: it fails on `b171f8f` (`Stream.Append = context deadline exceeded, want the context's error and
     wire.ErrVersion`), passes with the patch, and fails again with the four client files stashed.
  7. Documents: `docs/protocol.md`, Ack (version 1) and Record frames (version 1): "A client that meets another `version` byte treats the answer as
     unusable and tries again, and names the version when its context ends. It does not give up, because the relay may have been rolled back."
     `docs/userguide.md`, after the "A refusal no retry can change stops the producer" bullet: an answer in a version the client does not know is
     retried, and `Append`, `Sync`, `ReadWait` and `Close` show it in their error. `docs/design/decisions.md` row 50: the clause above.
  Verified with the patch (scratch copy, `GOWORK=off`): `go vet ./client` clean; gofmt clean; `go test -race ./client ./ship ./cmd/... -count=1` green
  (client 87.7 s, ship 54.4 s, cmd 28 s in all) with a first version of the test; after the log lines were added only
  `go test -race ./client -run TestAnAnswerOfAnUnknownVersion -count=1` was re-run, green. Unexecuted: the full suite on the final test file
  (`GOWORK=off go test -race ./... -count=1` in a worktree before committing).
- **Reproduction.** A TLS stub that answers 200 with a first byte of 0x02 to every request; call `Stream.Append` and `Reader.ReadWait` with a 3 s
  context: "context deadline exceeded" and 11 requests each. `GOWORK=off go test ./client -run <name> -v -count=1`.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 1ca1359 (fix-skeptic: FIXED-VERIFIED). Applied as the entry's recommended answer: the retry is kept, and when the context ends `Stream.Append`, `Reader.ReadWait`, `Producer.Sync` and `Producer.Close` join the context's error (`ErrUndelivered` for `Close`) with the last answer's error when that was `wire.ErrVersion`; `errors.Is` still finds `context.DeadlineExceeded` and `ErrUndelivered`. Decision 50 has the clause, with an amendment note. The prototype patch applied cleanly to the current `main`. Compatibility was shown by the diff, not by a run of a v0.1.5 binary (reported by the fix-skeptic): the commit changes nothing in `server`, `internal`, `wire`, `ship`, `cmd` or any format, only client error text and documents (verified by the fix-skeptic from the diff; that a v0.1.5 client and stored files therefore behave as before is inferred).

### A6-6 A commit body that names both `next` and `time` is accepted when `next` is 0

- **Claim.** `docs/protocol.md` says a commit has exactly one of `next` and `time` and that both or neither is 400 `malformed`; the handler treats
  `next: 0` as absent, so `{"next":0,"time":N}` is a time seek with status 200.
- **Grounds.** Verified by running against the handler (REPRODUCE and the held-writer): `PUT .../consumers/{name}/offset` with
  `{"next":0,"time":0}` gives 200 `{"offset":1,"lag":20}`; `{"time":0,"next":0}` 200; `{"next":null,"time":0}` 200; `{"next":7,"time":0}` 400
  "give exactly one of next and time"; `{"next":0}` alone and `{}` 400. Verified by reading: `server/lease.go:255` `(req.Next == 0) == (req.Time == nil)`
  (re-read at the current checkout, unchanged); `internal/wire/control.go:48-51` (`Next uint64` with `omitempty`, so a present zero decodes as absent);
  `docs/protocol.md:245` ("exactly one of the two") and `:269` ("both or neither"); the existing "both" row of `TestLeases`
  (`server/read_test.go:503`) uses `Next: 2`, which is why it went unnoticed.
- **Scenario.** An enrolled lease holder sends `{"next":0,"time":T}`, expects 400 and gets a seek of its own consumer. No other principal is
  affected; 0 is never a valid offset; the Go client cannot produce the body.
- **Skeptics.** REFUTE: CONFIRMED, low strictness gap. DOC: CONFIRMED, low; the code is the side that is wrong (the document is the stricter
  contract). Severity filed low, both low.
- **Disposition.** Held. The only held-list item it touches is "status code", narrowly: one body moves from 200 to the 400 the document already
  states. The writer recommends the owner treat it as not semantic; the strict reading of "status code" is the owner's.
- **Changes.** None of the numbered decisions or guarantees. Decision 12 (protected) is not touched (the lease check is unchanged); decision 37 (the
  bodies are specified route by route) is applied, not amended; decision 54 keeps its signature. The one client byte change: `Commit(0)` sent `{}`
  and now sends `{"next":0}`; both get 400 from the server (message text differs, status and code do not).
- **Recommended answer.** Yes, apply it, as a fix to the documented rule (semantic=false on the writer's reading). Make `wire.CommitRequest.Next` a
  `*uint64` and test presence. Confidence high (built and run). Runner-up: leave the handler and amend `protocol.md:245` and `:269` to say that
  `next: 0` counts as absent; it lost because it rewrites the document to match an accident of `omitempty`. Also rejected: a custom `UnmarshalJSON`
  (more code for the same result); rejecting `next: 0` in the handler (it cannot work, a `uint64` with `omitempty` cannot tell
  `{"next":0,"time":T}` from `{"time":T}`). `{"next":null,"time":0}` stays a valid time seek (null reads as absent); noted so the owner knows.
- **Fix written out.** Production, 4 lines in 3 files: (1) `internal/wire/control.go` type `CommitRequest`: `Next uint64` becomes
  `Next *uint64` with the same tag (gofmt realigns `Time`); (2) `server/lease.go:255`: `(req.Next == nil) == (req.Time == nil)`; (3)
  `server/lease.go:267`: `l.consumer.Commit(*req.Next)` (safe: the guard established `Next != nil` on that branch); (4) `client/consumer.go:176`:
  `wire.CommitRequest{Next: &next}`. Tests (the pointer type breaks 18 literal sites in 4 files): add `func u64(n uint64) *uint64` to
  `server/read_test.go` and `internal/wire/control_test.go`; rewrite every `CommitRequest{Next: N}` to `Next: u64(N)` (`server/read_test.go`: 14
  sites; `server/auth_test.go:421`; `internal/wire/control_test.go:39`); `control_test.go:56` `got.Next != 0` becomes `got.Next != nil`;
  `client/consumercommit_test.go:39` `stored = *req.Next`. Regression rows in `TestLeases` (400 `malformed` each): "both, next zero"
  `{Next: u64(0), Time: &zero}`, "both, time first" the raw string `{"time":0,"next":0}`, "next zero alone", "next null alone" `{"next":null}`; and a
  wire row `{"next":0}` in `TestControlBodies` pinning that a zero is written. Documents: `docs/protocol.md` needs no change (optional one
  sentence after `:245`); no CHANGELOG, decision or guarantee text. Verified in a scratch copy of `b171f8f`: gofmt, `go vet ./...` clean;
  `go test -race -count=1 ./internal/wire ./server ./client` ok (wire 1.3 s, server 95.6 s, client 84.5 s); `go test -fuzz FuzzDecodeControl
  -fuzztime 10s ./internal/wire` pass (about 1.7 million executions). Red before green observed: with the guard emulating the old rule,
  `TestLeases` fails with `a commit of both, next zero: 200 {"offset":1,"lag":20}`. Unexecuted: the whole `./...` gate, the client `Commit(0)` path end
  to end, the live tier. Rollback is a revert of the four lines.
- **Reproduction.** The four rows above in `TestLeases` on `b171f8f`: "both, next zero" and "both, time first" fail with 200.
  `GOWORK=off go test ./server -run TestLeases -count=1`.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in a1f20eb (fix-skeptic: FIXED-VERIFIED). Applied as recommended: `wire.CommitRequest.Next` is `*uint64`, the handler tests presence, so `{"next":0,"time":T}` in either member order is refused with 400 `malformed` "give exactly one of next and time" (before, a time seek and 200); the Go client's `Commit(0)` now sends `{"next":0}`. One correction by the fix-skeptic (verified by its run): the writer's statement that `{}` and `{"next":0}` give the same message is wrong. The guard does not fire for `{"next":0}`; quill refuses it (400 "offset out of range"), so status and code are the same as for `{}` and only the text differs, as the entry said. Left as it was, because the entry does not authorise it (reported by the fix-skeptic): the CLI's `-next 0 -time T`, the one remaining read of a zero as absent. Not run: a real v0.1.5 binary with old files against a relay process; a v0.1.5 client against the changed relay was run in a scratch overlay. **Update 2026-11-23 (the leftover applied, uncommitted at the time of writing):** `quill-relay commit` now refuses `-next` given together with `-time` whatever the value of `-next`, with the usage line (`fs.Visit` finds that `-next` was named); `-next 0` alone is refused as before. A row in `TestTheDataVerbsRefuseWrongArguments` failed on the unchanged code (the call went to the relay) and passes with the change. A CLI-visible change, from a request that would have been taken as a time seek to a usage error.

### A6-9 Bindings file: a missing `version` member is read as version 1, so `{}` is a valid empty file and every client gets a permanent 401

- **Claim.** The bindings reader is the only one of the three versioned JSON files that accepts a file with no `version` member. `{}`, or a file that
  holds bindings but no version, loads as version 1. `{}` then means "nobody is enrolled" and every request gets 401 `unauthenticated` (permanent
  for clients) instead of 503 `busy`.
- **Grounds.** Verified by reading: `internal/keys/store.go:172` `load()` builds the snapshot with `data: stored{Version: FileVersion}` before
  `DecodeStrict` fills it (re-read at the current checkout, unchanged), so an absent member leaves 1 and `check()` (`:219`) passes; the key file
  (`file.go:86`, `var j fileJSON`) and the access file (`server/access.go:73`) start from 0 and refuse an absent version; `store.go:317` always writes
  version 1; `internal/codec/strict.go:17-19` rejects only unknown or duplicate members. Verified by running (REPRODUCE, store level): `{}` opens with 0
  bindings and nil error; `{"bindings":[],"tokens":[]}` the same; `null` and `{"version":0}` give "version 0, want 1"; with `{}` on disk `Lookup`
  gives `ok=false, err=nil` (the 401 path, `server/keys.go:145-151`) and with `{"version":2}` an error (the 503 path). Reported (the auditor's daemon
  run, not repeated): with the file replaced under a running relay `{}` gives `401 unauthenticated`, `null` and a version-2 file 503, and a file
  with the version line deleted but the bindings kept serves 200. No test feeds a version-less bindings file.
- **Scenario.** An operator, a restore script or a config-management run leaves `{}` in `<root>/.relay/bindings`. On the next request every producer
  and shipper gets 401, which stops them for good; under a 503 they would retry until the file was put right.
- **Skeptics.** REFUTE: CONFIRMED (low; only a hand-made or tool-made file produces the state). REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held. It touches the bindings file (a file with no `version` member is now refused) and a status (`{}` gives 401 today, a
  version-less file with bindings gives 200; both become 503). Nothing else on the list changes (the written format is unchanged).
- **Changes.** Decision 66 (an unreadable or undecodable file is 503, never 401, never "nobody is enrolled"): enforced, wording needs no change
  (optional clause). Decision 72 (the files are decoded strictly): the rule is aligned across the three files. G10 is the rationale. A1-13 is the
  precedent. `docs/protocol.md:471-475`: one sentence. CLI side effect: `enrol issue`, `bind`, `revoke` and `list` on such a file used to work (and
  the writing verbs silently rewrote it as version 1); they now fail with the unavailable error naming "version 0, want 1" and leave the file as it was.
  An operator who hand-writes `{}` to start from nothing must write `{"version":1,"bindings":[],"tokens":[]}` or leave no file.
- **Recommended answer.** Yes. Confidence high that it is a defect, moderate on whether the owner wants more than one doc sentence. Refuse an absent
  version as the key file and the access file already do. The only thing that makes this reader differ is the seed at `store.go:172`, which looks
  like an accident (inferred: nothing reads `sn.data.Version` except `check()`). Runner-up: keep accepting it and document `{}` as the deliberate
  form of "nobody enrolled"; it lost because a damaged file that reads `{}` becomes indistinguishable from an intended empty state, the confusion
  decision 66 forbids (the legitimate empty states exist: no file, or the version-1 file with empty lists).
- **Fix written out.** (1) `internal/keys/store.go:172`: change to `sn := &snapshot{byKey: map[ID]Binding{}}`; nothing else in the file. `check()`
  already refuses `Version != FileVersion`; a store that never saw a file still starts empty because `read()` returns nil on `ErrNotExist` before
  decoding. Keep the message text. (2) Test: in `TestABindingsFileThatCannotBeUsedIsNeverAnEmptyOne` (`internal/keys/store_test.go`, "another version"
  row at line 634) add rows `"no version": "{}"` and `"no version, kept": strings.Replace(string(good), "  \"version\": 1,\n", "", 1)`; the existing loop
  asserts `Lookup` `ok=false` with `ErrUnavailable`, `Issue` `ErrUnavailable`, the file not rewritten, `OpenStore` `ErrUnavailable`. Verified in a scratch
  copy: with only the two rows the test fails on `b171f8f` for both rows (`Lookup = false, <nil>`; `Issue = <nil>`; file rewritten; `OpenStore = <nil>`);
  with the one-line change it passes; `go test ./internal/keys ./server -count=1` passes (6.98 s, 105.3 s); `go vet ./internal/keys` clean;
  `-fuzz FuzzOpenStore -fuzztime 15s` about 37k executions, no failure. (3) Optional seeds `{}` and `{"bindings":[],"tokens":[]}` in `FuzzOpenStore`
  (`internal/keys/fuzz_bindings_test.go`). (4) `docs/protocol.md` Bindings file section, after "until the file is put right or put back.": "A file with no
  `version` member, such as `{}`, is refused like one of another version." Not run: the whole `./...` gate and a daemon-level request. Command:
  `GOWORK=off go test ./... -count=1`, then replace the bindings file under a running relay (scratch) with `{}` and expect 503 `busy`.
  Commit: `fix(keys): a bindings file with no version is refused like one of another version (A6-9)`.
- **Reproduction.** A scratch test that calls `OpenStore` on a directory holding `{}` and lists: 0 bindings, nil error.
  `GOWORK=off go test ./internal/keys -run <name> -v -count=1`.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 2f10ed0 (fix-skeptic: FIXED-VERIFIED). Applied as recommended: the seed `data: stored{Version: FileVersion}` in `(*Store).load` is removed, so a bindings file with no `version` member decodes to version 0 and `check()` refuses it ("version 0, want 1", `ErrUnavailable`, so 503 busy and never 401). Both new test rows failed on the unfixed code and pass now (verified by the writer and repeated by the fix-skeptic). Not run: a daemon process started from a configuration with a file replaced under it (a server-level test stood in for it; inferred equivalent) and `enrol issue` as a command. The v0.1.5 skew run showed two divergences, none touching bindings (the relay's log lines carry `addr=`, and one append-refused CLI row differs); the fix-skeptic inferred they come from earlier commits of this wave, since the run between the previous and this commit showed none beyond the allow-list.

### A6-13 An enrolment token with an unknown version prefix is refused as "not an enrolment token", unlike every other file

- **Claim.** A token `qre2_...` is refused with the same words as garbage: `relay client: not an enrolment token`. The key file says
  `version 2, want 1`, and the bindings file names the version. The token's version prefix is the only version marker whose refusal does not say so.
- **Grounds.** Verified by running (the held-writer): `quill-relay enrol -out x.key qre2_<valid body>` prints `quill-relay enrol: relay client: not
  an enrolment token`, exit 1, no key file made; `garbage` and `qre3_x` print the same; a version-2 key file prints `key file v2.key: version 2,
  want 1`. Verified by reading: `internal/keys/file.go` `ParseToken` (`:317-320` at `b171f8f`) returns the bare `ErrToken` for any prefix but `qre1_`;
  the key file's message at `file.go:87` and the bindings message at `store.go:220`. Not checked: the access file's wording. Correction to the skeptics:
  `internal/keys/keys_test.go:449` does have a row "another version" (`qre2_` plus the body) that asserts only `errors.Is(err, ErrToken)`; it passes
  before and after, so the fix needs a new test.
- **Scenario.** A future relay issues `qre2_` tokens; an operator hands one to a client on an older release, the client reports a malformed token and
  the operator re-issues it three times before suspecting the version.
- **Skeptics.** REFUTE: CONFIRMED, info (the refusal is loud and fail-closed, no key file is made, no second version exists). DOC: CONFIRMED, info;
  neither side is wrong strictly, the document is silent (`docs/protocol.md:341`: "the `1` is the version"). No arbiter.
- **Disposition.** Held. CLI output: `quill-relay enrol` prints the error text of `keys.ParseToken`. Not touched: any wire or stored format (the server
  never parses a token; the only non-test caller is `client/identity.go:173`), route, status, code, header, exit code (stays 1), default limit,
  decision or guarantee. `ErrToken` stays and `errors.Is(err, keys.ErrToken)` still holds, so no exported API changes under the recommended answer.
- **Changes.** None of the decisions (decision 4 is the nearest backing and is extended in practice, not amended). `docs/protocol.md`: one sentence and
  one Changes row.
- **Recommended answer.** Yes, the minimal fix: keep `ErrToken`; a prefix of the form `qre<N>_` with `N` other than 1 returns a wrapped `ErrToken`
  whose text names the version, `not an enrolment token: version 2, want 1`, mirroring the key file. Add no exported identifier. Confidence high
  (prototype red then green). Runner-up: an exported `ErrTokenVersion`; it lost because nothing in the module needs to tell the two refusals apart
  (inferred from the single non-test caller). Third option (document the generic message, change nothing) is not recommended. The wording is the
  owner's call; an upgrade hint was left out to match the key file.
- **Fix written out.** (1) `internal/keys/file.go`: add `"strings"`; add
  `otherVersion(s string) (string, bool)`: `rest, ok := strings.CutPrefix(s, "qre")`, count leading digits `n`; not a version if `n == 0`, `n > 4`,
  `rest[0] == '0'`, `n >= len(rest)` or `rest[n] != '_'`; otherwise return `rest[:n]` and whether it is not `"1"`. `ParseToken` checks `len(s) > 1024`
  first (plain `ErrToken`), then `if v, ok := otherVersion(s); ok { return Token{}, fmt.Errorf("%w: version %s, want 1", ErrToken, v) }`, then the
  existing prefix test and decode unchanged. Only the digits are echoed, never any of the token (a secret). (2) `internal/keys/keys_test.go`: leave
  the row at `:449`; add `TestTokenOfAnotherVersion`, a table of input to exact `err.Error()` with `errors.Is(err, ErrToken)` on every row. Versioned
  text for `qre2_`+body, `qre2_`, `qre2_!!!!`, `qre10_`+body, `qre9999_x`; plain text for `qre0_x`, `qre2`, `qre_x`, `qre01_`+body, `qre12345_x`, `qre2x_x`,
  `QRE2_x`, `qre2_` plus 1100 letters, `qre1_!!!!`, `garbage`. Print at most 12 characters of an input in a failure message (`%.12q`). (3)
  `cmd/quill-relay/main_test.go`: one row next to "enrol with nonsense" (`:245-246`): a `qre2_` token, expect `exitError` and `version 2, want 1`.
  (4) `docs/protocol.md`, Enrolment token (version 1), one sentence after the table, and a Changes row in the form of the A1-11 row ("Text only, no byte
  changed (owner's approval of A6-13)"). No change to `decisions.md`, `userguide.md` or `reference.md` (a grep for the old text found nothing there).
  Verified in a scratch copy: the new test fails on `b171f8f` for every version row and passes with the change; `go vet ./...` clean;
  `go test ./internal/keys ./cmd/quill-relay ./client -count=1` passes; `FuzzParseToken` 20 s no failure. Commit: `fix(keys): a token of another version is
  refused with its version, as a key file is (A6-13)`.
- **Reproduction.** `quill-relay enrol -out x.key qre2_<valid body>` on `b171f8f`: the generic message, exit 1.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 5e9f34e (fix-skeptic: FIXED-VERIFIED). Applied as recommended: `ParseToken` still refuses a token over 1024 bytes first (plain `ErrToken`), then a prefix `qre<N>_` with N of one to four digits, no leading zero and not 1 gives `ErrToken` wrapped with "version N, want 1" (only the digits are echoed); `errors.Is(err, ErrToken)` holds, the exit code stays 1 and the key file is still not made. The exported `ErrTokenVersion` runner-up was not taken. Two minor notes by the fix-skeptic, neither authorised by the entry and so left (reported): the sentence added to `docs/protocol.md` is slightly broader than the code, and one audit reference line is stale. **Update 2026-11-23 (both applied, uncommitted at the time of writing):** the `docs/protocol.md` sentence now says what `otherVersion` accepts (`N` of one to four digits, no leading zero, not 1), and `reference/format-compatibility.md` row 14 says the refusal names the version, with the commit. The v0.1.5 skew run showed three divergences (log `addr=` attribute, one append-refused CLI row); the run between the previous commit and this one was clean (reported by the fix-skeptic, so inferred not to come from this commit).

### A6-14 The downgrade note omits that a stream reset not yet followed by a record, and the reset counts, are undone (fix rejected)

- **Claim.** `docs/userguide.md` (section "What the relay remembers about a stream", the bullet about an older relay, `:411-413` at `b171f8f`) says
  that going back to an older relay rebuilds the topic from the whole log (slower) and forgets streams whose records retention deleted. It does not
  say that a reset whose lowered mark has no later record in the log reverts to the old mark, that the reset and gap counters restart from what the
  log shows, and that the stream's last use is replaced by the log's time. Records a sender then re-sends under the reset's numbering are
  acknowledged as duplicates and not stored.
- **Grounds.** Verified by running (the auditor, a scratch world with a v0.1.0 relay): stream S2 reset with `quill-relay reset -stream S2 -to 1`
  ("mark 1, was 3"), clean stop (checkpoint version 2, first bytes `5152 434b 02`); the v0.1.0 relay logs "checkpoint ignored ... unknown version"
  and `streams` shows mark 3, resets 0 (was mark 1, resets 1) while a stream with a record after its reset kept mark 4, resets 1; a client re-sending
  different records 2 and 3 got `ack {Accepted:0 Duplicates:2 Gap:0 HWM:3}` and `read` shows only the original records; a re-upgrade reads the old
  checkpoint without warning and keeps mark 3. Verified by reading (DOC skeptic): `server/read.go:337-343` (a reset is durable only through the
  checkpoint), `server/rebuild.go:58-60` and `:102` (an unreadable checkpoint is skipped and the log folded), `internal/streams/streams.go:96-135`,
  `internal/wire/checkpoint.go:25-29,126-137`; decision 34 (`decisions.md:42`: a reset survives a rescan only once a record follows it; a lost reset is
  "detected again as a rewind") and decision 36. Two inexact points in the claim: the reset count is documented as advisory (`protocol.md:614`), and gap
  counters are recounted from the log, not zeroed.
- **Scenario.** An operator resets stream S2 because the sender's source was rewound, then upgrades and rolls back (or rolls back after a failed
  upgrade). A program using `client.Stream` directly re-sends its new records 2 and 3; the relay acknowledges them as duplicates, the new data is not
  stored, and the acknowledgement looks like success. The same loss follows any crash that destroys the checkpoint, on the same version.
- **Skeptics.** REFUTE: CONFIRMED, low (info arguable): shipped streams get a loud stop through `ErrRewound` (`ship/ship.go:196-217`, read, not run);
  decision 34 accepts the design; only a direct sender that never asks `State` is silently affected. DOC: CONFIRMED, low; the document is
  incomplete, the code behaves as designed. No arbiter.
- **Disposition.** Held after a rejected fix. The fixer's patch (a userguide bullet plus a doc test `TestTheUserGuideSaysWhatGoingBackLosesOfAReset`)
  passed checks 1, 3 and 4 and was rejected on checks 2 and 5: its central new advice for a running shipper is false. In the fix skeptic's own run,
  after going back and the edge log writing past the old mark, the running shipper silently dropped records 31 to 60 (`Duplicates:30`), and a
  restart then did not stop and showed `Duplicates:0`. So "a shipper stops, as for any rewind" holds only for a shipper started while its edge head
  is still below the mark. The finding and its diagnosis stand; the rework replaced one false reassurance with a weaker one. The patch is not in the
  tree. The change is documentation (a test that pins the text is optional), so I see nothing on the held list; it is held because the corrected wording
  is a statement about what to do in an incident and the owner should approve it.
- **Changes.** None of the decisions or guarantees (decision 34 is the accepted design and is cited). `docs/userguide.md` only.
- **Recommended answer.** Yes to a corrected note (the fix skeptic's reasons, drafted below; inferred, not run); no to the rejected patch as filed.
  Confidence high that the omission is real, moderate on the exact advice, which rests on one run of the fix skeptic that I did not repeat.
- **Fix written out.** Documents only, in `docs/userguide.md`, the bullet that begins "An older relay does not read the newer checkpoint (version 2)".
  Draft text (written for this ledger from the fix skeptic's reasons; not run, not tested): keep the existing two clauses, then: "A reset that no record
  has yet followed lives only in the checkpoint, so going back undoes it: the stream's mark returns to the one the log shows, its reset count to the
  resets the log shows, and its last use to the time of its last record. Records the sender then sends under the reset's numbering, at or below that
  mark, are acknowledged as duplicates and are not stored. A shipper started after going back finds the stream rewound and stops, because the mark is
  above its head or the record at the mark is not the one the relay stored. A shipper that keeps running across the going back stops only while the
  edge log's head is still below the mark at an acknowledgement; once the head has passed it, the shipper counts the records as duplicates without
  stopping and without an error. Stop or restart every shipper of the topic as soon as the relay goes back, before the edge log writes past the old mark,
  and read `Duplicates` in each shipper's progress line (it counts per process, and also rises legitimately after a crash); records already
  dropped as duplicates are not brought back by a new reset. A direct sender must ask the relay for the stream's state (`client.Stream.State`) before it
  sends, and reset the stream again if its mark is above where it means to send from. A reset that a record has followed is in the log and is kept. A lost
  or unreadable checkpoint does the same on any version." Optional test: pin the corrected advice (the phrases for each loss, the restart advice and
  the absence of "as for any rewind"). Not executed by me: the end-to-end shipper behaviour; a fixer should reproduce the `Duplicates` run before
  the sentence ships.
- **Reproduction.** A scratch world: new relay, stream S2 with 3 records, `reset -stream S2 -to 1`, clean stop, start the v0.1.0 relay on the same
  root, `streams` (mark 3, resets 0), send different records 2 and 3 (`Duplicates:2`).
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in f65dc82 (fix-skeptic: FIXED-VERIFIED). The wave's fix was rejected and the owner took the recommendation; what was applied is a corrected note, documents only (`docs/userguide.md`: one bullet rewritten with four nested bullets, and a pointer in step 3 of "Going back"), with a test that pins the text. The writer ran the scenario and found the entry's drafted text wrong in one place and imprecise in two, so the text follows what was observed, not the draft (verified by the writer, and each departure re-derived by the fix-skeptic): the draft said records already dropped as duplicates "are not brought back by a new reset", which is false (after `quill-relay reset -stream ID -to N` with the shipper stopped, a started shipper logs "shipping again from the relay's mark" and ships them); a restarted shipper does not stop on the going-back; and the working advice is to stop every shipper before the relay goes back, so that each is started after it. No code, wire or format change, no decision amended. Not run (reported by the fix-skeptic): a v0.1.5 client against the changed relay (no code changed); the direct-sender path through `client.Stream.State` and `Reset` (the method existence was read); the real binary's hourly `duplicates` line (a 2 s scratch build stood in); the wording "reset count to the resets the log shows" for a log holding earlier resets.

### A6-16 An oversize body over HTTP/1.1 is often answered 413 and the connection then closed under the client, so the client sees a reset instead of the 413 (fix rejected)

- **Claim.** For a request whose declared body is over `limits.body_bytes` the relay answers 413 without reading the body and closes the connection. A
  client that speaks HTTP/1.1 and is still writing sees a write error (broken pipe, reset) in part of the attempts and no status. `docs/protocol.md`
  says a client decides to retry "from the status alone" and treats a lost connection as retryable, so such a client retries a permanent refusal. Both
  `v0.1.0` and `b171f8f` behave the same, so it is not skew. The Go client is unaffected because it uses HTTP/2.
- **Grounds.** Verified by running (the auditor, a real relay, an HTTP/1.1 raw client, 20 posts per size, "413 seen / connection error"): v0.1.0 15/5,
  12/8, 14/6 at 4194304, 5000000, 20000000 bytes; `b171f8f` 18/2, 14/6, 14/6; a sweep around the limit showed an error at an arbitrary size each run (a
  race, not a boundary); the Go client over HTTP/2 (15 runs at each of four sizes, both versions) gave 413 with 0 retries in 60 of 60. Verified by
  reading: `server/http.go:554-555` (the Content-Length pre-check returns 413, no body read), `:516-540` (no drain), `server/serve.go:42-53` (no
  setting for unread bodies), `client/client.go:225` (`http.DefaultTransport.Clone()`, HTTP/2 on), `docs/protocol.md:58` and decision 15 (both
  versions promised), `docs/protocol.md:546` (the 413 row, "permanent for a single record"). Verified by running (REFUTE skeptic): a standalone
  `net/http` TLS server with the same pre-check, Go 1.27.4, 20 posts: HTTP/1.1 413 seen 16 and error 4 at 4194305 bytes, 18 and 2 at 20000000;
  HTTP/2 20 and 0. So the race comes from `net/http` plus the early refusal, not from the probe. Verified by running (REPRODUCE skeptic, the real relay
  handler behind a TLS 1.3 test server, darwin loopback, 200 posts per size, 3 runs): HTTP/1.1 3 to 12 errors per 200 (2-6%), "write: broken pipe";
  HTTP/2 0. The auditor's 10-30% is not reproduced on loopback; the rate depends on the machine and timing, so "a large share" is the upper figure.
- **Scenario.** An enrolled principal with a non-Go HTTP/1.1 client and a record over `body_bytes`: it sees a connection error, retries with backoff
  and never learns the refusal is permanent, so one oversize record stalls that stream while the relay logs a 413 per attempt (inferred from the
  protocol text and the client's rule; no third-party client was run).
- **Skeptics.** REFUTE: CONFIRMED, low (the behaviour is `net/http`'s for an unread body; only an HTTP/1.1 client without `Expect: 100-continue`
  is exposed; bounded harm). REPRODUCE: CONFIRMED, low. No arbiter.
- **Disposition.** Held, "fix rejected" in the sense that no fix exists to accept: the writer reported NOT FIXED, and every available code change
  (a bounded drain of the unread body) adds a limit and is a default-limit change. The fix skeptic could not run any of the five checks against a
  diff that does not exist, and noted that the documentation option changes no behaviour.
- **Changes.** For the documentation option: `docs/protocol.md:524` (the "from the status alone" sentence, softened) and the 413 row at `:546`.
  For a drain: a new limit and its default (a held item). No decision or guarantee changes either way. No protected decision.
- **Recommended answer.** Document it; do not drain. Confidence moderate. The relay's refusal is correct and cheap, and the harm needs a non-Go
  HTTP/1.1 client; a bounded drain trades memory and time on attacker-sized bodies for a nicer error and needs a new limit. Runner-up: a bounded drain
  (reads up to a fixed number of bytes before closing); it lost for the memory and time trade and the new default. Third: keep as it is (also
  defensible at low).
- **Fix written out.** Documents only. `docs/protocol.md`, at the 413 row and in the retry rules near `:524`: say that over HTTP/1.1 a relay that
  refuses a body by its declared length answers 413 without reading the body and closes the connection, so a client still sending may see a write error
  or a reset and no status; such a client should treat a lost connection while sending a body whose declared length is over the relay's
  limit as a probable 413, and should send `Expect: 100-continue` or use HTTP/2 (the Go client does). Draft written for this ledger, inferred:
  that `Expect: 100-continue` avoids the reset is inferred from how `net/http` treats that header (the server sends no 100 until the handler reads the body) and was not run by anyone in this wave, so a fixer
  must run it once (HTTP/1.1 client, `Expect: 100-continue`, 4194305 bytes, 200 posts) before the sentence ships. No code change.
- **Reproduction.** A relay (or a `net/http` TLS server with the same Content-Length pre-check) and an HTTP/1.1 client with keep-alives off posting
  4194305 bytes, 20 to 200 times: a share of attempts end in `write: broken pipe` with no status; the same over HTTP/2 never does.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 9e2089a (fix-skeptic: FIXED-VERIFIED). The wave's fix was rejected and the owner took the recommendation: documented, not drained. Documents and a pinning test only (`docs/protocol.md`: the "status alone" sentence, the 413 row, a paragraph after the status table, a Changes row); no code, limit or default changed. The entry's line numbers (`protocol.md` :524 and :546) had moved to about :539 and :561, so the intent was applied by meaning. The text says that over HTTP/1.1 the relay answers a declared-oversize append 413 without reading the body and closes the connection, that a client still sending may see a write error or a reset and no status, and that it should treat a lost connection with an over-limit declared length as a probable 413 (halve the batch; a single record is permanent); it names `Expect: 100-continue` and HTTP/2 (the Go client). Still inferred, not run: the retry-stall scenario with a non-Go HTTP/1.1 client (reported by the fix-skeptic). Not changed, by the owner's answer: the relay does not drain the body.

### A6-17 A rotation secret issued by the old relay for a key already in grace is redeemed by the new relay and binds a successor with no expiry

- **Claim.** After an in-place upgrade from v0.1.0 to `b171f8f`, a rotation secret that the old relay issued to a key already retired (in its grace)
  is still redeemable on the new relay while the secret lives (5 minutes) and the retired key is within grace. Redeeming it binds the new key with
  `Expires` 0, so it outlives the retirement of the key that minted it: the A1-11 hole, reachable only through state written by v0.1.0.
- **Grounds.** Verified by running (REPRODUCE, a scratch world, key grace 30 s, binaries of v0.1.0 and `b171f8f`; the auditor's run is the same): on
  the old relay `quill-relay rotate` moves K1 to K2 (K1 in grace); K1 calls `POST /v1/keys/rotate` and gets a secret; the relay is stopped and the
  new one started on the same root; a fresh key K3 redeems the secret (`ok`, rc 0); K1 asking for another rotation on the new relay is refused (403
  `enrol_refused`); after the grace K1 gets 401, K3 works and `enrol list` shows K3 bound with no expiry; `enrol revoke <K1>` on the new relay still
  removes K2 and K3 through `rotated_from`. Verified by reading: `internal/keys/store.go:391` (`Issue` requires the retiring key's binding to have
  `Expires == 0`) against `:444` (`Redeem` requires only `!expired(b.Expires, now)` and `key != *r`; re-read at the current checkout, unchanged);
  `:456-460` and `:462`. Verified by reading `v0.1.0`'s `Issue` and `Redeem`: neither has a retiring-key check.
- **Scenario.** A thief holds a copy of K1. The operator rotates K1 to K2 on a v0.1.0 relay; the thief asks the old relay for a secret with K1 and
  keeps it; the operator upgrades within 5 minutes; the thief redeems with K3. After 24 h the operator sees K1 refused and believes the copy is cut
  off; K3 keeps the principal's access. The thief already holds a working key on the old relay, where the same hole existed without a time limit.
- **Skeptics.** REFUTE: REFUTED as a defect of this tree: decision 68 says only "refused ... after that key has expired", which `Redeem` enforces;
  the new `Issue` cannot produce such a secret; the window is the 5 minutes of a secret across an in-place upgrade within the 24 h grace; the increment
  is a one-time residue of the old relay's own hole. REPRODUCE: CONFIRMED, low, with the run above (and the mitigation that revoking K1 by id
  removes K3). No arbiter. The writer sides with the finding on the ground that A1-11's own answer was "refuse when the binding to retire is no longer
  live"; the dissent is about whether the narrower decision text is the contract.
- **Disposition.** Held. The fix makes `Redeem` refuse while the retired key is still in grace, which goes beyond decision 68's wording and the
  owner's A1-11 answer (the code implements exactly that answer, with "live" meaning "not expired"), so widening it is not the wave's to do. It uses
  the existing 403 `enrol_refused`; no format, status, code, header, API, configuration, CLI or default changes.
- **Changes.** Decision 68: "or after that key has expired" becomes "or while that key is retiring or after it has expired", with an amendment note
  in the form of the two existing ones; `docs/protocol.md:390-392`, `:537` and a Changes row; `docs/userguide.md:446-447`. Decision 91 is not touched.
  Protected decisions not touched.
- **Recommended answer.** Yes: make `Redeem` apply the same predicate as `Issue` (the key to retire must be bound and have `Expires == 0`), amend
  decision 68 and the three document places, add no sweep of existing tokens. Confidence high on the change and that it is safe. Safety (inferred from
  code, partly run): a pending token can name a retiring key only through pre-guard state, because `Issue` (`store.go:391-395`) refuses a retiring key
  and deletes that key's earlier token, and the only writer of `Expires` on a binding is `Redeem`'s own retire step (`:456-460`), which consumes the
  token. Runner-up: a one-off sweep of rotation tokens whose retiring key already has an end, at open; it lost because it is new store behaviour (a file
  rewrite at open) and leaves `Redeem` weaker than `Issue`. Third: accept as is (low; needs v0.1.0 state plus an upgrade inside 5 minutes); it lost
  because the fix is one predicate and the guide promises a retired key cannot mint a successor. The owner should expect one existing test to change
  (below).
- **Fix written out.** (1) `internal/keys/store.go`, `Redeem`, the retires check (`:442-445`): replace the comment and condition so the predicate is
  `b.Expires == 0`: `if r := d.Tokens[at].Retires; r != nil && (key == *r || !slices.ContainsFunc(d.Bindings, func(b Binding) bool { return b.Key == *r &&
  b.Expires == 0 })) { return ErrRefused }`. The refusal returns before anything is written, so the secret is not spent. Leave the retire step below
  it untouched (its `> end` arm becomes unreachable; simplify it in a separate commit). `server/enrol.go` needs no change. (2) Test appended to
  `internal/keys/retired_rotation_test.go`, `TestARotationSecretOfAKeyInItsGraceIsRefused`: bind k1; `Issue(..., &k1)`; `retireIn(t, s, k1, time.Hour)`
  (simulates the v0.1.0 state); advance 30 minutes; `Redeem(k3, secret)` is `ErrRefused`; k3 is not bound; the file is unchanged (1 binding, 1 token).
  Verified: fails on `b171f8f` with "a rotation of a key in its grace: <nil>", passes with change 1. (3) `internal/keys/golden_test.go`, required or the
  suite goes red (the file format is unchanged; only which key the fixture's token names): in `goldenBindings` the token's `"retires"` changes from
  `goldenPin` to `goldenOther` (the bound key with no end); `*tokens[0].Retires != ID(seq(1))` becomes `!= other`; the closing block redeems the token
  with a fresh key and asserts the redeemer is bound as `edge-08` with `RotatedFrom == other` and that `other` is listed expiring an hour on (add
  `"slices"` to the imports). Note: `golden_test.go` was changed on `main` after `b171f8f` (by A6 test commits), so re-read it before applying hunk 3.
  (4) Documents: as listed under Changes, text only; plus the owner's-answer line here. Verified in the scratch copy with changes 1 to 3: gofmt clean,
  `go vet ./internal/keys` clean, `GOWORK=off go test -race ./internal/keys -count=1` ok; with only change 1 reverted exactly one test fails (the new
  one); with change 1 and the new test but before change 3, `go test ./... -count=1` was ok except `TestGoldenBindingsFile`, which change 3 repairs.
  Unexecuted: the full `./...` after change 3 (`GOWORK=off go test ./... -count=1` before merge). Commit: `fix(keys): a rotation secret is refused while the
  key it would retire is in its grace (A6-17)`.
- **Reproduction.** Store level: the new test on `b171f8f`. End to end: a v0.1.0 relay; rotate K1 to K2; K1 asks `POST /v1/keys/rotate`; upgrade to
  `b171f8f` on the same root; a fresh key redeems: it succeeds and is bound with no expiry; after the fix the redeem answers 403 `enrol_refused` and
  the file is unchanged.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 6a24ac0 (fix-skeptic: FIXED-VERIFIED). Applied as recommended: `Redeem` now refuses a rotation secret unless the key it would retire is bound and has `Expires == 0`, the predicate `Issue` uses. The refusal returns before anything is written, so the answer is the existing 403 `enrol_refused`, the secret is not spent and the file is unchanged (the regression test asserts all three). `server/enrol.go` is unchanged; it is the only caller of `Redeem` (verified by grep by the writer). Left for a separate commit, as the entry said: the "> end" arm of the retire step below the check is now unreachable (**update 2026-11-23: removed, uncommitted at the time of writing**; verified by reading that a key is bound once, `store.go` refuses a file that binds a key twice and `Redeem` and `Bind` delete a key's old binding before they append, and that the check above requires the binding to have `Expires == 0`; the keys, command and server packages pass under `-race`, and a mutation of the retire step's expiry fails three tests). Compatibility, run by the fix-skeptic: a v0.1.0 key file, bindings file with a retired key and a pending rotation token, checkpoint and stored log opened by the changed relay; a v0.1.5 binary enrolled and rotated normally against it. That run used a throwaway test in a scratch copy of the v0.1.5 tree to call the client's unexported `control()` and `redeem()`, because no CLI separates asking for a secret from redeeming it.

### A6-18 `quill-relay` reports a bad integer flag value with the usage line only

- **Claim.** Every integer-flag parse failure of `quill-relay` (`read -from` and `-limit`, `commit -next`, `reset -to`, `tail -from`) prints only the
  usage line and exits 2; it never says which flag or value was refused. Since A1-35 narrowed those flags to plain decimal, a script that passed
  `0x10` or `1_0` (accepted by v0.1.0) gets exit 2 and one line that does not mention the value.
- **Grounds.** Verified by running both binaries (the auditor, REFUTE, held-writer): `read ... -from 0x10` gives record 16 with v0.1.0 (reported, not
  rebuilt by the held-writer or REFUTE) and, on `b171f8f`, rc 2 with stderr exactly the usage line; the same single line for `-from abc`, `-from +5`,
  `-from 1e2`, `-limit 1_0`, `commit -next 0x1F4`, `reset -to 1_0`, `tail -from +5`, and for an unknown flag. Verified by reading:
  `cmd/quill-relay/main.go:96-97` and `:162-163` (`fs.SetOutput(io.Discard)`), `:172-174` (usage only, `exitUsage`), `:185-189` (`parse()` returns
  `errUsage` and drops `fs.Parse`'s error); twelve verbs follow `if err := parse(...); err != nil || <checks> { return errUsage }`. By contrast the
  quill CLI says `invalid value "0x2" for flag -limit: not a plain decimal integer`. `TestIntegerFlagsAreDecimal` (`main_test.go:~860`) and
  `TestUsageAndErrors` (`:~819`) assert `HasPrefix(stderr, "usage: quill-relay <verb>")`.
- **Scenario.** An operator upgrading a cron script that runs `quill-relay commit -next 0x1F4 ...`: after the upgrade the job exits 2 with one usage
  line; nothing names `-next` or `0x1F4`.
- **Skeptics.** REFUTE: CONFIRMED, low (consistent with every usage error, tested, loud, no data risk). DOC: REFUTED: the document
  (`docs/userguide.md:280-281`, "refused as a usage error") says exactly what the code does; the cited decision 53 is about leases, decision 80 says
  nothing on flag-error text; the behaviour is uniform and tested; at most an info-level UX preference, and neither side is wrong. No arbiter. The
  dissent is whether this is a defect or a missing feature; the writer built the fix and recommends it as small and additive.
- **Disposition.** Held: every version of the fix changes stderr text of CLI verbs, a held-list item ("a CLI verb, flag, output or exit code"). The exit
  code stays 2 and the set of values accepted is unchanged (A1-35 is not reopened).
- **Changes.** No numbered decision or guarantee (decision 80 names output only as record formatting). `docs/userguide.md:280-281` one clause.
  A1-39 is the precedent (a CLI error-output change the owner approved).
- **Recommended answer.** Yes, option A: on a flag-parse failure print one line naming verb, flag and value, then the unchanged usage line, exit 2.
  Medium-high confidence; the output contract is the owner's judgment. Option B (runner-up): the same two lines in the other order, usage first;
  it lost because the error then reads as a footnote and departs from the `flag` package, `go` and the quill CLI; its one advantage is that line 1 stays
  byte-identical so no existing assertion changes (swap the order in `run` if preferred). Option C: decline; the cost is exit 2 with no mention of the
  flag after an upgrade. Left as usage-only, out of scope: a missing required flag, a stray word, `-h`, `reset -to -1`.
- **Fix written out.** `cmd/quill-relay/main.go` (stdlib, no new import): (1) `run`: split the `errUsage` and `flag.ErrHelp` case: `flag.ErrHelp` stays
  first and prints only the usage line; for `errUsage`, `var fe flagError; if errors.As(err, &fe) { fmt.Fprintf(stderr, "quill-relay %s: %v\n", name,
  fe.err) }` then the usage line. (2) `parse` returns `flagError{err}` for an `fs.Parse` error; `type flagError struct{ err error }` with `Error`,
  `Unwrap` and `Is(target) bool { return target == errUsage }`; `usageOr(err)` returns `err` when non-nil else `errUsage`. (3) `decimalError(err)` maps
  `strconv.ErrRange` to "out of range" and anything else to "not a plain decimal integer", used for the three `return err` lines in `decimal.Set`.
  (4) `appendLines` calls `fs.Parse` directly: `if err := fs.Parse(args); err != nil { return flagError{err} }` then the existing `fs.NArg() > 1 || *topic == ""`
  test. (5) At the 12 `parse(...)` sites (read, tail, stat, streams, consumers, commit, reset, keygen, enrol, rotate, issue, bind) change `return errUsage` to
  `return usageOr(err)`. Tests: `TestIntegerFlagsAreDecimal` takes `struct{flag string; args []string}` cases and requires exactly two stderr lines, line 0
  prefixed `quill-relay <verb>: invalid value "<form>" for flag -<flag>: `, line 1 prefixed `usage: quill-relay <verb>`; new `TestFlagErrorsSayWhatWasRefused`
  (`read -bogus 1`, `read -from`, `append -bogus` named; `read -h`, `read -identity K`, `read ... now` usage only). `docs/userguide.md:280-281`: "is refused before
  the command dials, with exit 2, a line that names the flag and the value, and the usage line". `docs/reference.md` needs no regeneration (no synopsis
  changes). Example result, verified in a scratch build: `quill-relay commit: invalid value "0x1F4" for flag -next: not a plain decimal integer` then the usage
  line, rc 2. Verified: red on the unmodified `main.go` (63 failure lines); `GOWORK=off go test -race -count=1 ./cmd/quill-relay ./internal/... ./client/...` green
  with the fix. Not run: the whole `./...` gate and the live tier. Commit: `fix(cli): a refused flag value or flag is named, then the usage line (A6-18)`.
- **Reproduction.** `quill-relay read -identity K -topic events -from 0x10 -limit 1 -relay URL` on `b171f8f`: rc 2, one usage line, nothing about `-from`.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in beb8cba (fix-skeptic: FIXED-VERIFIED). Applied as option A of the entry: a refused flag, flag value, unknown flag or missing flag value of any `quill-relay` verb prints one line `quill-relay <verb>: <flag package text>` and then the unchanged usage line, exit 2; the accepted set of values is unchanged (A1-35 is not reopened). The usage-only cases stay usage-only (`-h`, a missing required flag, a stray word, `reset -to -1`, `read -limit -1`). There are 14 parse sites, not the 12 the entry counted (verified by the fix-skeptic); all are covered. Not run: a live v0.1.5 client against a running relay and the live tier; a v0.1.5-written key file was loaded by the fixed binary.

### A6-21 The user guide's upgrade-order section says a newer relay refuses a listen address with no port that an older one accepted

- **Claim.** `docs/userguide.md` (the upgrade and rollback section added by A6-7, commit `55c7b6f`) said that a newer relay refuses a listen address with no port that an older relay accepted.
- **Grounds.** The A6 record said (reported) that this holds only for the older relay's `-check`, because the older relay's start also fails at bind. Verified by running (the fix writer, repeated by the fix-skeptic): both daemons, built from tag `v0.1.5` and from `main` in scratch, were run on ten listen forms, under `-check` and at start. A value with no colon (`localhost`): the v0.1.5 `-check` passes, but its start exits 1 at bind ("missing port in address"), so it never accepted it as a running relay. An empty port (`:` or `host:`): v0.1.5 served on a system-chosen port, and `main` refuses it. So the sentence is true at start only for an empty port. The A6 record was accurate for the no-colon values and missed the empty-port form.
- **Changes.** One clause of one sentence in `docs/userguide.md`. No code, no decision, no test (the A6-7 pin matches only the general sentence and passes before and after).
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in a977d2d (fix-skeptic: FIXED-VERIFIED). Documentation only. Not run: compatibility against old key files, bindings, checkpoints, logs or a v0.1.5 client (the commit changes no code; inferred).

---

### A3-1 All strangers share one 8-slot request bucket on `/v1/enrol`, so two addresses and 8 attempts a minute block enrolment

- **Claim.** Every request that reaches `POST /v1/enrol` without a bound key is counted under the principal name `""` in the request-slot table.
  The default per-principal bound is 8, so 8 stalled enrolment requests from any strangers make every other enrolment attempt, a real client's
  included, answer 429 `principal_busy`. This happens inside the documented enrolment budgets (5 per address, 60 in all, per minute).
- **Grounds.** Verified by reading: `server/http.go:367-369` (the enrolment exception calls the route with principal `""`); `:534` (`route()` takes
  `s.slots.acquire(..., c.principal, lim.PerPrincipal, ...)` before `handleEnrol` runs; re-read at the current checkout, unchanged); `:33` and the
  default 8; `server/enrol.go:115` (the attempt is counted after the slot is held) and `:123` (the body is read, 4096-byte cap), so a request that sends
  headers and withholds the body keeps its slot; `server/serve.go:122-123` (the 20 s `AuthTimeout` is the only bound on the hold). Verified by
  running (REPRODUCE, a built relay, default limits, dual-stack so IPv4 and IPv6 count as two addresses): 8 stalled enrol POSTs from 2 sources
  (4 each, under 5 per address and 60 in all); 1.5 s later a legitimate enrolment with a fresh token got `429 {"code":"principal_busy","message":"more
  than 8 requests in flight for this principal"}`; the real CLI printed `quill-relay enrol: relay: 429 principal_busy: ...`, exit 1; with 7 held the
  enrolment succeeded (isolates the 8-slot bound); the relay closed the held connections at 20.00 s; the token was not burnt (the same token
  redeemed after the holds ended); the relay's log held one `principal="" kind=principal_busy` line and no address. Verified by running (REFUTE, one
  address, `startKeyed` with the attempt budgets lifted): the same 429 with 8 stalled, nil after they closed. Rival check (held-writer): with the bound
  lifted for `""` only, the same hold leaves the legitimate enrolment 200.
- **Scenario.** A stranger with a few source addresses (one IPv6 /48 has 65,536 /64 sources, each counted separately) while an operator has just issued
  a token for a new edge host: from 5 addresses, 5 stalled POSTs each per minute, renewed every 20 s, each holds one of the 8 slots. The edge host's
  `enrol` gets 429 every time and the error names no cause. A sustained lockout needs about 24 attempts a minute (8 slots renewed every 20 s), which is
  5 addresses (arithmetic, inferred); the title's two addresses is the one-minute burst.
- **Skeptics.** REFUTE: CONFIRMED (could not refute; low defensible, medium generous). REPRODUCE: CONFIRMED, severity not stated. No arbiter. Severity
  filed medium, recorded low (only onboarding of new hosts is affected, the hold is bounded at 20 s, enrolled principals have their own buckets, nothing is
  lost, decision 71 already accepts that strangers can exhaust the 60-a-minute budget).
- **Disposition.** Held. Every fix changes how a default limit applies: `limits.per_principal` stops applying to the empty-name stranger principal at
  `POST /v1/enrol`, and the strangers' ceiling in the 256-slot table moves from 8 to the enrolment budget. It also corrects documented text.
- **Changes.** Decisions 70 and 71 (one sentence each, amended in place); G9 wording unchanged (inferred); `docs/reference.md` line for
  `limits.per_principal`. Note: since this wave, `docs/protocol.md` already says (commit `3b0fe60`, A3-2) that callers with no principal share one
  principal's places and that enrol can answer 429 `principal_busy` (the "Places in flight" bullet of the enrolment section, the 429 row, and item 4 of
  "The order of checks"); verified by reading that commit's diff. If this entry is approved those three places are rewritten, not appended to. Protected
  decisions not touched (decision 27 is unchanged).
- **Recommended answer.** Yes: stop applying `limits.per_principal` to the stranger principal on the enrol route, so strangers are bounded by what
  already counts them (the attempt budget: 5 per address and 60 in all per minute) and by the global 256. Confidence moderate-high that it fixes the
  stated defect (red then green); moderate that it is the right trade. Honest size of the gain: the floor for a lockout rises from about 5 addresses to
  12 (60 attempts a minute at 5 per address, the budget exhaustion decision 71 accepts, answering 503 `busy` with `Retry-After`); enrolment is not made
  un-lockable. Cost: strangers may hold up to the budget in slots (inferred at defaults, linear in the budget: at most 60 held in a minute, 120 across a
  boundary, about 20 sustained, against 8 now, of 256), so authenticated principals meet a global 503 only above about 136 requests in flight.
  Verified small: with a budget of 5, 5 held in one minute and 10 across a boundary (fake clock). Runner-up: key the stranger bucket by source address
  (`server/enrol.go:33`) and keep 8; it lost because at defaults one address makes at most 5 attempts a minute, below 8, so it changes nothing and adds
  a keyed map. Also considered: a body deadline on enrol (a new default limit; narrows the stall, leaves the shared bucket); accept and document.
- **Fix written out.** (1) `server/http.go`, `route`, inside the closure: before the acquire, `perPrincipal := lim.PerPrincipal; if c.principal == "" {
  perPrincipal = lim.Concurrent }` with a comment (a caller whose key is bound to nobody is every stranger, and a bound shared among them lets a few lock
  the rest out; the enrolment budget counts each request), and pass `perPrincipal` to `s.slots.acquire`. Safe because only `/v1/enrol` runs with an
  empty principal (`http.go:367-369`) and `authenticate()` refuses an empty principal through `envelope.ValidPrincipal` (run: false for the empty
  string). No change to `Limits`, config keys, statuses, codes or messages. (2) New `server/enrol_strangers_test.go`: helper `stall(t, k)` opens a TLS 1.3
  connection with a throwaway certificate (`keystest.NewCert`, `k.relay.ClientTLS`), writes `POST /v1/enrol HTTP/1.1` headers with `Content-Length: 64`
  and no body; `TestStrangersHoldingEnrolmentsDoNotBlockAnEnrolment` (attempt budgets raised to 100 so only the slot bucket is under test; stall
  `limits().PerPrincipal` times, wait until the stranger slots equal that, then `client.Enrol` with a valid token returns the principal and nil; fails on
  `b171f8f` with 429 `principal_busy`) and `TestStrangerSlotsAreBoundedByTheEnrolmentBudget` (budget 5: stall 15, wait for 5 slots, sleep 300 ms, still 5;
  passes on `b171f8f` too, it pins the new bound). (3) Documents: `docs/protocol.md` item 4 of "The order of checks", the enrolment "Places in flight"
  bullet and the 429 row, as above: a caller with no principal has no per-principal bound, is bounded by the attempt budget and the global limit, and a
  request that withholds its body is closed at `limits.auth_timeout`; a dated Changes row (text only, "owner's approval of A3-1"); decisions 70 and 71 one
  sentence each; `docs/reference.md` `limits.per_principal`: "not applied to callers with no bound key at the enrolment route; the enrolment limits
  bound them". (4) Commit: `fix(server): strangers at /v1/enrol no longer share one per-principal request bucket (A3-1)`. Verified in a scratch copy: the
  new test fails on `b171f8f` and passes with the change; `go test -race ./server ./client ./cmd/... -count=1` green. Unexecuted: the sustained 5-address
  denial over minutes, the 120-slot boundary at default budgets (cheapest check: test b with the budget raised and a clock advance of 60 s between two
  batches), and the full `./...` gate.
- **Reproduction.** `GOWORK=off go test ./server -run 'TestStrangers|TestStrangerSlots' -count=1 -v`: on `b171f8f` an enrolment with 8 stranger
  requests held gets 429 `principal_busy`.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 840717e (fix-skeptic: FIXED-VERIFIED). Applied, with one deviation from the entry's written-out fix, stated by the writer (verified by its test): the entry set the stranger bound to `limits.concurrent`, but that answers 429 `principal_busy` when strangers alone fill every place (`TestStrangersFillingTheRelayAreAnsweredBusy`), so the per-principal bound is lifted for a caller with no principal, which is the entry's intent and its text. Strangers are then bounded by the enrolment attempt budget (5 per address, 60 in all a minute) and the relay's own limit of requests in flight, as 503 busy once it is full. Decisions 70 and 71 (one sentence each, amendment notes), `docs/reference.md` and `docs/protocol.md` (three places and a Changes row) are changed as the entry named. Not run (reported by the fix-skeptic): the sustained 5-address denial over minutes, the 120-place minute-boundary figure at default budgets, a re-time of the default 20 s auth timeout, a checkpoint compatibility run.

### A3-4 DELETE on a consumer clears its protection without the `protect` grant, and retention then deletes the records it held

- **Claim.** A principal holding only a `consume` grant that matches a consumer's name (no `protect`) can remove that consumer with DELETE, including a
  consumer protected by another principal or declared in `protected_consumers`. Protection ends with the consumer and retention then deletes the records
  it held back. The `protect` grant, which `docs/protocol.md` says may "set and clear a consumer's protection", is not consulted on this path.
- **Grounds.** Verified by reading: `server/lease.go:333` `unleased()` asks `c.allow(OpConsume, name, req.Protect)` with the zero `RegisterRequest` for DELETE
  (`lease.go:310-318`), so `Protect` is always false (re-read at the current checkout, unchanged); `server/access.go:122` demands `e.Protect` only when
  `a.Protect`; `handleDelete` calls `log.DeleteConsumer(name)`, which in quill v0.2.1 (`consumer.go:370`) takes no protection argument. Verified by
  running (auditor and REPRODUCE, a built relay over TLS 1.3 with pinned-key enrolment): a principal with `protect` registered `shared` protected; a
  principal with consume only deleted it (200) and re-registered it unprotected (`{offset, protected:false}`); with `protected_consumers: [c-keep]`,
  `retention 3s`, `segment_bytes 400`, `segment_max_age 1s` and 39 records, a consume-only DELETE of `c-keep` returned 200 and `stat` then went first=13,
  21, 29, 33, 37, 40 with records=0 (REPRODUCE) or first=18 ... 40 (auditor): all 39 records deleted. Registering with `protect:true` or taking a
  lease with `protect:on` without the grant is 403, so DELETE (and delete then register) is the one path around it. Difference found by REPRODUCE: the
  relay log had no "deleted segment past a consumer's offset" line, only INFO "deleted segment" lines (once the consumer is gone nothing is overtaken),
  so the loss is quieter than the claim says. Verified by running (the held-writer): a regression test fails on the unmodified tree with `DELETE
  /v1/topics/events/consumers/a-shared as alice: got 200 {}, want 403 forbidden`.
- **Scenario.** A principal with `{read:[events], consume:{events:['c-*']}}` and no `protect`. The operator declared `protected_consumers ['c-keep']`
  so a slow batch consumer's unread data survives retention. Carol DELETEs `c-keep`: 200, the consumer file is removed, and within the next retention
  pass the unread segments are deleted. The config declaration returns at the next relay start (inferred, quill `log.go:210`), after the loss.
- **Skeptics.** REFUTE: REFUTED. The grant text and the owner's wording give delete to consume (`docs/protocol.md:495`, `server/access.go:23`);
  `protect` is required only to register a protected consumer; and DELETE gives no power over retention that `consume` does not already give: a
  consume-only principal can take a lease on the protected consumer (no protect field), then commit `next = head + 1` (`protocol.md:269`), which
  parks the offset past every record (inferred from `handleCommit`, `lease.go:239-262`, `allow(OpConsume, name, false)`; not executed). The operator granted
  the matching name. Severity at most medium. REPRODUCE: CONFIRMED, medium (needs an enrolled principal whose pattern matches a protected name; the
  docs describe consume as "take, commit, register and delete"). No arbiter. Severity filed high, recorded medium. The REFUTE skeptic's equivalence is
  the open question: if it holds, the fix guards the protection flag and not the loss (see Recommended answer, residual (a)).
- **Disposition.** Held. The fix changes a route's status (200 becomes 403 `forbidden`, an existing code) and widens the documented meaning of
  `protect` (`protocol.md:495-496`, `access.go:23`); it also changes what the exported `Authorizer` seam is asked on this DELETE
  (`Access{Op: OpConsume, Protect: true}` where it got `false`; struct and interface unchanged), decision 46.
- **Changes.** Decision 55 (append: a DELETE of a protected or unreadable consumer is asked as a request that changes protection). Read, not changed:
  53 (the new 403 comes after the 409 `lease_held`), 72, 77, 46. Decision 12 (protected) is not argued against (leases are unaffected). No
  guarantee changes; the fix makes the code match what the documents already say about `protect`.
- **Recommended answer.** Approve; severity medium. Refuse DELETE of a protected consumer (or one whose file cannot be read, which quill treats as
  holding back everything) unless the caller also holds `protect`: `handleDelete` lists the topic's consumers and, if the named one is protected or
  damaged, asks the Authorizer again with `Protect=true`. Consume-only principals still retire unprotected consumers exactly as today. One rule:
  the protected flag is set or cleared only with the grant (lease `protect:off` and register `protect:true` are already 403 without it). Runner-up:
  documentation only (say that delete ends protection and needs only `consume`); it lost because it writes the hole into the contract. Also rejected:
  `protect` for every DELETE (changes behaviour for all consume-only callers); refusing DELETE of config-declared protected consumers outright (needs
  config knowledge in the handler, and quill re-applies the declaration at the next open). Residuals (inferred): (a) a `consume` grant still lets its
  holder commit a protected consumer forward, which `consume` is documented to mean, so the fix guards the flag, not the offset; (b) a declaration is
  applied by quill when the log is opened, not continuously; (c) `max_bytes` and `min_free_bytes` delete protected data regardless (documented in
  `reference.md`). If the REFUTE skeptic's lease-and-commit path is confirmed, the owner may want to treat (a) as its own item.
- **Fix written out.** Files `server/lease.go`, new `server/delete_protected_test.go`, then docs and comments. A prototype diff is at
  `docs/_scratch/w2-hold-a3-4/fix.diff` (scratch, gitignored). In words: (1) replace `handleDelete`'s callback so that, inside `unleased` (which holds
  `t.lmu`, so no register or lease changes protection between the listing and the removal; inferred from the locking at `lease.go:322-349`), it calls
  `log.Consumers()`, and for the entry with `info.Name == name && (info.Protected || info.Err != nil)` returns `c.allow(OpConsume, name, true)`'s error
  if non-nil, then calls `log.DeleteConsumer(name)` with the existing 404 `unknown_consumer` on `fs.ErrNotExist`; a name absent from the listing falls
  through to the existing 404. Doc comment: deleting a protected consumer changes its protection and needs what that needs (decision 55); an unreadable
  file is treated as protected. Order of refusals without `protect`: route 403 gate, 409 `lease_held`, then the new 403; nothing new is disclosed
  because `GET consumers` already shows `protected` and `leased` to a caller who may use the consumer (inferred, `lease.go:371-388`). (2) Test
  `TestDeletingAProtectedConsumerNeedsTheProtectGrant` (config with `ProtectedConsumers: ["a-declared"]`; `admin` with `protect`, `alice` consume `a*` only;
  admin registers `a-shared` protected; alice registers `a-plain`; a damaged `a-damaged` file written into the topic's consumers directory; alice's DELETE
  of the three protected or damaged names is 403 `forbidden` with the files still there and protection unchanged; DELETE of an unknown name is 404; DELETE
  of `a-plain` is 200; admin deletes the three with 200). The prototype test is in the same scratch directory. (3) Documents: `docs/protocol.md:250-258`
  (delete of a protected consumer needs `protect`; 403 `forbidden` without it), `:495-496` (the `consume` and `protect` rows), `docs/userguide.md:43`
  table row and `:314-322`, decision 55 amendment note, comments at `server/access.go:23` and `:30` and `server/auth.go:27` and `:37`.
  Commit: `fix(server): deleting a protected consumer needs the protect grant (A3-4)`. Verified in a scratch copy of `b171f8f`: gofmt, `go vet ./...`
  clean; `go test -race ./server -count=1` ok (75 s); the new test red without the `lease.go` hunk and green with it. Unexecuted: the end-to-end retention
  loss after the fix (live check: a consume-only key DELETEs a declared `protected_consumers` name, expect 403 and `stat` `first` unchanged after a retention
  pass) and the lease-plus-commit path.
- **Reproduction.** As the grounds: a consume-only key sends `DELETE /v1/topics/events/consumers/c-keep` with `protected_consumers: [c-keep]`, a 3 s
  retention and small segments: 200, then `stat` `first` climbs to the head.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in e53e728 (fix-skeptic: FIXED-VERIFIED). Applied as recommended: DELETE of a consumer that is protected (registered protected, or declared in `protected_consumers`) or damaged (file unreadable) now needs the `protect` grant and is 403 `forbidden` without it, with the consumer left in place; an unprotected consumer is still consume-only, an unknown name is 404, and the order is route 403, then 409 `lease_held`, then the new 403. No new limit, key or exported symbol; decision 55 has an amendment note. Not run (reported by the fix-skeptic): the entry's own end-to-end retention check on a built relay with 3 s retention (the mechanism is asserted in the test: a refused DELETE leaves the consumer file and its protection unchanged), the lease-and-commit path, and a Linux host.

### A3-5 One principal with a consume prefix can exhaust the topic-wide consumer-name bound, permanently, for every other principal

- **Claim.** `limits.consumers_per_topic` is one bound for the whole topic, not per principal, and a name is never freed by deleting its consumer (quill
  keeps the lock file). A principal whose consume grant is a prefix can register consumers until the topic is at the bound; from then on every other
  principal's first use of a new name on that topic gets 503 `consumers_full`, until the operator deletes lock files on the relay host.
- **Grounds.** Verified by reading: `server/lease.go:108-129` `roomForLocked` counts distinct names from the consumers directory against
  `ConsumersPerTopic`; `register` (`:288-300`) and lease take (`:214`) call it; `handleDelete` (`:310-318`) removes only the offset file; no
  per-principal bound on this resource (`LeasesPerPrincipal`, `:205-216`, counts live leases; register takes no lease). Verified by reading (REFUTE):
  quill v0.2.1 `consumer.go:387`, `DeleteConsumer` takes the lock and removes the offset file. Verified by running (the auditor, default limit 1024, a
  built relay): a principal with consume `m-*` registered 982 consumers in 57 s until the 983rd got 503 `consumers_full` ("the topic is at its limit of
  1024 consumer names"); principals with other grants got 503 on a lease for a new name; an existing consumer still took its lease (200); after 100
  DELETEs a new name still got 503; 1024 names (2048 files) on disk; a second topic unaffected. Verified by running (REPRODUCE, in-process real handler):
  1023 registrations then 503 with `Retry-After: 60`; victim, admin (`*`) and a third principal 503; after 100 DELETEs still 503; 1948 files, 1024 names. The
  second-topic claim was not confirmed by REPRODUCE (its probe was wrong); inferred from `roomForLocked` reading only the topic's directory.
- **Scenario.** A team's CI principal with consume `{events:['ci-*']}`, its key stolen or a script that mints a consumer name per run (names like
  `ci-<timestamp>`): nobody can create a new consumer on that topic (503, retried forever by the client) and only an operator with shell access who
  removes lock files restores it.
- **Skeptics.** REFUTE: CONFIRMED, low (documented per-topic design, `scope.md:64`, decision 83, `protocol.md:259` and `:553`; needs a prefix or `*`
  grant an operator gives to trusted principals; existing consumers keep working; recovery is documented). REPRODUCE: CONFIRMED, low (medium ceiling with
  wide grants to untrusted scripts). Filed medium, recorded low.
- **Disposition.** Held. Both fixes touch the held list: a per-principal bound adds a default limit (256) and a configuration key
  (`limits.consumers_per_principal`) with the exported field `server.Limits.ConsumersPerPrincipal`, and a request accepted today (a new name from a
  prefix-grant principal with 256 names in scope) becomes 503 `consumers_full` with new message text (the row's meaning widens). Freeing a name on
  DELETE is not recommended: it changes the stored layout and the documented delete semantics, and it is quill's ("the lock file is never deleted"), so
  if the owner wants it it is a finding addressed to quill.
- **Changes.** Decision 83 (amended by one sentence, not reversed); G9 (`scope.md:64`: "consumer names per topic" gains "and per principal's consume
  scope"); `docs/protocol.md:259-261` and the `:553` row; `docs/architecture.md:150`; `docs/reference.md` (regenerated); decisions 55 and 20 touched in
  effect only. Protected decisions not touched.
- **Recommended answer.** Yes, a per-principal bound, with the default and the reuse of 503 as the owner's two numbers to confirm. Confidence moderate:
  the mechanism is verified, the default 256 is my judgment (inferred, not measured against a deployment). New key `limits.consumers_per_principal`
  (default 256, so four prefix principals are needed to fill 1024), counting the names on the topic inside the asking principal's own consume grant,
  deleted names included; refuse a new name with the existing 503 `consumers_full` (`Retry-After 60`) at the bound; a grant that covers every name
  (`*`) is exempt (bounded by the topic only; without the exemption a `*` principal would count everyone's names and be locked out at 256, worse than
  today; found by working the design through and confirmed by the prototype). Scope-counting, not creator-counting, because the relay records no creator
  and storing one would be a new stored format. Limits of the fix: it stops one principal filling the topic but gives the others no reserve (four
  compromised prefix principals still fill 1024); principals with nested or identical grants share a count; a deleted name still counts and the operator
  still frees it by removing lock files. Runner-up: document only (add the limit to G9, the protocol and the guide, with an operator recovery note);
  it lost because one stolen prefix-grant key can still deny every other principal until an operator deletes lock files. Rejected: the relay deleting
  the `.lock` file itself (contradicts quill's contract; a local process may hold a flock on that inode); 429 `principal_busy` for this refusal (a
  different status for a condition that does not clear on its own).
- **Fix written out.** `server/http.go`: field `ConsumersPerPrincipal int` in `Limits` (256), `DefaultConsumersPerPrincipal = 256`, negative check and
  `cmp.Or` default in `withDefaults`; gofmt realigns the struct. `server/lease.go`: `roomForLocked(principal, name string) error` keeps the ReadDir, the
  `names` set and the early return for a present name, keeps the topic-bound refusal, then: `may := func(n string) bool { return
  t.s.cfg.Authorizer.Authorize(Access{Principal: principal, Topic: t.name, Op: OpConsume, Consumer: n}) }`; `if may("") { return nil }` (only `*`
  matches the empty name); count names with `may(n)`; at `>= lim.ConsumersPerPrincipal` refuse 503 `consumers_full`, `retryConsumersFull`, message "this
  principal is at its limit of %d consumer names on the topic". Callers pass `c.principal` at the lease take (about `:214`) and `handleRegister` (about
  `:310`). `internal/config/config.go`: field `ConsumersPerPrincipal int` with json key `consumers_per_principal` and a doc tag, and in `ServerLimits`.
  `internal/config/config_test.go`: add `"consumers_per_principal": 27` to the `full` example and `limits.consumers_per_principal:
  n(server.DefaultConsumersPerPrincipal)` to the defaults table (three config tests go red otherwise). `docs/reference.md`: regenerate with
  `GOWORK=off go run ./cmd/quill-relay reference > docs/reference.md` (one added row; `TestTheReferenceIsCurrent` enforces it). Regression test
  `server/consumers_principal_test.go`, `TestConsumerNamesPerPrincipalBound` (limits 12 and 3; `m-*`, `v-*`, `*` principals from a real `Rules` file):
  the attacker principal registers `m-1`, `m-2`, leases `m-3`, then `m-4` (register) and `m-5` (lease) are 503; delete `m-1`, `m-4` still 503,
  re-registering `m-1` 200; the victim registers `v-1` and leases `v-2`; the `*` principal registers seven names (3+2+7 = 12) and the thirteenth is 503.
  The existing `TestConsumersPerTopicBound` stays (it uses allow-all, which takes the exempt path). Documents as listed under Changes; the owner's
  answer under this entry. Commit: `fix(server): a principal's consume grant has its own bound on consumer names (A3-5)`. Verified in a scratch copy
  (since removed): `GOWORK=off go test -race ./server ./internal/config ./cmd/... -count=1` green in all five packages; the new test failed with the
  bound equal to the topic bound (`m-4` got 200, want 503) and passed with the bound at 3. Not executed: a live run at the default 1024/256
  (repeat the loop and expect 257 registrations then 503 while the victim and the `*` principal still succeed) and a Linux run. Residual cost
  (inferred, not benchmarked): `Authorize` is called under `t.lmu` up to about 1024 times per new-name request; cheap for `Rules`, but a blocking custom
  Authorizer would stall that topic's lease and register path.
- **Reproduction.** In a relay at the default limit, a principal with consume `m-*` loops `POST /v1/topics/events/consumers/m-N`: the 1024th name
  returns 503 `consumers_full`; other principals' new names are 503 and DELETE of the attacker's consumers frees nothing.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 12a063f (fix-skeptic: FIXED-VERIFIED). Applied as the entry took it: new key `limits.consumers_per_principal` (default 256, `server.Limits.ConsumersPerPrincipal`, a negative value refused with the other limits). The topic-wide bound is checked first, then each new name against the number of names the principal's grants may use; the refusal is 503 `consumers_full`, Retry-After 60, "this principal is at its limit of N consumer names on the topic". A grant that matches the empty name (only `*`) is exempt. Register and lease both pass the principal. Not run (reported by the fix-skeptic): a Linux host, a built relay at the default 1024 and 256 over real mTLS, and a benchmark of `Authorize` under the lock at 1024 names. The three skew divergences against v0.1.5 also appear on `main` without this commit (verified by the fix-skeptic by running it).

### A3-6 One principal's tiny-record appends hold a topic's lock for about 0.2 to 0.4 s each, so every other principal on that topic waits seconds

- **Claim.** An enrolled principal with only an `append` grant, within its limits (8 requests in flight, 1 Mi records, 4 MiB body), can raise the ack
  latency of every other principal on the same topic from tens of milliseconds to seconds. A 2 MiB body of 1,048,576 empty records is about 19 times
  larger stored (about 40 MB on disk) and occupies the topic lock for 0.2 to 0.4 s. The topic lock is held for the whole request with no fairness.
- **Grounds.** Verified by reading: `server/topic.go:96-150` (`t.mu` held across the validation loop, `store()` and the table update; all batches
  under one hold, decision 40), `server/http.go:566` (up to `DefaultRecords` = 1<<20, `:72`, re-read at the current checkout, unchanged), body limit
  4 MiB, empty record 2 bytes on the wire (`internal/wire/append.go`). Verified by running (the auditor, a non-race relay on darwin arm64, a victim
  appending 1 record every 20 ms): baseline p50 49 ms; 1 attacker p50 339 ms; 4 attackers p50 1.37 s, max 2.24 s; 8 attackers p50 2.7 s to 6.4 s over
  runs; the same victim on another topic while 4 attackers hit the first: p50 33 ms; instrumented hold 190-243 ms alone, 390-440 ms contended; disk
  81,892 KiB for two 1 Mi-record requests (about 39 bytes a record, about 19.5 times the body). Verified by running (REFUTE, `s.append` called directly,
  no TLS): one request alone 490 ms; 4 looping attackers, victim acks 2.40 to 2.77 s. Verified by running (REPRODUCE, own harness): baseline p50 20 ms;
  1 attacker p50 352 ms; 4 attackers 0.96 to 1.7 s; 8 attackers 1.06 s (with some 429 `principal_busy`); another topic p50 15 ms; about 42 bytes a
  record on disk (21 times the wire); 8 attackers with 4 MiB of 1000-byte records p50 243 ms, so the tiny-record case is 4 to 7 times worse than the same
  body size (the auditor's own rebuttal measured 1.26 s for that case). Verified by running (the held-writer, `s.append` direct, shared machine): one 1 Mi
  request with sync 311 ms; lock hold about 0.14 us a record (8.7-9.4 ms at 65,536 records, 1.5-2.3 ms at 16,384, 0.6-0.9 ms at 4,096); victim p50 with 8
  loops 2.25 s at 1 Mi records, 0.97 s at 262,144, 0.46-0.52 s at 65,536, 0.18-0.74 s at 16,384, 0.12-0.33 s at 4,096. The 16k versus 64k difference is
  inside the noise (another go test was running). Inferred, not instrumented: the contended hold of 60-170 ms at 65,536 records suggests the holder also
  waits on quill's lock behind the previous request's fsync.
- **Scenario.** One enrolled producer (or a bug in one) granted `append` on `t1` opens 8 connections and loops POST `/v1/topics/t1/append` with 1,048,576
  empty records. Other principals on `t1` see acks of 1.4 to 3 s instead of 50 ms; producer timeouts and retries pile up; about 170 MB/s of log is written
  for a few Mbit/s of upload (the auditor's figure). Other topics are unaffected.
- **Skeptics.** REFUTE: CONFIRMED, low (the delay follows from decisions 3 and 7, it needs an enrolled append principal, decision 19 sizes the relay for
  cooperating principals, nothing is lost or refused). REPRODUCE: CONFIRMED; medium defensible but "at the top of what I can justify; low-to-medium if the
  owner treats hostile appenders as out of model". Filed medium, recorded low.
- **Disposition.** Held. Every fix that cuts the hold touches the held list: a lower `limits.records` default is a default-limit change and makes a
  documented 413 appear where there is none; releasing `t.mu` between batches contradicts decision 40; a per-principal fairness gate adds a limit and a
  refusal. Setting `limits.records` as an operator touches nothing and needs no code.
- **Changes.** The default in `docs/design/scope.md:145`; decision 40's rationale (one sentence, the rule is unchanged); G9 text unchanged. Context, not
  contradicted: decisions 3, 7, 19, 35, 75. Protected decisions (3 and 19 are context only) are not argued against.
- **Recommended answer.** Lower the default `limits.records` from 1,048,576 to 65,536 (`1<<16`), as a new default only; keep decision 40; document
  `limits.records` as the lever for hosts whose appenders are not trusted. Confidence moderate (the number is a judgment, the figures are from one noisy
  shared machine). 65,536 is the most a default-configured client can send (verified by reading `client/producer.go:21`, `:27-35`: 16 bytes a record
  against the 1 MiB `MaxBatchBytes`, and `slowLimit` `:78`), so no default `Producer` or `append` request is refused; the shipper reads at most about
  21,845 records a request (reported, quill's `MaxReadBytes` doc comment). It cuts the hold of a worst-case request about 16 times (inferred from the
  linear 0.14 us a record) and the 8-attacker victim p50 about 4.5 times (verified, noisy). It does not make the attack harmless: at 8 loops the
  victim still sees about 10 times its baseline, and a principal at its other limits can still stack 8 requests. Runner-up: 16,384 (or 4,096 for
  hostile appenders); it lost because it refuses default-configured clients with payloads of 48 bytes or less on the first request, for a gain over
  65,536 my runs could not separate. Rejected: releasing `t.mu` between batches (contradicts decision 40; batches are 16 MiB so it does not help below
  about 190k records; the hwm must be re-read per batch) and per-principal admission (a new limit, a refusal and a config field, and still one 0.2-0.4 s
  hold per attacker request).
- **Fix written out.** Code, 3 lines: `server/http.go:72` `DefaultRecords = 1 << 16`; `server/http.go:31` the comment `(1 Mi)` becomes `(64 Ki)`;
  `internal/config/config.go:69` the doc tag `(1048576)` becomes `(65536)`. Nothing else: `withDefaults`, the check at `http.go:566` and the 413 are
  unchanged; `internal/config/config_test.go:351` uses `server.DefaultRecords` and follows. New `server/records_limit_test.go`,
  `TestTheDefaultRecordLimitBoundsWhatOneRequestHoldsOfATopic`: `var l Limits; l.withDefaults()` must give `l.Records == 1<<16`; with default limits a
  body built by `wire.AppendRequestHeader(nil, sid(1), first, n)` plus `make([]byte, 2*n)` is 200 at `n = 1<<16` and 413 `too_large` at `n = 1<<16 + 1`
  (deliberately not a timing test). It failed on `b171f8f` ("the default records per request is 1048576, want 65536"; "one over the limit: got 200 ...
  want 413") and passed after. Documents: `docs/reference.md:326` `(65536)` plus a sentence that a request holds its topic's lock while validated and
  stored in time proportional to its records (about 0.14 us a record, darwin arm64), so lower `limits.records` where appenders are not trusted;
  `docs/design/scope.md:145` `| Records per request | 64 Ki (65,536) |` plus a sentence under the limits table; `docs/userguide.md` Sizing: one bullet with the
  measured figures and the advice to use 4,096 to 16,384 where appenders are not trusted; decision 40's rationale one sentence. Commit: `fix(server): the
  default limits.records is 65,536, so one request holds a topic's lock for milliseconds, not a quarter second (A3-6)`. Verified in a scratch copy: the test
  red then green; `GOWORK=off go vet ./...` clean; `GOWORK=off go test ./... -count=1` green, non-race. Unexecuted: `-race` (the change is a constant), the
  HTTPS harness and Linux figures (the fsync cost differs from darwin). Cheapest check before accepting: repeat the 8-loop test at 65,536 and 16,384 on an
  idle Linux host, 3 runs each.
- **Reproduction.** A scratch test in `server` calling `s.append` with 1,048,576 empty records (`wire.AppendRequestHeader` plus `2*n` zero bytes) from 8
  goroutines on distinct principals and streams with advancing `first`, while another principal appends one record every 20 ms; non-race, with a
  `time.Since` around `t.mu.Lock` to `t.mu.Unlock` in `topic.append`. Repeat at 65,536.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in bfbb470 (fix-skeptic: FIXED-VERIFIED). Applied: the default `limits.records` is 65,536 (`1<<16`), a new default only; the check, the 413, decision 40's one hold and any value an operator set are unchanged; the documented default is tied to the constant by the existing A1-9 test. The entry's line numbers had moved (`DefaultRecords` is at `server/http.go:76`, the `scope.md` row at :148, decision 40 is a table row), so the writer found them by meaning. Not run (reported by the fix-skeptic): the 8-loop victim-latency repeat at 65,536 (the entry's own figures are noisy), any Linux or fsync-cost figure, and a v0.1.5 client sending exactly 65,536 empty records over the wire (covered only by the `batchLen` derivation). The skew run on the commit showed no divergence in the experiments it ran.

### A3-7 Each live consumer lease holds a file descriptor that the connection limit does not budget

- **Claim.** A lease keeps one quill consumer open (about one descriptor each), up to 64 per principal per topic with no relay-wide cap, while
  `limits.conns` is set to half the descriptor limit on the assumption that the rest is enough. When the process's hard `NOFILE` limit is low, a few
  principals taking leases exhaust the descriptors: lease takes return 500 `storage`, checkpoints are not written, the tail marker is not published, and
  retention keeps every segment.
- **Grounds.** Verified by reading: `server/lease.go:217` (`log.Consumer` opened), `:223-228` (kept in the lease until `endLocked`, `:35`),
  `:205-211` (count per principal and topic only), `:214` `roomForLocked` (counts names, not live leases); `server/http.go:115` `Conns = min(1024,
  fileLimit()/2)` (re-read at the current checkout, unchanged); `server/serve.go:158-164`; quill v0.2.1 `consumer.go:54` and `:92-100` (one open lock
  file per live consumer). Verified in the local Go source (held-writer, Go 1.27.4, `syscall/rlimit.go:30-45`): Go raises the soft limit to hard minus 1 at
  start, so `fileLimit()` is in effect the hard limit. Verified by running (auditor): with `ulimit -Sn 160 -Hn 160` three principals took 64 leases on
  two topics (about 1 descriptor per lease, `lsof` 16 to 146 for the first 128); 24 and 50 of the takes returned 500 with "fcntl .../consumers: too many
  open files"; the log held "checkpoint not written ... too many open files", "cannot publish quill.tail; readers keep the old marker" and "consumer
  file could not be read; the age sweep keeps every segment". Verified by running (REPRODUCE, darwin): hard 160, 48 takes on one topic 500, "marker
  publish" failed once and recovered ("background operation recovered") when descriptors freed, descriptors back to 16 after the leases ended; hard
  1024 with 16 topics and one principal with consume `*` (per-principal limit raised to 64 for the test): 79 takes 500 with `lsof` rows saturated from
  t+9 s, so it is not confined to absurdly low limits. Not reproduced by REPRODUCE: "checkpoint not written" and "age sweep keeps every segment"; a bystander's
  append and `topics` succeeded during saturation, so no total outage was seen. Not run: Linux; an OOM-style total failure.
- **Scenario.** An enrolled principal with consume `*` on many topics, on a relay run with a low hard `NOFILE`, takes 64 leases on each topic with
  distinct names; new connections and segment or checkpoint opens then fail for every principal until the leases expire (30 s, renewable by a read),
  and retention stalls.
- **Skeptics.** REFUTE: CONFIRMED, low (needs an operator-pinned low limit; typical 524288 makes it moot; authorized principals only; clean recovery).
  REPRODUCE: CONFIRMED, low. Filed low.
- **Disposition.** Held on a new default limit and configuration key (`limits.leases`), the exported `server.Limits` field and mirrored
  `internal/config` key, and a status (a take at the cap gets 503 `busy` where today the same situation surfaces as 500 `storage`; 503 `busy` with
  `Retry-After 1` exists, `protocol.md:551`). No wire or stored format, no CLI change, no new code.
- **Changes.** G9 (leases bounded: text unchanged, true relay-wide); decision 53 (leases are memory only) unchanged; decision 76 (Reload replaces the
  limits) applies; decision 12 (protected: the relay holds the consumer handle and lock, the cause of one descriptor a lease) is not argued against; a
  root-cause fix that stopped holding the handle would contradict it and drop the lock that gives a process on the relay host 409 `lease_held`, so it is
  not proposed. No decision text is edited; if the owner wants limits recorded, add a row after decision 94.
- **Recommended answer.** Yes: a relay-wide cap `limits.leases`, default `min(1024, fileLimit()/4)`, a take over it refused with 503 `busy` and
  `Retry-After 1`. Confidence moderate-high on the shape, moderate on the number (1024 is my pick, inferred from decision 19's scale target of 100
  clients with tenfold headroom and mirroring `DefaultConns`; the owner should say if a deployment legitimately holds more than 1024 leases at once).
  Connections keep at most half the descriptors, leases a quarter, and the last quarter is left for segments, checkpoints, the marker and consumer
  files (inferred from 16 and 44 idle descriptors in the two runs). 503 `busy`, not 429 `principal_busy`, because the cause is the relay's budget, not
  one principal. Runner-up: the same cap derived from the descriptor limit alone, no configuration field; it lost because an operator with a high limit
  and many real consumers could not raise it and every other limit is configurable. Whether a lease take retries on 503 `busy` was not read (inferred
  from `client/client.go:266` carrying `Retry-After`).
- **Fix written out.** (1) `server/http.go`: `Leases int` in `Limits` (comment: consumer leases held at once, in all; over it is 503 `busy`),
  `DefaultLeases = 1024`, `l.Leases < 0` in the negative check, and after the `Conns` line `l.Leases = cmp.Or(l.Leases, defaultLeases(fileLimit()))`
  with `func defaultLeases(files int) int { return min(DefaultLeases, files/4) }`. (2) `server/server.go`: `liveLeases atomic.Int64` on `Server`;
  `server/lease.go`: `func (s *Server) reserveLease(limit int) bool`, a compare-and-swap loop that returns false at `liveLeases >= limit`, else increments.
  (3) `handleLease`: after `roomForLocked` (`:214-216`) and before `log.Consumer` (`:217`), `if !s.reserveLease(lim.Leases)` return `refuse(503,
  wire.CodeBusy, "the relay is at its limit of %d leases", lim.Leases)` with `retry = retryBusy` (as `http.go:198-200`); if `log.Consumer` then fails,
  `s.liveLeases.Add(-1)`; `endLocked` (`:35`) does `t.s.liveLeases.Add(-1)` after the delete, so expiry, release, `dropLeases` (reload, close, reopen) and
  the stale-lease replacements (`:199-203`, `:342-346`) all give the slot back; renewals never reserve; a Reload that lowers the cap below the live count
  refuses new takes only and ends no lease; `handleRegister` (`:297`) opens and closes a handle within the request and is not counted. (4)
  `internal/config/config.go`: `Leases int` with json key `leases` and a doc (1024, or a quarter of the descriptor limit if lower), after
  `LeasesPerPrincipal` (`:84`), and in `ServerLimits` (`:160-165`). (5) Tests: `server/lease_cap_test.go` `TestLeaseRelayWideCap` (`Limits{Leases: 2}`:
  two principals take one each; a third take 503 `busy` with `Retry-After 1` and no `consumers/<name>.lock` for it; release then take succeeds; a
  300 ms lease expires; a reload drops the topic's leases; after each step `s.liveLeases.Load()` equals the leases held and is 0 at the end; a second case
  reloads with `Leases` 1 while two are held), `TestDefaultLeases` table `(160,40) (1024,256) (1<<30,1024) (0,0)`; in `internal/config/config_test.go`
  add `limits.leases: n(server.DefaultLeases)` to the defaults map (`:355-367`) and the key to the sample at `:43`. Red first (only the field added: the
  third take succeeds), then green; `GOWORK=off go test -race -count=1 ./server/ ./internal/config/`. (6) Documents: `docs/reference.md` a `limits.leases` row
  after `:341`; `docs/userguide.md:395` (File descriptors bullet: each live lease holds one descriptor; `limits.leases` defaults to a quarter of the limit
  when under 1024; raise `LimitNOFILE` with `limits.conns` or `limits.leases`); `docs/design/scope.md` limits table (`:147-154`) a Leases row;
  `docs/protocol.md` a "503 `busy` | The relay is at its limit of leases" row in the lease refusal table (`:270`) and leases in the busy row (`:551`).
  (7) After applying, repeat the auditor's run in a scratch copy (`ulimit -Sn 160 -Hn 160`, three principals, two topics): expect 40 leases held, the rest 503
  `busy`, no 500 `storage`, no checkpoint or marker failure in the log. Not run by the writer or me: the patch (this prescription is from reading; the
  evidence above is for the defect, not for the fix).
- **Reproduction.** A relay under `ulimit -Sn 160 -Hn 160`; three principals take 64 leases each on two topics; `lsof` rises by about 1 per lease and 24 to
  50 takes return 500 `storage` with "too many open files".
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in cb47ce5 (fix-skeptic: FIXED-VERIFIED). Applied as recommended: new `limits.leases` (`server.Limits.Leases`, configuration key `leases`, default the lesser of 1024 and a quarter of the file-descriptor limit, a negative value refused). `handleLease` reserves a slot after the room check and before `log.Consumer`; at the cap the take is 503 `busy`, Retry-After 1, "the relay is at its limit of N leases"; expiry, release, a reload that removes a topic, failure and close all give the slot back; renewals and register are not counted. Decision 12 is untouched. Beyond the entry's literal Changes line, the writer added a `docs/protocol.md` Changes row and a frozen-list edit; the fix-skeptic flagged that the owner can drop them (reported). An older relay refuses a configuration file that carries `limits.leases` ("unknown object key"), the usual cost of a new field (reported by the fix-skeptic, run with the v0.1.5 relay). Not run: Linux, a built relay under `ulimit -Sn 160` read for checkpoint and marker failures, and whether the Go library's `Follow` or `Consumer` retries a 503 `busy` take (the v0.1.5 CLI `tail -consumer` exits with the message and does not retry, as it did on the old 500). **Update 2026-11-23:** the library does not retry a take: `Reader.Consumer` makes one `control` call, which makes one `call`, with no loop (read, `client/consumer.go`, `client/client.go`; not run). The caller gets a `*StatusError` with status 503 and `RetryAfter` of 1 s. The extra `docs/protocol.md` Changes row and frozen-list edit are kept: the A3-8 row of the same wave was judged consistent with the convention, and whether to drop them stays the owner's call.

### A3-8 A restore of the root brings back revoked keys and spent one-time tokens, and the guide does not say so

- **Claim.** Restoring `<root>/.relay/bindings` from any older copy silently re-enables every key revoked since the copy was made and makes every token
  redeemed since then redeemable again. `docs/userguide.md` "Backing up and restoring a relay" (`:421-431`) says to restore the root as a whole and lists
  only record loss, shipper resend and consumer offsets; it does not mention revocation, bindings or tokens.
- **Grounds.** Verified by reading: `internal/keys/store.go:240-256` (`current` re-reads on a change of inode, size or mtime); `:429-461` (`Redeem`
  consults only the file's tokens and deletes the token on use); `:508-531` (`Revoke` only mutates the file); `docs/userguide.md:421-431`;
  `docs/protocol.md:469-473` (a file that was read and is gone is a 503; nothing on one replaced by an older one). Verified by running (REFUTE, store
  level): `Bind`, `Issue`, copy the file, `Revoke`, `Redeem`, rename the older copy back: "revoked key back as bob", "spent token redeemed again as dave".
  Verified by running (DOC, end to end, a built relay): `enrol revoke bob` gives 401, the older copy renamed back gives 200 on the next request with 0
  new log lines and no restart; a token redeemed and then restored is redeemable again, `enrol list` showing the second key bound. Reported (the
  auditor's run, the same). Inferred, not run: keys enrolled, bound or rotated to since the copy are unbound by the restore and their clients get 401, which
  clients treat as permanent (`docs/userguide.md:200`).
- **Scenario.** A client key is stolen and the operator revokes it. Two days later the relay host is rebuilt from a nightly backup taken before the
  revocation, following the guide's "restore the root as a whole". The stolen key authenticates again as its principal and nothing in the relay's log
  marks the return. The same restore re-arms an unexpired token a client already redeemed.
- **Skeptics.** REFUTE: CONFIRMED, low (inherent to a one-file store; needs access to the state directory; spent tokens return only within the TTL,
  1 h by default; a one-sentence fix); low-to-medium defensible, not above medium. DOC: CONFIRMED, medium: the code does what decision 66 says, the
  omission is in the guide, and the documented recovery procedure followed as written silently revives a stolen key; needs state-directory access, so
  an operator accident, not a stranger's attack. Filed medium, recorded low; the second skeptic kept medium.
- **Disposition.** Held, for two reasons. (1) The documentation fix touches nothing on the held list; the writer recommends the owner treat it as
  applicable without a ruling. (2) The alternative that closes the hole in code (a record of revocations and redeemed tokens outside the bindings file, or
  a generation number stored in it) would change the bindings file format and decision 66's one-file design, so it is not proposed. The finding is
  **evidence about protected decision 27** (a spent one-time token is re-armed by a restore): reported, not acted on; nothing is changed or proposed
  against decision 27.
- **Changes.** No numbered decision or guarantee. Decision 66 (bindings and unredeemed tokens are one file, re-read on any change) is the cause and its text
  stays; decision 27 is evidence only; G10 (a 401 means stop for good) explains why the unbound-since-the-backup consequence matters.
- **Recommended answer.** Yes: the documentation fix only (a restore bullet and a Revoking line in `docs/userguide.md`, one sentence in
  `docs/protocol.md` next to the 503 rule) plus a test that pins the behaviour the text now documents. Confidence high that the text is accurate (two
  independent runs and a short code path); medium that documentation alone satisfies the owner's risk appetite. Runner-up: a code fix that detects an
  older bindings file (a generation number in the file, or a revocation and redemption log outside it, with 503 when the file's generation is below the last
  seen); it lost because it changes the stored format and decision 66, and narrows the window (a restore under a running relay) without closing it (a
  restore before start, the scenario in the finding). If wanted it is a separate held item. An operator-side mitigation needs no code: restore with the relay
  stopped, run `enrol revoke` for everything revoked since the backup, then start the relay.
- **Fix written out.** (1) `docs/userguide.md`, "Backing up and restoring a relay", after the first bullet (`:423-428`): "A restore also restores the keys
  as they were at the backup. `.relay/bindings` is the only record of who is enrolled and of which tokens are unspent, so a restored copy undoes whatever was
  done to it since. Keys revoked since the backup are bound again, and the relay takes them back on their next request with nothing in its log: a stolen key
  you revoked works again. A token redeemed since the backup can be redeemed again by anyone who still holds it, until it expires. A key enrolled, bound or
  rotated to since the backup is not bound any more, and its client gets 401 (a producer stops with that error) until it is enrolled again. After restoring
  the root: stop the relay if it is running; run `quill-relay enrol list -root ROOT` and compare it with what you expect; run `quill-relay enrol revoke -root
  ROOT NAME_OR_KEY` again for every principal or key you revoked since the backup (keep that list outside the root, so a restore does not take it back) and
  for every principal whose token was redeemed since, then enrol those clients again; start the relay only after that." (2) "Revoking" (`:465-483`): a bullet:
  "A revocation lives only in `.relay/bindings`. Restoring an older copy of that file, or of the whole root, undoes it (see 'Backing up and restoring a
  relay'): keep a record of what you revoked, and check `enrol list` after any restore." (3) `docs/protocol.md`, after the sentence ending at `:473`: "A file
  that has been replaced by an older copy is read like any other: the relay keeps no record of what an earlier file held, so keys revoked and tokens redeemed
  since the copy was made are in force again." Do not touch `docs/design/decisions.md`. (4) Test: new `internal/keys/restore_rollback_test.go`,
  `TestARestoredBindingsFileUndoesRevocationAndRedemption` (stdlib, helpers `newClock`, `openStore`, `newKey`, `issue`, `wantBound`): bind k1 as bob; issue a
  token for dave; read the file (the older copy); revoke bob; redeem the token with k2; write the old bytes to a temp file in the directory and `os.Rename`
  it over `bindings` (a new inode, as a restore does), asserting `os.SameFile` is false; then k1 is bound as bob, k2 is not bound, and a fresh k3 redeems
  the token as dave. It pins present behaviour, so it passes on `HEAD`; there is no red step for a documentation finding. A code fix that makes an
  assertion fail must change the text. (5) Commit: `docs(userguide): a restore of the root brings back revoked keys and spent tokens (A3-8)`.
  Unexecuted: that `enrol revoke` runs on a restored root while the relay is stopped is inferred from `Revoke` being a file change under flock with no
  network (`store.go:508-531`) and `docs/userguide.md:90-93` (it needs only `.relay` to exist); run it once in a scratch copy before the sentence ships. The
  store-level test and the end-to-end run were seen by the skeptics, not by me.
- **Reproduction.** The store-level test above; or end to end: `enrol revoke bob`, rename the older copy back over `.relay/bindings`, `topics` with bob's key
  gives 401 then 200, no log line; a redeemed token redeems again with a new key.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 0b0938b (fix-skeptic: FIXED-VERIFIED). Applied as documentation plus a pinning test; no code changed (the code-level fix was not taken, as the entry recommended). The user guide says a restore brings back revoked keys and redeemable spent tokens, unbinds keys enrolled since the backup (401, a producer stops), and gives the procedure after a restore: stop the relay, `enrol list`, `enrol revoke` again from a list kept outside the root, enrol clients again, then start; `docs/protocol.md` has the entry's sentence next to the 503 rule and a Changes row. Decision 27 is not touched (verified: of the numbered decisions, `git diff 7655dfc..HEAD` over `docs/design/decisions.md` changes only rows 40, 50, 55, 68, 70, 71, 80 and 83). The Changes row is the one deviation the fix-skeptic called borderline: disclosed and consistent with the convention (reported). The test cannot fail first, as the entry said, but a mutation of the text makes it fail. Not run (reported by the fix-skeptic): a live relay with a TLS client around a restore, and a v0.1.5 client against the branch relay (the binaries are byte-identical to `main`'s and no stored format changed).

### A3-12 The `quill-relay` CLI prints relay-supplied strings to the terminal unescaped

- **Claim.** Four values a relay chooses reach the operator's terminal raw: topic names (`topics`), consumer names (`consumers`), the principal in
  `enrol`'s success line, and the message of any refusal (every verb's error line). A relay, or whoever hands the operator an enrolment token naming their
  own relay, can emit ESC, OSC or CSI sequences. Records are quoted or ASCII-escaped (decision 80); this metadata is not.
- **Grounds.** Verified by running (auditor, REPRODUCE, the held-writer; the CLI built from a scratch copy against a scripted TLS 1.3 relay holding the
  pinned key): `topics` stdout `"ok\n\x1b]0;PWNED\a\x1b[2Jevil\n"`; `consumers` `"\x1b]0;PWNED\a\x1b[2Jevil offset 1 lag 2\n"`; `stat` against a 403
  stderr `"quill-relay stat: relay: 403 forbidden: denied \x1b]0;PWNED\a\x1b[2J\n"`; `enrol` stdout `"enrolled as \x1b]0;PWNED\a\x1b[2Jroot; the key file is
  ...\n"`. Verified by reading: `cmd/quill-relay/main.go:279` (`fmt.Fprintln(stdout, name)`), `:642` (`ci.Name`), `:856` (`principal`), `:176` (`%v` of
  the error); `client/client.go:135-139` (`StatusError.Error` embeds the relay's message); `client/identity.go:206` (`return resp.Principal`, unchecked);
  `client.Topics` and `Consumers` return the relay's strings unchecked (the only client name check is `client/producer.go:137`, on a name the caller
  supplies). Verified by running (held-writer), new: the refusal `Code` is printed raw too (`client/client.go:139` prints `e.Code` with `%s`, and
  `wire.DecodeError`, `internal/wire/errorbody.go:85-90`, checks only that it is non-empty and short). Verified by reading: a record's principal is
  safe (`envelope.Decode` rejects it unless it passes `codec.ValidName`, `envelope/envelope.go:93-95`). Reported (the auditor, not re-run): `quill-ship` is
  safe because it logs through slog's text handler, which quotes control characters.
- **Scenario.** An attacker who runs a relay (or controls one the victim pins) sends the victim an enrolment token for it; the victim runs `quill-relay
  enrol -out k TOKEN`; the pinned handshake succeeds; the relay answers a principal made of terminal sequences that rewrite or erase the success line so
  the key file path or the principal is not what the victim reads; on terminals that accept OSC 52 the clipboard is set (inferred from the sequence, not
  run). The same applies to `topics`, `consumers` and any later error line from a pinned relay.
- **Skeptics.** REFUTE: CONFIRMED, low (the attacker must already be a relay the client pins, or the victim redeemed that relay's token; no code execution;
  scripts reading the output as data are unaffected; a conforming relay sends `[a-z0-9_-]` names). REPRODUCE: CONFIRMED, low (modern terminals restrict
  the dangerous sequences). Filed medium, recorded low.
- **Disposition.** Held on one item: CLI output. The recommended fix is CLI-local (`cmd/quill-relay/main.go`) and changes no format, route, status, code,
  header, exported API, configuration, verb, flag, exit code, default limit or guarantee. Output changes only when the relay's text holds a character a
  terminal could act on; for conforming relays it is byte-identical (verified: `GOWORK=off go test ./cmd/... -count=1 -race` passes with the existing
  refusal-wording tests unchanged).
- **Changes.** Decision 80 (the operator CLI): one sentence added (relay-supplied metadata is printed with control characters escaped, for the same
  reason); `docs/reference.md` (generated) one paragraph. Not protected. Decision 27 is cited only as how an attacker supplies a relay. No guarantee changes.
- **Recommended answer.** Yes: the CLI-local escape at the print sites. High confidence in the mechanism (red then green). Runner-up: validate in
  `client.Topics`, `Consumers` and `Enrol` (reject invalid topic names, consumer names and principals); it lost because it changes exported method
  behaviour and still does not cover the refusal message and code, so the CLI needs the escape anyway. Two choices the owner may override. (a) The error
  line keeps newlines and escapes each line separately, because `append` builds multi-line errors with `errors.Join` (`main.go` near `:332-344`) and escaping
  `\n` would change conforming output; residual (inferred): a relay can put a newline in a message and fake an extra plain-text line, but no control
  sequence survives; closing that needs a client-side change, which is held, and is acceptable at low. (b) The escape set is every character
  `strconv.IsGraphic` rejects (C0 and C1 controls including U+009B, DEL, format characters such as U+202E and U+200B, U+2028 and U+2029, and non-UTF-8
  bytes); printable non-ASCII text is kept. For ASCII-only like decision 80's JSON mode use `strconv.QuoteToASCII` without the quotes; the cost is that a
  legitimate non-ASCII message is escaped.
- **Fix written out.** A scratch prototype was built and run (`docs/_scratch/w2-hold-a3-12/`, gitignored). No new import. (1) `cmd/quill-relay/main.go`: add
  `printable(s string) string`: return `s` unchanged if every rune satisfies `strconv.IsGraphic(r) && r != utf8.RuneError`; otherwise rebuild it with a
  `strings.Builder`, writing a non-UTF-8 byte as `\x%02x`, a non-graphic rune as `strconv.QuoteRuneToASCII(r)` without its quotes, and any other rune as
  is; and `printableLines(s string) string` that splits on `\n`, applies `printable` to each line and joins. Doc comments say what each is for. (2) Four call
  sites: `run`'s default case `fmt.Fprintf(stderr, "quill-relay %s: %s\n", name, printableLines(err.Error()))`; `topics` `printable(name)`; `consumers`
  `printable(ci.Name)`; `enrol` `printable(principal)` (leave `*out`, the operator's own argument). (3) Reference text in `reference`: after the sentence
  ending "and exactly one of `payload` and `payload_b64`." add: "What else a relay says that a command prints (topic and consumer names, the principal
  that `enrol` reports, the text of a refusal) is written with control characters, other characters a terminal could act on, and bytes that are not
  UTF-8 as `\x` and `\u` escapes: a relay cannot send the operator's terminal a command." (backslashes doubled in the Go string pieces); regenerate with
  `GOWORK=off go run ./cmd/quill-relay reference > docs/reference.new && mv docs/reference.new docs/reference.md` (never straight into the target); the diff
  is exactly that line. (4) New `cmd/quill-relay/hostile_test.go`: `TestWhatARelaySaysIsEscapedBeforeItReachesTheTerminal` (a scripted TLS 1.3 relay via
  `keystest.NewRelay` answering `GET /v1/topics`, `GET /v1/topics/{topic}/consumers`, `GET /v1/topics/{topic}/stat` as a 403 with hostile code and message,
  and `POST /v1/enrol` with a hostile principal; the hostile string is ESC `]0;PWNED` BEL ESC `[2J` U+009B `31m` U+202E; run `topics`, `consumers`, `stat`,
  `enrol` through the existing `cmd()` helper; assert none of ESC, BEL, U+009B, U+202E appears raw and assert the exact escaped text) and
  `TestPrintableChangesNothingAPrinterWouldShow` (table: plain names, accented and CJK text, NBSP, the empty string unchanged; ESC, `\n`, `\t`, DEL,
  `\xff`, `\xc0`, U+0085, U+2028, U+202E, U+200B escaped; `printableLines` keeps the newline). Write non-ASCII characters in the test file as escapes. (5)
  Decision 80: "What a relay says that is not a record (topic and consumer names, the principal `enrol` reports, the text of a refusal) is printed with control
  characters escaped, for the same reason." (6) Commit: `fix(cli): print what a relay says with control characters escaped (A3-12)`. Verified in a scratch
  copy: red on the unfixed tree (all four verbs; the raw code visible in `stat`); green with the fix; `go vet ./...` clean; `go test ./cmd/... -count=1 -race`
  passes for all three commands; `go test ./... -count=1` showed ok for the packages whose output was read, but the head of that output was cut off, so rerun
  `GOWORK=off go test ./... -count=1` before merging. Unexecuted: the built binary against a real terminal (the test calls `run` in process).
- **Reproduction.** `cd` into a scratch copy and run `GOWORK=off go test ./cmd/quill-relay -run 'TestWhatARelaySays|TestPrintable' -count=1 -v`; for the
  red, stash the `main.go` change first.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 9526a11 (fix-skeptic: FIXED-VERIFIED). Applied as recommended: `printable` writes every rune `strconv.IsGraphic` rejects as a Go escape and each non-UTF-8 byte as `\xNN`, keeps printable non-ASCII, and returns a clean string unchanged; `printableLines` escapes each line of an error and keeps the newlines (the entry's choice (a)). It is used at four sites in `cmd/quill-relay/main.go`: the error line (which carries the refusal code), `topics`, the consumers line and the enrol success line. `docs/reference.md` and decision 80 have the sentence, with an amendment note. The fix-skeptic noted one difference from the entry's prototype, in the handling of an invalid byte (stricter); the commit message says a relay can still put a newline in a message and fake an extra plain-text line, which needs a client-side change that this answer does not include. Not run (reported by the fix-skeptic): a real terminal emulator (the tests call `run` in process and assert the bytes written). Command: `quill-relay topics -identity KEY` against a relay answering a topic that contains ESC ] 0 ; X BEL, and watch that the window title does not change.

### A3-13 A read answer is decoded into memory with no check against the limit asked for: 9 MiB on the wire became about 1.6 GiB of client heap

- **Claim.** The client accepts a read answer of up to 128 MiB (`maxResponse`) with any number of frames, whatever `limit` it sent, and builds a `Record`
  (plus a `Principal` string) per frame. With the smallest valid envelope a 127 MiB body is about 5.0 million records; the client also advertises
  `Accept-Encoding: gzip` (Go's default), so the same answer can cross the wire as 9.3 MB. A relay the client pins can exhaust the memory of a small host.
  A control call (`Topics`) accepts 128 MiB too but costs about 2 times.
- **Grounds.** Verified by reading: `client/client.go:297-299` (`maxResponse`), `:322-327`, `:217-219` (`http.DefaultTransport.Clone()`, no
  `DisableCompression`), `:336-355` (`do()` reads limit+1 of the decompressed body); `client/reader.go:85-105` (`make([]Record, 0, min(frames.Count, 1024))`
  then append per frame, no comparison with `limit`); `internal/wire/frames.go:49-79` (`DecodeFrames` validates without allocating, does not bound the
  count). Verified by running (auditor): `Reader.Read(1, 1)` against a scripted pinned relay answering 134,217,660 bytes of 5,049,308 records returned all
  of them with a nil error, process Sys 397 MiB to 1996 MiB; gzip 9300 KiB on the wire, the same result; `Topics()` with a 127 MiB body Sys 279 to 549
  MiB. Verified by running (REPRODUCE, a TLS stub, `Read(1, limit=1)`): a 126 MiB body of 5,010,473 records returned all of them; Sys 530 to 1832 MiB,
  HeapAlloc peak 1487 MiB, TotalAlloc delta 2792 MiB (about 22 times); gzip variant 9228 KiB on the wire, Sys 530 to 2024 MiB; at 16 MiB 645,911 records and
  374 MiB (about 24 times, linear in frame count). Verified by running (REFUTE): 5,000,000 frames in a 132.9 MB body through `DecodeFrames`,
  `envelope.Decode` and the append loop: Sys 386 to 1720 MiB, 652 MiB live heap, 3253 MiB allocated. REPRODUCE's Sys deltas are lower than the claim's 1.6 GiB; the
  claim calls it a sampled upper bound; TotalAlloc is the deterministic figure. Not run: the OOM kill on a 1 GiB host, the `Topics()` case by REPRODUCE.
  The held-writer verified by reading that `Reader.Follow`, `Reader.Records` and both `Consumer` iterators call `read` with limit 0, and `ship/ship.go:340`
  calls `Consumer.ReadWait(wctx, 0)`: the shipper's only read path.
- **Scenario.** The pinned relay (stolen key, hostile operator, a retired-but-still-pinned key during a rotation window, or a token-for-attacker
  enrolment) answers a victim consumer's read with 9 MB of gzip. The client allocates about 1.4 to 1.6 GiB and, on a small host, is OOM-killed, again on
  each restart (the kill is inferred from the allocation size, not observed).
- **Skeptics.** REFUTE: CONFIRMED, low (the attacker is the pinned relay and can already stall the client; the amplification is about 12 times against about
  2 times for control bodies; medium generous). REPRODUCE: CONFIRMED, low; the narrow fix honours the documented `Read` contract ("at most limit"). Filed
  medium, recorded low.
- **Disposition.** Held on a default limit. The skeptic's narrow fix (refuse a count over `limit` when `limit > 0`) is not enough: the shipper, `Follow` and
  the iterators pass 0. Covering them needs a bound for limit <= 0, a new client-side default (262,144); the client then also sends `limit=` on requests that
  had none (protocol.md defines an absent limit as the relay's limit, so a default relay at 10,000 answers identically; only a relay configured above
  262,144 records per read is cut, and the client reads on from its cursor). No wire or stored format, route, status, code, exported signature,
  configuration, CLI or numbered decision changes. The new refusal is a client-side `unusable answer` error. The optional `DisableCompression` change would
  change a request header (held) and is not recommended.
- **Changes.** None of the decisions or guarantees (inferred: decision 15, Follow as a loop of bounded long polls, and G9 are consistent; G9 is about the
  relay's bounds and this adds a client-side one; if the owner prefers to record it, a new decision, not an amendment). Decision 23 and the frame format are
  untouched. Protected decisions not argued against.
- **Recommended answer.** Yes to A, no to B and C. High confidence that A closes the amplification, moderate on 262,144 (a judgment: a default relay never
  sends more than 10,000; at the default 4 MiB `read_bytes` and 26-byte minimum frames an answer holds at most about 161,000; peak client heap is about 300
  bytes a record from the runs, so the bound costs about 75 MiB at worst; an honest relay is never refused because it cuts to the limit it was sent). A: the
  client always sends a limit, the caller's or 262,144, and refuses an answer holding more records than it asked for, before building any; one hunk in
  `Reader.read`, enforcing what `Reader.Read` already documents and covering every read path. B (do not do): `DisableCompression` on the transport; the relay
  never compresses (no gzip in `server/`, verified by the held-writer's grep), gzip only cheapens the attacker's bandwidth, the heap is the same, and A
  already bounds it; it would stop a proxy in front of a relay from compressing. If wanted: `tr.DisableCompression = true` after `Clone()` at
  `client/client.go:217` plus a test that the request carries no `Accept-Encoding: gzip`. C (runner-up): lower `maxResponse` to a few tens of MiB; it lost
  because it breaks honest relays with a large `limits.read_bytes` (no upper bound in config) and leaves the amplification at about 12 times on a smaller
  body. Residual after A (verified): a hostile relay can still make the client hold one 128 MiB body plus `io.ReadAll` growth (about 265 MiB allocated for a
  110 MiB body), and `ReadWait` treats `unusable answer` as retryable, so it can re-download that body each backoff interval; `Topics()` and other control
  calls keep their 2 times. No fix recommended for those now.
- **Fix written out.** A patch is at `docs/_scratch/w2-hold-a3-13/a3-13-fix.patch` (a `git diff` of `client/reader.go` plus the new
  `client/readlimit_test.go`; scratch, gitignored; `git apply` it, then the document hunks). In words: (1) `client/reader.go`, above `Record`:
  `const maxAnswerRecords = 1 << 18` with a comment. (2) `(*Reader).read`: `if limit <= 0 { limit = maxAnswerRecords }`; `q := url.Values{"from": {...},
  "limit": {strconv.Itoa(limit)}}` always carrying the limit; and before building records `if frames.Count > limit { return nil, unusable(fmt.Errorf("%d
  records, more than the %d asked for", frames.Count, limit)) }` (`frames.Count` is validated by `DecodeFrames` as exactly the frame count, so nothing is
  allocated before the refusal); the `make([]Record, 0, min(frames.Count, 1024))` line stays. (3) Doc comments of `Read` and `ReadWait` in
  `client/reader.go` and `client/consumer.go`: "limit <= 0 leaves the number to the relay, up to 262,144". (4) `client/readlimit_test.go`,
  `TestReadRefusesMoreRecordsThanAskedFor` (a scripted TLS relay, `serveTLS` and `dial`, answering N frames and recording the `limit` query: limit 3 with
  answers of 3 and 1 ok; limit 3 with 4 refused with `unusable answer` and nil records; limit 0 with exactly `maxAnswerRecords` ok and the request carried
  `limit=262144`; limit 0 and -5 with `maxAnswerRecords+1` refused; `Records` yields nothing and ends with the error; its scripted `/head` answers
  `{"head":1000000}` as `client/readerorder_test.go` does). (5) `docs/reference.md` row `limits.read_records` (`:335`): "The Go client asks for at most
  262,144 when its caller names no limit."; `docs/protocol.md` `limit` row of the records table (`:168`): "The Go client never leaves it absent: with no limit
  named it sends 262,144, and it refuses an answer of more records than it asked for." (6) Commit: `fix(client): refuse a read answer of more records than were
  asked for (A3-13)`. Verified in a scratch copy: green `GOWORK=off go vet ./client` and `go test -race ./client ./ship ./cmd/... -count=1` (client 92 s, ship 70 s,
  all cmd packages ok); red before (with the constant stubbed so it compiles): "one more than asked for: Read = 4 records, <nil>", "asked for limit=, want
  262144", "Read = 262145 records, <nil>"; memory for a 110 MiB body of 4,271,976 minimal frames, `Read(1, 1)`, plain TLS: HEAD returned all records,
  Sys 401 to 1344 MiB peak, TotalAlloc delta 2296 MiB; with the fix 0 records, `unusable answer: 4271976 records, more than the 1 asked for`, Sys 406 to
  531 MiB, TotalAlloc delta 265 MiB. Unexecuted: the gzip case against the fix (inferred: the transport decompresses before the cap and the count check),
  the full `./...` gate.
- **Reproduction.** A TLS stub answering a read with a 126 MiB body of 21-byte envelopes; `Reader.Read(1, 1)` returns about 5 million records and the
  process's heap grows by over 1 GiB; with `Accept-Encoding: gzip` the same body is 9 MiB on the wire.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 8cc2209 (fix-skeptic: FIXED-VERIFIED). Applied as option A with 262,144, as the entry recommended: `Reader.read` always sends `limit=` (the caller's, or 262,144 when it is not positive) and refuses an answer whose validated frame count exceeds it, as a client-side "unusable answer: N records, more than the M asked for", before any record is built. `Read`, `ReadWait`, `Records`, `Follow`, both consumer paths and the shipper's `ReadWait` all go through `Reader.read`, so one hunk covers them (verified by the writer reading the callers). Options B (`DisableCompression`) and C (a lower `maxResponse`) were not taken, as recommended. No wire format, route, status, code, key or CLI output changed. Not run (reported by the fix-skeptic): the gzip case against the fix (inferred from the order: the transport decompresses before the body cap and the count check), the out-of-memory kill and a fresh heap measurement (the entry's 265 MiB was relied on), and a v0.1.5 client against the changed relay (the commit changes nothing in `server`, `wire` or `keys`); a copy of the new client hunks on the v0.1.5 tree passed `go vet ./client` and `go test ./client ./ship`.

### A3-16 The text-mode record printer still emits some invisible printable characters raw (variation selectors, Hangul filler, braille blank, combining stacks)

- **Claim.** In the default (non `-json`) form the payload is quoted with `strconv.AppendQuote`, which escapes control, format (Cf), line and paragraph
  separator and non-ASCII space characters but passes any rune `strconv.IsPrint` accepts. That includes default-ignorable characters that are not
  category Cf: variation selectors (U+FE0F, U+E0100 to U+E01EF, Mn), U+3164 (Hangul filler), U+2800 (braille blank) and unbounded runs of combining
  marks. A producer can make a record whose visible text differs from its bytes, as an operator reads it with `read` or `tail`.
- **Grounds.** Verified by running (auditor, both skeptics, the held-writer): `cmd/quill-relay/main.go:422` picks text when `utf8.Valid`; `:451`
  `strconv.AppendQuote(b, string(r.Payload))` (re-read at the current checkout, unchanged). A payload `ok` plus U+FE0F U+E0100 U+3164 U+2800 and two
  U+0301 printed every one raw (the line shows `"ok"` followed by nothing visible), while U+202E, U+2066, U+200B, U+FEFF, U+E0041 (tag characters), U+2028,
  U+0085, U+00AD and U+009B were escaped; the JSON form is ASCII-only and round-trips. An exhaustive in-process test over every Unicode scalar (auditor) found
  no raw Cc, Cf, Zl, Zp or Zs rune in text mode; the raw categories were L, M, N, P, S only. The held-writer counted 268 code points printed raw that draw
  nothing (U+034F, U+115F-1160, U+17B4-17B5, U+180B-180D, U+180F, U+2800, U+3164, U+FE00-FE0F, U+FFA0, U+E0100-E01EF), a few more than the claim lists.
  Verified by reading: no document promises that the text form is visibly faithful (`docs/design/decisions.md:88`, `docs/reference.md:258-261`).
- **Scenario.** An enrolled appender appends `ok` followed by variation selectors encoding other text. An operator running `quill-relay read` sees `"ok"`
  with nothing after it while a script that copies the line forward carries the hidden bytes: confusion in a human review, not a broken guarantee.
- **Skeptics.** REFUTE: CONFIRMED (no visible-fidelity promise; no terminal injection; `-json` gives exact bytes; low). DOC: CONFIRMED, low: a gap in
  documentation, not a broken promise; "documented, not changed" is an acceptable outcome. Filed low.
- **Disposition.** Held on one item: CLI output (the text form of `read` and `tail` changes for a payload holding such a character). No exported API,
  route, status, code, header, format, configuration, default limit or guarantee changes; `-json` is untouched. The documentation-only variant would not be
  held.
- **Changes.** Decision 80's wording (the text-form clause); the decision's rationale (ASCII output so nothing reaches a terminal as a control sequence) is
  met by the JSON form as written and is not contradicted before or after. No protected decision.
- **Recommended answer.** Yes: escape the invisible set and cap combining runs, as one change. High confidence for the invisible set, medium for the cap
  (8 is a judgment; the two parts are separable). The printer already treats what a payload does to a terminal as its job (the fuzz test at
  `fuzz_cmd_test.go:107` enforces it for Cc, Cf, U+2028 and U+2029). Cost: an emoji written with VS16 prints as the emoji followed by the escape for U+FE0F,
  as a ZWJ sequence already prints the escape for U+200D (inferred from the format-character behaviour; the row is in the scratch test and passes).
  Runner-up: documentation only (one sentence in `docs/reference.md` and the usage text, one hunk in `main.go`, not held; apply at once if the owner declines
  the output change); it lost because it leaves the hidden-bytes channel open for the reader the printer protects. Third: an ASCII-only text form like JSON;
  it lost because every non-English payload would print as escapes.
- **Fix written out.** A prototype was built in a scratch copy (`docs/_scratch/w2-hold-a3-16/`, gitignored). (1) `cmd/quill-relay/main.go`: add
  `"unicode"` to the imports; in `(*printer).print` change `strconv.AppendQuote(b, string(r.Payload))` to `appendQuoted(b, string(r.Payload))`; add
  `const maxMarks = 8`; `appendQuoted(b []byte, s string) []byte`: append `"`, walk the runes tracking a run of `unicode.Mn` or `unicode.Me` marks (reset by
  any other rune), and for each rune that is `invisible(r)` or is a mark past the `maxMarks`-th in a row, flush the text before it with
  `appendQuotedBody` and append `\uXXXX` (or `\UXXXXXXXX` above 0xffff, as strconv writes them), then append the rest and the closing `"`;
  `appendQuotedBody(b, s)` appends `strconv.AppendQuote(b, s)` without its two quote characters; `invisible(r)` is `r >= utf8.RuneSelf &&
  (unicode.Is(unicode.Variation_Selector, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || r == 0x2800)` (the braille blank is in no
  Unicode table of ignorables). `strconv.Unquote` returns the original payload (verified for every scalar, alone and as a run of 12). (2) The usage and
  reference text near `main.go:754-756`: replace "and its payload, quoted; a payload that is not UTF-8 is b64: and base64." with "and its payload, quoted, with a
  character that draws nothing (a variation selector, a filler, a blank braille cell) and every combining mark after the eighth in a row written as a
  backslash-u escape; a payload that is not UTF-8 is b64: and base64." (3) `docs/reference.md`: regenerate with `GOWORK=off go run ./cmd/quill-relay reference >
  docs/reference.md` (the diff is that sentence; `TestTheReferenceIsCurrent` fails until regenerated). (4) `docs/design/decisions.md` row 80 (`:88`): after
  "Records print as tab-separated text with the payload quoted," insert "a character that draws nothing and every combining mark past the eighth in a row
  shown as an escape,", with an amendment note naming A3-16. (5) `cmd/quill-relay/fuzz_cmd_test.go:107`: extend the check to `... ||
  unicode.Is(unicode.Cf, c) || !asJSON && c > 0x7f && invisible(c) {`. (6) New `cmd/quill-relay/printer_test.go`, written with rune numbers so no invisible
  character sits in the source: a helper that prints one record with `(&printer{w: &buf}).print(client.Record{Principal: "p", Payload: ...})` and returns the
  payload column; `TestTextFormShowsWhatThePayloadHolds` (table: `ok` plus U+FE0F U+E0100 gives two escapes; U+3164 U+FFA0 U+115F U+2800 four; U+034F one;
  U+200B U+202E U+FEFF U+E0041 stay escapes; `a` plus 8 x U+0301 raw; plus 10 x U+0301 eight raw then two escapes; `a` plus 8 marks plus `b` plus 8 marks raw;
  accented Latin, U+65E5 U+672C, U+1F642 and `e` U+0301 as they are; a quote and a backslash; the empty payload) and
  `TestTextFormEscapesEveryInvisibleCharacter` (every valid scalar printed as x+r+y; fails if r is raw while it is Cc, Cf, Zl, Zp or Zs other than space, or in
  the ranges listed above, written out in the test and not taken from the tables the program uses). Commit: `fix(cli): print a character that draws nothing as an
  escape in the text form of a record (A3-16)` (suggested). Verified in the scratch copy: `GOWORK=off go vet ./cmd/...` clean; `go test ./cmd/... -count=1`
  ok for quill-relay (47 s), quill-relayd and quill-ship; the two new tests fail on the unchanged `main.go` (272 failure lines) and pass with the fix;
  `-fuzz FuzzPrintRecord` 20 s found nothing (about 1.45 million executions); quoting is about 3 times slower on a 40 KB mostly-ASCII payload (62 MB/s against
  180 MB/s), which does not matter for a terminal printer. Not run: a real relay end to end, the live tier, a longer fuzz. The rule is a fixed set, not a proof
  that nothing else draws blank in some font (inferred).
- **Reproduction.** In a scratch copy a test calls `(&printer{w: &buf}).print(client.Record{Principal: "p", Payload: "ok" + U+FE0F U+E0100 U+3164 U+2800 U+0301
  U+0301})`: every one is printed raw. With the fix the first four are escapes and the two marks print raw (two is under the cap).
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 0f247fc (fix-skeptic: FIXED-VERIFIED). Applied as recommended, as one change: the text form of `read` and `tail` writes as a `\u` or `\U` escape each character that draws nothing (variation selectors, other default-ignorable code points, U+2800, above ASCII) and each combining mark (Mn or Me) past the eighth in a row (`maxMarks = 8`); `strconv.Unquote` of the column returns the payload, which the new exhaustive test checks for every scalar. The JSON form is untouched. The usage text, `docs/reference.md` and decision 80 (with an amendment note) say so; the fuzz condition is extended. Two choices the entry left open were disclosed by the writer (reported); the one recorded here is that an escaped invisible character ends the mark run, because the escape is ASCII. The rule is a fixed set, not a proof that nothing else draws blank in some font (inferred, as the entry said). Not run (reported by the fix-skeptic): a real terminal and font, and a standalone daemon process. The `addr=` log attribute that the v0.1.5 skew run shows in the matrix experiment predates this commit (server code is byte-identical between `8cc2209` and `0f247fc`); the fix-skeptic suggests the skew allow-list may lack it, which is a separate point for the owner.

### A3-18 A FIFO (or any path whose open blocks) given as `-config` hangs `quill-relayd -check` and start

- **Claim.** Raised by the A3-11 fix writer (reported). A3-11 fixed the key file and the access file in `1ffa28f`: a non-blocking open of the path, then the regular-file test on the opened file, so a FIFO with no writer is refused at once. The daemon's `-config` file has the same open-then-test-too-late pattern: a FIFO as `-config` hangs `-check` and start (the first SIGTERM can be absorbed).
- **Grounds.** Verified by running (the fix writer of this item): the two new tests failed first for the stated reason (the open blocked past the timeout) and pass now; the full `-race` suite passes. Reload on SIGHUP reads through the same function, `config.Load`, which is covered by reading only (verified that reload calls `config.Load`), not by a separate test.
- **Changes.** The error text of a path that used to hang, and the exit code: `invalid configuration: <path> has mode <mode>: it must be a regular file`, exit 1 for `-check` and for start. The owner had authorised this CLI-visible change. No exported API, no dependency, no document.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 166ba7e (fix-skeptic: FIXED-VERIFIED): `config.Load` opens the file through the A3-11 helper `codec.OpenFile` (`O_NONBLOCK`) and tests that the opened file is regular, in one private function. Not run (reported by the fix-skeptic): Linux (only macOS ran), a v0.1.5 client or v0.1.x stored files against the changed relay (the commit touches only the config read; inferred), and the reload probe on the unfixed code (that it would hang there is inferred from the code path). The fix-skeptic could not find the item's own text in the repository, so its line-by-line comparison was against the task's description.

### A3-19 The bindings file is opened before any mode test, so a FIFO named `bindings` hangs `OpenStore`

- **Claim.** Raised by the A3-11 fix-skeptic, who ran it (reported): `internal/keys/store.go` (around the open of the bindings file, line 184 at the audited commit) opens the file before testing that it is a regular file, so a FIFO named `bindings` under the state directory (mode 0700) hangs `OpenStore`.
- **Grounds.** Verified by running (the fix writer of this item and the fix-skeptic): the regression tests hang on the unfixed code and pass under `-race` with the fix. The bindings read had no mode test at all, so the A3-11 trick of letting an existing test refuse the file did not carry over and one four-line test was added.
- **Changes.** A FIFO named `bindings` is refused at once as `keys.ErrUnavailable` with "<path> has mode <mode>: it must be a regular file", so the daemon answers 503 and never 401 or 200 (decision 66). The fix is in `OpenStore`, which the daemon at start-up and every CLI verb that opens the store use (`enrol issue`, `bind`, `list`, `revoke`), and on the reload path (a regular bindings file replaced by a FIFO while the relay runs). No exported API, no document.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 29f4a2f (fix-skeptic: FIXED-VERIFIED): `snapshot.read` opens with `codec.OpenFile` and tests `Mode().IsRegular()` on the opened file. Not run (reported by the fix-skeptic): Linux (the `O_NONBLOCK` FIFO semantics are POSIX-documented and were not run there, and the `O_RDWR` open of a FIFO named `bindings.lock` is unprobed on Linux; on macOS it gave a lock error, not a hang), a v0.1.5 client against the changed relay over the network, and daemon start-up with a FIFO bindings file as a process (it reaches the same `OpenStore`). A bindings file written by a v0.1.5 build was listed correctly by the new build, also through a symlink.

### A3-20 Three statements that every producer gap is logged at Error are stale after A3-15

- **Claim.** The A3-15 fix (commit `e1957b5`) changed how a client logs what a relay answers (budgeted, not one Error line per answer). The A3 record says three statements that "every gap is logged at Error" are then stale: `client/producer.go` around lines 178 and 179, `client/client.go` around lines 47 and 48, and `docs/userguide.md` around line 197.
- **Grounds.** Verified by reading `client/producer.go` `send()` and by running the tests (the fix writer, repeated by the fix-skeptic by mutation): a producer logs a gap at Error through a per-Producer `logbudget` (key ""), so the first gap is logged and then at most one line a minute, each carrying `held_back` (the number left out since the last line); `Producer.Gaps()` counts every gap. The shipper is different and was not part of the three statements: it logs the relay's gap at Info, also once a minute with `held_back` (`ship/ship.go` `relayGap`).
- **Changes.** Comments and one bullet of the user guide, and a one-clause strengthening of an existing assertion. No code, no symbol. The one-minute interval is not pinned by any test, because the producer uses `time.Now` with no clock seam.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in be9440f (fix-skeptic: FIXED-VERIFIED): the three statements now say the gap is logged at Error once a minute with the count held back, and that every gap is still counted. The A3 record's section 4 still lists the statements as stale; it is a historical record and is left. Compatibility was not run end to end (no v0.1.5 client, old files or relay); it follows from the change having no non-comment Go lines (verified by the fix-skeptic), so inferred.

### A3-21 The Debug line "request abandoned" has no `addr` and no budget

- **Claim.** Raised by the A3-3 fix-skeptic (reported): `server/serve.go` (around line 227) logs `s.log.Debug("request abandoned", "principal", ..., "status", ..., "cause", ...)` with no source address and outside the refusal-log budget. It is reachable only by an authenticated principal whose client gave up (`errAbandoned`). A3-3 (`5d9282c`) and A3-17 (`53632c7`) made the stranger-facing lines carry the address and sit under a budget.
- **Grounds.** The instruction was to decide on evidence: route it through the budget and add the address, with a test, if a principal can flood the log with it at the default level or with debug on; if at the default level it is not emitted, say so and change nothing. Verified by running (the fix writer, repeated by the fix-skeptic): at the default level (info) the line is never written (`TestAbandonedRequestsAtInfoAreNotLogged`: five abandoned authenticated appends, nothing written). With `log_level` debug an enrolled principal can flood it: 30 appends whose client had already gone gave 30 DEBUG lines, none with an address.
- **Changes.** A Debug log line only: it is now under the existing refusal budget (`s.budget.Allow`, behind the `Enabled` gate `serverLog` already uses) and carries the source address; eight added lines in `refused()`, no new type, key or configuration; one regression test (it fails on the parent: 30 lines, no `addr`). The user guide is changed with it.
- **Owner's answer (2026-11-18).** Recommendation taken (the owner said: fix everything this wave finds, take the recommendations). Applied in 84dd72f (fix-skeptic: FIXED-VERIFIED). Because the line can flood at debug, the second branch of the instruction applied, not the first. Not run (reported by the fix-skeptic): compatibility against v0.1.x artifacts (there was no `v0.1.5` tag in the archive copy and no old client was built); by inspection the diff changes only a Debug line and the user guide (inferred). To prove it: build a client from tag `v0.1.5` in the owner's checkout, run it against a relay built from `84dd72f` at `log_level` debug with an abandoned append, and check that the answer is still a 500 `storage`.

---

## Coverage statement (wave 2)

- **What this section covers.** The 17 items above. Every entry is written from the finding data the workflow supplied (the auditors' claims, the two
  skeptics' verdicts and reproductions per item, the held-writer's hold, recommended answer, fix and what changes, and for A6-14 and A6-16 the fix skeptic's
  rejection). I re-ran no reproduction and no fix, and I did not re-read the quill sources: "verified" in an entry means verified by the named run or
  reading of this wave, as the entry says.
- **Lines I re-read in the checkout as it is now (`main` at `0d3deac`, after W2's fixes landed).** Unchanged from the cited text: `server/lease.go:255`
  and `:333`; `internal/keys/store.go:172` and `:444` (the condition is as quoted); `client/reader.go:144`; `server/http.go:72`, `:115` and `:534`;
  `cmd/quill-relay/main.go:451`; `server/lease.go:217`. `internal/keys/file.go` `ParseToken` is at `:317` and its prefix test is one combined condition with
  the length test (`file.go` was changed by the A3-11 commit), so A6-13's line numbers and prototype should be re-read before applying. All other line
  numbers are as the wave gave them at `b171f8f`, not re-read.
- **Differences found against the tree.** (1) `main` has moved 19 commits since `b171f8f` (fixes A3-2, A3-3, A3-11, A3-15, A3-17, A3-10, A6-19 and tests and
  documents from A6-1 to A6-12, A6-7, the A3 and A6 records). Files that moved and that an entry cites: `server/http.go`, `server/serve.go`,
  `internal/keys/file.go`, `internal/keys/golden_test.go`, `cmd/quill-relayd/main.go`, `docs/protocol.md`, `docs/userguide.md`, `docs/design/scope.md`. (2)
  A3-1: `docs/protocol.md` already says (`3b0fe60`, A3-2) that callers with no principal share the per-principal places, so A3-1's document hunks replace that
  text. (3) A6-17: the golden-test hunk was written against `b171f8f`; `golden_test.go` has since changed (the A6 test commits), so re-read it. (4) The
  `docs/userguide.md` line numbers of A6-5, A6-14, A3-4 and A3-8 may have moved (that file changed in `55c7b6f` and `0ae637f`); the entries name the section
  and bullet as well.
- **What this section does not cover.** Which lenses ran and what each found clean, which auditor did not return, and every cap or limit applied by the
  wave are in the pass records ([a3-threat-model.md](../passes/a3-threat-model.md), [a6-format-compatibility.md](../passes/a6-format-compatibility.md)),
  not in the data this section was written from; no claim of "nothing else found" is made. Items fixed, refuted or classed prior in W2 are in those records,
  not in this ledger (the wave's A3 and A6 fix commits are in `git log`).
- **Not run (by me, or by anyone in the wave, as the entries say).** The A6-5 full suite on the final test file; the A6-6 whole `./...` gate and the client
  `Commit(0)` path; the A6-9 daemon-level 503; the A6-14 shipper `Duplicates` run (the fix skeptic ran it; I did not) and an `Expect: 100-continue` check for A6-16;
  the A6-16 HTTP/1.1 rate on Linux and with a third-party client; the A6-17 full gate after the golden edit; A3-1's sustained 5-address denial and 120-slot
  boundary; A3-4's end-to-end loss after the fix and its lease-and-commit equivalent; A3-5's live run at 1024/256; A3-6's Linux figures and `-race`; A3-7's
  fix (never built) and any Linux run; A3-8's `enrol revoke` on a restored root with the relay stopped; A3-12 against a real terminal and the head of the
  full-gate output; A3-13's gzip case under the fix and the OOM kill; A3-16 end to end against a relay.
- **Update 2026-11-18 (the owner's answers).** The answer lines, the table column and the first paragraphs were written afterwards, from the driving session's data on the 22 fix commits and their fix-skeptics. Verified here: all 22 commits exist on `main` and carry their finding id in the subject (`git log`, `git cat-file`); the 22 commits are `7655dfc..84dd72f`; `git diff 7655dfc..HEAD` over `docs/design/decisions.md` changes only rows 40, 50, 55, 68, 70, 71, 80 and 83, none of them protected, and over `docs/design/scope.md` the G9 row, the records and leases limits and a paragraph on the request lock. Reported, not re-run: every fix-skeptic outcome and every "not run" in the answer lines. Open after the answers: no entry is unanswered; the points the answer lines name as left alone (A6-6's CLI `-next 0 -time T`, the unreachable arm in A6-17's retire step, A6-13's two notes, the A3-7 documents the owner may drop) are the owner's to take up, and A4-7 from wave 1 is still partial.
- **Process notes.** Four items have one skeptic who REFUTED the claim as a defect (A6-5, A6-17, A3-4 by REFUTE; A6-18 by DOC); the wave recorded CONFIRMED
  for all of them and arbitrated none. The reasoning is in each entry, and the owner may weigh it differently (for A6-5 the writer's recommendation keeps the
  retry the REFUTE skeptic defends). A6-5's and A3-4's REFUTE skeptics each raised a second path that was reasoned and not executed (a 0x3c body; a lease
  plus a commit past the head). Severities in the table are the wave's recorded ones; where the skeptics ranged (A3-6, A3-8) the entry says so.

---

## Wave 3 (A5)

Wave 3 (W3) ran pass A5: silent degradation, a state in which the relay keeps running and has stopped providing a guarantee, and whether an operator could tell. It examined the tree at commit `cf85790`; its full record is [../passes/silent-degradation.md](../passes/silent-degradation.md), which holds the ledger of 136 rows, every candidate with its verdicts and the eight fixes. **The wave held 16 entries: 15 items held because the change they need touches a held-list item, and A5-21, whose fix was rejected after a rework. On 2026-11-24 the owner took the recommended answer of all 16 and asked for the fixes: 14 are applied (15 commits) and 2 are not (A5-26 REJECTED by its fix-skeptic, A5-12 HOLD) and stay open for the owner.** *Update 2026-11-30: A5-26 is applied (`decd27c`, third attempt) and A5-12 is applied in part (`5d8b7ea`, `cc86082`; the entry stays open for the two parts that need an owner's number and a design); see the "Update 2026-11-30" bullet of each entry.* The text of each entry, from its claim to its "Fix written out", is as the wave wrote it at `cf85790` and is not revised; the "Owner's answer" line of each entry now says what was applied or why not, and the record of the 17 outcomes (checks, exported API added, log forms, what was not done) is section 11 of [../passes/silent-degradation.md](../passes/silent-degradation.md). The commits were applied one entry at a time on `main`, now at `54c8518`, and the fix outcomes are reported from the driving session's fixers and fix-skeptics; I re-ran none of them. Eight other items were fixed by the wave (A5-19, A5-4, A5-27, A5-14, A5-16, A5-15, A5-20 and A5-7, one commit each, each FIXED-VERIFIED by its fix-skeptic, reported) and three were refuted; they are in the pass record, not in this ledger.

Of the 16, 15 are CONFIRMED and one, A5-11, is PLAUSIBLE only: its second skeptic reproduced every mechanical part and could not show that a guarantee stopped, so the entry says so and recommends the smallest part. A5-22 was arbitrated (REFUTE CONFIRMED, REPRODUCE REFUTED, the arbiter CONFIRMED at low). The semantic flag of all 15 held items is yes in the lenses' classification; A5-21 was classed not semantic and is held because its fix was rejected and the redesign needs an exported accessor.

**Labels** follow waves 1 and 2. *Verified* means read at the cited lines, or run, by the named party of this wave; *reported* is a document or a run not repeated by me; *inferred* names what it rests on. I re-ran nothing for this ledger. Line numbers are as the lenses and skeptics cited them at `cf85790`; eight fixes landed after it in `client/`, `cmd/quill-relayd/`, `internal/config/`, `internal/keys/` and `server/`, and 15 more commits after the owner's answers (also in `ship/`, `internal/wire/` and `internal/streams/`), so re-read a line before relying on one. Every "Fix written out" below is a design, not a patch, as the wave left it: none was built, except for A5-21 whose rejected build is described. What was built afterwards is in the answer lines and in section 11 of the pass record, and it differs from the written-out designs in places the answer lines name.

**Protected decisions in this wave.** Evidence against decisions 2, 3, 12, 18, 19, 25 or 27 is reported and never acted on. **No entry argues against any of them.** Decision 3 (one merged log per topic) is named once, by A5-9, as the ruling (through A1-44) that keeps per-stream marks out of `Stat`; the recommended answer for A5-9 stays inside it. Decisions that the recommended answers would amend or touch: 14, 41, 42, 44, 50, 56 (used as written, to add members), 58, 66, 69, 71, 72, 79, 83, 93, the numbered guarantees G5 and G6 (made true, not reworded), and the text of `docs/design/scope.md` on what `Stat` holds; **amended in words: 44, 50, 58, 79 and 93; decision 42 is kept as written**. None is on the protected list. As applied on 2026-11-24, the commits amended in words decisions 11, 14, 41, 42, 44, 50, 58, 66, 71, 72, 77, 79, 83 and 93: 58 was amended too, by A5-2 on its third attempt as the entry recommends, decision 42 was amended after all (its rule, a warning and exit 0, is unchanged; the amendment says it is now visible), and decision 77, which no entry names, was amended by A5-5 (it lists the new members). Decisions 2, 3, 12, 18, 19, 25 and 27 were untouched by every commit (reported by each fix-skeptic from the diff).

### Summary of wave 3

"Skeptics" is each skeptic's severity, REFUTE first. "Final" is the final verdict. Every item below is class `new`.

| Id | Title | Kind | Skeptics (severity) | Final | Why held | Answer |
|---|---|---|---|---|---|---|
| A5-1 | A relay restored from backup is repaired only for shippers that start afterwards; a running shipper turns the lost range into a recorded gap and never ships it | bug | medium, medium | CONFIRMED | the fix changes what a running shipper does and prints (a check that runs after start, a Warn, a counter) and amends decision 93, which says "at shipper start" | taken 2026-11-24; applied in 3dfa15d |
| A5-2 | The record-at-mark check cannot run when the relay's record at the mark is gone, and the shipper says nothing | degradation | medium, medium | CONFIRMED | the fix is a Warn at start (a log line, not itself semantic), but the version that does not warn after a legitimate reset needs `Resets` on the exported `client.StreamState`, a small exported API addition; the durable check value that would remove the blind spot is a checkpoint format change (decision 58). | taken 2026-11-24; applied in 54c8518 |
| A5-3 | A topic whose flushes fail or whose disk is full looks healthy in the stat verb and the SIGUSR1 dump | degradation | medium, medium | CONFIRMED | every part of the fix changes a wire body, the verb's output or the dump line. | taken 2026-11-24; applied in a57df31 |
| A5-5 | A consumer released by consumer_ttl still looks protected, leased and behind in every relay output | degradation | low, low | CONFIRMED | the markers are a wire entry change (`ConsumerInfo`), the CLI line changes, and the stat answer and dump gain fields. | taken 2026-11-24; applied in dab3231 |
| A5-6 | A producer never says why it is not being acknowledged: 5xx, 503 reopening and 429 are retried with no text, no log and no accessor | degradation | low, low | CONFIRMED | the fix changes the text of errors that the `append` command prints, and decision 50's wording; the accessor alternatives would be an exported API. | taken 2026-11-24; applied in 4be67ca |
| A5-8 | Evictions and expiries are not visible to the daemon's operator; expiry leaves no trace at all | degradation | low, low | CONFIRMED | the dump line and the wire stat gain fields, and the log gains lines (the lens classed the log part non-semantic and the wire part semantic). | taken 2026-11-24; applied in eae7a09 |
| A5-9 | A relay operator has no signal for stream gaps or a shipper stopped by rewind | degradation | low, low | CONFIRMED | a new field on the exported `TopicStat`, a new dump attribute and a new log line. | taken 2026-11-24; applied in b0e8cf7 |
| A5-10 | SIGUSR1 prints nothing at log_level warn or error | degradation | low, low | CONFIRMED | the fix changes the output of a documented signal (a line written where none was) and touches decision 79. | taken 2026-11-24; applied in 402408f |
| A5-11 | A log that fails and reopens in a loop is visible only in the relay's log and its dump, never to a remote operator, and the dump prints zeros for an absent log | degradation | low, low | PLAUSIBLE | the dump half is a log-line change; the remote half adds members to `StatResponse` and to the `stat` output | taken 2026-11-24; applied in d7a42b0 |
| A5-12 | A relay key rotation has no progress or damage signal on the relay | degradation | low, low | CONFIRMED | the serving and reloaded lines gain an attribute, the dump gains state, and a count would add to the exported `Stat`. | taken 2026-11-24; NOT applied (HOLD: no documented minimum); applied in part 2026-11-30 in `5d8b7ea` and `cc86082`; open for the elapsed-time Warn and the count |
| A5-17 | The running relay exposes no record of what its last reload applied; a failed access-file reload keeps the old rules and nothing later says so | degradation | low, low | CONFIRMED | a new field on the exported `Stat` and new dump lines; the `topics=` fix alone is a log value. | taken 2026-11-24; applied in c2322a8 and 55e258b |
| A5-18 | A checkpoint that has stopped being written is log-only; shutdown reports it with exit 0 | degradation | low, low | CONFIRMED | a field on the exported `TopicStat`, a dump attribute, and (for the exit code) a reversal of decision 42, whose test pins the warning. | taken 2026-11-24; applied in 0ae4fd8 |
| A5-21 | A relay that starts with no bindings file says nothing about it | degradation | low, low | CONFIRMED | fix rejected after one rework; the redesign needs an exported accessor on `server.Keys` | taken 2026-11-24; applied in 1961eba |
| A5-22 | `enrol` tells the client to get a new token after a budget 503, though the token was not touched | degradation | low, low; arbiter low | CONFIRMED (arbiter, after a split) | the fix changes the text of `enrol` and, for the first option, the client's behaviour on a 503; the CLI output is on the held list. | taken 2026-11-24; applied in 1b6b334 |
| A5-25 | A hole that appears while the relay runs is served as 416 but missing from `stat` and the dump until a restart | degradation | low, low | CONFIRMED | the fix changes `stat` content or the dump, or the log line, all output. | taken 2026-11-24; applied in cf5cae1 |
| A5-26 | A slow disk on one topic has no signal of its own and surfaces as 429 principal_busy on the same principal's other topics | degradation | low, low | CONFIRMED | a per-topic figure on the exported `TopicStat` and the dump, and a log attribute; the limit itself is G9 and is not to change. | taken 2026-11-24; NOT applied (fix REJECTED: Stat blocks on a stalled disk); applied 2026-11-30 in `decd27c` |

Severity notes. A5-1, A5-2 and A5-3 are medium by both skeptics; the other 13 entries are low. A5-1 and A5-2 lose records that the edge still holds, silently; the rest are visibility. The owner may rate them on the deployment: a relay with one operator who reads the log at info sees much that a relay at `log_level` warn does not (A5-10).

**One change for several entries.** A5-3, A5-5, A5-8, A5-9, A5-11, A5-18 and A5-26 (and the unlogged counters the fixes left: the A5-19 drop count, quill's `Stats.Dropped` and `DiskFull`, an `auth_timeout` counter) all ask for fields on the same three surfaces: the exported `TopicStat`, the dump's topic line (`logState`) and the stat answer (`StatResponse`, which decision 56 allows to grow because a client ignores members it does not know). Recommended: take them as one commit per surface in this order (the `TopicStat` and dump fields first, which need no wire change; then the optional `StatResponse` members and the `stat` verb lines, printed only when set; then the documents), so that the owner approves one shape and the CLI output of A6-11's text pins changes once. Each entry below says what it adds; approving them separately works too. As applied (2026-11-24) each entry was its own commit, in the order A5-3, A5-5, A5-8, A5-9, A5-18, A5-11, A5-25, each adding its optional wire members, dump attributes and CLI lines in the shape the first of them set; A5-26, the seventh of the shared set, was not applied on 2026-11-24, so the dump then had no per-topic Sync figures; it was applied on 2026-11-30 in `decd27c`, and the dump has them (`in_flight`, `sync_wait`, `locked_figures`).

---

### A5-1 A relay restored from backup is repaired only for shippers that start afterwards; a running shipper turns the lost range into a recorded gap and never ships it

- **Claim.** A shipper already running when the relay is restored from an older backup never ships again what the relay lost. Its next batch lands above the restored mark, the relay records the missing range as a stream gap, the records the edge still holds are never stored centrally, and nothing says the relay lost them (the shipper's own Stat.Gaps stays 0).
- **Grounds.** Reported (REFUTE, which wrote a test in a scratch copy, and REPRODUCE, which ran the real binaries; both CONFIRMED, medium). Edge head 130 acknowledged, the relay root swapped for a copy at mark 110, the shipper left running, five more records written: the relay's `streams` verb says `mark 135 at 115 ... gaps 1 ... gap 111-130`, `stat` says `records 115` against an edge head of 135, central holds edge sequences 1..110 and 131..135, and the edge segment still holds 111..130; restarting the shipper afterwards does not repair it (the mark is now above the records). The only signal is one shipper line at INFO, `the relay recorded a gap in the stream sequences=20 before=131`, rate-limited to one a minute; the shipper's own `Stat.Gaps` stays 0 and the relay logs nothing. Control run: `TestARelayRestoredFromABackupGetsWhatTheEdgeStillHolds` passes because it restores before the shipper starts. Reported, from the lens and both skeptics: `ship/ship.go` calls `check()` once at the top of `Run`, and `rewound()` (the only place `resendFrom = HWM+1` is set) is reached only from it; the ack loop compares only `ack.HWM > head` and, for `ack.Gap > 0`, calls `relayGap`, a log line. Lines are as cited at `cf85790`, not re-read.
- **Disposition.** Held because the fix changes what a running shipper does and prints (a check that runs after start, a Warn, a counter) and amends decision 93, which says "at shipper start". It is a shipper behaviour and output change, no wire change. Touched held-list item: shipper behaviour and output; decision 93 wording.
- **Recommended answer.** Yes, in three parts, in this order. (1) Documentation, which needs no decision beyond yes: the restore section of the user guide says to stop every shipper before the relay is restored, as the downgrade note already does. (2) The shipper re-runs the `rewound()` check before it sends the next batch whenever the last send needed a retry (the relay was unreachable, so it may have been restored) and when it wakes from idle (one small `GET` of the stream state per idle-to-active transition), and takes the same action as at start. (3) When an ack carries `Gap > 0` for a batch that began at the shipper's own contiguous offset (the edge deleted nothing, so the relay lost the range), log at Warn, not Info, that the relay holds less than this shipper shipped and the edge may still hold the range, and count it in `Stat.Gaps`. Confidence: high on (1) and (3); medium on (2), whose two triggers are inferred from the lens's sketch: a restore that happens while the shipper is neither retrying nor idle (the relay restarted between two batches with no failed request) is not caught by either trigger, and the only cure for that is a state check before every batch, which costs a request per batch. Runner-up: (1) and (3) only. It lost because the loss is silent until someone reads a Warn, and the repair is then manual (a reset to the old mark, then a restart). Third: leave it, on the reading that decision 93 names start; it lost because the restore section's own promise ("repaired from the edge") is false for the normal case, a running shipper.
- **Fix written out.** (1) `docs/userguide.md`, restore section: one sentence, stop every shipper first (copy the downgrade note's wording). (2) `ship/ship.go`: factor the body of `check()` that `Run` calls at start so that the send loop can call it again; call it after a send that returned after at least one retry and when the loop leaves its idle wait; if `rewound()` finds the relay's mark plus one below the consumer's offset, take the consumer back and set `resendFrom` exactly as the start path does (before committing past the batch). (3) `ship/ship.go`, the `ack.Gap > 0` branch: when the batch's first sequence equals the shipper's contiguous offset, `Warn` with the range and the words above and increment `Stat.Gaps`; leave the Info line for the edge-deletion case. Tests: in `ship`, a test that runs the shipper through a restore (shipper kept running, root swapped to a copy at mark 110, relay restarted, five more records written) and asserts central ends with 1..135 once each and the relay's stream has no gap; it fails today (central lacks 111..130 and the stream has `gap 111-130`). A second test: an ack with a gap over a batch that began at the contiguous offset logs one Warn and counts. Existing test `TestARelayRestoredFromABackupGetsWhatTheEdgeStillHolds` must still pass. Docs: `docs/userguide.md` (the restore section, the shipper log lines), the "Changes" text of decision 93. Unexecuted: nothing of this was built; the second trigger's cost was not measured.
- **Decisions touched.** 93 (amended: "at shipper start" becomes "at start, after a retry and on waking from idle"); guarantee G5 and the `restore-repair` row are the text the fix makes true; decision 9 (rewind by head at start and on every ack) is unchanged. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 3dfa15d (fix(ship): look at the relay's mark again after a send that was retried and on waking from idle, and ship again from it, and say in a Warn and count in Stat.Gaps a gap over records this shipper shipped, so a shipper that runs through a restore of the relay repairs it where it can and says so where it cannot (A5-1)), fix-skeptic FIXED-VERIFIED. Decision 93 amended in words ("at start" became "at start, after a send that was retried and on waking from idle"). Reworked: no.

### A5-2 The record-at-mark check cannot run when the relay's record at the mark is gone, and the shipper says nothing

- **Claim.** When the relay's own caps or retention have deleted the stream's last stored record, the streams answer carries no last_sum, the shipper skips the content compare without a log line, and a restored or diverged edge log whose head is at or above the mark is shipped silently; its records at or below the mark are dropped as duplicates.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, medium). When the relay's own caps or retention have deleted the stream's last stored record, the streams answer carries no `last_sum`, so the shipper skips the content compare. The REPRODUCE run restored an edge log whose head was at or above the mark and got: stdout empty, stderr one line (`level=INFO msg=starting`), exit status 0 on SIGTERM, nothing in the relay log about a missed compare or dropped duplicates; the control (the same restore with the sum present) gave `level=ERROR msg="the edge log was rewound; nothing is shipped until an explicit reset"` and exit 3. The only trace is `duplicates` in the shipper's hourly progress line, which is also non-zero after harmless crash resends. Decision 58 lists "a relay whose record at the mark has already been deleted by its own retention" as what remains; the lens's point is that an edge quiet for longer than the relay's retention (default 24 h, reported) makes the state ordinary. The silence at start and the idle-edge frequency are recorded nowhere else (inferred from the triage's search).
- **Disposition.** Held because the fix is a Warn at start (a log line, not itself semantic), but the version that does not warn after a legitimate reset needs `Resets` on the exported `client.StreamState`, a small exported API addition; the durable check value that would remove the blind spot is a checkpoint format change (decision 58). Touched held-list item: an exported API addition (`client.StreamState`); the checkpoint format (for the durable value).
- **Recommended answer.** Yes to the Warn and to the additive `Resets` field; no to the durable check value now. In `Shipper.rewound`, when the stream is known, its mark is above zero, there is no sum and the edge head is at or above the mark, log one Warn at start: the relay's record at the mark is not available (deleted by its retention, or the stream was reset), so a restored edge log cannot be told from an intact one. Warn only when `Resets` is zero, or the last reset is not newer than the mark, so a legitimate reset does not make it fire. Confidence: high that the Warn is right; medium on the `Resets` condition, which is inferred from the streams answer carrying a reset count (`client/stream.go`, as cited). Runner-up: the Warn alone, unconditional; it lost because it would fire at every start after a reset. Third: a durable check value in the stream table (checkpoint version 3); it lost for now because it is a format change for a state the Warn already makes visible, and it can follow if the owner wants the check to be complete rather than announced.
- **Fix written out.** `ship/ship.go` (`rewound`, next to the existing compare): the else branch described above, once per start. `client/stream.go`: `StreamState` gains `Resets int` filled from the streams answer it already decodes (no wire change). Tests: `ship`, a relay whose last record at the mark is deleted by retention and an edge restored to a head above the mark, asserting one Warn at start and the exit status unchanged; a case with `Resets > 0` asserting none; a case with the sum present asserting the existing compare. Docs: `docs/userguide.md` (the shipper log lines; the restore section says what the Warn means), the "what remains" list of decision 58, `docs/audits/reference/untestable-without-x.md` (the row on two histories at the mark: the shipper now says so).
- **Decisions touched.** 58 (its "what remains" list gains: the shipper says so at start); guarantee G6 ("rewind is never silent") is not reworded, since the Warn is what makes the exception visible. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24. Applied in 54c8518 (fix(ship): say in one Warn at start that the relay's record at the mark is not available when it has none to compare, and give client.StreamState the stream's reset count so a reset mark is left out, so a restored edge log that cannot be told from an intact one is no longer shipped without a line (A5-2)), fix-skeptic FIXED-VERIFIED on the third attempt after two documentation rejections. Decision 58 amended in words (its "what remains" list says the shipper now says so at start, with an amendment marker on its row); the row of `docs/audits/reference/untestable-without-x.md` on two histories at the mark, `docs/protocol.md`, `docs/executive-summary.md` and `docs/userguide.md` say it too. The one exported name added is `client.StreamState.Resets`, additive. The Warn's code condition is `Resets == 0` only, narrower than the entry's "zero or last reset not newer than the mark" (a last reset is a time, not a sequence). The entry's "no" was respected: no durable check value, no checkpoint format change. Reworked: yes, twice, documents only.

### A5-3 A topic whose flushes fail or whose disk is full looks healthy in the stat verb and the SIGUSR1 dump

- **Claim.** A topic whose flushes fail without failing the log, or whose disk is below MinFreeBytes, answers every append 500 storage while `quill-relay stat` and the SIGUSR1 state line show an ordinary healthy topic. quill exposes FlushFailing, BufferedRecords, LastFlushOK and DiskFull for exactly this, and the daemon surfaces none of them.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, medium). With the topic's disk full, every append is answered 500 `storage` while the `stat` verb prints `head 6 / first 1 / records 6 / bytes 246 / segments 1` and the SIGUSR1 topic line prints an ordinary `reopening=false reopens=0 dedup_incomplete=false resets=0`; only the relay's log carries the cause (one Warn from quill that free space is below `MinFreeBytes`, then a `kind=storage` refusal line per minute with `no space left on device`). The dump's `refusals=map[storage:28]` rises but is global and names no cause. quill's `FlushFailing`, `BufferedRecords`, `LastFlushOK` and `DiskFull` exist for this and the daemon surfaces none of them (reported from the lens and the sketches; `internal/wire/control.go:91-99` and `server/read.go` `handleStat`, as cited at `cf85790`). An embedder can read them from `Server.Stat()`.
- **Disposition.** Held because every part of the fix changes a wire body, the verb's output or the dump line. Touched held-list item: the wire (`StatResponse`); CLI output (`stat`); the SIGUSR1 line.
- **Recommended answer.** Yes, all of it, as one change shared with A5-5, A5-8, A5-11, A5-18 and A5-26 (see the note at the end of this wave's entries). Add `flush_failing`, `buffered_records`, `disk_full` and `last_flush_ok` to the topic line of the dump (always printed there, since the dump is read by people) and, as optional members that are omitted when false or zero, to `StatResponse`; `quill-relay stat` prints a `disk full` or `flush failing` line only when set, so a script that parses today's lines keeps working. Decision 56 says a client ignores members it does not know, so an older client reads the answer unchanged (reported, from decision 56's text). Confidence: high. Runner-up: no format change, a Warn repeated once per interval from the checkpointer while `DiskFull` or `FlushFailing` holds, which gives a log-reading operator a repeating line; it lost because the remote operator is the one the finding is about, but it can be done in addition. Third: only document that `stat` and the dump do not show storage failure; it lost because the signal exists in quill and costs a few fields.
- **Fix written out.** `internal/wire/control.go`: `StatResponse` members as above, `omitempty`; `server/read.go` `handleStat`: fill them from the `log.Stat()` value the handler already has; `cmd/quill-relay/main.go` `writeStats`: the conditional lines; `cmd/quill-relayd/main.go` `logState`: the four attributes on the topic line (they come from the topic's `Log` and need no new plumbing); `docs/protocol.md` (the stat answer table and a "Changes" row), `docs/reference.md`, `docs/userguide.md` (Looking at it). Tests: a server test with a failing flush and a `DiskFull` log asserting the fields on the wire; a golden for the answer with the new members and a decode test that an answer without them still decodes; the CLI output test of A6-11 gains the conditional lines. If an A6-2 member-name pin covers `StatResponse`, it changes (whether it does was not re-read). Unexecuted: not built.
- **Decisions touched.** 56 (additive members, used as written); 79 (what the dump holds); `docs/design/scope.md` lines on what `Stat` holds (A1-44). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in a57df31 (fix(server): say in stat and the SIGUSR1 dump that a topic's disk is full or its flushes fail, as optional stat members and dump attributes (A5-3)), fix-skeptic FIXED-VERIFIED. Decision 79 amended in words; decision 56 used as written. Reworked: no.

### A5-5 A consumer released by consumer_ttl still looks protected, leased and behind in every relay output

- **Claim.** After quill's consumer_ttl stops a consumer protecting segments, the relay keeps showing it as protected (consumers verb, lease answer, Consumer.Protected()), keeps counting deleted records in its lag, and keeps it leased if its holder is alive; the only signal is two one-shot log lines. The same happens to a live consumer that renews its lease but has not committed for ttl.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). After quill's `consumer_ttl` ended a consumer's protection and its segments were deleted, the `consumers` verb still printed `billing offset 1 lag 30 protected leased` while `stat` printed `head 30 / first 31 / records 0 / bytes 0`; `Consumer.Protected()` stayed true and `Lag()` 30; the dump had no consumer fields. The log carries a Warn `consumer is stale and no longer protects segments` at every prune pass (8 times in one run, not "one-shot" as the claim says), a Warn `deleted segment past a consumer's offset; it has lost records` naming the consumer once per deleted segment, and a `kind=gap` 416 refusal when the program reads. An embedder reads `StaleConsumers` and `Dropped` from `Server.Stat()`; the relay's own stat route and dump do not.
- **Disposition.** Held because the markers are a wire entry change (`ConsumerInfo`), the CLI line changes, and the stat answer and dump gain fields. Touched held-list item: the wire (`ConsumerInfo`, `StatResponse`); CLI output (`consumers`); the SIGUSR1 line.
- **Recommended answer.** Yes to markers, no to changing what `lag` means or what `protected` says. Add `behind_first` (the offset is below the log's first record while records exist) and `stale` (the consumer is protected, behind, and quill's stale check holds) to `wire.ConsumerInfo`, omitted when false, and print ` BEHIND-FIRST` and ` STALE` in the `consumers` line; carry quill's `StaleConsumers` and `Dropped` into the stat answer and the dump (the shared stat change). Keep `lag` as the documented `head + 1 - offset` (the protocol table says so) and `protected` as the stored flag, and say that in the guide. Confidence: high on the markers; medium that leaving `lag` alone is right, since a lag that includes deleted records is arguably untrue, but changing a documented definition is a larger decision than the finding needs (runner-up: clamp `lag` to records at or above `First`; it lost for that reason). Third: document only; it lost because the markers are two omitted-when-false fields.
- **Fix written out.** `server/lease.go` `handleConsumers` (where lag is computed): set the two members; `internal/wire/control.go` `ConsumerInfo`; `cmd/quill-relay/main.go` `consumerLine`; `cmd/quill-relayd/main.go` `logState` and `server` `TopicStat`/stat answer for the two counters (shared with A5-3); docs: `docs/protocol.md` consumers table, `docs/userguide.md` (what `protected` and `lag` mean after a release). Tests: a server test releasing a consumer by `consumer_ttl` (the test ledger's T17 and T19 are the nearest) asserting the markers; the CLI text pin of A6-11 gains the marks. Unexecuted: not built; whether the quill API gives the stale test without a second pass was not checked.
- **Decisions touched.** 11 (accepted: `consumer_ttl` releases protection; the markers make the release visible, nothing in it changes); 56 (additive members). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in dab3231 (fix(server): mark a consumer that consumer_ttl released or that fell below the log's first record, and name the stale consumers in stat and the SIGUSR1 dump, as optional members (A5-5)), fix-skeptic FIXED-VERIFIED. Decisions 11, 77 and 79 amended in words (77, the consumers route, is not one the entry names; it only lists the new members); decision 56 unchanged. Reworked: no.

### A5-6 A producer never says why it is not being acknowledged: 5xx, 503 reopening and 429 are retried with no text, no log and no accessor

- **Claim.** When the relay answers 500 storage, 503 reopening or 503 busy for as long as it likes, the direct client (Producer, and the append command built on it) retries silently and never reports the relay's answer: Sync returns the bare context error, Append returns ErrBackpressure, Close returns ErrUndelivered, and the append command's error ends in 'context canceled'.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). A stub relay answering 500 `storage`, 503 `reopening` or 503 `busy` for as long as it likes: the client logger captured nothing for the whole run; `Sync` returned `context deadline exceeded`; `Close` returned `records not acknowledged: 3 records of stream <id>, from sequence 1`; `Append` returned `relay client: buffer full and the relay is not acknowledging`; the `append` command printed nothing while running and, on interrupt, `... may or may not be stored: context canceled`, the same text as a network outage. `errors.As` for a `*StatusError` is false on both `Sync` and `Close`. The relay's own log names the cause, rate-limited, but a producer on a host without relay log access never sees it. The one answer the client does report is the unknown-version ack, which A6-5 made visible (`client/producer.go`, as cited).
- **Disposition.** Held because the fix changes the text of errors that the `append` command prints, and decision 50's wording; the accessor alternatives would be an exported API. Touched held-list item: CLI output and error text; decision 50 wording.
- **Recommended answer.** Yes, the smallest change, the A6-5 pattern: in `drain`'s default branch keep the last non-permanent `*StatusError` the way the unknown-version answer is kept, clear it when an ack arrives, and join it into what `Sync`, `Close` and the `append` command report (`... (the relay's last answer: relay: 500 storage: ...)`), wrapped with `%w` so `errors.As` finds the `*StatusError` and the context error is still found by `errors.Is`. No new exported name. Confidence: high. Runner-up: a `Producer.LastError()` accessor or an `Options.OnRetry`, which is an exported addition and lost on that ground; a rate-limited client Logger line per distinct status and code lost because most callers set no Logger.
- **Fix written out.** `client/producer.go` (the `drain` default branch where `p.unknown` is set for the unknown-version answer; `stopped()`; `Close` where `ErrUndelivered` is built); `cmd/quill-relay/main.go` only if its message is built from the error text rather than the error (it prints the joined text). Tests: a stub that answers 500 for ever: `Sync` and `Close` errors satisfy `errors.As(&StatusError)` and still `errors.Is(context.DeadlineExceeded)`; the stored answer is cleared by one successful ack; the `append` command's message names the status. Docs: `docs/userguide.md` (the error section), decision 50's text. Unexecuted: not built.
- **Decisions touched.** 50 (wording: "the status alone decides a retry" stays; the last answer is now reported, as A6-5 already did for the unknown version). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 4be67ca (fix(client): name the relay's last retried answer, a 5xx or a 429, in what Sync, Close and the append command report when a producer is not acknowledged, and forget it at an acknowledgement (A5-6)), fix-skeptic FIXED-VERIFIED. Decision 50 amended in words. Reworked: no.

### A5-8 Evictions and expiries are not visible to the daemon's operator; expiry leaves no trace at all

- **Claim.** A relay that forgets streams (TTL expiry, eviction, or a rebuild that evicts) gives its operator no way to learn how many, except one rate-limited log line for live evictions. Expired and Evicted live only in the in-process Server.Stat(); the SIGUSR1 dump, the stat verb and the wire stat omit them, and TTL expiry and rebuild-time eviction log nothing.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). Run 1 (four live evictions, six appends): exactly one log line, `level=WARN msg="a full stream table dropped its least recently used stream" principal=p1 kind=stream_evicted held_back=0 topic=events`, and a dump with no `evicted` or `expired` field. Run 2 (two streams expired at a checkpoint): no line at all; the dump's `streams=1` is the only trace and is the same as for a topic that never had more. In both runs a retry on the forgotten stream was acknowledged `accepted=1 duplicates=0` and the record appears twice in `read`, which is the documented exception to G2, with nothing in the daemon's output to correlate it with. `Expired` and `Evicted` exist in `TopicStat` (`server/server.go`, as cited) but are printed nowhere a daemon operator reads. The lens's enumerator notes that the counters live in the rebuilt table and so reset when a log is reopened (read, not run).
- **Disposition.** Held because the dump line and the wire stat gain fields, and the log gains lines (the lens classed the log part non-semantic and the wire part semantic). Touched held-list item: the SIGUSR1 line; the wire (optional part).
- **Recommended answer.** Yes to the log and dump parts now, and the wire members with the shared stat change. Add `evicted` and `expired` to the dump's topic line; one Warn when a checkpoint expires N > 0 streams (N and the oldest idle age, written outside the topic lock as the eviction line is; no budget needed, a checkpoint that expires something is rare); one summary line when a rebuild evicts. Say in the guide that the two counts are since the log was last opened. Confidence: high. Runner-up: the counters only, no log lines; it lost because the expiry is the case with no trace at all and a counter read later does not say when.
- **Fix written out.** `cmd/quill-relayd/main.go` `logState`: `"evicted", t.Evicted, "expired", t.Expired`; `server/topic.go` at the checkpoint call (have `Snapshot` return the number expired and the oldest age, or read the delta around the call) and `server/rebuild.go` after the fold; `docs/userguide.md` (Looking at it). Tests: a daemon-level or server-level test with a fake clock that expires two streams at a checkpoint and asserts the Warn once with N = 2, and a rebuild that evicts asserting the summary line. Unexecuted: not built.
- **Decisions touched.** 14 and 44 (decision 14 says the relay counts every stream it forgets; the counts become readable and carry the since-open caveat, nothing else changes). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in eae7a09 (fix(server): say how many streams the relay forgot and when, in the SIGUSR1 dump, stat as optional members, and one Warn at a checkpoint that expires and at a rebuild that evicts (A5-8)), fix-skeptic FIXED-VERIFIED. Decisions 14 and 44 amended in words; decision 79 was not amended by this commit. Reworked: no.

### A5-9 A relay operator has no signal for stream gaps or a shipper stopped by rewind

- **Claim.** A gap recorded in a stream (edge deletion, or the false gap of A5-1), and a shipper stopped on ErrRewound, leave no trace in the relay's log, Stat or SIGUSR1 dump. Only the stream's own principal can see the gap, through the streams verb; the relay shows a stale 'seen' time.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). After a 517-record gap `grep -ic gap the log file` printed 0 and the dump line was an ordinary one; the principal with read and consume only got `403 forbidden: not allowed` from `streams` and its `stat` shows no gap. During a rewound shipper's stop the relay log had no new line and the stalled stream's `seen` time stayed at its last ack. Only the edge's own key could see `gaps 1 ... gap 21-537`. G5 promises the gap is "reported at both ends"; the relay end is reachable only with the edge's key (reported; the triage records that A1-44 declined per-stream marks in `Stat` as against decisions 3 and 14).
- **Disposition.** Held because a new field on the exported `TopicStat`, a new dump attribute and a new log line. Touched held-list item: an exported API addition (`TopicStat`); the SIGUSR1 line; a log line.
- **Recommended answer.** Yes to a per-topic gap counter and a budgeted relay Warn when an append records a gap; no per-stream exposure in `Stat`; no relay-side signal for a rewind stop in this change. The counter is `TopicStat.Gaps` (additive), printed on the dump topic line. The Warn is `stream gap recorded` with topic, principal, range and address, under the existing refusal budget (one a minute per principal, with `held_back`), written outside the topic lock. Whether the line names the stream ID is the owner's to say: A1-44 kept per-stream marks out of `Stat` (decisions 3 and 14), not out of the log (inferred; whether the eviction line names the stream was not read); the line without the stream ID is the variant that cannot be read as against that ruling. A stopped shipper stays visible only at the edge and through the stale `seen` time; a "stream idle" signal on the relay is a different mechanism and is not recommended here. Confidence: medium-high on the counter and line; the rewind half is left open on purpose.
- **Fix written out.** `server/topic.go` `store()` where `Advance` returns `gap > 0` (cited as about line 232): count and `t.s.notice(principal, "stream_gap", ...)`; `server/server.go` `TopicStat.Gaps`; `cmd/quill-relayd/main.go` `logState`; `docs/userguide.md`. Tests: an append that records a gap yields one line and the counter, a second in the minute only `held_back`; a gap-free append yields none. Unexecuted: not built.
- **Decisions touched.** 3 (on the protected list: nothing here argues against it; the per-stream exposure is left out so that no evidence against it is raised), 14 and 44 (A1-44's ruling that per-stream marks stay out of `Stat` is observed, not changed). The numbered guarantee G5 ("reported at both ends") is the text the fix makes true at the relay end. Decision 3 is the only protected decision named.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in b0e8cf7 (fix(server): count the gaps appends record in stat and the SIGUSR1 dump, and log one Warn when an append records one, without the stream (A5-9)), fix-skeptic FIXED-VERIFIED. Decision 14 amended in words and decision 44 given a pointer; decision 3 untouched. Reworked: no.

### A5-10 SIGUSR1 prints nothing at log_level warn or error

- **Claim.** The state dump is written at Info, so with log_level warn or error SIGUSR1 produces no output at all, though the documentation presents it as the way to see connections, refusals and each topic.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). At `log_level` warn or error, after `kill -USR1` the relay's stderr gained 0 lines and no "suppressed" note; with three connections refused at the connection limit the operator saw nothing from SIGUSR1 and nothing in the log. At info the same signal printed `level=INFO msg=state connections=0 connections_refused=3 refusals=map[]` and one `msg=state topic=...` line per topic. Per-request refusals are still logged at Warn, so only the dump is hidden; `connections_refused` and the per-topic `reopens` appear nowhere else (REFUTE). The documents present the signal unconditionally (`docs/reference.md` and `docs/userguide.md`, "Log the relay's state", as cited), while qualifying other behaviour by level.
- **Disposition.** Held because the fix changes the output of a documented signal (a line written where none was) and touches decision 79. Touched held-list item: SIGUSR1 output; decision 79 wording.
- **Recommended answer.** Yes: the dump is always written, at the lowest level the handler enables. In `logState`, find the first of Info, Warn, Error for which the logger is enabled and write the same attributes at it. At `log_level` info nothing changes; at warn and error the signal now does what the document says. Confidence: high on the behaviour; medium on the mechanism, which is inferred (a level loop over `Handler().Enabled`; writing at a fixed Error would put the dump into alerting). Runner-up: document that the dump is written at Info and is suppressed below it; it lost because an operator who sends the signal cannot tell "nothing to report" from "suppressed". Third: log one line saying the dump was suppressed; it needs the same level machinery and says less.
- **Fix written out.** `cmd/quill-relayd/main.go` `logState` (cited at lines 347-353): the level selection; `docs/reference.md` and `docs/userguide.md` say the dump is written at the lowest enabled level. Test: a daemon test at `log_level` error that sends SIGUSR1 and sees the state lines, and one at info that sees them at Info. Unexecuted: not built.
- **Decisions touched.** 79 ("SIGUSR1 logs the state": made true at every level). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 402408f (fix(quill-relayd): write the SIGUSR1 state at the lowest level the log keeps, so it shows at log_level warn and error (A5-10)), fix-skeptic FIXED-VERIFIED. Decision 79 amended in words. Reworked: no.

### A5-11 A log that fails and reopens in a loop is visible only in the relay's log and its dump, never to a remote operator, and the dump prints zeros for an absent log (PLAUSIBLE only)

- **Claim.** A topic whose log fails, reopens and fails again leaves each client with a one-second 503 and no lasting error; the stat verb reports a normal topic; the only record is the log pair 'topic log failed; reopening' / 'topic log reopened' and the Reopens counter, which exists only in the SIGUSR1 dump and in-process Stat. While a reopen is in progress the dump prints head=0 first=0 bytes=0 beside reopening=true.
- **Grounds.** PLAUSIBLE, not CONFIRMED: REFUTE said CONFIRMED (low) and REPRODUCE said PLAUSIBLE (low), so the final verdict is PLAUSIBLE. REPRODUCE reproduced every mechanical part and could not show that a guarantee stopped being provided: G1, G2 and G3 held through every flap. Verified by REPRODUCE (reported here): three flaps (the topic's lock file removed, an append after each) each returned `1 records appended`, `stat` afterwards read `head 6 ... records 6` with none lost or doubled, the relay log held three `topic log failed; reopening` and `topic log reopened` pairs, and the dump read `reopening=false reopens=3`, so the remote `stat` shows nothing of the repetition. A stuck reopen (the lock file replaced by a directory) printed `head=0 first=0 bytes=0 ... reopening=true reopens=4` in the dump while the log held 6 records (zero standing in for absent), and the remote `stat` answered `503 reopening` exit 1, which is loud. The stat handler answers 503 while the log is absent, so `reopening` could never be seen on the wire and `reopens` is the field that matters (REPRODUCE).
- **Disposition.** Held because the dump half is a log-line change; the remote half adds members to `StatResponse` and to the `stat` output. Held as PLAUSIBLE: the state is real, but no guarantee was shown to stop. Touched held-list item: the wire (`StatResponse`); CLI output; the SIGUSR1 line.
- **Recommended answer.** Yes to both halves, but low priority and as part of the shared stat change. Dump: while `Reopening` is true print `reopening=true` and leave out `head`, `first` and `bytes` instead of printing the zero values of an absent log. Wire: `reopens` as an optional member of `StatResponse`, printed by `stat` when non-zero (not `reopening`, which the handler cannot answer). Confidence: medium, because the item is PLAUSIBLE: the finding is that a repeating failure is invisible to a remote operator, which is a visibility defect, not a broken guarantee. Runner-up: the dump half only; it lost because the remote half is cheap once the stat change of A5-3 is made.
- **Fix written out.** `cmd/quill-relayd/main.go` `logState` (cited at lines 347-353): the conditional attributes; `internal/wire/control.go` `StatResponse.Reopens`; `server/read.go` `handleStat` and `topic.stat()` (it fills `Reopens` in-process, per the REPRODUCE run); `cmd/quill-relay/main.go` `writeStats`. Tests: a server test that flaps a log twice and reads `reopens` on the wire; a logState test that a reopening topic prints no zero head. Unexecuted: not built.
- **Decisions touched.** 41 (the reopen mechanism; the counter becomes remote, the mechanism is unchanged); 56. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in d7a42b0 (fix(server): say in stat how many times a topic's log failed and was reopened, as an optional member, and leave head, first and bytes out of the SIGUSR1 line while the log is absent (A5-11)), fix-skeptic FIXED-VERIFIED. Decision 41 amended in words. Reworked: no.

### A5-12 A relay key rotation has no progress or damage signal on the relay

- **Claim.** The relay cannot tell the operator that a rotation is half done, that step 2 came too soon, or that clients are being locked out: the serving and reload lines omit the next key, a step 2 at any time after step 1 logs no warning, and failed pins are invisible at info.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). The default relay log after step 1 (the next key announced), step 2 (the switch) and an idle client's failure reads `serving ... key=<pin>`, `reloaded complete=true topics=1 key=<pin>` (step 1; the next key is not shown), `reloaded complete=true topics=1 key=<other pin>` (step 2, seven seconds later, no Warn) and nothing for the idle client's pin failure; the dump has no key or rotation field; the idle client got `the relay's key is not pinned: it showed <pin>`. At Debug only: `http: TLS handshake error from <loopback>:<port>: remote error: tls: bad certificate`, budgeted to one a minute, with no principal. The protocol makes step 2's safety depend on every client having made a request since step 1, and the relay sees every authenticated request but exposes no count (lens warrant, reported). A1-36 (fixed) already warns on a swap that was not announced as the next key.
- **Disposition.** Held because the serving and reloaded lines gain an attribute, the dump gains state, and a count would add to the exported `Stat`. Touched held-list item: log attributes; the SIGUSR1 line; an exported API addition (for the count).
- **Recommended answer.** Yes to the first two parts of the lens's low-cost version, no to the count for now. (1) `next_key=<pin|none>` on the `serving` and `reloaded` lines and the dump. (2) At a reload that completes step 2 (the pin changes to the announced next), always log a Warn that clients which made no request since the announcement will not accept the relay, and Warn with the elapsed time when it came sooner than the documented minimum. The count of unexpired keys not seen since the announcement is not recommended: it needs a per-key last-seen map in memory that is lost at a restart (so a relay restarted between the steps would report zero when many clients are behind: inferred), and an upper bound that includes retired and dead keys. Confidence: medium. Runner-up: the full design of the REFUTE and REPRODUCE sketches (the count in the dump and a Warn above zero); it lost for the restart behaviour. Third: the pin-failed handshake at Info under the budget; it lost because the relay sees only the TLS alert and no identity.
- **Fix written out.** `cmd/quill-relayd/main.go`: the `serving` and `reloaded` lines (cited at lines 284-292 for the unannounced-swap Warn this builds on) and `logState`; `docs/userguide.md` (the relay-key rotation section: how to read the two lines). Tests: the existing relay-key rotation test asserts `next_key` on both lines and the step-2 Warn. Unexecuted: not built.
- **Decisions touched.** 69 (relay key rotation: no change to the protocol; the operator guidance gains a line); A1-36 (its Warn is the neighbour). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24. NOT applied: HOLD. The recommended answer's Warn "when it came sooner than the documented minimum" refers to a minimum interval between the two steps of a key change that is documented nowhere in the tree, so applying it means choosing a value for a new operator-facing threshold and a rule for measuring elapsed time after a restart, which the entry does not authorise; the entry stays open for the owner. What the owner must settle first: (a) the minimum, as a documented number, and whether it is a constant or a configuration field (a field would change `docs/reference.md`); (b) how elapsed time is measured after a restart that finds `next_key` already in the file (a candidate: from process start, saying so in the line, or no elapsed-time Warn when the announcement time is unknown). With those two answered the change is small: one time next to `announced`, three attributes and two Warns (reported, the fixer; the value 24 hours is its inference and not verified).
- **Update 2026-11-30: applied in part; the entry stays open for the two parts not done.** On the owner's instruction of that day to take the recommendations and address the findings, the part of the recommended answer that needs no number was applied: `5d8b7ea` (fix(quill-relayd): say the next key on the serving and reloaded lines and in the SIGUSR1 dump, and warn at the step that completes a key change (A5-12)) and `cc86082` (test(quill-relayd): a reload between the two steps of a key change warns of nothing and still names the next key (A5-12)). `next_key=<pin|none>` is on the serving line, on every reloaded line and on the SIGUSR1 dump's keys line (verified: `grep -n next_key cmd/quill-relayd/main.go` shows the serving line at 213, the reload summary at 346 and the keys line of the dump at 479); at the reload that completes step 2 (the new key is the announced one) the relay logs exactly one Warn, that a client which made no request since the announcement will not accept the relay, whichever interval separated the steps; an unannounced swap keeps the A1-36 Warn, so a change of key gives one Warn, never two; `docs/userguide.md` ("Changing the relay's key") explains the lines; `logState` gained a third parameter (unexported). `5d8b7ea` is FIXED-VERIFIED by its fix-skeptic (reported), whose one gap, no test of a reload between the two steps, `cc86082` closed: `cc86082` was written by the driving session and checked by it against a mutant, **not re-checked by a skeptic**. **Not done, from the recommended answer:** (1) the Warn "when it came sooner than the documented minimum": no minimum is documented anywhere in the tree, and inventing the number was not authorised; (2) the count of clients behind (a restart empties a per-key map, so a relay restarted between the steps would report zero: the entry's own reason). The skeptic's live trace (reported; macOS loopback) shows the limit of the applied part: a restart straight onto the step-2 file with no reload in between gives no signal. What the owner must still settle is in "Decisions the owner should still make" at the end of the "Wave 4 (L2)" section.
- **Closed, 2026-11-30 (later that day; the owner's instruction to take the recommended answer of the open decisions A5-12, L2F-8 and L1-20).** The two parts not done are decided, both as recommended: **no elapsed-time Warn** (no minimum interval is set, so no number is invented and none is documented) and **no count of clients behind**. Nothing changes in the tree: the entry is closed as applied in part, the part being `5d8b7ea` and `cc86082`; the limit the skeptic's trace showed stands (a restart straight onto the step-2 file with no reload in between gives no signal). The entry is no longer open.

### A5-17 The running relay exposes no record of what its last reload applied; a failed access-file reload keeps the old rules and nothing later says so

- **Claim.** After a failed or partial reload the relay has no exposed state saying which access rules, limits or topics are in force or that the last reload failed; the only trace is the log lines written at the moment of the reload. A failed access-file reload keeps the previous, possibly more permissive, rules; the reloaded summary's topics= is the file's count, not the served count.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). After a failed access-file reload the log has `ERROR "reload: the access rules were not changed"` and `INFO "reloaded complete=false topics=2"`; after SIGUSR1 the dump has no rules, no limits and no time or result of the last reload; in the topics case the `reloaded` line said `topics=3` while the dump listed 2 topics; a revoked principal's append returned rc 0 (the old rules still in force). The ERROR is not hidden by any `log_level`; neither `Stat` nor the dump records the reload result. `-check` and a restart read the file fresh and do not report on a running relay. The accepted design (decisions 72 and 79) is that a failed reload keeps the old rules; the finding is that nothing later says so.
- **Disposition.** Held because a new field on the exported `Stat` and new dump lines; the `topics=` fix alone is a log value. Touched held-list item: an exported API addition (`server.Stat`); the SIGUSR1 line.
- **Recommended answer.** Yes, in two commits. First, regardless of the rest: the `reloaded` line's `topics=` becomes the served count (`len(s.Stat().Topics)` after the reload, or a value `Reload` returns), a log value only. Second: a small reload record in the server, per part (access rules, keys, topics and limits) the time of the last attempt, of the last success and the last error text, behind an atomic pointer, set by `reload()` in the daemon, exposed as `Stat.Reload` (additive) and printed by `logState` as one `state reload part=... applied_at=... last_attempt=... ok=... err=...` line per part, with the served topic names and the limits in force. Confidence: high on the first commit, medium on the shape of the second. It overlaps A5-21 (what the daemon may read of the relay's own bindings state): design them together so the daemon reads the relay's own state in both and keeps no mirror. Runner-up: the log value only; it lost because the finding is that the state is not pullable.
- **Fix written out.** `cmd/quill-relayd/main.go` (`reload()` at the cited lines 272-297 and `logState`), `server/server.go` (`Stat`, a `ReloadStat` type), `docs/reference.md` and `docs/userguide.md`. Tests: a daemon test with a failed access-file reload: the dump says which part failed, when and why, and `topics=` equals the served count when the file lists a topic the relay cannot serve. Unexecuted: not built.
- **Decisions touched.** 72 (a failed reload keeps the old rules: unchanged), 79. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in c2322a8 (fix(quill-relayd): count the topics served after a reload in the reloaded line, not the topics the file declares (A5-17)) and 55e258b (fix(server): keep a record of what the last reload did to each part, the topics served and the limits the relay runs on, and say it in stat and the SIGUSR1 dump before any topic is waited for (A5-17)), fix-skeptic FIXED-VERIFIED for both. Applied as the entry's two commits: the first (c2322a8) is the `topics=` value of the `reloaded` line, the second (55e258b) is the reload record in the server, read by stat and the dump. Both were reworked once; decisions 72 and 79 amended in words, by the second.

### A5-18 A checkpoint that has stopped being written is log-only; shutdown reports it with exit 0

- **Claim.** When checkpoints stop being written, the only signal is a WARN each interval; Stat, the stat verb and the SIGUSR1 dump carry no checkpoint age or failure, and a clean stop whose final checkpoint also fails exits 0.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). With checkpoint writes failing (the checkpoint's temporary file made unwritable) the only signal was `level=WARN msg="checkpoint not written" topic=events err="open <root>/.relay/events.checkpoint.tmp: permission denied"` once per `checkpoint_interval`; the dump line stayed an ordinary one and `stat` printed no age or failure; a stop whose final checkpoint also failed logged the Warn, then `stopped`, and exited 0. What a checkpoint holds beyond the log (last-used marks including duplicate-only activity, expiry progress, an unfollowed reset) is lost on a crash or restart while writes fail, and the guide promises that the checkpoint keeps it (reported; decisions 42 and 44 and A1-17 are the neighbours).
- **Disposition.** Held because a field on the exported `TopicStat`, a dump attribute, and (for the exit code) a reversal of decision 42, whose test pins the warning. Touched held-list item: an exported API addition (`TopicStat`); the SIGUSR1 line; an exit code; decision 42.
- **Recommended answer.** Yes to the dump and the age, no to changing the exit status; correct the wording of decision 44 and the guide instead. `TopicStat` gains `CheckpointAge` and `CheckpointFailing` (additive), printed as `checkpoint_age` and `checkpoint_failing` on the dump line (and in the stat answer with the shared change). The exit status of a stop stays 0: decision 42 says a checkpoint that cannot be written is a warning and a test pins it; changing it would make a full disk turn every stop into a failure that a supervisor may restart in a loop (inferred, not shown). The guide and decision 44 say that the bound they promise holds only while checkpoint writes succeed, and name the `checkpoint not written` Warn as the signal. Confidence: medium-high. Runner-up: `Close` returns the checkpoint error so the daemon exits 1; it lost because it reverses decision 42 for a state the age now makes visible. Third: document only; it lost because the age is two fields.
- **Fix written out.** `server/topic.go`: `lastCheckpoint` and `ckErr` set under the checkpoint mutex in `checkpointNow` and `close()`; `server/server.go` `TopicStat` and its fill; `cmd/quill-relayd/main.go` `logState`; `docs/userguide.md` and the text of decision 44. Tests: a topic whose checkpoint write fails shows `checkpoint_failing=true` and a growing age on the dump; the existing test that pins the warning is unchanged. Unexecuted: not built.
- **Decisions touched.** 42 (kept: a warning), 44 (wording: the bound holds while writes succeed); A1-17. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 0ae4fd8 (fix(server): say in stat and the SIGUSR1 dump that a topic's checkpoint cannot be written and how old it is, as optional stat members and dump attributes (A5-18)), fix-skeptic FIXED-VERIFIED. Decisions 42 and 44 amended in words (42: it stays a warning and a stop still exits 0, and the state is now visible; 44: the bound holds while checkpoint writes succeed). Reworked: no.

### A5-21 A relay that starts with no bindings file says nothing about it (fix rejected)

- **Claim.** A relay started on a root with no bindings file (lost volume, wrong root after a restart) logs no note that no key is bound, and every enrolled client gets a permanent 401; the only trace is one budgeted refusal line a minute.
- **Grounds.** REJECTED after one rework; the fix is not on `main` (the reported commit of the rework is not an ancestor of HEAD). The fixer's change (reported): log-only, in `cmd/quill-relayd`, with one accessor `(*keys.Store).Found` under `internal/keys`: counts (`bound_keys`, `pending_tokens`) from a single `keys.Store` opened once at start on the root in force and passed to `reload`; an Info `no bindings file found: nobody is enrolled; expected on a first start, but for a relay whose clients were enrolled it means the wrong root or a lost volume, and each of those clients is refused with 401 until it is enrolled again` when the file has never been seen; a Warn `the bindings cannot be read: every request is answered 503 until they can` with the error when the file was read before and is gone; `bound_keys` and `pending_tokens` on the `serving` and `reloaded` lines. The first attempt failed its skeptic (a reload could open or create something in a changed root, and a file lost after it was read was reported as "nobody is enrolled / 401"); the rework fixed both. The skeptic of the rework passed three checks (red without the fix, behaviour preserved, no new gap) and failed two: root cause and a real request. Reported from its real run: start empty, enrol while running, append succeeds, remove the bindings file, append answers `503` (`the file that was read before is gone`), then SIGHUP logs `no bindings file found ... refused with 401` and `reloaded ... bound_keys=0 pending_tokens=0`, a false statement about what clients get. Cause (the fixer's own flagged edge, confirmed): the daemon's counting store is a second reader beside the relay's own, and its "seen" flag is set only by its own loads, so a file created and deleted between two of its observations reads as "never existed" while the relay answers 503.
- **Disposition.** Held because the fix was rejected by its skeptic, and the design that works needs an exported accessor on `server.Keys` (the fixer's notes: `server.Keys` exposes no store, and an exported accessor would be a hold). Touched held-list item: an exported API addition (`server.Keys`); log lines and attributes.
- **Recommended answer.** Yes to a redesign in which the daemon reads the relay's own bindings state instead of keeping a mirror: add one read-only exported method to `server.Keys` that reports whether the file was found, the counts and the unreadable error, from the store the relay itself authenticates against, and build the same log forms on it. Confidence: medium. The rejected design is right about the log forms (Info for a first start, which is legitimate and must not alarm; Warn for unreadable, where a guarantee has stopped), and wrong only in where the state comes from; the skeptic's note 2 says the same (read the relay's own store state, keep no mirror). Runner-up: log the same lines from inside the `server` package at `OpenKeys` and at reload, which adds no exported name but needs a logger there (whether `OpenKeys` receives one was not read); it lost on the unknown, and wins if there is a logger. Design it together with A5-17, which wants the same reload state. Third: keep the rejected change with the one edge named in the guide; it lost because the false statement is the exact thing the finding is about.
- **Fix written out.** `server/keys.go` (the accessor and its doc comment), `internal/keys/store.go` (`Found`, with a test of its own: the rejected change had none), `cmd/quill-relayd/main.go` (the lines, the counts on `serving` and `reloaded`; no second store, no change of root at reload), `docs/userguide.md` (the paragraph the rejected commit added says the lost-after-read case answers 503; it must be true for a file the relay itself saw). Tests, in addition to the rejected change's four (a start with and without a bindings file, a reload after the root was edited, a reload after the file was lost): the sequence start empty, enrol, lose the file, SIGHUP must say 503 and not 401 (red on the rejected change). Docs touched also: the `docs/design/decisions.md` text of decision 66 only if its wording says what a start without the file means. Unexecuted: the redesign is not built; the earlier checks are the fixer's and the skeptic's, not re-run.
- **Decisions touched.** 66 and A1-13 (inferred from A1-13's answer, which made only the loaded-then-removed case a 503: a bindings file that is absent at start is an empty store, unchanged; the log now says so). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 1961eba (fix(quill-relayd): say what the relay's own bindings hold on the serving and reloaded lines, Info when no file was found and Warn when they cannot be read, from one read-only method on server.Keys (A5-21)), fix-skeptic FIXED-VERIFIED. Applied as the redesign the entry recommends: one read-only method on `server.Keys`, no mirror in the daemon. Reworked once (a test assertion). Decision 66 amended in words.

### A5-22 `enrol` tells the client to get a new token after a budget 503, though the token was not touched

- **Claim.** A valid token refused by the enrolment budget's 503 gets 'the outcome of the enrolment is unknown ... enrol again with a new token' and a key file left behind, though the refusal wrote nothing and the same token redeems in the next minute.
- **Grounds.** CONFIRMED at low by the arbiter after a split: REFUTE CONFIRMED (low); REPRODUCE REFUTED (low), which accepted that the mechanism reproduces but rated it a wording imprecision, not a silent degradation (the error is loud, carries the relay's own words and names `enrol list`, and a token costs little); the arbiter re-ran it (reported): with `limits.enrol_attempts` 1, a second enrolment in the same minute with a valid token gets `the outcome of the enrolment is unknown: the relay may hold the key in <file> (relay: 503 busy: the relay is at its limit of 1 enrolment attempts a minute); ... then remove the file or enrol again with a new token`, the key file is kept, and after a minute the same token enrols. The budget refusal writes nothing and carries `Retry-After`; a storage failure after a bind is a 500, and the arbiter found no 503 after a bind (by reading, not exhaustively). The client ignores the `Retry-After` and the `busy` code it holds (`client/identity.go`, as cited).
- **Disposition.** Held because the fix changes the text of `enrol` and, for the first option, the client's behaviour on a 503; the CLI output is on the held list. Touched held-list item: CLI output of `enrol` and client behaviour on a 503.
- **Recommended answer.** Yes, the arbiter's first option. In `client.Enrol`, a `StatusError` with status 503, code `busy` and a `Retry-After` is "not processed": skip the probe, remove the key file as for a 4xx, and return an error saying the token is unspent and can be tried again after N seconds. Keep the probe and `ErrEnrolUnknown` for a 500, a 5xx with no relay code, and a lost answer. Confidence: medium-high; the safety rests on the arbiter's reading that the relay never answers 503 after a bind (inferred from the code, not proved for every path), so the fix must be told apart by code and header, not status alone. Runner-up: reword only (the cause is a 503 busy, the token is unspent; "enrol again" without "with a new token"); it lost because it leaves the key file and the probe but costs nothing and can be done first.
- **Fix written out.** `client/identity.go` (the branch that treats every 5xx as ambiguous, cited at lines 206-221); `cmd/quill-relay/main.go` only if the text is built there. Tests: a stub answering 503 `busy` with `Retry-After`: the key file is removed and the error carries the retry time; a stub answering 503 without `Retry-After` and one answering 500: the probe and `ErrEnrolUnknown` as today (the existing `client/identity_test.go` case stays green); a real-relay test with `enrol_attempts` 1 that re-enrols the same token after the minute. Docs: `docs/userguide.md` (enrolment). Unexecuted: not built.
- **Decisions touched.** 71 (a refusal writes nothing: supported), 83 (keep the file on an ambiguous outcome: refined, since this 503 is not ambiguous); F32 and CLI-F8 are the earlier rulings the conservatism came from. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in 1b6b334 (fix(client): take a 503 busy with Retry-After as not processed in Enrol, so the key file is removed and the error says the token is unspent and when to try it again, and the probe and the unknown outcome stay for any other 5xx and a lost answer (A5-22)), fix-skeptic FIXED-VERIFIED. Decisions 71 and 83 amended in words (83's clause on keeping the key file on an ambiguous outcome is refined, since a 503 busy with Retry-After is not ambiguous). Reworked: no.

### A5-25 A hole that appears while the relay runs is served as 416 but missing from `stat` and the dump until a restart

- **Claim.** After a segment file vanishes or a sealed segment is damaged under a running relay, reads of the range answer 416 gap, but `stat` keeps the old record count and no hole line and the dump never prints holes or records; the hole appears in `stat` only after a restart, and nothing is logged at that open.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). After a sealed segment of a running relay was removed, readers got `quill: records 51 to 60 are unavailable` (416), the relay logged one budgeted Warn `request refused principal=reader kind=gap held_back=0 ... status=416 cause=<nil>` with no range, `stat` kept printing `head 80 / first 1 / records 80 / bytes 5111 / segments 9` with no hole line and the dump never prints holes or records; after a restart `stat` showed `records 70 ... hole 51 to 60` and the log showed only `serving`. A sealed segment damaged under a running relay is answered as a typed gap, never a 500 and never skipped (a clean check of the same pass). The `stat` verb is documented as printing the topic's holes. Whether quill offers a call that refreshes the holes of a running log was not checked (REPRODUCE).
- **Disposition.** Held because the fix changes `stat` content or the dump, or the log line, all output. Touched held-list item: CLI output (`stat`); the SIGUSR1 line; a log line.
- **Recommended answer.** Yes to the two cheap parts now, and to a refresh of `stat` if quill offers one. (a) The gap refusal line carries the range (`from`, `to`), as a `cause` or two attributes; (d) a restart that finds a hole logs a Warn per hole at open, so the restart that finally sees it is not silent; (c) `holes` and `records` on the dump line. The refresh of the stat route (the reader's `Stat` on the topic directory, or recording the range the first time a read meets it) depends on a quill API that was not checked: if there is none, the first time a read meets a gap mark the topic and have `stat` and the dump say `holes unknown, a read met a gap`. Confidence: high on (a), (c) and (d); low on the refresh until the API is read. Runner-up: (a) only; it lost because the pull signal stays wrong.
- **Fix written out.** `server/http.go` `classify` and `server/serve.go` `refused` (the cited lines 301 and 236): the range into the refusal; `server/rebuild.go` or the open path: the per-hole Warn; `cmd/quill-relayd/main.go` `logState` (lines 347-354); `server/read.go` `handleStat` for the refresh. Tests: a server test that removes a sealed segment under a running relay and asserts the range in the log, and (if the refresh is taken) the hole in `stat` before a restart. Unexecuted: not built; the quill API question is open.
- **Decisions touched.** None numbered. G7 (the typed gap) is unchanged. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24 (the owner's instruction to take the recommended answers and apply the fixes). Applied in cf5cae1 (fix(server): say in the refusal line of a gap its range, at open one Warn for each hole, records and holes on the SIGUSR1 line, and in stat that a read met a gap the log does not list, as an optional member (A5-25)), fix-skeptic FIXED-VERIFIED. No numbered decision amended (the Stat row of `docs/design/scope.md` says what stat holds). Reworked once (a read below the log's first record must not mark the topic).

### A5-26 A slow disk on one topic has no signal of its own and surfaces as 429 principal_busy on the same principal's other topics

- **Claim.** When one topic's fsync is slow (not failing), nothing exposes flush time, queue depth or which topic is slow; the visible effects are latency for that topic and, for a principal sending to several topics, 429 principal_busy on topics whose disks are fine once eight of its requests wait on the slow one.
- **Grounds.** Reported (REFUTE and REPRODUCE, both CONFIRMED, low). With one topic's disk slow, a principal sending to two topics got `429 principal_busy` on the healthy one: the dump read `refusals ... principal_busy:5` with no topic, the one log line read `request refused principal=shipper kind=principal_busy held_back=0 addr=<loopback> status=429 cause=<nil>`, the slow topic's dump line looked ordinary (`reopening=false reopens=0`), the 429 has no `Retry-After` and no topic, and nothing anywhere carries a flush time, an in-flight count or the buffered figure. A request holds its per-principal slot for the whole durable wait, so the principal's budget is shared across topics while the disks are not (reported). A5-14 (fixed) names the bound on this line (`bound=limits.per_principal`) but not the topic.
- **Disposition.** Held because a per-topic figure on the exported `TopicStat` and the dump, and a log attribute; the limit itself is G9 and is not to change. Touched held-list item: an exported API addition (`TopicStat`); the SIGUSR1 line; a log line.
- **Recommended answer.** Yes to the topic on the line and the per-topic figure; the limit does not change. Put `topic=<name>` on the `request refused` line when the refusal is raised after the route is known (the slot-time refusal needs the topic that `route` already has); because the budget key still has no topic (A5-14 decided against it), the topic on a line is that of the first refusal in the minute, which the guide should say. Add an in-flight append count and the last (or longest) `Sync` wait per topic to `TopicStat` and the dump, from a counter `topic.append` keeps around `log.Sync` so that reading it never takes the log's lock, plus quill's `BufferedRecords` and `LastFlushOK` with the shared stat change (A5-3). Say in the guide that the per-principal limit is shared across topics while disks are not. Confidence: medium-high. Runner-up: counting slots held per principal and topic so the refusal can say which topic holds them; it lost as a larger change.
- **Fix written out.** `server/http.go` `route`/`send`/`refused` (the topic into the refusal), `server/topic.go` `append` (the counter and duration around `Sync`), `server/server.go` `TopicStat`, `cmd/quill-relayd/main.go` `logState`, `docs/userguide.md` (Looking at it). Tests: a topic whose log wrapper delays `Sync`, eight appends from one principal, a ninth to the other topic gets 429 and the line names the first topic; the dump shows the in-flight count while they wait. Unexecuted: not built; the cost of the counter was not measured.
- **Decisions touched.** 20 (the per-principal limit and G9: unchanged), 75 (the fsync sharing), 86 and 88; A3-6 is the neighbouring answered item. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-24. NOT applied: REJECTED. The first attempt (the topic on the refusal line, and an in-flight Sync count and the last Sync wait on `TopicStat` and the dump) cannot show its figures in the state it is for: `Server.Stat`, which the dump calls, waits for the log's lock while an fsync is stalled, so the dump stays silent there, and the attempt's comment, decision 75 sentence and guide text were false (verified by the fix-skeptic by reading and by a scratch test that left Stat blocked after 700 ms). The rework made no commit, because a correct fix needs one more exported name (a `TopicStat` field saying the locked figures were not read) or a bounded wait inside `Server.Stat`, and the recommended answer authorises neither; the entry stays open for the owner.
- **Update 2026-11-30: applied, in `decd27c`** (feat(server): a stalled fsync shows in Stat and the dump, and a refusal at the slot names its topic (A5-26)), on the third attempt (the first two were REJECTED or held), on the owner's instruction of that day to take the recommendations and address the findings. `TopicStat` gains **three** exported fields: `InFlight` and `SyncWait` (both from the recommended answer) and `LogUnread`, the one name the entry's rejection said a correct fix needs, which the driving session authorised on 2026-11-30 as the owner's delegate (verified: the three fields are at `server/server.go` 568 to 574). `Server.Stat` reads `InFlight` and `SyncWait` with no lock and waits at most 250 ms (the unexported constant `statWait`, `server/topicstat.go`) for the figures that need the topic's lock; a topic that did not answer has `LogUnread` set and zero locked figures. The SIGUSR1 line of a topic reads `topic=X locked_figures=not_read in_flight=N sync_wait=D` when the figures were not read, and `... locked_figures=read in_flight=N sync_wait=D` at the end of a read line (verified at `cmd/quill-relayd/main.go`). The slot refusal (`principal_busy`, `busy`) line carries `topic=` of the **refused** request when it is a served topic (never request text); it does **not** name the slow topic as the entry's text said ("the first topic"): that needs a count of slots per principal and topic, the runner-up that lost; the slow topic is found from the dump. **Verdict: FIXED-UNPROVEN on one gap** (the `topic=` clause for hostile names was untested); the fixer added `TestARefusalAtTheSlotNamesNoTopicTheRelayDoesNotServe` (five subtests) and the driving session re-verified it (the guard-removed mutant fails all five; the `go doc` diff of `./server` is the three fields), **not a skeptic**. What the skeptic verified (reported) with a stall injected inside quill's real flush path: `Stat` answered in 251 ms; the real SIGUSR1 path printed `locked_figures=not_read in_flight=1 sync_wait=961ms`; one probe goroutine per topic and no leak; `-race -count=10` clean; no wire member added (the HTTP stat answer is unchanged). **Trade-offs the owner may weigh** (reported by the fixer and the driving session; not re-measured here): (1) `Stat` is no longer exact under load: a heavily loaded healthy topic can return `LogUnread`; the only production callers are the reload summary (it uses `len(Topics)`) and the dump; (2) `Stat` on a healthy three-topic relay is about 10 times slower (1.2 us to 10-16 us, 15 to 29 allocations); (3) 171 call sites in tests read `Server.Stat`: those that read log figures or `Reopening`/`Reopens` would read zeros if `Stat` could not get the locks in 250 ms; none was seen to fail in the suite runs, but the `FuzzRoutePath` target did hit it (a false alarm, fixed in `bee4214` by re-asking until `LogUnread` is false: L2F-3 below); (4) `SyncWait` is the time since the current busy stretch began, never shorter than the oldest wait still going, and longer than any single wait if waits overlap without a gap; (5) the counters around `Sync` cost about 83 to 89 ns serial per append (measured by the fixer), against an fsync of 1.2 ms (Linux) to 10 ms (macOS) (inferred from decision 75).

---

### Points raised in passing by the wave's fixes and skeptics (no entry, no id)

Each is reported from the party that raised it; none was attacked by a skeptic of its own. They are listed so that the owner can ask for an id and a fix.

- **A producer or shipper on a silently dead HTTP/2 connection retries into it for ever.** Raised by the A5-7 fix-skeptic (reported; run in a scratch copy of the fix with the fix's own blackhole helper): the cancelled request of `postAppend`, bounded by `RequestTimeout`, leaves the dead connection in the pool, so every retry reuses it; with `RequestTimeout` 2 s, `Sync` returned `context deadline exceeded` after 12 s on a connection that had died. It is the same root cause as A5-7 on the append path, so it also reaches the shipper (which uses a Producer; by reading). Recommended: file it as an A5 item and apply the A5-7 recipe (a `GotConn` trace and closing the connection when the attempt times out), in `client/producer.go` `postAppend`; it changes client behaviour and no exported name. Not filed here because the record has no verdict for it and the wave has no reproduction by an auditor of its own.
- **The shipper's own process logger and the CLI's are synchronous on their own stderr.** Raised by the A5-4 fix-skeptic (reported; read, not tested): `cmd/quill-ship/main.go` and `cmd/quill-relay/main.go` build their loggers on stderr without a queue. A shipper stalling on a stuck stderr is the client-side form of A5-4. Whether it matters (a supervisor that does not drain a shipper's stderr) is the owner's; the fix would reuse `config.Async` with a flush bound as the daemon now does.
- **Same-class refusals without a named bound.** Raised by the A5-14 fix-skeptic (reported; read): `consumers_full` is answered by two bounds (`limits.consumers_per_topic`, `limits.consumers_per_principal`) that share one budget key and carry no `bound=`; the rotate route's key-count `principal_busy` and its `rate_limited` carry none; a refusal while closing can be labelled `limits.concurrent`. Setting `r.bound` at those sites finishes A5-14 and changes only log lines.
- **Counters by code only, and the drop count.** Reported from the fixers: `Stat` and the dump count refusals by code, so `busy:2` merges the lease cap and the enrolment budget; the A5-19 drop count, quill's `Stats.Dropped` and `DiskFull`, and an `auth_timeout` counter are not in the dump or `Stat`. They belong to the shared stat change recommended under A5-3.
- **The skew harness does not know this wave's log forms.** The extension of `hack/skew.sh` (a `logs` experiment, allow-list rules for the forms the fixes changed) was applied by its writer on top of `8d151f1` and REJECTED by its skeptic; it was not on `main`. See section 9 of the pass record for what it did and did not catch. Until a corrected one landed, a cross-version comparison against a ref from before the wave saw the log lines listed in section 9 as differences. (Repaired and applied to `main` on 2026-11-30: see section 11.7 of the pass record, which also lists what the repaired harness still does not provoke.)

---

## Coverage statement (wave 3)

- **What this section covers.** The 16 entries above. Each is written from the finding data the workflow supplied (the lens's claim, grounds, warrant, backing, rebuttal and scenario as triage merged them; the skeptics' verdicts, reproductions, observed signals and fix sketches; for A5-21 the fixer's and the fix-skeptic's outcomes) and from my reading of the numbered decisions cited. The recommended answers are mine, derived from those sketches; where the sketches disagreed or left a question (the quill API for refreshing holes in A5-25, whether `OpenKeys` has a logger in A5-21, the cost of the state check in A5-1) the entry says so and gives the answer that does not depend on it. I re-ran no reproduction and built no fix.
- **Lines I re-read in the checkout as it is now (`main` at `8d151f1`).** Only the decision rows 3, 4, 9, 14, 41, 42, 44, 50, 55, 56, 58, 75, 79, 83, 89, 93 and 94 of `docs/design/decisions.md`; decisions 11, 20, 66, 69, 71, 72, 86 and 88 are cited as the data cites them and were not re-read. Every code line cited in an entry is as the lens or skeptic gave it at `cf85790`, not re-read.
- **Not run (by me, or by anyone in the wave).** Every "Fix written out" above; the A5-1 restore with a shipper kept running through a retry (the second trigger of the recommendation); the A5-9 gap line under a flood; the A5-25 refresh of `stat` (the quill API was not read); a Linux run of anything. The remote Linux hosts were not used by the audit or the fixes, and the Linux gate is run by the driving session after the pass record is committed.
- **Not in this ledger.** The eight fixes, the three refutations, the four prior items (A5-28 matched A6-14, answered in wave 2; A5-29, A5-30, A5-31 are prior-deliberate), the ledger of 136 rows and the skew-harness outcome: they are in the pass record. One remainder of a prior item is named there and not entered: the user guide's sentence that the content check runs "on every acknowledgement" overstates it (only the head check does), a documentation fix at the owner's discretion.
- **Open after this wave.** All 16 entries. Wave 1 and wave 2 are as their own sections say (A4-7 applied in part).
- **Update, 2026-11-24.** The owner took the recommended answer of all 16 entries. 14 are applied (15 commits) and 2 remain open for the owner: A5-12 (hold: the minimum interval is not documented) and A5-26 (fix rejected: the figures cannot be read while the disk is stalled, and the fix needs an exported name the entry does not authorise). A5-2 was first left open too (its fix was rejected twice for documents) and was applied afterwards, on a third attempt, in 54c8518. The lines of this coverage statement above are as written at the time and were not re-read for the update; the update is from the fix outcomes reported by the driving session.
- **Update, 2026-11-30.** A5-26 was applied on a third attempt in `decd27c`, and A5-12 in part in `5d8b7ea` and `cc86082`; of the 16 entries, 15 are applied in full and A5-12 in part, and A5-12 stayed open for two parts, the elapsed-time Warn and the count of clients behind (both decided as not to be done, later on 2026-11-30: see the entry). The lines above are as written on 2026-11-24 and were not re-read for this update.


---

## Wave 4 (L1)

Wave 4 (W4) part 1 ran lens L1, verification and optimisation: the suite, the known timing-sensitive tests, coverage, benchmarks on macOS and on a Linux virtual machine, a three-minute run of every fuzz target, two optimisation lenses, three comment lenses and a dead-code and debt lens. It examined the tree at commit `02d957f` (`v0.1.5-139`); its full record is [../passes/verification-optimization.md](../passes/verification-optimization.md), which holds the measurements, every candidate with its verdicts and the 23 fix commits, now on `main` at `e668467`. **L2 (the coverage ledger, mutation, the invariants and the fuzz inventory) is the second part of wave W4 and had not been run when this section was written (its section follows); this section is L1's alone.**

**The wave held 6 entries: L1-12, L1-18, L1-20, L1-36, L1-37 and L1-38.** Three were held by triage's semantic flag (L1-12, L1-36, L1-37: a numbered decision's wording and CLI output); three came back HOLD from their fixers (L1-18, L1-20, L1-38). **On 2026-11-28 the owner took the recommended answer of all six ("take recommended"): four were applied (L1-12 in `5194787`, L1-36 in `f5506cf`, L1-37 in `f1b3718` and `5ddb057`, L1-38 in `faa9fc9`), L1-18 is closed as not applied, and L1-20 is accepted with the relay unchanged (the request to quill is not yet filed).** The text of each entry, from its claim to its "Fix written out", is as the wave wrote it at `02d957f` and is not revised; the "Owner's answer" line of each says what was applied and where it differs from the written-out design. Four more items are open without being held for the owner, because no owner decision is needed (their fixes were rejected or not finished): L1-10, L1-11, L1-17 and L1-54; they are in the second table below. *Update 2026-11-30: none of the four is open: L1-10 landed (`0aeb4ed`, `6cde44a`) and L1-54 is closed as not done, by decision; the table says each.* One more change of the wave, L1-47, was not routed as a held item and was ratified by the owner on 2026-11-28; it is recorded below the second table. All six entries are of class new, and none argues against a protected decision.

Four of the six are CONFIRMED (L1-12, L1-36, L1-37, L1-38) and two are PLAUSIBLE (L1-18, L1-20). The recommended answers are the writer's, derived from the lenses', skeptics' and fixers' data; I re-ran no reproduction and built no fix. Every "Fix written out" below is a design, not a patch, as the wave left it (L1-20's and L1-38's come from the fixers' own written-out holds; none was built).

**Labels** follow waves 1 to 3: *verified* means read or run by the named party; *reported* is a document or a run not repeated by me; *inferred* names what it rests on. Line numbers are as the lens or skeptic cited them at `02d957f`; 23 commits landed after it, so re-read a line before relying on one. I re-read, in the tree at `e668467`, the rows 52 and 75 of `docs/design/decisions.md`, `server/read.go` around the wait, the doc of `syncLinger` and the loop in `server/topic.go`, `openStore` and its four callers in `cmd/quill-relay/main.go`, and the usage line of `cmd/quill-ship/main.go`; decision 39's row was read at its first words. The other decisions cited are cited as the data cites them.

**Protected decisions in this wave.** Evidence against decisions 2, 3, 12, 18, 19, 25 or 27 is reported and never acted on. **No entry argues against any of them**; decision 19 is the scale the linger and ingest measurements are read against and is not touched. Decisions the recommended answers would amend or touch: 39 (L1-20), 52 as amended by F48 (L1-20, unchanged by the recommended answer), 75 (L1-12), 90 and A3-13 (L1-18, unchanged), 26 (L1-38, as the source of its wording); none is on the protected list.

### Summary of wave 4

"Skeptics" is the severity each of the two skeptics gave. "Final" is the final verdict.

| Id | Title | Kind | Skeptics (severity) | Final | Why held | Answer |
|---|---|---|---|---|---|---|
| L1-12 | Decision 75 and `server/topic.go:30-33` claim a several-fold loss without the linger; true on macOS, not on the Linux virtual machine | doc | low, low | CONFIRMED | it rewords a numbered decision (75) and a code comment that repeats it | taken 2026-11-28; applied in `5194787` |
| L1-18 | The client reads an answer with `io.ReadAll`'s 512-byte start and 1.25x growth | perf | low, low | PLAUSIBLE | the one measured gain does not generalise (slower at other answer sizes, more memory held by records); the alternative puts a header on the wire | taken 2026-11-28; closed as not applied |
| L1-20 | A wake of a waiting read reads the record twice, and quill has no wait-only call | gap | info, info | PLAUSIBLE | the fix needs a call quill does not export, or a change to decision 52 as amended by F48; the gain is unmeasured | taken 2026-11-28; accepted: relay unchanged; the request to quill is not yet filed (owner action) |
| L1-36 | An error message offers `-init` to commands that refuse it | doc | low, low | CONFIRMED | the held list counts CLI output (an error text of two verbs) | taken 2026-11-28; applied in `f5506cf` |
| L1-37 | Usage and summary text that leaves out what the code enforces | doc | low, low | CONFIRMED | usage and reference output | taken 2026-11-28; applied in `f1b3718` and `5ddb057` |
| L1-38 | Restart-only settings are not marked on the listen and access tags, the topic rows, the daemon's SIGHUP comment, or the reference; `Async`'s flush promise ignores an ended context | doc | low, low | CONFIRMED | the fix edits struct tags and a Go string and regenerates the reference, outside a comment-only scope | taken 2026-11-28; applied in `faa9fc9` |

Severity notes. All six are low or info. L1-12 is the only one that corrects a numbered decision's text. Nothing here loses a record, weakens a guarantee or changes a byte on the wire or in a stored file.

**Open without being held for the owner** (the pass record, sections 5 and 6, says what each needs):

| Id | Title | State | What is needed |
|---|---|---|---|
| L1-10 | The Linux recipe leaves Go telemetry counters outside the run directory | **landed 2026-11-30 in `0aeb4ed` and `6cde44a`** (docs(design): say which of the recipe's Go side effects leave the run directory, and move staticcheck's cache, GOPATH and TMPDIR into it; and the recipe's TMPDIR sentence no longer says the client crash tests leave a directory each). `docs/design/audit-prompt.md` now puts `GOCACHE`, `GOMODCACHE`, `STATICCHECK_CACHE`, `GOPATH` and `TMPDIR` inside `~/qr-run`; states that Go's telemetry counters (the `*.count` files, `upload.token`, `weekends`, and the empty upload directory under `~/.config/go/telemetry` on Linux) are the one exception, and why `GOTELEMETRY=off`, `go telemetry off` and an `XDG_CONFIG_HOME` inside the run directory are not used; and lists `ls -A ~`, `ls ~/.cache` and `ls -R ~/.config` before and after (verified: `git diff f74afe4 HEAD -- docs/design/audit-prompt.md`). **It took three rounds of fix-skeptic** in this closeout, beyond the rework the stage rule allows ("rework once"; the driving session exceeded it because the last fix was one line): round 1 rejected it for the binary `go install` leaves in `~/go/bin`, round 2 for the client crash tests leaving about 980 `relay-client-test*` directories in the temporary directory (fixed in the tests by `8531dee`, L2-95 below). `0aeb4ed` FIXED-VERIFIED in round 3; **`6cde44a` (the TMPDIR sentence, after the leak fix) was written by the driving session and not checked by a skeptic.** Not run on Linux: the Linux paths are inferred from the Go source; the figure "about a thousand ... 4 KB" was measured on macOS only, and `6cde44a` rewords the sentence to drop the size | none |
| L1-11 | Size `store`'s envelope buffer once (+67% at 100 senders x 100 records on the Mac's flush) | landed (`39707ed`), FIXED-VERIFIED | none; see the record's section 7.4 |
| L1-17 | The start-up rebuild copies every payload it only reads the header of (about 22% faster fold, 98% fewer bytes) | landed (`6c9d085`), FIXED-VERIFIED | none; see the record's section 7.4 |
| L1-54 | Small test helpers copied across packages | **closed 2026-11-30 as not done, by decision: leave the duplicates.** Decided by the owner's delegate from the recommended alternative, under the owner's instruction of that day: the rejected rework added 71 lines and removed 67, and the lens itself called the item low value. No code changed; nothing is open | none |

**Ratified, though it was never held (added 2026-11-28).** L1-47, `9a64fb7` (fix(wire): cut an error body's message and code on a rune boundary (L1-47), FIXED-VERIFIED in the pass record's section 7.1): an error body whose message or code was cut inside a multi-byte character was cut by bytes before, so a decoded message could be 514 bytes against the documented 512 and a cut code made the body undecodable; now it is cut on a rune boundary. It changes the bytes of that edge case on the wire, and it was landed without being routed as a held item. The owner approved ratifying it as an accepted change on 2026-11-28 ("take recommended"). It is a ratification and not an entry: it was never held, so no count of entries in this file includes it.

---

### L1-12 Decision 75 and `server/topic.go:30-33` claim a several-fold loss without the linger; true on macOS, not on the Linux virtual machine

- **Claim.** The doc of `syncLinger` says "Without the wait every request behind the first waits out a flush of its own: no test result changes, and ingest under many concurrent senders slows several-fold (decision 75)" (`server/topic.go:30-33`) and the loop's comment repeats "Removing this wait ... divides ingest throughput under many concurrent senders" (`:195-197`); decision 75 gives "On the build machine, 100 streams of 100 records a request went from about 9,000 to about 114,000 records a second". That was measured on macOS and reproduces there; on a 2-vCPU Linux virtual machine, the host class the owner runs in production, the linger neither helps nor hurts.
- **Grounds.** Reported (the ingest lens; both skeptics CONFIRMED, low). On the Mac with real `F_FULLFSYNC` (flush about 9.8 ms), six runs: with no linger, 100 senders x 100 records fell from 127,119 to 12,381 records/s (÷10) and 10 x 100 from 49,085 to 12,654 (÷4); at an injected 0.2 ms flush the loss is still 3x to 23x. On host A (flush about 1.2 ms, six runs, 2 s), records/s shipped against none: 100 x 100 165,513 (84,790 to 170,874) against 154,091 (140,922 to 165,772); 10 x 100 91,924 (87,512 to 101,051) against 76,129 (44,395 to 98,821); 100 x 1 4,656 (4,274 to 4,944) against 4,441 (4,311 to 4,561); every cell's range overlaps the shipped one's, for no linger, for a 100 us linger and for a yield wait alike, and ack p50 agrees (100 x 1: 19.3 / 20.5 / 21.3 / 20.4 ms). The second skeptic reproduced it on that host class. The comment's own darwin figure was reproduced (ten 100 us sleeps, median 1.297 ms) and the "about 11 ms on the Linux hosts" is decision 75's, reproduced by the lens at 10.90 ms. **Rebuttal (the lens's).** A host with more cores may behave like the Mac (unmeasured); why the group commit forms without the wait on two cores was not traced; on host A the flush is 1.2 ms and a sleep is 1.09 ms, so the wait may never be on the critical path there. The code should stay as it is: the wait is required on the Mac and harmless on the virtual machine.
- **Disposition.** Held because it rewords a numbered decision (75), and a code comment states the same claim; no behaviour changes. Touched held-list item: the text of a numbered decision.
- **Recommended answer.** Yes: reword, and change no code. One sentence in decision 75 and the same wording in the two comments: the several-fold loss was measured on macOS, where a flush takes about 10 ms; on a 2-vCPU Linux virtual machine with a flush of about 1.2 ms the wait changes ingest by less than the run-to-run spread (six runs per variant; no linger, 100 us and a yield wait all inside the shipped ranges); the wait stays, because it is required where the flush is slow and costs nothing measured where it is fast; a host with more cores is unmeasured. Confidence: high that the sentence is true as worded (five variants, two skeptics, two machines). Runner-up: make the wait adaptive (proportional to a measured flush): lost, because it is a design change nobody built or measured and the evidence of L1-13 (refuted) shows no constant is best at both flush costs. Third: leave the text: lost, because it states as general a result measured on one platform.
- **Fix written out.** `docs/design/decisions.md`, row 75: after "... median ack from 567 ms to 86 ms" add the sentence above, and add "(amended <date> on the owner's approval of L1-12)" to the status column as the earlier amendments do. `server/topic.go`: in the doc of `syncLinger` (`:30-33`) replace "slows several-fold (decision 75)" by "slows several-fold on macOS, where an fsync takes about 10 ms, and by no more than the run-to-run spread on a 2-vCPU Linux virtual machine with a 1 ms flush (decision 75)"; make the same change in the comment at `:195-197`. Comment-only for the code; no test changes (`TestTheSyncLingerLetsQueuedRequestsShareTheFlush` still pins the wait); `FUZZTIME=0 hack/gate.sh` and a comment-only diff check. Unexecuted: not built.
- **Decisions touched.** 75 (wording only; its rule is unchanged; A1-3, answered and applied in `55888dc`, is the neighbour on the length of the wait). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `5194787` (docs(server): say the sync linger's several-fold gain was measured on macOS and is within the noise on a 2-vCPU Linux virtual machine (L1-12)). Row 75 of `docs/design/decisions.md` is reworded (amended 2026-11-28 on the owner's approval of L1-12) and the same claim is made in three comments (two in `server/topic.go`, one in `server/linger_test.go`); no code changed (reported by the fix-skeptic: the Go diff is comment-only, proven by comparing the parse trees). **Departure from the entry's wording.** The entry's sentence said that no linger, a 100 us wait and a yield wait were "all inside the shipped ranges"; round 1 was REJECTED for that, because the record says the ranges overlap and several medians lie outside the shipped range. The text that landed says the variants "had ranges that overlap" those of the shipped wait; round 2 was FIXED-VERIFIED. The fix-skeptic's remaining caveat: "changes ingest by less than the run-to-run spread" holds on the pooled spread, not cell by cell. Decision 75's rule is unchanged; a host with more cores is still unmeasured.

### L1-18 The client reads an answer with `io.ReadAll`'s 512-byte start and 1.25x growth

- **Claim.** `Client.do` reads a read answer with `io.ReadAll(io.LimitReader(resp.Body, limit+1))` (`client/client.go:351`), which the lens said starts at 512 bytes, grows 1.25x and copies about five times, and that a doubling reader would speed `BenchmarkRead` by 5.6%.
- **Grounds.** Reported (the reads lens, both skeptics, the fixer). Both skeptics found the mechanism wrong for this toolchain: in go1.27.4 `io.ReadAll` starts at 512 bytes, then reads in chunks of 256 bytes growing 1.5x, and ends with one right-sized copy, so it neither grows 1.25x nor copies five times. The fixer implemented a doubling reader and measured six interleaved runs: `BenchmarkRead` base 794,920 to 805,297 ns/op, variant A (`slices.Grow(b, len(b))`) 747,008 to 766,625 (-5 to -7%, ranges disjoint), 1.93 to 1.95 MB/op against 2.13 to 2.16; variant B (exact doubling, bounding slack at 2x) 823,161 to 835,491 (+3 to +4%), 2.56 to 2.59 MB/op. A standalone microbenchmark by answer size (ns/op; base / A / B): 150 KB 29k / 32k / 36k; 280 KB 55 to 57k / 36k / 67k; 330 KB 56 to 59k / 85k / 68k; 600 KB 107 to 110k / 92 to 96k / 164 to 182k; 1.1 MB 172 to 185k / 197 to 203k / 270k; 3 MB 308 to 341k / 308 to 320k / 384 to 398k. The benchmark's answer of about 280 KB sits just under a buffer-size boundary, which is why it shows a gain. `BenchmarkIngest` and `BenchmarkFollow` were within noise for variant B. The server sends a large read answer in two writes with no `Content-Length` (`server/read.go:132-133`), so the client cannot pre-size from the response. The machine was not quiet (load 3.6 to 4.9).
- **Disposition.** Held because the one gain does not generalise: variant A is slower than `io.ReadAll` at 330 KB and 1.1 MB and leaves up to 2.26x slack in the buffer that every returned record aliases, and variant B is slower from 150 KB up, so the change fails the rule that an optimisation is kept only if nothing else regresses. The alternative that has no slack puts a `Content-Length` header on a read answer. Touched held-list item: a response header (an output shape), for the alternative only; none for the withdrawn change.
- **Recommended answer.** Close L1-18 as not applied: do not replace `io.ReadAll` in `client.do` with a doubling reader, and correct the claim text (go1.27's `io.ReadAll` reads in chunks that grow 1.5x and finishes with one right-sized copy). If a read-path allocation gain is still wanted, have the relay send `Content-Length` and have the client pre-size from `resp.ContentLength` when it is at most `limit+1`: one exact allocation, no slack; it adds a header and needs the owner's decision. Confidence: medium-high. Runner-up: take variant A for its 5 to 7%: lost, for the slower sizes and the 2.26x slack. Third: take variant B to bound slack at 2x: lost, for being slower from 150 KB and 20% more memory.
- **Fix written out.** Not applied. For the alternative only: (1) `server/read.go`, `handleRecords` (lines 132-133): set `Content-Length` to the length of the frames header plus body before the two writes. (2) `client/client.go`, `Client.do`: when the status is 200 and `0 <= resp.ContentLength <= limit+1`, allocate `make([]byte, 0, ContentLength+1)` and read into it, falling back to `io.ReadAll` otherwise. (3) Tests: a server test pinning the header; a client test with a lying `Content-Length` shorter and longer than the body. The header addition changes what is on the wire, so it is not this stage's to apply. Unexecuted: not built.
- **Decisions touched.** None numbered: decision 90 (the answer-size bound) is unchanged; A3-13 (client heap per read answer, answered) names `io.ReadAll` growth as a residual and is unchanged. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). **Closed as not applied.** `io.ReadAll` stays in `client.do`; no code changed and no code commit was made for the item. The claim text is corrected: in go1.27 `io.ReadAll` starts at 512 bytes, reads in chunks that grow 1.5x and finishes with one right-sized copy, so it neither grows 1.25x nor copies about five times (verified by reading `io.ReadAll` in the go1.27.4 source: `next` starts at 256 and grows by half, and the final slice is allocated at its exact size); the L1 record carries a dated note at its L1-18 passage. If a read-path allocation gain is wanted later, the relay would send `Content-Length` on a read answer and the client would pre-size from `resp.ContentLength`: a new header, which is the owner's decision and has not been taken.

### L1-20 A wake of a waiting read reads the record twice, and quill has no wait-only call

- **Claim.** When a waiting read is woken, `server/read.go:100` calls `log.ReadWait(ctx, from, 1)`, which copies one record out of quill and discards it, and then `scan` (`:114`) reads the same record again; quill's `Log.wait` is unexported, so there is no call that only waits.
- **Grounds.** Reported (the reads lens; both skeptics PLAUSIBLE, info, by reading). In the follower fan-out (256 waiters, one appender at 10 records a second) the first read is 12.3% of the profile's samples (1.68 s of 13.68 s), which the lens itself says overstates the gain, because a profile share of the bindings `stat` (14%) gave 2.7 points of 50 when removed. The in-code reason for not keeping the record is at `server/read.go:106-108`: the answer can hold up to `ReadBytes` and the waiting places do not bound that. In quill v0.2.1 `readWait` loops `readFrom` and waits (`read.go:178-188`, `:416`). Neither skeptic ran a profile or a benchmark; the 12.3% share and any real gain are not shown, and the item's own rebuttal says the real gain is well under 12%.
- **Disposition.** Held because the smallest correct fix is either (a) an exported wait-only call in quill, which this stage cannot make (the sibling checkout is read-only and the module is pinned at v0.2.1), or (b) a relay-only change that keeps the record `ReadWait` returns and builds the answer from it, which conflicts with decision 52 as amended by F48 ("what a read holds after a wait is inside the 256 slots", awaiting the owner's confirmation) and with the rationale at `server/read.go:106-108`. A numbered decision is out of scope. The gain is unmeasured, so it does not justify weakening the bound. Touched held-list item: a numbered decision (52, as amended) and the storage seam of decision 39, for (a).
- **Recommended answer.** Do not change the relay now. Ask for a wait-only call in quill, for example `func (l *Log) Wait(ctx context.Context, offset uint64) error`, exporting the existing `(*Log).wait` (a short wrapper: closed check, head at or past the offset, then block on the wait channel), and adopt it once a quill release has it. Before filing, run an A/B on Linux at 256 followers and 10 appends a second to measure the real saving (the darwin share of 12.3% overstates it); if it is small, keep the double read as it is. Do not take option (b) unless the owner decides to amend decision 52 and F48. Confidence: medium. Runner-up: option (b): lost, because it holds up to one record (up to 1 MiB) per waiter outside the slot bound, which is G9's bound. Third: leave it, with the comment already explaining it: the right answer if the Linux A/B shows nothing.
- **Fix written out.** After a quill release that exports `Log.Wait(ctx, offset) error` (and a bump of the quill version in `go.mod`, which the owner must approve): (1) `server/storage.go`: add `Wait(ctx context.Context, offset uint64) error` to the `topicLog` interface (`quillLog` embeds `*quill.Log`, so it is satisfied). (2) `server/read.go:100`: replace `_, err = log.ReadWait(ctx, from, 1)` by `err = log.Wait(ctx, max(from, 1))`; the rest of the switch (err nil: release, retake a slot, scan once; client gone: return nil; over: an empty answer; other: the log's error) is unchanged, and the record is never read before the slot is held, so decision 52 as amended and the comment at `:106-108` stay true. (3) Remove `ReadWait` from `topicLog` if nothing else uses it (`server/read.go:100` is its only non-test use) and update any test double that wraps the log to forward `Wait`. (4) Tests: a read-wait test over a counting `topicLog` wrapper asserting exactly one `Scan` of the woken offset and zero `ReadWait` calls after a wake; the existing read tests (wake, timeout, close, lease-cut, slot refusal after a wake, a gap on a wake) must pass unchanged under `-race`. (5) Documents: decision 39's list of the quill calls the seam holds, and `docs/protocol.md`, only if they name `ReadWait` (a grep of `docs/` found it named only in `decisions.md` row 39 and in `build-prompt.md`, `scope.md` and `userguide.md` as the client's `Reader` method); `docs/reference.md` is untouched. (6) Measure before and after with the 256-follower profile on Linux. The public API of `server` and `client` is unchanged because `topicLog` is unexported. Unexecuted: not built.
- **Decisions touched.** 39 (the seam's list of calls gains `Wait` and loses `ReadWait`), 52 as amended by F48 (unchanged by this answer); G9 (the bound on what waiting reads hold) is kept, not reworded. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). **Accepted: the relay is unchanged.** `server/read.go` and the `topicLog` interface are not touched, and decisions 39 and 52 (as amended by F48) stand. The request to quill for a wait-only call (for example `func (l *Log) Wait(ctx context.Context, offset uint64) error`) **is not yet filed**: it is an action for the owner outside this repository, and nothing here records that it was made. The relay adopts the call once a quill release has it, after the Linux A/B at 256 followers and 10 appends a second that the entry asks for; that A/B has not been run. **Update 2026-11-30 (later that day):** the owner took the recommended answer on the request to quill: **file it**, after the Linux A/B at 256 followers and 10 appends a second that the entry asks for (a small saving means keeping the double read and not filing). **The A/B was run on 2026-12-01** (reported by its measurement agent, whose harness and numbers the driving session did not re-run; scratch copy, nothing committed). Setup: the real handler and a real quill log on disk, raw HTTP over TLS on loopback, 256 followers each on a waiting read, one appender at 10 records a second of 100 bytes, 60 s per run after a 60 s idle phase; variant B is the repo with `log.Wait(ctx, max(from, 1))` in `server/read.go` over a scratch copy of quill v0.2.1 that exports `Wait`; the measure is process CPU (user plus system, idle rate subtracted) because the Linux host has 2 vCPUs shared by the followers and the relay. **Linux, first set** (6 pairs, A then B): net CPU A 42.3 s, B 36.4 s (median; ratio 0.855, B lower in 6 of 6 pairs), CPU per wake-up 275 us against 237 us, mallocs per wake 136 against 126, median wake-to-answer latency 24.1 ms against 19.6 ms. **By the rule fixed before the run** (at least 5% lower, lower in at least 5 of 6 pairs, gap larger than the run-to-run spread) **the first set is SAVING-SMALL**: the first two conditions pass (14.0% lower; 6 of 6), the third fails (gap 5.9 s, spread of B 7.9 s, much of it drift across the pairs). **Supplement, same host, reversed order** (6 pairs, B then A, run to test the ordering): A 43.3 s, B 37.1 s (median; ratio 0.833, 6 of 6 lower); gap 6.2 s against a larger spread of 5.2 s, so all three conditions pass on this set alone. Pooled, 12 of 12 pairs are lower with a median ratio of 0.833; the literal third condition on the pooled runs fails again (B's range 31.4 to 40.0 s). macOS (3 pairs, a busy machine): ratio 0.85, 3 of 3 lower. One run each: 10 KiB records 0.83, 32 followers 0.875. Checks (reported, the agent): in A each woken record is copied twice and in B once; every follower received all 600 records with the same digest in A and B; `go test -race ./server/` passed on B. Not measured: HTTP/2, the `client` package, a separate load-driver process, server-only CPU, the lease path. **What this does and does not settle** (the driving session's reading): the effect has the same direction in all 15 pairs on two platforms and is about 14 to 17% of process CPU here, above the 12% the entry's own rebuttal expected; whether it is past the noise is what the rule's third condition tests, and it passed on one set and failed on the other. The ledger's recommendation was to file only if the saving is not small and the rule was not met by the first set, so the request was not filed at that point. **Then, on 2026-12-01, on the owner's instruction ("do 1, 2, 3": file it, run one more set, keep the double read), the request was filed as issue 2 of the public repository `netstar-labs/quill`** (https://github.com/netstar-labs/quill/issues/2; the text names no project, host or path and states the measurement above, with its spread, as an estimate); **one more Linux set in ABBA order was started** (its result is added below when it is in); and **the relay keeps the double read**: `server/read.go` and the `topicLog` interface stay as they are until a quill release exports the call, and the change then is the one in "Fix written out". The scratch copy and the Linux run directory were removed; the logs are not in the repository.

### L1-36 An error message offers `-init` to commands that refuse it

- **Claim.** `openStore` (`cmd/quill-relay/main.go:1099`) appends "(-init makes it, to enrol keys before the relay's first start)" at `:1108` whenever the state directory is missing and `create` is false; `enrol revoke` and `enrol list` call `openStore(*root, false)` (`:1186`, `:1208`) and declare no `-init` flag (only `enrol issue` and `enrol bind` do, `:1128`, `:1161`), so the message tells the operator to run a command the same binary then refuses.
- **Grounds.** Verified by both skeptics by running a binary built from `GOWORK=off go build ./cmd/quill-relay` on an empty directory: `enrol list -root EMPTY` exits 1 with that message; `enrol list -root EMPTY -init` exits 2 with "flag provided but not defined: -init" and the usage line; `enrol revoke` prints the same message. The first clause ("has the relay started?") is the useful half and is right (the lens's rebuttal); the operator who tries `-init` is told at once that it does not exist. Prior: CLI-F1 (`audit-second-pass.md`, fixed) introduced the refusal of a root with no `.relay`; the hint for the two verbs that lack the flag is in no record. `docs/reference.md` does not carry the message text (a grep of the tree finds it only in `main.go`).
- **Disposition.** Held because the held list counts CLI output (an error text of two verbs); the change is wording only and touches no flag, verb or exit code. Touched held-list item: CLI output.
- **Recommended answer.** Yes: show the `-init` hint only for the verbs that take `-init`. Confidence: high. Runner-up: drop the parenthesis for all four verbs: lost, because the hint is right and useful for `issue` and `bind`. Third: add `-init` to `list` and `revoke`: lost, because it creates a state directory for a verb that only reads or edits one.
- **Fix written out.** `cmd/quill-relay/main.go`: give `openStore` a third parameter (`canInit bool`: true from `issue` and `bind`, false from `revoke` and `list`) and build the message at `:1108` as "-root: %s is not a relay's root: no %s inside; has the relay started?" followed by " (-init makes it, to enrol keys before the relay's first start)" only when `canInit` is true. Tests in `cmd/quill-relay`: `enrol list` and `enrol revoke` on an empty root exit 1 and their message does not contain "-init"; `enrol issue` and `enrol bind` without `-init` still print the hint. `TestTheReferenceIsCurrent` is unaffected. `FUZZTIME=0 hack/gate.sh`. Unexecuted: not built.
- **Decisions touched.** None numbered (CLI-F1's refusal stays as it is). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `f5506cf` (fix(relay): offer -init only in the message of the verbs that take it (L1-36)), fix-skeptic FIXED-VERIFIED (reported). As recommended: `openStore` takes a third parameter, `canInit`, true from `enrol issue` and `enrol bind` and false from `enrol revoke` and `enrol list`, and the "(-init makes it, ...)" parenthesis is added only when it is true; "has the relay started?" stays for all four. `TestAnExistingDirectoryThatIsNotARelaysRootIsRefused` now asserts both halves.

### L1-37 Usage and summary text that leaves out what the code enforces

- **Claim.** (1) `quill-ship`'s usage line `run|reset ... [-reason TEXT]` (`cmd/quill-ship/main.go:73`) reads as if `-reason` were optional for both verbs, but `reset` without it exits 2 (`:88`) and `run` ignores it (`:113` is the only use); the package comment (`:4`) and `docs/reference.md` give separate `run` and `reset` lines and are right. (2) `tail`'s synopsis (`cmd/quill-relay/main.go:663`) does not say `-consumer` and `-from` exclude each other (the pair exits 2). (3) `commit`'s synopsis (`:873`) does not say exactly one of `-next` and `-time` is required, and its summary "Set a consumer's offset" (`:74`) does not say a missing consumer is created. (4) The `-reason` flag text of `reset`, in both commands, omits the relay's limit of 1 to 200 bytes (`server/read.go:339-340`).
- **Grounds.** Verified by both skeptics: (1) `quill-ship reset -dir d -identity i -topic t` printed the usage line and exited 2, and `run -reason x` proceeded to open the key file; (2) `tail -consumer c -from 5` exits 2 with only the usage line; (3) a scratch test: `commit -consumer typo-name -next 2` printed `typo-name: offset 2, was 1`, and `consumers` then listed it, and a created name counts against `limits.consumers_per_topic` even after a delete (`docs/reference.md`); (4) by reading: a longer reason is refused 400 `malformed` with "a reset needs a reason of 1 to 200 bytes and a sequence". Each is handled by a message or exit 2 at the first mistake; (3) is the only one that leaves a trace on the relay (a stray consumer name), and a typo is the case; `tail -consumer NAME` creates a consumer the same way. Prior: A6-18 (answered) concerns bad integer flag usage, not these lines.
- **Disposition.** Held because the text is usage and reference output, which the held list counts, though no flag, verb or exit code changes. Touched held-list item: CLI output (the usage lines and the generated reference).
- **Recommended answer.** Yes: state the constraint where the code enforces it. Confidence: high for (1), (2), (4); medium for (3), whose wording of "created if it does not exist" is the one a reader may weigh. Runner-up: leave the text and let the first failed call teach the rule: lost for (3), where the cost is a stray consumer, not an error.
- **Fix written out.** `cmd/quill-ship/main.go:73`: print the two verbs on two usage lines, `run` without `-reason` and `reset` with `-reason TEXT` (as the package comment at `:4` already does), and say in the `-reason` flag text (`:67`) that it is required for `reset` and ignored by `run`. `cmd/quill-relay/main.go`: in the `tail` flag texts say `-consumer` and `-from` cannot be used together (`:663` and the flag usage strings above it); in `commit`'s summary (`:74`) say "(a consumer that does not exist is created)" and in its flag texts that exactly one of `-next` and `-time` is required; in both `reset` commands' `-reason` flag text say "1 to 200 bytes". Regenerate `docs/reference.md` (`GOWORK=off go run ./cmd/quill-relay reference > docs/reference.md`); `docs/reference.md`'s hand-typed `quill-ship` lines already agree. Tests: `TestTheReferenceIsCurrent`, the `cmd/quill-ship` usage and reference tests and `TestUsageAndErrors`; adjust any assertion that pins the old usage text. `FUZZTIME=0 hack/gate.sh`. Unexecuted: not built.
- **Decisions touched.** None numbered (A6-18 and the A6-11 text pins are the neighbours, answered). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `f1b3718` (docs(cmd): state in the usage and flag text what the code enforces (L1-37)), fix-skeptic FIXED-VERIFIED (reported), and `5ddb057` (docs(cmd): say that only a -from above 0 refuses -consumer on tail (L1-37)). In `f1b3718`: `quill-ship` prints two usage lines, `run` without `-reason` and `reset` with `-reason TEXT`, and its `-reason` text says it is required for `reset` and ignored by `run`; both `reset` commands' `-reason` text says "1 to 200 bytes"; `tail`'s `-consumer` and `-from` texts say they cannot be used together; `commit`'s texts say exactly one of `-next` and `-time` is required and its summary says a consumer that does not exist is created; `docs/reference.md` is regenerated. **The follow-up `5ddb057` was made by the driving session after the fix-skeptic's verdict and was not re-verified by a skeptic:** the skeptic found the `tail` texts too broad, because the code refuses `-consumer` only with a `-from` above 0 (`-from 0` is the default and is accepted with `-consumer`), so the flag texts now say that a value above 0 conflicts; the reference is regenerated again (verified by reading the condition at `cmd/quill-relay/main.go:669`, `*consumer != "" && *from != 0`, and the commit message). Left as it was: decision 76 still says that `Reload` "replaces the limits, without a restart" while adding that the four timeouts change at a restart: true as written, not touched.

### L1-38 Restart-only settings are not marked on the listen and access tags, the topic rows, the daemon's SIGHUP comment, or the reference

- **Claim.** The daemon's comment (`cmd/quill-relayd/main.go:13-15`) and the SIGHUP row of `docs/reference.md:298` say "topics are added and removed; limits, access rules and the relay's keys change, with no restart". These do not change on a reload: the log configuration of a topic that is already declared (the ten `topics.NAME.*` rows), `listen`, and the path in `access`, nor the four timeouts. The reference marks `root`, the four timeouts and the stream and key settings "It changes only at a restart" and not these 12 rows; `internal/config/config.go:35` and `:39` and the topic tags (`:52-61`) carry no such sentence. Also, the flush promise of `config.Async` ignores an ended context (writes nothing after the context ends).
- **Grounds.** Verified by reading by the skeptics and the lens: `Reload` logs "a topic's log configuration changed; it takes effect at the next start" and keeps the log as opened (`server/server.go:320-322`, tested at `server/reload_test.go:121`); `Rules.Reload` opens the path given at start (`server/access.go:49-50`); `changedAtRestart` lists `listen`, `root` and `access` and warns "this setting changes only at a restart" (`cmd/quill-relayd/main.go:412-414`); `docs/userguide.md:442-450` has the right table. The `Async` point is verified by a probe (records logged after the context ended, then `flush(1s)`, wrote nothing); the only non-test caller flushes before cancelling (`cmd/quill-relayd/main.go:135-142`), so it is a wording point with no live path. Prior: `audit-second-pass.md` C5 and `a1-round1/audit-docs.md:50` marked the other fields; `listen`, `access` and the topic rows are in neither record. The daemon does warn on a reload for topics and for `listen` and `access`; the gap is the reference and the daemon's comment.
- **Disposition.** Held because the smallest correct fix edits Go struct tags (`doc:"..."`) and a Go raw string literal (the SIGHUP row, `cmd/quill-relay/main.go:1011`), both non-comment lines, and regenerates `docs/reference.md`, the output of the `reference` verb, which `TestTheReferenceIsCurrent` pins; the fixer's scope was comment-only, and its proof (a diff with no code line) cannot hold. Applying only the comment parts would leave the generated reference and the tags saying what the lens calls wrong and make the daemon's comment disagree with the reference. Touched held-list item: the output of the `reference` verb and `docs/reference.md`.
- **Recommended answer.** Apply it, with the scope widened to allow the text inside `doc:"..."` tags and the SIGHUP row's string. No format, route, flag, default, exported API or decision changes; only prose the reference is generated from, which is currently wrong or incomplete against the code. Confidence: high. Runner-up: the comment parts only (the daemon's comment and the `Async` paragraph): lost, for the disagreement with the reference it would create. Third: leave the reference and rely on the Warn and the user guide: lost, because the reference is where an operator looks for what SIGHUP changes.
- **Fix written out.** (1) `internal/config/config.go`: append " It changes only at a restart." to the `doc` tag of `File.Listen` (line 35), `File.Access` (line 39) and the ten `Topic` fields (lines 52-61: `retention`, `segment_bytes`, `segment_max_age`, `max_bytes`, `max_records`, `min_free_bytes`, `max_payload_bytes`, `max_batch_bytes`, `protected_consumers`, `consumer_ttl`); for `protected_consumers` keep "Consumers created protected when the relay starts" and add the sentence. (2) `internal/config/config.go:258-262` (comment): in the `Async` flush paragraph say the function writes the records still waiting "while ctx has not ended" (after the context ends the writer has stopped and nothing more is written). (3) `cmd/quill-relayd/main.go:13-15` (comment): SIGHUP reads the configuration, the access file and the key files again: topics are added and removed; limits other than the four timeouts, access rules and the relay's keys change, with no restart; `listen`, `root`, the access file's path, a declared topic's log configuration, the four timeouts and the stream and key settings change only at a restart. (4) `cmd/quill-relay/main.go:1011` (the string of the `reference` verb): give the SIGHUP row the same sentence in the same words as `docs/userguide.md:446-450` ("Changes only at a restart": `listen`, `root` and the path of `access`; the four timeouts; the log configuration of a topic already open; `stream_ttl`, `stream_idle`, `streams_per_principal`, `checkpoint_interval`, `key_grace`). (5) Regenerate: `GOWORK=off go run ./cmd/quill-relay reference > docs/reference.md`. (6) Tests: none possible for prose beyond `TestTheReferenceIsCurrent` (`cmd/quill-relay`), `TestTheNamesOfTheFileAreFrozen` (`internal/config`, which freezes field names and not doc text: inferred, run it to confirm) and the `cmd/quill-relayd` reference test, which must pass; also gofmt, vet, `go test -race` on `./internal/config ./cmd/...`, staticcheck, deadcode and `FUZZTIME=0 hack/gate.sh`. (7) `docs/userguide.md:442-450` already agrees; no change. Commit subject: "docs: mark the restart-only settings on the tags, the reference and the SIGHUP text (L1-38)". Unexecuted: not built.
- **Decisions touched.** 26 (reload: its wording, "a topic that is still declared keeps its log as it was opened", is the source of the new text; the decision is unchanged). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `faa9fc9` (docs: mark the restart-only settings on the tags, the reference and the SIGHUP text (L1-38)), fix-skeptic FIXED-VERIFIED (reported; the skeptic ran the daemon and sent SIGHUP for each setting). Applied with the scope widened to the `doc` tags and the SIGHUP string, as recommended, and with two departures from the written-out design that the fix made because the plain sentence would have been false: the `access` tag says a reload reads the file again, so its rules change with no restart, and only its path changes at a restart (the entry would have appended "It changes only at a restart"); the ten topic rows say it changes only at a restart "for a topic that is already declared" (a topic added by a reload is opened with its rows). `listen` carries the plain sentence and `protected_consumers` keeps its own. Also changed: the comment of `Async` (the flush writes the records still waiting while the context has not ended), the daemon's SIGHUP comment and the SIGHUP row of the `reference` verb's text, and `docs/reference.md` regenerated. Decision 26 is unchanged.

---

### Points raised in passing by the wave's fixes and skeptics (no entry, no id)

Each is reported from the party that raised it; none was attacked by a skeptic of its own (the pass record, section 7.3, has the sources). They are listed so the owner can ask for an id and a fix.

- **Strings and generated rows that a documentation-only fix could not touch.** The `Reload` error that calls the compared write timeout "running" and the `limits.wait` row of `docs/reference.md:338` (L1-22); the `stream_ttl` row of `docs/reference.md:352`, which still says "A retry that arrives later is stored again" (L1-24); the producer's Error log text "records it acknowledged earlier are missing" (`client/producer.go:537`) and the shipper's Warn "the relay holds less than this shipper shipped" (`ship/ship.go:223`, pinned by `ship/running_restore_test.go:166` and `:203`), both untrue for a forgotten stream (L1-31, L1-32), and decision 93's sentence to the same effect; the error text at `internal/wire/append.go:74` for a first sequence of 0 (L1-41). Each is a code or generated line; the wording that is wrong is named in the pass record.
- **Code behind the comments that now describe it.** `keys.Create` accepts pins `keys.Load` refuses (3 pins; a zero pin) and a second `Create` will not replace the file; `UpdateContext` checks `MaxPins` and not small order (L1-44). `keystest.Relay.TLS` leaves session tickets on, one line to turn off (L1-46).
- **A change to the code that decides what a relay forgets, kept without an end-to-end gain.** L1-14 (`50c3b0e`) caches the least recently used stream per principal; the ingest lens judged the end-to-end gain below the bar and the invariant risky, the fix-skeptic passed it with a differential test. It is one commit; the owner may want to weigh it (the pass record, section 6.1).
- **Test gaps the new tests left.** `createInPlace`'s write, sync and directory-sync failure paths and its `Remove`; `Rotate` lines 292, 301, 304; the byte clamp of a client's `max_bytes` (`server/read.go:76`), which still survives deletion; sibling short-context client tests under a slow handshake (L1-3, L1-4, L1-51).
- **Two timing-sensitive failures seen once during the fixes, not reproduced and not among the three known tests:** `server.TestLeases` (`lease_lost` at `read_test.go:470`, in a gate run under load, 50 of 50 alone afterwards) and a `ship` test in another gate run (no output kept). A later pass should look at them.
- **Not established.** Which socket held the port in the network crash test's failure (L1-2, FIXED-UNPROVEN, rate not re-measured).

---

## Coverage statement (wave 4, L1)

- **What this section covers.** The 6 entries above. Each is written from the finding data the workflow supplied (the lens's claim, grounds, warrant, backing and rebuttal as triage merged them; the skeptics' verdicts and reproductions; for L1-18, L1-20 and L1-38 the fixers' HOLD outcomes, with their reasons and written-out fixes) and from the lens reports named in the pass record. The recommended answers are mine where the fixers gave none (L1-12, L1-36, L1-37) and the fixers' where they gave one (L1-18, L1-20, L1-38), restated with a confidence and runner-ups. I re-ran no reproduction and built no fix.
- **Lines I re-read in the checkout as it is now (`main` at `e668467`).** The rows 52 and 75 of `docs/design/decisions.md` (row 39 at its first words); the doc of `syncLinger` and the loop at `server/topic.go:24-34` and `:186-200`; `server/read.go:95-125`; `openStore` and its callers in `cmd/quill-relay/main.go`; the usage and flag lines of `cmd/quill-ship/main.go` and the summaries and the `tail` and `commit` checks of `cmd/quill-relay/main.go`; a grep for `ReadWait` and for the `-init` message in `docs/` and the tree. Every other line cited is as the lens or skeptic gave it at `02d957f`, not re-read.
- **Not run (by me, or by anyone in the wave).** Every "Fix written out" above; the Linux A/B at 256 followers that L1-20 recommends; a Linux run of the L1-18 variants; the generated reference after any of the L1-37 or L1-38 changes; a host with more than two cores for L1-12.
- **Not in this ledger.** The 41 items fixed (30 FIXED-VERIFIED, 11 FIXED-UNPROVEN), the refuted L1-13, the two prior items (L1-9, L1-15), the four open items of the second table and the measurements: they are in the pass record. L2 has not run.
- **Open after this wave.** All 6 entries. Waves 1 to 3 are as their own sections say (A4-7 applied in part; A5-12 and A5-26 open). *Added 2026-11-28: all six entries are answered; their answer lines say what was applied.* *Added 2026-11-30: of the four items open without being held, L1-10 landed and L1-54 was closed by decision; the other two had landed already.*

---

## Wave 4 (L2)

Wave 4 (W4) part 2 ran lens L2, test, benchmark and hardening: the coverage ledger on macOS and Linux, the fuzz inventory, the resource bounds, five isolation invariants and a mutation run of 688 mutants in eight lenses, with the fixes of what they found. It examined the tree at commit `bd4fadf` (`v0.1.5-167`); its full record is [../passes/test-benchmark-hardening.md](../passes/test-benchmark-hardening.md), which holds the measurements, every candidate with its verdicts and reproduction, the 23 fix commits (on `main` at `29278e1`; one test-only commit, `e8fd842`, followed), and the defects log and the harness inventory. **L1, the first part of wave W4, is a separate record and a separate section of this ledger (above); this section is L2's alone.**

**The wave held 5 entries: L2-45, L2-50, L2-52, L2-57 and L2-75.** Four were held by triage's semantic flag (L2-45, L2-50, L2-52, L2-57: CLI output, a numbered decision's wording, an authorisation outcome, an authentication outcome); one came back HOLD from its fixer (L2-75). **On 2026-11-28 the owner took the recommended answer of all five ("take recommended") and all five were applied, each in its own commit with its fix-skeptic's outcome: L2-45 in `479ad57`, L2-50 in `1ae019c` (three rounds), L2-52 in `a45f39c` (three rounds), L2-57 in `6ee872d` and L2-75 in `5b29fb4`.** The closeout added a sixth entry, L2-93, for wording that the approved fixes left stale; its answer was open on 2026-11-28 and it was applied on 2026-11-30 (`f2e0ef1`). The text of the five entries, from claim to "Fix written out", is as the wave wrote it at `bd4fadf` and is not revised; each "Owner's answer" line says what was applied and where it differs from the written-out design. More items were open without being held for the owner, because no owner decision is needed: 11 test gaps whose fixes were rejected twice and discarded, and 8 candidates of the fuzz re-run that were not triaged (L2F-2 was then fixed in `e8fd842`, so 7 are open; one of them, L2F-1, the lens flagged semantic); they are in the second table below. **Of the 11 test gaps, 10 were landed on 2026-11-28 (`d8a53fd`: L2-54, L2-55, L2-59, L2-60, L2-63; `3c27de4`: L2-9, L2-32, L2-87, L2-88, L2-89), L2-58 is fixed in part (`bbeb8ef`) and its remainder is open, and three new test gaps were found in the work (L2-90, L2-91, L2-92): 4 test gaps were open then.** *Update 2026-11-30: none of the four is open (L2-58's contexts were converted in `ed2e024`, closed only for those; L2-90 to L2-92 landed in `a319a7c`), L2F-1 was fixed (`193815f`), L2F-3 to L2F-7 are fuzz targets in the tree (`bee4214`, `42e8e78`), L2F-8 was decided (no seam), and two ids were added and landed (L2-94, L2-95): the second table of this section says each.* All five entries are of class new, and none argues against a protected decision. **If the owner answers "yes" to the recommended answers, none of the five changes a numbered guarantee; L2-45 changes CLI output, L2-57 (as an option) an authentication outcome by up to one second, L2-52 (as an option) adds authorisation outcomes on existing statuses, and L2-75 adds a second transport to the client.** As answered, L2-45 changed CLI output; L2-57 and L2-52 took their documentation options, so no authentication or authorisation outcome changed; L2-50 reworded decision 70 and the places that repeat it; and L2-75 added the client's second connection (the "lease lane").

All five are low or info by the skeptics. L2-45 and L2-52 are PLAUSIBLE (L2-52's second skeptic CONFIRMED by a run; the first read the code and ran nothing), L2-50 and L2-57 are CONFIRMED, and L2-75 is PLAUSIBLE (its first skeptic reproduced a mechanism and could not reproduce the failure under load; its second reproduced the failure twice on the unmutated tree, and its fixer found the cause). The recommended answers are the writer's, derived from the lenses', skeptics' and fixers' data, except L2-75's, which is its fixer's; I re-ran no reproduction and built no fix. Every "Fix written out" below is a design, not a patch, as the wave left it.

**Labels** follow waves 1 to 4: *verified* means read or run by the named party; *reported* is a document or a run not repeated by me; *inferred* names what it rests on. Line numbers are as the lens or skeptic cited them at `bd4fadf`; 23 commits landed after it (none of them touched the lines cited here except where an entry says so), so re-read a line before relying on one. I re-read, in the tree at `29278e1`: `docs/protocol.md` lines 583 to 586 (the 503 codes) and the 20 s wording of decision 70 is as the skeptics cited it (not re-read); the rest is as the data gives it.

**Protected decisions in this wave.** Evidence against decisions 2, 3, 12, 18, 19, 25 or 27 is reported and never acted on. **No entry argues against any of them.** Decisions the recommended answers would amend or touch: 70 (L2-50, wording), 68 and 91 (L2-57, as the neighbour of the grace rule), and A5-7, an accepted fix, for L2-75; none is on the protected list.

### Summary of wave 4 (L2)

"Skeptics" is the severity each of the two skeptics gave. "Final" is the final verdict.

| Id | Title | Kind | Skeptics (severity) | Final | Why held | Answer |
|---|---|---|---|---|---|---|
| L2-45 | printable/printableLines leave invisible printable characters in relay-supplied text (cmd/quill-relay/main.go:200) | hygiene | low, low | PLAUSIBLE | the fix changes CLI output (names that carry an invisible character print escaped) | taken 2026-11-28; applied in `479ad57` |
| L2-50 | A silent connection is closed at 10 s by header_timeout; the 20 s auth_timeout applies only to a connection that keeps asking | doc | low, low | CONFIRMED | it rewords a numbered decision (70), a `scope.md` table row and comments and a field doc | taken 2026-11-28; applied in `1ae019c` |
| L2-52 | A request in flight when a principal is revoked or its access reloaded is not cut | security | low, low | PLAUSIBLE | a hard cut adds authorisation outcomes on existing statuses; the documentation form rewords a promise and `enrol revoke`'s output text | taken 2026-11-28; applied in `a45f39c` (documented: option B) |
| L2-57 | A rotation's grace is truncated to the second and ends up to one second early (internal/keys/store.go:513) | hygiene | info, info | CONFIRMED | rounding the grace up changes an authentication outcome by up to one second (decisions 68, 91) | taken 2026-11-28; applied in `6ee872d` (documented: option 2) |
| L2-75 | Two one-off failures seen in loaded mutant runs that did not reproduce alone: client.TestConsumerLease and the TTL test | hygiene | low, low | PLAUSIBLE | every fix removes the documented recovery of an accepted fix (A5-7) or adds a second transport: feature-sized | taken 2026-11-28; applied in `5b29fb4` |
| L2-93 | Wording that the approved fixes of 2026-11-28 left stale: decisions 66 and 80, `auth-options.md`, a Go doc comment | doc | not attacked | not attacked (found at the closeout) | it rewords two numbered decisions (66, 80) | taken 2026-11-30; applied in `f2e0ef1` |

Severity notes. All five are low or info. L2-75 is the only one that is a defect of the product's behaviour for a healthy user (a consumer's read or commit can fail when the relay is slow to answer a lease renewal), and it was filed as an info-level "one-off flake" before its skeptics reproduced it. L2-52 is the only security finding of the wave and is bounded (one response per request; 8 appends and 16 waiting reads per principal). Nothing here loses a record, weakens a numbered guarantee or changes a byte on the wire or in a stored file.

**Open without being held for the owner** (the pass record, sections 8.2 and 10.3, says what each needs). *The state column is of 2026-11-30: every row that was open on 2026-11-28 has since landed, been closed or been decided, as the rows say; the rows L2-94 and L2-95 are new.*

| Id | Title | State | What is needed |
|---|---|---|---|
| L2-54, L2-55, L2-59, L2-60, L2-63 | five server test gaps (no test of the authorisation-before-lookup order; no test that a read does not stop an append; four boundary assertions; a test that derives its expectation from its constant; six `rebuild` and `streams` boundaries) | **landed 2026-11-28 in `d8a53fd`**, FIXED-VERIFIED (reported: the "look up before the Authorizer" mutant is killed in all 12 topic handlers; the literal 34 is quill v0.2.1's own per-record charge, at `append.go:25` of that release), after the unit had been rejected twice and discarded (the first attempt added the missing `GET <topic>/consumers` row) | none |
| L2-58 | server tests that fail by hanging instead of asserting (the linger, stalled-sink and gap-sink tests, `TestReadBounds`' wait, `TestConcurrencyBounds`, and a corrupted table) | **closed 2026-11-30 for the contexts converted, in `ed2e024`** (after `bbeb8ef` of 2026-11-28, fixed in part; the narrowing of that commit's message was not re-verified by a skeptic). `testCtx(t)`, a context with a 15 s deadline cancelled by `t.Cleanup`, replaces 36 of the 50 `context.Background()` sites in `server/*_test.go` (verified: `git grep -h 'context.Background()' <commit> -- 'server/*_test.go' \| wc -l` prints 50 on `34a2725` and 15 on `ed2e024`; the 15 are 14 left on purpose and `testCtx`'s own base, inferred; the 14 are named in the commit message: contexts a test cancels itself, ones that already carry a deadline, the linger test's synctest bubble, the crash helper process, and the `Sync` of the fault log). The corrupted-table mutant (`s.HWM = first+n-2` in `Table.Advance`) no longer ends in "panic: test timed out" in any of 231 top-level tests run one per process (3 did before; reported, the fix-skeptic). FIXED-VERIFIED. **Closed only for the contexts converted and only shown for that one mutant:** raw `tls.Dial` and `net.Dial`, `plain.Client().Post` and client calls that take no context are unbounded and were not audited. The commit message was narrowed after the verdict and **not re-verified** | none for the contexts converted; the unbounded calls named are unaudited |
| L2-9, L2-32, L2-87, L2-88, L2-89 | five `cmd/quill-relay` test gaps (the backpressure retry of `append`; `tail -consumer` commits before it prints; three flag boundaries; DEL in the JSON output; three behaviours of `append`'s reports) | **landed 2026-11-28 in `3c27de4`**, FIXED-VERIFIED (reported: 22 named mutants, all killed by the skeptic), after the unit had been rejected twice and discarded; the tests of the discarded `dbf4655` were landed and the tests for L2-89 added. One test, `TestAnInputErrorIsNotReportedAsTheSignalThatCameAfterIt`, uses a context whose `Err()` returns nil only while `appendEach` is on the stack: a legitimate model of a real few-instruction window, mildly coupled to the function's name; judged FIXED-VERIFIED | none |
| L2-90, L2-91, L2-92 | `appendLines` survivors: the counting and ordering of the report (X02, X03, X04, X11, X17), the dial error returned as `nil` (X25: an unusable key file exits 0 silently), and `fs.Arg(0) != "-"` dropped (X27) | **landed 2026-11-30 in `a319a7c`**, FIXED-VERIFIED in round 2 (round 1 did not pin the order of the report). Four new tests in `cmd/quill-relay/appendwait_test.go`: `TestAnInputErrorAfterARefusedRecordIsReportedWithEachCauseOnceAndInOrder`, `TestACloseErrorThatNoOtherCauseRepeatsIsReportedLast`, `TestAppendWithAnUnusableKeyFileFails` and `TestADashAsTheFileReadsStandardInput` (verified: `git show a319a7c` adds those four functions and one helper). Of 28 mutants of `appendLines` (reported, the skeptic) 27 are killed on the commit; X11 and X17 are now pinned (X17 needed a scenario in which `closeErr` survives the dedupe); X25 (L2-91) and X27 (L2-92) are killed. **One survivor, D3** (the dedupe keeps only the `syncErr` clause; the fixer's "M3"), was judged equivalent by reading `client/producer.go` and is **not proven** equivalent. X03 is described nowhere in the record, so no claim is made about it. L2-90, L2-91 and L2-92 are closed | none; D3's equivalence is unproven |
| L2-91 | see L2-90 | landed in `a319a7c` | none |
| L2-92 | see L2-90 | landed in `a319a7c` | none |
| L2F-1 | `keys.ValidAddr` accepts a bracketed host that is not IPv6; `issue` and `keygen -relay` mint tokens that `Enrol` refuses | a bug found by `FuzzValidAddr`; **fixed 2026-11-30 in `193815f`** (fix(keys): a bracketed host must be an IPv6 address, so a token never names an address that cannot be dialled (L2F-1)), FIXED-VERIFIED. `keys.ValidAddr` requires a bracketed host to be IPv6 with no zone; `FuzzValidAddr` (new, in `internal/keys/addr_test.go`) and the oracle of `FuzzParseToken` (a token that parses names an address that is one URL host as it stands) pin it; `docs/protocol.md` is reworded. The skeptic's checks (reported): a table of 127 addresses, 14 verdicts changed, all bracketed non-IPv6 and none dialable before; a differential over 3 million random strings; no stored data is re-validated. The lens had flagged it semantic (the accept set of a token and of two CLI verbs narrows, only for inputs that could not be used); the owner's blanket approval of 2026-11-30 covers it | none |
| L2F-2 | `FuzzHandler`'s status table lacks 408 and the four 503 codes; its shared relay fails it on a correct answer; **the final gate's first run went red on it** | a test defect of a target L2 added; not triaged; **fixed in `e8fd842` after the workflow ended** (FIXED-VERIFIED by a fix-skeptic) | add the five codes to `handlerStatus` (test file only): done |
| L2F-3, L2F-4, L2F-5 | the router on a raw path, the bounds of a read as text, and the two request bodies `FuzzDecodeControl` does not reach | **landed 2026-11-30 in `bee4214`**: `FuzzRoutePath` and `FuzzReadQuery` (`server`) and `FuzzDecodeRequests` (`internal/wire`), with a test-ledger row; `494e190` added one sentence to that row naming the swap of the offset and records handlers the target cannot tell, written by the driving session and **not re-checked**. **FIXED-VERIFIED in round 3** of the fix-skeptic (round 1: the claim that a path that is a route gets its handler was not shown; round 2: a false alarm, found by a three-minute `-race` run: the target read `Stat().Topics[..].Log.Head`, and A5-26's `LogUnread` made it 0 on a loaded machine, fixed by `routeFuzzHead` in `server/fuzz_route_test.go`, which asks `Stat` again until `LogUnread` is false; the ledger row had overclaimed). What the targets kill (reported): every swap among the head, stat, streams, consumers, offset-of-topic-list and records handlers is killed by the seed corpus, **except** that the target cannot tell which handler served a refusal on the consumer, lease, commit, reset and append routes (swaps among those survive), nor a swap of offset and records (each answers 400 to a request with no query), and a lease answer with an extra member survives; the byte-bound off-by-one and the three read clamps are killed by seeds (`from=13`, `max_bytes=494`); two mutants are equivalent or unobservable. 60 s and 3 minute `-race` runs were clean (millions of executions; `FuzzReadQuery`'s engine rate collapses to 0 per second while it "minimizes", 60 s by default, and holds about 36,000 per second with `-fuzzminimizetime 1x`; the gate's 20 s gets 100,000 to 1.9 million executions). **A finding of the target:** Go 1.27.4's `http.ServeMux` matches no wildcard against a segment spelt exactly `%2F` or `%2f`, so `GET /v1/topics/%2F/head` is 404 `unknown_route`, not `unknown_topic`; harmless, written into the oracle | none |
| L2F-6, L2F-7 | the client's pin rule (`identity.learn`) and the keyed handler (the lens's P8) | **landed 2026-11-30 in `42e8e78`**: `client.FuzzLearn` and `server.FuzzKeyedHandler`, FIXED-VERIFIED (reported). `FuzzLearn`: 16 mutants of `identity.learn`, 15 killed by seeds and 1 by a fuzz run; five of them survive the whole existing client suite, so the target adds coverage over `TestThePinsFollowTheRelay`. `FuzzKeyedHandler`: 14 callers; the rights model is written by name without calling `Rules`; mutants that skip the access check in any verb, leak, accept a revoked or expired key, drop `Relay-Next-Pin`, answer 5xx or give a stranger a 200 are all killed by seeds, and each survivor is killed by an existing test. **Limits (reported):** the access oracle is one-sided (an allowed request answered 403 passes); no valid enrolment secret is reachable; the "shown another key" announce branch is never fuzzed | none |
| L2F-8 | `FuzzStoreOps` executes about 16 inputs a second, so the gate's 20 s explores little | **decided 2026-11-30 by the owner's delegate, from the recommendation: no seam; the target is not changed** (`42e8e78` records the reason in the test ledger and in `untestable-without-x.md`). Measured (reported; macOS, a loaded machine): about 36 executions a second (20 to 45) because `Store.change` calls `atomicfile.WriteFile` (`internal/keys/store.go:400`), which syncs unconditionally (`F_FULLFSYNC` on macOS); with both syncs removed in a scratch copy, 245 to 1,150 a second. There is no test-side seam: any seam, even a package variable, is a production change. A tmpfs `TMPDIR` on Linux was not tried | answered 2026-11-30 (later that day): **the owner took the recommended answer, no seam**; the target is unchanged |
| L2-94 | `TestTheSyncLingerLetsQueuedRequestsShareTheFlush` ran red under load (no ledger id before; named here) | **landed 2026-11-30 in `34a2725`**, FIXED-VERIFIED. The old test failed 83 of 2,400 runs under 8 parallel copies and 2 of 300 alone (reported). The cause was in the test: the linger is up to ten timer sleeps of a tenth of a millisecond (verified in `server/topic.go`), about 1.2 ms of wall clock, and a queued request's append stalled 1 to 2.5 ms, so the first request left the linger early; not a relay defect. The test now runs in a `testing/synctest` bubble: 0 failures in 2,400 under the same load (reported). **What the new test pins and what it does not:** that the wait exists and that it ends on arrivals; **not** its length or its sleep count (one sleep passes as well as ten, and a shortened linger passes; the old test did not reliably kill those either, no other test or benchmark pins the length, and decision 75 keeps the linger as a measurement). The comment of the test (the failure counts, "one sleep passes as well as ten") was edited after the verdict and **not re-verified by a skeptic** | none |
| L2-95 | the relay process of the client crash test made a `relay-client-test*` temporary directory per kill and nobody removed it (no ledger id before; named here) | **landed 2026-11-30 in `8531dee`**, FIXED-VERIFIED (reported): 983 directories per `go test -count=1 -run TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce ./client`, 961 per `go test -race ./client`, 0 after. `TestMain` skips the temporary-directory setup when `QUILL_RELAY_NETCRASH_ROOT` is set (verified in `client/helpers_test.go`). Found while the recipe of L1-10 was checked. Risk: exporting that variable in a shell breaks the client test package; it did before, so it is not a regression | none |

### L2-45 `printable` and `printableLines` leave invisible printable characters in relay-supplied text

- **Claim.** `printable` (`cmd/quill-relay/main.go:200`) escapes only what `strconv.IsGraphic` rejects, so a relay can put U+FE0F, U+2800, U+3164 or U+034F in an error message, a consumer name or a stale-consumer name and the terminal draws nothing; the record printer escapes this class through `invisible()` (`main.go:605-608`, used only by `appendQuoted` at `:566`).
- **Grounds.** Reported (the fuzz lens, in its first run: its new target `FuzzPrintable` failed on seeds 19 to 22, and passed with the clause switched off; both skeptics PLAUSIBLE, low). Verified by both skeptics by running a test in a copy: `printable` returns its input unchanged for the four characters (same=true), while U+202E and BEL are escaped as the doc comment says; `strconv.IsGraphic` is true for all four (U+FE0F is Mn, U+034F is Mn). The call sites are `main.go:185` (the error text), `:358` (topic names), `:763` (stale consumers), `:856` (a consumer's name) and `:1075` (the principal on `enrol`); the client returns the relay's decoded strings unchecked (`client/client.go:499`, `client/reader.go:314, 356`) and `ValidName` (ASCII `[a-z0-9_-]`) is not applied to them client-side. **Rebuttal (the lens's).** U+FE0F is legitimate in emoji; names are `ValidName` ASCII for an honest relay; the relay is already pinned and trusted; no terminal control sequence gets through (BEL, escape and bidi controls are escaped). Neither skeptic could show that any guarantee stops or that a gain exists; the second skeptic did not run `FuzzPrintable` (it was not in the main tree then). The scenario: a hostile relay answers a consumers list with two names that differ by a trailing U+3164 and the operator sees two identical lines.
- **Disposition.** Held because the fix changes CLI output: the printed form of any name that contains an emoji variation selector or one of the other default-ignorable characters changes. Touched held-list item: CLI output. `FuzzPrintable` (`aab17d8`) was added without the invisible-character clause for this reason.
- **Recommended answer.** Yes: escape them, as the record printer does. Confidence: medium (the cost is the printed form of legitimate emoji names, which an honest relay cannot produce because names are ASCII; the gain is only against a hostile relay, which the threat model treats as untrusted, A3-12 and A3-16). Runner-up: leave the code and document it (the second skeptic's option 2: one sentence in the `printable` comment and in `docs/reference.md` that default-ignorable and invisible printable characters are kept, because names from an honest relay are ASCII and the relay is pinned): lost, because the record printer already escapes the class and a second rule for the same text is a trap. Third: restrict relay-supplied names to ASCII at the client: lost, a wider change.
- **Fix written out.** `cmd/quill-relay/main.go`: in `printable` (`:200-219`) treat `invisible(r)` as `!strconv.IsGraphic(r)`, both in the `strings.IndexFunc` early-return test and in the escape branch (`r >= utf8.RuneSelf && invisible(r)`), escaping with `strconv.QuoteRuneToASCII` as the existing branch does; `printableLines` follows. Tests: add rows for U+FE0F, U+2800, U+3164 and U+034F to the printer's table test, and restore the invisible-character clause of `FuzzPrintable` (`cmd/quill-relay/fuzz_printable_test.go`, whose comment says it waits for this) so the four seeds pass. Documents: `docs/reference.md` if it states the printed form of a name (a grep is part of the fix); a line in the pass record's section 10.1. Check: `FUZZTIME=0 hack/gate.sh`, then 3 minutes of `FuzzPrintable`. Unexecuted: not built.
- **Decisions touched.** None numbered. A3-12 (the CLI prints relay-supplied strings to the terminal unescaped, applied) and A3-16 (the record printer's invisible characters, applied) are the neighbours and neither covers `printable`.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `479ad57` (fix(relay): escape characters that draw nothing in relay-supplied text, as the record printer does (L2-45)), fix-skeptic FIXED-VERIFIED (reported). `printable` (and `printableLines` through it) escapes everything `invisible()` holds, through one new helper, `unprintable` (`!strconv.IsGraphic(r) || invisible(r)`). The cost the entry named is paid: the printed form of 268 runes changes (reported by the fix-skeptic: Mn 263, Lo 4, So 1), including every emoji with a variation selector (U+FE0F); a ZWJ sequence is unchanged, because U+200D was already escaped as a format character. `FuzzPrintable` now asserts the class; its oracle calls `invisible()`, so the assertion is circular for the class itself, and the class is pinned by table rows for 5 of the 10 ranges the fix-skeptic counted (a mutant that drops 0x2800 from `invisible()` is killed by the table alone; a probe over the go1.27.4 tables gives 14 maximal runs of `invisible()`, the four extra being unassigned default-ignorable code points, which the L2 record's section 18 lists). `docs/reference.md` gains one phrase, "characters that draw nothing". **Left open for the owner:** decision 80 of `docs/design/decisions.md` says relay-supplied text "is printed with control characters escaped": still true, now incomplete; it is a numbered decision and is in entry L2-93.

### L2-50 A silent connection is closed at 10 s by `header_timeout`; the 20 s `auth_timeout` is reached only by a connection that keeps asking

- **Claim.** `docs/design/scope.md:152` ("A connection with no authenticated request | closed after 20 s (decision 70)"), decision 70 (`docs/design/decisions.md:78`: "within `Limits.AuthTimeout` (20 s)"), the field doc at `internal/config/config.go:75`, the comment at `server/http.go:46-48` and the `Serve` doc at `server/serve.go:30` give 20 s as when a connection with no authenticated request is closed; a connection that completes the handshake and sends nothing is closed at 10 s.
- **Grounds.** Reported (the resource lens; both skeptics CONFIRMED, low). The lens: a bound key that sends nothing was closed at 10.0 s; a key with headers trickled one byte per 2 s at 10 s; an unbound key that posted `/v1/enrol` every 4 s was closed at 20 s after five 403s. Skeptic 1 (verified): a test that completes the mutual-TLS handshake with an enrolled key and sends nothing, on the default limits: "closed after 10.001060792s: EOF". Skeptic 2 (verified, scaled): `HeaderTimeout` 1 s and `AuthTimeout` 6 s, a silent connection closed at 1.001 s (the defaults were not re-run; the same ordering gives 10 s against 20 s). Mechanism (verified by reading): `server/serve.go:49` passes `ReadHeaderTimeout: lim.HeaderTimeout` (default 10 s, `server/http.go:99`) to `http.Server`; `serve.go:136` arms a separate 20 s timer with `time.AfterFunc(authTimeout, lc.timedOut)` at accept, stopped only by `authenticated()` (`serve.go:146`); that `net/http` applies the header deadline to the handshake and the first request read is inferred from the observed behaviour. The existing test sets `AuthTimeout` to 300 ms (`server/auth_test.go:1010`), below the 10 s, so it never meets the interaction. **Rebuttal.** A stricter close harms nobody.
- **Disposition.** Held because it rewords a numbered decision (70) and a table row of `scope.md`; no behaviour changes. Touched held-list item: the text of a numbered decision.
- **Recommended answer.** Yes: reword in the five places, change no code. The sentence: "a connection that sends nothing after the handshake is closed at `limits.header_timeout` (10 s by default), because the header read deadline fires first; `limits.auth_timeout` (20 s) bounds a connection that keeps sending requests that are not authenticated". Confidence: high (two skeptics, one a run at the defaults). Runner-up: lengthen `header_timeout` to 20 s so the documents are true: lost, it weakens a bound for no reason. Third: leave it: lost, the documents then state a bound the relay does not have.
- **Fix written out.** `docs/design/scope.md:152`: "closed after 20 s (10 s if it sends nothing after the handshake: `limits.header_timeout` covers it first; decision 70)"; `docs/design/decisions.md` row 70: the same parenthetical, with "(amended <date> on the owner's approval of L2-50)" in the status column as the earlier amendments do; `internal/config/config.go:75` (the field doc, from which the reference is generated: regenerate `docs/reference.md` and check `TestTheReferenceIsCurrent`), `server/http.go:46-48` and `server/serve.go:30`: the same wording. Optional test: a silent post-handshake connection with `HeaderTimeout` much larger than `AuthTimeout` and, separately, much smaller, so each timer is shown to close it. `FUZZTIME=0 hack/gate.sh`. Unexecuted: not built.
- **Decisions touched.** 70 (wording only; its rule, the 20 s bound on a connection that keeps asking, is unchanged). None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied in `1ae019c` (docs(limits): a connection that sends nothing or never finishes its headers is closed at the shorter of header_timeout and auth_timeout (L2-50)), fix-skeptic FIXED-VERIFIED on its **third** round. **The wording that landed is wider than the entry's sentence:** a connection that sends nothing (before or after the handshake) or never finishes its headers is closed at the shorter of `limits.header_timeout` (10 s by default) and `limits.auth_timeout` (20 s by default). Changed: `docs/design/scope.md:152`, decision 70 (amended 2026-11-28 on the owner's approval of L2-50), the `AuthTimeout` doc tag and `docs/reference.md`, the comments in `server/http.go` and `server/serve.go`, `docs/protocol.md` (near line 355) and `docs/userguide.md` (the list near line 879 and the log section near line 644; lines as read in the tree at `3c27de4`). Round 1 found the entry's sentence true only when the header timeout is the shorter; round 2 found "no answer at all" false where `net/http` writes a 400 for a cut inside the request line or a header name, and the raw-TCP peer without TLS omitted; round 3 passed on a measured 11-case table at three orders of the two timeouts (reported). A precision nit is left: a cut just before a header line's final LF also gets a 400. Decision 70's rule, the 20 s bound on a connection that keeps asking, is unchanged.

### L2-52 A request in flight when a principal is revoked or its access reloaded is not cut

- **Claim.** Authentication and authorisation are decided once, at admission. An upload admitted before the revocation completes and is stored (up to `read_timeout`, 2 min by default) and a long poll admitted before it returns records written after it (up to `wait`, 30 s by default).
- **Grounds.** Reported (the isolation lens, invariant e; both skeptics PLAUSIBLE and CONFIRMED, low). By reading, skeptic 1 (nothing was executed; the lens's reproducers are not in the tree): `s.authenticate(r)` at `server/http.go:405`, the principal stored in the request context at `:453` and read back by `route()` at `:588`; `handleAppend` calls `c.allow(OpAppend, ...)` at `:646` and then `c.readBody` at `:657`, with no `allow` or `authenticate` between them; `ReadTimeout` is wired at `server/serve.go:50`; `handleRecords` calls `c.allow` at `server/read.go:44`, then waits in `log.ReadWait` (`:100-114`), and on a wake takes a slot and scans without asking again. By a run, skeptic 2 (a throwaway test with a flipping authenticator and authorizer, real `Handler()` behind a TLS 1.3 server): a new append after the revocation 401; an in-flight append finished 1.517 s after the revocation: **200, three records stored under the revoked principal**; a new read 401; an in-flight poll returned 522 ms after the revocation with 200 and the record an other principal appended. The lens's own runs: 1.5 s and 331 ms, bindings revocation and access reload both. The skeptic's limits: test fakes, not a real `keys.Keys` store with `enrol revoke` against a built binary (inferred the same); an access-file reload not run (inferred the same shape, since `c.allow` is the only `Authorize` call on these two routes); the full 2 min and 30 s bounds not run. **Bounded by** `limits.per_principal` (8 requests) and `limits.waiting_per_principal` (16), one response per request. **Rebuttal (the lens's).** The documents promise refusal "from the next request" (`docs/protocol.md:327-329`; `cmd/quill-relay/main.go:81, 1199`); no earlier record covers it (`a3-threat-model.md` has none; A3-8 is about restores).
- **Disposition.** Held because a hard cut (a re-check after the body and after the wake) adds authorisation outcomes on existing statuses (a 401 or 403 where today there is a 200) and a second `Authorize` call per request on the hot path, and the documentation form rewords a promise and the text `enrol revoke` prints. Touched held-list item: an authorisation outcome, and CLI output for the text.
- **Recommended answer.** Document it now (the skeptic's option B), and take the hard cut (option A) only if the owner wants revocation to cut a request already admitted. Confidence: medium. The sentence: "a request that was admitted before the revocation completes, for up to `read_timeout` (an upload, 2 minutes by default) or `wait` (a long poll, 30 seconds by default); a request that starts after it is refused". Runner-up: option A, a `c.recheck()` after `readBody` and after the wake: lost for now, because the exposure is one response per request and capped by the per-principal limits, the cost is a second lookup on every append and read; it is the right answer if a stolen key is part of the owner's model for revocation. Third: leave the promise as it is: lost, it is inaccurate by up to two minutes.
- **Fix written out.** Option B: `docs/protocol.md` near `:327-329`, the `enrol revoke` summary and output text (`cmd/quill-relay/main.go:81, :1199`), and the user guide wherever it says "from the next request": add the sentence above. Option A: in `handleAppend` after `c.readBody` returns, call a new `c.recheck()` that re-runs `s.authenticate` against the request's TLS state and `c.allow(OpAppend, ...)`, returning the same 401 or 403 outcomes that exist today (the revoked key's refusal keeps `Connection: close`); in `handleRecords`, call it after `ReadWait` returns nil and before the second scan (`server/read.go` near `:109`); authentication must be re-checked on that path too, because a revocation is a binding change and not an access change; a reload that narrows access gets the same effect through `c.allow`. Tests: the two reproducers as server tests (a slow upload and a long poll, revoked or reloaded mid-flight, asserting 401 or 403 and no records stored), run under `-race`; the existing revocation tests must pass unchanged. Documents: `protocol.md`'s order of checks; the threat model's entry for a revoked key. Unexecuted: neither option was built.
- **Decisions touched.** None numbered. The text "from the next request" in `docs/protocol.md` is what option B changes. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied as option B, the documentation form, in `a45f39c` (docs(relay): state the window in which a revocation does not cut a request already admitted (L2-52)); option A, a hard cut, is not taken. Fix-skeptic FIXED-VERIFIED on its **third** round (reported). A request admitted before a revocation is not cut: an upload completes for up to `read_timeout` (2 minutes by default) and a long poll for up to `wait` (30 seconds by default); a request that starts after the revocation is refused 401. Changed: the `enrol revoke` help and the line it prints (CLI output: the owner approved the wording), `docs/reference.md`, `docs/protocol.md` (with a row in its changes table), `docs/userguide.md`, `docs/architecture.md` and `docs/executive-summary.md`. The access-file sentence says: a request for a topic that the rules no longer allow is refused with 403 once the reload has applied; `GET /v1/topics` and a key rotation are not governed by the access file. The lease sentence says: a request made under the lease and admitted before the revocation (a poll, a commit or a renewal) renews it when it ends, so the lease lasts until the last such request ends and then `limits.lease`; a request with a slow body can end up to `read_timeout` after admission (a verified upper bound on a real relay, reported: a take within 3.0 s of the last request's end at a lease of 3 s). New deterministic tests in `server/revocation_inflight_test.go`: `TestARevocationDoesNotCutARequestAlreadyAdmitted` and `TestAnAccessReloadDoesNotCutALongPollAlreadyAdmitted`; what a reload does to an upload already in flight is not pinned and not stated, because the moment its check passes cannot be observed. **Not re-verified:** round 3 rejected one sentence, "A poll ends within two thirds of `limits.lease`" (the wait is cut to two thirds, but the poll ends when its answer is written, so a slow reader can hold it up to `write_timeout`, 150 s by default); the driving session **deleted that sentence** rather than hold the item, which the stage rule (a doubly rejected fix is held) would otherwise have required, and the final edit was not shown to a skeptic. **Still false-looking and left for the owner** (entry L2-93): decision 66's rationale, `docs/design/auth-options.md:76-77`, the comment at `server/keys.go:49`, and the lines of `docs/audits/reference/threat-model.md` that say the old key got 401 "on the next request".

### L2-57 A rotation's grace is truncated to the second and ends up to one second early

- **Claim.** `internal/keys/store.go:513` computes `end := now.Add(s.grace).Unix()`, which rounds down, and a key is refused when `now.Unix() >= Expires` (`:301` or `:305`), so a key lives between `grace - 1` s (exclusive) and `grace`; tokens round up (`expiry`, `:296-303`, used at `:474`), so the two rules are inconsistent.
- **Grounds.** Reported (the isolation lens; both skeptics CONFIRMED, info). The lens: `TestIsoEGrace`, grace 2 s, 12 trials with a random phase against the second boundary: first refusal after 1.04 to 1.81 s, 0 accepted after the first refusal. Skeptic 2 (verified, a scratch test with a fake clock): grace 2 s redeemed at T+0, T+0.5 s and T+0.999 s: first refusal after 2 s, 1.5 s and 1.01 s. The documents: `docs/protocol.md:413` says the old key expires "`grace_s` seconds later", decision 68 says it retires "after the grace period (24 h)"; neither says whole seconds or rounded down, and `docs/reference.md:354` (the grace) likewise. No guarantee G1 to G10 is affected. **Rebuttal.** The error is at most 1 s, on the safe side, and negligible at the 24 h default (`DefaultGrace`, `store.go:121`). The existing test (`TestRotationRetiresTheOldKeyAfterTheGrace`, `internal/keys/store_test.go:353`) uses a whole-second clock and cannot see it.
- **Disposition.** Held because rounding up changes an authentication outcome by up to one second, and decisions 68 and 91 state the rule. Touched held-list item: an authentication outcome (for option 1); text only for option 2.
- **Recommended answer.** Document it (option 2): the code is right on the safe side and the smaller change is wording. Confidence: medium. Runner-up: round up as tokens do, `end := expiry(now.Add(s.grace))` (option 1): a key then lives between `grace` and `grace + 1` s, consistent with tokens and with "`grace_s` seconds later" read as a minimum; lost because it changes an authentication outcome for no gain at 24 h; it is the right answer if the owner wants the two rules to agree.
- **Fix written out.** Option 2: `docs/protocol.md:413` and `docs/reference.md:354`: "the old key stops working at a whole second, between `grace_s - 1` and `grace_s` seconds after the rotation is redeemed"; a comment at `internal/keys/store.go:513` saying the rounding differs from `expiry`'s on purpose; a test with a clock that has a sub-second fraction that pins the interval (it must fail on option 1's change). Option 1: change `:513` to `expiry(now.Add(s.grace))`, a note under decision 68, and the same test with the interval `[grace, grace + 1)`. `FUZZTIME=0 hack/gate.sh`. Unexecuted: not built.
- **Decisions touched.** 68 (the rotation grace) and 91 (the key lifecycle), wording or one second of an outcome; neither is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied as option 2, the documentation form, in `6ee872d` (docs(keys): say that a rotation's grace ends at a whole second, rounded down, and pin it (L2-57)); option 1, rounding up as tokens do, is not taken, so the authentication outcome is unchanged. Fix-skeptic FIXED-VERIFIED (reported). Changed: `docs/protocol.md`, the `KeyGrace` doc tag and `docs/reference.md`, a comment in `internal/keys/store.go` saying the rounding differs from `expiry`'s on purpose, and a test, `TestTheGraceEndsAtAWholeSecondBetweenGraceMinusOneAndGrace` (`internal/keys/grace_fraction_test.go`). **Not re-verified:** the skeptic's one precision nit, a fractional `key_grace`, was applied by the driving session in the `docs/protocol.md` sentence after the verdict; it now reads "between one second less than the grace and the grace ... (`grace_s` is the grace in whole seconds)" (verified by reading the sentence in the tree).

### L2-75 A lease renewal that times out closes a connection its client shares with reads and commits

- **Claim.** As triage filed it: "two one-off failures seen in loaded mutant runs that did not reproduce alone: `client.TestConsumerLease` and the TTL test" (info, hygiene). As the fixer found it (verified): **`Consumer.keep` (`client/consumer.go:126-170`) closes the connection a timed-out lease renewal used (`:152-156`), and over HTTP/2 that connection is shared by the client's other requests, so a healthy consumer's `Read`, `Commit`, `SeekToTime`, `Records` or `Follow` can fail with `use of closed network connection` when the relay is slow to answer a renewal.**
- **Grounds.** Reported (the mutation lens `keys-b` for the sighting; skeptic 1 PLAUSIBLE, skeptic 2 CONFIRMED, low; the fixer's HOLD). Mechanism (verified by the fixer and by skeptic 1 on a stub): the relay serves HTTP/2 (`server/serve.go:81`), the client's transport is a clone of the default (`client/client.go:235-238`), so every request of a `Client` shares one connection; `keep` gives each renewal a context of `max(ttl/3, 100 ms)`, which is 100 ms in `TestConsumerLease` (a 300 ms lease); when a renewal times out the `GotConn` hook's connection is closed, killing any request in flight on it. Evidence: skeptic 1's stub (`POST .../lease` answering in 250 ms, `PUT .../offset` in 400 ms): `Commit` fails with "use of closed network connection". Skeptic 2: `go test ./client -run 'TestConsumerLease$' -count=50` at load about 24: 1 failure of 50 (`reader_test.go:410`, `Commit(21)` after `SeekToTime`); `-race -count=40` at load 14 to 60: 1 failure; three further batches of 30 at load 33 to 63: 0; so about 1% or less. The fixer: a temporary print before the `Close`, the test binary built `-race`, 120 runs at 12-way parallelism (load 10 to 13): **6 failures, every failing run printed the line from the `Close` after "lease: context deadline exceeded"**, at `reader_test.go:358`, `:362`, `:375` and a follow-on panic; the failing line varies with the request in flight. Not reproduced by anyone: the claim's second half, the TTL test (it is L2-24). The cited line `reader_test.go:407` of the item is the `SeekToTime` check in the tree; both reproductions failed at `:410`. **Rebuttal (the item's).** 50 clean runs bound the alone rate under about 6% (inferred); a 1% flake is not excluded.
- **Disposition.** Held because every fix removes or changes the documented behaviour of an accepted fix, A5-7 (a timed-out lease renewal closes its connection, `docs/userguide.md` line 330 "one that timed out closes the connection it used", and `client/consumerrenew_test.go:129`): deleting the `Close` brings back the dead-connection stall A5-7 fixed (the test fails, verified), and sparing other requests while still recovering from a dead connection needs new code. The trade between "a loaded relay breaks in-flight reads and commits of a healthy consumer" and "a silently dead connection stalls renewals until the lease is lost" is the owner's. Touched held-list item: none. It is held because its fixer returned HOLD, not because a held-list item is touched: both options change or remove the behaviour of an accepted fix (A5-7), which is not on the list, and no exported API, wire, route or configuration is touched by either option.
- **Recommended answer** (the fixer's). Give lease renewals their own connection, so that closing it cannot reach reads and commits: this keeps A5-7's recovery and removes the collateral damage; it adds a little code, so it is a feature-sized change for the owner to approve, not a deletion. If the owner prefers the smaller change, accept the loss: stop closing the connection, rely on the transport, and delete A5-7's dead-connection test and its user guide sentence. Re-file L2-75 as a defect of `Consumer.keep`, not as hygiene or noise. Confidence: medium-high. Runner-up: Option B (the deletion): lost, it reintroduces the stall. Third: lengthen the 300 ms lease in the test: not allowed (no timeout is lengthened to hide a flake) and it would only lower the rate.
- **Fix written out.** Option A (recommended). In client/client.go, build a second http.Transport in Dial the same way as the first (clone of http.DefaultTransport, same TLS config, Proxy nil) and keep it in a field, say Client.leaseHTTP, closed with the client's other idle connections where the client already does that. In client/consumer.go, make Consumer.renew send on that client (c.r.c.control takes the http client from the Client: add a parameter or a small variant for the lease POST only), so keep's (*conn).Close() at line 152-156 closes a connection that carries nothing but lease renewals (HTTP/2 puts all renewals of one Client on one connection; Close then only affects other consumers' renewals, which retry within the lease). Lag, which also renews (client/consumer.go:225), may stay on the main transport or move; keep it on the main one so it is not bounded differently. Tests: (1) regression test in client/consumerrenew_test.go with an httptest TLS+HTTP/2 stub (serveTLS in client/helpers_test.go already enables HTTP/2): lease 300 ms, POST /lease sleeps 250 ms so each renewal times out at 100 ms, PUT /offset sleeps 400 ms; assert Consumer.Commit succeeds (today it fails with 'use of closed network connection', verified by skeptic 1 on a stub of this shape). (2) keep TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease unchanged and passing. (3) re-run TestConsumerLease -count=200 under -race at 12-way parallelism and expect 0 failures. Docs: docs/userguide.md line 330 'closes the connection it used' stays true (add 'a connection used for renewals only'). Option B (smaller code, worse behaviour): delete the Close block (client/consumer.go:152-157) and the now-unused httptrace/atomic/net imports and the 'used' variable, delete TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease or rewrite it to assert only the Warn log, and delete the userguide sentence; this reintroduces the dead-connection stall, so only with the owner's answer.
- **Decisions touched.** A5-7 (accepted; the recovery it added is kept by option A and removed by option B); no numbered decision. `docs/userguide.md` line 330 stays true under option A with "a connection used for renewals only" added. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-28 (the owner's instruction "take recommended", given in the driving session). Applied as option A in `5b29fb4` (fix(client): give a Consumer's lease requests a connection of their own, so a timed-out renewal cannot close one that a read or commit is using (L2-75)), fix-skeptic FIXED-VERIFIED on its second round (reported). `Client` keeps a second `http.Client`, the "lease lane", for the take, the renewals, `Lag` and the release, so `keep`'s `Close` of a timed-out renewal's connection cannot reach reads and commits; no exported API changed (the skeptic's `go doc -all` comparison was identical) and A5-7's test, `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease`, passes unchanged. **Departure from the entry's text:** the entry said `Lag` may stay on the main lane and `docs/userguide.md` said "renewals only"; the lane also carries the take, `Lag` and the release, because A5-7's test fails otherwise (renewals only: 3 of 3 runs fail "Lag after the dead connection"; the take on the main lane: "no warning logged for a renewal that timed out"). New tests: `TestATimedOutRenewalDoesNotFailARequestInFlightOnTheSameClient` (fails on the parent in 20 of 20 runs, reported), `TestClientCloseClosesTheConnectionOfTheRenewalsToo` (exactly 2 connections, 0 open) and, in `client/leaselane_test.go`, `TestAnUnpinnedRelayIsRefusedOnBothLanes`, `TestAnAnnouncedKeyLearnedOnOneLaneIsAcceptedOnTheOther` and `TestLeaseRequestsGoOnTheirOwnConnection`. Round 1 passed with two mutants surviving (a lease lane without its TLS verify callback; a lease lane skipping `id.learn`); tests were added for those two, and round 2 killed all 9 mutants. **Trades for the owner (verified by the skeptic):** (a) before, `keep`'s `Close` of a silently dead shared connection also healed the consumer's reads and commits (a blackhole proxy, `RequestTimeout` 900 ms: a `Commit` after the kill took 0.2 to 0.5 ms and succeeded); now the main lane has no dead-connection recovery of its own (three `Commit`s in a row failed after 900 ms), and A5-7's promise, that renewals retry on a new connection within the lease, is kept; (b) a `Client` with at least one consumer holds two connections to the relay, and with `limits.conns_per_address` at its default of 128 about 64 such clients behind one address fit (the "Connections per address" paragraph of `docs/userguide.md` already tells operators to raise the bound); (c) on the lease lane one consumer's `keep` timeout can still close a connection that carries another consumer's `Lag`, release or renewal, and the second consumer's lease is then not released until its TTL, because the take, `Lag` and the release are not retried (the entry accepted this for renewals).

### L2-93 Wording that the approved fixes of 2026-11-28 left stale: decisions 66 and 80, `auth-options.md` and a Go doc comment

*Found at the closeout of 2026-11-28, after the owner's answers; not attacked by a skeptic. The id continues the L2 numbering after L2-92.*

- **Claim.** Four statements, each true or nearly so, now say more or less than the text that the approved fixes of L2-52 and L2-45 added beside them. (1) The rationale of decision 66: "A `stat` per request makes revocation take effect on the next request with no signal and no reload (auth-options.md: "immediately")". It is true for a request that starts after the revocation and reads as unconditional next to the L2-52 text that a request admitted before it is not cut; `docs/design/auth-options.md:76-77` ("takes effect immediately") says the same. (2) Decision 80: relay-supplied text (topic and consumer names, the principal `enrol` reports, the text of a refusal) "is printed with control characters escaped": true, and incomplete since L2-45, which also escapes what draws nothing. (3) The Go doc comment of `server.Keys` at `server/keys.go:49`: "a revoked key is refused on its next request": true as written, and the same unconditional reading as (1). (4) Listed for completeness: `docs/audits/reference/threat-model.md` lines 252 and 348 ("the old key got 401 on the next request"; "Revocation takes effect on the next request"), which report what a lens verified for a request that starts after a revocation; row 13 of the same file already says the lag of an in-flight request was not reported by any lens.
- **Grounds.** Verified by reading the four places in the tree at `3c27de4`, and the texts they are read against: the row of 2026-11-28 in the changes table of `docs/protocol.md` (L2-52) and the sentence in `docs/reference.md` about what a command escapes (L2-45). Inferred: that a reader takes (1) and (3) as a promise that a request already in flight is cut; nothing was run.
- **Disposition.** Held because the text of numbered decisions 66 and 80 is the owner's; the sentence in `auth-options.md` is the source decision 66 cites, the doc comment is code (a comment) and the threat-model lines are the audit's own reference, and all are listed so that the places are reworded together. Touched held-list item: the text of a numbered decision.
- **Recommended answer.** Yes: reword each in one sentence; no code change beyond one comment. Confidence: high. Runner-up: leave them, because each is true as written: lost, because decision 66 cites "immediately" as a reason and now reads as a promise that L2-52's text qualifies.
- **Fix written out.** (1) `docs/design/decisions.md`, row 66, rationale: replace "A `stat` per request makes revocation take effect on the next request with no signal and no reload (auth-options.md: "immediately")" by "A `stat` per request makes revocation take effect for every request that starts after it, with no signal and no reload (a request already admitted is not cut: L2-52)"; add "(amended <date> on the owner's approval of L2-93)" to the status column as the earlier amendments do. (2) `docs/design/auth-options.md:76-77`: "and takes effect immediately" becomes "and takes effect for every request that starts after it (a request already admitted is not cut: decision 66)". (3) Row 80: "is printed with control characters escaped" becomes "is printed with control characters and characters that draw nothing escaped", with the same amendment note. (4) `server/keys.go:49`, the comment: "a revoked key is refused on its next request" becomes "a revoked key is refused on every request that starts after the revocation; a request already admitted is not cut". The exported type's `go doc` text changes with it. (5) Optional: `docs/audits/reference/threat-model.md` lines 252 and 348, add "for a request that starts after it". Tests: none are possible for prose; `gofmt`, `go vet` and `FUZZTIME=0 hack/gate.sh` for the comment. Unexecuted: not built.
- **Decisions touched.** 66 and 80 (wording only; neither rule changes); 70 and 75 were amended by the same closeout and are not touched again. None is on the protected list.
- **Owner's answer.** Recommended answer taken by the owner, 2026-11-30 (the owner's instruction, in the driving session, to take the recommendations and address the findings). Applied in `f2e0ef1` (docs(design): say that revocation reaches every request that starts after it, and that the CLI escapes what draws nothing (L2-93)): rows 66 and 80 of `docs/design/decisions.md` (wording only, each with its amendment note), `docs/design/auth-options.md`, the doc comment of `server.Keys` in `server/keys.go` (a comment, no code) and the two threat-model lines of `docs/audits/reference/threat-model.md`; `git show --stat f2e0ef1` lists those four files and nothing else (verified). Fix-skeptic FIXED-VERIFIED (reported by the driving session). Closes L2-93. **Residual (verified by `grep -n 'L2-52' docs/design/*.md`):** the rationale of row 66 now cites "L2-52", an audit id that `docs/design` does not define (it is defined in this ledger and in the L2 record); whether to explain it there is listed under "Decisions the owner should still make" at the end of this section.

### Points raised in passing by the wave's fixes and skeptics (no entry, no id)

Each is reported from the party that raised it; none was attacked by a skeptic of its own (the pass record, section 11.2, has the sources). They are listed so the owner can ask for an id and a fix.

- **A test added by L2 is wrong.** `FuzzHandler`'s status table (L2F-2); the final gate's first run went red on it (the pass record, section 15). It was fixed afterwards in `e8fd842`; its row stays in the table above for the record.
- **Fuzz gaps the fuzz fix left.** `FuzzLoadKeyFile` and `FuzzOpenStore` read names with `encoding/json` and never assert exact case or known-only names; a `DecodeStrict` that allowed case-insensitive or unknown members passes them (`FuzzLoad` and `FuzzLoadRules` catch all four mutants). The invisible-character clause of `FuzzPrintable` waits for L2-45 (*added 2026-11-28: it landed in `479ad57`; its oracle calls `invisible()`, so it is circular for the class itself*).
- **Code behind a test that cannot see it.** In `internal/streams` the `Load` (`streams.go:241`) and `Of` (`:256`) clones can each be replaced by aliasing with all the streams tests green; `server/lease.go:446`'s off-by-one `Offset+1 < First` is not killed; `server.Keys.Authenticate` is at 0% (only an embedder that wraps `*Keys` runs it: the coverage lens's L2-C12, not carried into triage); `server.clean` has two dead statements (inferred by both coverage lenses); 18 REAL-GAP mutants still survive (the pass record, section 7.6), all in the open items above.
- **A change of bytes.** `b056458` makes the release archives with `archive/tar` and `compress/gzip` through a new `build/mktar`: the bytes of future archives and their `SHA256SUMS` lines change, and now depend on the pinned toolchain's compressor and not on the builder's `tar`. Its fix-skeptic judged it a build artefact outside the CLI-output freeze; the owner may want to confirm. It also edited the supply-chain record (`docs/audits/passes/supply-chain.md`).
- **Two seams that are not tests.** `53a5774` added `limitFrom` (`server/serve.go`) and `defaultConns` (`server/http.go`) so the descriptor-limit clamp and the default `limits.conns` can be tested; behaviour unchanged, disclosed in the commit message; its fix-skeptic noted it is not strictly test-only. `552a99f` changed how an append body is read (a sized buffer once 64 KiB has arrived) and is FIXED-UNPROVEN: no quiet-machine benchmark, no re-measure of the peak under sustained appends, one mutant of the new function survives.
- **Three tests that fail only under heavy load, not findings at low load** (the re-kill, inferred): `server.TestTheSyncLingerLetsQueuedRequestsShareTheFlush`, `cmd/quill-relayd.TestUsageCheckAndStartupErrors` and `ship.TestEdgeRetentionAndTheShipper/ConsumerTTL_does_not` each failed once in a re-kill stage at load above about 10 and passed 50 of 50 alone at load 4.7 to 6.7; the original failure text was not kept. *Added 2026-11-28: `server.TestTheSyncLingerLetsQueuedRequestsShareTheFlush` failed again, 7 runs of 6 processes x 60 at 6x load, on the base `5ddb057` and on the L2-58 commit alike (6 of 360 on another batch), with "the first Sync found N of 16 queued requests appended, want at least 8"; it is not fixed and is in the test ledger's list of timing-sensitive tests with that figure.* *Added 2026-11-30: fixed in `34a2725` (L2-94 above): the cause was a race inside the test, and it now runs on a synctest clock.*
- **A measured effect that is by design.** Ingest throughput falls with read load on the same topic (L2-53: 40k to 16k records/s at 64 far-behind reads in flight, to 4.7k at 256; decisions 86, 88, 90): the numbers are in the pass record's section 6.3 for the owner's weighing; no entry.
- **Not established.** The cause of the throughput fall (quill's lock is the remaining candidate, inferred); whether the 6 of 53 `busy` appends under `-race` at 256 reads is reachable without `-race`; the Linux figures of every isolation and resource row.

### Decisions the owner should still make (added 2026-11-30)

**Answered later on 2026-11-30 (the owner's instruction to take the recommended answer of A5-12, L2F-8 and L1-20): items 1, 2 and 3 below are decided as recommended (no elapsed-time Warn, no count of clients behind, no seam for `FuzzStoreOps`), and nothing changes in the tree; item 4 is decided as recommended (file the request to quill after the Linux A/B) its A/B was run on 2026-12-01 (first set SAVING-SMALL by the rule, the reversed-order supplement passing it; see the L1-20 entry), the request was filed on the owner's instruction as issue 2 of `netstar-labs/quill`, and the relay waits for a quill release that has the call. Items 5, 6 and 7 are still open.**

Each item below is open after the closeout of 2026-11-30 and is the owner's, because it needs a number, a design or an action outside this repository, or touches the text of a numbered decision. The recommendation is the writer's, derived from the entries; confidence is stated where it is not high.

1. **A5-12, the minimum interval between the two steps of a key change.** Needed: a documented number, whether it is a constant or a configuration field (a field would change `docs/reference.md`), and how elapsed time is measured after a restart that finds `next_key` already in the file. **Recommended: do not add the elapsed-time Warn.** The one Warn at the reload that completes step 2 already says what matters (a client that made no request since the announcement will not accept the relay), and a threshold nobody has asked for is a number to defend. If one is wanted, take it as a constant, measure from the announcement when it was seen in this process, and give no elapsed-time Warn when the announcement time is unknown. Confidence: medium (inferred from the entry and the skeptic's live trace).
2. **A5-12, the count of clients behind.** Needs a design: a per-key last-seen map is in memory and a restart empties it, so a relay restarted between the steps would report zero when many clients are behind (the entry's own reason); an upper bound would include retired and dead keys. **Recommended: no.** Confidence: medium-high.
3. **L2F-8, a seam so that `FuzzStoreOps` can skip the syncs of `atomicfile.WriteFile`.** Any seam is a production change. **Recommended: no seam; the target stays slow** (its seeds run in `go test`, and the model is strong). If more depth is wanted, try a tmpfs `TMPDIR` on Linux first, which was not tried.
4. **L1-20, the request to quill for a wait-only call** (for example `func (l *Log) Wait(ctx context.Context, offset uint64) error`). An action of the owner, outside this repository; unchanged. **Recommended: file it**; the relay adopts the call once a quill release has it, after the A/B on Linux at 256 followers and 10 appends a second that has not been run.
5. **The list of names the project never uses.** It is the owner's own list (`docs/design/audit-prompt.md`, section 0), deliberately not in the repository, so the audit cannot produce it and the name screen stays heuristic; the supply-chain pass records say so. **Recommended: keep it out of the repository and hand it to the driving session at the start of each wave**, so that the screen can be run for real once.
6. **The trade-offs of A5-26** (listed in its entry): `Stat` is no longer exact under load (a healthy loaded topic can return `LogUnread`); on a healthy three-topic relay it is about 10 times slower (1.2 us to 10-16 us); tests that read log figures from `Stat` could read zeros if it could not get the locks in 250 ms; `SyncWait` is an upper bound for the oldest wait still going. **Recommended: accept.** The only production callers are the reload summary and the dump, the cost is about 83 to 89 ns an append against an fsync of 1.2 ms or more, and the one test that was hit by the third trade-off was fixed. Watch: a test of `Stat` that reads zeros on a loaded machine.
7. **Row 66 of `docs/design/decisions.md` cites "L2-52"**, an audit id that `docs/design` does not define. Rewording a numbered decision is the owner's call. **Recommended: replace the audit id with a pointer to the row of 2026-11-28 in the changes table of `docs/protocol.md`**, which says the same thing in the design's own vocabulary.

Also still the owner's, unchanged by this closeout: A4-7 (whether to rewrite the four attribution commits before a public flip; see its entry).

---

## Coverage statement (wave 4, L2)

- **What this section covers.** The 5 entries above. Each is written from the finding data the workflow supplied (the lens's claim, grounds, scenario, fix sketch and rebuttal as triage merged them; the skeptics' verdicts, evidence and reproductions; for L2-75 the fixer's HOLD with its reason, recommended answer and written-out fix) and from the lens reports named in the pass record. The recommended answers are mine where the data gave none (L2-45, L2-50, L2-52, L2-57) and the fixer's for L2-75, restated with a confidence and runner-ups. I re-ran no reproduction and built no fix.
- **Lines I re-read in the checkout as it was at `29278e1` (`e8fd842` has since changed `server/fuzz_handler_test.go`).** `docs/protocol.md` lines 583 to 586; `server/fuzz_handler_test.go` lines 22 to 33 and 134 to 138; nothing else of the cited lines was re-read, and 23 commits moved some of them. Every other line cited is as the lens or skeptic gave it at `bd4fadf`.
- **Not run (by me, or by anyone in the wave).** Every "Fix written out" above; the full 2 minute and 30 second bounds of L2-52; a real `keys.Keys` store with `enrol revoke` against a built binary for L2-52; an access-file reload for L2-52; a Linux run of anything in these entries; `TestConsumerLease` for 200 runs under `-race` with an own-connection fix (L2-75); the TTL test half of L2-75.
- **Not in this ledger.** The 68 items fixed (67 FIXED-VERIFIED, 1 FIXED-UNPROVEN), the 2 refuted items, the 3 prior items (L2-53, L2-64, L2-71), the 11 open test gaps and the measurements: they are in the pass record; the 11 gaps and L2F-1 to L2F-8 are in the table above (L2F-2 as a fixed row). *Added 2026-11-28: ten of the 11 gaps have landed, L2-58 in part, and L2-90 to L2-92 and L2-93 are new ids; the record's section 18 holds the table.*
- **Open after this wave.** The 5 entries above, L1's six (which await the owner's answer), and waves 1 to 3 as their own sections say (A4-7 applied in part; A5-12 and A5-26 open). *Added 2026-11-28: the 11 entries of wave 4 are answered and applied or closed as their lines say; open now: L2-93, A5-12 and A5-26, with the test gaps and fuzz candidates listed in the table above.* *Added 2026-11-30: open now for the owner: A5-12, for two parts (the list above); L2-93 and A5-26 were applied, and every test gap and fuzz candidate of the table above has landed, been closed or been decided.*
