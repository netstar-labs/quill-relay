# What changed from v0.1.5 to v0.2.0

A point-in-time overview, written on 2026-12-02 for the tag `v0.2.0` (on `501588f`; this file has been corrected since, so the text in the tag differs). It is not
`summary.md`, the audit's own one-page outcome that `docs/design/audit-prompt.md` asks for (written after this file, on 2026-12-03). The counts are
from `git diff v0.1.5 v0.2.0` and `git log v0.1.5..v0.2.0`: **240 commits, 281 files, +42,986 / -1,350 lines.** The theme labels and the
format-compatibility row come from commit subjects and the changes table of `docs/protocol.md`, not from a reading of every diff.

## By kind of change

Files are classed by path: a `_test.go` file is a test, anything under `docs/audits/` is an audit record.

| Group | Files | Lines (+/-) | What it is |
|---|---|---|---|
| Go tests | 182 (mostly new) | +21,410 / -401 | Gap tests (client, server, ship, cmd), 29 fuzz targets at HEAD, hostile-peer and exit-status tests, a release-build test, shared helpers in `internal/keystest` |
| Go code | 41 | +4,499 / -567 | Fixes from the audit, 5 perf changes, 3 features, 6 refactors |
| Audit records | 34 | +12,396 / -148 | The owner-decisions ledger (68 entries, all answered), the pass records, benchmark baselines, the rejected-jitter patch kept as a reference |
| Licence and policy files | 4 | +333 / -0 | `LICENSE`, `THIRD-PARTY-NOTICES`, `SECURITY.md`, `CONTRIBUTING.md` |
| Hack tooling | 3 | +2,914 / -4 | `hack/skew.sh` (21 experiments, old against new), its `hack/skewprobe` helper, and the gate script |
| Design documents | 6 | +585 / -64 | 35 rows of `docs/design/decisions.md` added or amended (among them 11, 14, 31, 39, 50, 51, 52, 87), `scope.md`, `architecture.md`, `review.md` |
| User and protocol documents | 7 | +798 / -151 | `docs/protocol.md` and its changes table, the user guide, the regenerated `docs/reference.md` |
| CI and build | 4 | about +50 | govulncheck on every shipped target, the issue-link check skipped for dependabot, `build/mktar`, the release test |

## By commit type

| Type | Commits |
|---|---|
| fix | 88 |
| docs | 90 |
| test | 47 |
| refactor | 6 |
| perf | 5 |
| feat | 3 |
| ci | 1 |

## By theme

| Area | Change |
|---|---|
| Fixes | Seven audit areas: A1 (code review rounds), A3 (limits and rate bounds), A4 (supply chain and hygiene), A5 (silent degradation: failures show in logs and `Stat`), A6 (format and version compatibility), L1 (verification and optimisation), L2 (test, benchmark and hardening) |
| Features | A stalled fsync shows in `Stat` and the dump, and a refusal names its topic (A5-26); `quill-ship` has a version, a `version` verb and a version on its first run line (A4-3); `hack/skew.sh` (A6) |
| Performance | An append body held once and sized from its declared length; a scan instead of a read in the start-up rebuild; the envelope buffer sized once per batch; read answers grown by doubling; a principal's least recently used stream cached across calls. Not applied: the wait-only call (about 10% of process CPU on the Linux A/B), which waits on a quill release; the request is filed with quill (issue 2 of `netstar-labs/quill`) |
| Refactor | Dead guards and unreachable branches removed, duplicate helpers shared, test-only helpers moved into test files |
| Wire and format | One on-disk change after v0.1.5: checkpoint version 2 adds `last_used` to each stream, and version 1 files are still read. Optional members, each omitted when false or zero, were added to `GET …/stat` and `GET …/consumers` (the A5 items of 2026-11-24), and an enrolment token's `addr` accepts a bracketed host only if it is IPv6 (2026-11-30). 503 `consumers_full` and 408 `request_timeout` are not new here: both were in v0.1.5. The wire version (1) and envelope version (1) are unchanged. All of this is read from the changes table of `docs/protocol.md` and checked against `git merge-base --is-ancestor` for the two status codes |
| Decisions | The owner took the recommended answer on all 68 ledger entries. A4-7 (the four attribution commits) is recorded as accept, no rewrite: the recommendation left it open, and the choice recorded is accept. The name-screen list is still the owner's |

## What was and was not checked

- **Run:** `hack/skew.sh v0.1.5 HEAD` (21 experiments, no divergence beyond the allow-list) and `go test -race -count=3 ./...` on Linux at
  `43cca7f`; the race run on macOS at `82ec74b`; the full gate (29 fuzz targets at 20 s) on the tree of `efae2c5`, on macOS only. The
  logs are not in the repository; the pass record `passes/test-benchmark-hardening.md`, section 21, carries what they said.
- **Not run:** the Linux gate for `efae2c5`; the fuzz gate since that commit (nothing in Go changed after it).
- **Not checked:** all 88 fixes individually (the skew harness is the cross-version check); how many fuzz targets existed at `v0.1.5`; the
  sizing and benchmark figures in the documents, whose sources are the audit records.
- **Documents against code:** three skeptics read the user guide, protocol, reference and design documents against the code (about 830
  claims); no wrong byte layout, status code, error code, header, member, limit or default was found; the stale text they found was
  corrected in `efae2c5`. The two commits that recorded the Linux results were re-read by skeptics three times, and the wording faults they
  found were corrected in `17239f8`, `9a57369` and `49e34a5`.
