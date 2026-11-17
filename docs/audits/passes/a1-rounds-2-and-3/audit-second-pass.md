# quill-relay audit: the second pass (2026-11-15 to 2026-11-16)

*The first pass ([audit-findings.md](../a1-round1/audit-findings.md)) listed what its auditors did not read. This pass read it, after `v0.1.1`. Method: three report-only auditors (one agent each, working on copies outside the repo), then one skeptic per substantive or arguable candidate with the default verdict "refuted". Every claim is marked verified (a test or command run this pass, seen in its output), reported (an agent's statement that I did not re-run) or inferred.*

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

## The third pass (2026-11-16): the enrolment command and the producer

Two more report-only auditors, on what neither earlier pass read: `cmd/quill-relay` with the enrolment and rotation client functions and the key-file handling; `client/producer.go`, `client.go`, `reader.go`, `consumer.go` and `envelope/`. Each candidate was reproduced by its auditor with a failing test, and again by the fixer before anything changed (no skeptic pass this time: a fixer that cannot reproduce a candidate changes nothing). Both reports found no key material in an output, no way for a missing or wrongly-moded key to become a new identity, and, for the producer, exactly-once and in-order delivery, the `Close` count and goroutine lifetime sound under late answers, stored-but-unanswered requests and `-race`.

| Id | Area | Claim | Status |
|---|---|---|---|
| CLI-F1 | `enrol` | A `-root` that exists but is not a relay's root gets a phantom bindings store; `bind` and `issue` report success | **Fixed**: all four verbs refuse a root with no `.relay` (the quickstart now waits for it) |
| CLI-F2 | `append` | A failed `append` stores the records before the failure and does not say how many | **Fixed**: it syncs what it buffered and names the count and the stream |
| CLI-F3 | `append` | A trailing CR is stripped from each line; blank lines are stored as empty records | Documented, not changed |
| CLI-F4 | keys | A principal named by 64 hex digits can be issued tokens but not revoked by name | **Fixed**: issue and bind refuse such a name |
| CLI-F5 | `rotate` | On a symlinked key file the link is replaced and the target keeps the old key | **Fixed**: the target is changed and the link survives |
| CLI-F8 | `enrol` | A failure inside the TLS handshake keeps the key file and says the relay may hold the key | **Fixed** conservatively (only when the handshake failed and nothing of the request was written) |
| CLI-F9 | `enrol issue` | `-key` accepts a client's key file | **Fixed** |
| CLI-F10 | the command | A key file that cannot be saved when the relay announces its next key is reported nowhere, and the client is locked out later | **Fixed**: client warnings go to stderr (`verb.run` gained a stderr parameter) |
| | docs | The one-time token is shown in argv; `append` is one stream per invocation | **Fixed** in the docs |
| | | `-by` defaults to `$USER`; some verbs are not interruptible for 30 s; `read` and `tail` differ on Ctrl-C | Not changed |
| P-F1 | producer | `Close` does not wake a sleeping backoff, so a relay that came back is not tried before `CloseTimeout` and the buffered records are lost | **Fixed** (the data-loss one of the pass) |
| P-F2 | server and client | A slow upload cut by the relay's `ReadTimeout` is answered 400, which the client treats as permanent and the Producer stops for good | **Fixed** (decision 94): 408 `request_timeout`, retried by the client |
| P-F3 | producer | One record over the relay's body limit stops the Producer for good and `Topic` keeps returning it | **Fixed in part**: `Topic` replaces a stopped Producer by a new one on a new stream. A refusal of any record over `MaxBatchBytes` at `Append` was also made and **taken back**: the default batch is 1 MiB and the relay takes 4 MiB, so it would have refused records the relay accepts |
| P-F4 | producer | An ack's `Gap` is discarded | **Fixed**: logged at Error, counted in `Producer.Gaps()` |
| P-F5 | client | `Client.Close` closes producers one after another | **Fixed**: together |
| P-F6, P-F7 | producer, stream | After a timeout the halved batch waited out the backoff; a dial timeout counted as a slow link | **Fixed** (decision 92 as written) |
| P-F8 | producer | `Append` can block up to `RequestTimeout` against a relay that never answers | Documented |
| P-F9, P-F10, P-F11 | consumer, client | `Consumer.Close` waits for a renewal; a huge `Retry-After` is taken as none; `Close` after a permanent error omits the undelivered count | **Fixed** |
| P-H1 to H4 | client | An ack whose counts wrap; a lease TTL of 0 or overflow makes a 1 ms renew loop; a relay answering a sequence below the cursor loops `Records`; an empty answer to a long poll is polled again at once | **Fixed** (the TTL is bounded by a default and a cap, not the 1 s floor first asked for: the existing lease tests use 300 ms) |

**P-F2** was a change to the status table, so it waited for the owner, who took the recommendation: a 408 `request_timeout` that the client retries (decision 94). At the defaults it did not occur (the client gives up at 30 s, the relay at 2 minutes); it needed a raised client timeout, which decision 92's slow-link support makes likely.

## The ten-minute fuzz run

`hack/fuzz.sh` with `FUZZTIME=10m` over the eight targets (the gate runs 20 s each): seven ran their ten minutes clean (`envelope` `FuzzDecode`, `keys` `FuzzParseToken`, and the wire `FuzzDecodeControl`, `FuzzDecodeAppendRequest`, `FuzzDecodeAck`, `FuzzDecodeFrames`, `FuzzDecodeCheckpoint`; the script keeps a passing target's output only when it fails, so their execution counts were not kept). **`FuzzDecodeError` failed after 241 s**: a body whose `code` was 650 bytes of `&` decoded, but its re-encoding (every `&` is escaped to six bytes) was over `MaxErrorBody`, so what `DecodeError` accepted did not re-encode to something that decodes, against the rule at the top of `protocol.md`. It is not reachable from the relay (its codes are fixed short tokens) but it is the decoder accepting what it should refuse. Fixed: a code is at most 64 bytes (decoder refuses more, encoder cuts, `protocol.md` says so); the failing input is kept as a regression file and a unit test. The target was then fuzzed again for ten minutes: it passed, 154,100,550 executions in 10 minutes.

## What is open on purpose (the owner accepted these, 2026-11-16)

| Item | Why it is left |
|---|---|
| ~~`TestGapsOverTheWire`, `quill: corrupt log` under load~~ | **Resolved** (it recurred, with the instrumentation): see below. |
| The live tier's probe-blind and dial-not-refused messages | Decision 84's rule (green if one of up to three runs passes) stays. Twenty clean runs in a row is encouraging but weak evidence: at the earlier rate of one in ten, twenty clean runs happen about 12% of the time. |
| Each fault scenario ran once | Every run checks every acknowledged record exactly, so a repeat adds spread, not a new guarantee. Repeat them three times if a figure is to be given to someone outside. |
| The CLI's minor items: `-by` defaults to `$USER`; some verbs cannot be interrupted for 30 s; `read` and `tail` exit differently on Ctrl-C | Cosmetic; nothing in them loses or mislabels a record. |
| S8 (pins), R2 (a panic under the topic lock), the bounded wait's lack of order and of an off switch, Windows and FreeBSD | Decided earlier: decision 69 is the pin rule; no panic is reachable in the locked region; starvation under the wait is bounded by 250 ms; the build break is in quill's own constraints. |

A correction to what I told the owner: I said F48's woken-read refusal had never been documented. It had: `protocol.md` already said that a woken read takes a slot again and is refused as 429 or 503 if none is free (my search missed it by its wording). What was missing was the user guide, and the reason for the 429 (the same principal's own append may still hold the slot); both are now written.

## Ten more fuzz targets, and what they found

The ten-minute run found a bug in a target that already existed, so the parsers that had no target were given one: the bindings file (through `OpenStore`), the key file (`Load`), `ParseID` and `ParseSecret` (which is also the client's parse of `Relay-Next-Pin`), the access file, the daemon's configuration file, `ParseSum`, the client's `Retry-After` parser, `enrol`'s token from argv and stdin up to the network, and the printing of a record. All 18 targets run in the gate for 20 s each. Each new target checks an invariant, not only that nothing panics: for example, an accepted bindings file survives the store's own writer byte for byte; an accepted access file authorises exactly what an oracle written from the file's JSON says (mutation-checked: disabling the protect check made a seed fail); an accepted configuration equals the same bytes decoded by `encoding/json`. Four things came out of them, each with a regression input kept under `testdata/fuzz/` and a test that fails without its fix:

1. **A binding with no `"key"` was accepted as the all-zero key** (a hand-edited bindings file loaded a junk binding; `ID.UnmarshalText`, which refuses small-order keys, is not called for an absent field). The zero key cannot authenticate (the TLS layer refuses it), so this is a file that silently loaded something wrong, not a bypass (inferred). `check()` now refuses it.
2. **`"pins":[null]` in a key file loaded as a zero pin**, which can never be the relay's key and takes one of the two pin places. `Load` now refuses a small-order pin.
3. **A negative `Retry-After` of more than about 9.2 billion seconds wrapped to a positive delay** (`-10000000000` gave the 5-minute cap). It is now no delay.
4. **`OpenStore` left the bindings file open when it refused it.** Found because the bindings target, running at tens of thousands of refusals a second, filled the whole system's table of open files (`too many open files in system`) in the gate. A long-lived relay is not affected (a reload closes the file it replaces), but the leak was real: 300 refusals left 300 descriptors open until the collector ran. It closes the file now, and the test counts descriptors with the collector off.

Not made fuzzable, because there is no function boundary and adding one is a production change outside a defect fix: the stdin read of `enrol`'s token (covered from `run` with a cancelled context instead) and `append`'s line splitter. One observation, not changed: the bindings file check requires a token hash to be 64 bytes, not 64 lowercase hex digits as `protocol.md` says; an uppercase or non-hex hash loads and can never be redeemed. Ten-minute runs of the ten new targets: all ten passed (258,241,288 executions in all, two targets running at a time on the owner's Mac), after the four fixes above.

## The live tier's flakes, resolved as far as they can be

- **The restore scenario (`quill-ship reset … has no quill.tail`).** My first explanation, a rename over `quill.tail` that the bind mount does not make atomic, is **wrong**: a writer renaming over a file in a loop in a container, with one reader inside it and one on the host, saw it missing 0 times in 20,000 and in 2.7 million checks. What the failed run's own logs did show is a real harness race: the edge writer, held down for the restore, had been started during it (`open …/quill.lock: no such file`), because a supervisor that has just looked at its hold flag can start the program after the kill found nothing. `down` now looks again and kills what was started, and a failed reset prints the directory. After that, **20 consecutive full live-tier runs passed.** That is evidence, not proof: at the earlier rate (one in ten) the chance of 20 clean runs is about 12%.
- **The other two messages** (the probe that could not see a running program, and the dial that was not refused in 20 s) did not recur in those 20 runs or in the 10 before them; the probe now fails loudly on a probe error and looks for five seconds, so a recurrence will say what it was. Decision 84 stays as it is.
- **`TestGapsOverTheWire`** (`quill: corrupt log: the last valid sequence is 1900 but quill.tail says 2000 is durable`, twice in gate runs) was a **flaw in the test**, found when it recurred with the disk logged: at the moment of removal there were four segment files, three with 100 records and an empty one that had just rolled, and the test removed `segments[len/2]`, which was then the last segment with records. Losing the tail is a corrupt log to quill, not a hole. How many segments remain depends on when the size cap's retention ran, which is why it was rare. The test now removes a segment that has records on both sides of it (at least three must exist). Removing the last one on purpose reproduces the exact message with the same numbers, every time, so the diagnosis is verified, and 60 runs of the corrected test passed.

## Evidence for the tree that was tagged

- Full gate (`FUZZTIME=20s hack/gate.sh`): green on the final commit, and on each batch before it was merged. It failed once on the last batch (the client test noted under Open) and passed twice on the same tree afterwards.
- Live tier (`QUILL_RELAY_LIVE_NODES=3`): passed on the first run after each merge (the bounded wait, the pins change, the server batch, the ship and client batch).
- `go test -race -count=1 ./...` on the Linux relay host (go1.27.4, 2 vCPU), on the same tree as the tag: every package `ok`.
- Not rerun on Linux for this tag: the network scenarios (S1 to S11) and the benchmarks. Their last Linux figures are in [benchmark-baselines.md](../../reference/benchmark-baselines.md), from `v0.1.0` and the same-day comparison that led to decision 88.

## Open

- **The Linux relay host did not come back** from the fourth `sysrq b` crash trial (about 2026-11-16 04:35 UTC): no ping and no ssh (port 22) for over forty minutes afterwards. The three earlier crashes returned in about 100 s. This is a result of the test I ran, not of anything in the relay. It needs a power cycle from the provider's console, which I cannot do. Until then the leftovers on it (`~/qr-run`, `~/qr-final`, `~/qr-results*`) cannot be removed.
- The bounded wait for a slot (decision 88) was merged afterwards on the owner's word; see there.
- S1 (resend after a relay restore) and S8 (pins) are owner decisions. R2's hardening is not applied.
- **A client test failed once under load in a gate run**: `TestGapsOverTheWire` (`client/reader_test.go`), `quill: corrupt log: the last valid sequence is 1900 but quill.tail says 2000 is durable`, while other agents' compiles and benchmarks loaded the machine (load average 20 to 30). It passed 30 of 30 runs in isolation on both the tree and `main`, and in two further full gate runs. Cause not found.
