# Audit records

This directory holds the records of the audit sequence that quill-relay has been through, and will hold the records of the rest of the
stage 2 audit (waves W3 to W7): what each pass looked at, every candidate finding with the arguments for and against it, what was fixed, what
was held back for the owner, and what was not run. The records are point-in-time documents. Each says which tree it examined and is
not updated when the code moves on, except where a later pass added a dated note to a finding it resolved. A record that names
another file by its path (for example `docs/audits/reference/benchmark-baselines.md`) names it where it is now, not where the file
was when the record was written (the directory was flat until the stage 2 audit's first wave). The files under
[reference/](reference/) are the ones the code and the other documents cite, so they are the ones to keep current.

The one-page outcome of the whole sequence, `summary.md`, is written after the last wave of the stage 2 audit; it does not exist yet.
[release-v0.2.0.md](release-v0.2.0.md) holds the release notes and the record of the release procedure; [release-v0.2.0-changes.md](release-v0.2.0-changes.md) is a different document: what changed in the code, the documents and the audit records between `v0.1.5` and `v0.2.0`, in tables.

## Layout

```
README.md                    this file
release-v0.2.0-changes.md    what changed from v0.1.5 to v0.2.0, by kind, commit type and theme
release-v0.2.0.md            the release notes and record for v0.2.0 (changes since v0.1.0, migration steps, gates, publish steps, public-flip state)
reference/                   what the code and the other documents cite: benchmark baselines, test ledger, TLS exceptions,
                             what the tests cannot show, format compatibility (every artifact whose bytes outlive the process or
                             cross a version boundary, the skew experiments and the `hack/skew.sh` harness), the threat model
                             (assets, adversaries, trust boundaries with the line that enforces each, what each lens found clean),
                             and linux-run/ (the load driver's source and the reconstructed fsync probe). The harness inventory is section 13 of
                             passes/test-benchmark-hardening.md
passes/                      one record per audit pass, in the order below; the latest is test-benchmark-hardening.md (L2, wave W4
                             part 2: 89 items, 23 fix commits) after verification-optimization.md (L1, wave W4 part 1: 54 items,
                             23 fix commits) and silent-degradation.md (pass A5, wave W3:
                             the ledger of 136 driven states, 31 items, 8 fixes at the audit and 15 commits after the owner's answers)
decisions/                   the ledger of items held for the owner, with an index
```

## The passes, in the order they ran

| Pass | What it examined | Dates | Record |
|---|---|---|---|
| First pass (A1, round 1) | Adversarial audit, in four lenses (simplify, dedup, correctness and security, docs), of the tree `f235ae5`. `audit-findings.md` is the synthesis; `audit-followups.md` says what was left open and records the first Linux run | 2026-11-14 to 15 | [passes/a1-round1/](passes/a1-round1/) |
| Second and third pass (A1, rounds 2 and 3) | The code the first pass did not read, after `v0.1.1`; then the enrolment command and the producer; the owner's decisions on both; ten more fuzz targets; what is open on purpose. One record covers both passes, and it is not split | 2026-11-15 to 16 | [passes/a1-rounds-2-and-3/audit-second-pass.md](passes/a1-rounds-2-and-3/audit-second-pass.md) |
| Live integration | The live tier (`live/`): a relay and several edge hosts as containers, with kills, a partition and a flood; what it proves and what it does not reach | 2026-11-13 | [passes/live-integration.md](passes/live-integration.md) |
| Stage 2, wave W1 (A1 round 4, with A2's four dimensions) | The fourth round of the A1 audit on `9be05ef` (`v0.1.5-1`); 30 fixes landed and the gate ran on `254e6d5`; the owner answered every held item on 2026-11-17 | 2026-11-17 | [passes/a1-round4/](passes/a1-round4/), synthesis in [a1-round4-findings.md](passes/a1-round4/a1-round4-findings.md) |
| Stage 2, wave W1 (A4) | The supply-chain pass: module graph and toolchain, build and release, CI, public-release hygiene; 7 candidates, 3 fixes made by the pass | 2026-11-17 | [passes/supply-chain.md](passes/supply-chain.md) |
| Stage 2, wave W1 (layout) | Moving this record to the layout described above; no code is examined | 2026-11 | this directory |
| Stage 2, wave W2 (A6) | Format compatibility: the inventory of every stored and wire artifact, the mutations of its pins, and the skew run between `v0.1.0` and the tree at `b171f8f` in both directions; 20 candidates, 10 fixed, 6 held for the owner, 2 open after a rejected fix, 2 refuted; the harness `hack/skew.sh` | 2026-11-18 | [passes/a6-format-compatibility.md](passes/a6-format-compatibility.md), with the ledger and the experiments in [reference/format-compatibility.md](reference/format-compatibility.md) |
| Stage 2, wave W2 (A3) | The threat model, and six lenses against it (a peer with no enrolled key, an enrolled principal twice over, the relay's file system and the operator's tools, a hostile relay, record bytes crossing into output) on the tree at `b171f8f`; 17 items, 15 new and all CONFIRMED, 6 fixed, 9 held for the owner, 2 classed prior; gate green on `0ae637f` | 2026-11-18 | [passes/a3-threat-model.md](passes/a3-threat-model.md), with the model in [reference/threat-model.md](reference/threat-model.md) |
| Stage 2, wave W3 (A5) | Silent degradation: 57 guarantees enumerated blind in 6 groups, 21 degraded states driven by six lenses (a ledger of 136 rows: 63 OK, 46 log-only, 27 none), on the tree at `cf85790`; 31 items, 27 new (23 CONFIRMED, 1 PLAUSIBLE, 3 REFUTED) and 4 classed prior; 8 fixed by the wave, then, on the owner's answers of 2026-11-24 (the recommended answer of all 16 entries), 14 more fixed in 15 commits (A5-2 on a third attempt), and 2 not applied (A5-26, fix rejected; A5-12, hold) and open for the owner (as of `54c8518`; on 2026-11-30 A5-26 was applied in `decd27c` and A5-12 in part in `5d8b7ea` and `cc86082`, open for two parts: see the paragraph on the wave W3 counts below); macOS gate green on `8d151f1`, and again on `3dfa15d`, and again on `54c8518`, with the Linux gate green on `54c8518` too (the Linux run in two parts, see section 11.8 of the record) | 2026-11-23 and 2026-11-24 | [passes/silent-degradation.md](passes/silent-degradation.md), the held items in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) ("Wave 3 (A5)") |
| Stage 2, wave W4 part 1 (L1) | **L1 only: L2 (the coverage ledger, mutation, the invariants and the fuzz inventory) is the second part of wave W4 and is the next row.** Verification and optimisation on the tree at `02d957f`: the suite (race, `-count=5`, `GOMAXPROCS` 1 and 8) and the three known timing-sensitive tests repeated alone, coverage, six-run benchmarks on macOS and on a 2-vCPU Linux virtual machine against the baselines (no regression on either), a three-minute run of all 18 fuzz targets (no crasher), two optimisation lenses, three comment lenses and a dead-code and debt lens; 54 items from 56 candidates, 52 new (42 CONFIRMED, 9 PLAUSIBLE, 1 REFUTED) and 2 classed prior; 41 fixed in 23 commits on the way to `e668467` (30 FIXED-VERIFIED, 11 FIXED-UNPROVEN), 6 held for the owner (answered 2026-11-28: 4 applied, 1 closed as not applied, 1 accepted with the relay unchanged), 2 fixes rejected, 2 confirmed and not finished, 1 refuted, 2 prior held; macOS gate green on `e668467` | 2026-11-25 | [passes/verification-optimization.md](passes/verification-optimization.md), the held items in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) ("Wave 4 (L1)") |
| Stage 2, wave W4 part 2 (L2) | Test, benchmark and hardening on the tree at `bd4fadf`: the coverage ledger on macOS and Linux (87.75% merged on both, the two profiles differing by one timing block each way), the fuzz inventory (23 targets, not 18; eight written and run, three minutes each, no crasher in the relay's code), every row of the limits table attacked (all held; one stated figure, 1 GiB for 256 bodies, false), five isolation invariants (a to e: c, d and the revocation of new requests held; a held but for a shared source address; b held as "blocks" and not as "keeps its throughput"; e not held for a request already in flight) and a mutation run of 688 mutants in eight lenses (71.7% killed before any fix; 604 killed, 87.8%, after the re-kill of the survivors on `29278e1`); 89 items from 110 candidates, 86 new (74 CONFIRMED, 10 PLAUSIBLE, 2 REFUTED) and 3 classed prior; 68 fixed in 23 commits on the way to `29278e1` (67 FIXED-VERIFIED, 1 FIXED-UNPROVEN; **test-only fixes batched per package, up to six items a commit, a deliberate departure from one commit per finding**), 5 held for the owner (L2-45, L2-50, L2-52, L2-57, L2-75: answered 2026-11-28 and all applied), 11 open test gaps (two units rejected twice by their fix-skeptic and discarded; 10 landed afterwards, L2-58 in part: section 18 of the record), 2 refuted and 3 prior; 8 more candidates of the fuzz re-run (one a bug, L2F-1) were not triaged (L2F-2 was then fixed in `e8fd842`); macOS gate green on `29278e1` on its second run (the first was red on L2F-2, a defect of a fuzz target that L2 added); the Linux and macOS gates green on the final tree `e8fd842` on their first runs (section 17) *(as of 2026-11-30, section 20 of the record: every open test gap, fuzz candidate and held entry named here has been closed, landed or decided, L2-93 was applied, and the tree has 29 fuzz targets, not 23)* | 2026-11-25 to 2026-11-27 | [passes/test-benchmark-hardening.md](passes/test-benchmark-hardening.md), the held items in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) ("Wave 4 (L2)") |

The counts in the two wave W2 rows are as of the audit. The owner answered every held item of wave W2 on 2026-11-18 and all were applied; the commits and
the fix-skeptics' outcomes are in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md).

The counts in the wave W3 row are as of the audit, of the fixes that followed it and of the owner's answers: 8 items were fixed, one commit each, on the way to `8d151f1`;
the 16 entries of the "Wave 3 (A5)" section of the same ledger (15 held items and one whose fix was rejected) were answered on 2026-11-24, the owner taking the
recommended answer of each, and 14 of them are applied in 15 commits (A5-17 in two) on the way to `54c8518`, A5-2 being the last, on a third attempt; A5-12 and A5-26 were not applied and stayed open for
the owner (on 2026-11-30 A5-26 was applied in `decd27c` and A5-12 in part in `5d8b7ea` and `cc86082`; A5-12 stayed open for two parts, which need an owner's number and a design; later that day the owner took the recommended answer on both: no elapsed-time Warn and no count of clients behind, so the entry is closed as applied in part). The record's section 11, "After the owner's answers", holds the commits, the fix-skeptics' outcomes, what each added to the exported API and to the log
forms, the skew harness result and the macOS gate and extras on `3dfa15d` (on `54c8518`, the last code commit, the full macOS gate and the Linux gate were run afterwards and are green). The Linux gate was not run on `3dfa15d` on its own: the run on `54c8518`, which contains it, stands for it.

The counts in the wave W4 part 1 row are as of `e668467`: every measurement in the record is of `02d957f`, before the 23 fix commits, and the gate is of `e668467`. The 41 fixed items include 11 whose fix-skeptic said FIXED-UNPROVEN (the network crash test's port, and the ten comment fixes in `server`, two of which are only partly closed because the rest is a struct tag or a string); the record's section 7.3 lists what the fixes left open, and the ledger's wave 4 section lists the six held items and the four open ones that need no owner answer.

The counts in the wave W4 part 2 row are as of `29278e1`: every measurement in the record is of `bd4fadf`, before the 23 fix commits, except the re-run of the fuzz inventory and the re-kill of the mutation survivors, which are of `29278e1`, and the gate, which is of `29278e1` too (green on its second run). The 68 fixed items include 1 whose fix-skeptic said FIXED-UNPROVEN (L2-12, the append body held once: no quiet-machine benchmark); the record's section 11.3 lists what the fixes left open, and the ledger's wave 4 (L2) section lists the five held items and the open ones that need no owner answer. L1 and L2 are two records: the L2 record does not restate L1's measurements.

The counts in the two wave W4 rows are as of the audit and of the fixes that followed it; the owner's answers of 2026-11-28 came after. On that day the owner took the recommended answer of all 11 held entries (6 of L1, 5 of L2): 9 were applied in 10 commits, L1-18 was closed as not applied and L1-20 was accepted with the relay unchanged (the request to quill it recommends is not yet filed). Ten of L2's 11 open test gaps were landed and L2-58 in part, and four ids were added after the record (L2-90 to L2-92, test gaps; L2-93, a held entry). The L2 record's section 18, "After the record: the owner's answers and the fixes that landed", holds the table; the ledger's "Wave 4 (L1)" and "Wave 4 (L2)" sections hold the answers. On 2026-11-30 the owner took the recommendations for every item then open, and 14 commits followed (`f2e0ef1` to `494e190`): L2-93 was applied, L1-10 landed (three rounds), L1-54 was closed as not done, by decision, the open test gaps and the fuzz candidates of the L2 record were landed or decided (L2F-1 fixed; L2F-3 to L2F-7 as fuzz targets; L2F-8 no seam), L2-94 and L2-95 were found and landed, and A5-12 and A5-26 were applied (A5-12 in part). The L2 record's section 20 holds the table, the new counts and what no skeptic re-verified; the decisions the owner should still make are at the end of the ledger's "Wave 4 (L2)" section.

The stage 2 audit is run in waves by [docs/design/audit-prompt.md](../design/audit-prompt.md); waves W1 and W2 have run, and pass A5 of wave W3 has, with its fixes applied after the owner's answers; of wave W4 both parts have run (lens L1, then lens L2), and their held items (6 of L1, 5 of L2) were answered by the owner on 2026-11-28 (the recommended answer of each), with the fixes applied or the item closed as the ledger says; the one entry the closeout added, L2-93, was answered and applied on 2026-11-30 (see the paragraph on the wave W4 counts above), and the one entry still open is A5-12, for two parts. The ledger of held
items for stage 2 is [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) (see [decisions/](decisions/)).

Standing references: [benchmark baselines](reference/benchmark-baselines.md), [test ledger](reference/test-ledger.md),
[TLS exceptions](reference/tls-exceptions.md), [what the tests cannot show](reference/untestable-without-x.md),
[format compatibility](reference/format-compatibility.md), the [threat model](reference/threat-model.md), the [load driver's source](reference/linux-run/qrdrive.go.txt) and the [fsync probe's reconstructed source](reference/linux-run/fsyncprobe.go.txt).

## Finding ids

Every candidate has an id made of the pass and a number (`F25`, `S1`, and `A3-7`, `L3b-2` in the stage 2 audit). Other records cite
an id as text, not as a link. To find everything about one finding:

```
grep -rn 'F25' docs/audits docs/design
```

The numbered decisions the records cite ("decision 82") are a different list: [docs/design/decisions.md](../design/decisions.md).

## Labels

Statements in the records carry one of three labels: **verified** (run, or the exact lines read), **reported** (a named source says
it) and **inferred** (constructed, with what it rests on). Findings carry a skeptic's verdict (CONFIRMED, PLAUSIBLE, REFUTED); the
default verdict is refuted.
