# quill-relay audit: the diff-scoped A1 read (stage 2, wave W7, lens A1d)

*A point-in-time record. **Range: `v0.1.5..501588f`, which is `v0.1.5..v0.2.0`; tree: `501588f`** (the commit the tag `v0.2.0` points to). The range is the one
[docs/design/audit-prompt.md](../../design/audit-prompt.md) names for this lens ("`v0.1.5..HEAD`, the tag this stage started from"); HEAD was `501588f` when the lenses
ran. Size, **verified here** (`git rev-list --count v0.1.5..501588f` and `git diff --shortstat v0.1.5 501588f`): 240 commits; the non-test Go files of the
range are 41 files, +4,499 and -567 lines; the test files are 182 files, +21,410 and -401. The last A1 round before it (round 4, record
[a1-round4/](a1-round4/)) examined `9be05ef`, which is `v0.1.5-1` (**verified here**: `git rev-list --count v0.1.5..9be05ef` is 1), so the range is that round's
tree plus one commit and everything after it: every fix of the stage 2 audit, which is what this lens exists to read again. The lens reports were written on
the evening of 2026-12-02, local time (UTC-7), which is 2026-12-03 in UTC; the fixes and the ledger entries that follow them are of 2026-12-03.*

*Labels. **Verified** = run, or the exact lines read, by the lens or the skeptic that the report named in the line says so (their scratch trees are under
`docs/_scratch/`, which is gitignored and not in the repository, so none of that evidence is in a clone). **Verified here** = checked by the writer of this
record with git or grep, command named. **Reported** = a scratch report, the ledger or a commit message says it, and this record's writer did not check it.
**Inferred** = constructed; the basis is given. The finding form is the audit prompt's: claim, grounds, warrant, backing, rebuttal. The skeptic's verdict
files are the authority on which candidates stand; a candidate with no verdict file is listed as such and is not counted as a finding.*

The lens has three parts in the prompt (`A1d-code`, `A1d-tests`, `A1d-docs`). This record covers the two code reports (client side, and server side with the internal
packages) and the documents report. **No report of `A1d-tests` is among the sources this record was written from: that part is "not recorded", and nothing below
says its work was done.**

## Outcome

28 candidates were filed: 4 on the client side (`A1d-C1` to `A1d-C4`), 6 on the server side (`A1d-S1` to `A1d-S6`) and 18 on the documents (`A1d-D1` to `A1d-D18`).
Six of the ten code candidates have a skeptic's verdict file; the other four and the eighteen document candidates have none.

| Verdict | Count | Which |
|---|---|---|
| CONFIRMED | 3 | A1d-S2, A1d-S3, A1d-C2 |
| SPLIT (the mechanism confirmed, part of the claim refuted; no single word of the three fits) | 3 | A1d-S1, A1d-C1, A1d-C3 |
| REFUTED outright | 0 | |
| PLAUSIBLE | 0 | |
| No skeptic verdict file | 22 | A1d-C4, A1d-S4, A1d-S5, A1d-S6, A1d-D1 to A1d-D18 |

No candidate loses an acknowledged record, changes a stored or wire byte beyond what `docs/protocol.md` already names, or breaks a guarantee G1 to G10 (both code
lenses, **verified** by their own reading and by running scratch probes; the skeptics did not contradict it). Severity: all the confirmed or split candidates are low
or info; the lenses filed A1d-S1, A1d-S2 and A1d-C1 as medium and the skeptics brought each to low.

| Id | Lens | One line | Verdict | Severity (lens, then skeptic) | What became of it |
|---|---|---|---|---|---|
| A1d-C1 | client | a range the relay lacks after a restore is neither a Warn nor in `Stat.Gaps` | SPLIT | medium, then low | Warn and doc comment fixed in `a8acf15`; the count **held** (ledger A1d-C1) |
| A1d-C2 | client | `append` prints "N of M records are stored" with N below the stored count after a lost answer and a later refusal | CONFIRMED | low, low | the two comments fixed in `12ecafc` and `4a6cb10`; the message **held** (ledger A1d-C2) |
| A1d-C3 | client | `build/quill-relay` never runs `go mod verify`, so an altered module cache builds | SPLIT | low, then info | fixed in `0b6bb78` |
| A1d-C4 | client | three visible changes missing from the release notes | no verdict file | low | present in the notes now (item 12 of section 3, **verified here** by reading `release-v0.2.0.md`) |
| A1d-S1 | server | one topic's stalled fsync stops every topic's checkpoint and idle-failure watch | SPLIT | medium, then low | the doc comment corrected in `12ecafc`; no code change; **no ledger entry** (see "Held") |
| A1d-S2 | server | a wait for the bindings lock that times out answers enrol and rotate 500 `storage` | CONFIRMED | medium, then low | **held** (ledger A1d-S2) |
| A1d-S3 | server | the wire `stat`, `head`, `consumers` and `offset` routes wait through a stalled disk | CONFIRMED | low, low | **held** (ledger A1d-S3) |
| A1d-S4 | server | a refused reload names the stored write timeout as "running" | no verdict file | low | the same four lines as A7-B2 (4); **held** under A7-B2 |
| A1d-S5 | server | three behaviour changes of exported API missing from the release notes | no verdict file | low | present in the notes now (item 12, **verified here**) |
| A1d-S6 | server | the checkpoint-expiry Warn has no budget (evidence against A5-8's premise) | no verdict file | low (evidence only) | none; A5-8 is the owner's, answered |
| A1d-D1 to D18 | docs | the release notes and the documents against the code and the ledger | no verdict file | | corrected, see "The documents lens" |

## The client-side lens (`a1d-code-client`)

**Read.** In full: `client/producer.go`, `client/consumer.go`, `client/identity.go`, `build/quill-relay`, `build/mktar/main.go`, both CI workflows,
`internal/keystest/keystest.go` and `support.go` (their diffs), `ship/ship.go` lines 130 to 590 and every hunk. The whole diff plus the surrounding function:
`client/client.go`, `client/reader.go`, `client/stream.go`, `cmd/quill-relay/main.go`, `cmd/quill-relayd/main.go`, `cmd/quill-ship/main.go`, `hack/gate.sh`,
`hack/fuzz.sh`. Read outside the list because an interaction needed it: `internal/keys/file.go`, `server/server.go` (`Reload`, `Close`), the `internal/wire` diff.
(All **reported**: the lens's Coverage section.)

**Candidates.**

### A1d-C1 A range the edge deleted below the relay's restored mark is a Warn nowhere and is not counted

Class degradation; lens medium (0.5), skeptic low; verdict **SPLIT** (`docs/_scratch/refute-c1/verdict.md`); disposition: Warn and comment **fixed**, count **held**.

- **Claim.** When a relay restored from a backup has a mark below what the edge has since deleted, `Shipper.takeBack` clamps the resend to the edge's first record; the
  range between is lost, the relay records the gap, but the shipper's `Stat.Gaps` stays 0 and the progress line's `gaps=` reads 0.
- **Grounds.** Reproduced by the lens and again by the skeptic in a scratch copy, with the existing test
  `TestARelayRestoredBelowWhatTheEdgeDeletedGetsWhatRemainsAndRecordsTheGap` plus one log line: `Stat{... Shipped:550 Gaps:0}`; the shipper's log has two Warns
  (`the relay's mark is below this shipper's offset`, relay_hwm=50 offset=1551; `shipping again from the relay's mark`, from=1001 was=1551 records=550) and an Info
  (`the relay recorded a gap in the stream`, sequences=950 before=1001). Code: `ship/ship.go:340` (the clamp), `:346` (`Commit`), `:437` and `:488` (`contiguous = s.resendFrom`),
  `:525-529` (the Info branch, no count).
- **Warrant.** `contiguous` is the unclamped value, so the first batch after the move takes the branch documented for "what the edge deleted", which does not count.
- **Backing.** scope.md G5 ("reported at both ends"), the `Stat.Gaps` comment, decision 93.
- **Rebuttal and the skeptic's ruling.** Where the claim fails: that `contiguous` is unclamped is the written design (`ship.go:429-434`), and decision 93, `docs/userguide.md:312-313`
  and `:797` and the test's own comment all call this an Info line; "monitoring on Warn sees nothing" is false, two Warns fire (`ship.go:268`, `:352`). Where it holds: the
  `Stat.Gaps` comment read literally says to count it, so the documents disagree with each other; the Warn does not name the range and `records=550` understates what the
  relay lacks (1,501). Nothing recoverable is lost by the missing count. Fix classes the skeptic named: (a) a Warn naming `[resendFrom, from-1]`, not held; (b) counting it in
  `Stat.Gaps`, which changes an exported field's meaning and the `gaps=` output and contradicts decision 93's words, held.
- **Fixed in `a8acf15`** (verified here, `git show a8acf15`): `takeBack` now Warns "the edge log deleted records the relay lacks before they were shipped again; they are lost"
  with `from` and `to` when `from > s.resendFrom`, and the `Stat.Gaps` comment says the range is not counted; `TestARelayRestoredBelowWhatTheEdgeDeletedGetsWhatRemainsAndRecordsTheGap`
  gained the assertion of that line. Fix-skeptic outcome: **FIXED-VERIFIED** (reported by the audit session in the audit session's note; the verdict file is not among the sources).
- **Held.** Ledger entry A1d-C1 (count): recommended no count, keep decision 93; runner-up count it and amend decision 93 and the guide. Owner's answer: open.

### A1d-C2 `append` states a count that is lower than the stored count after a lost answer

Class bug in a message; lens low (0.35), skeptic low; verdict **CONFIRMED** (`docs/_scratch/refute-c2/verdict.md`); disposition: comments **fixed**, message **held**.

- **Claim.** After a request is stored but its answer is lost (a timeout) and the retry is refused for good (a 401 or 403 after a revocation), `Producer.Acked()` is below the
  stored count and `quill-relay append` prints, unhedged, "N of M records are stored ... the rest were refused" (`cmd/quill-relay/main.go:415-419`); the `Acked` doc says
  it is "how many are stored" (`client/producer.go:201-209`).
- **Grounds.** Reproduced twice. The lens: a fake relay stores request 1 (3 records) and does not answer within `RequestTimeout`, then answers request 2 with 403: `Acked()=0`,
  relay stored 3. The skeptic: a real relay behind a wrapper, same result (`Sync` returned 403, `Acked()=0`, the relay held request 1; two requests seen, the second a resend from
  sequence 1). `refusedForGood` is true for that error (`main.go:442-445`), so the unhedged branch is taken (read, not run, for the CLI itself).
- **Warrant.** A request whose answer did not arrive stays in `recs` and is sent again; a permanent refusal of the retry ends the producer with `acked` below the relay's mark.
- **Backing.** G2 ("an error means unknown, not lost", `producer.go:303-305`); the wording the owner approved in A1-39.
- **Rebuttal.** The sequence is narrow (a timeout, then a refusal, in one producer); the duplicates it can cause are not loss. No rule resolves earlier unknowns before a
  permanent refusal (the skeptic looked for one and found none).
- **Fixed.** The `Acked` doc comment in `12ecafc` (comments only, **verified here**: the diff is a comment) and the stale code comment at `main.go:418-420` in `4a6cb10`
  (the docs skeptic's finding A9: the old comment said nothing of an earlier request was stored). The message is not changed: CLI output, owner-approved wording.
- **Held.** Ledger entry A1d-C2: recommended yes, keep the hedged branch ("at least N of M records are stored") when the producer holds records sent and not acknowledged.
  Owner's answer: open.

### A1d-C3 The release build is not isolated from the builder's module cache, build cache or proxy

Class security; lens low (0.3), skeptic info; verdict **SPLIT** (`docs/_scratch/refute-c3/verdict.md`); disposition: **fixed**, in the narrow form.

- **Claim.** `build/quill-relay` pins the build environment (A4-1) but not `GOMODCACHE`, `GOCACHE`, `GOPROXY` and the like, and runs no `go mod verify`.
- **Grounds.** Reproduced by the lens and by the skeptic: a module cache holding quill v0.2.1 plus one extra `.go` file builds, and the binary runs the extra `init`; `go mod verify`
  in the same environment says "dir has been modified". Go checks `go.sum` against the downloaded zip, not against the extracted tree.
- **Where the claim fails (skeptic, reproduced).** A poisoned zip from a proxy fails the build with a checksum mismatch, so the inferred sentence about
  `GOSUMDB=off GOPROXY=<other>` is wrong for the dependency; the script signs nothing (it writes `SHA256SUMS` and an SBOM); and the warrant fails on its own terms, since an actor who controls the
  environment of a bash script also controls `PATH`, `BASH_ENV` and `GIT_*`. `go mod verify` closes one door of many; it is meaningful against an accidental edit of the cache.
  Only the `go mod verify` line is worth doing; the fresh-cache part of the lens's sketch is not recommended.
- **Not held** (skeptic): it changes no stored or wire format, route, API, flag, or product output; it only newly refuses an already-modified cache.
- **Fixed in `0b6bb78`** (verified here, `git show 0b6bb78`): `build/quill-relay` runs `go mod verify` after the version is decided and exits 1 naming the module cache if it fails;
  `build/release_test.go` gained `TestReleaseRefusesAModuleCacheThatDoesNotMatchGoSum` with a fixture cache. Fix-skeptic outcome: **FIXED-VERIFIED** (reported, audit session's note). **This is a
  change to shipped build tooling on `w7-audit`; `v0.2.0` is unchanged.**

### A1d-C4 Three visible changes the release notes did not state

Class doc; lens low (0.4); **no verdict file.** (1) The error value of `Sync`, `Close`, `Stream.Append`, `ReadWait` and `Follow` is now joined with the relay's last retried refusal;
(2) a `Client` that holds a `Consumer` opens a second TLS connection (`5b29fb4`), which counts against the per-address connection bound; (3) the `enrol revoke` success sentence changed.
All three are now in item 12 of section 3 of `release-v0.2.0.md` (**verified here**, read at lines 66 to 73).

**Interactions the lens examined, with its verdicts** (**reported**, the lens's table; all "checked and clean" except where a finding is named): the producer's halved batch against backoff and
`Close`; the producer's `answer` against `Sync` and `Close` (clean, except C2's count); `connGate` (`0b6e308`) against the traces of `postAppend`, `Enrol` and the renewal; the consumer renewal,
commit serialisation and the lease lane (`8d151f1`, `9244b51`, `5b29fb4`; one inferred marginal note, not filed: the renewal closes the lease connection, which is shared by every Consumer of the
Client, so another consumer's request in flight on it fails once); the shipper's mark re-read, gap handling and stop path (one finding, C1); pin saves, rotate and symlinked key files (a behaviour
edge, not filed: a symlinked key file is now rewritten at its target, which fails on a read-only directory where v0.1.5 replaced the link); `append`'s interrupt path against `Producer.Close`; the
daemon's stop at start, stop during a reload, exit statuses and reload summary.

**Looked at and found clean** (**verified**, the lens): `retryAfter` re-derived for four overflow inputs; wire and stored bytes from the client side (only `CommitRequest.Next` is now a `*uint64`, so
`Commit(0)` sends `{"next":0}` where v0.1.5 sent `{}`, both 400 at the relay, `server/lease.go:298`); the exported API of `client` and `ship` (a go/ast dump of exported declarations compared, not
`go doc` by eye: additions only, as release notes section 2 says); the CLI forms of the client fixes; relay-supplied text in output (the one residue, a relay-chosen newline printing as an extra line,
is A3-12 choice (a), prior-held); `keystest` is imported by no non-test package; CI (`govulncheck` under `bash -e`, the `pr-issue-link` skip on `github.actor`, actions pinned by commit);
`build/mktar` (non-regular files refused, sorted names, fixed owner, mode and time, a name over 100 bytes an error, the version held by a regex).

**Checked and refuted by the lens, so that it is not raised again:** an ignored file in the tree that the dirty check would miss and Go would compile (`go list` refuses a `~`-named file; `_*` is ignored by
Go; no `go:embed`; `vendor/` is not ignored).

**What it ran.** `go vet` on the client side packages (exit 0); `go doc -all` of both trees; targeted tests: `TestARelayRestoredBelowWhatTheEdgeDeletedGetsWhatRemainsAndRecordsTheGap -v` once (with an added
log line, reverted), `TestRequestsThatBeginTogetherShareOneConnection`, `TestOverlappingCommitsLeaveTheCachedOffsetAtTheRelaysLast` and `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease` three
times each under `-race`, `TestAShipperLooksAtTheRelayAfterASendItRetried` twice under `-race`; four probes written, run and deleted; a poisoned-module-cache build. All reported ok.

**Not covered** (the lens's own list): `hack/skew.sh` and `hack/skewprobe`; every `_test.go` file but the few used (the tests are `A1d-tests`); `internal/config`, `internal/logbudget`; `docs/reference.md` and the
other documents (`A1d-docs`); the unchanged remainder of `cmd/quill-relay/main.go` and `cmd/quill-ship/main.go`. **Not run:** the race detector ten times on the interacting packages (the prompt asks for
it; the lens ran three repetitions of four targeted tests and said so), whole-package race runs, fuzz, benchmarks, `build/quill-relay`. Not verified: that a real relay, not a fake, shows C2's sequence
(the skeptic's run with a real relay behind a wrapper later did); the `GOCACHEPROG` and `GOSUMDB` variants of C3 (the skeptic refuted the `GOSUMDB` variant for the dependency).

## The server-side lens (`a1d-code-server`)

**Read.** Whole files or whole surrounding functions: `server/topic.go` (lines 100 to the end), `server/rebuild.go`, `server/topicstat.go`, `server/reloadstat.go`, `server/lease.go`, `server/read.go`,
`server/enrol.go`, `server/serve.go`, `server/server.go`, `server/http.go` (diff and most of the rest), `internal/streams/streams.go`, `internal/wire/checkpoint.go`, `internal/wire/control.go`,
`append.go`, `errorbody.go`, `wire.go`, `internal/keys/store.go` and `file.go`, `internal/config/config.go` (including all of `Async`), `internal/logbudget/logbudget.go`, `internal/codec/strict.go`,
`internal/atomicfile/atomicfile.go`, `server/access.go`, `server/keys.go`, `server/storage.go`. By diff only, clean: `server/auth.go`, `internal/keys/keys.go` (comment-only). (**Reported**: the lens's Coverage.)

**Golden files** (**verified** by the lens, reading `internal/wire/golden_test.go` and `git show v0.1.5:`): the v1 checkpoint goldens are kept byte for byte and renamed `...V1`; the v2 goldens are new; one
golden fixture changed, `goldenBindings` in `internal/keys/golden_test.go` now names `goldenOther` as the token's `retires` key (the old fixture held a rotation token for a key in its grace, which `Redeem` refuses
after A1-11 and A6-17); the file format is unchanged.

### A1d-S1 One topic's stalled fsync stops every topic's checkpoint and idle-failure watch

Class degradation; lens medium (0.45), skeptic low; verdict **SPLIT** (`docs/_scratch/refute-s1/verdict.md`); disposition: doc comment **fixed**, code **not changed, no ledger entry**.

- **Claim.** One checkpointer goroutine runs `t.checkpoint(); t.watch()` over the topics in turn (`server/server.go:478-492`); `checkpointNow` calls `log.Sync(t.s.ctx, ...)`, bounded only by the relay's own
  shutdown (`topic.go:404`). While one topic's flush stalls, no other topic is checkpointed and no other `watch()` (the A1-21 fix) runs; the A5-18 figures then misreport the others.
- **Grounds.** Reproduced by the lens (scratch test, the repo's `diskStall` wrapper, two topics, `checkpoint_interval` 20 ms): after 1.5 s the healthy topic is dirty with no checkpoint file, `age=1s`, `failing=false`;
  after the stall is released the file appears. The skeptic read the code and quill v0.2.1: real quill's `Sync` takes `l.mu` first (`flush.go:291-292`) and the flusher holds it through `a.f.Sync()`, so `ctx` never gets a
  chance; the wrapper honours `ctx`, which real quill does not, so the claim is slightly stronger than the test models (not reproduced against real quill).
- **Warrant.** A serial loop and an unbounded wait.
- **Where the claim does not hold (skeptic).** "The figures misreport the others" is wrong as stated: `CheckpointFailing` is defined as "the last attempt failed" and no attempt is made on the healthy topic;
  `CheckpointAge` is "how long since the file was last known to hold its table", which is exactly what grows, and the dump prints it. Only the parenthetical "at most about `checkpoint_interval` on a topic that writes"
  (`server.go:555`, `docs/userguide.md:584-585`) stops being true. The trigger needs one topic's storage to stall while the others' works: topics share the root, so the common stall (one volume) stalls every topic and
  its checkpoint alike. The cost is bounded and documented (a checkpoint is a shorter rebuild, decision 42; G1 and G2 rest on the log). Not new: the loop and the unbounded `Sync` are v0.1.5's; only `watch()` was added.
- **Disposition.** Skeptic: not held (a goroutine per topic, a per-pass bound that sets `CheckpointFailing`, or only the doc correction; none changes a stored or wire format, status, flag, exported API or default; a bound
  that sets `CheckpointFailing` changes what that field means in an edge case, "mention to the owner"). Applied: the `CheckpointAge` doc comment says "unless the checkpointer is blocked", and the user guide's sentence about
  `checkpoint_age` was reworded in `84698a8` (commit-message report; not re-read here) (`12ecafc`, comment only, **verified here**). **No code change, and the ledger has no entry for it**: the code part is therefore open and
  nobody is asked about it. Recommended (the skeptic's): one of the three, a goroutine per topic being the cleanest; confidence not recorded.

### A1d-S2 A timeout waiting for the bindings lock answers enrolment and rotation with 500 `storage`

Class degradation; lens medium (0.4), skeptic low; verdict **CONFIRMED** (`docs/_scratch/refute-s2/verdict.md`); disposition **held** (ledger A1d-S2).

- **Claim.** `Store.change` gives up after `lockWait` (5 s) with `keys.ErrUnavailable` (`internal/keys/store.go:353-359`); `handleEnrol` and `handleRotate` map only `ErrRefused` (and `ErrFull` on rotate), so anything else is
  500 `storage` (`server/http.go:323-326`); the same condition on the authentication path is 503 `busy` with `Retry-After` (`http.go:420-424`).
- **Grounds.** Reproduced by the lens and by the skeptic (a scratch test holding the flock on the bindings lock file): both routes answer 500 `storage` after 5 s, with no `Retry-After`; after the release the same token
  enrols (200), so it was never touched. The client keeps its key file and returns `ErrEnrolUnknown` ("the token may be spent"), where only a 503 `busy` with `Retry-After` is read as "not processed" (`client/identity.go`).
- **Warrant.** Nothing was bound, so 503 `busy` is the row the protocol uses for "not processed".
- **Backing.** G10; A5-22 and its fix (the budget 503); the protocol status table; decision 66.
- **Rebuttal.** Before `391079b` the request hung, so this is an improvement; a 5xx is retryable by G10's letter; the holder is a rare operator-side fault. **Correction by the skeptic:** `enrol list` takes no lock (`store.go:313-318`) and cannot be
  the stuck holder the lens named; the triggers are a stalled disk during the relay's own change or a stopped `enrol issue`, `bind` or `revoke`.
- **Held.** A status code and a header on two routes. Ledger entry A1d-S2; recommended yes (503 `busy` with `Retry-After`, a test per route, a row of the changes table). Owner's answer: open.

### A1d-S3 The wire `stat`, `head`, `consumers` and `offset` routes wait through a stalled disk

Class degradation; lens low (0.3), skeptic low; verdict **CONFIRMED** (`docs/_scratch/refute-s3/verdict.md`); disposition **held** (ledger A1d-S3).

- **Claim.** A5-26 (`decd27c`) made `Server.Stat` and the dump answer within 250 ms of a stall; the HTTP routes call `log.Stat()`, `Consumers` and `OffsetForTime` directly (`server/read.go:197-233`, `lease.go`), after `c.log()` takes `t.mu`
  (`http.go:533-545`).
- **Grounds.** Reproduced by the lens (a stalled topic: `GET .../stat` and `/head` unanswered in 3 s each while `Server.Stat()` returned `LogUnread=true InFlight=8 SyncWait=6.2s`; the harness stands for quill's lock). The skeptic read the relay and
  quill v0.2.1 (no reproduction): `Log.Stat` and the read view take `l.mu`, which the flusher holds across a stalled fsync. **Worse than the lens said:** the request slot is released only when the handler returns (`http.go:668-670`), not at the write
  timeout; `WriteTimeout` does not interrupt a handler blocked on a mutex, and a client's timeout does not free it, so each timed-out poll keeps one of the principal's 8 slots (256 in all) until the disk answers; an append in progress holds the
  topic's mutex across its wait, so `c.log()` also blocks every route of that topic.
- **Rebuttal.** Every route of a stalled topic waits, so stat is not special; nothing documents that the wire `stat` answers during a stall (`docs/protocol.md` stat row, scope.md G9), and the SIGUSR1 dump is the documented tool, so this is a gap and
  not a contradiction.
- **Held.** A bounded wait answering 503 `busy` is a route behaviour change. Ledger entry A1d-S3; recommended yes in two parts (watch `r.Context()` so a gone client frees its slot, partial; then a bound answering 503 `busy`). Owner's answer: open.

### A1d-S4 to A1d-S6 (no verdict file)

- **A1d-S4** (doc, low): a refused reload names the stored write timeout as "running" (`server/server.go:302-304`, `:382-390`); deliberate and tested (`TestAReloadAfterALoweredWriteTimeoutIsHeldAgainstTheLoweredOne`);
  the wording is the same line as A7-B2 (4), **held there**.
- **A1d-S5** (doc, low): three behaviour changes of exported API missing from the notes: `Server.Reload` returns nil after a removed topic's log fails to close; an `Authorizer` is asked `OpConsume` with an empty consumer; `server.New` with
  `Limits{WriteTimeout: d}` and no `Wait` fails when d is not above 30 s. All three are now in item 12 of section 3 (**verified here**).
- **A1d-S6** (evidence only, low, inferred from code, not run): `noteExpired` writes one Warn per checkpoint pass that expires a stream, with no budget, which after the first `stream_ttl` could be 8,640 a day a topic; A5-8 is answered
  ("no budget needed, expiry is rare"), so this is evidence against its premise and not a finding. No change.

**Interactions the lens examined** (**reported**, ten pairs): the eviction, gap and expiry Warns after unlock (clean); `Touch` marking dirty, `ckAt`/`ckFail` and the probe (clean); `watch()` against the checkpointer loop and `Close` (A1d-S1);
`Serve` limits against `Reload`'s clone, `Wait` against the running write timeout, `Reloads`, `Reload` returning nil, and the closed check per topic (clean apart from S4 and S5); the lease counter, names per principal, delete listing consumers
and the stranger's lifted bound (one lock, one counter; clean); the bounded bindings lock against the A5-22 text and `handleEnrol`/`handleRotate` (A1d-S2); rotation rules in `Issue`/`Redeem`, `Create` by temporary link and the missing-file 503 (clean);
the body sized from `Content-Length` against 4 MiB slots and decision 48 (bounded by the 1 GiB figure; clean); the rebuild by `Scan` against the hole Warns and the v2 load (clean); the budget keys with the bound (clean).

**Looked at and found clean** (**verified**, the lens): lock order read at every acquisition (`ckmu -> mu`, `lmu -> mu`, `reload -> mu`, `reload -> tmu`, `s.mu` never held across a topic call, file lock then `Store.mu`; no cycle); the new log calls are all made
with no topic or server lock held; the counters (`inflight`, `syncClock.n`, `liveLeases`, `gaps`, `reopens`, budget `held`) cannot go negative; `readSized` against `io.ReadAll` over 12 sizes, 9 declared lengths and chunked readers (identical bytes and error-ness, a scratch
differential test); the clocks (`streamNow`, `syncClock`, leases, key expiry); the victim cache's invariants; checkpoint v2 decode (`LastUsed` is not range-checked, but the file is the relay's own and CRC-guarded); `Create` by temporary link and its doc sentence ("a crash leaves at most the temporary file ...") is wrong for
a crash between the link and the `Remove` (wording only, not filed); the `Async` log queue (no lost wake-up); the `handleRecords` wait path; `noteGap` (no false positive from retention); the `Reload` and `Serve` limit hand-off (a path left open: two concurrent `Reload`s plus a new `Serve` could leave
`Wait` above a new listener's write timeout, not reachable from the daemon, which serialises reloads); `DELETE` of a consumer lists every consumer under `t.lmu` (20 to 35 ms median with about 900 consumers on a loaded machine; the same order as `roomForLocked` already costs; a contended run was started and stopped,
no contended figure is claimed). Prior-held, not re-argued: A3-1, A3-5, A3-6, A3-7, A5-8, A5-26's trade-offs, A1-34.

**What it ran** (all in a scratch copy, `GOWORK=off`): `go build ./...`, `go vet ./server ./internal/...`, `go doc -all ./server` in both trees (additions only), four scratch tests (the three reproductions above and the `readSized` differential, all passed and printed the figures quoted), one
stopped scratch test (the contended `DELETE` cost), and seven existing tests three times under `-race` (the reload, close and stat tests), all ok. **Not run:** the race detector ten times on whole packages (the prompt asks for it; three on seven targeted tests were run), fuzz, benchmarks, `hack/gate.sh`.
**Not read:** a fuzz corpus entry, `client/`, `ship/` and `cmd/` beyond the lines cited, and every `_test.go` file except the helpers and oracles named (`A1d-tests`).

## The documents lens (`a1d-docs`)

**Read.** The release notes (`docs/audits/release-v0.2.0.md`) against the code, the ledger and the generated reference; the hash set the notes cite (**verified** by the lens: 102 distinct hashes, all exist, their subjects support the claims of
sections 2 to 6); `go doc -all` of `client`, `server`, `ship` and `envelope` at `v0.1.0` and at HEAD diffed; the ledger's counts by script (68 entries, no duplicate id; 68 answered, 66 applied of which two in part, 2 answered with no change). The lens did not
re-verify `docs/userguide.md` and `docs/protocol.md` line by line (the notes report a three-skeptic pass; it read only what the notes rely on).

**Candidates** (18, none with a skeptic verdict file; the lens's own classes: 6 wording faults in the notes, 4 completeness gaps, 8 hygiene):

| Id | Class | What |
|---|---|---|
| A1d-D1 | doc | item 1 says an older relay accepted all four refused values; its start already refused a negative `key_grace` and a `listen` with no colon |
| A1d-D2 | doc | section 4 puts "gaps recorded" and "what the last reload did" in `GET .../stat`; they are in the Go `Stat` and the dump only |
| A1d-D3 | doc | "all are under a budget of one line a minute": four of six are not |
| A1d-D4 | gap | route, status and file-format changes since v0.1.0 not mentioned (the read stops before the record that would pass `read_bytes`; a commit naming `next` and `time` with `next` 0 is 400; a bindings file with no `version` is refused) |
| A1d-D5 | gap | operator-read log lines not mentioned |
| A1d-D6 | gap | exported Go API additions and client behaviour changes not listed; "listed in section 4" is false |
| A1d-D7 | gap | command-line changes not in the notes |
| A1d-D8 | gap | the upgrade section omits three consequences the user guide states (going back blocks an older relay that does not know the new fields; the worst-case memory at the default is four times larger; going back can silently lose records) |
| A1d-D9 | doc | `limits.leases` default is the lesser of 1,024 and a quarter of the descriptor limit |
| A1d-D10 | doc | section 1 promises every user-visible change and a mark for those after v0.1.5; 43 of 143 fix, feat and perf commits are not cited |
| A1d-D11 | doc | "each fix commit names a finding and the ledger has its entry": 9 of 129 fix commits name none, and the ledger holds the held items only |
| A1d-D12 | doc | items listed that a user cannot see (`hack/skew.sh`, the build bullet, section 6's last sentences); low confidence it is a fault |
| A1d-D13 | hygiene | stale counts ("237 commits" is 240; "400 commits" is 402) and the tag's position |
| A1d-D14 | doc | section 7 lists the release rehearsal as not run; section 8 reports it run |
| A1d-D15 | hygiene | ledger and record counts: `decisions/README.md` lists 67 of 68 entries; the ledger header says A5-12 is open where its entry says closed; `docs/audits/README.md` says W3 to W7 are to come |
| A1d-D16 | hygiene | the notes name an internal document set and one of its files in a public document (the owner's call; the supply-chain record's A4-4 ruled the same shape refuted as a rule violation) |
| A1d-D17 | doc | the README's status paragraph is stale |
| A1d-D18 | hygiene | the tag message against the notes (the tag is immutable) |

Checks that came out clean (**verified** by the lens): the commit hashes; the defaults, new limits and refusal conditions except D1 and D9; the tag's "129 fixes", "six" perf changes, "29 fuzz targets", Wire 1, envelope 1, checkpoint 2, quill v0.2.1.

**What was done.** The corrections are in `9479394` ("correct the release notes after the W7 documents lens: older-relay behaviour, stat members, log budget, missing changes, upgrade consequences; README status; ledger and overview counts"), with
`bdabade` (the README's archive paragraph and the audits README's harness-inventory sentence) and `4a6cb10` (below). **Verified here** by reading the present text: D1 (item 1 now says which older starts refused what), D3 (section 4's "Log lines" separates the budgeted from the unbudgeted), D13 (240 commits), and the three
items of A1d-C4 and A1d-S5 (item 12). D14 is corrected by this wave's update of sections 7 and 8. The per-hunk mapping of D2, D4 to D12 and D15 to D18 to the commits is **not recorded** (the commit messages name the classes only), and D15's first fault
(`decisions/README.md` not listing L2-93) and D16 were **not re-checked here**. D18 cannot be fixed (an immutable tag); section 9 of the notes says so and says the GitHub release body was corrected (reported, the notes).

**The re-read of the five documentation commits** (`docs/_scratch/docs-skeptic/report.md`, a skeptic that read `9479394`, `bdabade`, `d9f6c78`, `84698a8` and `12ecafc` against the code, branch `w7-audit`): 21 faults (A1 to A21), all in
the fixes and none a verdict on a candidate, among them an operator-harmful sentence in the lost-relay-key procedure (step 3 told the operator to `enrol revoke NAME`, which removes every key bound to the principal), a stale caution (a rotation secret in flight), two false daggers
(`b3e2ab5` and `49e34e1` are in `v0.1.2` and `v0.1.3`), wrong symbol names, a comment made false by `12ecafc` (`main.go:418-420`), and a table that did not add up. **Corrected in `4a6cb10`** ("corrections from the re-read of the documentation commits", reported; the lost-key step was not re-read after
the correction). One item is an owner action and not a commit: the GitHub release body said "237 commits" and "leave no rotation secret in flight" (A8); section 9 of the notes now says the body was corrected (reported). Not checkable by that skeptic: Linux `shasum --ignore-missing`, the published binaries' version strings, `go install ...@v0.2.0`
from a clean environment, a handler panic after records were stored, the 1.07 GiB figure.

## Fixed, with the fix-skeptic's outcome

| Commit | What | For | Outcome |
|---|---|---|---|
| `a8acf15` | `ship`: `takeBack` Warns with `from` and `to` when the edge deleted records the relay lacks; the `Stat.Gaps` comment says the range is not counted; `TestARelayRestoredBelowWhatTheEdgeDeletedGetsWhatRemainsAndRecordsTheGap` asserts the line | A1d-C1 (the two parts the skeptic said are not held) | FIXED-VERIFIED (reported, audit session's note) |
| `0b6bb78` | `build/quill-relay` runs `go mod verify`; `TestReleaseRefusesAModuleCacheThatDoesNotMatchGoSum` | A1d-C3 | FIXED-VERIFIED (reported, audit session's note) |
| `12ecafc` | `Producer.Acked` and `TopicStat.CheckpointAge` doc comments (comments only) | A1d-C2 (the comment), A1d-S1 (the sentence) | not recorded (a comment) |
| `4a6cb10` | the comment of `append`'s refused-for-good count; user guide, protocol and release-notes corrections | the docs skeptic's A1 to A21 | not recorded |
| `9479394`, `bdabade`, `d9f6c78`, `84698a8` | release notes, README, protocol and user guide | A1d-D1 to D18 and the A7 documents candidates (see [a7-gap-audit.md](a7-gap-audit.md)) | re-read by the docs skeptic, see above |

`a8acf15` and `0b6bb78` change shipped code and shipped build tooling; `12ecafc` and `4a6cb10` change comments in shipped files. **None is in `v0.2.0` (the tag is on `501588f`); each would ship in `v0.2.1` or later.** This record does not say that any of it is pushed or released: the checkout
has no remote-tracking ref for `w7-audit` (**verified here**, `git branch -a` lists `origin/main` only), and the remote itself was not queried.

## Held for the owner

Ledger: [decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md), section "Wave 5 (W7: the diff-scoped A1 read and the A7 gap audit), held items, 2026-12-03" (it holds the items of the audit's waves W5, W6 and W7 together; the heading says W7). Every answer there is **open**.

| Ledger id | From | Recommended |
|---|---|---|
| A1d-S2 | A1d-S2 | yes: 503 `busy` with `Retry-After` on enrol and rotate |
| A1d-S3 | A1d-S3 | yes, in two parts: release the slot when the client is gone; bound the wait and answer 503 `busy` |
| A1d-C1 (count) | A1d-C1 | no count; keep decision 93; the Warn is applied (`a8acf15`) |
| A1d-C2 (message) | A1d-C2 | yes: keep the hedge when the producer holds records sent and not acknowledged |
| A7-B2 | A1d-S4 and the A7 sweep | reword four strings in one change with the allow-list, the tests and decision 93 |

**Not in the ledger although open:** A1d-S1's code part (the single checkpointer goroutine and the unbounded `Sync`), which the skeptic called not held; and the documents candidates the lens filed that were not corrected (see the "not recorded" above).

## What was looked at and found clean, what was not covered

- **Clean** (see the sections above): the exported API of `client`, `ship` and `server` (additions only, by a `go doc -all` or go/ast comparison); stored and wire bytes (the checkpoint v2 change only, v1 goldens intact); lock order; the interacting pairs listed; the wire and CLI forms of the client fixes; the build script's archive code.
- **Not covered, in full:** `A1d-tests` (no report among the sources: whether each new or changed test fails without its fix, and the 50-run and `GOMAXPROCS=1` runs, is **not recorded**); the ten-times race runs of the interacting packages (three runs of targeted tests each side); `hack/skew.sh` and `hack/skewprobe`;
  `docs/userguide.md` and `docs/protocol.md` line by line; the refreshed A4 (the supply-chain lens again) and the completeness critic of W7 (no record); `quill` itself.
- **Not run by the lens:** `hack/gate.sh`, whole-package race runs, fuzz, benchmarks, the container runtime.

## Where the sources disagree

- The ledger's heading says "Wave 5 (W7 ...)" and holds the held items of the audit's W5, W6 and W7 together; the ids carry the lens (A1d, A7, W5).
- The skeptic's severity differs from the lens's for A1d-S1, A1d-S2 and A1d-C1 (medium to low) and for A1d-C3 (low to info); this record gives both.
- The brief says the fix-skeptics' outcome for `a8acf15`, `0b6bb78` and `4e7a365` is FIXED-VERIFIED; no verdict file for them is among the scratch sources, so the word is reported and not verified here.

## Lens A1d-tests: do the fix commits' tests fail without their fix?

Written after the wave, from the lens's scratch output (not in the repository; the script is `a1d_tests.py` and its table `a1d-tests.tsv`, in the audit session's scratch directory) and read back by the completeness critic.

**Method (verified from the script).** For each `fix` or `feat` commit in `v0.1.5..HEAD` that changes both a test file and a non-test Go file, check the commit out in a scratch worktree, put the previous version of its non-test Go files back, and run the test functions the commit added. A test that still passes is VACUOUS (passes without its fix); one that stops the build is BUILD (it fails, but only because a symbol is missing: weaker evidence); one that fails is OK.

**Result at 501588f, 91 commits (88 fix and 3 feat):** OK 56, BUILD 20, VACUOUS 0, NOTEST 6 (tests modified, none added), SKIP 9 (no test file or no non-test file in the commit), TIMEOUT 0. 56 + 20 + 6 + 9 = 91. **No vacuous test.** The 20 BUILD rows are the weak ones: the test fails without the fix, but a missing symbol is the reason, not the behaviour; they are not re-run.

**Stress run of the tests those commits added** (`stress.sh`, at `501588f`; `-count=50` under `-race` and under `GOMAXPROCS=1`): the server package (100 tests) and `ship` (17 tests) were clean; the client package (29 tests) failed once in 50 in each mode, in `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease` only (fixed by a margin in `4e7a365`, see [a7-gap-audit.md](a7-gap-audit.md), the flake section); the other packages' results are in the scratch log and were not read back one by one (**not recorded here**).

**Not done:** the 10x race run of the A1d-code lens was not done (three runs of targeted tests); the 19 commits after the tag are covered only by their own skeptics, not by this lens.
