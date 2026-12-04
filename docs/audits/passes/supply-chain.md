# quill-relay audit: the supply-chain pass (A4, stage 2, wave 1)

*A point-in-time record. It examines the tree at `254e6d5`, which is `v0.1.5` (`3f76fc3`) plus documentation commits, the
three fixes this pass made (below) and the move of the audit record to its present layout. The lens read the tree at
`9be05ef` (`v0.1.5-1`), before those fixes; line numbers below are those of `254e6d5`, re-read for this record, and where a
finding's grounds are quoted at `9be05ef` they are marked so. The records of the earlier audit passes are in
[a1-round1/](a1-round1/) and [a1-rounds-2-and-3/](a1-rounds-2-and-3/). Labels: **verified** (run, or the exact lines read),
**reported** (a document or an auditor's run says it; named), **inferred** (constructed; from what is said).*

The pass is the house A4 pass of [docs/design/audit-prompt.md](../../design/audit-prompt.md), report-only in its lens: one
lens, four parts (module graph and toolchain; build and release; CI; public-release hygiene). It filed seven candidates. Each
had two skeptics (one told to refute, one to check the documents against the code); where they split on the verdict, an
arbiter ruled. Three were fixed (A4-1, A4-2, A4-5), one is held for the owner (A4-3), one is recorded only (A4-7), two were
refuted (A4-4, A4-6). Every one has class `new`: **no prior-fixed, prior-refuted or prior-deliberate item matched** (nothing
in the earlier passes' records covered the build script, the CI workflows or the history trailers).

## Outcome

| Id | Kind | Severity | Final | Disposition |
|---|---|---|---|---|
| A4-1 | supply-chain | low | confirmed | fixed, `d76daac`, fix-skeptic FIXED-VERIFIED |
| A4-2 | hygiene | low | confirmed | fixed, `89c5c2d`, fix-skeptic FIXED-VERIFIED |
| A4-3 | hygiene | low | confirmed | held for the owner (it changes a command's surface) |
| A4-4 | hygiene | low as filed; info per arbiter | refuted by arbiter | recorded; see the note on what the arbiter could not read |
| A4-5 | hygiene | low | confirmed | fixed, `afe7f3c`, fix-skeptic FIXED-VERIFIED |
| A4-6 | supply-chain | info | refuted by arbiter | recorded; becomes the public-flip statement below |
| A4-7 | hygiene | info | confirmed | recorded only; not actionable in this stage |

The load-bearing result of the lens is the clean one: the module graph, the pin, the vulnerability scan, the action pins and a
two-path rebuild all passed when run (see Coverage). Nothing found is above low; no finding touches the data path or a
guarantee G1-G10.

## Findings

### A4-1 The release build is not isolated from the builder's `GOFLAGS` or `GOEXPERIMENT`

Kind supply-chain, severity low, class new, final **confirmed** (both skeptics), disposition **fixed**.

- **Claim.** `build/quill-relay` pinned `GOWORK`, `CGO_ENABLED`, `GOTOOLCHAIN`, `GOAMD64` and `GOARM64` but not `GOFLAGS` or
  `GOEXPERIMENT`, so a builder with either set shipped different bytes that `SHA256SUMS` and the SBOM then vouched for.
- **Grounds.** Verified by reading, at `9be05ef`: the exports were at lines 10, 16 and 19 and no line set or cleared either
  variable. Reported (the auditor's run in a scratch copy, not re-run for this record): a clean tag build gave the same archive
  checksum from two checkouts; the same tag with `GOFLAGS='-gcflags=all=-N'` exited 0 and gave a different one.
- **Warrant.** The script's aim (its header, and the comments on the reproducibility pins) is that nothing in the output
  depends on the builder; a variable that changes the output without failing the build breaks that silently, and `-overlay` or
  `-modfile` in `GOFLAGS` would be worse.
- **Backing.** The script's header comment and the pins it already has.
- **Rebuttal.** A release built on a clean machine is unaffected; a verifier on a clean environment would see a mismatch.
  Hardening, not an observed bad release.
- **Scenario.** A maintainer with a debugging `GOFLAGS` in their profile cuts a release; the published checksums describe
  unoptimised binaries.
- **Skeptic, refute role: confirmed, low.** Could not refute. Ran the script's flags in a scratch copy of the tree on go1.27.4:
  a clean build, `GOFLAGS='-gcflags=all=-N'` and `GOEXPERIMENT=nogreenteagc` all exited 0 and gave three different binaries.
  Control: `GOFLAGS='-ldflags=-X=main.version=evil'` gave the clean hash, because the command-line `-ldflags` wins; likewise
  `-trimpath`. So `-gcflags`, `-tags`, `-overlay`, `-modfile` and any `GOEXPERIMENT` are the unprotected ones. grep found no
  guard elsewhere (`hack/gate.sh` exports only `GOWORK` and `GOTOOLCHAIN`). The SBOM records only `go version`, so it would
  not reveal the deviation.
- **Skeptic, document role: confirmed, low.** Same reproduction (baseline, `-gcflags=all=-N`, `GOEXPERIMENT=nogreenteagc`,
  and a `-tags` variant): every build exited 0 and each gave a different binary hash. The code is deficient, not the
  documents. Added (inferred from Go's documented behaviour, not run by the skeptic): clearing the variables does not stop a
  value kept in the `go env -w` file, so `GOENV=off` or an explicit override is the more complete fix.
- **Arbiter.** None (the skeptics agreed).
- **Reproduction (both skeptics).** In a scratch copy of the tree made with `git archive HEAD` and its own `git init`:
  `export GOWORK=off CGO_ENABLED=0`; build `./cmd/quill-relayd` with the script's `-trimpath -ldflags "-s -w -X main.version=t"`
  once clean, once with `GOFLAGS='-gcflags=all=-N'`, once with `GOEXPERIMENT=nogreenteagc`; `shasum -a 256` the three. Three
  different hashes, no build error.
- **Fix, commit `d76daaccff661694ab98d7de57cc24ddd10dbb41`.** The script now unsets `GOFLAGS` and `GOEXPERIMENT`, exports
  `GOFIPS140=off` (a non-empty environment value beats the go env file; verified by the fixer), and reads `go env GOFLAGS`
  and `go env GOEXPERIMENT`, refusing with exit 1 if either is non-empty, because an empty variable does not hide a value in
  the file (verified by the fixer). The check runs before `rm -rf build/install` and before any build, and uses
  `value=$(go env ...) || exit 1` so a failing `go env` is not read as empty. Now at
  [`build/quill-relay:20-33`](../../../build/quill-relay) (verified by reading). A test-only file,
  [`build/release_test.go`](../../../build/release_test.go), exercises it with a throwaway repository and a `go` wrapper, and
  points `GOENV` at a temporary file.
- **Least-code rung.** The minimum that works: two `unset`/`export` lines for the environment and one `go env` loop for the
  file route. `hack/gate.sh` was left alone: it ships no bytes, and its "keep in step" comment covers only the toolchain pin.
  Settings left unpinned, with the reason (inferred, not run): `GOROOT` is the toolchain, which the exact `GOTOOLCHAIN` pin and
  the SBOM name; `GOARM`, `GO386`, `GOMIPS` apply to targets the script does not build; `CGO_*` is inert under
  `CGO_ENABLED=0`; `GODEBUG` does not enter the compiled binaries, and `go env -w GODEBUG` is refused by go itself (verified).
- **Fix-skeptic: FIXED-VERIFIED.** (1) The test failed on the pre-fix script for the claimed reasons (`GOFLAGS`,
  `GOEXPERIMENT`, `GOFIPS140` reached the build; the env-file cases did not refuse) and passes with the fix; an end-to-end run
  of the old script on a tagged copy gave a different archive hash under `GOFLAGS=-gcflags=all=-N`. (2) Real runs of the new
  script on a tagged copy: the three environment variables gave `SHA256SUMS` byte-identical to the clean build; a go env file
  holding `GOFLAGS` or `GOEXPERIMENT` exited 1 naming the setting and `go env -u`; one holding `GOFIPS140=latest` built the
  identical bytes. One loop builds all three commands, and no other release build path exists (`hack/gate.sh` and
  `.github/workflows/ci.yml` only run checks; CI runs `build/quill-relay --dev`). (3) Only `build/quill-relay` and
  `build/release_test.go` changed; `FUZZTIME=0 hack/gate.sh` passed every package test, staticcheck, deadcode and the tidy
  check (it reports PARTIAL only because fuzz was skipped; the fix-skeptic read the gate by its output, not by its own exit
  code: a stated gap). (4) `go test -race -count=5 ./build` passed. (5) Reached from the real maintainer command
  `build/quill-relay [--dev]`.

### A4-2 The release version is any tag

Kind hygiene, severity low, class new, final **confirmed** (both skeptics), disposition **fixed**.

- **Claim.** The script accepted any exact tag, lightweight or annotated and of any shape, though its message says `v0.y.z`,
  and wrote it unescaped into the file names, the linker flag and the SBOM heredoc, so a tag containing a double quote gave an
  invalid CycloneDX file while the build exited 0 and checksummed it.
- **Grounds.** Verified by reading, at `9be05ef`: `git describe --tags --exact-match` with no check of shape or kind; the
  message naming `v0.y.z`; an unquoted heredoc with `"$version"` inside JSON strings. Reported (the auditor's run): a
  lightweight `v9.9.8` built; a tag `v1"x` built with exit 0 and a JSON parser rejected the SBOM.
- **Warrant.** A release tool that refuses a dirty or untagged tree but not a malformed tag lets an invalid SBOM and a
  mis-named archive be published with a valid-looking checksum file.
- **Backing.** The message in the script; the owner's practice of keeping release notes in the annotated tag message
  ([audit-prompt.md](../../design/audit-prompt.md), the A4 item on hygiene).
- **Rebuttal.** Only the owner creates tags and a quote in one is implausible; the realistic case is a lightweight or
  misspelt tag.
- **Scenario.** `v0.2.0` is tagged without `-a`; the release builds.
- **Skeptic, refute role: confirmed, low (arguably info).** The mechanism holds: reproduced in a scratch copy with a
  lightweight tag `v1"x` (build exit 0; four archives and an SBOM named for it; `SHA256SUMS` lists them;
  `python3 -I -c 'import json; json.load(...)'` fails with `JSONDecodeError: Expecting ',' delimiter`). The skeptic added a
  third sink the claim did not name, the version passed word-split into `-ldflags`. Two parts of the claim were narrowed: the
  build never reads the tag message, so a lightweight tag does not remove notes from any artifact and "builds with no notes"
  is a process slip, not a build defect; and the script never promised to validate the shape (its header promises only to
  refuse a dirty or untagged tree), so this is a missing guard rather than a broken promise.
- **Skeptic, document role: confirmed, low.** Same reproduction, and a lightweight `v9.9.8` also built (`git cat-file -t`
  prints `commit`). Real tags such as `v0.1.5` are annotated. Same narrowing: the lost thing is a process artifact. The fix
  belongs in the script.
- **Arbiter.** None.
- **Fix, commit `89c5c2d13d2edf3a6261b9a79b3e8cbd63ba7a83`.** The script refuses a release version that is not
  `v0.y.z` (optional `-pre` of `[0-9A-Za-z.]`) or whose tag is lightweight (`git cat-file -t` must print `tag`), both before
  anything is built or written; the header comment says so. Now at
  [`build/quill-relay:53-60`](../../../build/quill-relay) (the shape test and the annotation test), after
  `git describe` at line 46 (verified by reading). The `--dev` path builds `dev-<sha>[-dirty]`, which is machine-generated
  and needs no check. The release-notes half of the warrant was accepted as the skeptics narrowed it; the annotated check was
  kept because the owner's practice puts the notes in the tag, and it makes no real tag unbuildable (all six tags are
  annotated, below).
- **Least-code rung.** One line, the minimum that works: a regular-expression test and a `cat-file` test after the existing
  `describe`. Escaping the version in the JSON was rejected as the weaker alternative.
- **Fix-skeptic: FIXED-VERIFIED.** (1) With only the script restored to its parent's version, the new test
  `TestReleaseVersionIsAnAnnotatedTagOfTheExpectedShape` failed in all seven subtests (lightweight `v0.2.0`, `v1"x`, `v0.2`,
  `0.2.0`, `v1.2.3`, `v0.2.0$HOME`, `v0.2.0-`) with "succeeded; want a refusal", and passes with the fix; the positive control
  `TestReleaseBuildsAnAnnotatedTag` passes before and after and checks the SBOM as JSON. (2) The checks sit before the output
  is wiped and before any build; the one variable feeds the file names, the linker flag and the SBOM, and the regular
  expression admits only `[0-9A-Za-z.-]`, so validating the source covers every sink. Real runs: lightweight `v0.2.0` refused;
  annotated `v0.2.0` and `v0.2.0-rc.1` built with an SBOM that parses; a quote in the pre-release suffix and a trailing dash
  refused. One observation, not a defect: with a lightweight `v0.2.0` and an annotated `v0.2.0-rc.1` on one commit, git
  describe picks the annotated one. (3) Only the script and its test changed; gate with `FUZZTIME=0` passed (PARTIAL only
  because fuzz is skipped). (4) `go test -race -count=1 ./build` passed five times. (5) Reached by the documented release
  command, without `--dev`.

### A4-3 `quill-ship` carries no version

Kind hygiene, severity low, class new, final **confirmed** (both skeptics), disposition **held for the owner**. Flagged
semantic: any answer adds a verb, a flag or a startup log line, which changes a command's surface.

- **Claim.** All three commands are built with `-X main.version=$version`, but only `quill-relayd` and `quill-relay` declare
  `version`; for `quill-ship` the stamp is a silent no-op and a deployed shipper cannot report its release.
- **Grounds.** Verified by reading and grep in this tree: the same `-ldflags "-s -w -X main.version=$version"` is passed to
  every command at [`build/quill-relay:91`](../../../build/quill-relay); `var version = "dev"` is at
  [`cmd/quill-relayd/main.go:44`](../../../cmd/quill-relayd/main.go) and
  [`cmd/quill-relay/main.go:37`](../../../cmd/quill-relay/main.go) and nowhere in
  [`cmd/quill-ship/`](../../../cmd/quill-ship/main.go). `quill-relayd` logs it in its "serving" line
  (`cmd/quill-relayd/main.go:178`); `quill-relay` has a `version` verb (`cmd/quill-relay/main.go:81-85`). In `quill-ship`,
  anything but `run` or `reset` falls to the usage line (`cmd/quill-ship/main.go:67-74`), and no startup log line carries a
  version.
- **Warrant.** The script's header says the three commands are built "with the version stamped in"; for the unattended
  shipper on many edge hosts that does not reach the code.
- **Rebuttal.** The owner may have decided a shipper needs no version verb. **No such decision was found** (both skeptics
  searched `docs/design/decisions.md`, `docs/reference.md` and the README; decision 1 only lists the commands), and the
  startup-log rebuttal fails because the shipper's log carries no version.
- **Scenario.** An edge host runs an unknown shipper release during an incident.
- **Skeptic, refute role: confirmed, low, with two statements of the claim corrected by running it.** Built all three
  commands with a stamp: `quill-ship --version` and `quill-ship version` print the usage line and exit 2. But (a) the
  warrant's "`go version -m` shows only a pseudo-version" is false: it printed `build -ldflags="-X main.version=v9.9.9"` and
  the `vcs.*` settings, so a release is recoverable with a toolchain, or from the file's checksum against the published
  `SHA256SUMS`; (b) "the stamp appears in two binaries, not `quill-ship`" is false: the string is in all three, in
  `quill-ship` only as that build-info line. What stands: no in-binary, toolchain-free way to read it, and no startup log line.
- **Skeptic, document role: confirmed, low.** By reading (no build run): the stamp is a no-op for the program; the code, not
  the build script or its comment, is the side that is wrong; the right fix is in `cmd/quill-ship/main.go`.
- **Arbiter.** None.
- **Why held.** A fix is a choice of surface: a `version` verb, a `-version` flag, a version attribute on the `run` startup log
  line, or removing the stamp for this command and documenting that the shipper has no version.
- **Recommended answer.** Declare `var version = "dev"` in `cmd/quill-ship/main.go` and log it once at the start of `run`
  (the smallest surface, and it is what the relay's daemon does); add a `version` verb only if the owner wants the three
  commands alike. Inferred: this is enough for the incident scenario, since a log is what an operator has during one.

### A4-4 Two tracked documents refer to an internal handbook

Kind hygiene, severity low as filed, class new, final **refuted** (arbiter), disposition **refuted, recorded**.

- **Claim.** `docs/audits/audit-findings.md:166` (now
  [`passes/a1-round1/audit-findings.md:166`](a1-round1/audit-findings.md) since the layout move) and
  [`docs/design/build-prompt.md:6`](../../design/build-prompt.md) name an internal handbook (the first also a file of it),
  which the rules forbid in any text.
- **Grounds.** Verified by reading: `build-prompt.md:6` says the repository "is scaffolded from the house handbook's scaffold
  prompt"; the first document's line begins "Per the handbook (" followed by a file name, then speaks of the owner's issue
  conventions. The file name is deliberately not repeated here.
- **Warrant.** The rule bars naming an internal repository or file; "the handbook" plus a file name identifies one to a reader
  who knows the owner's setup.
- **Backing.** The task rules and the commit and naming rules in [audit-prompt.md](../../design/audit-prompt.md).
- **Rebuttal.** A generic word identifies nothing outside the owner's circle; `build-prompt.md` is the owner's own input.
- **Scenario.** The repository is made public with those sentences.
- **Skeptic, refute role: refuted.** `build-prompt.md:6` is a common-noun phrase, not a product, repository, host, address,
  user, path or file name; the same generic "house" vocabulary appears in the design documents. Did not read the first
  document (the skeptic was barred from `docs/audits/`).
- **Skeptic, document role: plausible, low.** The same on `build-prompt.md:6`; the half about the audit document depends on
  whether a real file name is present, which the skeptic could not check (barred from `docs/audits/`); if it is, it is a
  trivial breach with a one-sentence reword.
- **Arbiter: refuted, info.** The `build-prompt.md:6` half fails the rule; the generic "house ..." wording is used at
  `build-prompt.md:208` and `:214` and in `audit-prompt.md` and `decisions.md` as the accepted way to say it. The other half
  could not be settled by the arbiter, who was also barred from `docs/audits/`, and an unsettled point defaults to refuted.
- **Note by the writer of this record (verified by reading, this session):** the line in the audit document does name a
  file of the handbook, so the half the arbiter could not check is, on its face, what the claim describes. The disposition
  stays as the arbiter set it; it rests on a limit of the review (no reader of that file), not on a refutation of that half.
  The cheap answer is for the owner, who may read it: reword that sentence to "the owner's issue conventions" and, optionally,
  `build-prompt.md:6` to "the project scaffold prompt". The other design documents' own wording was not changed. Neither
  half touches code.

### A4-5 CI scans one target for vulnerabilities; the issue-link check meets dependabot

Kind hygiene, severity low, class new, final **confirmed** (both skeptics), disposition **fixed**.

- **Claim.** `govulncheck` covered one GOOS of the two shipped, and the pull-request body check did not account for the
  dependency-update pull requests that `.github/dependabot.yml` creates.
- **Grounds.** Verified by reading, at `9be05ef`: one `govulncheck` run in the `static` job on `ubuntu-latest` with no
  `GOOS`; the release targets are four, two of them darwin (`build/quill-relay`); `pr-issue-link.yml` greps the body for a
  closing keyword and `#N` for every pull request. Reported (the auditor's run): clean for all four targets. Inferred, not
  observed: dependabot bodies carry no closing keyword (nobody fetched a real one).
- **Warrant.** A darwin-only vulnerability would be reachable only in a binary CI never scans; govulncheck analyses the
  build for the ambient `GOOS` and `GOARCH`.
- **Backing.** The workflow's own comment that reachable vulnerabilities fail the job; dependabot's weekly scope.
- **Rebuttal.** Only the `ci` job is a required check (the comment in `ci.yml` says so), so a red `pr-issue-link` need not
  block merging; the darwin gap is theoretical today; the test matrix already cross-vets darwin. (The `test` matrix runs on
  macOS but runs no vulnerability scan: the refute skeptic checked.)
- **Scenario.** A standard-library vulnerability that affects only darwin ships in a release.
- **Skeptic, refute role: confirmed, low.** The darwin gap is verified by reading (only one invocation exists; `hack/gate.sh`
  omits it on purpose); the dependabot half is inferred. The workflow comment cited in the rebuttal is at `ci.yml:73-75`, not
  the lines the auditor gave.
- **Skeptic, document role: confirmed, low.** Ran `govulncheck` v1.9.0 locally under `GOOS=linux` and `GOOS=darwin`: both
  "No vulnerabilities found" (database 2026-11-11). The gap is latent, not an open vulnerability. The workflows are the side
  that is wrong; the design documents say nothing about the platform.
- **Arbiter.** None.
- **Fix, commit `afe7f3c591f7415e2f9ce9fda998014da7443e76`** (CI only; no Go file touched). The `static` job installs
  `govulncheck` v1.9.0 and runs it once for each of linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64
  ([`.github/workflows/ci.yml:74-80`](../../../.github/workflows/ci.yml); the install comes first because `go run` with
  `GOOS=darwin` would build a binary the runner cannot execute). `pr-issue-link` is skipped for the dependabot actor
  ([`.github/workflows/pr-issue-link.yml:7-8`](../../../.github/workflows/pr-issue-link.yml)). The comment in
  [`hack/gate.sh`](../../../hack/gate.sh) (line 4) now says CI scans every shipped target and the gate does not.
- **Least-code rung.** The minimum that works: a shell loop in the existing job, no new job or matrix, one job-level `if`.
- **Fix-skeptic: FIXED-VERIFIED.** No Go test applies. Behavioural evidence (verified, run): in a scratch module with a
  darwin-only file calling a vulnerable function of a dependency, `govulncheck` v1.9.0 under `GOOS=linux` (the old single
  run) exited 0, under `GOOS=darwin` exited 3 with the advisory, and the fix's exact loop under `bash -e` exited 3. That also
  verifies the formerly inferred claim that `GOOS` changes the analysis. The loop covers the four targets of
  `build/quill-relay` and `./...` covers all three commands; it fails on the first nonzero exit; the aggregate `ci` job
  (`needs: [test, fuzz, static]`) is unchanged. The gate with `FUZZTIME=0` passed. Stated limits: the steps have not run on
  the hosted runner (the first CI run will show them); the dependabot premise is still inferred; the exemption keys on
  `github.actor`, so a person who edits a bot's pull request body would put it back under the check (minor, inferred); whether
  `pr-issue-link` is a required check cannot be seen from the tree.

### A4-6 No LICENSE, SECURITY.md or THIRD-PARTY-NOTICES; the release script skips them silently

Kind supply-chain, severity info, class new, final **refuted** (arbiter; the skeptics split: refute role refuted, document
role confirmed at info), disposition **refuted, recorded**. Not actionable in this stage.

- **Claim.** None of the three files is tracked; the release script copies them only if present, so archives built today hold
  the README and the binaries only, and the binaries embed quill and the Go standard library, whose licences require their
  texts to accompany a binary redistribution.
- **Grounds.** Verified: `git ls-files` lists none of the three (the `.github` directory holds `CODEOWNERS`, `dependabot.yml`
  and the two workflows); [`build/quill-relay:93-96`](../../../build/quill-relay) copies the README unconditionally and
  `LICENSE`, `CHANGELOG.md`, `SECURITY.md`, `THIRD-PARTY-NOTICES` only `[ ! -f "$f" ] || cp`. Reported (the auditor): the
  pinned quill ships its own licence, security and notices files, a test there pins the notices to the toolchain; there is no
  signature or attestation over `SHA256SUMS`, no macOS signing, and GitHub private vulnerability reporting is not checkable
  from the tree.
- **Warrant.** Reported from the licences (Apache-2.0 section 4(a) and BSD-3 require the texts with binary distributions);
  not a legal judgement; the silent skip means an omission would not be noticed at release time.
- **Backing.** [`build-prompt.md:34`](../../design/build-prompt.md): "Add no `LICENSE` while the repository is private;
  Apache-2.0 lands before it goes public, as quill's did."
- **Rebuttal.** By design while the repository is private, and the stage must not add it
  ([audit-prompt.md](../../design/audit-prompt.md), the list of what the stage does not do).
- **Scenario.** The first public tag ships archives with no licence texts.
- **Skeptic, refute role: refuted.** The facts are accurate but are the documented, deliberate state of a private
  pre-release repository: the absence is mandated, the stage is forbidden to add it, the audit's own release rehearsal (L4)
  carries a public-flip checklist "with its current state", no archive has been distributed (the six tags are private), and
  no CHANGELOG is kept by the owner's decision, so that slot in the script is intentionally unused.
- **Skeptic, document role: confirmed, info.** Same facts; neither side is wrong; the fix is a checklist entry, not adding the
  files now. Real observation: the silent skip would let a tagged, public build go out without the texts.
- **Arbiter: refuted.** Re-verified the facts (`git ls-files` empty for the names; the script lines; `git tag` shows only
  `v0.1.0` to `v0.1.5`); documents and code agree, so nothing is wrong in this tree. Residual, info, inferred from the script's
  structure: the silent skip is a hardening candidate for the flip.
- **Recommended answer.** Part of the public-flip statement below: at the flip, add the files and make `LICENSE` and
  `THIRD-PARTY-NOTICES` required for a tagged (non-`--dev`) build, keeping the skip for `--dev`; whether quill's licence text
  must also be copied is a question for the owner or counsel.

### A4-7 History carries attribution trailers and Signed-off-by trailers

Kind hygiene, severity info, class new, final **confirmed** (both skeptics, narrowed), disposition **recorded only**. Not
actionable in this stage.

- **Claim.** The history a public flip would publish holds 33 commits with a `Signed-off-by` trailer and 4 with an attribution
  line, all inside tags `v0.1.0` to `v0.1.5`, against the convention "no attribution lines, no Signed-off-by".
- **Grounds.** Verified at `254e6d5`: `git log --format=%B | grep -ci signed-off-by` gives 33 and
  `grep -ci co-authored-by` gives 4. The four attribution commits are `af249e4`, `1cf37ac`, `dd9f745` and `9a4b4e8`, all dated
  2026-11-15 (verified). One author and committer identity throughout; subjects are Conventional Commits (reported by the
  lens). No commit after `v0.1.5` carries either trailer (the refute skeptic's check). There is no remote
  (`git remote -v` prints nothing, verified).
- **Warrant.** Recent commits carry no trailer; the older `Signed-off-by` lines come from
  [`build-prompt.md:30`](../../design/build-prompt.md), which requires them; the attribution trailers follow neither rule.
- **Backing.** [`audit-prompt.md:115`](../../design/audit-prompt.md) ("no `Signed-off-by` trailer, no attribution lines, the
  identity the repository already uses"); `build-prompt.md:30`.
- **Rebuttal.** `Signed-off-by` is harmless in a public repository.
- **Scenario.** The history is published with trailers the owner did not intend.
- **Skeptic, refute role: confirmed, info, narrowed.** The 33 `Signed-off-by` trailers followed the governing rule of the time
  (`build-prompt.md:30`) and are not a deviation; the 4 attribution trailers remain, predating the current convention and
  authorised by nothing in the tree.
- **Skeptic, document role: confirmed, info.** The two design documents contradict each other on `Signed-off-by`; the stale
  one is `build-prompt.md:30`, not the history. The auditor's rebuttal that no rule forbids the attribution lines is wrong:
  `audit-prompt.md:115` does, and the four commits were made while it applied.
- **Arbiter.** None.
- **Why not fixed.** Removing the attribution trailers rewrites tagged history and moves tags, which the rules forbid for this
  stage; what governs old commits is an owner decision. Recommended answer (the owner's call; decided 2026-12-01: accept, no rewrite): accept the history as it is,
  or rewrite and re-tag in a fresh clone before the flip; either way, reconcile `build-prompt.md:30` with the convention in
  one sentence.

## Coverage

The lens returned (candidates 7; no auditor missing). Cites are `9be05ef` unless marked; all four parts were covered.

**1. Module graph and toolchain. Checked clean.**
- `go mod verify` passed (verified, `GOWORK=off`). The graph is this module plus quill v0.2.1 (`go list -m all`); `go.sum`
  holds only quill's zip and `go.mod` hashes, and both match the public checksum database's answer for v0.2.1 (verified by
  lookup).
- No import outside the standard library and quill in any package or test (`go list -deps -test ./...`); the only `go.mod` in
  the tree is the root one; no vendor directory (verified).
- quill v0.2.1 is a tag and the newest; the sibling checkout sits exactly on it and its tree is byte-identical to the module
  cache copy (`diff -r`, verified), so no later quill fix bears on the relay. Its changelog entries for v0.2.1 (a cheaper
  reader; `quill check` beside a live writer) change no API and were already in the pinned version.
- `govulncheck` v1.9.0, database 2026-11-11: "No vulnerabilities found" in source mode for the host (darwin/arm64) and for
  linux/amd64, linux/arm64 and darwin/amd64 (verified). go1.27.4 is the newest stable Go release on the Go download page
  (verified).
- Toolchain pin: `go.mod` says `go 1.27` and `toolchain go1.27.4`; `hack/gate.sh` and `build/quill-relay` derive
  `GOTOOLCHAIN` from that line with the same normalisation; CI uses `setup-go` with `go-version-file: go.mod`. Reported from
  reading `setup-go`'s source at the pinned SHA (not a CI run): the toolchain directive wins and `GOTOOLCHAIN=local` is then
  exported. The pinned tool versions (staticcheck v0.8.2, deadcode v0.52.0, govulncheck v1.9.0) are the latest on the proxy
  and need only go 1.26.0, so `go run` does not switch toolchains.

**2. Build and release. Checked clean (besides A4-1 and A4-2).**
- A dirty tree, an untracked file and an untagged HEAD each make `build/quill-relay` exit 1 with the documented message
  (verified in a scratch copy). `-trimpath`, `CGO_ENABLED=0`, `GOAMD64=v1` and the version stamp are in `go version -m` of the
  built binary (verified); the stamp is in `quill-relayd` and `quill-relay` (and see A4-3).
- Reproducibility: one commit and tag built from two checkouts at different paths gave identical `SHA256SUMS` for the four
  archives and the SBOM (verified, by diff). Archive entries are root-owned with the commit's time.
- SBOM: valid against the CycloneDX 1.5 JSON schema, 0 errors; a deliberately broken copy gave 2, so the validator works
  (verified). It lists the module, quill v0.2.1 with its `go.sum` hash and the Go standard library, matching `go version -m`
  for all three binaries (quill is the only dependency in each). It carries no licences or component hashes, which the schema
  does not require. `SHA256SUMS` covers the four archives and the SBOM, in the two-space format `sha256sum -c` reads (read).

**3. CI. Checked clean (besides A4-5).**
- Actions pinned by commit SHA: the checkout pin equals upstream tag v7.0.1 (also v7) and the `setup-go` pin equals v7.0.0
  (also v7), both lightweight tags per `git ls-remote`; both commits are ancestors of upstream main (`gh api compare`, status
  "behind"); the checkout commit is GitHub-verified; both are the latest tags (verified).
- Permissions: workflow-level `contents: read`; `pr-issue-link` has `permissions: {}` and passes the PR body through `env`,
  not inline (read, and re-read now at `pr-issue-link.yml:3-4, 11-12`). No secrets, no release or publish step, no
  `pull_request_target`. The required `ci` job has `if: always()` and fails unless every needed job succeeded, so a skipped or
  cancelled job fails it (read; the ruleset is not in the tree and was not seen).
- Dependabot: `github-actions` and `gomod`, weekly, directory `/` (read). It does not cover the three `go run` tool pins in
  `ci.yml` and `hack/gate.sh`, nor the toolchain line; `govulncheck` going red is the stated trigger for the latter.

**4. Public-release hygiene. Checked clean (besides A4-4 and A4-7).**
- Tracked files: no IPv4 address, e-mail (beyond RFC placeholders), `/Users/` or `/home/` path, ssh target, PEM block, token or
  API-key pattern; the owner's handle in `.github/CODEOWNERS` is the declared exception. Reported (the auditor's heuristic
  screen, not complete): a cloud provider's name appears in
  [`reference/benchmark-baselines.md:75`](../reference/benchmark-baselines.md) and
  [`a1-round1/audit-followups.md:81`](a1-round1/audit-followups.md) (lines re-read, verified); a provider is not a host or an
  address, so it was not filed.
- Testdata: six Go fuzz corpus seed files only; no key, certificate or bindings file is tracked. Key-like literals in tests
  (patterned hex, all-zero and small-order values) are made-up test vectors, not generated keys.
- Commit messages (163 commits, all refs at the lens): no IP, path, host, e-mail beyond the single `noreply` identity, nor
  sibling-project name found by the heuristic screen; every subject is a Conventional Commit; one identity.
- [`docs/design/review.md`](../../design/review.md) says "the reference" only generically and its figures are quill-relay's own
  measurements, per its own header (read).
- File modes: 160 files `100644`, three `100755` (`build/quill-relay`, `hack/fuzz.sh`, `hack/gate.sh`); no symlinks, no CRLF;
  no tracked file matches `.gitignore` (`git ls-files -ci --exclude-standard` empty); no untracked, non-ignored file; the
  ignored entries present are the assistant's local folder and `docs/_scratch/` only.
- The repository was not edited by the lens; every build, tag and clone was in a scratch copy, each confirmed with
  `git rev-parse --show-toplevel` before any git command.

**What the lens did not cover.**
- No CI workflow was run and the branch-protection ruleset was not read; "the required check is not skippable" rests on
  reading `ci.yml` and `setup-go`'s source.
- Cross-host reproducibility: two builds on one macOS arm64 machine at two paths. The same tag was not built on the Linux
  hosts or in a container, so a difference caused by the builder's OS is not excluded. (The archive step was later found
  to differ by builder: GNU tar and bsdtar end the numeric header fields differently, 97 of 10240 bytes, so an archive and
  its `SHA256SUMS` line depended on which tar built it. L2-11: `build/mktar` now writes the archives, and
  `build/release_test.go` pins the tar stream's hash of each target.) A build without `.git` was not
  compared (the binaries embed `vcs.revision`, `vcs.time`, `vcs.modified`, so a verifier must build in a checkout of the tag).
- `hack/gate.sh`, the test suites and the live tier were not run by the lens. The Linux binaries were not executed; only
  darwin/arm64 ones were.
- The list of names the project never uses is in no document (decision 22 deliberately does not name the origin); the name
  screen used heuristics (sibling project names, hosts, addresses, paths) and may miss a name the screen's author does not
  know. The tree has no binary files, so none were screened.
- GitHub-side state (private vulnerability reporting, rulesets, visibility, secrets) cannot be seen from the tree. macOS
  signing and notarisation were not assessed. Licence-compliance questions are reported, not judged.
- The two Linux hosts and the apple containers were not used; nothing in this lens needed them.

**Caps and limits applied.** The lens reports no cap on the number of candidates, files or commits examined (163 commits, all
refs; every tracked file). Limits: the two skeptics and the arbiter of A4-4 were barred from reading `docs/audits/`, which is
why that half of A4-4 was never settled by a reader (see the note under A4-4); the two skeptics of A4-3 and A4-6 did not
run a build for some points (stated at the claim); the fix-skeptic of A4-1 read the gate by its output, not its exit code.
Re-run for this record: nothing was re-run; the reproductions above are the skeptics' and fix-skeptics', and the cites were
re-read against `254e6d5`.

## What a public flip needs (state, not action)

The tree's state against what a flip would publish, from the findings and the lens's checks. None of it was changed by this pass.

| Item | State at `254e6d5` |
|---|---|
| `LICENSE` | Absent, by the owner's rule ([`build-prompt.md:34`](../../design/build-prompt.md): Apache-2.0 before public; this stage adds none) |
| `SECURITY.md`, `THIRD-PARTY-NOTICES` | Absent. The release script copies each only if present ([`build/quill-relay:93-96`](../../../build/quill-relay)), so a release cut without them builds without complaint (A4-6) |
| `CHANGELOG.md` | Absent by the owner's decision; release notes live in the annotated tag message and `release-v0.2.0.md` (audit-prompt.md, A4 item on hygiene). A release tag must now be an annotated `v0.y.z` (A4-2) |
| Licence-text question | Reported: quill ships its own licence, security and notices files; whether its text must accompany a binary release is for the owner or counsel |
| Signature or attestation over `SHA256SUMS`; macOS signing and notarisation | None exists (reported by the lens); not assessed further |
| GitHub-side: private vulnerability reporting, branch ruleset, visibility | Not visible from the tree. The ruleset's required check is the aggregate `ci` job; whether `pr-issue-link` is required is unknown |
| Commit history | 33 `Signed-off-by` and 4 attribution trailers inside tags `v0.1.0` to `v0.1.5` (A4-7); no remote; six annotated tags, all private. A rewrite would move tags, so it is the owner's decision (decided 2026-12-01: accept, no rewrite) |
| Names in text | One document and one audit record carry the handbook reference (A4-4); the lens's screen found no host, address, path, e-mail or key material, but cannot know the owner's full list of names |
| Release build | Isolated from the builder's Go environment (A4-1) and strict about the tag (A4-2); the three commands are scanned for vulnerabilities on four targets in CI (A4-5, first hosted run pending); `quill-ship` still reports no version (A4-3, held) |
| Reproducibility | Same commit, two paths, one machine: identical. Other hosts and a no-`.git` build: not compared |

## Issues with the pass's instructions, as the lens reported them

- The convention "no `Signed-off-by` trailer" conflicts with [`build-prompt.md:30`](../../design/build-prompt.md), which
  requires it, and 33 commits carry it; the instructions do not say which governs history.
- "Never create a git tag" cannot be satisfied by the release checks (refuses an untagged tree; builds the same tag twice).
  The lens made tags only in throwaway scratch copies with their own `.git`.
- "The names the project never uses" has no list; only a heuristic screen was possible.
- The quill changelog is in the sibling checkout only; the module cache copy has none.
- The environment banner said the working directory is not a git repository; it is one.
- The brief does not say that `hack/gate.sh` omits `govulncheck` (CI runs it); the toolchain-pin agreement was checked by
  derivation from `go.mod` and by reading `setup-go`, not by a CI run.

## Refresh at the end of W7 (run by the completeness critic on `3fdcb60`, 2026-12-03)

All **verified** (run, output seen), with the toolchain `go1.27.4` (still the current release; checked against `https://go.dev/VERSION?m=text`):

- `govulncheck` v1.9.0: "No vulnerabilities found" for each shipped target (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64); the vulnerability database was updated 2026-11-24. The previous local run was in W1 (database of 2026-11-11). CI's own runs of it are **reported** (the README says CI runs it; no run id is in the records and GitHub was not queried).
- `go mod verify`: "all modules verified". `go list -m -u all`: quill v0.2.1 is the pinned version and no newer one exists. `go mod tidy -diff`: clean. `gofmt -l`: empty. `go build ./...` and `go vet ./...`: pass.
- Not done: the SBOM's contents were not read; the release archives were not rebuilt (L4 reproduced them at the tag, release notes section 8).
