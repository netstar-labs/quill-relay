# The stage 2 audit in one page

Written 2026-12-03 on the branch `w7-audit` (not pushed), after waves W1 to W7 had run. Labels as in the [README](README.md): **verified** (run, or the exact lines read), **reported** (a named source says it), **inferred** (constructed, with what it rests on). Every claim here is backed by a record linked below; this page adds none.

## What is public, and what is not
`v0.2.0` (tag on `501588f`, immutable) is released and its code is the code that was gated: the Linux gate was green on `90ec52d`, the macOS gate on `efae2c5`, and two string literals and no other Go, build or CI file differ between those and the tag (**verified** by the completeness critic with `git diff`). The 240 commits since `v0.1.5` hold 88 fixes, 5 performance changes and 3 features; the owner answered all 68 entries of the held-items ledger for waves W1 to W4 ([release-v0.2.0-changes.md](release-v0.2.0-changes.md), [decisions/](decisions/)). Waves W5 to W7 ran **after** the tag; what they changed is on `w7-audit` only.

## What the audit found, by wave
| Waves | Passes | Records |
|---|---|---|
| W1 | A1 round 4 and A4 supply chain | [passes/a1-round4/](passes/a1-round4/), [passes/supply-chain.md](passes/supply-chain.md) |
| W2 | A6 format compatibility, A3 threat model | [passes/a6-format-compatibility.md](passes/a6-format-compatibility.md), [passes/a3-threat-model.md](passes/a3-threat-model.md) |
| W3 | A5 silent degradation (136 driven states) | [passes/silent-degradation.md](passes/silent-degradation.md) |
| W4 | L1 verification and optimisation, L2 test, benchmark and hardening (mutation: 688 mutants, 87.8% killed after the fixes) | [passes/verification-optimization.md](passes/verification-optimization.md), [passes/test-benchmark-hardening.md](passes/test-benchmark-hardening.md) |
| W5 | The live tier, topology, network, real hosts, clean room | [passes/live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md) |
| W6 | A7 gap audit | [passes/a7-gap-audit.md](passes/a7-gap-audit.md) |
| W7 | Diff-scoped A1, A4 refresh, the completeness critic | [passes/a1-diff-scoped.md](passes/a1-diff-scoped.md), [passes/supply-chain.md](passes/supply-chain.md) |

**The guarantees held.** In every live run of W5 (200 relay kills, 275 shipper kills, 22 reachability faults, about 90 cuts mid-request or mid-answer, 14 restarts with up to 56 edges, a full disk with and without a crash, key rotation, revocation, clock steps, restarts under traffic on a real Linux disk) no acknowledged record was missing, none was stored twice, and none came out of order (**verified**, counts in the record). The published `v0.2.0` archive passed the guide's full cycle in two clean Linux containers with no Go toolchain (linux/arm64 only).

**What it found that matters.** Held for the owner, with a recommended answer each, in the [ledger](decisions/stage2-owner-decisions.md) (19 open rows): a relay 408 is retried at the same batch size so a link too slow for `read_timeout` never succeeds (W5-N1, medium); `tail -consumer` ignores its first SIGTERM until the fetched batch is committed (W5-N2); a cut upload is logged as a client error (W5-N3); `quill-ship run` exits 1 instead of waiting for the edge log (W5-S1); a bindings-lock timeout answers 500 where 503 `busy` is meant (A1d-S2); the stat routes wait through a stalled disk (A1d-S3); one stalled topic stops every topic's checkpoint (A1d-S1). Fixed on the branch: a Warn when the edge deleted records before they were shipped (`a8acf15`), `go mod verify` in the release script (`0b6bb78`), tests for seven documented defaults, a revocation scenario and the closing of eight findings in the live tier, and the guide's gaps (rotation shares the per-address enrolment limit, `keygen` needs its directory, `quill-ship` and `tail -consumer` behaviour).

## What the audit did not reach
- **Decision 19's 100 principals and 30,000 records/s**: 58 principals with traffic and about 2,100 records/s were the most this machine held (the container runtime stopped at the 92nd container).
- **Kernel delay and loss shaping, socket kills, a second real host, a power cut** ([reference/untestable-without-x.md](reference/untestable-without-x.md)); the topology and network harnesses are in the audit's scratch directory, not in the repository.
- **Platforms**: the released linux/amd64 and darwin/amd64 archives were not run; container runs were linux/arm64.
- **Review depth**: 22 of 28 A1d candidates and V2 to V8 and V10 of the gap audit have no skeptic verdict file; the live tier's scenario 2 alone still survives one mutant in about ten runs (L3b-3, FIXED-UNPROVEN); three client tests and one skew experiment flake under load (ledger entry W7-X1).
- Not the audit's to answer: the owner's name-screen list, the `require-review` ruleset, a power cut.

## What `v0.2.1` must contain, and the condition
The shipped-code changes already on the branch (`ship/ship.go`, `build/quill-relay`, comment edits), the held code items the owner takes (W5-N1 and W5-N2 recommended), and a release-notes document (none exists yet). **State of the branch's checks (2026-12-03):** the gate is green on `3fdcb60` on Linux (host A) and on macOS (after two red runs on a machine overloaded by other applications; the kill test is load-sensitive, ledger W7-X1), and the 12-scenario live tier passed at 8 edges (after two red runs that exposed two defects of the harness's own fixes, since fixed); the details are at the end of [live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md). The full 3-edge run on the final harness commit `d171678` passed 12 of 12 in 136 s. **Condition before the owner reviews the branch:** the owner's answers on the 19 open rows; the gate was run on `3fdcb60`, and `d171678` changes only `live/live_test.go` and documents. Do not move or re-cut `v0.2.0`.
