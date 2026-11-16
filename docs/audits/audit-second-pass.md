# quill-relay audit: the second pass (2026-11-15 to 2026-11-16)

*The first pass ([audit-findings.md](audit-findings.md)) listed what its auditors did not read. This pass read it, after `v0.1.1`. Method: three report-only auditors (one agent each, working on copies outside the repo), then one skeptic per substantive or arguable candidate with the default verdict "refuted". Every claim is marked verified (a test or command run this pass, seen in its output), reported (an agent's statement that I did not re-run) or inferred.*

## F25 and F02, the two the first pass deferred

- **F25 (the removal of a checkpoint ahead of the log was never synced): confirmed, fixed.** Verified on the Linux relay host (ext4, a Linode virtual disk) by crashing the kernel (`sysrq b`: no sync, no unmount) about a second after the relay started on a root whose checkpoint was ahead of its log. With the unfixed relay the removed checkpoint was back after the reboot in 3 of 3 trials; with the fix it stayed removed in 3 of 3. A fourth pair was started and **the host did not come back from the fourth crash** (see "Open" below), so it is not counted. Not shown: that the checkpoint's return, once the log has grown past it, drops retries as duplicates; that needs a later `fsync` not to commit the unlink first, which on ext4 I would expect it to (inferred, not tested, and so the severity stays low). The fix syncs the directory after the `Remove` (`syncDir` seam, `TestTheRemovalOfAnAheadCheckpointIsMadeDurable`: red without the call, green with it).
- **F02 (the length-guarded hex decode, copied across packages): done** as `codec.DecodeHex` at six call sites in five packages (keys twice, server twice, ship, the command), with a table test. Behaviour is unchanged; the full gate and the live tier passed.

## What the second pass found

Auditors' candidates and what became of each. "Skeptic" means an independent agent tried to refute it and could not (or could, where marked).

| Id | Area | Claim | Verdict | Status |
|---|---|---|---|---|
| R1 | keys | Revoking a retired middle key leaves the key it was rotated to bound | CONFIRMED by the skeptic and by me | **Fixed** (decision 91) |
| R2 | server | A panic recovered under the topic lock wedges the topic | **Refuted as a live defect** (skeptic): the mechanism is real with an injected panic, no input or state reaches a panic there (code read, about 1.9 million fuzz executions) | Not changed. A hardening change was sketched (unlock on panic and take the log out of service, so the table is rebuilt from the log); a plain `defer Unlock` alone is not enough, since a panic between the append and the table update would then store a retry twice |
| R3 | streams | A forward step of the wall clock past `StreamTTL` makes the relay forget live streams; a retry is stored twice | CONFIRMED by the skeptic | **Fixed** (decision 89) |
| R4 | streams | A backward step, or a future mark in a checkpoint, blocks a principal at its limit from opening streams | CONFIRMED by the skeptic, with a worse variant: the future mark survives a restart | **Fixed** (decision 89) |
| R5 | server | A data race on a listener's auth timeout between `Accept` and `Reload` | CONFIRMED (race detector) | **Fixed** |
| R6 | daemon | `quill-relayd -check` accepts a negative `key_grace` that the daemon refuses | reproduced by the fixer (the `-check` and start-up table test) | **Fixed**: one `KeysConfig.Check` that `OpenKeys` and `-check` both call |
| R7 | lease | A lease past its time with its timer pending is treated as free by register and delete (409 `lease_held`) | reproduced by the fixer with the fake clock (lease 1 h, clock +1 h); the straddle of two `limits()` loads was not forced | **Fixed**: `unleased` ends an expired lease; `handleLease` reads the limits once |
| R8 | keys | A token's lifetime is floored to whole seconds, so a 1 s token can be dead on arrival | CONFIRMED (two agents, and me) | **Fixed** (rounds up) |
| R9 | server | `Serve` after `Close` returns without closing the listener it was given | reproduced by the fixer, and the daemon's effect too: a stop requested before `Serve` registered gave exit 1 in 200 of 200 runs | **Fixed**: `Serve` closes the listener and returns nil after `Close`, as its doc says. This changes what a caller that serves after closing gets (nil, not an error); all callers are in this repository |
| S1 | ship | After a relay is restored from an older backup, records the edge still holds are not resent | **Refuted as a defect** (skeptic): the code comment says "Nothing is resent" and the user guide says "Records acknowledged after the backup are gone". A missing recovery, not a broken guarantee. A fix of about twelve lines exists in a scratch copy | **Owner decision**: whether a restored relay is repaired from the edge (it would reverse the comment; `scope.md` G5 can be read either way). A stream the relay forgot (`Known` false) is a separate case that needs its own decision |
| S2 | ship | One edge record over the relay's `body_bytes` (4 MiB; the edge writer's default `MaxPayloadBytes` is 64 MiB) stops the shipper for good | Reproduced by the skeptic. A permanent stop is documented and loud (exit 1); skipping the record would be silent loss | **Improved, not changed in behaviour**: the error names the record and its size and what to change (the relay's `limits.body_bytes`, or the edge writer's `MaxPayloadBytes`); the user guide's shipping section says how to recover |
| S3 | client | A link too slow to carry a full batch inside the request timeout makes no progress, because only a 413 halves the batch | CONFIRMED by the skeptic, and reproduced again for `Producer` by the fixer | **Fixed** (decision 92): a soft limit, separate from the sticky 413 limit, halves on a per-request timeout and doubles after eight acknowledged batches at it |
| S4 | ship | An edge-log error in the start-up check is retried as if the relay were down | reproduced by the fixer | **Fixed**: the edge error ends `Run` at once; a transient relay error is still retried |
| S5 | ship | An idle shipper writes no progress line (decision 60 says hourly) | reproduced by the fixer | **Fixed**: the idle wait wakes on the interval |
| S6 | ship | A consumer offset ahead of the edge log cannot be reset through `quill-ship` | reproduced by the fixer | **Fixed**: `reset` opens the consumer with quill's rewind and clamps the target to the head, so the relay's mark is never above it; `Run` refuses a consumer still ahead |
| S7 | client | The key file's lock is waited on without a bound inside a request | reproduced by the fixer (a held lock blocked `learn` for over 3 s) | **Fixed**: the save waits at most 200 ms, keeps the pins in memory and a later answer saves them |
| S8 | client | A late answer on an old connection pins a retired key again | reproduced, **by design**: decision 69 and `protocol.md` say a client's pins after a 200 are exactly the key proven on that connection and the one announced, and the revision exists because dropping the new pin locked a client out | Not changed; a protocol decision for the owner if it is wanted |
| M1 | server | A read answer can reach twice `read_bytes`; the memory figure in the user guide is wrong for reads | CONFIRMED by the skeptic and the auditor (two 4 MiB records: 8,388,480 bytes; 256 held at once: 2.5 to 2.9 GiB live) | **Fixed** (decision 90) |
| M2 | streams | `Snapshot` sorts every stream under the topic lock: 28 ms at 100,000 streams, 1.57 s at the 4,194,304 bound (4,096 principals times 1,024) | measured by one auditor; not a defect at a fleet of about 100 principals (at most 102,400 streams) | **Done** as a performance change: presized, sorted per principal, identical order (tested against the old algorithm on random tables, and by the checkpoint golden tests): 4.0 to 6.1 times faster on the fixer's benchmark (100,000 streams 47 ms to 8.7 ms; 1,000,000 streams 348 ms to 87 ms, medians of ten). An empty table now snapshots to an empty slice, not nil, with the same encoding |
| | enrolment | Is the number of principals bounded? | Yes, 4,096 (`MaxEntries`), by the auditor's test | Nothing to fix |
| | docs | Coverage of `server` is 94.1% (not 92% or 90.7%); the 64 x 4 MiB figure in `untestable-without-x.md` was stale since decision 86 | measured | Both corrected |
| | portability | The four release platforms (linux and darwin, amd64 and arm64) build and vet clean; windows and freebsd do not, because of quill's own build constraints, and the relay uses `Flock`, `Stat_t`, `Getrlimit` and `SIGUSR1` as well | measured (cross-compile) | Not claimed by the release; nothing to fix here |

Not read by anyone in either pass, as far as the reports say: `client/producer.go` beyond the batch and backoff, the `cmd/quill-relay` enrolment commands, `live/`, quill's own internals, and fuzzing beyond a minute or two per target.

## The live tier's flakes

- **Diagnostics added and merged** (`live/live_test.go` only): a probe that fails to look (the container CLI or the exec) is now an error and not "the program is not running"; `down` looks for five seconds before calling a supervised program down; a failure prints the container's processes, the supervisors' exit log and the last dial.
- **A ten-run loop with those diagnostics: nine passed, one failed**, in "an edge restored from a copy", with a message the first pass had not recorded: `quill-ship reset … quill: not a log: /qr/data/log has no quill.tail`. In that run `quill.tail` is present afterwards, so it was absent at the moment of the read. A cause that fits (inferred, **not** tested): quill replaces `quill.tail` by renaming over it, which a bind mount from the host may not make atomic, and the harness runs `reset` while the edge writer is running. The other two messages did not recur in the ten runs, so nothing new is known about them.
- **One unexplained gate failure**: the first gate run on the bounded-wait branch ended `FAIL` after the `ship` package passed; its output was not kept, and two further gate runs and eight `-race` runs of the `server` package on the same tree passed.

## What the owner decided (2026-11-16)

- **Accepted** decisions 83, 85 (measurement rules), 88, 89, 90, 91, 92 and the change of `Serve` to return nil after `Close`; decision 93 is new.
- **S1: yes**, for a stream the relay still knows (decision 93, done).
- **S8: leave** (decision 69 is the rule). **F48: leave and document** (a woken read can be refused as principal-busy; the client retries). **R2: no change.**
- **E1** done (`State` refuses an answer for another stream). **E2, E3, E5, E6: leave.** **E4** done (`GOMEMLIMIT` in the user guide). **C5** done (a reload names every setting that changes only at a restart). **C4** done.

## Evidence for the tree that was tagged

- Full gate (`FUZZTIME=20s hack/gate.sh`): green on the final commit, and on each batch before it was merged. It failed once on the last batch (the client test noted under Open) and passed twice on the same tree afterwards.
- Live tier (`QUILL_RELAY_LIVE_NODES=3`): passed on the first run after each merge (the bounded wait, the pins change, the server batch, the ship and client batch).
- `go test -race -count=1 ./...` on the Linux relay host (go1.27.4, 2 vCPU), on the same tree as the tag: every package `ok`.
- Not rerun on Linux for this tag: the network scenarios (S1 to S11) and the benchmarks. Their last Linux figures are in [benchmark-baselines.md](benchmark-baselines.md), from `v0.1.0` and the same-day comparison that led to decision 88.

## Open

- **The Linux relay host did not come back** from the fourth `sysrq b` crash trial (about 2026-11-16 04:35 UTC): no ping and no ssh (port 22) for over forty minutes afterwards. The three earlier crashes returned in about 100 s. This is a result of the test I ran, not of anything in the relay. It needs a power cycle from the provider's console, which I cannot do. Until then the leftovers on it (`~/qr-run`, `~/qr-final`, `~/qr-results*`) cannot be removed.
- The bounded wait for a slot (decision 88) was merged afterwards on the owner's word; see there.
- S1 (resend after a relay restore) and S8 (pins) are owner decisions. R2's hardening is not applied.
- **A client test failed once under load in a gate run**: `TestGapsOverTheWire` (`client/reader_test.go`), `quill: corrupt log: the last valid sequence is 1900 but quill.tail says 2000 is durable`, while other agents' compiles and benchmarks loaded the machine (load average 20 to 30). It passed 30 of 30 runs in isolation on both the tree and `main`, and in two further full gate runs. Cause not found.
