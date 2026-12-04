# quill-relay audit: the live tier, its topology and network runs, and the real hosts (stage 2, wave W5: L3 and L3b)

*A point-in-time record of wave W5 of [docs/design/audit-prompt.md](../../design/audit-prompt.md): the review of `live/` itself (`L3b-harness-review`), the tier raised above its minimum topology with
faults (`L3b-topology`), faults between hosts (`L3b-network`), and the built release binaries on real hosts (`L3-real-hosts`), with the clean-room check of the published `v0.2.0`. **Date: 2026-12-03.
Trees, by part:** the harness review and the real-hosts run examined `w7-audit` at `0b6bb78`; the topology run a detached worktree at `d860934`; the network run and the clean room a detached worktree at `5f9a192`
(the clean room examined the published release assets of `v0.2.0`, commit `501588f`, not a tree). `live/` was unchanged since the tag when the harness was reviewed (**verified**: `git diff --stat 501588f 0b6bb78 -- live` prints nothing); the harness fixes of the last section change it afterwards (`034ef02`, `2e44ec0`). The earlier record of
the tier is [live-integration.md](live-integration.md) (the runs of 2026-11-13 and 2026-11-17); it is not rewritten, and its "what this tier does not reach" list (slow links, a real disk, clock steps, full disks) is **partly out of date**: this record
exercised full disks, clock steps and a slow link, and a real disk on host A.*

*Labels. **Verified** = run, or the exact lines read, by the agent the line names, who saw the output (its logs and code are in `docs/_scratch/w5-*/`, which is gitignored and **not in the repository**: nothing in this record can be re-read from a clone, only
re-run from the commands given). **Verified here** = checked by the writer of this record with git or grep, command named. **Reported** = a scratch report, the ledger or the audit session's note says it, and the writer did not check it. **Inferred** = constructed;
the basis is given. The topology, network and real-hosts reports were **transcribed by the audit session from the agents' hand-backs** (their writes were refused; the network record is condensed with its counts kept), so each is one step from the run. The
finding form is the prompt's: claim, grounds, warrant, backing, rebuttal. Hosts, addresses and users never enter the repository (the prompt, section 0a); the two Linux hosts are "host A" and "host B" here.*

**Decision 19's hundred principals and 30,000 records a second were not reached.** The most principals that ran with traffic were 58; the runtime stopped accepting containers at the 92nd (91 started); the best central rate was about 2,100 records a second
(2,114 at 24 edges with the relay on 4 vCPUs). Anything this record says about scale is about 4 to 58 principals and about 1,000 to 2,100 records a second, on one 16 GiB Mac shared with other jobs.

## Outcome

| Part | What ran | Result |
|---|---|---|
| Harness review | `TestLive`: 1 top-level test, 11 subtests (`step("`, **verified**, 11); 21 (scenario, fault) pairs run | 16 killed, 4 survived, 1 not attributable; 1 more mutant could not run and was rewritten; 8 findings, L3b-1 to L3b-8 |
| Topology | the tier at 3 and 8 edges, then raised to 90 edges (58 principals with traffic at most); 11 fault families; 200 relay kills, 275 shipper kills | no duplicate, gap or loss in any run; 5 findings, T1 to T5 |
| Network | reachability faults, cuts mid-request and mid-answer, restart storms of 56 edges, a slow link; the published `v0.2.0` in a clean room | no loss, duplicate or reordering that could be produced; 7 findings, F1 to F7 of the record (3 product findings, 1 unproven, 3 release and documents items) |
| Real hosts | `quill-relayd` on host A under systemd, a shipper on host B, the CLI from the Mac, restarts under traffic | no defect in the guarantees; 4 findings, F1 to F4 |

Held for the owner: W5-S1, W5-F1, W5-T1 to W5-T4 and W5-N1 to W5-N5, in the ledger section "Wave 5 (W7: the diff-scoped A1 read and the A7 gap audit), held items, 2026-12-03" (the heading says W7; the section holds the held items of W5, W6 and W7 together). **None is applied as code.** Four findings were applied as
documents only: T2 (`74b699d`, `docs/protocol.md` and the user guide), F6 (`5bae70c`, the user guide), and the document sentences of W5-S1 and W5-F1 (`5f9a192`, the user guide); `5bae70c` also added four rows to `untestable-without-x.md`. Three product findings (W5-N1, W5-N2, W5-N3) are code that would ship in `v0.2.1` or later; `v0.2.0` is unchanged.

The prompt's rule for this wave is "every defect a live run finds is distilled into a hermetic regression test by the fix that closes it". **No fix of a product finding has landed, so no hermetic test was written for any of them.** The harness fixes are being applied separately (last section).

**Containers.** Each part that used the runtime reports `container ls -a` empty before and after; none of the parts' own containers, volumes, networks or images remain (the harness review: `qrw5h-`; the network run: `qrw5n-`; images `alpine:3.20` and `debian:bookworm-slim` were present before; `debian:stable-slim`, pulled by the clean room, was removed) (**reported**, each part's
clean-up section). The harness review changed the tier's prefix `qrlive-` to its own in its scratch copy because `removeAll(prefix)` at bring-up removes every container with that prefix, a concurrent run's included.

## What the tier is

`live/live_test.go`: one top-level test, `TestLive` (line 533), and 11 subtests made by the `step` helper (the only `t.Run`, line 544); they share one topology and stop at the first failure (`t.FailNow`, line 548). The count agrees with [live-integration.md](live-integration.md) (**verified** by the harness review, by reading).
The 11: baseline and token enrolment; relay killed and held down; relay killed mid-flight; shipper killed and held down; shipper and writer killed mid-flight; partition; an unenrolled key and a forbidden topic; connection flood; a remote consumer follows through relay restarts; an edge restored from a copy; the relay's key rotates with two pins.
Apple `container` 1.7.1 (build: release, commit `a15b460`), `alpine:3.20`, guest kernel 6.18.15 aarch64.

## L3b-harness-review

**What it asserted.** The prompt's rule: for each scenario, inject the fault it is meant to catch into a scratch copy of the product and confirm the scenario FAILS; a scenario that cannot fail is a finding. **What it observed.** Each scenario was run alone (`-run '^TestLive$/^<name>$'`; bring-up runs, steps not named are skipped) with each fault, and again with the baseline scenario ahead of it
("+B", as the suite runs). Unmutated: each solo, 10 of 11 pass (**scenario 7 fails solo**, L3b-6); the whole suite in order, all 11 pass, 133 s. Tree `0b6bb78`, 3 edges, the machine shared. The tier was not run at 8 edges by this part.

Faults (18 patches): M01a principal rewritten at store; M01b payload last byte flipped at store; M01c one-time token not spent; M02a acknowledge before Sync (`timedSync` removed from `topic.append`); M02b client drops an unreached batch instead of retrying; M03b duplicate check skipped (`hwm = 0`); M04 shipper starts at the head, skipping its backlog; M05a shipper commits before it sends;
M07a unknown key accepted (first form, any path); M07a2 an unenrolled key authenticated as `edge-0` off `/v1/enrol`; M07b authorisation skipped; M08 per-address connection bound removed; M08b per-address bound 8 instead of 128; M09 consumer commit acknowledged, not stored; M10a rewind never detected; M10b reset reason left out of the relay's log line; M11a `Relay-Next-Pin` not sent; M11b an old connection not told the present key.
The 18 mutant patches (17 ran; M07a did not) are in `docs/_scratch/w5-harness/patches/` (not in the repository).

| Scenario | Fault | Mutated result | Verdict |
|---|---|---|---|
| 1 baseline and token enrolment | M01a | FAIL line 499 "record 1 is stored as edge-0x's" | killed |
| 1 | M01b | FAIL line 502 | killed |
| 1 | M01c | PASS | **survived** (L3b-1) |
| 2 relay killed, held down | M02a | solo PASS (1 run); +B FAIL line 589 "stream holds sequence 346 at position 337" (4 of 4) | killed when the shippers are warm; survives solo (L3b-3) |
| 2 | M02b | PASS in 4 of 4 runs (1 solo, 3 +B) | **survived** (L3b-2) |
| 3 relay killed mid-flight | M02a | FAIL line 602 (solo; two more +B, both FAIL) | killed |
| 3 | M03b | FAIL line 602 | killed |
| 4 shipper killed, held down | M04 | FAIL line 623 | killed |
| 5 shipper and writer killed | M05a | FAIL line 640 | killed |
| 5 | M03b | FAIL line 640 | killed |
| 6 partition | M02b | PASS (solo 1, +B 1) | **survived**: the fault never fired (L3b-2) |
| 6 | M03b | FAIL at line 561 in the baseline step ahead of it; the partition was never reached | **not attributable** to scenario 6 |
| 7 unenrolled key, forbidden topic | M07a | bring-up fails at line 344: the mutant also broke enrolment | **unrunnable**; rewritten as M07a2 |
| 7 | M07a2 | +B FAIL line 698 "an append with a key that is not enrolled: <nil>" | killed |
| 7 | M07b | +B FAIL line 703 "an append to a forbidden topic: <nil> 1 records appended" (solo FAIL at 703 too) | killed |
| 8 connection flood | M08 | FAIL line 751 "367 idle connections ... still open" | killed |
| 8 | M08b | PASS ("1100 connections opened ..., 8 still open") | **survived** (L3b-4) |
| 9 remote consumer follows | M09 | FAIL line 847 "718 records were seen twice" | killed |
| 10 edge restored from a copy | M10a | FAIL line 889: timed out waiting for "shipper stops three times, status for a rewound log" (the shipper exits status 1, `ErrAhead`, not 3) | killed, on the in-effect wait, before the assertion that nothing of the restored log arrives |
| 10 | M10b | FAIL line 934 "relay's log does not record the reset and its reason" | killed |
| 11 relay's key rotates | M11a | FAIL line 970: timed out waiting for "every client to hold both pins" | killed |
| 11 | M11b | FAIL line 980: timed out waiting for "edge-2 to ship to the relay under its new key" | killed |

**Fault counts (the record's own count, **verified here** by counting the table above):** 22 rows; **21 pairs ran**: 16 killed, 4 survived (M01c, S2-M02b, S6-M02b, S8-M08b), 1 not attributable (S6-M03b); the 22nd, M07a, did not run and was replaced by M07a2, which is among the 16. Every injected fault was killed in 7 scenarios (3, 4, 5, 7, 9, 10, 11); a survivor in 4 (1, 2, 6, 8).
The audit session's note describes the 21 as "16 killed, 4 survived, 1 unrunnable and rewritten"; the report counts the unrunnable one separately from the 21 and counts the one that failed in the wrong step as the fifth. This record follows the report. Not run at all: a revocation fault (there is no revocation scenario, L3b-7).

**Repeat one mutant** (the report's recipe, with relative paths; the prefix patch keeps a run off other runs' containers):

```sh
git worktree add --detach $SCRATCH/w5 w7-audit            # at 0b6bb78 for this record's runs
git -C $SCRATCH/w5 apply docs/_scratch/w5-harness/patches/prefix.patch       # or sed the prefix "qrlive-" to a private one
git -C $SCRATCH/w5 apply docs/_scratch/w5-harness/patches/M03b-skip-dedupe.patch
QUILL_RELAY_LIVE_NODES=3 GOWORK=off go -C $SCRATCH/w5 test -count=1 -timeout 15m -v \
  -run '^TestLive$/^(baseline_and_token_enrolment|relay_killed_mid-flight)$' ./live/
git worktree remove -f $SCRATCH/w5
```

(Run from the repository root; the patch paths are those of the scratch tree, which a clone does not have. The scratch tests kept the run directory on success in two batches by a one-line edit to `live_test.go` that changes nothing else.)

### Findings

**L3b-1 (scenario 1; mutant M01c). The one-time guarantee of the enrolment token is not asserted.**
- *Claim.* The baseline scenario cannot fail if a redeemed token stays redeemable.
- *Grounds.* M01c (`internal/keys/store.go`, `Redeem`: `d.Tokens = slices.Delete(...)` replaced by `_ = at`); the baseline alone passes (`results.tsv`, S1-M01c). `bringUp` redeems every token exactly once and nothing tries a second redemption (`live_test.go` 336-343, 364-368).
- *Warrant.* The scenario is named "token enrolment across hosts"; a token's guarantee is that it is spent once.
- *Backing.* The test reads no refusal from `/v1/enrol`.
- *Rebuttal.* The hermetic suite probably has a token-reuse test (inferred, not checked by the lens); this is about the live tier only.
- *Smallest change.* After the observer enrols, enrol again with the same token and require an error, and require the key file not to load or the bound-key count not to rise.

**L3b-2 (scenarios 2 and 6; mutant M02b). A shipper that loses an unreached batch is healed before anything is looked at.**
- *Claim.* Scenarios 2 and 6 survive M02b: in 2 the loss happens and is repaired by decision 93; in 6 the fault never fires.
- *Grounds.* Four PASS runs of scenario 2. The shippers' logs of the mutated runs hold `the relay's mark is below this shipper's offset: the relay lost records it had acknowledged ... shipping again from the relay's mark from=346 was=1398 records=1052`, none in the unmutated runs; in scenario 6 no such line, the one retry in the log is a state request at start that ran into the 30 s `RequestTimeout`, so the shipper was in its start-up check, not in `Append`, when the cut came. In the unmutated partition run `edge-1` has 41 `ship 1` exits and `edge-2` 33 in 45 s; the cause in `ship.log` is `quill: not a log: /qr/data/log has no quill.tail` (378 of 382 `run failed` lines in the 19 kept run directories): this is T1 below.
- *Warrant.* The harness asserts only the end state (once, in order, all there), and the shippers restart so often that decision 93's start-up mark check repairs it; the shipper's own log line is a sharper detector than the end state.
- *Backing.* `ship/ship.go` 244-292 (`rewound`), 330-364 (`takeBack`); `client/stream.go` 79-150.
- *Rebuttal.* The fault is masked by a deliberate defence, so the guarantee holds; but a lost-and-healed batch is then invisible to the tier, and the restart storm means shipper-side faults are rarely observed in the send loop. How long the cut lasts in scenario 6 was not measured.
- *Smallest change.* In `converge`, read each edge's `ship.log` and `exits` and fail on `shipping again from the relay's mark` and on any `ship 1` exit; for scenario 6, make the shipper be in its send loop at the cut (wait for an ack since its last start), hold the cut past 30 s, and assert the shipper's `retrying` line.

**L3b-3 (scenario 2; mutant M02a). The kill is effective only once the shippers are steady.**
- *Claim.* Scenario 2 kills "acknowledge before Sync" when it follows the baseline, and does not when it is the first scenario run.
- *Grounds.* M02a, scenario 2 alone: PASS; with the baseline ahead: FAIL at line 589, 4 of 4. The solo run's `ship.log` shows the shippers restarting at the kill and the state request refused.
- *Warrant.* A kill that lands during the shippers' start-up check loses nothing the relay acknowledged.
- *Backing.* The suite always runs the baseline first (`FULL-U` passes), so the suite does kill M02a; a person running one scenario gets one that can pass under the fault. A relay kill is a process kill, so an unsynced page-cache write survives: M02a shows only through quill's own buffer (inferred from the code, not instrumented), which is why scenario 3 (four kills) killed it in 3 of 3 and scenario 2 (one kill) only when warm.
- *Rebuttal.* Minor.
- *Smallest change.* Every scenario waits for its precondition: before the kill, each shipper has an ack since its last start.

**L3b-4 (scenario 8; mutant M08b). The assertion is weaker than the guarantee it names.**
- *Claim.* Scenario 8 asserts only an upper bound, so a relay that keeps far fewer than 128 connections per address passes.
- *Grounds.* M08b (bound 8): PASS, "1100 connections opened from one address, 8 still open after two seconds". Unmutated: 128 open (the document says 127). `live_test.go` 742-752 (`open > 128`), `server/serve.go:119`.
- *Warrant.* The guarantee is a bound the relay keeps, not only never exceeds.
- *Rebuttal.* The edges at other addresses still ship, which is what an operator needs; a too-low bound is a less serious fault.
- *Smallest change.* Also require `open >= 120`, and align the document's 127 with the 128 observed.

**L3b-5 (all scenarios; no mutant). Payloads do not carry the scenario, so the failing line names where a fault is seen, not where it was made; kills are not counted.**
- *Claim.* No assertion is weaker for it, but attribution is blurred.
- *Grounds.* `check` (`live_test.go` 487-511) verifies the whole stream from record 1 at every `converge` with the prefix `run host` only, so M02a made in scenario 2 is reported by the scenario that sees it ("position 337"); `kill` ignores its result (line 158), and scenario 3 requires one pid change (594-601), not four effective kills, though the prompt says to count the kills. The generation letter exists only for scenario 10.
- *Warrant, backing.* Lines 158, 594-602 (decision 81 says payloads carry the run, the host and the writer's generation, not the scenario).
- *Rebuttal.* Every `converge` re-checks from record 1, so nothing is missed; only the message misattributes. The kill counts were not measured (inferred from reading).
- *Smallest change.* `kill` returns whether it signalled something and counts them; log the central sequence at each scenario's start in `check`'s message.

**L3b-6 (scenario 7; no mutant). It depends on a preceding scenario, and its count check is weaker than its claim.**
- *Claim.* Scenario 7 fails when run alone, and its "no stream but the edges'" check is a count.
- *Grounds.* Unmutated solo run: FAIL line 713 "1 streams at the relay after the refusals, want the 3 edges'"; with the baseline ahead it passes (`B-U7`, `FULL-U`). Line 712 compares `len(h.seen)` with n, which is true only after every edge has shipped; a stranger's stream standing in for an edge that has not yet shipped would give the right count (`live_test.go` 708-714).
- *Rebuttal.* The suite always runs the baseline first.
- *Smallest change.* Compare the set of stream ids with the edges' ids, after a `waitFor` on all of them.

**L3b-7 (the tier; no mutant). There is no revocation scenario.**
- *Claim.* The prompt's "ignore a revocation" fault has no scenario in `live/`; scenario 7 is the nearest and it is killed by M07a2 and M07b, which are not revocations.
- *Grounds.* `grep` of `live_test.go`: no `revoke`, no `Ended`, no grace expiry. Nothing was run, for want of a scenario to run it against.
- *Smallest change.* A step that revokes `edge-1`'s key at the relay while its shipper runs, asserts 401 with `kind=key_expired` or `unauthenticated` in the relay's log and that the stream stops growing and the other edges go on. (The topology run added such a scenario, below.)

**L3b-8 (the harness; no mutant). A filtered scenario reports "pass", and a filter that matches nothing exits 0.**
- *Claim.* `step` returns `t.Run`'s `true` for a subtest that `-run` filtered out; the log prints `pass in 0s` for it.
- *Grounds.* A baseline-only run: ten lines `pass in 0s`, then `PASS` (`live_test.go` 542-550).
- *Rebuttal.* Only a human reading `-v` would be misled; CI skips the whole test. The lens's own runner checks for the `--- PASS: TestLive/<name>` line.
- *Smallest change.* A flag the step body sets when it runs, and "skipped (filtered)" in the log when it did not.

**Severity of each finding is not recorded** in the harness report. The mutant column of the prompt's "each with its mutant" holds for L3b-1 (M01c), L3b-2 (M02b), L3b-3 (M02a) and L3b-4 (M08b); L3b-5 to L3b-8 are found by reading and by unmutated runs and have no mutant.

**Observations** (the lens, not findings of the tier's assertions): two live runs on one machine destroy each other (the shared prefix); M02a and M03b in scenarios 3 and 5 gave a gap or duplicate at the stream level, which `check` reads before any later healing, so some of those FAILs are reads of a transient state (not tested with a longer wait).
**Not run:** a revocation fault; scenario 6 under M03b by itself; 8 edges; whether the `quill.tail` open failure is a bind-mount artefact or a quill reader defect (T1 below, partly).

## L3b-topology

**What it asserted.** The prompt's rules for this wave (establish the fault before claiming anything about it, assert absence as well as presence, count the kills, use the client an application would use) are applied as the items below show: a process is seen before it is killed and seen gone, kills are counted by pid, a fault is read back (`iptables -S`, `/proc/PID/stat`, the clock window) before recovery is looked at. **What it observed** follows. Tree `d860934`, `container` 1.7.1,
`alpine:3.20`, a 16 GiB Mac shared with other jobs.

**The tier at 3 and 8 edges** (**verified**, with the added scenarios and knobs): 11 of 11 pass at both; the whole run 108.6 s at 3 edges and 140.4 s at 8. (The earlier runs of [live-integration.md](live-integration.md) took 97 s and 124 s on 2026-11-13 and 277 s and 683 s on 2026-11-17, the latter with another session loading the machine; these are different loads, so no comparison is made.)

**Raised.** Each edge is a writer and `quill-ship run`; plus 4 direct producers, 4 remote consumers (offsets 1, head/2, head+1, and 1 slow), and an operator loop running the real `stat`, `streams`, `consumers`, `enrol list` and `SIGUSR1` every 0.3 s.

| Edges | Central rate | Relay memory | Operator loop | Result |
|---|---|---|---|---|
| 4 | 1,039 rec/s | 36 MiB | 0 failures | pass |
| 24, relay 1 vCPU | 1,268 | 43 MiB | 0 failures | pass; 111,457 edge records matched |
| 24, relay 4 vCPU | 2,114 | 52 MiB | 0 failures; `consumers` p50 229 ms | pass; 283,176 matched |
| 48, relay 1 vCPU | 1,921 | 52 MiB | 0 failures; `consumers` p50 1.66 s | pass; 681,171 matched |
| 48, relay 4 vCPU | 2,002 | 57 MiB | 0 failures; `consumers` p50 1.92 s, p99 3.2 s | pass; 809,112 matched |
| 90 | none | | | **stopped** |

**Where it stopped.** Relay plus 90 edges (91 containers) started; the 92nd failed with `XPC timeout for request to com.apple.container.apiserver/networkList`. Load average 30 to over 1,000; swap 30 to 42 of 43 GB (about 130 MB a container, inferred); `memory_pressure` still 30% free; `-m 64m` is refused (minimum 200 MiB). **The most that ran with traffic: 58 principals.
Decision 19's 100 principals and 30,000 records/s were not reached; about 2,100 records/s was the best.** The memory the relay used (36 to 57 MiB) is a figure of the relay in a 256 MiB container under this load; it is not a sizing measurement.

**The faults.** The main run: 11 edges, 4 producers, 4 consumers, the operator loop, 922 s, all pass (`logs/faults11.log`).

1. **200 relay kills** (200 pids, 200 exits of 137, 200 `serving` lines, 3 m 54 s). 847 shipper `retrying` warnings, `Append` 0 errors; 395,758 then 1,155,585 edge records matched once, in order, byte for byte; four producers about 82,000 each, appended = acknowledged = stored (327,772); consumers re-took 194 times, missed 0, saw 4,225 to 4,700 records twice (at most one commit batch per kill); operator commands failed 129 to 146 times during the fault and 0 outside it. One run of 200; smoke runs of 10 and 5.
2. **275 shipper kills** (11 edges x 25; process seen, killed, seen gone). In 59 of 275 the relay held records the shipper had not committed (up to 16; send-to-ack as well as ack-to-commit). After release everything arrived once, in order. A first version that counted log lines saw 0 and was dropped.
3. **An edge wiped under load.** The old stream kept 66,744 records before and after; the new stream (a new id) 440; `edge-1` kept shipping.
4. **An edge restored from a copy.** Backup 66,305, the relay's mark 66,559; the shipper refused three times; after `reset`, 333 restored records compared, 0 differ.
5. **A consumer killed mid-commit.** The first version was vacuous (a killed holder keeps its lease up to 30 s; 272 records printed) and was dropped. Redone: 12 SIGKILLs each after records were printed (884 records), 317 starts refused while the lease ran out (the longest wait 31 s); 0 missed, 0 printed again, the offset never ahead of the output, final 885. **Whether any kill fell between the print and the commit is not shown.**
6. **A lease steal.** 50 attempts by another principal, 50 refused `409 lease_held`; a commit without the lease refused; the holder kept reading; after a holder kill another client took it at 30 s and 31 s.
7. **Revocation of a key in use** (new; the tier has none, L3b-7). `enrol revoke` of a principal and of a key while both produced: 50 of 50 probes 401, on open and new clients; `Acked` did not move for 3 s after; stored >= acked; the edges converged; the others kept being acked; the operator loop 0 failures; probes took 322 to 617 ms. 2 revocations in each of 3 runs.
8. **Key rotation under load.** The relay's key in two `SIGHUP` steps: `edge-1` (held down through step 2 only) resumed; `edge-0` (held through both) no longer accepts the relay (`not pinned`, 0 shipped in 15 s), as the guide says, and re-keying by hand made it ship again. Client keys (`key_grace` 20 s): `edge-1` rotated and shipped; `rot-0`, left on its old key, was accepted inside the grace and refused (401) at 30 s; `rot-1` moved inside the grace. 3 runs.
9. **`SIGHUP` adds and removes a topic under load.** 20 of 20 appends accepted, then 20 of 20 refused 404 or 403 after the removal; a malformed configuration left the relay serving; 41 `reloaded` lines.
10. **The relay's root filled** (a 64 MB ext4 volume, 2 edges, 2 producers). True ENOSPC: `stat` said `flush failing: ...; N records are held in memory and are not durable` after 154 ms (110, 58 and 43 records); `kind=storage` 500 refusals; the head frozen, the pid unchanged, reads served; appends resumed 254 ms after space was freed. ENOSPC with the relay SIGKILLed while full: restarted full, warned that `quill.tail` and `quill.policy` could not be written, recovered 9.2 s after space was freed; 100 of 100 records a reader saw while full were the same at the same sequences afterwards.
    The floor (`min_free_bytes` 24 MiB, 12 MB left): `disk full` appeared 47 s after the fill and recovery came 39 s after freeing (T3); `SIGHUP` alone does not apply the floor (it needs a restart, as `docs/reference.md` says). After each: 0 "relay lost acknowledged records" lines, 0 ERROR, 0 corruption; appended = acknowledged = stored. One run counted an extra stream (the probe record stored though its request was refused, which the documented "may or may not have been stored" allows). 4 runs; one hung 9 minutes on the lens's own probe (a context with no end: the client retries a 5xx until its context ends), fixed.
11. **A clock step** on the relay and on an edge. A bare `date -s` in a guest is undone by the platform after about 31 s (verified twice; T5), so the step was held by a script setting the clock every second. Windows read within 8 s of target in 19 of 21, 21 of 21, 20 of 21 and 21 of 21 samples (relay +2 h, relay -1 h, `edge-0` +1 h, `edge-0` -1 h). In all four: the relay process unchanged, all 8 edges shipped, 0 ERROR, consumers re-took leases 0 times. A 10-minute token issued before the +2 h step was refused (`403 enrol_refused`) and valid at -1 h. A killed client's consumer was taken at 30 s (+2 h) and 31 s (-1 h), so leases are probably not on the wall clock (inferred). The relay's log had +2 WARN at +2 h and +1 at -1 h; **not examined**.

Each of the 200 relay kills, the 275 shipper kills, the 20 reload cycles and the clock step was run **once**.

**Repeat.** Add a worktree, copy `topo_test.go` into `live/`, `git apply live_test.go.diff`, add `live/readloop`, build the macOS CLIs, then
`QUILL_TOPO_BIN=$BIN QUILL_TOPO_STEPS=<steps> QUILL_RELAY_LIVE_NODES=<n> GOWORK=off go test -count=1 -timeout 60m -v -run TestTopo ./live/`; `run.sh NAME NODES STEPS ENV...` wraps it. The added scenarios and load are in `docs/_scratch/w5-topology/scratch-code/` (`topo_test.go`, `live_test.go.diff`, `readloop/main.go`, `run.sh`, `mon.sh`), **not in the repository**.

### Findings

**T1 (severity on a real disk unknown; a mount artefact, inferred). `quill-ship run` exits 1 on a transient `quill: not a log: ... has no quill.tail` on the tier's bind-mounted edge log.**
- *Claim.* The shipper dies on an edge-log open error that a retry would clear.
- *Grounds.* A 20 s reader loop with the writer running: 18 of 2,409 opens failed on the bind mount and 0 of 3,386 on the container's own file system. In a 5-minute 4-edge run each edge's `exits` had 167 to 175 `ship 1` lines and 427 `run failed` lines. 1,987 of 2,262 shipper-kill attempts in the tier found no process.
- *Warrant.* `Shipper.Run` returns edge-log errors as fatal.
- *Backing.* The harness review's finding L3b-2 (41 and 33 exits in 45 s); `quill` v0.2.1's own documentation says a reader that arrives mid-creation retries (`reader.go:126-128`, reported by the ledger).
- *Rebuttal.* Probably virtiofs visibility of the replaced `quill.tail` (inferred); a restart loses nothing; not a relay defect. But the tier's shippers restart constantly, so the healed-batch masking of L3b-2 is probably worse than the harness review said, and this probably also explains the 41 exits in scenario 6 (inferred).
- *Ledger.* W5-T1, with W5-S1 (the shipper does not wait for the log: the real defect-shaped part is a command's exit status, the owner's). Recommended: the retry in W5-S1.

**T2 (low; verified, 9 rotations in a row after a quiet minute). A key rotation from one address is refused at 5 a minute, not 6.**
- *Claim.* `scope.md:158` and decision 83 say six rotations a minute from a principal; from one address the sixth is refused by the enrolment limit first.
- *Grounds.* A rotation is redeemed through `POST /v1/enrol`, so the enrolment limit (5 a minute per address) applies first: 9 rotations gave 1 to 5 `ok`, the 6th `429 ... more than 5 enrolment attempts a minute from this address`, 7 to 9 `more than 6 key rotations a minute` (`logs/rotlimit.log`); `server/enrol.go:86`, `:120`.
- *Warrant, backing.* The user guide (lines 141-144) documented the enrolment limit and not that rotation shares it; `docs/protocol.md` said six a minute by principal.
- *Rebuttal.* Probably intended; only the documented figure was wrong.
- *Done.* `74b699d` says so in `docs/protocol.md` and the user guide (**verified here**: `git show --stat 74b699d`). Ledger W5-T2: keep the code.

**T3 (info; 1 run; the cadence is inferred). `min_free_bytes` is enforced late.**
- *Claim.* With 12 MB free and a 24 MiB floor and one segment (nothing to delete), the relay took 5,319 to 26,984 more records (about 1.9 MB) before `disk full`, at 47 s, and recovery came 39 s after freeing.
- *Grounds.* The figures above; true ENOSPC is detected in 154 ms; nothing lost or corrupted.
- *Warrant.* The floor is enforced inside quill by a periodic pass (inferred).
- *Rebuttal.* Nothing lost; the documents say a floor, not a latency.
- *Ledger.* W5-T3: no code change; one sentence in the guide once the interval is read from quill.

**T4 (info; open). Consumers slow to about 45 records a second at 48 edges.**
- *Claim.* Consumers committing every 25 records advanced about 45 rec/s at 48 edges (the relay at 1 or 4 vCPU) and about 450 rec/s at 24 edges, at the same ingest (commit mean 65 ms, max 520 ms at 24).
- *Grounds.* Measured; every consumer missed 0. The cause was not found; commit latency was not instrumented at 48.
- *Warrant.* Inferred: commit requests queue behind appends.
- *Rebuttal.* Nothing lost; a machine near its limit (load average 30 to over 1,000).
- *Ledger.* W5-T4: instrument `Commit` at 48 edges and compare with `sync_wait` in the `SIGUSR1` dump before anything is changed.

**T5 (platform; verified). A guest clock step reverts after about 31 s.** Not a product finding; it shaped the clock test (above). No ledger entry.

**Clean results.** No duplicate, gap or loss under 200 relay kills or 275 shipper kills; nothing acknowledged missing after a full disk, a full disk plus a crash, key rotations, a revoked key or clock steps. Revocation, lease protection and the pin rules behaved as documented.

**Not done (topology).** 100 principals under load; 30,000 records/s; 200 relay kills at 24 or 48 edges (11 only); a shipper kill isolated to the ack-to-commit gap; revocation of a request already in flight (L2-52: such a request is deliberately not cut); a relay restart or retention pass during a clock step; the WARN lines at the clock steps; a root filled by the log's own growth across several segments with retention;
records of a topic removed by `SIGHUP` and added again; network faults (the next part); a kernel crash (never run by an agent).

## L3b-network

**Environment** (**verified**): guest Linux 6.18.15 aarch64 under `container` 1.7.1. Works: `iptables` (DROP, REJECT, `-m statistic`, conntrack, connbytes) and `tc fq maxrate`. Absent: `NET_SCH_NETEM`, TBF, HTB, PRIO, `NET_CLS_ACT`, `INET_DIAG` (so no `ss -K`). A userspace TCP proxy container (`cutproxy`: reset, black-hole, delay, rate, with its own control port) was added. `fq` at 160 kbit gave 36 to 50 KB/s observed (twice the nominal; cause not found).
Limits (reported, `scope.md` and `docs/reference.md`): 1,024 connections, 128 per address, 256 concurrent requests, 8 per principal, `slot_wait` 250 ms, `read_timeout` 2 m, the client's `RequestTimeout` 30 s, backoff 100 ms doubling to a 30 s cap with up to 25% jitter. Tree `5f9a192`. The edge logs were kept on the container's own file system to avoid T1.

**(a) The relay's address unreachable and back.** Load: 8 edges (writer + `quill-ship run`), 3 `Producer`s, 1 `Stream` client, 2 named consumers. **Faults: 15 in the final runs** (a3: 9, a4: 4, a5: 2); **22 counting the earlier runs a1 and a2**, whose assertion bugs were fixed. **Asserted:** the fault established first (drop: dials from the Mac time out and the edge CLI hangs over 5 s; reject: dials refused; stop: the relay pid in state `T`
in `/proc/PID/stat`; link down: `eth0` DOWN; the rule present in `iptables -S`); absence during the fault (the central durable head, read from the relay's files at 4 points, identical); presence (the edge logs and Producers kept taking records); after: every edge stream contiguous from 1, once each, in order, payload counter = sequence minus 1; each Producer's `Acked` no more than stored; every stream resumed;
consumers missed 0; 0 relay ERROR; 0 shipper or writer exits; each edge log byte for byte equal to its central stream.

**Observed.** Time for the last of 12 streams to resume (median in brackets where recorded): DROP about 105 s three times: 7.6, 6.7, 5.6 s; DROP about 105 s in a2: 6.4 s and **106.5 s** (the `edge-3` shipper: F4); DROP about 51 s: 26.5 s; DROP 50 s: 4.7 s; DROP 200 s: 13.0 s; REJECT 100 s twice: 28.4 and 27.3 s (the 30 s cap); REJECT 10 s: 2.7 and 2.4 s;
`SIGSTOP` 45 s twice: all within 40 to 80 ms; link down 60 s: 0.25 s. No retry wait over 30 s in 22 faults (asserted); the largest shipper wait 29.8 s, `Stream` 28.8 s; under DROP the 30 s request timeout means 3 to 4 retries in 100 s. `Stream` reported `Duplicates` 5, 10 and 10 after the 45 s stop: the relay had stored the request whose answer was lost and stored nothing twice.
Random inbound loss (`iptables statistic`, port 7443, 60 s): 10% (4,812 dropped) goodput 93% (492 to 457 rec/s); 30% (7,345 dropped) 83% (496 to 409 rec/s); 0 shipper warnings, no loss or duplicate, consumers missed 0. Repeat: `run.sh a 8 TestNetA QUILL_TOPO_EVERY=30ms QUILL_NET_STEPS=drop100,reject100,stop45,link60,loss10`.

**(b) Cuts mid-request and mid-answer** (through `cutproxy`). Request cuts: 11 offsets a run, 2 runs (b5, b8): 20 inside the request, 2 after the answer. 19 stored nothing and the retry accepted all 30 records; 1 (cut at the last byte) was stored whole and the retry was answered "30 duplicates"; every case ended with 30 records once each, byte for byte; a cut after the answer was not retried. Lost answers (request forwarded, answer dropped, reset after 2 s): 18 a run,
every one stored once. Mid-answer cuts of a 3.0 MB read (30 x 100 KB), 8 offsets a run: `Reader.Records` yielded 0 records and returned the reset error each time (no partial record, no retry); `Reader.Follow` retried and yielded all 30 intact, once each, in order; the CLI `read` exited 1 with 0 stdout lines on both cuts. A live shipper and Producer through the link: b7 28 cuts; b8 70 cuts (30 request cuts after 15 KB, 20 lost answers,
20 answer cuts after 6 KB): 0 shipper exits, 0 ERROR; `edge-0` converged once in order (11,624 records in b8); the Producer appended = acknowledged = stored = 11,498, 0 `Append` errors. Repeat: `run.sh b 2 TestNetB QUILL_TOPO_EVERY=30ms QUILL_NET_STEPS=sweep,blackhole,read,ship`.

**(c) Many edges reconnecting after a relay restart.** 56 edges plus the relay (57 containers, `-m 200m -c 1`, the relay on 4 CPUs); more were not tried (the topology run failed at the 92nd). Machine load average 300 to 700, swap 40 of 42 GB, so resume times have about 3 s resolution. **c2 (56 edges, 6 restarts), the last edge resumed:** `SIGKILL` 1 s down 1.63 s; `SIGTERM` 0.62 s; `SIGKILL` 3.07 s;
held 15 s: 9.6 s; held 45 s: median 21.6 s, last 29.2 s; held 90 s: median 6.7 s, last 23.2 s. The relay re-served in 0.1 to 1.7 s; connections back to 57 each time; per cycle WARN 0, ERROR 0, 503 0, 429 0, refused 0; 0 shipper and writer exits; 280 retry warnings over 56 shippers; 108,820 records converged once in order. The 22 to 30 s spread after long outages is the backoff cap, as designed: no storm.
**c1 (48 edges, 8 restarts):** the connection, refusal and exit evidence is valid (0 x 503, 0 x 429, 0 refused, 0 exits, 86,553 records converged); its resume times were measured against a head read too early and are **discarded**. **c3a** (48 edges, `concurrent` 4, `slot_wait` 50 ms): 503 `busy` appeared (`refusals=map[busy:3]`), 0 x 429, all 48 resumed, 0 exits, 27,105 records converged.
**c3b** (`conns` 40, 56 edges and a Mac observer): the relay kept 40 connections and closed the rest at accept (`WARN connection refused ... bound=limits.conns`); 22 of 56 shippers logged retries with a bare `err=...: EOF` at `retry_in=30s`; no exits, no ERROR; the Mac observer starved and the harness aborted (a starved client sees a bare `EOF` and does not learn a limit was hit: a note, not a defect).
At default limits 56 edges use about 5% of the connections and at most 22% of the concurrency; 503 and the connection limit were reached **only with lowered limits**; 429 `principal_busy` was never observed. The answer to the prompt's question "do they all get in under the connection and concurrency limits, and how long does it take": **yes at 56 edges and the defaults, in 0.6 to 29.2 s after the relay is back,
the spread being the client's backoff cap**; untested above 56.

**(d) A slow link** (`tc fq maxrate`, proxy delay and rate). `Stream` at 160 kbit: 18 to 25 s a 30 x 30,000 B call, no timeout, no shrink. At 64 kbit: call 1 took 73 s with one `OnRetry` at +30 s and wait 0 (the halving path; the timed-out attempt had in fact been stored whole: `Accepted 0 Duplicates 30`); calls 2 and 3 went in halves of 15 (39.5 and 36.5 s, 0 retries); 90 of 90 stored in order; the smaller size persisted across calls.
A real shipper with a 20 s backlog at a 2 ms writer: 160 kbit for 150 s: a 1 MiB batch per 30 s, then halved after a timeout, goodput 305 rec/s against 360 written, 88,322 records converged once in order, 0 exits; 64 kbit for 240 s: the first 1 MiB batch took 59 s to land (despite the client's 30 s timeout), then batches of 1,454 records (an eighth); 11.7% delivered at 73 rec/s; 2 warning lines; 149,986 records converged once in order, 0 exits, caught up within seconds of the shaping being removed.
**A relay 408 `request_timeout` is reachable (F1):** d3, relay `read_timeout` 8 s, link 60 KB/s, client `RequestTimeout` 60 s: 4 retries at +8.1, 23.6, 39.2 and 54.7 s, each 408, waits 75 to 708 ms, never succeeding in 60 s; d4, default relay (2 m), client `RequestTimeout` 5 m, link 6 KB/s: 408 at +2 m 0.3 s and +4 m 31.6 s, never succeeding in 5 m 30 s. Latency (`tail -consumer`, a 3,000-record backlog, a 10 s window): link only 183 rec/s (drained); 68 ms RTT 11.5 rec/s (4.7 at 100 ms RTT in a second run); 200 ms RTT 4.7 rec/s: this reproduces the guide's "about 12 a second at 68 ms".
Repeat: `run.sh d 2 TestNetD QUILL_TOPO_EVERY=2ms QUILL_NET_RATE=64kbit QUILL_NET_SHIPSECS=240 QUILL_NET_STEPS=shrink,ship` (also `latency`, `r408`); `run.sh c 56 TestNetC QUILL_TOPO_EVERY=200ms QUILL_TOPO_CPUS=1 QUILL_TOPO_MEM=200m QUILL_TOPO_RELAYCPUS=4 QUILL_NET_STEPS=kill,term,kill,hold15,hold45,hold90`. The scripts and code are in `docs/_scratch/w5-network/` (**not in the repository**; its `README.md` is the index and says which runs are final).

**Harness artefacts, not product** (the lens): a control file on the bind mount went stale in the container (virtiofs), so b1 to b4 cuts applied at random (replaced by a control port; 20 of 20 then applied); `cutproxy`'s own file poller overwrote rules every 100 ms; early black-hole offsets stalled on HTTP/2 flow control; a1 and a2 assertion bugs; c1's resume timing; a probe race in d6; resume timing is load-limited.

### Findings (the record's F1 to F7, with the ledger's ids)

**F1 = W5-N1 (medium; verified). A relay 408 is retried at the same batch size.**
- *Claim.* `Stream` and `Producer` halve a batch after the client's own timeout and after a 413, not after a 408, so a body that overruns the relay's `read_timeout` goes again at the same size and fails the same way.
- *Grounds.* d3 and d4 above; `client/stream.go:107-132`, read by the audit session (a 408 is not `Permanent()` and falls to backoff and resend of the same records); `Producer.send` has the same two branches.
- *Warrant.* A body that does not fit `read_timeout` cannot succeed at the same size.
- *Backing.* The guide's sentence "The library sends the request again" (about line 1058).
- *Rebuttal.* At the defaults the client's 30 s fires before the relay's 2 m, so the client shrinks first; reachable only when an operator lowers `limits.read_timeout` or raises the client's `RequestTimeout` above it, which is the natural change for a slow link.
- *Ledger.* W5-N1, recommended yes: halve on 408 when n > 1, with a hermetic test in the style of `client/slowlink_test.go`; runner-up document the pairing. Ships in `v0.2.1`. The ledger rates it medium.

**F2 = W5-N2 (low-medium; verified, local repro). `quill-relay tail -consumer` ignores its first SIGTERM while a fetched batch remains.**
- *Claim.* After the first signal the loop prints and commits the rest of the fetched batch, one round trip a record.
- *Grounds.* A local repro on a 34 ms-each-way link: 400 records, SIGTERM at about 4 s (48 printed), 40 more in 3 s, exit 27.8 s after the signal, 403 lines, committed offset 404. In a container (d6) 59 and 23 more records printed in the 5 s after the first SIGTERM. `cmd/quill-relay/main.go:701-708` checks no `ctx` between records and `Commit` is not context-bound (read by the audit session). (The "still running 5 s after SIGTERM" text on d6's 0 ms line is a probe race.)
- *Warrant, backing.* `docs/reference.md` says "until interrupted"; the guide (line 194) promises the first signal for `append`.
- *Rebuttal.* Nothing is lost (each record is committed after printing; a second signal ends it); idle it exits at once. A service manager's stop timeout then sends SIGKILL.
- *Ledger.* W5-N2, recommended yes: check `ctx.Err()` after each commit. Related: W5-F1.

**F3 = W5-N3 (low; verified). A cut upload is logged as a client error.**
- *Claim.* `WARN request refused kind=malformed status=400 cause=<nil>` for a client that left.
- *Grounds.* A kept relay log (`logs/kept-runs/be1e295d/relayd.log` lines 1 to 3) and d3's state line `refusals=map[malformed:1 request_timeout:4]`; `server/http.go:571` maps every body read error other than a timeout or the size limit to 400 `malformed`, though a `client_gone` class exists (`server/serve.go:264-290`), wired only for an append abandoned during its durability wait (`server/http.go:318-322`).
- *Rebuttal.* Budgeted to one line a minute; no data effect.
- *Ledger.* W5-N3, recommended yes: class an unexpected EOF or reset as `client_gone`. It changes a log line and a counter's name, so it is the owner's.

**F4 = W5-N4 (low-medium; unproven). One resume of 106.5 s after a DROP of about 105 s.**
- *Claim.* The `edge-3` shipper resumed 106.5 s after the cut (a2, Linux); 7 other DROPs of 50 to 200 s resumed in 4.7 to 26.5 s.
- *Grounds.* No socket dump existed for that run; the later runs' dumps at +10 s and +40 s showed none stalled.
- *Warrant.* **Inferred hypothesis:** a connection stuck on a TCP retransmission timer (the client sets no HTTP/2 `SendPingTimeout` or `WriteByteTimeout` and no TCP user timeout: a repo grep found none).
- *Rebuttal.* Not reproduced in the final runs.
- *Ledger.* W5-N4: no change; repeat the DROP many times with a socket dump on first. Listed in [untestable-without-x.md](../reference/untestable-without-x.md).

**F5 and F7 = W5-N5 (info; verified). No provenance attestation for `v0.2.0`, and `THIRD-PARTY-NOTICES` is not in `SHA256SUMS`.**
- *Grounds.* F5: `gh attestation verify` 404, `gh release verify v0.2.0` no attestations, no document claims provenance, `cosign` not installed. F7: the notices are a release asset and inside each archive but `build/quill-relay:155` lists `*.tar.gz *.cdx.json` only (the five lines are four archives and the SBOM).
- *Rebuttal.* No claim is made today.
- *Ledger.* W5-N5, optional: add both at the next release.

**F6 (low; applied). Step 1 of the guide assumes `/etc/quill-relay` exists.** `keygen` on a fresh image fails with `key file: open /etc/quill-relay/relay.key.tmp...: no such file or directory`. **Applied in `5bae70c`** (the guide says `mkdir -p` first and what the error looks like; **verified here**: `git show --stat 5bae70c`).

**Not done and untestable (network).** Kernel delay and loss shaping (`tc netem`, TBF, HTB unset, no modules); `ss -K` and tcpkill-style kills; a real second host or router and a cable pull (all containers share one vmnet bridge); more than 56 edges; the connection limit and 429 `principal_busy` at default limits; loss on the return path, reordering, duplication, MTU black holes; F4's mechanism; a c3b with a non-starved observer;
`quill-ship` on the release binaries (no Go toolchain to write an edge log). Four rows of `untestable-without-x.md` cover these since `5bae70c` (shaping; socket kills and a cable pull; more than 56 edges and the default-limit paths; F4's mechanism); loss on the return path, reordering, duplication, MTU black holes, a c3b with a non-starved observer and `quill-ship` on the release binaries have no row.

## L3-real-hosts

**What it ran.** The built release binaries, as far as `build/quill-relay` allows without a tag: linux/amd64 `quill-relayd`, `quill-ship` and `quill-relay` and the darwin/arm64 CLI, built from a scratch worktree at `0b6bb78` with `GOWORK=off CGO_ENABLED=0 -trimpath -ldflags "-s -w -X main.version=dev-0b6bb78"`, `GOAMD64=v1`; the sha256 of the three Linux binaries were equal on host A, host B and the Mac;
`quill-ship version` and `quill-relay version` print `dev-0b6bb78`. Two throwaway programs (an edge writer with a protected consumer, and a checker of contiguity, duplicates, order and payload) lived only in the scratch worktree. Run 2026-12-03 16:51 to 17:06 UTC. Mac to host A: 68.1 ms average RTT (66.4 to 70.2, 0% loss); host B reaches host A over a private network.

**Setup.** Host A (ext4 on a real disk, the relay): `keygen`, an access file with 4 principals, the root on ext4, topics `direct` and `edge`; `-check` exit 0 prints the pin and no version, as the guide says. Run as a **system** unit written for the run (unprivileged user, `AmbientCapabilities=CAP_NET_BIND_SERVICE`, `Restart=on-failure`, `RestartSec=2`, `TimeoutStopSec=40`); a user unit cannot bind 443
(no change was made, so the relay ran on port 443, not 7443). Host B (no Go toolchain): a shipper. The unit was removed afterwards.

**What it asserted and observed (verified, each matched the guide).** Enrolment by the guide's ssh pipe, by token on stdin, by hand with a pin, and from host B through the Mac; `topics`; a 1,000-record append (0.475 s); `stat` refused 403 for a principal without a read grant; `streams`; `stat` five lines (54.7 bytes a record, consistent with the sizing rule); `read -limit`, `read -json`; an append to an ungranted topic
(`0 of 1 records are stored ... refused: 403`); two shippers (Mac and host B) under 5 ms writers (central sequence 1 to 6,000 contiguous, 0 duplicates); `tail -consumer`; `consumers` (lag = head + 1 - offset); `commit -next` (and a refused `0x10`, exit 2); the `SIGUSR1` dump (all parts and the fields the guide names); `SIGHUP` adding and removing a topic; `SIGHUP` with a broken access file (Error logged, `complete=false`,
old rules kept, the next dump shows `ok=false err=`); the sixth enrolment in a minute (429 `rate_limited`, no key file left; the same tokens worked 13 s later; a spent token 403 `enrol_refused`); a revoked key (401).

**Restarts under traffic** (two shippers, two writers, an append stream, a named consumer, a plain tail):

| Event | Observed |
|---|---|
| `systemctl restart` | 0.19 s; stopping, stopped, serving at +0.21 s. Edge 18,000 contiguous (both streams 1 to 9,000), 0 lost, 0 duplicates, 0 reordered; the in-flight 3,000-line append stored once; each shipper logged one Warn and resumed |
| `SIGTERM` | exit in 0.16 s, status 0, no `drain expired`, systemd did not restart it. After start: edge 26,000 contiguous; the plain tail printed 4001 to 6000 exactly |
| `kill -9` (the process only) | systemd restarted it, serving 2.14 s later (`RestartSec=2`); no Warn and no rebuild line at start; edge 34,000 contiguous; the in-flight append stored once |
| `systemctl stop` | 0.175 s, status 0. A later start: edge 102,500 contiguous (streams 1 to 51,000 each plus 500), 0 lost, 0 duplicated, 0 out of order; direct 9,000 |

Figures: catch-up of 30,000 records per edge: both marks at 47,000 at the first poll 2.5 s after the start command (a **bound, not a rate**); read-back of 94,500 records as JSON (18.9 MB) 4.2 s; the relay's RSS 20.8 MB (`VmHWM`), 13 descriptors; the dump's `limits=` showed Conns 1,024 and Leases 1,024; the final edge 102,500 records, 5,803,733 bytes (56.6 a record). Under systemd the Go runtime raised the soft file limit from 1,024 to the hard one (524,287).
The examples (as the README says): the producer on the Mac (1,000 records, 1.09 s) and on host B (500); `examples/local` on host A against the live root (exit 0, 9,000 lines = `stat records`); the consumer on the Mac (reading from 1, `SIGINT` exit 0).

### Findings

**F1 = W5-F1 (low; verified). `tail -consumer` and `examples/consumer` exit 1 when the relay restarts, stops or is killed, and do not take the consumer again.**
- *Claim.* The command ends; it does not ride through a relay restart as the plain `tail`, `quill-ship` and `append` do.
- *Grounds.* 5 of 5 relay stops, restarts and kills ended the consumer with `Put ".../consumers/NAME/offset": ... connection refused` (`unexpected EOF` after `kill -9`), exit 1. After each manual restart the consumer resumed at its committed offset and repeated exactly one record (4 of 4), none missing: at-least-once, as documented.
- *Warrant.* **Inferred:** the `tail` loop in `cmd/quill-relay/main.go` returns the first `Follow` or `Commit` error and a connection error on commit is not retried; the guide's Go snippet does the same.
- *Backing.* `docs/introduction.md` ("Stop it and start it again: it carries on where it stopped") and `docs/reference.md` (`tail`: "until interrupted") do not say it ends when the relay goes away.
- *Rebuttal.* The repeat is within at-least-once, and a program is expected to have its own loop; a documentation gap and an operational trap for the CLI under a supervisor without `Restart=`.
- *Done.* `5f9a192` documents it in the user guide. Ledger W5-F1: no code change (recommended).

**F2 (info; the figure is verified, the cause inferred). `tail -consumer` runs at about 12 records a second at 68 ms.** 1,240 records in 100 s; 100,829 still behind at the end (about 2.3 h at that rate) while `read` fetched 94,500 in 4.2 s. Inferred: a commit per record is a durable round trip (81 ms against a 68 ms RTT plus an fsync). By design; the guide now says a backlog is better read with `read` and one `commit -next` (the ledger reports `5f9a192`). Recorded in the ledger under W5-F1.

**F3 (info; verified). The shipper logs the outage and never the recovery.** One Warn per outage (`held_back` up to 7), nothing on recovery or at `SIGTERM`. Silence on success is normal, and `streams` shows the mark. No ledger entry.

**F4 (verified). No defect in the guarantees under real-network restarts.** The weakest part: one 5 ms writer per edge, so few records were in flight at each kill; each scenario ran once.

Observations: the access-file parse error text quotes the JSON library's wording about `null` (cosmetic); the relay log carries the issuing user and the client source addresses, as the guide says.

**W5-S1 (the real-host run met it too, verified by a scratch reproduction).** `quill-ship run` exits 1 when the edge directory is missing or half made (`ErrNoLog`), which T1 explains for the tier; the user guide now says so (`5f9a192`); ledger W5-S1: optional, retry `ErrNoLog` with one Warn.

**Not done (real hosts).** Drain expiry (a request held 30 s) was not provoked (no client in the tree holds a request open); power loss, reboot and kernel crash (forbidden to an agent); a user-level unit or `systemd-run`; key rotation and `quill-ship reset` on the hosts (`SIGHUP` covered topics, limits and the access file only); host B as a reader or consumer; any variance run (the catch-up figure is a bound); `kill -9` with `Restart=no`; build reproducibility
(L4's); the gate and `go test`; journal and auth-log lines on host A cannot be removed. **Clean-up (verified by the lens):** all processes killed; the unit stopped, disabled and its link removed; `~/qr-run` removed on both hosts; the Mac worktree, keys and tokens removed; the home directories before and after are identical (the lists are in the scratch report).

## The clean-room check of the published `v0.2.0`

**What it ran** (**verified** by the network lens, Part 2 of its report; the scope is linux/arm64 and darwin/arm64 only). `gh release download v0.2.0` into a fresh directory (published, not a draft); `shasum -a 256 -c SHA256SUMS`: the four archives and the SBOM OK; a linux/arm64 archive tampered by one byte FAILED; the README's `shasum -a 256 -c SHA256SUMS --ignore-missing` with only the arm64 archive OK. The tag object `fe955e3`
points to `501588f`, equal to `vcs.revision` in the Linux binary (`vcs.modified=false`) and to `vcs.commit` in the SBOM. In fresh `alpine:3.20` and `debian:stable-slim` containers (the image is aarch64, so the `linux_arm64` archive; only the three binaries copied, mounted read-only; `command -v go` exit 127, no `/usr/local/go`): `quill-relay version` and `quill-ship version` print `v0.2.0` (exit 0);
`quill-relayd -version` and `version` print the usage line (exit 2): no version verb, as documented, and its version is `version=v0.2.0` on the `serving` line; `quill-relayd -config ... -check` exit 0 and refuses an access file at mode 666. **The full cycle by the guide** on both images: `keygen` (after `mkdir`), configuration and access file, `-check`, the relay started, `enrol issue | enrol -out FILE -` for two principals,
`enrol list`, `topics`, `append` of 3 lines, `read` and `read -json`, `stat` (head 3), `streams`, `tail -consumer billing` printed 1 to 3 and committed (offset 4, lag 0), a 4th record, `commit -next 2` set the offset back, `consumers` (offset 2, lag 3), a second `tail -consumer` printed 2, 3, 4 and left offset 5 (matches the guide), `SIGTERM`: "stopping ... stopped", exit 0. On the Mac: the darwin/arm64 commands print `v0.2.0`; the archives were not quarantined.
Guide probes: `enrol issue` on a root without `.relay` refuses naming `-init`; `-init` makes `.relay` (0700); `-init` on a missing root is refused; the relay started with no root directory created the root.

This is the "container smoke test" that sections 7 and 8 of [release-v0.2.0.md](../release-v0.2.0.md) listed as not run, **for linux/arm64 only**: linux/amd64 and darwin/amd64 binaries were not run (the real-hosts run used linux/amd64 binaries of a dev build, not the release archive). **Not done:** `quill-ship` on the release binaries (no Go toolchain to write an edge log); provenance (F5).

## Held for the owner, by ledger id

Ledger section "Wave 5 (W7 ...), held items, 2026-12-03" of [decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md). Every answer is **open**.

| Id | What | Recommended | Where it came from |
|---|---|---|---|
| W5-S1 | `quill-ship run` exits 1 when the edge log is missing or half made | optional: retry `ErrNoLog` with one Warn; the document sentence is applied | real hosts, T1 |
| W5-F1 | `tail -consumer` ends when the relay restarts | no code change; documented | real hosts F1 |
| W5-T1 | the tier's bind mount makes the shipper's open fail (the likely cause of scenario 6's exits) | the retry of W5-S1 (the ledger has T1 in its body only, no table row) | topology T1 |
| W5-T2 | a rotation from one address is refused at 5 a minute | documentation only (applied) | topology T2 |
| W5-T3 | `min_free_bytes` is enforced late when there is nothing to delete | no code change; one guide sentence | topology T3 |
| W5-T4 | consumers commit slowly at 48 edges | instrument `Commit` and compare with `sync_wait` | topology T4 |
| W5-N1 | a 408 is retried at the same batch size | yes: halve on 408; ships in `v0.2.1` | network F1 |
| W5-N2 | `tail -consumer` ignores its first SIGTERM until the batch is printed | yes: check `ctx` after each commit | network F2 |
| W5-N3 | a cut upload is logged as `malformed` 400 | yes: class it `client_gone` | network F3 |
| W5-N4 | one resume of 106.5 s (not reproduced) | no change | network F4 |
| W5-N5 | no provenance attestation; the notices are not in `SHA256SUMS` | optional at the next release | network F5, F7 |

T5, F6 (applied), real-hosts F2 to F4 and the harness findings L3b-1 to L3b-8 have no ledger row; the harness findings are the subject of the last section.

## What was not done in this wave

- **Decision 19's scale** (100 principals, 30,000 records/s) was not reached, above; nor was the 8-edge tier's harness review.
- No run on a host-level power cut or a kernel crash (the owner runs those); a real disk was exercised only on host A (ext4), one relay, one run of each scenario.
- A restart storm above 56 edges; the 200-kill run at 24 or 48 edges; a variance run of any figure; any repeat of the single runs named above.
- The tier was not run on Linux hosts (it needs the `container` runtime); the real-hosts run is not the tier.
- The `quill.tail` open failure on the bind mount was not investigated beyond the counts (T1): whether it is a virtiofs artefact or a quill reader defect is **not known**; a real disk was not seen to do it.

## Where the sources disagree

- The 21 pairs of the harness review: the audit session's note says "1 unrunnable and rewritten"; the report counts 1 not attributable among the 21 and the unrunnable M07a outside it (above).
- The ledger heading says "Wave 5 (W7 ...)" for held items of W5, W6 and W7; this record's ids are the ledger's.
- The harness review and the real-hosts run examined `0b6bb78`, the topology run `d860934`, the network run `5f9a192`: three trees. They differ only in test files and documents (**verified here**: `git diff --stat 0b6bb78 5f9a192` lists test files, `docs/userguide.md` and the ledger, and no production file), and all three contain `a8acf15` (the `takeBack` Warn) and `0b6bb78` (`go mod verify`), which are older than the first of them.
- The ledger's W5-T1 gives "1,987 of 2,262 shipper-kill attempts"; the topology report has the same figures, and its 275 shipper kills are a different run.

## Harness fixes (L3b-1 to L3b-8)

Two test-only commits on `w7-audit`: `034ef02` (all eight findings) and `2e44ec0` (scenario 12, after the fix-skeptic's finding). They touch `live/live_test.go` and `live/edgewriter/main.go` only; no production file. The tier has 12 subtests now (11 at 5f9a192). Labels: **verified** = run by the fixer, the fix-skeptic or the audit session, with the output seen.

| Finding | Outcome | Evidence |
|---|---|---|
| L3b-1 spent token | **FIXED-VERIFIED** | Scenario 1 redeems each spent token again and requires 403 `enrol_refused`, no key file, `enrol list` unchanged. Mutant M01c fails scenario 1 (`live_test.go:782`); unmutated passes |
| L3b-2 unreached batch dropped by the client | **FIXED-VERIFIED** | M02b fails scenario 2 (`converge` now fails on the shipper's own "repair a loss" lines in `ship.log`) and scenario 6 (4 of 4: no `retrying` line within 15 s; scenario 6 now cuts a shipper in its send loop for 35 s, past the 30 s request timeout). Unmutated scenario 6 alone: 5 of 5. Assumption: the `retrying` line is rate-limited to one a minute per shipper process; it held in every unmutated run, which is inferred to continue |
| L3b-3 ack before Sync | **FIXED-UNPROVEN** | `steady()` waits for an ack from the same shipper process before the fault in scenarios 2, 3 and 6. M02a now fails scenario 2 alone in 9 of 10 runs (the fixer saw 3 of 3); one run survived. Scenario 3 kills it every time seen. The tier as a whole kills it; scenario 2 alone does not every time |
| L3b-4 one-sided bound | **FIXED-VERIFIED** | Scenario 8 asserts 120 to 128 open connections. M08 (no bound) and M08b (bound 8) both fail; unmutated 7 of 7 pass (127 or 128 open) |
| L3b-5 payloads do not carry the scenario | **PARTIAL: attribution only** | The payload now names the scenario (`run host gen scn n ts`, no wire or product change); failures say which scenario wrote the record; scenarios 2, 4 and 6 require at least 300 records written under their fault at the relay; scenario 3 requires 3 of its 4 kills to land. No mutant fails because of these (inferred from the code and the runs: `converge` already compared every record, so they detect nothing new) |
| L3b-6 scenario 7 alone | **FIXED-VERIFIED** | Passes alone 2 of 2; compares the relay's stream ids with the edges'; M07a2 and M07b still fail it (`:952`, `:957`) |
| L3b-7 no revocation scenario | **FIXED-VERIFIED after a second commit** | New scenario 12 revokes edge-0 while its shipper runs: 401 on read and append over old and new connections, the relay's mark for edge-0 stops while its edge keeps writing, the other edges keep shipping, a new token restores it with nothing lost. M12b (global memo of authenticated keys) fails it. The fix-skeptic found M12c (a connection stays authenticated after its first accepted request) survived 4 of 4, because the stale client was dialled after the revocation, not before. `2e44ec0` moves the dial and a first request before the revoke; unmutated passes 2 of 2 and M12c now fails at `:1285` 2 of 2. M12 (revoke deletes nothing) is killed only at the `enrol revoke` command: a weak kill, not a test of the relay |
| L3b-8 a filter selecting nothing | **FIXED-VERIFIED** (it was the `-run` filter) | An unselected scenario is logged as skipped, not as a pass; `-run '^TestLive$/^nosuch$'` exits 1 "no scenario ran"; `-run TestNoSuch` with `QUILL_RELAY_LIVE_NODES` set exits 1; unset, and with `-list`, behaviour is unchanged |

Tier runtime at 3 edges, unmutated: 105, 125, 128, 129 s in the fixer's four runs; 162, 177, 198 s in the fix-skeptic's three runs under load; about 106 s before. All 12 subtests passed in every full run (7 full runs). Gate: the first run of `hack/gate.sh` failed on `client/crash_test.go` `TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` ("only 351 records in 125 kills") with the machine's load average at 42 to 56; that package passed alone under `-race` and the gate passed on the rerun (not on the final tree: `2e44ec0` changes only `live/live_test.go`, which `go vet ./live/` and `gofmt` accept).

Not explained: under M02b scenario 6 still ends contiguous and complete (why the dropped batch left no hole was not found; the missing `retrying` line is the only deterministic signal). The shippers on the tier's bind mount still restart often on `quill: not a log: ... has no quill.tail` (T1 above), which is why edge-0's shipper cannot serve as the long-lived connection in scenario 12. The added waits (`steady()` up to 60 s per edge, 30 s per edge at each step start, the partition cut held 35 s) are new preconditions, not loosened bounds; the fix-skeptic found nothing removed or loosened.

**The final tree, `3fdcb60` plus the follow-up below (2026-12-03), verified by the audit session:**
- **Gates.** macOS: `hack/gate.sh` (FUZZTIME=20s) failed twice on the full run (`client` `TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` "only 346, 371, 325 records in 125 kills"; then also `TestAProducerSendsAHalvedBatchAtOnceAfterATimeout`, "two halvings took 6.7 s") while the machine's load average was 45 to 60 from other applications (Signal, Teams, a browser, an editor at about 100% CPU each, none started by the audit), and passed with `GOFLAGS=-p=2` ("OK: gate green"). Linux (host A, 2 vCPU, ext4, `git archive 3fdcb60`): "OK: gate green" in 1,143 s, no failure, every step run including staticcheck, deadcode and 29 fuzz targets. The kill test is load-sensitive (ledger W7-X1).
- **Live tier at 8 edges, 12 scenarios**: 12 of 12 passed on the third run, 983 s, at a load average of 150 to 360. The first two runs failed for two defects of this record's own fixes, both found only at 8 edges and fixed in the follow-up commit: (1) the L3b-1 check redeems every spent token from one address, and the relay's limit of 5 enrolment attempts a minute from one address answers the sixth with 429 before it looks at the token, so with more than four edges the check now waits for the next minute as the answer says and asks again; (2) the L3b-4 floor on the connection flood (open connections at least three quarters of the bound, loosened from the bound less 8 after 116 were seen) failed with 116 then 56 open, because on an overloaded machine the 1,100 dials took over 6 s and the relay's `header_timeout` (10 s) had closed the silent connections that were opened first; the floor is now checked only when the flood took 6 s or less and the log says when it was skipped. It was skipped in the passing 8-edge run (the flood took 6.3 s, 86 open). At 3 edges the flood took under 6 s and 127 were open (2 runs), and mutant M08b (a bound of 8) still fails there ("only 7 idle connections ... fewer than the 128"). The unmutated 3-edge full tier was last run in full on `a352556` (3 of 3 and 4 of 4 runs; see above).
- Both defects show that a harness assertion written at 3 edges can encode a limit that 8 edges exceeds: the tier's 3-edge runs are the gate's rule (decision 84), and the 8-edge run is not part of it.
