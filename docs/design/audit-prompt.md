# quill-relay — audit prompt (release procedure, stage 2)

*The prompt of record for stage 2 of the release procedure in [build-prompt.md](build-prompt.md): the complete
house audit sequence, run as a workflow by a session that did not build the code, ending at v0.2.0. It assumes stage
1 is finished and more: the A1 audit has run four times (the first pass, the second, the third and W1's round 4), its
fixes are in, and `v0.1.5` is tagged. W1 has run and the owner has answered every item it held, each answer applied in a
commit of its own (the ledger names them); the checkpoint file is now version 2 (it carries each stream's last use, and
a version 1 file is still read), so a lens that pins formats starts from `docs/protocol.md` as it stands, not from
v0.1.5. It follows the shape of quill's stage 2 prompt, re-cut for a network service.*

*Read first: [scope.md](scope.md) (G1–G10 and the limits), [decisions.md](decisions.md) (1 to 94),
[protocol.md](../protocol.md), [auth-options.md](auth-options.md), and the record under `docs/audits/`:
`passes/a1-round1/audit-findings.md` (the first pass), `passes/a1-rounds-2-and-3/audit-second-pass.md` (the second and
third passes, the owner's decisions on them, and what is open on purpose), `passes/a1-round4/a1-round4-findings.md` (the
fourth round, W1), `decisions/stage2-owner-decisions.md` (the items held for the owner, with the owner's answers) and
`reference/benchmark-baselines.md` (the Linux runs), all under `docs/audits/`.*

The aim is a **sanity check with fresh eyes** before the repository goes public: find what the build and its first
audit did not assert. A green gate certifies only what someone remembered to assert.

## 0. Before the first wave

The driving session checks these and stops if one fails:

- The baseline is the tree the previous wave left on `main`, not a tag: after W1, `git describe --tags` reads
  `v0.1.5-N`, which is expected. Check instead that the tree is clean; that every change since `v0.1.5` is accounted
  for by the record (the previous waves' commits, each named there by its hash or by its finding id in the commit
  subject); and that the gate is green on it (section 4, including its flake rule), run in a fresh worktree
  (section 2, scratch). If the owner names a different commit at launch, use that one.
- The record exists under `docs/audits/` and every finding it calls fixed is in the history: by the hash the record
  names or, where it names none (the second and third passes), by its finding id in a commit subject. Every entry in
  `decisions/stage2-owner-decisions.md` is either answered (with the commit that applied the answer) or listed as still
  held. Say which wave's lenses an unanswered entry touches and ask the owner to answer it first; an entry that changes
  a stored format, a status or a configuration rule is cheapest to answer before W2 (A6 pins formats; A5 records
  statuses).
- The owner has given the list of names the project never uses. It is not in the repository (it would name them), and the
  screen in section 4 needs it; without it the screen is only heuristic, and the report says so.
- `container system start` has been run (the apiserver is not started by default) and `container ls -a` shows
  nothing left from an earlier run.
- The owner has supplied the remote Linux hosts (section 0a) and told you how to reach them. If they are not
  reachable, stop and say so before wave 1.

## 0a. Available resources: the remote Linux hosts

The owner supplies two remote Linux hosts for this stage. **Their addresses and the ssh user are not in this file
and never enter the repository, a report or a commit message** (section 2); the owner gives them at launch, and the
session's memory entry `linux-test-box` records them.

- **What they are.** Two Ubuntu 24.04 hosts, 2 vCPU and 4 GB each, ext4 on a provider's virtual disk, in one data
  centre, on a private network and on public addresses. One stands in for the relay's own machine, the other is the
  load driver. The owner's Mac can also be a driver across the internet (a WAN run); ask first.
- **What is on them.** The host that stands in for the relay's own machine has a Go toolchain (`~/toolchains`) and a file
  proxy for quill (`~/goproxy`, `~/go`), enough to run `go test -race` there. The load-driver host has **no Go toolchain
  and no proxy** (checked at W1): it only runs binaries cross-compiled on the Mac
  (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`) and copied in. Everything a run needs (binaries, keys, bindings, configurations, results) goes in
  one directory per host, `~/qr-run`, and **all of it is removed when the run ends, even on failure**, except Go's
  telemetry counters (below); the report lists `ls -A ~`, `ls ~/.cache` and `ls -R ~/.config` on each host before and
  after. A run's setup is rebuilt each time from the records:
  `docs/audits/reference/benchmark-baselines.md` and the driver, `docs/audits/reference/linux-run/qrdrive.go.txt` (`qrdrive verify` checks
  that every acknowledged record is stored once, in order).
- **Running Go on the relay-side host (the recipe that worked at W1).** Set the environment per command, not in a
  profile: `PATH=$HOME/toolchains/<go>/bin:$PATH`, `GOPROXY=file://$HOME/goproxy,https://proxy.golang.org`,
  `GONOSUMDB=<the owner prefix of quill's module path, as in go.mod>`, `GOFLAGS=-modcacherw`, `GOWORK=off`, and `GOCACHE`,
  `GOMODCACHE`, `STATICCHECK_CACHE`, `GOPATH` and `TMPDIR` **inside `~/qr-run`** (absolute paths) so that removing it
  removes them too; `mkdir -p ~/qr-run/tmp` for `TMPDIR` first (Go creates the others, not that one). The last three stop side effects
  that would otherwise stay: `hack/gate.sh` runs staticcheck, which keeps its cache in `~/.cache/staticcheck` unless
  `STATICCHECK_CACHE` is set; `go install` writes its binary to `$GOPATH/bin`, and any Go command that contacts the
  checksum database writes its `latest` file to `$GOPATH/pkg/sumdb`, `~/go` by default (`GOBIN` alone would move only the
  binary); and the tests make directories in the temporary directory, which a test process that is killed
  mid-run does not remove (the `client` crash tests did, about a thousand `relay-client-test*` directories per
  `go test -race ./client`, until their relay process stopped making one); with `TMPDIR` set they stay in
  `~/qr-run/tmp` and go with it. Go's local telemetry counters are the exception: in the default `local` mode they are `*.count` files, an
  `upload.token` and a `weekends` file under `~/.config/go/telemetry/local`, and an empty `~/.config/go/telemetry/upload`
  directory next to it, all outside `~/qr-run`; they stay after the run and the report says so. `GOTELEMETRY=off` does not stop
  them (`go env GOTELEMETRY` ignores it), `go telemetry off` would write a setting into that directory, and an
  `XDG_CONFIG_HOME` inside `~/qr-run` would hide the host's `go env -w` settings (`~/.config/go/env`, such as `GOPROXY` or
  `GOTOOLCHAIN`); so none of these is set. Copy the tree with
  `git archive HEAD | ssh <host> tar -x -C ~/qr-run/src` and make one commit in the copy (`git init -q`, then a commit
  with `-c user.name=x -c user.email=x@example.invalid`): `hack/gate.sh` and its tidy check need a repository.
  staticcheck, deadcode and govulncheck are fetched by `go run` and `go install` through the public proxy at the
  versions the CI workflow pins.
- **Allowed.** Building and running the release binaries; `setcap cap_net_bind_service` on a copy of the relay
  binary (to listen on 443); `iptables` or `tc` rules for a fault, removed afterwards; opening the relay's port in
  `ufw` for the driver's address only, removed afterwards; `sudo reboot`; stopping the relay with SIGTERM or `kill -9`.
  Not allowed without asking: installing packages, a service unit left installed, anything outside the home
  directory other than the rules above.
- **Never by an agent: a kernel crash (`sysrq`).** One once left a host down until the owner booted it from the
  provider's console. An abrupt stop is run by the owner: you start a load, check the relay is storing records, say
  when and give the exact command, and verify afterwards. A console power-off is **not** abrupt (it is an ACPI
  shutdown that syncs); check the host's journal for shutdown markers before calling a stop abrupt. A kernel stop
  does not test the virtual disk's flush (the hypervisor keeps what the guest had submitted); say that wherever it
  matters.
- **Lessons already paid for.** `enrol bind` needs `-init` the first time; keys are made on the driver host with
  `keygen -pin PIN -relay URL`; after a restart the relay may take tens of seconds to listen on a multi-gigabyte
  topic (it rebuilds the stream table), so wait for the port before the first request; the bash on the Mac is 3.2,
  macOS has no `timeout` command (use `go test -timeout`, or a small signal helper), the Mac's login shell is zsh, so
  quote globs (`--include='*.go'`), and a `&` inside a command that is itself backgrounded returns at once: poll with
  `pgrep`.

## 1. What runs, and in what order

The house passes, grouped into seven **waves**. A wave is one workflow run; the owner or the driving session reads
its result before the next starts, so later passes read the code the earlier fixes produced.

| Wave | Passes | Why here, for this codebase |
|---|---|---|
| W1 | **A1** round 4 (with A2's four dimensions), **A4** supply chain | The baseline, with fresh auditors. It fixes doc drift and dead code first, so every later pass reads true documents. A4 is cheap and mechanical, and the module has exactly one dependency to examine. |
| W2 | **A3** threat model, **A6** format compatibility | The two heaviest passes for a network service whose bytes cross version boundaries. They are independent of each other, so they audit and verify concurrently; fixes land one pass at a time, A6 then A3. A6 lands the skew harness. |
| W3 | **A5** silent degradation | After A3, not beside it. A3's fixes change refusals (401, 403, 429, 503) and what is logged, and those are the signals A5's ledger records. A ledger written before them would be stale on the day it lands. |
| W4 | **L1** verification and optimisation, then **L2** test, benchmark and hardening | L1 consumes the audits instead of re-deriving them and measures on a quiet machine; L2's mutation runs start only when L1's measurements are finished. |
| W5 | **L3** (narrow) and **L3b** live topology | The tier in `live/` exists; this wave attacks the harness, raises the topology, and adds the faults the build left out. |
| W6 | **A7** gap audit | After L1 to L3b, when the yardstick has the most commitments to check. |
| W7 | **A1** diff-scoped, **A4** refreshed, **L4** release rehearsal, a completeness critic | The pre-flight for the tag. |

**Weight.** Spend most on A3, A5, A6 and L3b (build-prompt.md, stage 2). A1's simplify and dedup lenses and
L1's comment lenses get one auditor each and no more.

**L3 is narrow.** L3 exercises a program against real external systems. The relay calls no third-party service; its
only external system is the network between hosts. L3 here is one lens: the real client, shipper and CLI against a
relay on another machine, which the owner has supplied (section 0a).

**Already done before this stage: build on it, do not repeat it.** The A1 audit four times (the first pass, the
second, the third, and W1's round 4); the Linux baseline on a
real disk, 17 network runs with zero loss (including process kills, a partition, a reboot and a clean power-off),
a WAN run from the owner's Mac, an abrupt kernel stop under load, and the S1 latency A/B, all in
`benchmark-baselines.md`; and 18 fuzz targets (the original eight and ten added by the third pass). So:
`L1-operational` on Linux is a re-run of the three benchmarks against the recorded baselines, not a first baseline;
`L3-real-hosts` reuses those runs and adds only what is missing (a service-manager restart: no unit has ever been
installed; the clean-room check); `L2-invariants-and-fuzz` part (1) starts from the 18. **Never run, so done in full:**
A3, A5, A6 with its skew run, L2 mutation, A7, A4, L4, and `L3b-harness-review`.

## 2. Ground rules (given to every agent)

quill-relay is a network overlay for quill: one relay daemon is the single writer of a set of quill logs (one per
declared topic); producers and edge shippers append to it over HTTPS and it stores each record at most once per
stream; remote readers and named consumers read those logs under leases. Each end is known by an Ed25519 key
(pinned-key mutual TLS 1.3); clients enrol with a one-time token; an access file says what each principal may do.
It is at v0.1.5 and is being validated, with fresh eyes, before a public release. The specification is
docs/design/scope.md (the guarantees and limits), docs/design/decisions.md (numbered decisions) and docs/protocol.md
(the bytes). The code is what is under audit: a passing test is not evidence that anything is right, and a document
is not evidence that the code does what it says.

- The module's only dependency is quill at the version go.mod pins; standard library otherwise. Never add a
  dependency. Always run Go with GOWORK=off. Never run `go clean -modcache` or anything that empties GOMODCACHE.
  Never open a folder in an editor from the command line.
- **quill is not changed.** The sibling quill checkout is read-only. A defect that is quill's is written up as a
  held finding addressed to quill, with the reproduction, and the relay is examined for whether it should defend
  against it.
- No text you write (docs, comments, commit messages, test names, committed reports) may name any internal product,
  repository, host, address, user, path or file name. Use `<repo>` and `$GOMODCACHE` for local paths in commands.
  The origin of the design is never named (decision 22); where it must be mentioned it is "the reference
  implementation", nothing more. No figure taken from it appears anywhere. At v0.1.5 the tracked files hold no host,
  address or local path (the earlier audit records were cleaned of theirs); the one named exception is the owner's
  handle in `.github/CODEOWNERS`, which GitHub needs.
- Never push, never create or move a git tag, never touch any directory outside the repository, the scratch
  directory and the remote hosts' `~/qr-run` (section 0a). Commits follow the repository's own convention: no
  `Signed-off-by` trailer, no attribution lines, the identity the repository already uses (`git log` shows it). History
  before `v0.1.5` carries `Signed-off-by` on 33 commits and attribution trailers on four; it stays as it is (A4-7).
- **Scratch is `docs/_scratch/`** (gitignored). Throwaway programs and reproductions go under
  `docs/_scratch/<your-label>/`, against a COPY made only with
  `git archive HEAD | tar -x -C docs/_scratch/<your-label>/src`, followed by `git init -q` and one commit **inside the
  copy**. For a **blind** lens the copy is made with `git archive HEAD -- . ':(exclude)docs/audits' | tar -x ...`, so the
  earlier results are not in it. List only your own label directory under `docs/_scratch/`, never its parent: other
  agents' work and the owner's drafts are there. Never `cp -R` the repository or a worktree: a copied worktree's `.git` file points back at the real
  repository. Because scratch is inside the repository, a git command run in a copy that has no `.git` of its own
  would act on the real repository: before any git command in scratch, run `git rev-parse --show-toplevel` and
  confirm it prints the copy's own path, never the repository's. Never edit the repository unless your task says
  you are a writer in your own worktree.
- **The gate runs in a fresh worktree, never in the checkout that holds scratch.** `hack/gate.sh` walks the whole
  tree with `gofmt -l .` and a `grep -r` for `InsecureSkipVerify`, so a mutant or a probe left in scratch (or another
  worktree under a dot directory) fails it. A fresh worktree has no scratch. It does carry a copy of `docs/audits`, so
  **remove every gate worktree before a blind lens starts.**
- **Concurrency.** Run at most six lenses at once on the Mac (batch the rest): twelve exhausted its ephemeral ports and
  failed timing-sensitive tests at W1, and the load makes every "fails once" claim harder to read.
- **Containers.** Apple's `container` CLI runs linux/arm64 containers. Cross-compile on the host
  (`CGO_ENABLED=0 GOOS=linux GOARCH=arm64`), run the binary in the container, and do not build inside it. Name every
  container for your run and **remove every one you create, even on failure**; your report lists the `container ls -a`
  output from before and after.
- **Linux.** The remote hosts and their rules are section 0a; their addresses are given at launch and never enter
  the repository. Anything a real disk would answer that those hosts cannot (a host-level power loss, a full file
  system on a different filesystem type) is recorded in `untestable-without-x.md`.
- **Keys and tokens.** Every key, token and bindings file you make is made in scratch for the run. Never print a
  private key or an unredeemed token into a report; quote its public name (the 64-hex pin) instead.
- Label each claim at the claim: verified (you ran it or read the exact lines), reported (a document says it, name
  it) or inferred (say from what). Cite file:line from the tree as it is now.

**Held for the owner.** A finding whose fix would change any of the following is verified like any other but **not
applied**: a stored or wire format; a route, status code, error code or header; an exported API; the configuration,
access or bindings file; a CLI verb, flag, output or exit code; a default limit; a numbered decision or a guarantee.
It is written to `docs/audits/decisions/stage2-owner-decisions.md` with a recommended answer and the fix written out.
Decisions 2, 3, 12, 18, 19, 25 and 27 are the owner's own: evidence against one is reported, never acted on.
Everything else that survives the skeptics is fixed, CONFIRMED or PLAUSIBLE; REFUTED findings are recorded.

## 3. The machinery of a pass

Every audit pass has the same shape; only the lenses differ.

1. **Audit.** Several report-only auditors run concurrently, one per lens. Where a lens is *blind* (the default for
   A1, A3 and the A5 enumeration), the auditor is told:

   > You are an independent auditor with fresh eyes. Do NOT read anything under docs/audits/, nor docs/_scratch/ other than your own label directory, nor tag messages, nor git log messages about earlier audits (use git log only with a path filter): those are earlier results, and the value of this pass is that you reach conclusions on your own. When you search with grep -r or find, exclude docs/audits and docs/_scratch. docs/design/ (the spec), the other docs and the code are yours to read. Report-only: you edit nothing in the repository.

   Lenses marked *not blind* read the earlier records because their job needs a baseline or a yardstick.
2. **The finding form.**

   > Write every candidate as an argument a skeptic can attack one field at a time: claim, grounds (file:line, or the reproducing program and its output), warrant (why the grounds entail the claim), backing (the guarantee, decision, protocol section or rule that licenses the warrant), rebuttal (the specific condition under which the claim does NOT hold; mandatory: a HIGH-confidence candidate with no honest rebuttal is downgraded). Give a concrete failure scenario for anything about correctness or security: who the actor is (a stranger on the network, an enrolled principal, another principal, a process on the relay host, the relay as seen by a client), the requests and state, then the wrong outcome. Set semantic=true when the fix would change anything in the "held for the owner" list. List the checks you ran that came out clean; an unlisted area will be read as not looked at. If you bound your coverage, say so. Return few, real candidates, not many speculative ones.

3. **Triage.** One agent merges duplicates (independent re-discovery is evidence) and compares each item with the
   record of the earlier passes: *prior-fixed* (and checks the fix is in the tree), *prior-refuted*,
   *prior-held* (an entry of `decisions/stage2-owner-decisions.md`, answered or not: listed with the owner's answer and
   not re-litigated; an answered entry is also checked in the tree like *prior-fixed*, and one the tree does not show
   applied is *new*), *prior-deliberate* or *new*. Everything in the "what is open on purpose" list of `audit-second-pass.md` (items 8
   to 12 there), the live tier's flake rule (decision 84) and decisions 83 to 94 (the owner's, one of them a recorded
   rejection) is *prior-deliberate*. Items already refuted or decided are listed, not re-litigated.
4. **Verify.** Each new item goes to independent `audit-skeptic` agents that see only the claim and the code and are
   told to **refute, defaulting to refuted if uncertain**. *bug, security, compat, degradation* get REFUTE and
   REPRODUCE (a throwaway program or a real request against a relay built from a copy; CONFIRMED requires a
   reproduction). *perf, simplify, dedup* get REFUTE and LOAD-BEARING (performance claims carry a before and after,
   six runs, ranges not means). *doc, gap, hygiene, supply-chain* get REFUTE and DOC. *test* gets REFUTE and TEST-GAP
   (apply the mutation the claim describes; if the suite already fails, it is refuted). A split vote goes to an
   arbiter that does not simply side with the majority.
5. **Fix, serially.** One finding at a time, by an `audit-fixer` in a fresh worktree on a branch named for the
   finding: the regression test first, shown failing for the reason in the claim; then the smallest root-cause
   change, naming the least-code rung it stopped at; documents kept true (`docs/reference.md` regenerated if a verb
   or a configuration field changed); one commit. A **fix-skeptic** (a new agent, told to refute the fix and default
   to "not fixed") checks: the test fails without the fix; root cause and not only the reproduction (a sibling
   route, the shipper as well as the producer, the CLI form); behaviour preserved (the full gate, golden bytes
   unchanged, `go doc -all` of the exported packages diffed); no new gap; reachable from a real request. Outcomes:
   **FIXED-VERIFIED**, **FIXED-UNPROVEN** (say which check could not run) or **REJECTED** (reworked once, then held,
   never merged). Fixes never run in parallel.
6. **Gate.** After a pass's fixes, the whole gate runs (section 4), in a fresh worktree. Red means a repair agent bisects and repairs or
   reverts; red after that stops the run for the owner.
7. **Record.** The pass's findings land in `docs/audits/` with every verdict, reproduction, disposition and
   fix-skeptic outcome, a coverage statement (checked and clean, not covered, any auditor that did not return) and
   no silent caps. Finding ids are the pass and a number (`A3-7`, `L3b-2`), cited as text.

**Record layout.** Keep the layout the A1 record established. `docs/audits/` was flat at v0.1.5, so W1 moved it to
quill's layout in one documents-only commit, with every link updated (in `decisions.md`, the README, the user
guide, the other audit records and this file): `README.md` and `summary.md`; `reference/`
(threat model, format compatibility, benchmark baselines, test ledger, harness inventory, TLS exceptions,
untestable-without-x); `passes/` (one record per pass); `decisions/` (the ledger of held items).

## 4. The gate

On macOS, and on Linux (the owner's host, or a container where the record says so), on the same commit:

- `hack/gate.sh` with `FUZZTIME=20s`: gofmt, vet, build, `test -race`, staticcheck, deadcode, every fuzz target
  (18 at v0.1.5; `hack/fuzz.sh` finds them), `go mod tidy` with no diff, the module graph exactly this module plus quill, and no line setting
  `InsecureSkipVerify` without its `tls-exception: #N` marker;
- `govulncheck` (reachable findings fail);
- the crash suite (T6) at its full count, and the full-suite race run three times (`-count=3`);
- the examples run, and `build/quill-relay --dev` with its checksums and SBOM;
- the live tier at 3 and at 8 edges (T25), with no container left behind;
- a screen of tracked files and commit messages for the names the project never uses (the owner's list, section 0),
  and for hosts, addresses and personal paths.

`govulncheck` runs at the version and for the four targets the CI workflow pins (linux and darwin, amd64 and arm64).

**Reading a red gate.** `hack/gate.sh` stops at its first failure, so after a red run the steps that did not run
(staticcheck, deadcode, the fuzz targets, the tidy check) are run individually and reported; none is assumed. Two
timing-sensitive tests flake under load on the 2-vCPU hosts and predate stage 2: `server.TestReadBounds` ("reads still
waiting after Close") and `client.TestStreamAppend` ("deadline exceeded after 0 requests"; 4 failures in 300 runs alone,
on the Linux host, on `v0.1.5` and on the tree after W1 alike). The rule, in the spirit of decision 84 for the live
tier: a red step on one of these two tests is reported verbatim, then the test is run alone 50 times at the commit and
at `v0.1.5`, interleaved, on the same host; if it fails on both at comparable rates it is a **known flake**, the gate
is re-run, and the gate is **green if one of up to three consecutive runs passes in full** (all runs reported, red ones
included). One more failure is of this class: the client's crash test over the network (`client.TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce`) failing with `bind: address already in use` under
`go test ./...`, where another package's test took the port the test had just picked and was about to rebind (seen
once on the Linux host at the close of W1, with the test file identical to `v0.1.5`; inferred from the error text, not
reproduced). Run alone it cannot happen, so the 50 alone runs do not apply: report it verbatim and re-run under the
same three-run rule. A failure of any other test, or of either timing test at a clearly worse rate than the baseline,
is red, and a red that is not a flake is a defect in the tree: the close of W1 found one, a test of A1-32 that read
the relay's own line "stopping: before serving" as proof that it had served, and fixed it. A known flake is a finding
for L1 and L2, never skipped, and no timeout is lengthened to hide it.

## 5. Waves and lenses

### W1 — A1 round 4 with A2, then A4 (run at the start of stage 2; the lens text below is kept as the text of record)

Outputs: one synthesis and one record per dimension, and `supply-chain.md`.

#### `A-simplify`

Dimension A. Read every non-test .go file. Find code more complex than necessary that has a behaviour-preserving simpler equivalent: convoluted control flow, redundant checks, hand-rolled logic the standard library replaces, limits and options nobody reads. Apply the least-code ladder. Per finding: file:line, current shape, simpler shape, equivalence argument, risk, lines saved. Call out what looks reducible but is load-bearing (the linger before Sync in server/topic.go, the size-and-mtime comparison of the bindings file, the split of Close and end on a connection), and why.

#### `B-dedup`

Dimension B. Find recurring patterns factorable into one helper: decode-and-validate, the temp-fsync-rename write (checkpoint, bindings, key file, shipper state), error-to-status mapping, flag handling across the three commands, TLS configuration built in more than one place, test helpers repeated between server, client, ship and the commands. Per cluster: all occurrences, the single helper, lines saved, and any subtlety that makes merging unsafe. Include a "considered and not recommended" list.

#### `C1-ingest-and-rebuild`

Dimension C, the write path. Read closely: server/topic.go, storage.go, rebuild.go, server.go, internal/streams, internal/wire/append.go and checkpoint.go, envelope, internal/codec. Hunt defects against G1–G4 and decisions 5–8, 14 and 75: a record acknowledged and not durable; a record stored twice (two copies of a request racing; a retry across a storage failure and reopen; a retry across a relay kill at every point between append, Sync, checkpoint write and ack); a duplicate acknowledged before the original is durable; the mark advanced for a record that never reached the disk; gap recording; sequence overflow near 2^63; the checkpoint (older than the head, ahead of it, another log's, damaged, written during a reload); a rebuild that meets a retention gap; stream-table eviction of an active stream; the linger (can a request wait for ever; can it be acknowledged on another request's failed flush); a topic closing or removed mid-request. Concrete failure paths only. Do the optimisation half too.

#### `C2-reads-leases-limits`

Dimension C. Read closely: server/read.go, lease.go, http.go, serve.go, server.go (Reload, Stat, Check). Hunt: a read that skips a gap or returns records past the durable head; long-poll wake-up and cancellation, and the bound on waiting reads; a lease held past its time, two holders of one consumer, a commit without the token, the quill consumer lock leaked on expiry, release, reload or Close; a consumer ahead of its log; every limit in scope.md checked before the body is read; the connection limits and the unauthenticated timer (leaks, a connection counted twice or never released); Reload racing requests (a topic removed under a read, a lease, a failed log reopening); goroutines and timers after Close.

#### `C3-clients-and-shipper`

Dimension C. Read closely: client/*.go, ship/ship.go, cmd/quill-ship. Hunt against G5, G6 and decisions 9, 10, 17 and 21, and the client's retry rules (T13): a record lost or resent under every answer (200, 4xx, 413, 429, 503 with Retry-After in both forms, a cut connection before and after the ack); the buffer bound and ErrBackpressure; batch halving; Close racing Append and Sync; the shipper's commit only after an ack; a kill between ack and commit; a wiped edge, a restored edge, a rewind seen at start and in an ack; an edge gap shipped across; Follow resuming after a gap; a consumer's lease lost mid-read.

#### `C4-keys-enrolment-access`

Dimension C. Read closely: internal/keys/*.go, server/keys.go, enrol.go, access.go, auth.go, client/identity.go, internal/keystest. Hunt against decisions 18, 27 and 63–74: a request served for a key that is not bound, is revoked, or is past its grace; the bindings file (lost update between the relay and the CLI, a partial write seen, a reload that misses an edit, unreadable meaning 503 and never 401 or 200); token single use under concurrent redemption, expiry, canonical parsing; rotation of a client key and of the relay key at every step, including a client that sleeps through a step, and whether any sequence locks a legitimate client out or leaves a retired key usable; revocation following rotated keys; the access rules (prefix and `*` matching, the order of authorisation and topic lookup, reload). Check that nothing but `*Keys` can authenticate outside a test binary.

#### `C5-concurrency-and-crash`

Dimension C, cross-cutting. Every field touched by more than one goroutine and what protects it; lock order between a topic's mutex, the stream table, leases, the limits and Reload; Close and Reload racing everything; check-then-act against the file system (bindings, checkpoints, key files); timer and goroutine lifecycles; channel closes. Write throwaway programs under the race detector to confirm anything you claim.

#### `C6-daemon-and-commands`

Dimension C. Read closely: cmd/quill-relayd, cmd/quill-relay, internal/config. Hunt: configuration accepted that should be refused and the reverse (duplicate names, unknown fields, zero and negative values, durations); `-check` touching the root; signals during start-up and during shutdown, a second signal, SIGHUP with one of four files bad; the non-blocking logger (what is dropped, is the count reported); exit codes against the documented ones; number and time parsing in every verb; `-json` output valid for every byte value; nothing in a payload reaching a terminal raw; `enrol` and `rotate` leaving key files in a usable state when interrupted at each step.

#### `D1-user-docs` and `D2-design-docs`

Dimension D. D1 cross-checks every concrete claim in README.md, docs/introduction.md, executive-summary.md, userguide.md, architecture.md, reference.md (regenerate it and diff), examples/README.md, every doc comment and every usage string against the code, and **runs** every command and example in a scratch directory against built binaries. D2 does the same for scope.md (every guarantee and every row of the limits table), decisions.md (every row that states a behaviour, number or default), protocol.md (byte layouts, routes, the status table row by row, the headers) and the build prompt's out-of-scope list. For each guarantee, state the mechanism and the T-number meant to falsify it, and check the test really asserts it. Per drift: which side is wrong.

#### `supply-chain` (not blind)

The house A4 pass, report-only. (1) go.mod and go.sum: the module graph is this module plus quill; `go mod verify`; the quill version pinned is a tag, and what has changed in quill since (read its changelog: does a later fix bear on the relay?); the go and toolchain lines against advisories (run govulncheck, report reachability); the toolchain pin agrees across go.mod, hack/gate.sh, build/quill-relay and the CI workflow. (2) Build and release: build/quill-relay refuses a dirty or untagged tree; -trimpath, version stamping, cgo off; build the same tag twice at two paths and compare checksums; the SBOM lists exactly what reaches each binary and is valid CycloneDX; SHA256SUMS. (3) CI: every action pinned by commit SHA matching its stated tag; token permissions; the required check not skippable; dependabot's scope. (4) Public-release hygiene: the names the project never uses, in tracked files and in every commit message; personal paths, hosts, addresses (none are expected at v0.1.5; confirm); secrets and any key or token material in testdata (every such file must be a test key made for the purpose, and say so); LICENSE and SECURITY state (report what a public flip needs; no CHANGELOG is kept, by the owner's decision: release notes live in the annotated tag message and in `release-v0.2.0.md`); .gitignore against what is tracked; file modes.

### W2 — A3 and A6

Both audit and verify concurrently against the post-W1 tree, then fix one pass at a time: A6, then A3.
Outputs: `threat-model.md`, `format-compatibility.md`, and the harness `hack/skew.sh`.

A3 models first, once, before its lenses: assets (acknowledged records and their order; the attribution of a record
to a principal; the relay's and each client's private key; unredeemed tokens; the bindings and access files;
consumer offsets; the relay's availability; the edge logs), adversaries (the five actors below), and trust
boundaries. Every CRITICAL or HIGH is reproduced with real requests against a relay built from a copy. Each finding
carries an attack scenario: attacker position, steps, impact.

#### `A3-stranger` — a peer with no enrolled key

Attack everything reachable before authentication: the handshake (certificate shapes: wrong key type, small-order points, several certificates, huge chains, expired, a certificate naming another's key without its private half); whether any answer, timing, connection behaviour or log line differs for an enrolled and an unenrolled key (the oracle question: build the positive control first, then measure); the enrolment route (token guessing against the rate limits per address and overall, the uniformity of the refusal in body, status, headers and timing, a token replayed, redeemed with a different key, redeemed concurrently, a legitimate client's enrolment blocked by a stranger spending the global budget); what a stranger can hold (connections per address and in all, IPv6 prefixes, slow handshakes, slow headers, slow bodies, HTTP/2 streams, settings and resets, the unauthenticated timer); whether a request body is read, a topic looked up or a file touched before the key is known; TLS configuration (1.3 only, no tickets, no renegotiation, ALPN) as the listener really presents it, checked with a real client, not by reading the struct.

#### `A3-principal` — an enrolled principal attacking the relay and other principals

Attack: records attributed to another principal or stream; reading, listing or inferring a topic, stream, consumer or lease it may not use, including through error text, status differences and timing (403 against 404); every access rule bypass (prefix edges, case, encoded path segments, a topic named like a route, a consumer name with separators); another principal's lease taken, renewed, released or its token guessed; the stream table filled so that other principals are refused or evicted, and whether per-principal limits really isolate; a mark poisoned so that a later legitimate record is skipped; resets and protection without the permission; requests built to cost the relay far more than the sender (many tiny records, the largest request, long polls, waits, a read at a pruned range, reads that scan); allocation from declared counts and lengths in every decoder; integer overflow in sequences, sizes and waits; a panic reachable by any authenticated request (drive each route with a fuzz-style client for several minutes); rotation abused to keep more keys than allowed or to outlive a revocation.

#### `A3-relay-host` — the relay's file system, another local user, and the operator's tools

Attack: modes and ownership of the root, `.relay`, the bindings file, checkpoints, key files and their lock files as really created under a permissive umask; symlinks, hard links, FIFOs and devices in place of each (does an open follow or block); a checkpoint, bindings file, access file or configuration with hostile contents (every field out of range, duplicate names, huge numbers, deep nesting, a very large file); another local user holding or poisoning a lock; the CLI's `enrol issue|bind|revoke|list` racing the relay and each other; a token or private key reaching a log line, an error, `ps`, the SIGUSR1 state dump or a world-readable file; a restored or copied root (old bindings bringing revoked keys back: what does the documentation promise); a local quill reader on the relay host seeing what the access file denies it remotely (by design, but is it said).

#### `A3-hostile-relay` — a client, shipper or CLI facing a hostile or impersonated relay

Attack the client side: the pin check (a relay with another key, a man in the middle replaying the real certificate without its key, the two-pin window during rotation); `Relay-Next-Pin` (can anything but a relay that has proved a pinned key change the pins; a 200 from an intermediary; a malformed, repeated or oversized header; pins rolled back); the key file's update (atomic, locked, never left unusable, never downgraded); the enrolment token's embedded address and pin (a token crafted to send a client elsewhere); what a hostile relay can make a client do (a huge or endless response body, a Retry-After of years, redirects, a 413 loop that shrinks batches to nothing, acks for sequences never sent, a mark above the edge head to trigger a rewind stop, frames that decode to more than the limit); whether the shipper can be made to commit past records the relay never stored. Every `InsecureSkipVerify` in the module against docs/audits/reference/tls-exceptions.md.

#### `A3-records-as-input` — record bytes crossing into output

Payloads are opaque but reach the CLI's output, the `-json` form, logs and local readers of the envelope. Attack: every byte value, invalid UTF-8, U+2028, bidi controls, ANSI and OSC sequences through every printing path; principal, topic, consumer and reason strings chosen by a client reaching a log line or a terminal; envelope decoding of hostile stored bytes by a local reader (a damaged log, a log another program wrote).

#### `A6-inventory-and-pins` (not blind)

The house A6 pass, report-only. Inventory EVERY artifact whose bytes outlive the process or cross a version boundary: the stored envelope; the append request and the ack; record frames; the error body and its codes; the checkpoint file; every JSON control body; the routes, status codes and headers (including `Relay-Next-Pin` and `Retry-After`); the bindings file; the key file; the enrolment token; the access file; the daemon's configuration; the stream ID a shipper derives from an edge log; the pin as the name of a key; the CLI's text and `-json` output and exit codes; and the quill formats the relay depends on at the pinned version. For each: does it carry a version; is an unknown version refused loudly; what change would decode as a wrong value and be accepted; the blast radius; whether mixed versions are the normal state (for a relay with many clients upgraded at different times, yes). Then the pins: a golden test beside each encoder, with pasted bytes not computed from the code under test. Mutate in a scratch copy (reorder two fields, change a constant, a width, a JSON name) and confirm each golden FAILS; record each mutation and result. Does the failure message say what was done and forbid re-recording? Decode a golden by hand against protocol.md.

#### `A6-skew-run` (not blind)

The real run. Build all three commands from tag v0.1.0 and from HEAD. Decisions 83 to 94 changed behaviour on purpose since v0.1.0 (the `limits.concurrent` default, the bounded wait for a slot, 408 `request_timeout`, `Retry-After` handling, the shipper's resend after a relay restore): classify each divergence against them before filing it, and against every answered entry of
`decisions/stage2-owner-decisions.md`, which changed behaviour on purpose after `v0.1.5` (read the entries: a stored
format, refusals and statuses, configuration rules and CLI parsing are among them). Using only the binaries (and small throwaway programs against each version's library where the CLI cannot express it), in BOTH directions: (1) old producer, shipper and reader against a new relay, and new against old: records of every size class, a duplicate request, a gap, a 413, a consumer leased, committed and resumed; (2) a relay upgraded in place over a root the old one wrote (topic logs, checkpoints, bindings with unredeemed tokens and keys mid-rotation), then downgraded again: every mark, binding and consumer offset intact, and a retry sent before the upgrade deduplicated after it; (3) the relay killed mid-request under one version and started under the other; (4) enrolment and rotation begun under one version and finished under the other, at each step; (5) key files and tokens written by one version's CLI and used by the other; (6) the access and configuration files of each version given to the other (does the strict decoder turn a new field into a refused start, and does the documentation say what an upgrade order must be); (7) quill skew: an edge log written by a newer quill tag than the relay pins, shipped by this shipper; a local quill reader of a different quill version on the relay's logs. Report each experiment with exact commands and output. A divergence, a wrong value accepted, a crash or an undocumented incompatibility is a candidate with its reproduction.

`hack/skew.sh <refA> <refB>` is then written from the experiments that can be automated, exits nonzero with the
evidence on any divergence, and is reviewed by an agent that must see it fail under an injected format change.

### W3 — A5 silent degradation

Output: `silent-degradation.md`; the ledger is the artifact.

**Step 0, blind: enumerate the guarantees.** Read scope.md, decisions.md, protocol.md, README.md, the user guide, every flag's and configuration field's documentation, and the exported doc comments. Enumerate every guarantee the relay, the client library, the shipper and the commands advertise or imply: G1–G10, and every promise a flag, limit or field makes. For each: an id, the promise in one sentence, where it is stated, and the mechanism. Expect 35 to 60 rows. The list is split into groups, one lens each.

#### `A5-group-N` (not blind)

The question for every guarantee: in what state does the relay (or the shipper, or a client) KEEP RUNNING, KEEP ANSWERING and have STOPPED providing this guarantee, and COULD AN OPERATOR TELL from what is exposed: status codes, error bodies, `Stat`, the `stat`, `streams` and `consumers` verbs, the SIGUSR1 dump, logs, exit codes? Not a crash audit. States to try at least: a topic marked `dedup_incomplete` and still accepting; a checkpoint that has stopped being written; a topic log failing and reopening in a loop; a stream evicted and returning as new; the stream table full for one principal; a shipper stopped by a rewind and still running; a shipper far behind while edge retention deletes what it has not sent; an edge gap shipped across; a producer's buffer full, or a producer that died with records unacknowledged; a lease expiring under a slow consumer that goes on reading; a consumer released by `ConsumerTTL`; the bindings file unreadable; an access file that failed to reload while the old rules stay in force; a reload applied in part; a relay key rotation left half done; a client still using a key in its grace period; the enrolment budget spent by strangers; the non-blocking logger dropping lines; refusals logged at most once a minute hiding a flood; the linger adding latency with one slow disk; a relay at its connection limit refusing its own operator. Distinguish ABSENT from ZERO. Mark every state OK (a signal an operator could act on), LOG-ONLY or NONE. Reproduce each degraded state you claim by execution: drive a relay built from a copy into it and print what an operator can see. Candidates are the LOG-ONLY and NONE states, with the signal that should exist (semantic=true if it changes `Stat`, an output or the protocol). Return the COMPLETE ledger, including the OK rows.

### W4 — L1, then L2

Outputs: `verification-optimization.md`, the test ledger and `untestable-without-x.md` updated, a defects log, a
harness inventory, and a mutation record. Benchmarks are never timed while another lens loads the machine. A
benchmark regresses when the median of six runs is more than 10% worse and the ranges do not overlap; an optimisation
is kept only if the gain is outside run-to-run noise and nothing else regresses.

#### `L1-comments` (three lenses: server; client, ship and the commands; internal/* and envelope)

Extract every comment, doc comment and usage string and check each claim against the code path it describes: trace one concrete input by hand or run it; "never", "always" and "must" hold on every path; units and boundaries; every exported identifier documents its contract. A stale or misleading comment is a finding (kind "doc"). Report comments checked per file.

#### `L1-dead-and-debt`

Run vet, staticcheck and `deadcode -test` as the gate pins them, then look beyond: functions only tests call, branches no path reaches, fields written and never read, limits and configuration fields never consulted, skipped tests (why, and is the reason still true), tests that assert nothing, TODO text. For each, whether it is safe to delete.

#### `L1-operational` (not blind; macOS, then Linux)

Run and report the real outcome of: the full suite under the race detector with a count of tests run, passed and skipped (every skip with its reason; `TestLive` skipping is expected and is run in W5); the suite at `-count=5`, and with GOMAXPROCS=1 and 8; coverage per package and the ten least covered non-trivial functions; `BenchmarkIngest`, `BenchmarkRead` and `BenchmarkFollow` at `-count=6` against docs/audits/reference/benchmark-baselines.md; every fuzz target for three minutes, one at a time. A test that fails once is a finding with its output (run it 50 times). **On the Linux hosts, re-run the three benchmarks against the baseline already recorded on a real disk** (`benchmark-baselines.md`, decision 82), with the fsync time measured again, and say whether anything moved against decision 19's target and the 1 ms linger of decision 75.

#### `L1-optimisation` (not blind)

Profile, do not guess: ingest at 1, 10 and 100 senders with 1 and 100 records a request; the linger and the flush (is 1 ms right when an fsync takes 0.2 ms instead of 13); the per-request stat of the bindings file; TLS handshakes and connection reuse in the client and shipper; a read near the head and far behind it; an idle follow; start-up rebuild of a topic with millions of records and a stale checkpoint; the stream table at its limit. Propose only changes whose gain is MEASURED in a scratch copy and that preserve the bytes and documented behaviour. An fsync is a durability matter: never propose removing one. Also report what is bound by the platform, so nobody chases it.

#### `L2-coverage-ledger` (not blind)

Produce your own ledger from the code and compare it with docs/audits/reference/test-ledger.md and T1–T26: function-level coverage per package on both platforms; for every uncovered non-trivial branch, whether it is an error path nothing triggers, a platform branch, a path needing a seam that does not exist, or dead. Findings are uncovered paths that carry risk to a guarantee, each with the exact test to write. Note that `client`'s enrolment and rotation are exercised from `server`'s tests, and say whether that leaves a gap. List every vacuous test.

#### `L2-mutation` (not blind; four lenses: ingest, rebuild and streams; reads, leases, limits and reload; keys, enrolment and access; client, ship and the commands)

Hand-written textual mutants, one production change each, about 100 per lens, chosen by RISK: off-by-one in marks, bounds and sizes; a flipped or dropped check; a dropped error; a removed Sync, rename or lock; the order of append, Sync and ack; a status code changed; an authorisation check moved after the topic lookup; a pin comparison weakened; a grace or expiry comparison flipped; a limit read after the body. A small runner applies one mutant to a copy, builds (a mutant that does not build is rewritten, never counted), runs the packages that exercise the file, and records KILLED, SURVIVED or TIMEOUT. Judge every survivor by reading: EQUIVALENT, UNOBSERVABLE or a REAL GAP. Findings are the real gaps, with the mutant as grounds and the killing assertion as the fix. Report the score before any fix. The build's own mutation results (phases 5–7 in the ledger; phases 1–4 were not kept) are a baseline to beat, not to trust.

#### `L2-invariants-and-fuzz` (not blind)

(1) Fuzz inventory: every function that parses bytes or crosses a trust boundary must have a target with explicit invariants, seeded from real data. Start from the 18 that exist (the wire decoders, the token, the sum, the error body, the key file, the bindings file, the access file, the configuration, `Retry-After`, the record printer) and name what has none; check at least the route and query parsing, the `Relay-Next-Pin` header and the CLI's number and time parsing. Propose each missing target. (2) Resource bounds: take every row of scope.md's limits table and try to exceed it with a throwaway client under the race detector while sampling the relay's memory, descriptors and goroutines; then check an existing test asserts it. A violated bound is a bug; an unasserted one is a test finding. (3) Isolation invariants: one principal's load never refuses another below the global limits; a read never blocks ingest; nothing is acknowledged before Sync; no handler touches a topic before authorisation. Try to violate each.

### W5 — L3 (narrow) and L3b

Outputs: `live-integration.md` (what the tier proves, the platform constraints, and what it does not reach) and the
harness inventory. Every defect a live run finds is distilled into a hermetic regression test by the fix that closes
it: live finds it, hermetic locks it down.

The rules (the house L3b rules and decision 81): run above the minimum topology; assert what only the new state can
satisfy, absence as well as presence; establish the fault before claiming anything about it (a probe must see a
program running before its report that the program is gone is believed; count the kills); use the client an
application would use; kill the process, not the machine, and restart it in place; a crash and a full disk are
different failures; every run's data is unique; every container is removed.

#### `L3b-harness-review` (first, alone)

Attack `live/` itself before anyone relies on it. For each scenario in `live/live_test.go` (count them first), inject the fault it is meant to catch into a scratch copy of the product (acknowledge before Sync, skip the duplicate check, drop the pin announcement, ignore a revocation) and confirm the scenario FAILS. A scenario that cannot fail is a finding. The payloads do not carry the scenario; say whether any assertion is weaker for it, and propose a change if so.

#### `L3b-topology` (not blind)

Run the tier at 3 and 8 edges, then raise it: as many edges as the machine holds toward decision 19's hundred principals (say how many ran); several remote consumers at different offsets; direct producers beside the shippers; an operator loop running `stat`, `streams`, `consumers`, `enrol list` and SIGUSR1 throughout. Then the faults: at least 200 relay kills with every writer retrying; shipper kills between ack and commit; an edge wiped and an edge restored under load; a consumer killed mid-commit; a lease stolen attempt; revocation of a key in use; both ends' key rotation under load, with one client held down through a step; SIGHUP reloads adding and removing a topic under load; the relay's root filled (a small volume: a full disk with live clients, then space freed); a clock step on the relay and on an edge. For each: what it asserted, what it observed, the command to repeat it, and the fault counts.

#### `L3b-network` (not blind)

Faults between hosts, as far as the container runtime allows: the relay's address unreachable and back; a connection cut mid-request and mid-response; many edges reconnecting at once after a relay restart (do they all get in under the connection and concurrency limits, and how long does it take); a slow link if any shaping is available. What cannot be produced on this machine goes to `untestable-without-x.md` with the reason.

#### `L3-real-hosts` (not blind; the hosts are supplied, section 0a)

The built release binaries, not test binaries: `quill-relayd` on the host with a real disk; enrol from this Mac with the real CLI; the examples, a shipper and a consumer against it across the real network (the earlier runs and the WAN run are the baseline; extend them, do not repeat them); a restart of the daemon by its service manager (a unit file written for the run and removed after). Also the clean-room check: in a fresh container with no Go toolchain, each release binary prints its version and completes an enrol, append, read and commit cycle.

### W6 — A7 gap audit

Output: `gap-audit.md`. The yardstick is written first; then three sweepers; a skeptic rules on every gap. A gap's
fix may be to withdraw the promise.

**Step 0: the yardstick.** Trust nothing that says "done". Collect and QUOTE what "complete" was supposed to mean: G1–G10 and every limit in scope.md; T1–T26 and the phase deliverables in build-prompt.md, including both release stages; every decision that promises a follow-up or a later action; the README, the user guide and every flag's and configuration field's documentation; protocol.md's status table; TODO, "not yet", "later", "for now" in source, tests, documents and commit messages; the CI workflow, the build script, the examples; and the stage 1 and stage 2 audit records' own "held", "deferred" and "not run" lists. One numbered line per commitment with its source. Expect 100 to 180 rows.

**The sweepers**, each against the numbered yardstick, each naming the yardstick row and the search that came up empty: `A7-promised-built-wired` (is it implemented, called, the flag read, the limit consulted, the `Stat` field set); `A7-wired-verified-documented` (a test that reaches the path AND asserts its result; every behaviour, limit, status and message in the documents, correctly); `A7-operable-handed-closed` (an install and upgrade path, an upgrade order for relay and clients, sizing guidance, how to tell the relay is healthy, a runbook for each documented refusal and for a lost relay key, backup and restore of the root and what a restore does to revocations; and the release hygiene a green build never covers: LICENSE, SECURITY and CONTRIBUTING (no CHANGELOG is kept), issue labels and the branch ruleset that wait for a remote, the names the project never uses in files and in history, every figure that must be the relay's own measurement, and at least 15 stage 1 findings marked fixed verified by reading the code, not the ledger).

### W7 — A1 diff-scoped, A4 refreshed, L4, the critic

Outputs: `a1-diff-scoped.md`, a refresh section in `supply-chain.md`, `release-v0.2.0.md`.

- **`A1d-code`** (not blind): read the whole non-test diff `v0.1.5..HEAD` (the tag this stage started from) as a hostile reviewer. Does any change introduce a defect, break a guarantee, alter stored or wire bytes (goldens untouched?), change an exported API (`go doc -all` before and after) or a route, status, flag or output without the release notes saying so, or fix a symptom while the cause remains? Interactions matter most: two fixes touching the same lock, the same handler or the same file protocol. Run the race detector on the interacting packages ten times.
- **`A1d-tests`** (not blind): for every test added or changed in the diff, revert the production change it was written for in a scratch copy and confirm it fails; a test that passes without its fix is vacuous. Run each new test 50 times under the race detector and with GOMAXPROCS=1; look for dependence on timing, ports, the machine, or files and processes left behind.
- **`A1d-docs`** (not blind): the release notes (`release-v0.2.0.md`; there is no CHANGELOG file, by the owner's decision) list every user-visible change since v0.1.0 and nothing else; every amended decision matches the code; the audit ledgers match the tree (every "fixed in" commit is in the history; counts add up); protocol.md, the user guide and the regenerated reference still describe the code.
- **A4 refreshed**: the supply-chain lens again, recording only what changed since W1 (an advisory, a toolchain or quill release).
- **L4, the release rehearsal**, in a scratch clone and never in the repository: the release notes prepared and reviewed (a minor bump under the v0 policy; the exported API and the protocol diffed against v0.1.0 and v0.1.5; an upgrade note saying whether v0.1.0 clients work against a v0.2.0 relay and the reverse, from A6's run); the annotated tag created in the clone; the full gate and govulncheck on the tagged tree; `build/quill-relay` shown to refuse a dirty and an untagged tree, then building the four archives; checksums, SBOM and archive contents verified; the build repeated at another path for reproducibility; each runnable binary smoke-tested on macOS and in a container with no Go toolchain; a one-line rollback written; and the public-flip checklist recorded with its current state (LICENSE, notices, names in files and history, measured figures, SECURITY, repository metadata, branch protection, pinned CI). Nothing is pushed and no repository setting is changed.
- **The completeness critic**: a last agent reads every record and asks what is missing: a pass or lens not run, a claim no command backs, a source file no pass examined, a platform not exercised, a record that disagrees with the tree or with another record, a number that does not add up. It gives a verdict on whether the build is ready for the owner to review for a public release, and on what condition.

## 6. Harnesses

| Harness | In the repository | What it is for |
|---|---|---|
| `hack/gate.sh`, `hack/fuzz.sh` | yes | the commit gate and the fuzz budget |
| `live/` | yes | the container tier: relay, edges, shippers, consumers, kills, rotation, revocation |
| `hack/skew.sh` | built in W2 | a cross-version check between any two refs |
| Linux hosts and runner | **no** | the owner's hosts (section 0a); hosts, addresses and users never enter the repository |
| mutation runner | no | a throwaway script per lens, in `docs/_scratch/` |

Committed harness code is standard library and quill only, names no host, address, user or internal product, passes
the gate, and is reviewed by a separate agent that must see it **fail** when a fault is introduced.

## 7. What this does not do

- It does not push, create a remote, publish a release or change a repository setting.
- It does not create the `v0.2.0` tag. The rehearsal tags a scratch clone; the owner tags `main` once the records are
  reviewed and the final gate is green.
- It does not add a `LICENSE` or a dependency, and it does not change quill.
- It does not apply a held finding, and it does not reopen the owner's decisions.
- It does not prove behaviour on a host-level power cut (an abrupt guest-kernel stop is tested; the virtual disk's
  flush is the provider's), or on a disk it did not run on; what it could not reach stays in
  `untestable-without-x.md`, by name.

## 8. What to hand back

After each wave: the findings by verdict for each pass; what was fixed, with its fix-skeptic outcome and commit; what
was held, with the recommended answer for each; the gate's result on each platform it ran on, every run including the
red ones and the flake accounting of section 4; the containers created and removed; and anything in this prompt that proved wrong. After W7, also: the release rehearsal's result, the
public-flip checklist, the critic's list of what is missing, and a one-page `summary.md`.
