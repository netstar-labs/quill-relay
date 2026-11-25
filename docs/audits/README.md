# Audit records

This directory holds the records of the audit sequence that quill-relay has been through, and will hold the records of the rest of the
stage 2 audit (waves W3 to W7): what each pass looked at, every candidate finding with the arguments for and against it, what was fixed, what
was held back for the owner, and what was not run. The records are point-in-time documents. Each says which tree it examined and is
not updated when the code moves on, except where a later pass added a dated note to a finding it resolved. A record that names
another file by its path (for example `docs/audits/reference/benchmark-baselines.md`) names it where it is now, not where the file
was when the record was written (the directory was flat until the stage 2 audit's first wave). The files under
[reference/](reference/) are the ones the code and the other documents cite, so they are the ones to keep current.

The one-page outcome of the whole sequence, `summary.md`, is written after the last wave of the stage 2 audit; it does not exist yet.

## Layout

```
README.md                    this file
reference/                   what the code and the other documents cite: benchmark baselines, test ledger, TLS exceptions,
                             what the tests cannot show, format compatibility (every artifact whose bytes outlive the process or
                             cross a version boundary, the skew experiments and the `hack/skew.sh` harness), the threat model
                             (assets, adversaries, trust boundaries with the line that enforces each, what each lens found clean),
                             and linux-run/ (the load driver's source). The harness inventory joins them in a later wave
passes/                      one record per audit pass, in the order below; the latest is silent-degradation.md (pass A5, wave W3:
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
| Stage 2, wave W3 (A5) | Silent degradation: 57 guarantees enumerated blind in 6 groups, 21 degraded states driven by six lenses (a ledger of 136 rows: 63 OK, 46 log-only, 27 none), on the tree at `cf85790`; 31 items, 27 new (23 CONFIRMED, 1 PLAUSIBLE, 3 REFUTED) and 4 classed prior; 8 fixed by the wave, then, on the owner's answers of 2026-11-24 (the recommended answer of all 16 entries), 14 more fixed in 15 commits (A5-2 on a third attempt), and 2 not applied (A5-26, fix rejected; A5-12, hold) and open for the owner; macOS gate green on `8d151f1`, and again on `3dfa15d`, with only a partial gate on `54c8518` (the Linux gate for `3dfa15d` is run by the driving session after the record, and the full gate and the Linux gate on `54c8518` after its second amendment) | 2026-11-23 and 2026-11-24 | [passes/silent-degradation.md](passes/silent-degradation.md), the held items in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) ("Wave 3 (A5)") |

The counts in the two wave W2 rows are as of the audit. The owner answered every held item of wave W2 on 2026-11-18 and all were applied; the commits and
the fix-skeptics' outcomes are in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md).

The counts in the wave W3 row are as of the audit, of the fixes that followed it and of the owner's answers: 8 items were fixed, one commit each, on the way to `8d151f1`;
the 16 entries of the "Wave 3 (A5)" section of the same ledger (15 held items and one whose fix was rejected) were answered on 2026-11-24, the owner taking the
recommended answer of each, and 14 of them are applied in 15 commits (A5-17 in two) on the way to `54c8518`, A5-2 being the last, on a third attempt; A5-12 and A5-26 are not applied and stay open for
the owner. The record's section 11, "After the owner's answers", holds the commits, the fix-skeptics' outcomes, what each added to the exported API and to the log
forms, the skew harness result and the macOS gate and extras on `3dfa15d` (on `54c8518` only its fix-skeptic's partial gate). The Linux gate for `3dfa15d`, and the full and Linux gates for `54c8518`, are run by the driving session after that record is committed and are not in it.

The stage 2 audit is run in waves by [docs/design/audit-prompt.md](../design/audit-prompt.md); waves W1 and W2 have run, and pass A5 of wave W3 has, with its fixes applied after the owner's answers. The ledger of held
items for stage 2 is [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md) (see [decisions/](decisions/)).

Standing references: [benchmark baselines](reference/benchmark-baselines.md), [test ledger](reference/test-ledger.md),
[TLS exceptions](reference/tls-exceptions.md), [what the tests cannot show](reference/untestable-without-x.md),
[format compatibility](reference/format-compatibility.md), the [threat model](reference/threat-model.md), and the [load driver's source](reference/linux-run/qrdrive.go.txt).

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
