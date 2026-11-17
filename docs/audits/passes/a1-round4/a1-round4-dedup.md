# A1 round 4, dimension B: duplication

*This record examines the tree at `254e6d5` (v0.1.5 plus documentation commits). It is a point-in-time document and is not updated when the code moves on. The earlier audit passes' own records are in [passes/a1-round1/](../a1-round1/) (the first pass, including [audit-dedup.md](../a1-round1/audit-dedup.md), the first dedup lens) and [passes/a1-rounds-2-and-3/](../a1-rounds-2-and-3/) ([audit-second-pass.md](../a1-rounds-2-and-3/audit-second-pass.md)). The specification is [scope.md](../../../design/scope.md), [decisions.md](../../../design/decisions.md) and [protocol.md](../../../protocol.md).*

*Labels: **verified** (the auditor or skeptic ran it, or read the exact lines), **reported** (a document or an auditor's account that was not re-run; the source is named), **inferred** (constructed from what is named). Every claim below comes from the round's ledger. Nothing was re-run to write this record, except the three fix-commit checks in "Provenance of the fixes".*

*Line anchors are as the auditors and skeptics cited them. The three fixes (A1-4, A1-5, A1-9) have landed on `main` since, so anchors into `cmd/quill-relay/main_test.go`, `cmd/quill-relayd/main_test.go`, `cmd/quill-relayd/main.go`, `cmd/quill-ship/main.go`, `server/*_test.go`, `client/helpers_test.go`, `ship/helpers_test.go` and `internal/config/config_test.go` are to the tree each finding was examined in (the one before its fix) and may have moved. They were not re-checked against `254e6d5`.*

## Summary

Six findings in dimension B (dedup), from one lens (B-dedup), which returned. No finding needed an arbiter.

| ID | Kind | Sev | Class | Final | Disposition |
|---|---|---|---|---|---|
| A1-4 | gap | low | new | CONFIRMED (2 of 2) | fixed, `e758de2`, FIXED-VERIFIED |
| A1-5 | dedup | low | new | CONFIRMED (2 of 2) | fixed, `2d0e5e1`, FIXED-VERIFIED |
| A1-6 | dedup | low | prior-refuted | not examined this round | listed, not re-litigated |
| A1-7 | dedup | info | new | REFUTED (2 of 2) | refuted, recorded |
| A1-8 | dedup | info | new | REFUTED (2 of 2) | refuted, recorded |
| A1-9 | test | info | new | CONFIRMED (2 of 2) | fixed, `b4fb4b8`, FIXED-VERIFIED |

Three confirmed and fixed, two refuted, one carried from the first pass as prior-refuted. None is held for the owner. None touches a numbered decision (`owner_decisions_touched` is empty for every item). The one defect that was real in the sense of a gate that looked protective and was not is A1-4. A1-5 and A1-9 are maintenance cost and a test gap, and the auditor gave scenario "none" for A1-5. The three fixes changed only test code, test support and comments: no production behaviour changed (verified by the fix skeptics, see each).

---

## A1-4: The reference's quill-ship and quill-relayd sections are hand-typed and tied to nothing

- **Kind:** gap. **Severity:** low. **Class:** new. **Found by:** B-dedup. **Semantic:** no.
- **Final:** CONFIRMED. **Arbiter:** none. **Disposition:** fixed.

**Claim.** `docs/reference.md` is generated only for the quill-relay verbs and the config fields. The quill-ship synopsis, its flag table and defaults, and the quill-relayd synopsis and signal table are literal text in `reference()`. `TestTheReferenceIsCurrent` compares the file only with `reference()`'s own output.

**Grounds.** Verified by reading (auditor and both skeptics): `cmd/quill-relay/main.go:658-696` holds the literal quill-ship and quill-relayd blocks (consumer `relay`, 1 MiB). `cmd/quill-relay/main_test.go:720-731` compares the file with `reference()` only. `cmd/quill-ship/main.go` declares its flags separately (`:56-66`; defaults from `ship.DefaultConsumer` and `ship.DefaultBatchBytes`, `ship/ship.go:59-60`). The quill-relayd flags are at `cmd/quill-relayd/main.go:64-68` and its signal handling at `:51-58` and `:139`. Reported (auditor reproduction, not re-run by either skeptic): changing `ship.DefaultBatchBytes` or `DefaultConsumer` left the test green and the reference stale.

**Warrant.** A hand-typed copy whose only test compares it with itself cannot detect drift from the declaration. The test comment at `main_test.go:720-722` claims the flags come from the declarations the programs use, which is true only for the quill-relay verbs and config fields.

**Backing.** The tree's convention (the package comment at `main.go:1-4` and the test comment) that the reference is generated from declarations.

**Rebuttal.** The copies agree today (the auditor compared the seven ship flags and both defaults). Both programs are small. Sharing declarations across two `package main` directories needs an internal package; a test that runs `-h` and compares is cheaper.

**Scenario.** A ship flag default changes; `docs/reference.md` keeps the old one; the gate stays green.

**Skeptics.**
- *REFUTE: CONFIRMED, low.* Could not refute. Found no guard, second test, script or decision tying the ship or daemon sections to their declarations; `hack/gate.sh` and `hack/fuzz.sh` have no reference check. Observed the rebuttal shows the severity is low, not that the claim is wrong: a drift risk, not a present error. Verified by reading; the reproduction was not run. Reproduction: in a scratch copy change `DefaultBatchBytes = 1 << 20` in `ship/ship.go:60` to `2 << 20`; `GOWORK=off go test ./cmd/quill-relay -run TestTheReferenceIsCurrent -count=1` passes; `docs/reference.md` still says 1 MiB.
- *DOC: CONFIRMED, low.* Same conclusion, and which side is wrong: code and document agree today; the defect is the generator and its test plus an overstated comment. Found two more copies of the same text: the usage line at `cmd/quill-ship/main.go:49` and the header comment at `cmd/quill-relayd/main.go:13-17`. Verified by reading; the drift reproduction was not run. The proposed fix (a test comparing `-h` output, or shared declarations) addresses the right side; correcting the comment alone would not close the gap.

**Disposition: fixed.** Commit `e758de2` (`test(cmd): hold the quill-ship and quill-relayd sections of the reference to the flags and signals the programs declare (A1-4)`). This is the second attempt: the first (rejected) attempt had left the quill-relayd signal table open.

- *What changed.* `cmd/quill-ship/main.go` has `declare(fs)`, the one declaration of the seven flags. `cmd/quill-ship/reference_test.go` checks that the flag-table rows equal the declared flags, that each flag is in the reference synopsis and the usage line, and that the `-consumer` and `-batch-bytes` defaults in their rows match the declared defaults. `cmd/quill-relayd/main.go` has `declare(fs)` for `-config` and `-check` and three named values (`stopSignals`, `reloadSignal`, `stateSignal`) that `main()` and the run loop use. `cmd/quill-relayd/reference_test.go` checks the flags against the synopsis and usage line and the set of signals handled against the signal-table rows; a handled signal the test has no name for fails. The overclaiming comments in `cmd/quill-relay/main.go` (package doc) and `main_test.go` now say which sections are generated and which are checked by the other programs' tests. The reference text is untouched.
- *Least-code rung:* minimum that works. No shared package, no generator change.
- *Test failed before (mutations of the declarations against the unchanged `docs/reference.md`; verified by the fixer and re-run by the fix skeptic).* `ship.DefaultBatchBytes = 1<<21` and `DefaultConsumer = "shipper"`: `TestTheReferenceSaysWhatTheFlagsAre` fails, naming the default and the row. The existing `TestTheReferenceIsCurrent` stayed green for that mutation, which is the original defect. `stopSignals` without SIGTERM: `TestTheReferenceSaysWhatTheDaemonTakes` fails. `stateSignal = SIGUSR2`: fails with "handled but this test has no name for it: teach it". An extra ship flag, a ship usage line without `-reason`, and a relayd usage line without `-check` all fail.
- **Fix-skeptic outcome: FIXED-VERIFIED.** (1) The mutations above fail as claimed; baseline green. (2) Both programs covered. One residue, verified by mutation: a signal added inline in `main()` (for example `signal.Notify(..., syscall.SIGUSR2)`) is not caught, so "a handled signal the test has no name for fails" holds only for the three named values. (3) Behaviour preserved: `FUZZTIME=0 hack/gate.sh` passed (gofmt, vet on linux and darwin, `go test -race` of every package, staticcheck, deadcode, tidy; PARTIAL only because fuzz was skipped); the quill-relay fuzz targets (`FuzzEnrolToken`, `FuzzPrintRecord`) ran 20 s each and passed; the generated reference is byte-identical to `docs/reference.md`; `go doc -all` before and after differs only in the quill-relay package comment. (4) No new gap: `go test -race -count=5` of the three command packages passed. (5) Reachable: `quill-ship run|reset` goes from `main()` to `run()` to `declare(fs)`; the daemon start goes through the named signal values to the run loop.
- **Not covered by the fix (disclosed by the fixer, confirmed by the skeptic):** the per-verb synopsis lines (run versus reset flag sets) are not compared; flag usage text is not compared with the Meaning column; the exit-code prose at `docs/reference.md:8` and the package-doc comments in `cmd/quill-ship/main.go:3` and `cmd/quill-relayd/main.go:13-16` stay untied.

---

## A1-5: Test support is repeated across packages: four mutex-guarded buffers and several polling loops

- **Kind:** dedup. **Severity:** low. **Class:** new. **Found by:** B-dedup. **Semantic:** no.
- **Final:** CONFIRMED. **Arbiter:** none. **Disposition:** fixed.

**Claim.** Four test files declare the same mutex-guarded buffer under three names, and `waitFor` is written separately in the server, client and ship tests plus inline loops elsewhere; `internal/keystest` could hold one of each.

**Grounds.** Verified by grep (auditor and both skeptics): `lockedBuffer` at `cmd/quill-relayd/main_test.go:22-37` and `server/auth_test.go:32-53`, `lockedOut` at `cmd/quill-relay/main_test.go:456-470`, `syncBuffer` at `ship/helpers_test.go:66-80`; `waitFor` at `server/helpers_test.go:138`, `client/helpers_test.go:245`, `ship/helpers_test.go:272`. The server and client `waitFor` bodies are identical (10 s limit, 1 ms step); the ship body differs only in constants (30 s, 5 ms). Reported (auditor): inline polls at `cmd/quill-relayd/main_test.go:96-103`, `internal/config/config_test.go:227`, `live/live_test.go:127,207,526` and the stored/central log scans.

**Warrant.** Same methods under a mutex; the `waitFor` bodies differ in two constants that become parameters.

**Backing.** `internal/keystest` already holds cross-package test support, and only test files import it (verified by grep by both skeptics).

**Rebuttal.** About 55 test lines saved (reported by the auditor; a skeptic's count was about 50, inferred). Do not move the fake authenticators: decision 18 puts fakes in `_test.go` files. Timeouts must stay parameters (ship 30 s, live 100 ms). `keystest` would gain a `testing` import.

**Scenario.** None; maintenance cost only.

**Skeptics.**
- *REFUTE: CONFIRMED, low.* Could not refute the facts. Two corrections: the server `lockedBuffer` also has `Reset` (used at `server/auth_test.go:704` and `735`), so the shared type carries it; the inline polls in `cmd/quill-relayd` and `internal/config` print the log on failure, which `waitFor` does not, so only the three `waitFor` copies and the four buffers merge cleanly. Noted that `keystest`'s stated purpose is "real keys", so putting a generic buffer and poller there is a cohesion judgment (a separate test-support package would also work). Decision 18 does not forbid sharing these, since they are not authenticators. Verified by reading and grep; nothing was run.
- *LOAD-BEARING: CONFIRMED, low.* Nothing load-bearing depends on the current layout. `waitFor` is called 20 times in server, 12 in client and 4 in ship, so sharing needs one-line per-package wrappers, which eat a little of the saving. The remaining inline polls differ in shape (`internal/config` calls `logger.Info` each iteration, `live/live_test.go:127` is a harness method with a 100 ms step) and fit a shared helper only marginally. Verified by reading; nothing was built or run.

**Disposition: fixed.** Commit `2d0e5e1` (`refactor(test): share the locked buffer and the poll through keystest instead of four and five copies (A1-5)`). Second attempt.

- *What changed.* `internal/keystest/support.go` adds `keystest.Buffer` (Write, String, Reset) and `keystest.WaitFor(t, what, limit, every, cond)`. `Buffer` replaces `lockedBuffer` (relayd, server), `lockedOut` (relay) and `syncBuffer` (ship), including the eight other files that used those types. The three `waitFor` helpers are one-line wrappers over `WaitFor` with their own constants (10 s/1 ms, 10 s/1 ms, 30 s/5 ms). Two inline polls the first attempt missed also use it: the `until` closure in `cmd/quill-relay/main_test.go` and the loop in `server/reload_close_test.go`. The `keystest` package doc (an overstatement the first-attempt skeptic noted) and the README row were corrected. The fake authenticators stay in their `_test.go` files.
- *Polls left on purpose* (the package doc now says why): ones that print a log on failure (relayd `daemon.wait`, the config sink), stop on another channel (`ship/restore_test.go`, `ship/commitrace_test.go`), have a different shape (`server/auth_test.go` accept, `client/producer_test.go`), or are live-harness methods with a 100 ms step (`live/live_test.go:129,207,526`).
- *Least-code rung:* reuse (the existing cross-package test-support package; standard library only; no new dependency).
- *Test failed before.* No behaviour change, so no failing regression test; equivalence shown instead (no production file in the diff). The new helper tests bite by mutation: with the timeout branch of `WaitFor` made `return`, `TestWaitFor` fails; with the lock removed from `Buffer.Write`, `go test -race ./internal/keystest` reports a data race (verified by the fixer and the fix skeptic).
- **Fix-skeptic outcome: FIXED-VERIFIED.** (1) The diff has no production file; the non-test files are `README.md`, a `keystest.go` doc comment and the new `support.go`. No shipped binary imports `keystest` (`go list -deps ./cmd/...`). Each wrapper keeps its old limit, step and message; the `reload_close` loop keeps 5 s/1 ms and only its message changes to the standard form. (2) No `lockedBuffer`, `lockedOut` or `syncBuffer` remains. Residue: the polls listed above, and `live/live_test.go:129` is a fourth `waitFor` with a 100 ms step and a message that includes the limit. Some (the ship restore and commit-race loops) could take `WaitFor`, so the dedup is partial but defensible given the scenario "maintenance cost only". (3) `FUZZTIME=0 hack/gate.sh` exited 0 (PARTIAL only because fuzz was skipped); the fuzz targets of the touched packages (client `FuzzRetryAfter`, quill-relay `FuzzEnrolToken` and `FuzzPrintRecord`, server `FuzzLoadRules`) ran 20 s each and passed; `go doc -all` is identical except for the intended additions to `internal/keystest`. (4) `go test -race -count=5` passed for `keystest`, client, quill-relay, quill-relayd, server and ship. No new unchecked error and no goroutine. The commit message follows Conventional Commits, no trailers. (5) Reachable by reading: the quill-relay tail test and the server and ship tests drive real code that writes to `keystest.Buffer`.

---

## A1-6: The client's Retry-After-floored backoff and cancellable sleep are written out at three sites (plus two unjittered loops)

- **Kind:** dedup. **Severity:** low. **Class:** prior-refuted. **Found by:** B-dedup. **Actionable:** no.
- **Final:** none this round (no skeptic was run). **Disposition:** prior-refuted, listed, not re-litigated.

**Claim (reported, the candidate's wording).** `Producer.run`, `Stream.Sync` and `Reader.readWait` each compute `max(RetryAfter, backoff)` and sleep with `select`; `ship.check` and `topic.fail` repeat a different backoff.

**Matched.** [F15 (refuted)](../a1-round1/audit-dedup.md) in the first pass's dedup record (the entry titled "Four backoff schedules; shipper's lacks jitter", at line 217 of that file as it now stands; it was cited as `docs/audits/audit-dedup.md:217` before the house layout). F15 was refuted as a dedup claim: two stated facts were wrong, its server scenario did not exist, and its fix was not behaviour-preserving. Also related: F05 (batch cutting, fixed) and F39 (readWait Retry-After, fixed), which are the work that shaped the current three sites.

**Open point, reported.** This candidate is a narrower proposal than F15 (client helpers only, leave the ship and relay loops alone), and its line anchors have moved since the first pass (the producer's select now has a quit case from P-F1). The auditor was unsure whether the narrower proposal escapes F15's refutation. This round did not decide that: it was classed prior-refuted, not sent to skeptics, and not fixed. If the owner wants the narrower proposal examined, it needs a skeptic pair with the first pass's F15 argument in front of them.

---

## A1-7: The code and status of a refusal are written together at 48 sites; the pairing lives only in comments

- **Kind:** dedup. **Severity:** info. **Class:** new. **Found by:** B-dedup. **Semantic:** no. **Actionable:** no (recorded as a structural preference).
- **Final:** REFUTED. **Arbiter:** none. **Disposition:** refuted, recorded.

**Claim.** Across 22 distinct (status, code) pairs each code has one status; a code-to-status table with `refuse(code, ...)` would hold it once.

**Grounds.** Reported (auditor grep, not re-run): 22 pairs and 48 `refuse` sites in `server/http.go`, `enrol.go`, `lease.go`, `read.go`; the mapping is stated at `internal/wire/errorbody.go:23-44` and `docs/protocol.md:498`; `server/http_test.go:222` checks a few rows, not all pairs. The auditor checked every site against `docs/protocol.md` and found no wrong pair; every 503 sets Retry-After.

**Warrant.** A code whose status is a function of the code holds one table of information; repeating it permits a wrong pair.

**Backing.** The `docs/protocol.md` status table; decision 20.

**Rebuttal (the auditor's own).** Nothing is wrong; `classify` also maps by cause; the table adds about 22 lines while the sites keep theirs. The auditor's conclusion: worth doing only together with one all-codes test.

**Scenario.** None.

**Skeptics.**
- *REFUTE: REFUTED.* Verified by grep: 22 distinct pairs, one status per code, and every refusal goes through `refuse` (`server/http.go:232-233`, the only `&refusal{` outside tests). Against the claim: "lives only in comments" is false, since each site states the pair in code and the protocol table says it is tested row by row (`server/http_test.go:120-122` asserts status, code and Retry-After together); the site count is 51 (enrol 8, http 30, lease 8, read 5), not 48; many sites also set `retry`, `cause`, `gone`, `From`/`To` or `Expires`, and `classify` (`server/http.go:238-290`) keys on cause, so `refuse(code, ...)` would remove one argument per site and hide the status from the reader of a handler; decision 20 and the protocol say the client decides from the status alone, so keeping it explicit is defensible. Reproduction: `grep -n "refuse(" server/*.go | grep -v _test | grep -o 'refuse([^,]*, *[^,]*' | sed 's/refuse(//' | sort | uniq -c | sort -rn` gives 22 distinct pairs.
- *LOAD-BEARING: REFUTED, info.* Same tally (counts sum to 51; 52 lines match `refuse(` including the definition). The only other status writer is `w.WriteHeader(r.status)` at `server/http.go:302` inside `send`; there is no stray `http.Error` path. The 500 `storage` case carries a deliberate "never a 4xx" invariant (T10) that a lookup would move away from the line that states it. A table would be a second copy that could drift from `docs/protocol.md` unless a test pins it, which is the same duplication elsewhere. Strongest counter given: a single table is a cleaner source of truth and prevents future typos; a taste-level refactor, not a finding against the current code.

**Refutation.** The factual core (22 pairs, one status per code) holds. The finding fails because the claim is a style preference with no defect: the "only in comments" premise is false, the site count is off (51, not 48), the table would hide the status where a handler's reader wants it, and it would add a second copy of the pairing. The numeric count discrepancy (48 reported by the auditor, 51 found by both skeptics) was not reconciled further.

---

## A1-8: Flag declarations and the dial preamble repeat across quill-relay verbs, with an exit-code ordering that makes merging risky

- **Kind:** dedup. **Severity:** info. **Class:** new. **Found by:** B-dedup. **Semantic:** yes (a shared declaration changes which exit code a command with two faults returns and could change generated reference text). **Actionable:** no.
- **Final:** REFUTED. **Arbiter:** none. **Disposition:** refuted, recorded.

**Claim.** `-root`, `-init`, `-by`, `-out` and the parse/dial/`defer Close` preamble are written out per verb; a `storeFlags` helper would save about 15 lines.

**Grounds.** Reported (auditor reading, not re-run): `cmd/quill-relay/main.go` `-root` at 801, 837, 861, 883; `-init` at 807, 840; `-by` at 806, 839; `-out` at 709, 735; the preamble at 480-538 with variants at 383, 411, 557, 596. `commit` validates `-time` (exit 1) before `dial` reports a missing `-identity` (exit 2). The first pass had dropped this boilerplate as too small to rank (the unexamined-areas list in [audit-findings.md](../a1-round1/audit-findings.md)).

**Warrant.** The duplication is real, but flag text is generated program output.

**Backing.** The reference is generated from the declarations (`main_test.go:720`); the exit-code contract.

**Rebuttal.** `-identity` already has two texts; a helper that dials first changes exit codes. The candidate itself concludes that merging beyond a 15-line `storeFlags` is unsafe and not recommended.

**Scenario.** None.

**Skeptics.**
- *REFUTE: REFUTED, info.* Verified by reading, nothing run. The dial preamble is already factored: `dialer(fs, stderr)` (`main.go:192-210`) declares `-identity` and `-relay` once and `topicFlag` (`:213-215`) does `-topic`; what repeats is `parse`, `dial()` and `defer c.Close()`, and the `defer` must stay in the caller's frame. The `-by` help texts differ ("is issuing it" and "is binding it"), `-out` belongs to keygen and enrol (no store) and cannot join a store helper, and `cmd/quill-ship/main.go` shares none of the four flags (the claim's file list is padded). Net saving is roughly zero, not 15 lines. The `commit` ordering (bad `-time` is exit 1, tested at `main_test.go:706`, before a missing `-identity`) is deliberate. Reproduction: `grep -n 'fs.String("root"\|fs.String("init"\|fs.Bool("init"\|fs.String("by"\|fs.String("out"' cmd/quill-relay/main.go` gives 4 `-root`, 2 `-init`, 2 `-by` with different text, 2 `-out`.
- *LOAD-BEARING: REFUTED, info.* Verified by reading. `-root` is one line at each of four sites and a helper call is also one line, so the saving for `-root` alone is zero; best case 2-4 lines (inferred from the line counts). `-identity` has two texts (`dialer` at 196, `rotate` at 759). Any help-text change forces a regenerated reference (`TestTheReferenceIsCurrent`, `main_test.go:720-727`). Noted that the `commit` exit-code ordering is not pinned by a test (`main_test.go:710-716` always passes `-identity`), so a reorder would not be caught: a reason not to change anything.

**Refutation.** The duplication is real and small; the claimed saving does not hold (about zero for `-root`, 2-4 lines at best overall, inferred), the preamble is already factored, and a merge touches the generated reference text and the exit-code order for no gain. At most a no-action note. One observation for the owner, not a finding: the `commit` validate-before-dial order is untested.

---

## A1-9: Defaults stated in config doc tags are tied to the code's constants by no test

- **Kind:** test. **Severity:** info. **Class:** new. **Found by:** B-dedup. **Semantic:** no.
- **Final:** CONFIRMED. **Arbiter:** none. **Disposition:** fixed.
- **Prior note:** adjacent to F19 (refuted in the first pass: the duplication is caught by a test written for it; see [audit-dedup.md](../a1-round1/audit-dedup.md)). F19 did not cover default figures in doc prose; this is the residual.

**Claim.** Limits exist in `server.Limits`, the `Default` constants, `withDefaults`, `config.Limits` (the default is in doc prose), `ServerLimits` and `changedAtRestart`. `TestEveryFieldOfTheFileIsUsed` checks propagation, but nothing compares a stated default with the constant.

**Grounds.** Reported (auditor, not re-run): `server/http.go:29-131`, `internal/config/config.go:56-81,146-160`, `cmd/quill-relayd/main.go:205-222`; `internal/config/config_test.go:55-86` and `107-143` do not compare a default. The auditor compared all 22 limits by hand: they agree today. Verified by the skeptics: the constants are `server.DefaultBodyBytes` to `DefaultIdleTimeout` at `server/http.go:71-92`, applied in `withDefaults` at `:103-131`; 22 `Default*` limit constants and 22 `config.Limits` fields; the only tests that pin a default do so against hand-typed literals on the constant side (`server/http_test.go:714-727`: Concurrent 256, PerPrincipal 8; `server/reload_test.go:156`: BodyBytes).

**Warrant.** Defaults in prose and in constants drift independently; G9 depends on the operator reading the numbers in force.

**Backing.** G9; the generated reference.

**Rebuttal.** They agree now; merging the structs would change an exported API and is not proposed.

**Scenario.** A default constant changes and the doc tag keeps the old figure; `docs/reference.md` misleads.

**Skeptics.**
- *REFUTE: CONFIRMED.* Could not refute. `docs/reference.md` is generated from the doc tags, so `TestTheReferenceIsCurrent` is a doc-to-doc check blind to the constants. The project already guards one doc literal against drift (`TestTheNameRuleInTheDocsFollowsMaxName`, `config_test.go:135-150`, for `codec.MaxName` only). Spot checks of six defaults agreed (256, 8, 1024, 1h, 168h, 10s); not all 22 were recomputed. Verified by reading and grep; the drift reproduction was not run.
- *TEST-GAP: CONFIRMED, info.* Verified by running a mutant in a scratch copy: six default constants in `server/http.go` changed (`AuthTimeout`, `ReadRecords`, `WaitingPerPrincipal`, `Lease`, `ConsumersPerTopic`, `IdleTimeout`) with the doc tags unchanged; `go test -count=1 ./server/ ./internal/... ./cmd/...` passed in every package, so the mutant survived, and `docs/reference.md:333` still said (10000) while the mutated `DefaultReadRecords` was 5000. The claim is slightly overstated: the two partial pins above exist, on the constant side only. An unmutated baseline in another copy failed `TestConsumerLease` and `TestLeases`; the skeptic attributes this to load from concurrent agents (inferred). It was not recorded as re-run alone, and the mutant's own server run passed.

**Disposition: fixed.** Commit `b4fb4b8` (`test(config): fail when a default stated in a field's documentation is not the code's constant, quill's and the keys' included (A1-9)`). Second attempt; test-only, one file (`internal/config/config_test.go`).

- *What changed.* `TestTheDefaultsTheDocsStateAreTheCodesConstants` ties the parenthesised default in each field's doc tag to the code's constant for all 22 limits, the five top-level stream, checkpoint and key defaults (`server.Default*`, `keys.DefaultGrace`), `log_level` (derived from `(&File{}).Level()`) and the four quill-owned topic defaults (retention, segment bytes, max batch bytes, and max payload bytes derived from `quill.MaxPayloadBytes`, so a quill change that moves it fails the test). A guard fails any field from `Fields()` that is in the table, in a small "stated, no constant" set (for example `(off)`, `(the retention)`, where the doc must still say so), or in an explicit "none" list; an unclassified new field fails with a message to classify it, and a table entry naming a non-existent field also fails. This was the first attempt's missing half: both skeptic points (coverage of every field, and a guard against new ones) are addressed.
- *Least-code rung:* minimum that works: one test in `internal/config` reading the doc tags through `Fields()` and the exported constants; no production change, no struct merge. Imports added: quill, `internal/keys`, `server`, `regexp`, `slices` (quill and `server` were already imported by the package; no new dependency).
- *Test failed before.* The test is new, so it failed against mutations: `DefaultLease` 30 s to 45 s, `DefaultBodyBytes` 4 to 8 MiB, `keys.DefaultGrace` 24 h to 48 h, doc-tag edits to retention (12h), segment bytes (16 MiB) and `log_level` (warn), and an added unclassified field. Each failure names the field and the code's figure.
- **Fix-skeptic outcome: FIXED-VERIFIED.** (1) Mutations of `DefaultLease`, `DefaultReadRecords`, `DefaultConns`, `DefaultWriteTimeout`, `DefaultStreamTTL`, `keys.DefaultGrace` and two doc tags each fail; the unmutated tree passes. The skeptic also ran quill's constants (retention 24 h to 48 h, max batch 16 to 32 MiB) in a scratch copy through a `replace` in a scratch module file, with `$GOMODCACHE` untouched, and the test failed on `topics.NAME.retention` and `topics.NAME.max_batch_bytes`; the fixer had not run those. (2) The chain doc tag, then `reference.md`, then constant is closed at every link (`reference.md` is checked against the tags at `cmd/quill-relay/main_test.go:720-729`). Minor weakness, inferred: the matching accepts the figure anywhere in a parenthesis that starts with it, so `(30s, ...)` would pass. A default stated outside the config doc tags (for example CLI help text) is out of this finding's scope. (3) Only `internal/config/config_test.go` changed; no production file, golden file or exported API; `FUZZTIME=0 hack/gate.sh` all ok (PARTIAL only because fuzz was skipped); `FuzzLoad`, the one fuzz target in the package, ran 20 s and passed. (4) `go test -race -count=5 ./internal/config` passed; no goroutines, resources or unchecked errors. (5) The test reads `Fields()` (`internal/config/config.go:184`), the function that generates `docs/reference.md`.

---

## Provenance of the fixes

Verified when this record was written: `e758de2`, `2d0e5e1` and `b4fb4b8` are commits in the repository and ancestors of `254e6d5`, with the subjects quoted above. Each fix was developed in its own worktree and reviewed by a fix skeptic before merge. For all three the first attempt was rejected and a second one is the one now on `main`. The rejected attempts' branch names collided with the retained ones and are not part of the tree.

## Prior-classed items

| ID | Class | Matched | Note |
|---|---|---|---|
| A1-6 | prior-refuted | first pass F15 (refuted), with F05 (fixed) and F39 (fixed) as context | Narrower proposal; whether it escapes F15's refutation was left open (see A1-6) |

No item of this dimension was classed prior-fixed or prior-deliberate. A1-9 is also adjacent to the first pass's F19 (refuted) but was classed new, since F19 did not cover default figures in doc prose.

## Coverage statement

**Lens B-dedup: returned** (nothing missing). The auditor's coverage record counts 8 candidates; the ledger holds six findings and the lens lists nine clusters under "considered and not recommended". The data does not say how the 8 maps onto those, so it is not reconciled here.

**Checked and found clean** (reported from the auditor, verified by reading unless noted):
- The atomic write (temp, fsync, rename) is already factored into `internal/atomicfile`; its three callers (`server/rebuild.go:134`, `internal/keys/store.go:310`, `internal/keys/file.go:219`) share it, and no other `os.Rename`, `CreateTemp` and `Sync` pair exists outside it. `server/storage.go:81` syncs a quill segment, which is a different act.
- The shipper writes no file of its own (its offset is quill's consumer file): grep of `ship/` for `WriteFile`, `OpenFile` and `Rename`.
- Bounded read plus strict decode is shared (`codec.ReadLimited`, `codec.DecodeStrict`) by the key file, bindings and access file (`internal/keys/file.go:66,80`, `store.go:178-180`, `server/access.go:63,70`). Per-site permission checks and error mapping differ, and `store.read` must Stat the same descriptor it reads (`store.go:175-176`), so a combined helper would save about 2 lines per site. Not recommended. `internal/config/config.go:96` alone uses an unbounded `os.ReadFile`; noted, not filed, since the operator owns that file.
- Name and ID validation: `codec.ValidName` and `codec.NameRule` are used by envelope, wire, keys, access, server and client; `codec.DecodeHex` everywhere except one client site (filed in the first pass; the fixed-constant `mustHex` and `DecodeString` uses differ in purpose).
- Error-to-status mapping: one `classify()` (`server/http.go:236-290`) for every ingest-path error; panics go through the same `send`; the client has one `StatusError`. No second table.
- Server decode and validate: `control[T]` (`server/http.go:508-519`) serves the five JSON-body handlers, with `query()`, `streamID()` and `consumerName()` shared. `handleHead`, `handleStat`, `handleOffset`, `handleStreams` and `handleConsumers` share only an allow-then-log prelude, ordered on purpose (authorise before the topic lookup, decision 46); a helper would save about 3 lines per handler.
- Key-store mutation: `Issue`, `Redeem`, `Bind` and `Revoke` all go through `Store.change` (`store.go:261-312`). The principal-name check plus `notAKey` in `Issue` and `Bind` (`store.go:321-326, 400-406`) is the only repeat.
- Wire checkpoint encode and decode share `Stream.valid` and `Stream.after` (`internal/wire/checkpoint.go:57-79`).
- Config to server mapping is hand-written but guarded by `TestEveryFieldOfTheFileIsUsed` (`internal/config/config_test.go:55-86`). A1-9's fix now also ties the stated defaults.
- TLS configuration has three production constructions (`server/keys.go:158`, `client/identity.go:75`, `server/serve.go:40`); the client's is the one non-test `InsecureSkipVerify`, carrying its TLS-exception marker. A shared constructor would move the marker the gate greps for (decision 29) for a one-line gain.
- Client request building: `control[T]` and `Client.call` are the single path for JSON routes; only `postAppend` builds its own request, for a different trace, content type and limit.
- `cmd/quill-relay` helpers (`parse`, `dialer`, `topicFlag`, `openStore`) already factor most flag handling; the exit-code mapping is one switch per command.

**Considered and not recommended** (reported; the lens's own list):
1. Moving `fixedPrincipal`, `allowAll`, `headerAuth` and `anyone` into a shared non-test package: decision 18 puts fakes in `_test.go` files, so it changes a numbered decision (semantic), for about 12 lines.
2. One shared real-relay-behind-`httptest` harness for the client, ship and relayd tests: each version differs (restart on the same address with a wrap hook; a down switch and a log sink; different principals), and a shared package cannot import client or server tests (cycles). About 40 lines saved at the cost of parameters.
3. Merging `keystest.TLS` with `Keys.TLSConfig`: `keystest` cannot import `server` (server's own tests import `keystest`), so the copy is forced; it lacks `SessionTicketsDisabled`, which `server/auth_test.go` checks against the real config.
4. A shared internal package for the three mains' signal preamble (`cmd/quill-ship/main.go:43`, `cmd/quill-relayd/main.go:55`, `cmd/quill-relay/main.go:138`) and the exit constants: 5 lines per program.
5. The fixed-window rate limiters `attempts.take` and `rotations.take` (`server/enrol.go:57-103`) repeat the minute rollover and the retry arithmetic, about 8 lines; each resets different maps, so a shared type would be churn.
6. `server/topic.go`: `int64(t.s.cfg.StreamTTL/time.Second)` at 306, 334, 365 and two `table.Snapshot` calls at 306 and 334 could share two tiny helpers, about 2 lines; fine to do in passing.
7. The reopen decision uses `failed(log, err)` at `server/topic.go:161,313` but only `errors.Is(err, quill.ErrFailed)` at `server/read.go:121`. Unifying changes when a reopen starts, so it needs a test first, and quill returns `ErrFailed` at the head of a failed log; not filed. This is a possible inconsistency, inferred from reading, not reproduced.
8. Client topic-path building (`reader.go:58`, `stream.go:140`, `reader.go:284`, `client.go:419`) is harmless because topic names are `[a-z0-9_-]`.
9. The principal-name check plus `notAKey` in `Issue` and `Bind`: 3 lines twice.

**Not covered.**
- Dynamic behaviour: the lens is static. It did not run the full suite, `-race`, or the `live/` harness (containers, the two Linux hosts); `live/live_test.go` was read only for helper duplication (lines 127-129, 373-440). The skeptics and fix skeptics did run tests (see each finding), on scratch copies and detached worktrees; no Linux host or container run was made for this dimension.
- `internal/streams`, `internal/logbudget`, `server/serve.go` (`limitListener`) and the rest of the `server/http.go` limits and slots logic were skimmed for repeated patterns, not read line by line. `client/consumer.go` and `ship/ship.go` were read only around retry, hex and error paths.
- Fuzz and golden test files (`internal/*/fuzz_*_test.go`, `golden_test.go`) were not compared with one another for shared harness code.
- `docs/userguide.md` and the other documents were not compared with the code for duplicated tables, apart from the status table in `docs/protocol.md` and `docs/reference.md`.

**Caps and limits applied (no silent caps).** No cap on candidates or findings is recorded. Line savings are counted from the cited sites and rounded, not measured by prototyping: treat them as estimates (inferred). The auditor's scratch run of `go test ./cmd/quill-ship` overran the 2-minute limit and was cancelled; the scratch copy was restored and left clean in the copy and in the repository. The skeptics for A1-4, A1-7 and A1-8 ran nothing and did not re-run the auditor's reproduction; the A1-9 baseline failure of two tests under load was not re-run alone, and the A1-9 fix skeptic's mutation checks supersede it. No private key or token was printed in any run; only a truncated public pin was echoed. The fix gates ran with `FUZZTIME=0` for the full gate; the fuzz targets of touched packages were run separately for 20 s each, so the long fuzz step was not run for any of the three fixes.
