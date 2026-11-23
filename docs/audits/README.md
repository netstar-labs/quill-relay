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
passes/                      one record per audit pass, in the order below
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

The counts in the two wave W2 rows are as of the audit. The owner answered every held item of wave W2 on 2026-11-18 and all were applied; the commits and
the fix-skeptics' outcomes are in [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md).

The stage 2 audit is run in waves by [docs/design/audit-prompt.md](../design/audit-prompt.md); waves W1 and W2 have run. The ledger of held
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
