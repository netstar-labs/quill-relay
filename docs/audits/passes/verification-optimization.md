# L1 verification and optimisation: the pass record (wave W4, part 1)

*A point-in-time record. L1 examined the tree at `02d957f` (`main`, `v0.1.5-139`, committed 2026-11-24). Twenty-three fix commits then landed on it, and this record describes HEAD `e668467` (`v0.1.5-162`, 2026-11-25), the tree the final macOS gate ran on. Two more commits (L1-11 and L1-17, section 7.4) landed after it, on 2026-11-25; the counts below are of the 23, and section 7.4 gives the change.*

***This record is L1 only. L2 (the coverage ledger, mutation, the invariants and the fuzz inventory) is the second part of wave W4 and had not been run when this record was written (it has since: [test-benchmark-hardening.md](test-benchmark-hardening.md)); nothing here stands in for it.** The mutation sample in section 3.5 is one L1 lens's own twelve one-line changes, not an L2 mutation run, and the fuzz run in section 3.9 is a three-minute-per-target pass, not the L2 inventory.*

Labels, as in the earlier records: **verified** (run, or the exact lines read, by the party named; for the writer of this record the commands are in section 11), **reported** (a lens, a skeptic, an arbiter, a fixer or a fix-skeptic says it; the source is named), **inferred** (constructed; the basis is given). Unless a claim says otherwise it is *reported* from the party that produced it: this record was written from the lenses' reports and the workflow's data and re-ran none of them. Verdicts are CONFIRMED, PLAUSIBLE or REFUTED; the default verdict is refuted.

The lenses' evidence contained local paths, scratch labels, host names and addresses. In this record local paths are `<repo>` or `<scratch>`, the module path is `<mod>`, the two Linux machines are "host A" (the relay side, with the Go toolchain) and "host B" (the load driver, no Go), and a log line quoted as evidence keeps its form and loses only those. File and line citations are as the lens or skeptic gave them at `02d957f`; the 23 fix commits moved lines in many of the files named (section 7 lists them), so re-read a line before relying on one.

## 1. Summary

**54 items from 56 candidates (nine lenses, all returned). 52 are new and 2 are classed prior and held (L1-9, L1-15). Of the 52 new items, all attacked by skeptics, 42 are CONFIRMED, 9 PLAUSIBLE and 1 REFUTED (L1-13); the 2 prior items were not attacked because they repeat a held item of an earlier wave. 41 items have a fix on `main` in 23 commits; 6 are held for the owner; 2 had their fix rejected by the fix-skeptic and are not applied; 2 are confirmed and their fixes were not finished; 1 is refuted; 2 are prior.** The final macOS gate, `FUZZTIME=20s hack/gate.sh` in a fresh worktree of `e668467`, is green on its first run (section 10).

*Update 2026-11-30: the two items below whose fix the fix-skeptic rejected, L1-10 and L1-54, are no longer open work. L1-10 landed in `0aeb4ed` and `6cde44a` (three rounds of fix-skeptic in the closeout of that date; `6cde44a` was written by the driving session and not checked by a skeptic); L1-54 was closed as not done, by decision (the duplicates are left). The counts in this section are otherwise as of the record; section 20 of [test-benchmark-hardening.md](test-benchmark-hardening.md) has the commits.*

| Disposition | Items | Ids |
|---|---:|---|
| Fixed, one or more commits on `main`, fix-skeptic FIXED-VERIFIED | 30 | L1-1, L1-3, L1-4, L1-5, L1-6, L1-7, L1-8, L1-14, L1-16, L1-19, L1-31, L1-32, L1-33, L1-34, L1-35, L1-39, L1-40, L1-41 (in part), L1-42, L1-43, L1-44, L1-45, L1-46, L1-47, L1-48, L1-49, L1-50, L1-51, L1-52, L1-53 |
| Fixed, fix-skeptic FIXED-UNPROVEN | 11 | L1-2, L1-21, L1-22, L1-23, L1-24, L1-25, L1-26, L1-27, L1-28, L1-29, L1-30 |
| Held for the owner (section 6; ledger entries in [../decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md), "Wave 4 (L1)") | 6 | L1-12, L1-18, L1-20, L1-36, L1-37, L1-38 |
| Fix rejected by its fix-skeptic, not applied, open work (not an owner decision) at the record; **0 open of this kind since 2026-11-30** (L1-10 landed in `0aeb4ed` and `6cde44a`; L1-54 closed as not done, by decision) | 2 | L1-10, L1-54 |
| Confirmed; the fix was written but not finished or committed in the wave, open work | 2 | L1-11, L1-17 |
| Refuted | 1 | L1-13 |
| Prior, held (answered in an earlier wave; the measurement supports the held answer) | 2 | L1-9 (A1-3), L1-15 (A5, second pass M2) |

Verdicts of the 52 attacked (new) items: CONFIRMED 42, PLAUSIBLE 9 (L1-3, L1-5, L1-10, L1-14, L1-18, L1-19, L1-20, L1-44, L1-54), REFUTED 1 (L1-13). Final severity as the data gives it: medium 6 (L1-1, L1-2, L1-11, L1-22, L1-31, L1-32), low 37, info 9 (L1-3, L1-10, L1-13, L1-14, L1-20, L1-25, L1-30, L1-47, L1-48); L1-9 and L1-15 are info by triage and were not attacked. For L1-22, L1-31 and L1-32 the skeptics' own ratings were low; the final medium is the data's, and I report it as given. Kinds by triage: doc 31, test 6, perf 7, gap 3, hygiene 3, degradation 2, simplify 1, dedup 1.

Reading the numbers:

- **No benchmark regressed on either platform** by the rule "median more than 10% worse and ranges disjoint", and no fuzz target found a crasher in three minutes each (section 3). The full suite was green at `02d957f` in 7 of 9 invocations of `go test ./...`; the two red ones are known tests (section 3.4). Every figure in section 3 is of `02d957f`, before the fixes; the one after-the-fix suite figure is the gate and a `-race -count=3` run on `e668467` (section 10).
- **The three known timing-sensitive tests were each examined and each is now a finding** (L1-1, L1-2, L1-3). `server.TestReadBounds` is a defect of the test, not of the relay: it failed 35 of 50 alone at `GOMAXPROCS=1`, and 43 of 50 and 0 of 50 in the fix-skeptic's before and after runs; fixed (`0f57edf`). The network crash test's `bind: address already in use` happened once in 21 iterations of `go test ./...` and never alone; its cause is **inferred**, not observed, so its fix (`2788d21`) is FIXED-UNPROVEN. `client.TestStreamAppend` did not fail in 300 runs per commit under six conditions; its mechanism was reproduced only by injecting a 70 to 100 ms first-handshake stall, and the test was changed so that stall cannot fail it (`ec2ba49`).
- **Most of the wave is wording.** 31 of the 54 items are documentation: a comment, doc comment, error text or usage text that says more or less than the code does. 27 of those landed, in comment-only or documentation-only commits (the other four, L1-12, L1-36, L1-37 and L1-38, are held). What the doc fixes could not touch, because it is a code token (a struct tag, an error or log string, a usage string), is listed in section 7.3 as open.
- **Two real code defects were found and fixed:** L1-47 (an error body's message or code cut inside a multi-byte character, so a decoded message could exceed its documented 512 bytes and a cut code made the body undecodable; `9a64fb7`) and L1-19 (K concurrent first requests on one client opened about K TLS handshakes, and at K of 200 or more the relay's own per-address bound refused some of them; `0b6e308`). A third change, L1-14, is a performance change to the code that decides what a relay forgets, applied with a differential test, and has no end-to-end gain to show (section 6.1 and the entry in 5.2).
- **Two confirmed performance changes were not on `main` when this record was written; both have landed since (section 7.4).** L1-11 (size the envelope buffer once: 124,620 to 207,800 records/s at 100 senders by 100 records on the Mac's real flush, reported by the ingest lens) and L1-17 (the start-up rebuild scans instead of reading: about 22 to 24% faster at one million records and 98% fewer bytes allocated, reported by the fixer) had been written and measured and the fixers were cut off before committing; a second fix pass re-did and re-measured both (`39707ed`, `6c9d085`).

## 2. Method

1. **Nine lenses**, each reporting only (no lens changed the repository), on macOS (an Apple M2 Pro, 10 logical CPUs, go1.27.4) and, for two of them, on host A, a 2-vCPU virtual machine (Ubuntu 24.04, kernel 6.8, ext4 on a virtual disk, go1.27.4):
   - *operational, macOS*: the full suite under `-race`, `-count=5`, `GOMAXPROCS` 1 and 8, coverage, and repeat runs of the three known timing-sensitive tests alone, 50 each, at `02d957f` and at `v0.1.5` (`3f76fc3`, 139 commits behind);
   - *benchmarks and fuzz, macOS*: six runs of each benchmark and a three-minute run of every one of the 18 fuzz targets;
   - *operational, Linux*: the same six-run benchmarks on host A, the disk and the linger probes, and the host's home listing before and after;
   - *optimisation, ingest* and *optimisation, reads*: where time and memory go, with interleaved A/B runs of each change tried, in scratch copies;
   - *comments, server*, *comments, client* (client, ship, cmd), *comments, internal* (everything under `internal/` and `envelope`): every comment block and usage string read against the code; 399, 423 and 395 non-test comment groups in the three, counted by `go/ast`, and the test files' comments read as well;
   - *dead code and debt*: the gate's static tools, typed scans for dead code, dead configuration and assertion-free tests, and a sample of twelve one-line mutations.
2. **Triage**, by reading only, merged 56 candidates into 54 items (L1-6 and L1-38 each merged two lenses' candidates; L1-15 names the reads lens as a second observer) and classed each against the earlier records and the numbered decisions: new 52, prior-held 2, prior-fixed, prior-refuted and prior-deliberate none. Items that touch a numbered decision, a CLI output or a wire or stored format were flagged semantic by caution. The prior reference of every item is in section 5.
3. **Skeptics.** Every new item was attacked by two skeptics, each in its own scratch copy of the tree; a split went to an arbiter (L1-2, REFUTED and CONFIRMED, the arbiter CONFIRMED). The two classed prior were not attacked.
4. **Fixes.** An item that was CONFIRMED or PLAUSIBLE and not flagged semantic was given to a fixer in a worktree (one commit, the finding id at the end of the subject, no trailers), and then to a fix-skeptic that ran six checks: (1) the test fails without the fix, or for a documentation fix the diff is comment-only and each claim is true against the code; (2) root cause, siblings and other places that say the same; (3) behaviour preserved, `FUZZTIME=0 hack/gate.sh` in a fresh worktree, golden bytes, `go doc -all` of the non-internal packages; (4) nothing deleted that something depends on; (5) for a perf fix, six interleaved runs before and after; (6) the documents say what the code does. Documentation items were batched by package. Outcomes: FIXED-VERIFIED, FIXED-UNPROVEN, REJECTED, HOLD, FAILED. A fix that was rejected was reworked once; 6 of the 23 commits are reworks (section 7).
5. **Gate.** `hack/gate.sh` was run by no lens; it was run by the fix-skeptics with `FUZZTIME=0` (which the script reports as `PARTIAL: fuzz skipped`, not a green gate) and, once, in full on the final head (section 10).

What the method cannot see: a state or file no lens was pointed at. Section 9 says what each lens did not cover.

## 3. The measurements

Everything in this section is of the tree at `02d957f`, before any fix, and is reported from the lens named (I re-ran none of it). Each lens ran from a fresh detached worktree or a `git archive` copy; none changed the repository.

### 3.1 The machines and how quiet they were

| | macOS (the build machine class) | host A (relay side) | host B (load driver) |
|---|---|---|---|
| CPU | Apple M2 Pro, 10 logical CPUs | 2 vCPU, AMD EPYC, Ubuntu 24.04, kernel 6.8 | same kernel; no Go |
| Disk | APFS, internal SSD; `F_FULLFSYNC` about 9 to 13 ms | ext4 on a virtual disk; append fsync median 0.44 to 0.49 ms | not used for timing |
| Go | go1.27.4 darwin/arm64 | go1.27.4 linux/amd64, from a toolchain under the run directory | none |
| Load before the timed runs | 1-minute 1.56 to 2.67 (benchmark lens, 5-minute figure 9.9 to 11.7 just before); 1.71 (operational lens) | 0.00 at the start; 0.09 immediately before the timed benchmark | 0.00 |
| Quiet? | **No.** A logged-in desktop session (a window server near 28% of a core, a chat client, a browser, an editor), and a file-system-events daemon near 100% of one core through the ingest and reads lenses' runs. Nothing of any lens ran alongside a timed run | Yes: only system daemons; each timed run waited for a 1-minute load under 0.10 and nothing was issued on the host during it | idle |

The desktop could not be made quiet and was not the lenses' to stop, so every macOS rate here is for that host in that state (reported by each lens). The macOS benchmark lens notes that the baseline document records the CPU name and Go version but not the model, the OS version or the disk, so "the same machine as the baseline" is **inferred** from the CPU name, the Go version and the figures landing in the baseline's ranges, not established; if it is another M2 Pro with another SSD, the comparison is of shape (the `F_FULLFSYNC` time is the unit of every Ingest figure and is the drive's). The Linux comparison is against baselines taken on other days (and, for one of the two, on the `v0.1.0` tree), so it is a comparison of two measurements, not a before and after on one boot.

### 3.2 The full suite (macOS, `02d957f`)

| Run | Command | Wall | Events | Result |
|---|---|---:|---|---|
| race, count 1 | `GOWORK=off go test -race -count=1 -json ./...` | 101.6 s | 780 events (496 top-level tests): 776 passed, 0 failed, 4 skipped | exit 0; 18 packages ok, 4 without test files; no `DATA RACE` |
| plain, count 5 | `go test -count=5 -json ./...` | 469 s | 3,900 (pass 3,874, skip 20, fail 6) | exit 1: one red iteration, the network crash test (section 3.4) |
| race, count 5 | `go test -race -count=5 -json ./...` | 495 s | 3,900 (pass 3,880, skip 20, fail 0) | exit 0; no `DATA RACE` |
| plain, count 5, second | same as the first | 472 s | 3,900 (pass 3,880, skip 20) | exit 0 |
| `GOMAXPROCS=1`, race | `go test -race -count=1 -json ./...` | 361 s | 780 (pass 775, skip 4, fail 1) | exit 1: `server.TestReadBounds`, `read_test.go:277: 2 reads still waiting after Close` |
| `GOMAXPROCS=8`, race | same | 105 s | 780 (pass 776, skip 4) | exit 0 |
| `v0.1.5`, plain, count 5 | `go test -count=5 ./...` | 356 s | | exit 0 |

3,900 is 5 x 780 (re-derived by the lens). The packages without test files are `examples/consumer`, `examples/local`, `examples/producer` and `live/edgewriter`. Slowest packages in the race run: `server` 97.6 s, `client` 89.9 s, `ship` 67.1 s, `cmd/quill-relayd` 37.9 s, `build` 28.1 s. At head `go test ./...` was green in 7 of 9 invocations (21 iterations in all: 1 race count-1, 5 plain, 5 race, 1 at `GOMAXPROCS=1`, 1 at `GOMAXPROCS=8`, 3 coverage runs, 5 in the second plain run); the two red invocations are known tests (section 3.4). Note that `go test -p` follows `GOMAXPROCS`, so the `GOMAXPROCS=1` run also serialises the packages. These are macOS only; `-race` and the suite were not run on host A by L1.

### 3.3 Every skipped test

| Test | Reason printed | Still true? |
|---|---|---|
| `live.TestLive` | needs the node-count variable set to at least 2 (a container runtime; the live tier, wave W5) | yes, a real skip |
| `client.TestNetworkCrashHelper`, `server.TestCrashHelper`, `ship.TestShipHelper` | the helper process of the kill tests: a child-process entry point that skips unless its parent sets a role | yes; they are not tests, and have no assertion by construction |

Reported by the dead-code lens, the conditional skips that did **not** fire on macOS and so were exercised: the six FIFO skips, `build/release_test.go` (windows, a missing tool, a non-release toolchain), `internal/keys/store_leak_test.go` (no `/dev/fd`), a root-user skip in `cmd/quill-relay`, and three `-short` skips. Whether any fires on Linux was not checked (inferred: none should, the user is not root and `/dev/fd` exists). One skip is a canary: `TestVerifyConnectionRunsBeforeProofOfPossession` skips if Go stops calling `VerifyConnection` before proof of possession; on go1.27.4 it did not skip (verified by the lens from the run output), and `TestTheTLSConfigurationInvariants` asserts the same premise independently, so a silent skip would not hide a change.

### 3.4 The flake rates

Method (macOS operational lens): test binaries compiled beforehand with `go test -c` (plain and `-race`) for each commit; each iteration ran head then `v0.1.5`, interleaved, one at a time, `-test.run '^Name$' -test.count=1`, from the package directory; output kept only on failure. Same host, same hour. **No timeout was lengthened anywhere.**

| Test | Condition | head `02d957f` fail/50 | `v0.1.5` fail/50 |
|---|---|---:|---:|
| `server.TestReadBounds` | alone, plain | 0 | 0 |
| | alone, `-race` | 0 | 0 |
| | alone, `GOMAXPROCS=1`, plain | **35** (70%) | **30** (60%) |
| | alone, `GOMAXPROCS=1`, `-race` | **9** (18%) | **11** (22%) |
| `client.TestStreamAppend` | alone, plain | 0 | 0 |
| | alone, `-race` | 0 | 0 |
| | alone, `GOMAXPROCS=1`, plain | 0 | 0 |
| | alone, `GOMAXPROCS=1`, `-race` | 0 | 0 |
| | under 20 busy processes (load 24), plain | 0 | 0 |
| | under 40 busy processes (load 23 to 48), `-race`, `GOMAXPROCS=2` | 0 | 0 |
| `client.TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` | alone, plain (125 kills x 8 roots, about 20 s each) | 0 | 0 |

Under `go test ./...` (suite level): the network crash test failed in 1 of 21 head iterations and in 0 of 5 at `v0.1.5`; `TestReadBounds` failed only in the `GOMAXPROCS=1` suite run. **Is the rate comparable?** `TestReadBounds`: yes (18% against 22% and 70% against 60% are within what 50 trials allow, a binomial standard error of about 6 to 7 points). The network crash test: not decidable (1 of 21 against 0 of 5 is consistent with one rate; at a true rate of 5%, five clean iterations occur 77% of the time). `TestStreamAppend`: no failure to compare, so the rate is "0 of 300 or more per commit here" and nothing more. `TestStreamAppend` was 0 of 600 across both commits and six conditions, plus 0 in 20 full-suite iterations.

The failure that did occur, verbatim in form (ports of the five failing sub-tests of one iteration ran 54727 to 54733):

```
crash_test.go:136: the relay said: fatal listen: listen tcp <loopback>:54728: bind: address already in use
crash_test.go:214: the relay did not come up
```

**Causes.**

- **`TestReadBounds` (L1-1): the test, not the relay.** *Verified* by the lens by a reproducing experiment and a fix that took 9 of 50 failures to 0 of 50 under `-race` at `GOMAXPROCS=1`. The test serves the relay through an `httptest` server, so `Close` has no `http.Server` of its own to shut down and does not wait for handlers; each woken waiting read gives its place back on its own goroutine after `Close` returns, and the test read the count once, straight after. At `GOMAXPROCS=1` the test goroutine never yields. In production `Close` calls `Shutdown` on its own servers, so the property the test wants probably holds there (inferred; the test does not exercise that path).
- **The network crash test (L1-2): a port race in the test's own `freeAddr`.** *Inferred*, not observed: `freeAddr` binds `:0` and closes, the helper process binds that address later and retries 200 times at 5 ms, and the ports lie in the host's ephemeral range 49152 to 65535. The skeptics disagreed on the mechanism (section 5, L1-2); the arbiter captured the holder at the moment of failure as a listener in another package's test process. Nobody observed which socket held the port in a real failure.
- **`TestStreamAppend` (L1-3): not reproduced.** *Inferred* from reading `client/producer_test.go:729-735`: the last case gives a fresh TLS client one absolute 60 ms context against a relay that answers 503, and asserts at least two requests arrived; with a 2 ms backoff the retries are cheap, so "0 requests" can only mean the first TLS 1.3 handshake plus HTTP/2 set-up did not finish in 60 ms.

### 3.5 Coverage, the ten least-covered functions, and what tests cannot fail

**Coverage per package** (`go test -count=1 -cover ./...`, own tests only; exit 0):

| Package | Statements covered | Package | Statements covered |
|---|---:|---|---:|
| `client` | 89.0% | `internal/config` | 98.5% |
| `cmd/quill-relay` | 92.5% | `internal/keys` | 90.0% |
| `cmd/quill-relayd` | 90.7% | `internal/keystest` | 17.6% (test support) |
| `cmd/quill-ship` | 83.0% | `internal/logbudget` | 100.0% |
| `envelope` | 100.0% | `internal/streams` | 100.0% |
| `internal/atomicfile` | 100.0% | `internal/wire` | 100.0% |
| `internal/codec` | 97.8% | `server` | 95.5% |
| `hack/skewprobe` | 25.3% | `ship` | 90.5% |
| `live/edgewriter` | 0.0% (exercised by the live tier, W5) | `examples/*` | 0.0% (no tests) |

`build` and `live` have no statements. The merged profile over all packages gives **84.7%** total (it includes the 0% example and harness packages); with `-coverpkg=./...` (a function counts as covered when any package's tests run it) **87.2%**. The lens ranked with the second, because the first calls `client.Rotate`, `Client.Streams` and `Store.Ended` uncovered though another package's tests run them. Bound: the re-exec crash helpers run in a child process whose coverage is not collected, so code reached only there looks uncovered (inferred: `syncNewestSegment` line 83 may be exercised there; unchecked).

**The ten least-covered non-trivial functions** (at least 5 statements; not a `main` that only parses flags, not in `examples/`, `hack/`, `internal/keystest` or `live/edgewriter`; ranked by percent covered in the `-coverpkg` profile, ties by uncovered statements; counts joined from the cover profile to `go/ast` ranges, cross-checked against `go tool cover -func` for 15 functions):

| # | Function (file:line at `02d957f`) | Covered | Uncovered | What it is |
|---|---|---|---|---|
| 1 | `internal/keys.createInPlace` `file.go:166` | 0/14 | all | creates a private key file at its final path when the directory cannot hold a hard link |
| 2 | `server.clean` `http.go:459` | 4/6 | 461, 465 | the "not a clean path" check before the mux |
| 3 | `internal/keys.Create` `file.go:126` | 19/26 | 129, 135, 145, 155, 158 | key-file creation: error returns and the `createInPlace` fallback call |
| 4 | `server.syncNewestSegment` `storage.go:77` | 9/12 | 80, 83, 87 | fsync of the adopted tail: Glob error (constant pattern), "no segment file", Open error |
| 5 | `server.Server.Reloads` `reloadstat.go:76` | 14/18 | 92 | the minimum over a second listener's timeouts |
| 6 | `cmd/quill-relay.tail` `main.go:658` | 33/42 | 668, 677, 681, 684, 691, 696, 699, 707, 713 | error returns and the `-consumer` follow path ends |
| 7 | `cmd/quill-relay.appendEach` `main.go:445` | 22/28 | 456, 463, 482, 483, 485, 486 | scan error and the `ErrBackpressure` then `Sync` retry |
| 8 | `internal/keys.Certificate` `keys.go:97` | 11/14 | 103, 116, 120 | `rand`, `CreateCertificate`, `ParseCertificate` error returns (not reachable with a valid key) |
| 9 | `client.Rotate` `identity.go:260` | 30/38 | 269, 276, 281, 288, 292, 301, 304, 312 | error returns, including 312: the new key is bound but cannot be written over the old file |
| 10 | `server.topic.endLocked` `lease.go:36` | 4/5 | 41 | tied with `topic.forgotten` `topic.go:463`, 4/5, line 467 |

By absolute uncovered statements the order differs: `createInPlace` 14, `cmd/quill-relayd.run` 11 (89.1%), `ship.Shipper.Run` 10 (88.0%), `tail` 9, `Rotate` 8, `Create` 7. The ones with risk are the recovery paths (rows 1, 3, 4, 5, 9), which became L1-4; section 7 gives their coverage after the fix.

**Static tools, dead code and tests that assert nothing** (dead-code lens, all verified by it on macOS, exit 0 and no output unless noted): `go vet ./...` for the host, `GOOS=linux` and `GOOS=darwin`; `staticcheck v0.8.2 ./...`, also with `-checks 'all,-ST1000,-ST1003'`; `deadcode v0.52.0 -test ./...`; `gofmt -s -l .`; `go mod tidy` with no diff; the module graph is this module plus quill v0.2.1; no `TODO`, `FIXME`, `XXX` or `HACK` in any `.go`, `.sh` or `.yml` outside `docs/`. `deadcode` without `-test` lists 8 exported client methods, `lockFile` and 15 `internal/keystest` identifiers (the second is L1-49; the first and third are public API and test support by design). No unexported struct field is written and never read; all 24 `server.Limits` fields and all 6 scalar and 10 topic fields of the configuration are consulted. An assertion counter over every `Test*` and `Fuzz*` found 8 functions with no direct `t.Error`, `t.Fatal` or `t.Fail`: three child-process entry points, `TestMain`, and four that assert through a helper; none is assertion-free. All 128 test names in the test ledger and `untestable-without-x.md` exist in the tree. 18 `Fuzz*` functions exist, all discovered by `hack/fuzz.sh`.

**The mutation sample** (12 one-line changes of limit and guard code, each in its own scratch copy, then the tests of the packages that could see the line; chosen by the lens, so it says nothing about tests it did not mutate):

| Line | Change | Outcome |
|---|---|---|
| `ship/ship.go:401` | `off > head+1` to `head+2` | **survives** (L1-53) |
| `server/lease.go:149` | `>=` to `>` (consumers per topic) | killed in-package |
| `internal/keys/store.go` `Find` | drop the `expired(...)` test | killed (4 + 4 tests) |
| `server/server.go:287` | `>=` to `>` (Reload's wait check) | **survives** (L1-52) |
| `server/enrol.go:120` | swap the two enrolment budgets | killed |
| `server/read.go:75` | delete the records cut | survives in `server`, `client`, `ship`, `cmd/quill-relay`, `cmd/quill-ship`; killed only by `cmd/quill-relayd` `TestTheDaemonServesReloadsAndStops` (L1-51) |
| `server/lease.go:250`, `:51` | `>=` to `>` (leases per principal, relay-wide) | killed |
| `server/http.go:664` | `>` to `>=` (records per request) | killed |
| `server/serve.go:114`, `:116` | `>=` to `>` (connections, per address) | killed |
| `internal/streams/streams.go:80` | `<` to `<=` (stream room) | killed |

9 killed in their own package, 1 killed only in another package, 2 survive everything run. The two survivors and the one that only another package catches are L1-52, L1-53 and L1-51, all three now pinned (section 7).

### 3.6 Benchmarks on macOS (`02d957f`)

Command, one benchmark at a time, built beforehand with `go test -c` so no build overlapped, **six runs each** (the baseline used five): `GOWORK=off go test -run '^$' -bench '^BenchmarkIngest$' -benchmem -benchtime 3s -count 6 ./client/`, and the same for `BenchmarkRead` and `BenchmarkFollow`. Package wall times: Ingest 318.987 s, Read 58.222 s, Follow 31.349 s, all `ok`. A fourth benchmark, `BenchmarkSnapshot` (in `internal/streams`), was not in scope and not run. Baseline: [benchmark-baselines.md](../reference/benchmark-baselines.md), recorded 2026-11-13 at `7262962` plus the benchmark file on "Apple M2 Pro, macOS, APFS on the internal SSD, go1.27.4", each figure the median of 5 runs of 3 s with the lowest and highest beside it. **Rule:** a regression is a median more than 10% worse than the baseline's with the ranges disjoint. Medians are the mean of the two middle values of six. The Linux sections of the baseline file were not used here.

**`BenchmarkIngest`, records per second**

| Streams x batch | Six runs (records/s, in run order) | Median | Range | Baseline | Verdict |
|---|---|---:|---|---|---|
| 1 x 1 | 86.64, 85.55, 86.19, 85.16, 94.58, 97.94 | 86.4 | 85.2 to 97.9 | 75 (75 to 79) | better, +15%, disjoint |
| 1 x 100 | 8045, 8106, 8028, 7967, 8239, 8123 | 8,076 | 7,967 to 8,239 | 7,500 (6,900 to 8,900) | better, +8%, overlap |
| 10 x 1 | 396.2, 394.1, 411.3, 401.5, 392.6, 395.0 | 395.6 | 392.6 to 411.3 | 350 (350 to 360) | better, +13%, disjoint |
| 10 x 100 | 44491, 50169, 46160, 48102, 48834, 47322 | 47,712 | 44,491 to 50,169 | 45,000 (41,000 to 45,000) | better, +6%, overlap |
| 100 x 1 | 3122, 3091, 2994, 3259, 3248, 3060 | 3,106 | 2,994 to 3,259 | 2,900 (2,800 to 3,100) | better, +7%, overlap |
| 100 x 100 | 116392, 127589, 120112, 114985, 114333, 121770 | 118,252 | 114,333 to 127,589 | 114,000 (105,000 to 129,000) | better, +4%, overlap |

**`BenchmarkIngest`, acknowledgement latency, ms** (the six values are in run order)

| Streams x batch | p50, six runs | p50 median (range) | p50 baseline | p99, six runs | p99 median (range) | p99 baseline |
|---|---|---|---|---|---|---|
| 1 x 1 | 11.76, 11.85, 11.91, 11.91, 10.03, 10.23 | 11.8 (10.0 to 11.9) | 13 (13 to 13) | 13.99, 14.30, 13.40, 13.21, 19.50, 11.95 | 13.7 (11.95 to 19.5) | 16 (15 to 19) |
| 1 x 100 | 12.13, 12.03, 12.15, 12.23, 12.01, 12.05 | 12.09 (12.0 to 12.2) | 14 (11 to 14) | 14.76, 17.00, 15.33, 15.03, 14.68, 14.36 | 14.89 (14.4 to 17.0) | 16 (13 to 18) |
| 10 x 1 | 23.21, 23.26, 22.60, 22.94, 23.67, 22.89 | 23.08 (22.6 to 23.7) | 26 (26 to 26) | 46.60, 46.82, 45.20, 45.70, 45.78, 46.55 | 46.16 (45.2 to 46.8) | 52 (51 to 52) |
| 10 x 100 | 20.84, 18.31, 20.09, 19.23, 18.97, 20.00 | 19.62 (18.3 to 20.8) | 21 (21 to 22) | 42.88, 38.09, 43.64, 38.07, 37.25, 40.59 | 39.34 (37.3 to 43.6) | 45 (39 to 46) |
| 100 x 1 | 29.23, 30.04, 31.46, 27.65, 28.83, 29.90 | 29.56 (27.7 to 31.5) | 33 (31 to 34) | 68.44, 71.18, 62.67, 67.25, 60.92, 73.87 | 67.84 (60.9 to 73.9) | 73 (68 to 74) |
| 100 x 100 | 84.47, 78.39, 82.61, 85.95, 87.42, 83.96 | 84.22 (78.4 to 87.4) | 86 (61 to 92) | 133.1, 118.4, 134.5, 126.5, 133.5, 121.9 | 129.8 (118.4 to 134.5) | 146 (128 to 217) |

Every latency median is lower than the recorded one. Allocation (`-benchmem`, median of six, no baseline): about 16.3 KB and 149 allocations per 1 x 1 request, 378 KB and 236 for 1 x 100, 15.7 KB and 145 for 100 x 1, 339 KB and 228 for 100 x 100. The one-sender row shows a step inside the count (runs 1 to 4 at 85 to 87 records/s, p50 11.8 to 11.9 ms; runs 5 and 6 at 94.6 and 97.9, p50 10.0 to 10.2 ms), read by the lens as `F_FULLFSYNC` time drifting on the drive (inferred, not isolated).

**`BenchmarkRead`** (1,000 records of 256 bytes per request, one reader)

| Six runs (records/s) | Median | Range | Baseline | Verdict |
|---|---:|---|---|---|
| 1,119,819; 1,108,748; 1,123,451; 1,108,261; 1,099,741; 1,107,594 | 1,108,505 | 1,099,741 to 1,123,451 | 1,040,000 (1,030,000 to 1,050,000) | better, +6.6%, disjoint |

(ns/op 893,002; 901,918; 890,115; 902,315; 909,305; 902,858, median 902,000; about 3.17 MB and 1,258 allocations per op.)

**`BenchmarkFollow`** (acknowledgement to a follower on another connection)

| Metric | Six runs (ms) | Median | Range | Baseline | Verdict |
|---|---|---:|---|---|---|
| p50 | 0.005, 0.004, 0.008, 0.006, 0.003, 0.003 | 0.0045 | 0.003 to 0.008 | "median under 0.1 ms" | holds, far under |
| p99 | 0.336, 0.170, 0.221, 0.151, 0.294, 0.208 | 0.2145 | 0.151 to 0.336 | 0.2 (0.2 to 0.3) | same (+7%, overlap) |

(ns/op, one fsync per op: 11.90, 11.59, 11.60, 11.96, 11.58, 11.84 ms, median 11.72 ms. B/op varies from 62 KB to 198 KB between runs; noise, no baseline.)

**Verdict: no cell is worse than its baseline median, so no cell can meet the rule.** The closest to the wrong side is the Follow p99 (+7% in the median, ranges overlapping). The baseline figures carry one or two significant digits, so a difference under 10% either way is below what they resolve (inferred by the lens).

### 3.7 Benchmarks on Linux (host A, `02d957f`)

The recorded command with six runs and `-benchmem`, the test binary built first and run in the package directory, `GOMAXPROCS` 2 (the `-2` suffix): `go test -c -o <run dir>/client.test ./client`, then `client.test -test.run '^$' -test.bench . -test.benchtime 3s -test.count 6 -test.benchmem`, 04:45:57 to 04:50:08. `PASS`, no benchmark failed. **Two baselines exist:** B1, the `v0.1.0` loopback table (5 runs of 3 s), and B2, the ten-alternating-round ns/op table for the `v0.1.2` tree. One run each of the 8 benchmarks (6 Ingest cells, Read, Follow) x 6.

**`BenchmarkIngest`, records per second**

| Cell | Six values (run order) | Median (range) |
|---|---|---|
| 1 x 1 | 569.7, 532.5, 582.3, 667.6, 702.2, 570.2 | 576 (533 to 702) |
| 1 x 100 | 41,199, 43,172, 41,761, 50,274, 42,060, 44,218 | 42,616 (41,199 to 50,274) |
| 10 x 1 | 2,247, 2,227, 1,134, 2,156, 2,290, 2,284 | 2,237 (1,134 to 2,290) |
| 10 x 100 | 91,202, 93,252, 92,267, 90,388, 92,237, 92,329 | 92,252 (90,388 to 93,252) |
| 100 x 1 | 2,594, 4,609, 4,586, 4,696, 5,681, 4,266 | 4,598 (2,594 to 5,681) |
| 100 x 100 | 162,495, 162,760, 165,213, 173,420, 163,058, 157,364 | 162,909 (157,364 to 173,420) |

**Acknowledgement latency, ms**

| Cell | p50, six values | p50 median (range) | p99, six values | p99 median (range) |
|---|---|---|---|---|
| 1 x 1 | 1.630, 1.656, 1.584, 1.413, 1.334, 1.627 | 1.61 (1.33 to 1.66) | 3.729, 5.604, 4.386, 2.889, 2.598, 3.604 | 3.67 (2.60 to 5.60) |
| 1 x 100 | 2.252, 2.187, 2.226, 1.783, 2.200, 2.098 | 2.19 (1.78 to 2.25) | 5.415, 4.686, 4.916, 4.608, 5.380, 4.632 | 4.80 (4.61 to 5.42) |
| 10 x 1 | 4.137, 4.194, 4.628, 4.195, 4.096, 4.061 | 4.17 (4.06 to 4.63) | 10.60, 9.691, 76.31, 11.56, 9.457, 9.918 | 10.26 (9.46 to 76.31) |
| 10 x 100 | 10.45, 10.33, 10.33, 10.50, 10.39, 10.33 | 10.36 (10.33 to 10.50) | 20.83, 21.65, 20.71, 23.30, 20.34, 21.70 | 21.24 (20.34 to 23.30) |
| 100 x 1 | 19.78, 19.43, 19.47, 19.27, 15.98, 21.58 | 19.45 (15.98 to 21.58) | 306.6, 48.92, 53.65, 47.23, 40.78, 53.16 | 51.04 (40.78 to 306.6) |
| 100 x 100 | 56.13, 56.46, 56.33, 53.20, 57.97, 58.33 | 56.40 (53.20 to 58.33) | 228.0, 180.6, 210.4, 187.1, 189.7, 214.2 | 200.1 (180.6 to 228.0) |

**ns/op**

| Cell | Six values | Median (range) |
|---|---|---|
| 1 x 1 | 1,755,396; 1,877,782; 1,717,234; 1,497,812; 1,424,130; 1,753,821 | 1.736e6 (1.424e6 to 1.878e6) |
| 1 x 100 | 2,427,219; 2,316,338; 2,394,561; 1,989,100; 2,377,550; 2,261,537 | 2.347e6 (1.989e6 to 2.427e6) |
| 10 x 1 | 444,995; 449,000; 882,140; 463,874; 436,736; 437,849 | 4.470e5 (4.367e5 to 8.821e5) |
| 10 x 100 | 1,096,471; 1,072,363; 1,083,809; 1,106,342; 1,084,164; 1,083,087 | 1.084e6 (1.072e6 to 1.106e6) |
| 100 x 1 | 385,520; 216,973; 218,060; 212,935; 176,016; 234,393 | 2.175e5 (1.760e5 to 3.855e5) |
| 100 x 100 | 615,403; 614,403; 605,279; 576,634; 613,279; 635,470 | 6.138e5 (5.766e5 to 6.355e5) |

**`BenchmarkRead`** (records/s): 304,566; 313,591; 323,203; 284,487; 184,741; 306,147, median **305,356** (184,741 to 323,203); ns/op 3,283,366; 3,188,870; 3,094,030; 3,515,131; 5,413,051; 3,266,405, median 3.275e6 (3.094e6 to 5.413e6).

**`BenchmarkFollow`**: p50 (ms) 0.017, 0.016, 0.010, 0.013, 0.020, 0.023, median **0.017** (0.010 to 0.023); p99 (ms) 0.389, 0.406, 0.418, 0.429, 0.290, 0.317, median **0.398** (0.290 to 0.429); ns/op 1,749,831; 1,766,063; 1,866,336; 1,831,165; 1,806,330; 1,609,673, median 1.786e6 (1.610e6 to 1.866e6).

Allocation (no baseline): Ingest 1 x 1 about 15.3 kB and 145 allocs/op; 1 x 100 about 330 kB and 215; Read about 2.6 MB and 1,236; Follow about 31 kB and 322.

**Against B1** (medians with ranges, now against recorded; rule as above):

| Cell | records/s now | recorded | Change | ack p50 now / recorded | ack p99 now / recorded | Verdict |
|---|---|---|---|---|---|---|
| 1 x 1 | 576 (533 to 702) | 532 (302 to 562) | +8% | 1.61 / 1.6 (1.6 to 1.8) | 3.67 / 4.8 (4.2 to 38.1) | no regression |
| 1 x 100 | 42,616 (41,199 to 50,274) | 37,900 (36,200 to 39,600) | +12%, disjoint | 2.19 / 2.4 (2.3 to 2.5) | 4.80 / 7.3 (6.5 to 8.2) | better |
| 10 x 1 | 2,237 (1,134 to 2,290) | 1,990 (1,850 to 2,510) | +12%, overlap | 4.17 / 4.6 (3.6 to 5.1) | 10.26 / 12.3 (10.6 to 12.4) | no regression |
| 10 x 100 | 92,252 (90,388 to 93,252) | 79,200 (76,900 to 85,200) | +16%, disjoint | 10.36 / 12.0 (11.3 to 12.6) | 21.24 / 24.9 (24.6 to 28.8) | better |
| 100 x 1 | 4,598 (2,594 to 5,681) | 4,380 (3,220 to 4,580) | +5%, overlap | 19.45 / 20.5 (19.8 to 21.4) | 51.04 / 52.3 (48.6 to 123.9) | no regression |
| 100 x 100 | 162,909 (157,364 to 173,420) | 171,000 (81,700 to 184,000) | -4.7%, overlap | 56.40 / 53.9 (50.8 to 76.1) | 200.1 / 200 (149 to 703) | no regression (under 10%) |
| Read | 305,356 (184,741 to 323,203) | 271,000 (239,000 to 281,000) | +12.7%; one run (184,741) below the old range | | | no regression |
| Follow p50 / p99 (ms) | 0.017 (0.010 to 0.023) / 0.398 (0.290 to 0.429) | 0.01 (no range given) / 0.6 (0.4 to 0.7) | p50 nominally +7 us; the recorded 0.01 lies inside the range and at the baseline's resolution; p99 lower | | | no regression (the rule needs disjoint ranges) |

**Against B2** (ns/op medians, now against recorded): Ingest 1 x 1 1.736e6 against 1.64e6 (+5.8%, inside the run's own spread 1.42e6 to 1.88e6); 1 x 100 2.347e6 against 2.32e6 (+1.2%); 10 x 1 4.47e5 against 4.39e5 (+1.8%); 10 x 100 1.084e6 against 1.04e6 (+4.2%); 100 x 1 2.175e5 against 2.04e5 (+6.6%); 100 x 100 6.138e5 against 5.98e5 (+2.6%); Read 3.275e6 against 3.56e6 (-8.0%, faster); Follow 1.786e6 against 1.81e6 (-1.3%). The largest slowdown is +6.6%, under 10%, so no regression on either reading of "worse" (the lens computed this from its table and the recorded table).

**The figure the baseline said to watch.** The baseline noted Read about 10% lower, then called it noise after ten alternating rounds. Read now is 305,356 records/s against the recorded 271,000 and the pre-audit 302,000: not lower. Its worst run (184,741, 5.4 ms/op) is a 1.6x single-run outlier of the kind the baseline described; inferred: Read's spread is the virtual machine's, not the code's. **Outliers:** three of the 42 Ingest and Read values are far from their cells (10 x 1 run 3: 1,134 records/s, p99 76.3 ms; 100 x 1 run 1: p99 306.6 ms and 2,594 records/s; Read run 5), each one run of six with the other five within 6% (Read within 12%); inferred (not shown) to be a disk stall (the probe saw single fsyncs of 72.9 ms and 39.5 ms in 18,000) or the hypervisor. None is a test failure.

**Decision 19** (about 100 principals, tens of thousands of records a second in all, payloads under 1 KiB; the baseline reads "tens of thousands" as 30,000): unchanged. **Met by batching** (1 sender x 100 records 42,616/s; 10 x 100 92,252/s; 100 x 100 162,909/s), **not met by one-record requests** (10 x 1 2,237/s; 100 x 1 4,598/s; each request waits its own fsync, 0.47 ms here, plus the request path), as the baseline already says for macOS and its Linux table (100 x 1: 4,380/s); `client.Producer` is the intended path. Records are 256 bytes; payloads near 1 KiB were not benchmarked, neither before.

### 3.8 The disk, the linger and the host's home listing (host A)

**The disk** (a probe program, 3,000 `fsync`s of a small file, 3 runs per row, idle host; the program is reconstructed, see L1-8, section 5):

| Pattern | Run | Median | p99 | p99.9 | Max |
|---|---|---|---|---|---|
| append, before the benchmarks | 1 / 2 / 3 | 0.49 / 0.44 / 0.47 ms | 1.63 / 1.26 / 2.27 | 4.62 / 5.67 / 7.77 | 5.53 / 7.98 / 72.86 |
| append, after | 1 / 2 / 3 | 0.46 / 0.44 / 0.44 | 1.11 / 1.01 / 1.04 | 3.73 / 4.09 / 4.83 | 4.44 / 4.61 / 5.60 |
| overwrite, before | 1 / 2 / 3 | 0.18 / 0.19 / 0.19 | 1.21 / 1.79 / 1.03 | 6.27 / 9.07 / 3.83 | 7.98 / 10.77 / 6.09 |
| overwrite, after | 1 / 2 / 3 | 0.20 / 0.17 / 0.23 | 0.87 / 0.70 / 14.00 | 4.68 / 2.04 / 28.94 | 5.24 / 2.29 / 39.53 |
| recorded (baseline line 79) | 3 runs | 0.46 to 0.50 | 1.7 to 2.4 | not given | 12 to 16 |

The append median (0.44 to 0.49 ms) matches the recorded 0.46 to 0.50; the overwrite pattern is 2.5 times lower, so the baseline's probe was append-like (inferred from the match, not stated). Nothing moved. A virtual disk's `fsync` returning proves nothing about the medium behind the hypervisor (reported, the baseline).

**The linger of decision 75** (a standalone program running the loop of `server/topic.go:198`, ten `time.Sleep(100 us)` with the queue always non-empty, 200 runs):

| | Median | p90 | Min | Max |
|---|---:|---:|---:|---:|
| ten sleeps of 100 us, before the benchmarks | 10.90 ms | 11.11 | 8.72 | 12.27 |
| the same, after | 10.89 ms | 11.17 | 8.93 | 14.82 |
| one sleep of 100 us, before / after | 1.088 / 1.088 ms | 1.108 / 1.114 | | 3.32 / 1.71 |
| recorded (A1-3, two Linux hosts) | about 10.9 ms | about 11.1 | | about 11.3 to 13.4 |

Unchanged: the nominal 1 ms is about 10.9 ms here, 22 times this disk's append fsync median. Reported (Go 1.27.4 source, `src/runtime/netpoll_epoll.go:122-123`: `else if delay < 1e6 { waitms = 1 }`) and consistent with the measured 1.088 ms for one 100 us sleep. The loop also ends early when `t.arriving` is zero, so a one-stream request does not pay it (ack p50 1.6 ms).

**Is a bounded linger better?** An uncommitted edit of a separate copy on host A replaced the loop by `for start := time.Now(); t.arriving.Load() > 0 && time.Since(start) < syncLinger; { time.Sleep(syncLinger / 10) }` (a real 1 ms deadline); `TestTheSyncLingerLetsQueuedRequestsShareTheFlush` passes on both. Ingest, `-test.benchtime 3s -test.count 1`, 4 rounds alternating which binary went first, same quiet host; medians of 4 (range), variant against current:

| Cell | records/s current | records/s variant | Ratio | ack p50 current / variant (ms) | ack p99 current / variant (ms) |
|---|---|---|---:|---|---|
| 1 x 1 | 597 (539 to 654) | 570 (548 to 598) | 0.955 | 1.53 / 1.62 | 3.62 / 3.58 |
| 1 x 100 | 43,780 (42,030 to 46,300) | 41,510 (26,770 to 45,440) | 0.948 | 2.10 / 2.16 | 4.84 / 5.22 |
| 10 x 1 | 2,238 (1,835 to 2,440) | 2,215 (1,296 to 2,372) | 0.990 | 4.18 / 4.11 | 10.25 / 10.84 |
| 10 x 100 | 88,710 (82,960 to 95,140) | 82,800 (71,860 to 94,130) | 0.933 | 10.73 / 11.46 | 22.07 / 24.99 |
| 100 x 1 | 4,513 (4,241 to 4,920) | 4,750 (2,629 to 4,884) | 1.053 | 20.05 / 19.23 | 49.45 / 47.52 |
| 100 x 100 | 164,200 (143,000 to 170,700) | 165,500 (162,400 to 176,700) | 1.008 | 56.89 / 57.23 | 197.7 / 181.2 |

No cell differs beyond the overlap of its ranges. This closed-loop benchmark shows no cost of the real 11 ms linger and no gain from a bound (4 rounds only; other arrival patterns were not tried). It is the decision 75 ingest measurement A1-3 said a change would need first: it is L1-9.

**The home listing, `ls -A ~`, before and after** (as the Linux lens reported them; the after was taken after `chmod -R u+w <run dir> && rm -rf <run dir>`):

| | before | after |
|---|---|---|
| host A | `.bash_history .bash_logout .bashrc .cache .config go goproxy .profile .ssh toolchains` (the expected listing) | identical (verified by the lens) |
| host B | `.bash_logout .bashrc .cache .profile .ssh` (the expected listing) | identical; the run directory was never created, host B was used for nothing but `ls -A ~`, `uptime`, memory and disk before and after (the recorded loopback method uses one host) |

The listing is identical, but Go's local telemetry counter files under `.config` were updated by the toolchain: six dated 2026-11-25 (go, link, compile, vet, asm, cgo), found with `find ~ -mmin -90`, the only changes in the home directory besides the run directory, in a directory other agents' earlier Go runs also fill. They were not removed (not all are the lens's). That is L1-10. Memory and disk before and after were unchanged (host A: 3915 MB total, 517 MB used before and 490 after, swap unused; 79 GB disk, 4.0 GB used both times). Load after: host A 0.43, 1.02, 0.77 (includes the lens's own runs), host B 0.00.

### 3.9 Fuzz: every target, three minutes each (macOS, `02d957f`)

`FUZZTIME=3m hack/fuzz.sh` in a fresh worktree, in the background, 20:40:42 to 21:35:34 (about 55 minutes); 18 `==> fuzz` lines, 18 targets (`go test -list '^Fuzz'` gives 18). **Two deviations, for observation only**, neither changing what the script ran (the `## <time> go test ...` header of every log shows the exact command line): (1) `hack/fuzz.sh` discards a passing target's engine output (`>"$log"`, `cat "$log"` only on failure), so a `go` wrapper first on `PATH` ran the real `go` and also appended its output to a per-target log (this is L1-5); (2) `GOCACHE` pointed at a fresh directory so earlier agents' fuzz corpora could not add inputs, so the corpus total is seeds plus new interesting from a clean start. `GOMODCACHE` was not touched.

| Package | Target | Seed inputs | Executions | Execs/s (execs/180, inferred) | New interesting | Corpus total | go test wall | Exit |
|---|---|---:|---:|---:|---:|---:|---:|---|
| `client` | FuzzRetryAfter | 21 | 7,065,743 | 39,254 | 62 | 83 | 181.374 s | 0 |
| `cmd/quill-relay` | FuzzEnrolToken | 12 | 14,422,473 | 80,124 | 166 | 178 | 180.466 s | 0 |
| `cmd/quill-relay` | FuzzPrintRecord | 6 | 5,653,184 | 31,406 | 325 | 331 | 181.418 s | 0 |
| `envelope` | FuzzDecode | 4 | 56,599,089 | 314,439 | 42 | 46 | 180.386 s | 0 |
| `internal/config` | FuzzLoad | 25 | 673,217 | 3,740 | 307 | 332 | 181.354 s | 0 |
| `internal/keys` | FuzzOpenStore | 20 | 267,779 | 1,487 | 203 | 223 | 181.603 s | 0 |
| `internal/keys` | FuzzLoadKeyFile | 15 | 523,532 | 2,908 | 237 | 252 | 181.391 s | 0 |
| `internal/keys` | FuzzParseID | 9 | 31,637,428 | 175,763 | 15 | 24 | 180.505 s | 0 |
| `internal/keys` | FuzzParseSecret | 5 | 33,008,721 | 183,381 | 23 | 28 | 180.377 s | 0 |
| `internal/keys` | FuzzParseToken | 4 | 34,967,934 | 194,266 | 105 | 109 | 180.489 s | 0 |
| `internal/wire` | FuzzDecodeControl | 4 | 30,732,553 | 170,736 | 1000 | 1004 | 181.327 s | 0 |
| `internal/wire` | FuzzParseSum | 11 | 55,032,947 | 305,738 | 13 | 24 | 180.491 s | 0 |
| `internal/wire` | FuzzDecodeAppendRequest | 2 | 26,984,534 | 149,914 | 41 | 43 | 181.409 s | 0 |
| `internal/wire` | FuzzDecodeAck | 1 | 51,004,625 | 283,359 | 23 | 24 | 180.611 s | 0 |
| `internal/wire` | FuzzDecodeFrames | 2 | 50,630,958 | 281,283 | 34 | 36 | 180.541 s | 0 |
| `internal/wire` | FuzzDecodeError | 6 | 31,370,121 | 174,278 | 783 | 789 | 181.364 s | 0 |
| `internal/wire` | FuzzDecodeCheckpoint | 5 | 48,421,477 | 269,008 | 95 | 100 | 180.475 s | 0 |
| `server` | FuzzLoadRules | 24 | 882,814 | 4,904 | 343 | 367 | 181.381 s | 0 |

Each row is the last `fuzz: elapsed: 3m0s, execs: ..., new interesting: N (total: M)` line of its log, `gathering baseline coverage: 0/K` for the seeds, and the `ok <pkg> <time>s` line; total = K + new was checked in every row. Seeds are the `f.Add` inputs plus the committed `testdata/fuzz` files (which exist for FuzzLoadKeyFile, FuzzOpenStore, FuzzParseToken).

- **Crashers: none** (no `Failing input written to` in any of the 18 logs; no `testdata/fuzz` file created or changed; `git status --short` empty in the worktree afterwards). **The engine's own deadline error** did not appear (grep for `deadline` and `warning`; the one hit for "retry" is the target name), so no retry happened. The script's own exit status was not captured (it ran under `nohup` and a passing script prints nothing at the end); the evidence for green is the 18 `exit 0` lines the wrapper recorded for the exact commands issued and no `FAIL:` line in the script's log (inferred: the script exited 0).
- **Not saturated** (time of the last increase of `new interesting`, from each log): FuzzDecodeControl (1,000 new) was still growing at 3m0s, FuzzDecodeError (783) at 2m57s, FuzzDecodeCheckpoint (95) at 2m24s, FuzzDecodeAck (23) at 2m42s. FuzzParseSum (13) and FuzzParseID (15) stopped growing at 3 s and 6 s. Three minutes does not exhaust the first four parsers, so a clean result there is weaker than for the last two.
- **Slow targets** (inferred): FuzzOpenStore (1.5k execs/s), FuzzLoadKeyFile (2.9k), FuzzLoad (3.7k) and FuzzLoadRules (4.9k) do a file write per execution (FuzzOpenStore writes the input with `os.WriteFile` each call, `internal/keys/fuzz_bindings_test.go:71`), so about 100 times fewer inputs were tried than for the pure decoders. FuzzDecodeAck starts from one seed and FuzzDecodeAppendRequest and FuzzDecodeFrames from two.

### 3.10 What the two optimisation lenses measured

All reported from the lenses, each timed comparison interleaved A B A B so drift cancels, with the six values, median and range; a difference counted as a gain only when the ranges did not overlap. The ingest lens used the repository's own `BenchmarkIngest` on the Mac's real `F_FULLFSYNC` and, for the cells it needed, a scratch fixture that replaced the log opener to inject a fsync of 0.2 ms (it never fsynced; checked against real hardware at an injected 10 ms: 84 / 417 / 3,361 records/s at 1 / 10 / 100 senders x 1 record against the real disk's 96 / 433 / 3,152), and a 2-vCPU Linux virtual machine (host A) for the fast-disk case. The reads lens ran on the Mac only, with a warm page cache (it could not drop it), a relay process on loopback and a driver in a second process. Neither fixture was applied to the repository.

**Platform probes** (a scratch program run on both machines):

| Probe | Mac (APFS) | Linux virtual machine (ext4) |
|---|---|---|
| `time.Sleep(10us)` p50 | 18 us | 41 us (p99 1.09 ms) |
| `time.Sleep(100us)` p50 | 131 us (p99 134 us) | **1.09 ms** (p99 2.8 ms) |
| ten `Sleep(100us)` (the linger's cap) p50 | 1.30 ms | **11.1 ms** (p99 41.8 ms) |
| fsync of a rewritten 4 KiB file (`F_FULLFSYNC` on darwin) p50 | 3.96 ms (p99 4.98) | 0.19 ms (p99 1.45) |
| quill's marker write (create, fsync, rename) p50 | 5.02 ms (p99 8.19) | 0.82 ms (p99 2.55) |
| one quill-style flush (data fsync plus marker) p50 | **9.84 ms** (p99 11.5) | **1.24 ms** (p99 2.74) |

The quill flush is two syncs (read in the pinned quill's `flush.go`): the data `Sync` and then `quill.tail` written atomically (create, chmod, write, `Sync`, close, rename). A single sender's ack p50 (10.3 ms here, 1.4 ms on the virtual machine) is the flush plus about 1 ms of HTTP, TLS and scheduling.

**Ingest today, real hardware** (the ingest lens's own baseline, six runs, 3 s, 22:10 to 22:15, load before 2.19): records/s median (range) and ack p50 / p99 (ms):

| Senders x records | Records/s | Ack p50 | Ack p99 | Allocs/op |
|---|---|---|---|---:|
| 1 x 1 | 96 (93 to 98) | 10.3 (10.1 to 10.9) | 11.6 (11.2 to 13.1) | 149 |
| 1 x 100 | 9,119 (9,006 to 9,318) | 11.0 (11.0 to 11.0) | 12.3 (12.2 to 14.2) | 233 |
| 10 x 1 | 433 (427 to 444) | 21.0 (20.8 to 21.3) | 41.6 (40.9 to 42.2) | 146 |
| 10 x 100 | 49,085 (43,294 to 50,861) | 18.9 (18.1 to 20.0) | 37.8 (35.2 to 79.5) | 227 |
| 100 x 1 | 3,152 (3,110 to 3,257) | 29.6 (29.1 to 30.5) | 65.9 (61.5 to 67.9) | 146 |
| 100 x 100 | 127,119 (121,262 to 128,642) | 77.8 (75.6 to 82.2) | 124.3 (121.7 to 134.2) | 228 |

These are +9% to +28% against the recorded baseline (the ranges overlap only at 100 x 100 and 10 x 100); the one-sender figure is a flush, 10.3 ms against the recorded 13 ms, which is the drive on another day, not the code (inferred from the code at one sender being unchanged by everything examined, and one quill-style flush probing at 9.8 ms that day). Control: the fixture binary with no variable set gave 95, 9,077, 437, 48,334, 2,964, 123,704 records/s, each range overlapping the baseline's.

**The linger at the real 10 ms flush** (Mac, 6 runs, 3 s, records/s median (range)):

| Senders x records | shipped 1 ms | no linger | 100 us nominal | 300 us nominal | yield, 1 ms cap |
|---|---|---|---|---|---|
| 10 x 1 | 433 (427 to 444) | 212 (197 to 232) | 366 (354 to 391) | 419 (400 to 422) | 334 (319 to 341) |
| 10 x 100 | 49,085 (43,294 to 50,861) | 12,654 (11,156 to 13,176) | 41,557 (40,782 to 43,243) | 42,837 (40,035 to 47,749) | 37,960 (36,692 to 40,534) |
| 100 x 1 | 3,152 (3,110 to 3,257) | 929 (742 to 1,080) | 1,989 (1,777 to 2,042) | 2,821 (2,691 to 2,901) | 2,982 (2,713 to 3,288) |
| 100 x 100 | 127,119 (121,262 to 128,642) | 12,381 (11,631 to 13,920) | 78,384 (75,978 to 84,420) | 91,164 (87,979 to 97,957) | 228,238 (127,402 to 277,231) |

Removing the linger costs 2x at 10 x 1, 4x at 10 x 100, 3.4x at 100 x 1 and 10x at 100 x 100 (decision 75 reproduced). Shortening it costs 3 to 38% in every cell. The yield wait is 23% worse at 10 x 1 and 10 x 100 and about equal at 100 x 1; at 100 x 100 a 12-run alternating re-measure gave 184,871 (132,648 to 251,207) against the shipped 124,380 (114,053 to 132,840), ranges overlapping by 200 records/s, with a spread of nearly 2x between its own runs. One sender is unchanged (shipped 96, none 100 (93 to 102)): nothing is queued. Why the shipped wait works is inferred from the variants, not traced.

**At an injected 0.2 ms flush** (Mac, 6 runs, 2 s; L is the nominal linger):

| Senders x records | L = 1 ms (shipped) | L = 0 | L = 100 us | L = 300 us | L = 3 ms | yield |
|---|---|---|---|---|---|---|
| 1 x 1 | 2,590 (2,422 to 3,165) | 2,460 (2,410 to 3,110) | | | | |
| 1 x 100 | 261,702 (257,261 to 265,692) | 257,921 (253,092 to 262,316) | | | | |
| 10 x 1 | 14,192 (14,142 to 14,256) | 4,610 (4,362 to 4,646) | **17,762 (17,716 to 17,805)** | 17,688 (17,678 to 17,759) | 12,487 (12,471 to 12,511) | 16,278 (16,216 to 16,308) |
| 10 x 100 | 1,078,473 (931,001 to 1,096,906) | 430,289 (371,427 to 435,219) | 1,083,682 (919,995 to 1,135,065) | 934,306 (841,024 to 1,052,962) | 1,051,199 (985,040 to 1,141,452) | 968,459 (818,952 to 1,028,719) |
| 100 x 1 | 48,021 (47,883 to 48,219) | 2,074 (1,820 to 2,452) | 49,770 (49,471 to 49,967) | 49,141 (44,839 to 49,310) | 43,001 (42,586 to 43,352) | 38,008 (37,345 to 38,190) |
| 100 x 100 | 1,268,712 (1,197,426 to 1,459,051) | 431,994 (282,607 to 436,778) | 1,171,446 (1,083,337 to 1,273,504) | 1,220,066 (1,040,440 to 1,372,364) | 1,215,408 (1,039,337 to 1,336,740) | 1,139,069 (1,054,905 to 1,275,235) |

Even with a flush a fiftieth as long the linger is essential (none: 3x to 23x worse). The shipped 1 ms is within noise of the best at 10 x 100 and 100 x N, and 20% below the best (a 100 or 300 us nominal) at 10 x 1 (14.2K against 17.7K, ranges disjoint), 3.7% at 100 x 1 (under the 10% bar). No constant tried is best at both flush costs; an adaptive wait was not built (L1-13, refuted by its skeptics on the fast-flush half).

**On host A's real disk** (flush about 1.2 ms; 6 runs, 2 s, records/s median (range)):

| Senders x records | shipped 1 ms | none | 100 us | yield |
|---|---|---|---|---|
| 1 x 1 | 633 (587 to 689) | 600 (493 to 671) | 626 (598 to 656) | 590 (546 to 660) |
| 1 x 100 | 42,753 (39,034 to 44,757) | 49,825 (21,076 to 53,900) | 52,387 (25,025 to 54,813) | 43,535 (42,846 to 54,364) |
| 10 x 1 | 2,180 (1,241 to 2,330) | 1,946 (1,825 to 2,070) | 2,107 (2,042 to 2,677) | 2,028 (954 to 2,123) |
| 10 x 100 | 91,924 (87,512 to 101,051) | 76,129 (44,395 to 98,821) | 87,410 (74,830 to 93,206) | 89,748 (84,349 to 101,295) |
| 100 x 1 | 4,656 (4,274 to 4,944) | 4,441 (4,311 to 4,561) | 4,193 (3,936 to 5,755) | 4,506 (4,082 to 6,275) |
| 100 x 100 | 165,513 (84,790 to 170,874) | 154,091 (140,922 to 165,772) | 157,681 (82,034 to 168,235) | 167,248 (54,307 to 205,593) |

Every cell's ranges overlap the shipped one's: **on this host class the linger neither helps nor hurts, with or without it** (verified by the lens for the four variants; ack p50 agrees: 100 x 1 19.3 / 20.5 / 21.3 / 20.4 ms). The earlier Linux baseline reproduces (4,656 against 4,380 at 100 x 1; 2,180 against 1,990 at 10 x 1). A CPU profile of 100 x 1 there is flat (user plus sys 10.9 s in 7.9 s of wall, 1.4 of 2 cores; `Syscall6` 30% of samples; the relay's handler 11.6%, of which `os.Stat` 1.6%; `fsync` 1.6%): CPU- and TLS-bound on two cores. **A host with more cores may behave like the Mac** (unmeasured): the evidence says the linger is not needed on this host class, not that it is dead weight everywhere. The ten sleeps of the cap take 11.1 ms on host A (p99 41.8 ms): the loop's bound is a number of sleeps, not a time (L1-12).

**The buffer proposal (L1-11).** The change: `topic.store`'s envelope buffer (`server/topic.go:222`, nil, grown by `append` under `t.mu`) is allocated once at the size the envelopes will have, capped at the log's batch bound; a one-line accessor on the request type in `internal/wire`. Micro (`topic.append` with a null log, three alternating rounds of two runs):

| Records / request | ns/op before | ns/op after | B/op before | B/op after | allocs before | allocs after |
|---:|---|---|---:|---:|---:|---:|
| 1 | 243 (242 to 244) | 186 (185 to 187) | 417 | 344 | 6 | 2 |
| 10 | 1,816 (1,748 to 1,903) | 803 (797 to 808) | 9,937 | 3,392 | 19 | 3 |
| 100 | 22,239 (21,651 to 22,786) | 6,770 (6,695 to 7,065) | 164,427 | 36,352 | 34 | 3 |
| 1,000 | 212,758 (207,701 to 215,079) | 62,292 (61,966 to 63,750) | 1,623,891 | 335,873 | 49 | 3 |

Macro on the Mac's real fsync (base binary against the patch, alternating, 3 rounds x 2 runs, 3 s; load before 8.94 after the lens's own `-race` run, then 4.37):

| Senders x records | records/s before | records/s after | ack p50 before to after (ms) | ack p99 before to after (ms) | allocs/op | B/op |
|---|---|---|---|---|---|---|
| 1 x 1 | 89 (68 to 92) | 93 (89 to 100) | 11.0 to 10.9 | 17.4 to 12.8 | 150 to 146 | 16,390 to 16,281 |
| 1 x 100 | 8,812 (7,414 to 9,062) | 9,038 (8,925 to 9,144) | 11.0 to 11.0 | 15.7 to 13.5 | 233 to 215 | 369,494 to 286,218 |
| 10 x 1 | 424 (413 to 441) | 433 (424 to 445) | 21.5 to 20.9 | 42.8 to 41.6 | 146 to 144 | 16,262 to 16,269 |
| 10 x 100 | 48,766 (44,562 to 50,987) | 48,946 (47,215 to 50,009) | 19.5 to 19.9 | 39.1 to 33.0 | 228 to 211 | 372,671 to 291,542 |
| 100 x 1 | 3,129 (2,995 to 3,220) | 3,184 (3,105 to 3,329) | 29.8 to 29.5 | 64.6 to 67.7 | 145 to 143 | 15,704 to 15,711 |
| **100 x 100** | **124,620 (123,048 to 126,339)** | **207,800 (204,852 to 278,589)** | **81.1 to 46.8** | **126.5 to 93.7** | 228 to 198 | 338,928 to 252,090 |

The 1 x 1 and 1 x 100 "before" cells hold early runs depressed by the load that preceded the set; they overlap the "after" cells anyway. An earlier, env-gated version of the same change: 100 x 100 118,221 (112,994 to 130,525) to 253,826 (209,660 to 309,726), ack p50 85.0 to 37.5 ms (12 runs each). **The size is uncertain even where the sign is not:** two series gave +67% and +115%. Mechanism isolation (100 x 100, six runs each): the buffer alone 211,341 (182,875 to 243,399); the two slices (`ends`, `payloads`) alone 129,235, equal to base; the shipped relay with `GOGC=400` 136,353 (129,449 to 140,375). On host A the change is inside noise (100 x 100: 167,532 (152,902 to 181,491) to 181,212 (170,609 to 194,347); 10 x 100 97,529 to 105,645, ranges overlapping), with allocations down 7 to 13% and bytes 20 to 26% on the 100-record cells. At an injected 0.2 ms flush: no change at 10 x 100, and at 100 x 100 1,363,370 to 1,188,083 with overlapping ranges. Bytes preserved (`TestZZPreallocSameBytes`, scratch): the same six requests fed to a relay with and without the pre-sizing, the payloads given to `AppendBatch` compared at four batch bounds, 624 payloads identical each time. **Why a 15 us shorter hold under the lock doubles throughput is not established** (inferred: a shorter hold lets more of the 100 queued requests append before the flush starts; two unrelated perturbations, the yield wait and `GOGC=400`, also moved this one cell, which suggests the cell sits on a timing cliff).

**The per-request `stat` of the bindings file** (not a finding): `Store.Find` 1,502 ns (1,497 to 1,529) alone and 1,345 ns across 10 goroutines, of which `os.Stat` is 95%, so the kernel's `stat` does not scale across cores on this APFS volume (verified by the numbers; the cause inferred). In the CPU profile at 100 x 1 on a 0.2 ms flush it is 6.3% of samples; with the `stat` removed entirely (ceiling, scratch only) 100 x 1 went 48,051 to 49,010 records/s, **+2.0%**, and 10 x 1, 10 x 100 and 100 x 100 did not move beyond overlap; on the real flush it is invisible; on host A `os.Stat` is 1.6% of samples. A profile share is not a throughput gain, and any change touches decision 66's "on every request".

**The stream table at its limit** (1,024 streams per principal and topic; `topic.append` with a null log, six runs, the clock injected so every stream is idle for 1 h): a hit 254.5 ns (252.1 to 256.6), the same on a full table 248.0 ns, a new stream under the limit 480 ns, **a new stream on a full table evicting 19,556 ns** (19,459 to 19,591) and **refused 8,673 ns** (8,652 to 8,744): two scans of the principal's streams on an eviction (`Room` then `Advance`), one on a refusal. End to end over HTTP, ten legitimate one-record senders and one principal holding 8 requests in flight asking for new streams (each a 503), 0.2 ms flush: no spammer 14,376 requests/s; 8 spammers, shipped scan 13,558 (**the spammer costs the others 5.7%**); 8 spammers, remembered-victim variant 15,080, which is 5% *above* the no-spam figure, so the benchmark's own dynamics are as large as the effect. Memory at a full table: 102,400 streams (100 principals x 1,024) grew the heap by 18,557,696 bytes, **181.2 bytes per stream**. The checkpoint snapshot under the topic lock: 91.9 us for one principal's 1,024 streams, 846 us for 10, **8.58 ms** (8.49 to 13.07) for 100 principals, allocating 11.5 MB (L1-15; the reads lens measured 8.21 ms at 100,000 streams and 84.3 ms at 1,000,000). A sort of copied keys instead of pointers was 29% slower (8.41 to 10.84 ms) and a sort of two `uint64` halves 4.7% faster (8.43 to 8.03 ms); neither is worth a change.

**Reads: connection reuse** (reads lens, `Client` transport cloned from `http.DefaultTransport`, 90 s idle timeout, server idle timeout 5 min):

| Scenario | Requests | New connections |
|---|---:|---:|
| `Stream.Append` sequential | 200 | 1 |
| `Producer` Append and Flush on the same client | 200 | 0 more |
| 16 concurrent streams on one warm client | 800 | 0 more |
| consumer: lease, 100 x (Read, Commit), close | 202 | 1 |
| `Reader.Read` sequential | 200 | 1 |
| `Follow`, idle 5 s then one record | 3 | 1 |
| shipper: 100 bursts (500 records) | one batch per burst | 1 (0 more after an 8 s idle plus one record) |

After a 60 s pause the connection is still one; after a further 100 s, 2 (the client's 90 s idle timeout; not proposed to change: the server's 5 min is configurable and not visible to the client, and a connection held through a middlebox that forgot it costs a request timeout). A handshake on loopback is about 0.8 ms (reuse `[157 88 89 89 80 87]` us per request, fresh `[932 876 872 876 872 872]` us); sessions cannot resume by design. **The cold herd** (a fresh client, K goroutines make their first request at once; connections opened per run, six runs): K=1 `[1 1 1 1 1 1]`; K=4 `[4 4 4 4 4 4]`; K=16 `[16 16 16 16 14 16]`; K=64 `[64 62 63 64 18 39]`; K=200 `[38 121 136 77 80 124]`. The relay logged `connection refused ... bound=limits.conns_per_address` (128 per address) at the start of the 256-follower run. This is L1-19.

**Reads: a read near the head and far behind** (relay built from a copy; 1,000,000 records of 256 bytes, 1,000 streams, 100 principals, 290 MB, 41 segments; 1,000 records per request; warm page cache; six runs per cell): wall time per record near the head, repeated 0.93 us (0.92 to 0.99), sliding window 0.97 (0.97 to 0.98); far, sequential 0.97 (0.97 to 0.98), random in the first half 0.98 (0.97 to 0.99): **the same to within 4%**. Relay CPU per record 1.23 to 1.38 us; relay allocation 2,130 to 2,190 bytes per record (a record is about 290 bytes on the wire); relay resident set 43 to 44 MB. In the near-head allocation profile `wire.AppendFrame` is 73.6% of bytes allocated (6,361 MB of 10,884 MB) and quill's read-buffer pool 24.9%. The copy of the growth fix (L1-16) in the relay process: wall 0.93 to 0.85 us per record (near head, repeated), 1.26 to 1.05 us of relay CPU, 2,140 to 1,610 relay bytes per record; in-process `BenchmarkRead` 6 runs each, parent about 883k ns/op (3,170 KB/op) and candidate about 791k (-10.4%, 2,450 KB/op).

**Reads: idle followers and a followed topic** (relay process, 65 s windows, three per cell): waiting readers only, CPU as a share of one core, median (range): 0 waiters 0.06% (0.06 to 0.08), 17.2 MB resident; 64 waiters 0.12% (0.11 to 0.12), 32.8 MB; **256 waiters (the default `limits.waiting`) 0.22%** (0.20 to 0.28), 298 goroutines, 34.5 MB heap in use, 39.3 MB resident (about +23 MB; 72% of the heap, 11.8 MB of 16.5 MB, is quill's read-buffer pool, quill's and read only here). A followed topic (256 waiters, one appender at 10 records a second, 2,560 deliveries a second, 30 s windows): no waiters 3.10% of a core; **256 waiters over 16 principals 47.9%** (45.8 to 49.0), 298,000 mallocs/s; over 32 principals 47.9% (47.3 to 51.2); so about **175 to 190 us of relay CPU per delivered record** and 116 mallocs per delivery. Of the profile (13.68 s of samples) 77.7% is flat in `syscall.rawsyscalln` (TLS write 30.6% cumulative, TLS read 10.1%, `os.Stat` of the bindings file 14.0%, quill's read of the record 22.3%), `mallocgc` 1.6%, GC 1.2%. Parsing the query five times per read is 17.4% of allocated objects but `mallocgc` is 1.6% of CPU: not proposed. Removing the `stat` in the fan-out (A B A B, six values) gave medians 50.3 against 47.6 of 50 points with overlapping ranges (46.7 to 48.9): inside the noise. A consumer read costs the same as a reader read (one-record requests, us per request, six runs of 1,000: Reader `[140.1 93.9 92.6 94.8 94.8 93.8]`, Consumer `[84.6 85.6 87.2 87.1 85.1 84.8]`). 4, 8, 9 and 16 followers of one principal woken by one append (beyond `per_principal` 8): delivery p50 13 ms in each, max 16, 17, 16 and 25 ms. In the 16-principal run the relay logged `principal_busy` (429) lines with `held_back` up to 166; the lens filtered the warnings out of the 32-principal run, so whether it had none is not known.

**Reads: start-up rebuild with a stale checkpoint** (relay process; the checkpoint at 10% of the records, cloned for every run; "start" is the time from the start of `main` to `server.New` returning; six runs each, parent and candidate interleaved):

| Records | Parent (ms) | Candidate, L1-17 (ms) | Change |
|---|---|---|---:|
| 1,000,000 | 269 (265 to 287) | 217 (216 to 234) | -19% |
| 2,000,000 | 508.5 (507 to 512) | 407 (405 to 411) | -20% |
| 4,000,000 | 980 (977 to 990) | 791 (788 to 798) | -19% |

Cold (no checkpoint): 1M 284.5 (283 to 289) to 233 (229 to 240); 2M 539.5 (534 to 543) to 437 (433 to 444); 4M 1,044 (1,033 to 1,055) to 845.5 (842 to 856). **Growth is linear** (stale, parent 269, 508.5, 980: x1.89 then x1.93 per doubling; candidate x1.88, x1.94; cold parent x1.90, x1.94; about 0.25 us per record folded). Bytes allocated at 4M stale 1,258 MB to 112 MB (-91%); peak resident set 44.0 MB (41.6 to 46.5) to 43.8 MB, unchanged (it grows with the number of streams, about 30 MB per 100,000, not with the records). With 100,000 streams (1,000,000 records, a 4.1 MB checkpoint): stale 374.5 (367 to 383) to 283.5 (273 to 287) ms (-24%); cold 312.5 to 256 ms; resident 70.9 to 68.4 MB, ranges overlapping. With that shape the stale start (374.5 ms) is slower than the cold one (312.5 ms): loading a checkpoint of 100,000 streams costs more than folding the 100,000 records it covers (inferred from the two medians, not isolated); a checkpoint pays when the records behind it outnumber the streams by a few times. The checkpoint file written by a relay that folded the million-record log without a checkpoint is byte-identical between parent and candidate (sha256 prefix matched, 42,931 bytes both; verified by the lens). The fixer's own harness later measured the fold alone (section 6.1, L1-17).

**Reads: the checkpoint write path** (`go test -bench -count=6`): `Table.Snapshot` (under the topic lock) 0.846 ms (10,000 streams), 8.21 ms (100,000), 84.3 ms (1,000,000), ratios 9.7 and 10.3 per tenfold; `wire.AppendCheckpoint` (outside the lock) 0.47 ms and 3.72 ms (7.8x); `DecodeCheckpoint` plus `Table.Load` 2.07 ms and 19.4 ms (9.4x); `writeCheckpoint` per call 9.9 ms (1 stream), 9.8 ms (1,000), 16.2 ms (100,000), dominated by two fsyncs. Presizing the encode buffer: 3.72 to 2.93 ms and 21 MB to 4 MB allocated, 0.8 ms of a 16 ms write and outside the lock: not a finding. The effect of a checkpoint's fsync on the acknowledgement latency of concurrent appends was not measured (on macOS `F_FULLFSYNC` flushes the drive's cache, so they likely interfere).

### 3.11 What is bound by the platform (not to chase)

- **fsync.** One quill flush is about 9.1 to 9.8 ms on the Mac (two `F_FULLFSYNC`s: the data and the marker file's create, fsync and rename, about 4.0 and 5.0 ms) and about 1.2 ms on host A, of which the marker file is two thirds. It is the unit of every ingest figure and is the drive's; the marker's own fsync is quill's (read only here) and a durability matter. No fsync was touched or proposed removed by any lens.
- **One and ten senders at one record per request.** 96 and 433 records/s on the Mac: one or two flushes per request; nothing in the relay is on this path (CPU idle). Single-sender throughput is unchanged by every variant tried (96, 100, 95 records/s).
- **Loopback sockets, TLS 1.3 and HTTP/2 in the standard library.** 77% of all samples at 100 x 1 on the Mac at a fast flush are socket `read` and `write` syscalls (3.3 cores of 10), the relay's own handler 8%; on host A 30% (`Syscall6`) with user plus sys 1.4 of 2 cores. 134 to 150 allocations and 15.7 to 16.4 KB per one-record request, client and server together; the allocation top is `net/http`'s HTTP/2 framing and headers.
- **Go timer granularity.** `Sleep(100us)` takes 131 us on the Mac and 1.09 ms on host A; it shapes decision 75's wait.
- **The kernel's `stat`** does not scale across cores on APFS.
- **Syscalls in a read fan-out** (78% of sampled relay CPU) and quill's per-scan buffer pool (21 to 25% of bytes allocated in reads, 72% of the live heap with 256 waiters): the protocol's shape (one request per wake) and quill's; not removable by relay code.
- **A full TLS 1.3 handshake** with two Ed25519 keys, about 0.8 ms on loopback; sessions cannot resume by design.
- **A cold read or a cold start-up** is disk-bound; the reads lens could not drop the page cache (no privilege) and did not measure one.

## 4. The 54 items

One row per item, in id order. Severity is the final one as the data gives it (L1-9 and L1-15 were not attacked and carry triage's). The verdict is the final one. Semantic is triage's flag: the fix changes a numbered decision, a CLI output or a wire or stored format, or is held by caution. Class: **new** or **prior-held**. A fixed item's disposition carries the fix commit on `main`; a held item has an entry in the "Wave 4 (L1)" section of [../decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md).

| Id | Kind | Class | Severity | Verdict | Semantic | Disposition | Title |
|---|---|---|---|---|---|---|---|
| L1-1 | test | new | medium | CONFIRMED | no | fixed, `0f57edf` | `TestReadBounds` asserts the waiting count immediately after `Close`, on a listener `Close` does not drain |
| L1-2 | test | new | medium | CONFIRMED (arbiter, after a split) | no | fixed, `2788d21` (FIXED-UNPROVEN) | The network crash test picks its relay port with a close-then-rebind race in the ephemeral range |
| L1-3 | test | new | info | PLAUSIBLE | no | fixed, `ec2ba49` | `TestStreamAppend` "deadline exceeded after 0 requests" not reproduced; its last case gives a cold TLS connection an absolute 60 ms |
| L1-4 | gap | new | low | CONFIRMED | no | fixed, `261e3c1` | Untested failure and recovery paths: key-file creation fallback, key rotation last error, adopted-tail sync, multi-listener reload stat |
| L1-5 | gap | new | low | PLAUSIBLE | no | fixed, `8bffd9b` | `hack/fuzz.sh` discards the engine output of every passing target |
| L1-6 | doc | new | low | CONFIRMED | no | fixed, `f4fd455` | The `bench_test.go` reproduction line says `-benchtime 5s`, the baseline says 3s |
| L1-7 | doc | new | low | CONFIRMED | no | fixed, `547b513` | `benchmark-baselines.md` still says a request waits up to a millisecond (decision 75) |
| L1-8 | doc | new | low | CONFIRMED | no | fixed, `547b513` | The baseline's fsync probe cannot be reproduced from the record |
| L1-9 | perf | prior-held | info | not attacked (prior) | yes | prior, held (A1-3); a measured non-finding | A bounded linger gives no measured gain, so no case to change decision 75 |
| L1-10 | hygiene | new | info | PLAUSIBLE | no | fix rejected, not applied, open (section 6.3); **landed 2026-11-30 in `0aeb4ed` and `6cde44a`** | The Linux recipe leaves Go telemetry counters outside the run directory |
| L1-11 | perf | new | medium | CONFIRMED | no | confirmed, fix not finished, open (section 6.1) | Size `store`'s envelope buffer once (100 senders x 100 records on a slow flush: +67%) |
| L1-12 | doc | new | low | CONFIRMED | yes | held | Decision 75 and `server/topic.go:30-33` claim a several-fold loss without the linger; true on macOS, not on the Linux virtual machine |
| L1-13 | perf | new | info | REFUTED | yes | refuted | A shorter linger gains 25% at 10 senders x 1 record on a fast flush and loses up to 38% on a slow one |
| L1-14 | perf | new | info | PLAUSIBLE | no | fixed, `50c3b0e` | A new stream at a full table scans 1,024 entries twice under the topic lock |
| L1-15 | degradation | prior-held | info | not attacked (prior) | no | prior, held (second pass M2) | The checkpoint snapshot holds the topic lock 8.6 ms with 100 full stream tables |
| L1-16 | perf | new | low | CONFIRMED | no | fixed, `e668467` | `scan` builds the read answer with `append` growth of 1.25x, copying it about five times |
| L1-17 | perf | new | low | CONFIRMED | no | confirmed, fix not finished, open (section 6.1) | The start-up rebuild copies every payload it only reads the header of |
| L1-18 | perf | new | low | PLAUSIBLE | no | held | The client reads an answer with `io.ReadAll`'s 512-byte start and 1.25x growth |
| L1-19 | degradation | new | low | PLAUSIBLE | no | fixed, `0b6e308` | K concurrent first requests on one `Client` open about K full TLS handshakes and keep the connections |
| L1-20 | gap | new | info | PLAUSIBLE | no | held | A wake of a waiting read reads the record twice, and quill has no wait-only call |
| L1-21 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` (FIXED-UNPROVEN) | Checkpoint described as only a shorter rebuild, a lower bound, the same table the log gives |
| L1-22 | doc | new | medium | CONFIRMED | no | fixed in part, `722ba1e` (FIXED-UNPROVEN) | `runningWriteTimeout` is documented as the listeners' value but takes the minimum with the stored one, and the `Reload` error says "running" |
| L1-23 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` | `Close` and `Reload` docs: "the first error", unstated drain bound, "its checkpoint is written" |
| L1-24 | doc | new | low | CONFIRMED | no | fixed in part, `722ba1e` | `StreamTTL`: "a retry that arrives later is stored again" holds only after a checkpoint of a changed table |
| L1-25 | doc | new | info | CONFIRMED | no | fixed, `722ba1e` | Doc comment names the wrong function (`held` against `heldLocked`) |
| L1-26 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` | `readBody` and `classify` docs omit statuses they produce; "refusals of the ingest path" covers more than ingest |
| L1-27 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` | `access.go` and `auth.go` exported contracts omit rules the code applies |
| L1-28 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` | `server.go` and `reloadstat.go` public docs state more than the code keeps |
| L1-29 | doc | new | low | CONFIRMED | no | fixed, `722ba1e` | `relayFlushBytes` doc omits that the relay also sets `MaxBufferBytes` when neither is set |
| L1-30 | doc | new | info | CONFIRMED | no | fixed, `722ba1e` | Two test comments: a rule the test does not exercise and a wrong decision cite |
| L1-31 | doc | new | medium | CONFIRMED | no | fixed in part, `f4fd455` | A producer is told the relay lost records when it only forgot the stream |
| L1-32 | doc | new | medium | CONFIRMED | no | fixed in part, `e60ee14` | The shipper counts and warns "the relay holds less than this shipper shipped" for a forgotten stream |
| L1-33 | doc | new | low | CONFIRMED | no | fixed, `f4fd455` | `client.go` claims that the code does not keep on boundary paths |
| L1-34 | doc | new | low | CONFIRMED | no | fixed, `f4fd455` | Reader and consumer comments that contradict each other or the code |
| L1-35 | doc | new | low | CONFIRMED | no | fixed, `f4fd455` | Exported identifiers whose contract is not stated |
| L1-36 | doc | new | low | CONFIRMED | yes | held | An error message offers `-init` to commands that refuse it |
| L1-37 | doc | new | low | CONFIRMED | yes | held | Usage and summary text that leaves out what the code enforces |
| L1-38 | doc | new | low | CONFIRMED | no | held | Restart-only settings are not marked on the listen and access tags, the topic rows, the daemon's SIGHUP comment, or the reference; `Async`'s flush promise ignores an ended context |
| L1-39 | doc | new | low | CONFIRMED | no | fixed, `cb109a2` | `wire.NextPinHeader` comment says the header is the next key only |
| L1-40 | doc | new | low | CONFIRMED | no | fixed, `cb109a2` | `wire/control.go`: `DecodeControl` accepts null; `LeaseResponse` comment omits release |
| L1-41 | doc | new | low | CONFIRMED | no | fixed in part, `cb109a2`; the message text open | `DecodeAppendRequest`: first sequence 0 is refused with "records pass the largest sequence" |
| L1-42 | doc | new | low | CONFIRMED | no | fixed, `c93cff3` | `streams.go`: `Load` comment reads as if an over-limit principal comes back to its limit; `Undo` does not reverse `LastUsed` |
| L1-43 | doc | new | low | CONFIRMED | no | fixed, `13f59aa` | `keys/store.go`: `Issue` does not tie the retired key to the principal; `Redeem`'s comment names a dead guard; `List` returns data with its error |
| L1-44 | doc | new | low | PLAUSIBLE | no | fixed in part, `13f59aa` | `keys/file.go`: `Create` takes pins that `Load` refuses |
| L1-45 | doc | new | low | CONFIRMED | no | fixed, `c606171` | `atomicfile.WriteFile`: "readable by its owner only" is false when the temporary file already exists with a wider mode |
| L1-46 | doc | new | low | CONFIRMED | no | fixed in part, `ed2bc19` | `keystest`: "authenticated exactly as a real one" while `Relay.TLS` leaves session tickets on |
| L1-47 | hygiene | new | info | CONFIRMED | no | fixed, `9a64fb7` | `wire/errorbody.go`: `EncodeError` cuts the message by bytes, in the middle of a rune |
| L1-48 | doc | new | info | CONFIRMED | no | fixed, `cb109a2` | `wire/wire.go`: package doc says a decoder accepts exactly the bytes its encoder writes, without the version 1 checkpoint |
| L1-49 | hygiene | new | low | CONFIRMED | no | fixed, `fc50810` | Two functions that only tests call sit in non-test files (`lockFile`, `keys.Store.Lookup`) |
| L1-50 | simplify | new | low | CONFIRMED | no | fixed, `36e8cdc` | Two nil-table guards in `server/topic.go` that no path reaches, removed once and re-added twice |
| L1-51 | test | new | low | CONFIRMED | no | fixed, `1f6f390` | `TestReadBounds` cannot fail on the records-per-read cut |
| L1-52 | test | new | low | CONFIRMED | no | fixed, `f2a5643` | `Reload`'s "wait shorter than the running write timeout" check is not pinned at equality |
| L1-53 | test | new | low | CONFIRMED | no | fixed, `0e9ea55` | `Run`'s "consumer ahead of the log" guard is not pinned at one record ahead |
| L1-54 | dedup | new | low | PLAUSIBLE | no | fix rejected, not applied, open (section 6.3); **closed 2026-11-30 as not done, by decision** | Small test helpers copied across packages |

## 5. The candidates

One entry per item, in id order: the claim, the prior record, the skeptics' verdicts with the evidence they gave (a reproduction, a measurement, or what they read), and the disposition with the fix-skeptic's outcome. A skeptic's reasoning is abridged to its decisive points. Where the data's fix-skeptic outcome and the skeptics' own findings differ, both are given. "Prior" is triage's reference. The lens that raised each item is named; the nine lenses are those of section 2.

### 5.1 Tests, gaps and documents about the measurements (L1-1 to L1-10)

**L1-1 `TestReadBounds` asserts the waiting count immediately after `Close`** (test; new; CONFIRMED, medium; raised by the macOS operational lens).
- *Claim.* `server/read_test.go:276-278` reads `waitingNow(s)` once, straight after `s.Close()`, on a server the test serves through `httptest` (`server/http_test.go:31-38`), where `Close` has no `http.Server` to shut down.
- *Prior.* A1 round 1 `audit-followups.md` ("A flake in TestReadBounds, caused by F48", fixed `dd9f745`, in HEAD): a different cause, a woken read refused `principal_busy`. The present cause is not in any record, so new.
- *Skeptics.* Both CONFIRMED, medium. By reading: `Server.Close` (`server/server.go:489-504`) waits only on `s.inflight`, which only `Server.append` joins; a read never does. `Close` cancels the quit context, which wakes each waiting read through `context.AfterFunc`, and the woken read gives its place back on its own handler goroutine after `Close` returns. The second skeptic reproduced the failure in a scratch copy and confirmed the claimed fix removes it. Rates (lens, section 3.4): 0/50 alone; 35/50 plain and 9/50 `-race` at `GOMAXPROCS=1`; the same at `v0.1.5` (30/50 and 11/50).
- *Disposition.* Fixed in `0f57edf`: the check is now `waitFor(t, "the answered reads to give their places back", func() bool { return waitingNow(s) == 0 })`, the repository's own helper with its existing 10 s bound; no production code and no timeout changed. Fix-skeptic FIXED-VERIFIED: at `GOMAXPROCS=1` the parent failed 43/50 plain and 11/50 under `-race` ("2 reads still waiting after Close") and the fix 0/50 plain (twice) and 0/50 under `-race`; a mutation in which a read leaks its place only after the relay closes still fails the fixed test after the 10 s bound; `go doc -all ./server` identical. The other test that reads `waitingNow` after a wake already used `waitFor`. Not run: Linux.

**L1-2 The network crash test picks its relay port with a close-then-rebind race** (test; new; CONFIRMED by arbiter, medium; macOS operational lens).
- *Claim.* `freeAddr` (`client/crash_test.go:144-151`) binds `<loopback>:0` and closes it; the helper process rebinds that address in a loop of 200 x 5 ms (`:87-92`) and then dies with "fatal listen". The port is in the OS's ephemeral range (49152 to 65535 here).
- *Prior.* `a6-format-compatibility.md:773` and `a3-threat-model.md:877` record that this flake class was not observed in those waves; no entry exists. It is in the task's known-flaky list.
- *Skeptics.* A split. REFUTED, low: not reproduced (1 run alone ok in 21.6 s; 6 iterations of `go test ./...` and more), and "what I could not support is the claim that this close-then-rebind race is the cause". CONFIRMED, low: the window exists and the failure reproduces with the exact message, "the cause is partly different from the claim's warrant". The arbiter CONFIRMED: it captured the port holder at the moment of failure, a listener in another package's test process, so the cause is the race on a shared ephemeral range under `./...`. Evidence of the lens: 1 failing iteration in 21 at head, 5 of 8 sub-tests of that iteration failing on contiguous ports 54727 to 54733; 0/50 alone at each commit.
- *Disposition.* Fixed in `2788d21`, **FIXED-UNPROVEN**: `freeAddr` now picks a random port in [10000, 30000), probes it with `net.Listen`, closes it and records it in a mutex-guarded map so the eight parallel sub-tests of this process never share one; a deterministic test (`TestFreeAddrStaysOutOfTheEphemeralRange`) asserts the port is below the ephemeral range, unique and bindable (fails on the parent 3 of 3 with ports 54827 to 54829; passes 20 of 20 under `-race`). The fixer chose not to pass the listener to the helper with `cmd.ExtraFiles`: a listening socket held by the test would accept connections while no relay runs, removing the refused-connection path the test exists to exercise. Fix-skeptic: the flake itself was never reproduced before the fix, so the new test proves the property, not that the flake is gone; the fix-skeptic's own probe showed that on macOS a Go listener binds over the local address of an established loopback connection, so "a client's source port equals the relay port" alone does not block a bind, and **which socket held the port in the original failure is unidentified**; the fix avoids the whole ephemeral range, covering whichever it was (inferred from a synthetic churn run in which 3 of 6 runs failed with a port inside the range and 0 of 6 with one outside). After the fix: 0 failures in 5 iterations of `go test ./...` and in the gate, which proves nothing at a rate of about 1 in 21. The residual: another process could still hold a port in 10000 to 29999 between the probe and the helper's bind, and two test processes could pick the same one; the 200 x 5 ms retry remains the net. If it recurs, capture `lsof` for the port from the helper's fatal path.

**L1-3 `TestStreamAppend` "deadline exceeded after 0 requests" not reproduced** (test; new; PLAUSIBLE, info; macOS operational lens).
- *Claim.* The last case of `TestStreamAppend` (`client/producer_test.go:729-735`) gives a fresh `dial(t, serveTLS(t, down), nil)` client one `context.WithTimeout(..., 60ms)` against a relay that answers 503 and asserts at least two requests were seen; the backoff is 2 ms (`client/helpers_test.go:132`).
- *Prior.* Named in the task's known-flaky list; `silent-degradation.md:1229` and `a6-format-compatibility.md:773` record it did not fail in those waves.
- *Skeptics.* Both PLAUSIBLE, info. The mechanical parts hold by reading (`client/producer.go:460-466`, `client/stream.go:127-140`): "0 requests seen" can only mean the first handshake plus request did not fit in 60 ms. Neither could make it fail on an unmutated tree; the second reproduced the mechanism under injection. The lens ran 0 failures in 300 runs per commit under six conditions (section 3.4).
- *Disposition.* Fixed in `ec2ba49` (FIXED-VERIFIED): the scripted relay answers 200 to its first request and 503 to every later one; a first `Append` with a background context sets the connection up, the 60 ms context starts after, and the assertion is `DeadlineExceeded` plus at least two requests after the first. A second, helper-only change: `script.ServeHTTP` returns quietly when a request body fails to decode and the request's context is already done. The fix-skeptic injected a 100 ms stall before the test client's first dial: the parent fails 3 of 3 with "context deadline exceeded after 0 requests", the fixed test passes under the same injection; unmutated the fixed test passes 50 of 50 plain and 50 of 50 under `-race`. Sibling tests with a short context on a fresh client (`client/producer_test.go:467` at 30 ms and `:623` at 100 ms, `client/version_test.go:30-49` at 300 ms) were not run under a slow handshake (inferred: the same class; a follow-up if one ever fails).

**L1-4 Untested failure and recovery paths** (gap; new; CONFIRMED, low; macOS operational lens).
- *Claim.* `keys.createInPlace` 0/14, `client.Rotate` 30/38, `server.Reloads` 14/18 and `server.syncNewestSegment` 9/12 have error and recovery branches no test names (rows 1, 5, 4 and 9 of section 3.5).
- *Prior.* `a3-threat-model.md:838` records the `createInPlace` fallback as "read, not run"; `createInPlace` came with `e8b8c31`; `syncNewestSegment` is A1-15 (applied).
- *Skeptics.* Both CONFIRMED, low. Coverage re-run reproduced: `createInPlace` 0.0%, `Rotate` 78.9%, `Reloads` 77.8%, `syncNewestSegment` 75.0%; a grep finds `createInPlace` only at its definition and its one call; no test names "no segment file" or the Rotate last-error path.
- *Disposition.* Fixed in `261e3c1` (FIXED-VERIFIED): four tests (`TestCreateWhereTheDirectoryCannotHoldALink`, `TestReloadsGivesTheShortestTimeoutOfSeveralListeners`, `TestSyncNewestSegmentWithNoSegmentIsAnError`, `TestARotationThatCannotWriteTheKeyFileKeepsTheBoundKey`) plus one for Rotate's refusals before it starts; the one production edit is an unexported seam, `var link = os.Link`, in `internal/keys`. Coverage after (`-coverpkg=./client,./internal/keys,./server`): `createInPlace` 85.7%, `Rotate` 92.1%, `Reloads` 100%, `syncNewestSegment` 83.3%. The fix-skeptic mutated each named path: killed `createInPlace` without `O_EXCL`, with mode 0o644, returning an empty `File`, without the fallback; `syncNewestSegment` without the empty-list check; `Reloads` with `max` for `min` in each timeout, with only the first listener, without seeding; `Rotate`'s last error changed, swallowed, with the wrong path, with `.new` removed or left. Survivors, so still not pinned: `createInPlace` with no `Remove` on failure, no `Sync`, no `SyncDir`, a write one byte short; `syncNewestSegment` taking the first name rather than the newest. Still untested: `createInPlace` lines 186-188 and the write, sync and directory-sync failures (they need a fault), `Rotate` lines 292, 301, 304, and `syncNewestSegment`'s Glob and Open errors (section 9 and `untestable-without-x.md`).

**L1-5 `hack/fuzz.sh` discards the engine output of every passing target** (gap; new; PLAUSIBLE, low; benchmarks and fuzz lens).
- *Prior.* `audit-second-pass.md` records the fact ("the script keeps a passing target's output only when it fails, so their execution counts were not kept"); no decision makes it deliberate.
- *Skeptics.* CONFIRMED and PLAUSIBLE, low. By reading `hack/fuzz.sh` at `02d957f`: line 11 sets a temporary log with a trap, line 28 sends the engine's output to it, line 31 prints it only after a failure; a passing target prints only its `==> fuzz` line, and the only checks are the exit status and `ran = 0`. By running the engine on a scratch copy: `-fuzz '^FuzzRetryAfter$' -fuzztime 2s` printed `fuzz: elapsed: 2s, execs: 112474 (55231/sec), new interesting: ...`.
- *Disposition.* Fixed in `8bffd9b` (FIXED-VERIFIED): a passing target now prints the engine's last progress line that carries a count (`grep 'execs:' "$log" | tail -n 1`, keyed on `execs:` because a very short run prints only baseline-coverage lines), or "fuzz: no execution count reported by the engine"; the exit status is unchanged and no execution floor was added (a threshold is a policy choice). The fix-skeptic ran `FUZZTIME=4s hack/fuzz.sh` on a scratch copy: all 18 targets printed one line, exit 0; a stub `go` with no `execs:` line printed the fallback and exited 0. The gate (section 10) now shows 18 such lines.

**L1-6 The `bench_test.go` reproduction line says `-benchtime 5s`** (doc; new; CONFIRMED, low; two lenses: benchmarks and fuzz, operational Linux).
- *Evidence.* `client/bench_test.go:24` gave `-benchtime 5s -count 5`; the baseline says "median of 5 runs of 3 seconds" (line 6), gives `-benchtime 3s` (line 10) and uses 3 s again at lines 77 and 197. The comment presented its command as the one that produces the baseline.
- *Prior.* Only `benchmark-baselines.md` and `a1-round4-simplify.md:67` (a different command) mention `benchtime`.
- *Disposition.* Fixed in `f4fd455` (one of the five items of that commit): the comment now says 3s. Verified by the fix-skeptic that no other copy of the command remains.

**L1-7 `benchmark-baselines.md` still says a request waits up to a millisecond** (doc; new; CONFIRMED, low; operational Linux lens).
- *Evidence.* `docs/audits/reference/benchmark-baselines.md:57-58` said "Decision 75 has a request wait up to a millisecond for those queued behind it", in the present tense; decision 75 and `server/topic.go:24-34` say ten sleeps of a tenth of a millisecond, "not a 1 ms bound": about 1.2 to 1.3 ms on darwin and about 11 ms on the Linux hosts.
- *Prior.* A1-3 (applied `55888dc`) fixed three other places; this one was outside its list.
- *Disposition.* Fixed in `547b513` (FIXED-VERIFIED): the baseline now states the ten-sleeps form and both figures. The fix-skeptic measured a bare loop of those ten sleeps, 200 runs: darwin median 1.18 ms (p90 1.22 ms); a Linux host median 10.96 ms (p90 11.17 ms).

**L1-8 The baseline's fsync probe cannot be reproduced from the record** (doc; new; CONFIRMED, low; operational Linux lens).
- *Evidence.* Line 79 of the baseline: "A probe of 3,000 `fsync`s of a small file on the relay host (3 runs): median 0.46 to 0.50 ms, 99th percentile 1.7 to 2.4 ms, maximum 12 to 16 ms." It names no program, write pattern, size or file state, and no probe program is kept (the only `linux-run` file was the load driver). The lens ran the two plausible patterns: append 0.44 to 0.49 ms, overwrite 0.17 to 0.23 ms, a 2.5x difference (section 3.8).
- *Disposition.* Fixed in `547b513` (FIXED-VERIFIED): a stdlib-only reconstruction was added as `docs/audits/reference/linux-run/fsyncprobe.go.txt` (appends 256 bytes to a fresh file and times only the `Sync`) and the baseline now says the program and pattern were not kept and that the append is inferred. The fix-skeptic built it (vet and gofmt clean) and ran it on a Linux host: append median 0.39 to 0.44 ms, overwrite 0.17 ms (a ratio of about 2.4), agreeing with the recorded 0.46 to 0.50; its p99 (0.7 to 0.9 ms) and maximum (4 to 5 ms) do not match the recorded 1.7 to 2.4 and 12 to 16, which the text covers with "of the order". On darwin the probe's figures are about 4 ms because Go's `Sync` is `F_FULLFSYNC` there.

**L1-9 A bounded linger gives no measured gain** (perf; prior-held; info; semantic; operational Linux lens).
- *Prior.* A1-3 (stage2-owner-decisions.md, applied `55888dc`): "making it exact needs the decision 75 ingest measurement repeated first"; the recommended answer was no to an exact loop. This item is that measurement and supports the held answer. Not re-litigated.
- *Evidence.* Section 3.8: a real 1 ms deadline in place of ten sleeps, four alternating rounds on host A, ratios 0.93 to 1.05, every range overlapping. The ingest lens's runs on the Mac and on host A (section 3.10) agree.
- *Disposition.* Prior, held; recorded as a measured non-finding.

**L1-10 The Linux recipe leaves Go telemetry counters outside the run directory** (hygiene; new; PLAUSIBLE, info; operational Linux lens).
- *Claim.* The audit recipe says everything a run needs goes in one directory per host "and all of it is removed when the run ends" (`docs/design/audit-prompt.md:55-56`) and redirects only `GOCACHE` and `GOMODCACHE` (`:61-63`); Go's local telemetry counters go under the user's configuration directory.
- *Prior.* None found.
- *Skeptics.* Both PLAUSIBLE, info. The mechanism was verified on the Mac, not on Linux: `os.UserConfigDir` (the toolchain's telemetry package derives its directory from it), `go env GOTELEMETRY` printing `local`, and `.count` files from earlier runs in that directory. The second skeptic notes `XDG_CONFIG_HOME` is not set anywhere in the recipe. Verified by the Linux lens on host A: six counter files dated 2026-11-25 were the only changes in the home directory.
- *Disposition.* **Fix rejected, not applied** (section 6.3). A documentation fix to `docs/design/audit-prompt.md` (set `GOBIN` and `XDG_CONFIG_HOME` inside the run directory, say earlier counters and binaries are left alone) was reworked once and REJECTED by its fix-skeptic: the recipe runs `hack/gate.sh`, whose `staticcheck` step keeps its own cache at `$STATICCHECK_CACHE`, else the user cache directory's `staticcheck` (on Linux `~/.cache/staticcheck`), outside the run directory, so the new text "redirects Go's own side effects into it" overclaims, and redirecting `XDG_CONFIG_HOME` hides any `go env -w` file under `~/.config/go/env` (a host-side `GOTOOLCHAIN` or `GOPROXY` would silently stop applying). Open: add `STATICCHECK_CACHE` (or `XDG_CACHE_HOME`) to the recipe, say what the `XDG_CONFIG_HOME` redirect hides, and name `~/.cache` in the before and after comparison.
- *Update 2026-11-30.* **Landed** in `0aeb4ed` and `6cde44a`. `docs/design/audit-prompt.md` now sets `GOCACHE`, `GOMODCACHE`, `STATICCHECK_CACHE`, `GOPATH` and `TMPDIR` inside `~/qr-run`; names Go's telemetry counters (the `*.count` files, `upload.token`, `weekends` and the empty `upload` directory under `~/.config/go/telemetry` on Linux) as the one stated exception; says why `GOTELEMETRY=off`, `go telemetry off` and an `XDG_CONFIG_HOME` inside the run directory are not used; and lists `ls -A ~`, `ls ~/.cache` and `ls -R ~/.config` before and after. It took three rounds of fix-skeptic (round 1: the binary `go install` leaves in `~/go/bin`; round 2: the client crash tests leaving about 980 `relay-client-test*` directories in the temporary directory, fixed in the tests by `8531dee`; round 3: `0aeb4ed` FIXED-VERIFIED), beyond the stage rule of one rework, which the driving session exceeded because the last fix was one line. `6cde44a` was written by the driving session and not checked by a skeptic. Not run on Linux; the Linux paths are inferred from the Go source.

### 5.2 Performance and degradation (L1-11 to L1-20)

**L1-11 Size `store`'s envelope buffer once** (perf; new; CONFIRMED, medium; ingest lens).
- *Claim.* `topic.store`'s envelope buffer (`server/topic.go:222`) starts nil and is grown by `append` (`envelope.Append`, `:273`) under the topic lock; allocating it once raises throughput at 100 senders x 100 records on a slow flush by 67% (124,620 to 207,800 records/s, ack p50 81 to 47 ms) with the bytes unchanged.
- *Prior.* None (a grep for presize and preallocate in `docs/audits` finds only the M2 snapshot change).
- *Skeptics.* Both CONFIRMED, medium. By reading: `buf` is declared with no capacity at `:222`, grown at `:273`, and the `AppendBatch` call at `:235` is under `t.mu`, while the linger and `Sync` at `:198-203` are outside it. One skeptic built a base and a patched copy (a one-line accessor `RecordBytes()` on the request type plus a pre-sized `make`); the other reproduced the gain on macOS (arm64, go1.27.4) with disjoint ranges and no other cell regressed, and did not run Linux, the full suite or the gate. The measurements are in section 3.10: micro 22.2 us and 34 allocations for 100 records to 6.8 us and 3; macro 100 x 100 124,620 (123,048 to 126,339) to 207,800 (204,852 to 278,589), every other cell inside its range; host A inside noise; at an injected 0.2 ms flush no gain. The size is uncertain (two series gave +67% and +115%), the mechanism between a shorter hold and the doubling is inferred, not traced.
- *Disposition.* **Confirmed; the fix was not finished.** The fixer wrote the change (`RecordBytes` on `wire.AppendRequest`; `buf = make([]byte, 0, min(req.RecordBytes()+req.Count*(len(principal)+envelopeOverhead), t.maxBatch))`, plus `server/store_alloc_test.go` and `internal/wire/recordbytes_test.go`) and was cut off before the performance gate, vet, `-race`, the gate and the commit; it is **not on `main`**. What it observed (reported): a 100-record `store` makes 28 allocations without the change and 17 with it, and the test pins a bound of at most 20; the new tests were not run after the last edit; the alternating A/B had completed only the first part of round 1 and the machine was loaded (load 3 to 7). Section 6.1 says what finishing it needs.

**L1-12 Decision 75 and `server/topic.go:30-33` claim a several-fold loss without the linger** (doc; new; CONFIRMED, low; semantic; ingest lens).
- *Claim.* "Without the wait every request behind the first waits out a flush of its own: no test result changes, and ingest under many concurrent senders slows several-fold" (`server/topic.go:30-33`, repeated at `:195-197`) and decision 75's "about 9,000 to about 114,000 records a second" are true on the Mac and not on the Linux virtual machine the owner runs in production.
- *Prior.* A1-3 reworded decision 75 on the length of the wait (applied, the owner's call); this is a different statement of the same decision, the benefit.
- *Skeptics.* Both CONFIRMED, low. The comment names no platform and decision 75 scopes its figure only as "the build machine". On the Mac removing the wait divides 100 x 100 by 10 and 10 x 100 by 4 (reproduced); on host A, no linger, 100 us and a yield wait all fall inside the shipped value's ranges in every cell (section 3.10).
- *Disposition.* **Held** (it rewords a numbered decision): ledger entry L1-12.

**L1-13 A shorter linger gains 25% at 10 senders x 1 record on a fast flush** (perf; new; REFUTED, info; semantic; ingest lens).
- *Claim.* At an injected 0.2 ms flush a nominal 100 or 300 us linger gives 17,700 against 14,190 records/s at 10 x 1 (ranges disjoint), and costs up to 38% at the real flush.
- *Skeptics.* Both REFUTED, info. The first could not reproduce the fast-flush gain from a shorter linger (moderate confidence) and reproduced only the real-fsync half (a shorter linger is much worse), "and that half is not what makes the item a finding"; the item's own rebuttal concedes the fast-flush gain appears only under an injected delay on a Mac with 131 us timer granularity. The second reproduced the slow-flush half and not the fast-flush half, which is the headline gain; each variant changed one line, the `syncLinger` constant at `server/topic.go:34`, in a scratch copy.
- *Disposition.* Refuted; no change proposed. The data is in section 3.10 and it is kept there so nobody repeats the experiment.

**L1-14 A new stream at a full table scans 1,024 entries twice under the topic lock** (perf; new; PLAUSIBLE, info; ingest lens).
- *Claim.* `Room` (`internal/streams/streams.go:78`) and `Advance` (`:97`) each call `oldest` (`:65`), a scan of the principal's streams, under `t.mu` (`server/topic.go:131` and `:149`): 8.7 us per refusal, 19.6 us per eviction, 0.25 us per hit.
- *Skeptics.* Both PLAUSIBLE, info: the mechanics are real (a refusal scans once and an eviction twice; the hit path is a map lookup); a scratch micro-benchmark gave the figures of section 3.10; neither could show an end-to-end cost.
- *Disposition.* **Fixed in `50c3b0e`** (FIXED-VERIFIED), **against the ingest lens's own advice** (section 6.1). `Table.Room` and `Table.Advance` share a per-principal cached least-recently-used stream, trusted only while the stream is still in the table and its `LastUsed` equals the cached value; `Advance` drops the entry whenever the principal's set of streams changes and `Load` drops all. `server/topic.go` is not touched. Measured by the fixer and re-measured by the fix-skeptic, six runs each (`BenchmarkFullTable`, new): refused 7,370 to 8,004 ns/op down to 21.76 to 21.83 (about 350 times faster); eviction 19,463 to 20,394 down to 11,100 to 11,253 (about 1.8 times, one scan instead of two); a hit 14.7 to 16.2 and 14.9 to 16.6, unchanged. The client benchmarks never fill a table, and their ranges overlap before and after: **no end-to-end gain is claimed**. A differential test (`TestVictimCacheAgreesWithAScan`: 200 rounds of 300 random steps against a plain model, with clocks going back, streams named again, idle expiry and checkpoint reload) passes before and after; it is a regression guard, not a failing-before test. Mutations: dropping the `LastUsed`-equality check fails the new test and `TestRoomAndEviction`; dropping the `Advance` drop and the held check together fails the new test; dropping any one of the Advance drop, the held check, the `Load` reset or the `Snapshot` delete alone survives (inferred: equivalent mutants, redundant with each other in every reachable state; the `delete` in `Advance`'s creation branch is not exercised by any test). The first gate run failed once in `server.TestLeases` (`lease_lost` at `read_test.go:470`) while the machine was loaded; `TestLeases` run alone passed 50 of 50 on the fix and 50 of 50 on the parent and `-race -count=20` on the fix; the second gate run was green (section 11).

**L1-15 The checkpoint snapshot holds the topic lock 8.6 ms with 100 full stream tables** (degradation; prior-held; info; ingest lens, and the reads lens measured the same figure).
- *Prior.* `audit-second-pass.md` M2: "Snapshot sorts every stream under the topic lock ... not a defect at a fleet of about 100 principals", made 4 to 6 times faster (presized, per-principal sort; 100,000 streams 47 ms to 8.7 ms). Triage checked that the presized per-principal sort is in the tree (`internal/streams/streams.go:143-175`) and that 8.2 to 8.7 ms matches M2's post-fix figure. Not re-litigated.
- *Evidence.* Section 3.10: 91.9 us for one principal's 1,024 streams, 846 us for 10, 8.58 ms (8.49 to 13.07) for 100, allocating 11.5 MB, every 10 s while the table is dirty (a p99.9 effect, 0.09% of the time); two cheaper sorts tried were 29% slower and 4.7% faster.
- *Disposition.* Prior, held. The reads lens adds that the write itself is the two fsyncs (16.2 ms at 100,000 streams) and outside the lock.

**L1-16 `scan` builds the read answer with `append` growth of 1.25x** (perf; new; CONFIRMED, low; reads lens).
- *Claim.* `scan` (`server/read.go:148-156`) appends one frame at a time to a nil slice; Go grows a large slice by about 1.25x, so an answer of about 290 KB is copied about five times.
- *Prior.* None (decision 90 bounded the answer size, not its allocation).
- *Skeptics.* Both CONFIRMED, low: "I could not refute it. The mechanism and the gain both reproduce. The gain is small and the '7x' figure is overstated." The reads lens measured wall per record -8 to -9% and relay CPU per record -16 to -17% in the relay process, and `BenchmarkRead` -10.4% (about 883k to 791k ns/op) for a first form of the change (section 3.10).
- *Disposition.* **Fixed in `e668467`** (FIXED-VERIFIED, **reworked**). The first form, `slices.Grow(frames, max(need, len(frames)))`, was rejected by the fix-skeptic: it at least doubled regardless of `limits.read_bytes`, so a 4 MiB answer ended in a buffer of up to 9.5 MB where the parent's `append` ended in 4.15 to 4.64 MB, and 256 held answers are what decision 90 sized the memory bound for. The rework is an unexported helper `roomFor`: a full buffer is reallocated exactly at `max(len+need, min(2*cap, maxBytes))`, so the capacity never exceeds the larger of `read_bytes` and the first record's frame (which is taken whatever its size). The fixer's own check: at `read_bytes` 4 MiB, records of 290, 1,000, 8,000 and 100,000 bytes all end in a buffer of exactly 4,194,304 bytes. Two tests were added (`TestScanFramesAreTheRecordsFramesWhateverTheSizes`, `TestScanAnswerCapacityStaysWithinReadBytes`): both capacity assertions fail on the parent ("capacity 1114112 is over the bound 1048576"), the bytes assertion passes on the parent (the bytes are unchanged), removing the cap fails both, and removing the doubling still passes (the tests pin the bytes and the bound, not the speed). `BenchmarkRead`, six interleaved runs each: the fixer 944 to 972 us down to 799 to 819 us per request (about 15%), 3.15 to 3.18 MB down to 2.11 to 2.17 MB per op, 1,264 to 1,239 allocations; the fix-skeptic 881.6 to 911.1 us down to 776.8 to 790.3 us (about 12%), 3.16 to 2.12 MB, ranges disjoint; `BenchmarkFollow` and the six `BenchmarkIngest` cells overlap before and after (the machine was not quiet: load about 3.7, Spotlight indexing). `go doc -all` of every non-internal package identical.

**L1-17 The start-up rebuild copies every payload it only reads the header of** (perf; new; CONFIRMED, low; reads lens).
- *Claim.* `rebuild`'s fold (`server/rebuild.go:98`) reads each batch with `log.Read(from, foldBatch)`, which clones every payload, and then uses only the envelope's principal, stream id and sequence.
- *Prior.* None (second pass M2 is the snapshot, not the rebuild).
- *Skeptics.* Both CONFIRMED, low. By reading quill v0.2.1: `Read` goes through `scanSource` with `copyPayloads` true (`slices.Clone` per record); `Scan` does not clone and its contract (payload valid only during the callback) is respected because `envelope.Decode` copies the principal into a string and the fold drops the payload alias; `Log.Scan` is already in the `topicLog` interface and `server/read.go:149` already uses it. Measured by the reads lens: start-up with a stale checkpoint 19 to 20% faster at 1M, 2M and 4M records, 24% at 100,000 streams, bytes allocated down 91% at 4M, peak resident set unchanged (section 3.10); the checkpoint file the candidate writes is byte-identical to the parent's.
- *Disposition.* **Confirmed; the fix was not finished.** The fixer replaced the loop by a `Scan` callback (decode, `table.Advance`, `next = r.Seq + 1`, a decode error captured and returned first, then the existing gap, error and "no record at" branches) and measured the fold alone with a temporary benchmark (`BenchmarkRebuildFold`, 1,000,000 records of 200 bytes over 1,000 streams, no checkpoint, warm cache, six interleaved runs): the parent 191.0 to 205.4 ms/op, 291 to 295 MB/op, 2,004,940 allocs/op; the candidate 148.5 to 150.8 ms/op, 6.05 to 6.23 MB/op, 1,004,947 allocs/op (about 22% less time, about 98% fewer bytes, ranges disjoint; the machine was loaded by system processes). It was cut off before the client benchmarks, vet, `-race`, the gate and the commit, and the existing rebuild tests were **not re-run**; the change sits uncommitted in a worktree with a temporary untracked benchmark file that must not be committed. It is **not on `main`**. Inferred from reading quill's `scanSource`, not tested: an error met after records is met again by the next scan with a count of 0, so the gap branch still fires; no test covers a gap after progress inside one fold.

**L1-18 The client reads an answer with `io.ReadAll`'s 512-byte start and 1.25x growth** (perf; new; PLAUSIBLE, low; reads lens).
- *Claim.* `Client.do` reads the answer with `io.ReadAll(io.LimitReader(resp.Body, limit+1))` (`client/client.go:351`), which the lens said copies about five times.
- *Prior.* `stage2-owner-decisions.md` A3-13 (client heap per read answer) mentions "io.ReadAll growth" as a residual, not about speed.
- *Skeptics.* CONFIRMED, low and PLAUSIBLE, low. Both found the lens's mechanism wrong for this toolchain: in go1.27.4 `io.ReadAll` starts at 512 bytes, then reads in chunks of 256 bytes growing 1.5x, and ends with one right-sized copy (not 1.25x and not five copies); a doubling reader was 3 to 4% faster on `BenchmarkRead` on a machine that was not quiet.
- *Disposition.* **Held** (the fixer withdrew its change; nothing committed): the gain exists at one answer size only, and the benchmark's answer of about 280 KB lands just under a buffer-size boundary. The fixer's numbers, six interleaved runs: base 794,920 to 805,297 ns/op; variant A (`slices.Grow(b, len(b))`) 747,008 to 766,625 (-5 to -7%, disjoint), 1.93 to 1.95 MB/op; variant B (exact doubling, which bounds slack at 2x) 823,161 to 835,491 (+3 to +4%), 2.56 to 2.59 MB/op; a standalone microbenchmark by answer size (base / A / B, ns/op): 150 KB 29k / 32k / 36k; 280 KB 55 to 57k / 36k / 67k; 330 KB 56 to 59k / 85k / 68k; 600 KB 107 to 110k / 92 to 96k / 164 to 182k; 1.1 MB 172 to 185k / 197 to 203k / 270k; 3 MB 308 to 341k / 308 to 320k / 384 to 398k. A is slower than `io.ReadAll` at 330 KB and 1.1 MB and holds up to 2.26x slack; B is slower from 150 KB up. Records returned by `Read` alias the response buffer, so slack is held by any caller that keeps a record. Ledger entry L1-18.
- *Later, 2026-11-28.* The owner took the recommended answer: **closed as not applied**, with no code commit. The claim text above is corrected here and nowhere else: in go1.27 `io.ReadAll` reads in chunks that grow 1.5x and finishes with one right-sized copy, so the lens's "1.25x growth" and "about five copies" do not hold (verified by reading `io.ReadAll` in the go1.27.4 source); the heading and the claim are as the lens wrote them. The ledger's entry L1-18 says what stays open (a `Content-Length` on a read answer, a new header, is the owner's decision and is not taken).

**L1-19 K concurrent first requests on one `Client` open about K full TLS handshakes** (degradation; new; PLAUSIBLE, low; reads lens).
- *Claim.* `client/client.go:221-223` builds the transport as a clone of `http.DefaultTransport` with no dial gate; the standard library dials once per request that finds no connection and the relay disables session tickets (`server/keys.go:252`), so each costs a full handshake; the relay refuses beyond 128 connections per address (`server/serve.go:105-125`, `server/http.go:85`).
- *Prior.* None (the `a3-threat-model.md` handshake entries concern relay-side logging).
- *Skeptics.* PLAUSIBLE, low (every mechanical part reproduces; no request failed and no guarantee stopped) and CONFIRMED, low (the herd of handshakes and the relay's per-address refusals both reproduce; the claim that the connections are "kept idle until the 90 s timeout" does not reproduce, so that part is wrong). Connections opened per run by the lens, six runs: K=64 `[64 62 63 64 18 39]`, K=200 `[38 121 136 77 80 124]` (section 3.10).
- *Disposition.* **Fixed in `0b6e308`** (FIXED-VERIFIED, **reworked**). The first form, `MaxConnsPerHost = 1`, was rejected; the rework is a first-connection gate in `client.do`: the first request becomes the leader, its `httptrace` `GotConn` hook (or the return of `Do` if no connection was ever obtained) lets the others go, and the others wait for the leader's connection, not its answer, so a long poll holds nobody; each follower stops waiting when its own context ends; a failed leader lets the others dial together. There is no cap on connections, so an HTTP/1.1 embedder dials as before and an append is not blocked behind a long poll (inferred to be why the cap was rejected; the data gives the rework's reasons, not the rejection's). Measured by the fixer with a counting listener, 20 runs per K: parent K=16 all 16, K=64 33 to 64 (median 64), K=100 40 to 100, K=200 73 to 202; fix K=16, 64 and 100 all 1, K=200 1 in 18 of 20 runs and 7 and 32 in the other two (HTTP/2 starts with a limit of 100 streams until the server's settings arrive; inferred from the HTTP/2 defaults, not tested). Against a real relay at the default `conns_per_address`, one client, 4 runs per K: K=64, 256 and 400 gave no refused connection and no failed request in any run. **The cost:** with a blackholed relay (every dial takes its full 250 ms to time out) a herd now fails after two dial times, not one (K=1 250 ms; K=8 and K=64 500 ms); a refused connection still fails at once. Four tests (`TestRequestsThatBeginTogetherShareOneConnection`, `TestRequestsThatBeginTogetherDoNotDialOneAfterAnother`, `TestAWaitingRequestDoesNotHoldTheOnesThatBeginAfterIt` for HTTP/1 and HTTP/2, `TestAWaitingRequestEndsWithItsContext`); only the first fails on the parent ("32 requests that began together made 32 connections, want 1"); the other three guard the new design. Fix-skeptic perf, six interleaved runs, median ns/op fix over parent: Follow 0.995, Read 0.985, Ingest 1.008 to 1.085 (the 100 x 100 ranges overlap, the parent's own spread is about 40%), about 8 to 30 more allocations and under 1 KB more per op. Residual (inferred): a herd of more than about 100 can still spill a second connection, and above 250 (the relay's default HTTP/2 limit) overflows into ungated dials. `go doc -all` identical; the gate green.

**L1-20 A wake of a waiting read reads the record twice** (gap; new; PLAUSIBLE, info; reads lens).
- *Claim.* On a wake `server/read.go:100` calls `log.ReadWait(ctx, from, 1)` and discards the record, then `scan` (`:114`) reads it again; quill has no exported wait-only call (`Log.wait` is unexported).
- *Prior.* A1-12 (ReadWait error swallowed, applied) concerns the same call's error path, not this cost.
- *Skeptics.* Both PLAUSIBLE, info, by reading only: the mechanism is true on the code path; the 12.3% share of fan-out CPU (1.68 s of 13.68 s, from the reads lens's profile) and any real gain are not shown, and the stat experiment of the same lens shows a profile share overstates the gain.
- *Disposition.* **Held** (the fix needs a wait-only call in quill, which this stage cannot make, or a change to decision 52 as amended by F48): ledger entry L1-20.

### 5.3 Documentation and comments, package by package (L1-21 to L1-48)

The comment lenses read every block in their files against the code it describes. A documentation fix was checked by its fix-skeptic by (1) a comment-only diff, run as `git diff -U0 <parent> <commit> -- '*.go' | grep -E '^[+-]' | grep -vE '^(\+\+\+|---)' | grep -vE '^[+-][[:space:]]*(//|/\*|\*)'`, which must print nothing, and by re-reading each new claim against the code, and (2) the gate with `FUZZTIME=0` and a `go doc -all` comparison. Where the script printed a line that was a code line with a trailing comment changed, the fix-skeptic compared token streams with the comments dropped and found none different; this happened for `ship/ship.go:110` (L1-35), the two `TopicStat` field lines (L1-28) and `ship/ship.go:111` (L1-32).

**Package `server` (L1-21 to L1-30), one commit `722ba1e`, FIXED-UNPROVEN, reworked.** The lens read 399 non-test comment blocks (821 lines) in the 13 non-test files and 551 test blocks (996 lines) in 46 test files, every non-test block checked by tracing or running the code (section 9). The fix-skeptic found that the commit changes no code token (go/parser ASTs with comments dropped, all tracked files, identical) and that `docs/reference.md` stays wrong in two rows (see the closing paragraph of this group).

- **L1-21 Checkpoint described as only a shorter rebuild** (low; CONFIRMED by both). `server/topic.go:324-325` ("a checkpoint is only a shorter rebuild"), `server/rebuild.go:23-25` ("only a lower bound, so the table that results holds exactly what is durable"), `server/rebuild_test.go:38-40` and `:235-236` ("costs nothing but a longer rebuild"). Newer code says the opposite: `TopicStat.CheckpointFailing` (`server/server.go:533`) and decisions 42 and 44, because a checkpoint that cannot be written loses what the log cannot restore (a forgotten stream's marks; a reset). Prior: A5-18 (applied `0ae4fd8`) changed the guide and the decisions in words; these four code comments were not in its fix text, so new. Fixed; `internal/streams/streams.go`, `docs/architecture.md` and `docs/protocol.md` were brought into line.
- **L1-22 `runningWriteTimeout` is documented as the listeners' value** (medium as given; both skeptics rated low; CONFIRMED). The comment at `server/server.go:362-363` says "the shortest write timeout of the listeners that are serving, or the stored limits' own when none is"; the code (`:367-370`) starts from `s.limits().WriteTimeout` and takes the minimum with every listener, so the stored value is always a term. `Reload` stores new limits (`:336`), so after a reload that lowered `write_timeout` a later `wait` is held to the lowered value while the listener still runs the old one; the error text (`:288`) calls the value "running", and `Reloads()` (`reloadstat.go:86-96`) reports only the listeners' value once any serves. A skeptic reproduced it by program: a safe reload refused with the error naming 3 s as running while the listener runs 10 s. Prior: A1-22 (applied `fb2cd44`) introduced the comparison; what "running" means is not covered. Fixed in part: the comment, `Reload`'s comment and the user guide's reload paragraph now say the compared value is the shorter of the listeners' and the stored one; **the error string and the `limits.wait` row of `docs/reference.md:338` (generated from a struct tag) are code and remain, open**.
- **L1-23 `Close` and `Reload` docs** (low; CONFIRMED). `Close` "returns the first error a log's final flush met" but joins every topic's error (`server/server.go:513-519`, `errors.Join`); the drain bound (`s.cfg.drain`, default 30 s) is not stated; `Reload`'s "its checkpoint is written" omits that a topic with no log (reopening) gets none and that a `log.Close` error also suppresses it (reported from the lens's scratch tests, which are not in the tree: a reload removing a reopening topic returns nil and writes no checkpoint, the control with a finished reopen writes one). No prior record. Fixed (the fix-skeptic found `Close`'s doc still silent on a reopening topic's missing checkpoint, which `Reload`'s doc states; imprecision, not falsehood).
- **L1-24 `StreamTTL`: "a retry that arrives later is stored again"** (low; CONFIRMED). A stream expires only in `Table.Snapshot` (`internal/streams/streams.go:153-160`), `Get` ignores age, and the append path touches `LastUsed`; a topic with no other change never checkpoints, so a retry after 8 idle days is deduplicated (scratch test: one stream remembered after 8 idle days, expired 0, a retry gives 3 duplicates). Prior: `a1-round4-docs.md:64` and A1-43 touched `scope.md`, not this comment or the two guides' sentences. Fixed in part: `server.go`, `docs/userguide.md` (the "restart or reopen" wording the fix-skeptic found imprecise: `load()` only marks the table dirty, so a retry before the first checkpoint refreshes the stream); **the `stream_ttl` row of `docs/reference.md:352` is generated from a struct tag and still says "A retry that arrives later is stored again" (open)**.
- **L1-25 A doc comment names the wrong function** (info; CONFIRMED). `server/lease.go:85-86` documents `held`; the declaration is `heldLocked` (`:87`), and no `held` method exists on `topic`. Prior: `a1-round4-simplify.md:127` read it and found it tight; the name was not noted. Fixed.
- **L1-26 `readBody` and `classify` docs omit statuses they produce** (low; CONFIRMED). `readBody` ("413 when it is over, 400 when it cannot be read", `server/http.go:543-544`) also returns 408 (`:555-558`, `docs/protocol.md:577`); `classify`'s "refusals of the ingest path" covers every route. Prior: decision 94 (408) did not update the comment; A5-31 concerns the counting. Fixed.
- **L1-27 `access.go` and `auth.go` exported contracts omit rules** (low; CONFIRMED). `LoadRules` returns a non-nil `*Rules` together with the error and `Authorize` on it panics (`r.cur.Load()` is nil, `access.go:110`; scratch test `TestZZLoadRulesOnError`); `Consume` requires read (`access.go:121`); the empty-name probe; the `/v1/enrol` exception in `Authenticator`'s doc needs this module's `*Keys` and an error that does not wrap `ErrUnavailable` (the rework). Prior: `a1-round4-docs.md:217` (A1-41) concerns the user guide. Fixed.
- **L1-28 `server.go` and `reloadstat.go` public docs state more than the code keeps** (low; CONFIRMED). "New refuses ... any Authenticator but Keys" (`server.go:7-9`, `:88-92`) while `underTest = testing.Testing` accepts a fake in any test binary; `TopicStat.Gaps` and `Resets` field comments (reworded: "appends that recorded a gap in a stream"; resets counted "since the relay began serving the topic"); `Reloads`. Prior: none (decision 18 is the seam; A5-17 added `Reloads`, applied). Fixed.
- **L1-29 `relayFlushBytes` omits `MaxBufferBytes`** (low; CONFIRMED). `server/topic.go:36-37` says the constant (8 MiB, `2 * DefaultBodyBytes`) is the logs' `FlushBytes` unless set; `newTopic` (`:84-87`) also sets `MaxBufferBytes` to it when neither is set (quill's default would be 16 times the flush). Prior: A1-28 (`f636ccf`) fixed the code for `MaxBufferBytes` below the default; whether it updated this comment is not shown. Fixed.
- **L1-30 Two test comments** (info; CONFIRMED). `server/ingest_test.go:499-501` says "Check, New and a reload (all one validation) refuse" a checkpoint interval under 1 ms, but the test calls only `Check` and `New`, and `Server.Reload` takes no `CheckpointInterval`; a wrong decision cite at `:543` (decision 53 does not carry the statement attached). Prior: A1-34 is the origin of the rule, not these comments. Fixed.
- **What the group could not close (code tokens, open).** The fix-skeptic's check 6 failed for `docs/reference.md:338` (`limits.wait`, "past the write timeout that is running") and `:352` (`stream_ttl`), both generated from struct tags in `internal/config`, which a documentation-only change may not touch; so L1-22 and L1-24 are only partly closed, which is why the commit is FIXED-UNPROVEN and not VERIFIED. The same applies to the `Reload` error string and a runtime line at `cmd/quill-relay/main.go:771`. Two further imprecisions the fix-skeptic left: `server.go:274-278` says a removed topic's checkpoint "is written if its log is in service", which omits that a `log.Close` error also suppresses it (a later sentence and the Error log cover it).

**Packages `client` and `ship` (L1-31 to L1-35).** The lens read 423 comment groups (994 lines) in `client`, `ship` and `cmd`, the 17 verb summaries and 56 flag usage strings of `quill-relay`, the flag rows of `quill-ship` and `quill-relayd` and the 47 configuration field docs (each default against the code); every default in `docs/reference.md` matches the constant in the code, and the reference is byte-identical to `quill-relay reference` (section 9).

- **L1-31 A producer is told the relay lost records when it only forgot the stream** (medium as given; both skeptics low; CONFIRMED). `client/producer.go:176-179` ("a gap says the relay lost records it had acknowledged as durable"), the Error line at `:516` ("records it acknowledged earlier are missing"), `client/client.go:47-51` and `docs/userguide.md:211-214` say a gap is loss; `Table.Advance` (`internal/streams/streams.go:97-121`) creates a stream it does not hold at mark 0, so a stream the relay forgot (idle past `stream_ttl`, or evicted) that resumes above sequence 1 gets a gap from 1 although the relay holds every record (verified by running, the lens). Prior: A5-30 (`silent-degradation.md:1065`, classed prior-deliberate under decision 14, "if the owner reads the lists strictly, treat as new, low, semantic"); classed new here on the strict reading; the behaviour is decided, the sentence and the log text are what this proposes to change. **Fixed in part** in `f4fd455`: `Producer.Gaps`, `Options.Logger`'s comment, the `send` comment and `docs/userguide.md` now say a gap is either loss or a forgotten stream, that the relay's evicted and expired counts are per topic and count only since the relay opened the log (so a restart resets them), and that they may tell which. **The Error log string at `client/producer.go:537` still reads "records it acknowledged earlier are missing" (a string literal, left under the documentation-only scope; no test matches it).**
- **L1-32 The shipper counts and warns "the relay holds less than this shipper shipped" for a forgotten stream** (medium as given; both skeptics low; CONFIRMED). The same cause in `ship/ship.go:511-514`: `ack.Gap > 0` with `first == contiguous` goes to `relayLost`, a Warn and a `Stat.Gaps` count. Reproduced (a scratch copy, `StreamTTL` 1 s, checkpoint interval 20 ms; five records shipped, 1.5 s idle, a second shipper changing the table, three more records): `Stat{Shipped:8 Gaps:1}`, the Warn from=1 to=5 sequences=5, and the relay holds 1 to 8. Prior: A5-30 and decision 14 as for L1-31; A5-1 (`3dfa15d`) added `Stat.Gaps` and the Warn. **Fixed in part** in `e60ee14` (FIXED-VERIFIED, reworked once): `Stat.Gaps`, `relayLost`, `Run`'s `contiguous` comment and the user guide now name both causes and say the shipper cannot tell them apart. **The Warn at `ship/ship.go:223` ("the relay holds less than this shipper shipped ...") is untrue for a forgotten stream and stays, because `ship/running_restore_test.go:166` and `:203` match it; decision 93 still says the shipper "says at Warn that the relay holds less" (a numbered decision, not touched). Telling the causes apart would need a `State` call before the send, a code change.**
- **L1-33 `client.go` claims that the code does not keep** (low; CONFIRMED). The `*StatusError` that matches `ErrLeaseHeld` "says when the lease ends", but `server/http.go:322-323` maps a lease held by a process on the relay host to 409 `lease_held` with no `Expires` (only a relay-held lease sets it, `server/lease.go:329`); `ErrClosed` is not returned by any `Client` method; `Client.Topic` on a closed client or a bad name; `recordOverhead` 16. Prior: none. Fixed.
- **L1-34 Reader and consumer comments that contradict each other or the code** (low; CONFIRMED). `Consumer.Protected` ("whether the relay's retention keeps this consumer's unread segments", `consumer.go:176-177`) against `reader.go:341-345` (for a stale consumer the flag is the stored one and nothing is held back); `Follow` "keeps trying while the relay cannot be reached" but an undecodable envelope ends the sequence (`reader.go:155`, `:213`, `:258-261`), which is neither a gap nor a refusal; and three more. Prior: A6-5 concerns an unknown-version answer being retried, not these sentences. Fixed; the fix-skeptic notes `Consumer.Protected` is set only when the lease is taken, so "the flag the relay has stored" is as of the take.
- **L1-35 Exported identifiers whose contract is not stated** (low; CONFIRMED). `StatusError.Error`, `RewoundError.Error` and `RewoundError.Is` have no doc; `Shipper.Reset`'s return values; `Stat.Duplicates` (`ship/ship.go:105`) says only "resends after a crash between an ack and a commit", but a retried send whose answer was lost also yields duplicates (`client/stream.go:75-110`, `ship/ship.go:522`). Prior: none. Fixed (`Stat.Duplicates` now names both causes).

**`cmd` and configuration text (L1-36 to L1-38), held**, with their entries in the ledger.

- **L1-36 An error message offers `-init` to commands that refuse it** (low; CONFIRMED; semantic). `openStore` (`cmd/quill-relay/main.go:1099`) appends "(-init makes it, to enrol keys before the relay's first start)" at `:1108` whenever the state directory is missing and `create` is false; `enrol revoke` and `enrol list` pass `false` and declare no `-init`. Verified by running a built binary on an empty directory: `enrol list -root EMPTY` exits 1 with that message; `enrol list -root EMPTY -init` exits 2 with "flag provided but not defined: -init". Prior: CLI-F1 (`audit-second-pass.md`, fixed) introduced the refusal; the hint for the two verbs that lack the flag is in no record. Held.
- **L1-37 Usage and summary text that leaves out what the code enforces** (low; CONFIRMED; semantic). (1) `quill-ship`'s usage `run|reset ... [-reason TEXT]` (`cmd/quill-ship/main.go:73`) reads as optional while `reset` without it exits 2 (`:88`) and `run` ignores it (verified by running); (2) `tail`'s synopsis does not say `-consumer` and `-from` exclude each other (`cmd/quill-relay/main.go:663`; verified: exit 2); (3) `commit`'s synopsis does not say exactly one of `-next` and `-time` is required, and "Set a consumer's offset" (`:74`) does not say a missing consumer is created (verified: `commit -consumer typo-name -next 2` created it and `consumers` then listed it, and a created name counts against `limits.consumers_per_topic` even after a delete); (4) the `-reason` flag text omits the relay's 1 to 200 byte limit (`server/read.go:339-340`). Prior: A6-18 concerns bad integer flag usage, not these lines. Held.
- **L1-38 Restart-only settings are not marked** (low; CONFIRMED). `listen` and `access` (`internal/config/config.go:35`, `:39`) and the ten `topics.NAME.*` rows (`:52-61`) carry no "It changes only at a restart" sentence, though `Root`, the four timeouts and the stream and key fields do; the daemon's SIGHUP comment (`cmd/quill-relayd/main.go:13-15`) and the SIGHUP row of `docs/reference.md:298` say "limits, access rules and the relay's keys change, with no restart" without the exceptions (the four timeouts, `listen`, the access path, a declared topic's log configuration, which `server.go:320-322` and `changedAtRestart` at `cmd/quill-relayd/main.go:412-414` say takes effect at the next start); and `config.Async`'s flush promise ignores an ended context (verified: after the context ends, records logged then `flush(1s)` write nothing; the only non-test caller flushes before cancelling, so no live path). Prior: `audit-second-pass.md` C5 and `a1-round1/audit-docs.md:50` did the other fields. Held (the fix edits struct tags and a Go string and regenerates the reference).

**Packages `internal/wire`, `internal/streams`, `internal/keys`, `internal/atomicfile`, `internal/keystest` (L1-39 to L1-48).** The internal lens read 395 non-test comment groups (819 lines) in 18 non-test files and 278 test groups (497 lines), the 47 `doc:` tags of the configuration and the 98 `fmt.Errorf`, `errors.New` and `badConfig` sites; every non-test group was read and its claims checked, test comments were read and those that state numbers or behaviour cross-checked (section 9).

- **L1-39 `wire.NextPinHeader` comment says the header is the next key only** (low; CONFIRMED by both). `internal/wire/control.go:259-262`; `server/keys.go:154-160` (`announce`) returns the relay's present key for a connection made before the relay moved, before it returns `rk.next` (`server/http.go:437-445`), as `announce`'s own comment says. Fixed in `cb109a2`.
- **L1-40 `DecodeControl` accepts `null`; `LeaseResponse` comment omits release** (low; CONFIRMED). `codec.DecodeStrict` (`jsonv2.Unmarshal` with `RejectUnknownMembers`) reads JSON `null` into the zero value; probe: `DecodeControl[CommitRequest]("null")` returns `{nil, nil}`, while `"null null"`, `"[]"`, `""` and a mis-cased member are refused; `server/lease.go:230` answers a release with an empty `LeaseResponse`, as `docs/protocol.md:250` says. Prior: decision 78 (strict bodies, applied under A1 F17); null is not in the record. Fixed (comments only).
- **L1-41 `DecodeAppendRequest`: first sequence 0 is refused with "records pass the largest sequence"** (low; CONFIRMED). `internal/wire/append.go:72-74` puts three conditions in one `if` with one message; for first 0 and two records the text "stream sequences 0 + 2 records pass the largest sequence" is false (0 + 2 passes nothing). Probe confirmed. **Fixed in part** in `cb109a2`: the doc comment now says the three refusals share one message. **The real fix, splitting the condition so that first 0 says sequences start at 1 (as `server/read.go:56` does for reads), changes an error string and is not applied; nothing in the tree matches the text** (the fix-skeptic's grep found only `append.go:73` and a comment at `wire_test.go:26`). If it is applied, drop the sentence added to the comment.
- **L1-42 `streams.go`: `Load` and `Undo`** (low; CONFIRMED). `Load`'s comment (`internal/streams/streams.go:176-177`) says an over-limit principal "keeps them all until new streams push the oldest out", but a new stream replaces one for one (`Advance`, `:104-111`) so the count falls only by expiry (probe: 5 streams loaded at limit 2, 3 new streams, length 5 and `Evicted` 3); `Undo` restores the mark, the reset count and the time of the last reset, not `LastUsed`, which the reset's `Touch` may have raised. Prior: a1-round1 F-series on the stream table bound and decision 14; the lowered-limit case is not in a record. Fixed in `c93cff3`.
- **L1-43 `keys/store.go`** (low; CONFIRMED by both). `Issue` does not check that the retired key belongs to the principal (`store.go:447` tests only `b.Key == *retires && b.Expires == 0`; probe: `Issue("bob", ..., &aliceKey)` succeeds and redeeming it binds bob's key and retires alice's; the only caller, `server/enrol.go:165`, passes the caller's own key, so this is a missing precondition, not a reachable defect); `Redeem`'s comment (`:498-501`) says the `key == *r` clause stops a run-out key binding itself again, but other clauses already refuse both cases (mutation: removing the clause left `go test ./internal/keys` ok); `List` returns bindings together with the error (probe: 2 bindings, one a duplicate key, with `ErrUnavailable`). Prior: A1-11 (retired key renews itself, applied) and A1-20 (held after a rejected fix) are the neighbours. Fixed in `13f59aa`.
- **L1-44 `keys/file.go`: `Create` takes pins that `Load` refuses** (low; PLAUSIBLE; one skeptic info, the other low). `Create` (`internal/keys/file.go:126-162`) checks neither `MaxPins` nor small-order pins; `Load` refuses both. Probe: `Create` with 3 pins returned nil and `Load` said "3 pins, at most 2"; `Create` with a zero pin returned nil and `Load` said "a key of small order"; a second `Create` at the path said "file already exists", so the file cannot be read and cannot be replaced by the same call. No caller in the tree can trigger it (`keygen` uses `ParseID`, `Enrol` uses `ParseToken`, `Rotate` uses `Load`, all of which refuse a small-order pin). Prior: fuzz items 1 and 2 of `audit-second-pass.md` made `Load` strict; `Create`'s side is not mentioned. **Fixed in part** in `13f59aa`: `Create`'s comment says it checks nothing and what its callers take pins from; **`Create` still accepts pins `Load` refuses (a code change, not applied)**; the fix-skeptic notes `UpdateContext` (`:269`) checks `MaxPins` and not small order, also outside this item's scope.
- **L1-45 `atomicfile.WriteFile`: "readable by its owner only"** (low; CONFIRMED). With `tmp` set the file is opened with `O_CREATE` and mode 0600, which applies only on creation, so a temporary file that already exists with mode 0644 keeps it and the rename carries it to the target (probe: target `-rw-r--r--`); the only caller with `tmp` set is `server/rebuild.go:146` (the checkpoint file); the other two callers pass an empty `tmp` and `os.CreateTemp`, always 0600. Prior: the threat model lists `atomicfile` usage, not this mode case. Fixed in `c606171` by words (a `Chmod` would change a stored file's mode, a code change).
- **L1-46 `keystest`: "authenticated exactly as a real one"** (low; CONFIRMED). `internal/keystest/keystest.go:1-4` and `:58-60`; `Relay.TLS` (`:64-69`) leaves session tickets on and shows one fixed certificate, where `Keys.TLSConfig` (`server/keys.go:234-254`) sets `SessionTicketsDisabled: true` (a resumed session would skip the certificate exchange) and looks the current key up at each handshake. Reproduced: a test listener on `Relay.TLS()` with a client keeping a session cache gave `DidResume` false, true, true. Prior: `a1-round4-dedup.md:215` ("Considered and not recommended" item 3) records the difference but not the doc claim. **Fixed in part** in `ed2bc19`: the package doc, `Relay.TLS`'s comment and `README.md:57` now say where a test relay differs; **setting `SessionTicketsDisabled` in `Relay.TLS` (a one-line code change) is left to the owner**; no test dials a `Relay.TLS` server with a session cache today.
- **L1-47 `wire/errorbody.go`: `EncodeError` cuts by bytes, in the middle of a rune** (hygiene; CONFIRMED, info). `internal/wire/errorbody.go:61-66` sliced `Message` and `Code` by byte count; `internal/logbudget`'s `Cut` backs up with `utf8.RuneStart`. Probe: a 400-rune message cut at 512 bytes ended in U+FFFD (3 bytes), so the decoded message could be 514 bytes against the documented 512, and a `Code` cut mid-rune reached 66 bytes and was refused by `DecodeError` ("error body with a code of 66 bytes"). Prior: the `FuzzDecodeError` find concerned the decode round trip, not the cut point. **Fixed in `9a64fb7`** (FIXED-VERIFIED; a bug fix, section 8): a private `cutRunes` steps back to a rune start, used for both fields (not `logbudget.Cut`, which appends "...(cut)"); `docs/protocol.md:549` now says "cut between characters"; the test `TestEncodeErrorCutsTheMessageOnARuneBoundary` covers odd and even offsets for 2-, 3- and 4-byte runes and fails on the parent ("the decoded message is 514 bytes, over 512", "error body with a code of 66 bytes"). Residual, not a regression: a message that is already invalid UTF-8 is not covered (600 bytes of `0xFF` encoded to a 2,038-byte body decoding to 1,536 bytes; inferred unreachable, since `refuse()` passes constants and `%q`; the body stays under 4,096).
- **L1-48 `wire/wire.go`: "a decoder accepts exactly the bytes its encoder writes"** (info; CONFIRMED). `DecodeCheckpoint` also reads a version 1 file (`internal/wire/checkpoint.go:126-136`, filling `LastUsed` from `LastSeen`) that the encoder never writes again. Prior: `a6-format-compatibility.md` and `reference/format-compatibility.md` cover checkpoint versions, not this package comment. Fixed in `cb109a2`.

### 5.4 Dead code, debt and the tests that cannot fail (L1-49 to L1-54)

**L1-49 Two functions that only tests call sit in non-test files** (hygiene; new; CONFIRMED, low).
- *Evidence.* `deadcode ./...` (without `-test`) lists `internal/keys/file.go:190` `lockFile` ("unreachable func"), and a grep shows `(*Store).Lookup` (`internal/keys/store.go:265`) has no non-test caller (production code reads bindings with `Find`, `server/keys.go:202`). Prior: `a1-round4-simplify.md:120` item 11 ("Unexported dead code: none") was taken at a tree that already held `391079b`; the disagreement is recorded here and the earlier statement is not edited.
- *Disposition.* Fixed in `fc50810` (FIXED-VERIFIED, **reworked**): both moved into `internal/keys/keys_test.go` (`lockFile` as a wrapper over `lockFileWithin`, `Lookup` as a three-line wrapper over `Find`); three server test call sites now use `Find`; `Find`'s comment no longer defines itself as a `Lookup` and states its `ErrUnavailable`. `deadcode` without `-test` no longer lists `lockFile`; `go doc -all` of every non-internal package identical. The rework came from the first attempt leaving `Store.Lookup` in place. The only remaining prose naming `Store.Lookup` is `docs/audits/reference/threat-model.md:120`, a point-in-time record at `0ae637f`.

**L1-50 Two nil-table guards in `server/topic.go` that no path reaches** (simplify; new; CONFIRMED, low).
- *Evidence.* `dedupIncompleteLocked` (`server/topic.go:454-456`) and `forgotten` (`:466-468`) test `t.table == nil`; `t.table` is assigned only at `server/rebuild.go:46`, in `load()` under `t.mu` after `rebuild()` succeeded, and `newTopic` is the only constructor, registered only after `t.load()` returned nil; `topic.stat()` already dereferences `t.table` unguarded (`:522`). A scratch copy without them built, vetted and passed the suites. Prior: `a1-round1/audit-simplify.md` F14 (nil-table guard in `topic.stat`, applied `cbe4c6d`) is the same reasoning for a different guard; the two blocks here came with `0af6a90` and `eae7a09`; no record refuses them.
- *Disposition.* Fixed in `36e8cdc` (FIXED-VERIFIED): six lines deleted, nothing added. `go doc -all` identical.

**L1-51 `TestReadBounds` cannot fail on the records-per-read cut** (test; new; CONFIRMED, low).
- *Evidence.* `server/read_test.go:215` sets `ReadRecords: 5, ReadBytes: 150`; the assertion at `:220-222` is `len(seqs) < 2 || len(seqs) > 5` over 20 records, so the byte bound binds first (the first read gets 3 records). Mutation, in two scratch copies: deleting `server/read.go:75` (`limit = min(limit, uint64(lim.ReadRecords))`) leaves `TestReadBounds` and the whole `server` package green; of the packages run, only `cmd/quill-relayd`'s `TestTheDaemonServesReloadsAndStops` catches it. Prior: none (a different defect of the same test as L1-1).
- *Disposition.* Fixed in `1f6f390` (FIXED-VERIFIED): the test raises `ReadBytes` to `1<<20` through `s.limits()`, asserts that `limit=1000` returns exactly 5 of the 20 records, and restores 150. The fix-skeptic's mutations: deleting the clamp fails ("got 20 records against a limit of 5 records and ample bytes"); `ReadRecords+1` fails ("got 6 records"); `-count=50 -race` is clean. **Still not pinned:** deleting `maxBytes = min(maxBytes, uint64(lim.ReadBytes))` (`server/read.go:76`) still leaves `TestReadBounds` ok, because the record limit of 5 binds first; nothing passes a `max_bytes` above `read_bytes`, so the byte clamp of a client's request is unpinned (a separate gap; L2 territory).

**L1-52 `Reload`'s "wait shorter than the running write timeout" check is not pinned at equality** (test; new; CONFIRMED, low).
- *Evidence.* `server/server.go:287`: `if running := s.runningWriteTimeout(); limits.Wait >= running`. Equality is pinned for `Check` and `New` (`server/wait_timeout_test.go:15-17`); the `Reload` test (`:47`) used 5 s, 1.5 s and 1 min and never equality. Mutation `>=` to `>` left `./server`, `./cmd/...`, `./internal/config` and `./client` green (`client/identity_test.go` calls `Reload`). Prior: A1-22 (applied `fb2cd44`; its fix text asked for tests for start, `-check` and `Reload`).
- *Disposition.* Fixed in `f2a5643` (FIXED-VERIFIED): two `Reload` calls added, `Wait` equal to the running write timeout (refused with `ErrConfig` naming `limits.write_timeout`, `Wait` left at 1 s) and `2s-1ns` (accepted). The mutation `>` fails the extended test ("a wait equal to the running write timeout: <nil>") on the fix tree and on the parent with only the new test copied in; `-count=50 -race` ok.

**L1-53 `Run`'s "consumer ahead of the log" guard is not pinned at one record ahead** (test; new; CONFIRMED, low).
- *Evidence.* `ship/ship.go:401`: `off > head+1`. Mutation to `head+2` left `./ship ./cmd/... ./live` green; the two tests that reach the branch use a consumer at 99 against a head of 30 (`ship/ahead_test.go:20-40`, `:93-117`). A scratch probe at one record past the edge's next sequence showed the boundary matters (a shipper that should refuse proceeds). Prior: S6 (`audit-second-pass.md`, reset clamps to the head) and decision 93 are neighbours.
- *Disposition.* Fixed in `0e9ea55` (FIXED-VERIFIED): `aheadCopy` takes the number of records written after the segment copy (68 for the two existing callers); `TestAConsumerOneRecordPastTheEdgeLogsNextSequenceIsNotShippedFrom` (consumer 32, head 30: `Run` returns `quill.ErrAhead`, consumer stays 32, bounded by a 5 s context) and its control `TestAConsumerAtTheEdgeLogsNextSequenceIsShippedFrom` (consumer 31: shipped, relay holds `[31]`). Mutation to `head+2` fails the first ("Run = <nil>, want quill.ErrAhead"); mutation to `off > head` fails the control ("timed out waiting for the shipper to pass 31"), so both sides are pinned; `-race -count=30` clean.

**L1-54 Small test helpers copied across packages** (dedup; new; PLAUSIBLE, low).
- *Evidence.* By reading: `section` (12 lines) in `cmd/quill-relayd/reference_test.go:15-28` and `cmd/quill-ship/reference_test.go:16-29`; `TestExitStatusesAreTheNumbersDocumented` in `cmd/quill-relay/exitstatus_test.go:9` and `cmd/quill-relayd/exitstatus_test.go:9`; `unhex` in `envelope/envelope_test.go:12` and `internal/wire/golden_test.go:21`; `wellFormedJSON` and `jsonValueOnly` (one body) in `internal/keys/fuzz_bindings_test.go:28` and `server/fuzz_access_test.go:28`; `u64` and `clip` one-liners; three `waitFor` wrappers of `keystest.WaitFor`. No production clone of 8 or more lines exists. Prior: `a1-round4-dedup.md` moved the larger shared helpers into `internal/keystest`; this residue is not named there.
- *Disposition.* **Fix rejected, not applied** (section 6.3). The fixer moved `section` to `keystest.Section` and `clip` to `keystest.Clip`, replaced `u64` by Go 1.26's `new(expr)` and left the rest with reasons (a cycle for `wellFormedJSON` in package `keys`; test-build weight for `unhex`; each package's own exit constants). The fix-skeptic REJECTED it: the new helpers were not added to `internal/keystest/keystest.go:7-10`, which lists two things the package holds ("Buffer ... and WaitFor"), nor to `README.md:57`; and the net change is +71 lines against -67 (+4), so the "about 50 duplicated lines" are not reduced in total. Everything else checked out (gate, `go doc`, no leftover caller). Open: reword those two descriptions, or leave the duplicates, which the lens itself called low value.
- *Update 2026-11-30.* **Closed as not done, by decision:** the duplicates are left (the recommendation: the rejected rework added 71 lines and removed 67). No code changed.

## 6. What was not kept, and what is held

### 6.1 The optimisation lenses' proposals that were not kept, and why

Several changes were measured and proposed by the optimisation lenses and are not on `main`; one was kept against a lens's own advice; and a longer list was tried and shown to give nothing. All figures are from section 3.10 or the item entries.

| Proposal | Where it ended | Why |
|---|---|---|
| Size `store`'s envelope buffer once (L1-11) | Was open here; **landed afterwards** (`39707ed`, section 7.4) | Written by the first fixer and cut off before commit; re-done and re-measured by a second pass, FIXED-VERIFIED. The caution stands: a Mac-regime gain on a cell on a timing cliff |
| The start-up rebuild scans instead of reads (L1-17) | Was open here; **landed afterwards** (`6c9d085`, section 7.4) | Written by the first fixer and cut off before commit; re-done and re-measured by a second pass, FIXED-VERIFIED |
| A doubling reader in `client.do` (L1-18) | Withdrawn by its fixer; **held** | The gain is at one answer size (about 280 KB) and the change is slower elsewhere and holds up to 2.26x slack that records alias |
| Avoid the double read on a wake (L1-20) | **Held** | Needs a wait-only call in quill (read only here) or a change to decision 52 as amended by F48 |
| `MaxConnsPerHost = 1` (the reads lens's L1-4, for L1-19) | Rejected as the first fix; replaced by a first-connection gate (`0b6e308`) | A cap on connections (inferred: it would hold an HTTP/1.1 embedder's append behind a long poll); the gate has no cap |
| `slices.Grow` doubling in `scan` (the first form of L1-16) | Rejected by the fix-skeptic; reworked into `roomFor` (`e668467`) | It at least doubled regardless of `limits.read_bytes`, so a 4 MiB answer could end in up to 9.5 MB |
| Remove, shorten or yield-wait the linger (L1-13, and the linger variants of the ingest lens) | **Refuted / not proposed** | None dominates: removing it costs 2x to 10x on the Mac; shortening costs 3 to 38% at the real flush; on host A nothing differs beyond noise |
| Skip or cache the bindings `stat` | Not proposed | Ceiling +2.0% at one cell on the Mac, 0 elsewhere; a profile share is not a throughput gain; it touches decision 66 ("on every request"). In the follower fan-out, medians 50.3 against 47.6 with overlapping ranges |
| Pre-size `ends` and `payloads` in `store` | No gain | 129,235 records/s at 100 x 100, equal to base |
| `GOGC=400` on the shipped relay | Not a code change | +15% at 100 x 100 only |
| A faster `Snapshot` sort | No gain | +29% slower with copied keys; -4.7% with two `uint64` halves |
| Parse the query once per read | Not proposed | 17.4% of allocated objects but `mallocgc` is 1.6% of CPU |
| Presize the checkpoint encode buffer | Not a finding | 0.8 ms of a 16 ms write, outside the lock |
| Change the client's 90 s idle timeout | Not proposed | The server's 5 min is configurable and invisible to the client; a connection held through a middlebox that forgot it costs a request timeout |
| An adaptive linger (proportional to the measured flush) | Not built or measured | Would need a design |
| Batching 100 requests per flush at 100 x 100 | Not designed | At least about 11.5 requests share a flush on average today (19 after L1-11), derived from the flush time and the throughput, not counted |

**Kept against a lens's advice.** The remembered-victim cache of the ingest lens became L1-14 and is on `main` (`50c3b0e`). The ingest lens measured the same idea, found the end-to-end effect below its bar (the cache's own run was 5% above the no-spam figure, so the benchmark's dynamics are as large as the effect), and found a differential test disagreeing 67 times when the table is consulted below its limit: "correct only because nothing deletes a non-oldest stream or adds one below the oldest's use while it is cached ... the kind of invariant that breaks at the next edit of a structure that decides what is forgotten (G2, G4)". It was classed info and PLAUSIBLE by triage and the skeptics, and the fixer built it with a differential test against a plain scan model (200 rounds of 300 steps, the table consulted in the way the code does) and an argument that a valid cache cannot coexist with a shrunk table. The table-level gain is real and large for a refusal (about 350 times) and 1.8 times for an eviction; **there is no end-to-end gain to show** (a full table is the design's worst case, and the cost is 5.7% to other senders under eight spammers at a 0.2 ms flush, nothing measurable at the real flush). The audit prompt's rule is that an optimisation is kept only if the gain is outside run-to-run noise and nothing else regresses: the table-level gain meets it, the end-to-end one is not shown. It is recorded here so the owner can weigh a no-gain change to the code that decides what a relay forgets, against a fix-skeptic's FIXED-VERIFIED; the change is one commit and reverts cleanly.

### 6.2 Held for the owner

Six items are held, each with an entry (Claim, Grounds, Disposition, the touched held-list item, Recommended answer, the fix written out, Decisions touched, "Owner's answer: open") in the "Wave 4 (L1)" section of [../decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md):

| Id | Held because | Recommended |
|---|---|---|
| L1-12 | it rewords a numbered decision (75) | yes: one sentence in decision 75 and the comment |
| L1-18 | the one measured gain does not generalise | close as not applied; if a read-path allocation gain is wanted, send `Content-Length` on a read answer (a header on the wire) |
| L1-20 | needs a wait-only call in quill, or a change to decision 52 as amended by F48 | do not change the relay now; ask quill for the call; measure first |
| L1-36 | the held list counts CLI output | yes: show the `-init` hint only for the verbs that take it |
| L1-37 | usage and reference text is output | yes: add the constraints to the summaries and flag texts |
| L1-38 | the fix edits struct tags and a Go string and regenerates the reference | yes, with the scope widened to those tags and that string |

The owner took the recommended answer of all six on 2026-11-28; the ledger's entries say what was applied and where the fix departs from the text above:

- 2026-11-28, L1-12: landed in `5194787` (the row of decision 75 and three comments).
- 2026-11-28, L1-18: closed as not applied (see the note at its passage in 5.2).
- 2026-11-28, L1-20: accepted, the relay unchanged; the request to quill for a wait-only call is not yet filed.
- 2026-11-28, L1-36: landed in `f5506cf`.
- 2026-11-28, L1-37: landed in `f1b3718`, with a follow-up in `5ddb057` made after the fix-skeptic's verdict and not re-verified.
- 2026-11-28, L1-38: landed in `faa9fc9`.

### 6.3 Not applied, and not an owner decision

Four items are open work that no owner answer is needed for; they are in the ledger's table of wave 4 and not entered as held items:

- **L1-10** (the recipe): the rework was rejected; needs `STATICCHECK_CACHE` (or `XDG_CACHE_HOME`) in the recipe, a sentence on what redirecting `XDG_CONFIG_HOME` hides, and `~/.cache` in the before and after comparison (section 5.1).
- **L1-54** (test helpers): the rework was rejected for two stale descriptions of what `keystest` holds; leave the duplicates or reword `keystest.go:7-10` and `README.md:57` (section 5.4).
- **L1-11** and **L1-17**: were open here; landed afterwards, section 7.4.

*Update 2026-11-30: none of the four is open. L1-10 landed in `0aeb4ed` and `6cde44a`; L1-54 was closed as not done, by decision; L1-11 and L1-17 had landed.*

## 7. What was fixed

### 7.1 The 23 commits

Each commit is on `main` in this order, each on top of the previous, the first on `02d957f` (verified by the writer: `git log --reverse --format='%h %p' 02d957f..HEAD`; the subject of each ends with its id, and none carries a trailer). The outcome is the fix-skeptic's, reported. "Reworked" means an earlier attempt was rejected and the commit is the rework.

| # | Commit | Items | Subject | Outcome |
|---:|---|---|---|---|
| 1 | `0f57edf` | L1-1 | test(server): `TestReadBounds` waits for the woken reads to give their places back | FIXED-VERIFIED |
| 2 | `2788d21` | L1-2 | test(client): choose the crash test's relay port below the ephemeral range | FIXED-UNPROVEN |
| 3 | `ec2ba49` | L1-3 | test(client): start the down-relay deadline after the connection is set up | FIXED-VERIFIED |
| 4 | `261e3c1` | L1-4 | test(keys,server): cover the paths that run after something has gone wrong | FIXED-VERIFIED |
| 5 | `8bffd9b` | L1-5 | fix(hack): print each passing fuzz target's execution count | FIXED-VERIFIED |
| 6 | `0b6e308` | L1-19 | fix(client): requests that begin together share the first one's connection | FIXED-VERIFIED, reworked |
| 7 | `9a64fb7` | L1-47 | fix(wire): cut an error body's message and code on a rune boundary | FIXED-VERIFIED |
| 8 | `fc50810` | L1-49 | refactor(keys): keep the two test-only helpers in test files | FIXED-VERIFIED, reworked |
| 9 | `36e8cdc` | L1-50 | refactor(server): drop two nil-table guards no path reaches | FIXED-VERIFIED |
| 10 | `1f6f390` | L1-51 | test(server): pin the records-per-read cut where bytes do not bind | FIXED-VERIFIED |
| 11 | `f2a5643` | L1-52 | test(server): pin Reload's refusal of a wait equal to the running write timeout | FIXED-VERIFIED |
| 12 | `0e9ea55` | L1-53 | test(ship): pin Run's refusal of a consumer one record past the edge log's next sequence | FIXED-VERIFIED |
| 13 | `f4fd455` | L1-6, L1-31, L1-33, L1-34, L1-35 | docs: correct the client and shipper comments that said more than the code does | FIXED-VERIFIED, reworked |
| 14 | `547b513` | L1-7, L1-8 | docs: correct decision 75's wait in the baselines and keep the fsync probe's source | FIXED-VERIFIED |
| 15 | `722ba1e` | L1-21 to L1-30 | docs(server): correct the comments and docs that said more than the code does | FIXED-UNPROVEN, reworked |
| 16 | `e60ee14` | L1-32 | docs(ship): say a counted relay gap may be a forgotten stream, not only lost records | FIXED-VERIFIED, reworked |
| 17 | `cb109a2` | L1-39, L1-40, L1-41, L1-48 | docs(wire): correct the package and decoder comments that said more than the code does | FIXED-VERIFIED |
| 18 | `c93cff3` | L1-42 | docs(streams): say that an over-limit load keeps its count and that Undo leaves LastUsed | FIXED-VERIFIED |
| 19 | `13f59aa` | L1-43, L1-44 | docs(keys): state what Issue, Redeem, List and Create assume | FIXED-VERIFIED |
| 20 | `c606171` | L1-45 | docs(atomicfile): say an existing temporary file keeps its mode | FIXED-VERIFIED |
| 21 | `ed2bc19` | L1-46 | docs(keystest): say where a test relay differs from a real one | FIXED-VERIFIED |
| 22 | `50c3b0e` | L1-14 | perf(streams): cache a principal's least recently used stream across Room and Advance | FIXED-VERIFIED |
| 23 | `e668467` | L1-16 | perf(server): grow a read answer by doubling instead of append's 1.25x | FIXED-VERIFIED, reworked |

21 commits FIXED-VERIFIED and 2 FIXED-UNPROVEN; 6 are reworks (commits 6, 8, 13, 15, 16, 23). Not on `main` at the record: the rejected reworks of L1-10 and L1-54, the held L1-18, L1-20 and L1-38, and the unfinished L1-11 and L1-17 (since then: L1-10 landed in `0aeb4ed` and `6cde44a`, L1-54 was closed as not done, and L1-38, L1-11 and L1-17 landed). Every fix-skeptic ran the six checks of section 2; `FUZZTIME=0 hack/gate.sh` in a fresh worktree exited 0 in each case it was run and printed `PARTIAL: fuzz skipped (FUZZTIME=0), not a green gate`, which is the requested mode and not a green gate; each worktree was removed. The tests the fixes added or extended are named in the item entries and in [../reference/test-ledger.md](../reference/test-ledger.md).

**What the fixes did not change** (reported by each fix-skeptic from the diff and a `go doc -all` comparison of the non-internal packages): no exported identifier or signature, no route, status, error code, header, flag, exit code, default limit, stored format or log form changed, and no golden file. Exceptions that are text: the comments and `docs/` text of the documentation commits; the error body's byte sequence for a message or code cut inside a character (`9a64fb7`, `docs/protocol.md:549` updated); the client's timing against a blackholed relay (`0b6e308`: two dial times for a herd); and `hack/fuzz.sh`'s printed output. The only non-test code change outside those is the unexported seam `var link = os.Link` in `internal/keys` (`261e3c1`). **The two perf commits that touch code which runs on every request or every read (`50c3b0e`, `e668467`) change no byte on the wire or in a log** (the read answer's bytes are pinned by a test; the stream table's behaviour by a differential test).

### 7.2 Coverage and test counts after the fixes

Reported by the fix-skeptic of `261e3c1`, `go test -coverpkg=./client,./internal/keys,./server` over `./server` and `./internal/keys`: `createInPlace` 0.0% to 85.7%, `Rotate` 78.9% to 92.1%, `Reloads` 77.8% to 100%, `syncNewestSegment` 75.0% to 83.3%. The full-suite counts and the other packages' coverage of section 3.5 are of `02d957f` and were not re-taken after the fixes; the final head's suite was run in the gate and `-count=3` (section 10), which print no counts. The twelve-line mutation sample's three weak spots are pinned (L1-51, L1-52, L1-53); the byte clamp of `server/read.go:76` is not (L1-51).

### 7.3 What the fixes left open

None of these has an owner entry; each is a code token (a string, a tag, a line) that a documentation-only fix could not touch, or a residual a fix-skeptic named. They are listed so the owner can ask for any of them, and the ledger's wave 4 section repeats them under "Points raised in passing".

- **Text that is still wrong in code or generated documents:** the `Reload` error string that calls the compared write timeout "running", and `docs/reference.md:338` (`limits.wait`) (L1-22); `docs/reference.md:352` (`stream_ttl`) (L1-24); the Error log string at `client/producer.go:537` that says records "acknowledged earlier are missing" for a forgotten stream (L1-31); the Warn at `ship/ship.go:223` that says the relay "holds less than this shipper shipped", and decision 93's sentence to the same effect (L1-32); the error text at `internal/wire/append.go:74` for a first sequence of 0 (L1-41); a runtime line at `cmd/quill-relay/main.go:771`.
- **Behaviour the comments now describe and the code still has:** `keys.Create` accepts pins `keys.Load` refuses, and `UpdateContext` checks `MaxPins` and not small order (L1-44); `keystest.Relay.TLS` leaves session tickets on (L1-46).
- **Gaps in the tests the fixes added:** `createInPlace`'s write, sync and directory-sync failures and its `Remove`; `Rotate` lines 292, 301, 304; `syncNewestSegment`'s Glob and Open errors (L1-4); the byte clamp of a client's `max_bytes` at `server/read.go:76` (L1-51); sibling short-context client tests under a slow handshake (L1-3).
- **Not established:** which socket held the port in the network crash test's original failure (L1-2); whether a herd of more than about 100 concurrent first requests opens a second connection often enough to matter (L1-19, inferred from the HTTP/2 defaults).

### 7.4 After the record: L1-11 and L1-17

A second fix pass ran after the 23 commits and the record, on 2026-11-25, on `main` at the commit that recorded the Linux gate. The earlier fixers' uncommitted work no longer existed, so each fixer re-wrote its change from the item's description and re-measured it. Each has a fix-skeptic that ran the six checks of section 2 and a regression test; both are FIXED-VERIFIED. All figures are reported from the fixer or the fix-skeptic; the writer re-ran none of them. Load on the Mac was 2.3 to 4.2 for the timed runs (each waited for the one-minute load to fall under 4); a system file-events daemon at about 100% of a core and another module's test binary were running and were left alone, so this is *quiet enough*, not quiet.

| Commit | Item | Change | Files | Result |
|---|---|---|---|---|
| `39707ed` | L1-11 | `store` allocates its envelope buffer once, lazily at the first enveloped record, sized from the request's record bytes plus the per-record envelope overhead and capped at the batch bound; one accessor, `AppendRequest.RecordBytes`, in `internal/wire` (not an exported API of the module) | `internal/wire/append.go`, `server/topic.go`, `server/store_buffer_test.go` | Fix-skeptic, six alternating runs of `BenchmarkIngest` at 100 senders x 100 records: 117,254 to 137,436 records/s before and 188,309 to 242,335 after (a first series 121,741 to 144,329 and 225,031 to 266,535), ranges disjoint; ack p50 72.9 to 84.1 ms before and 37.9 to 51.8 after; 10 senders x 100 records about +10%, ranges disjoint; every other cell overlaps, allocations lower; `BenchmarkRead` and `BenchmarkFollow` unchanged. The new test `TestStoreSizesItsEnvelopeBufferOnce` fails on the parent (27 and 35 allocations for 100 records) and passes on the commit under `-race -count=30`; the byte-equality test at the batch bound passes on both by design |
| `6c9d085` | L1-17 | the start-up rebuild's fold uses `Log.Scan` with a decode-and-advance callback instead of `Log.Read` | `server/rebuild.go`, `server/rebuild_test.go` | Fixer, fold alone (1,000,000 records of 200 bytes over 1,000 streams, no checkpoint, warm cache, six alternating runs): 185.3 to 199.3 ms before and 141.4 to 145.6 ms after (23 to 26% less, disjoint), 289 to 292 MB before and 4.6 to 4.9 MB after; the three client benchmarks unchanged. A new test pins a gap met after progress inside one fold; it passes on the parent as well (a guard on preserved behaviour, not a test of the fix) |

What the fix-skeptics did not prove: the cell L1-11 improves sits on a timing cliff and the gain is a Mac-regime one (the ingest lens saw +8%, inside noise, on host A and nothing at an injected 0.2 ms flush; neither was re-measured), and the 100 senders x 1 record cell's p50 spread was wider after (28.5 to 47.3 ms against 27.8 to 33.1) with overlapping throughput, called noise and named as the cell to watch. For L1-17: an I/O error met after records inside one scan is covered by no test (it matches the parent by reading quill's `scanSource`); cold-cache start-up was not measured; nothing was run on Linux. Both fix-skeptics ran `FUZZTIME=0 hack/gate.sh` (PARTIAL by construction). The gate on the head after both, `FUZZTIME=20s hack/gate.sh` in a fresh worktree of `6c9d085` and `go test -race -count=3 ./...` alone, was green on macOS (reported by the driving workflow); the Linux gate was not re-run on it.

## 8. The defects log (E)

Every defect L1 found, as a table: a defect here is something the evidence shows the code, a test or a diagnostic doing wrongly, not an inaccurate comment alone (those are in sections 4 and 5, 27 of them fixed). **No security defect was found.** The nearest is L1-43, a missing precondition on `keys.Store.Issue` that its only caller satisfies (the caller passes the key that proved itself on the request); it is documented, not reachable. **No compatibility defect was found**: no stored format, wire member, route or default changed, and L1-47 changes only the bytes of an over-length error message cut inside a character. No lens drove a silent-degradation state (that was wave W3).

| Id | Class | What | Status | Commit or entry |
|---|---|---|---|---|
| L1-47 | bug (wire) | `EncodeError` cut the message and the code by bytes: a message cut mid-character decoded to 514 bytes against the documented 512, and a code cut mid-character produced a body `DecodeError` refuses | fixed | `9a64fb7` |
| L1-19 | degradation | K concurrent first requests on one `Client` opened about K full TLS handshakes; at K of 200 or more the relay's per-address bound refused some | fixed (a herd of more than about 100 may still open a second connection; a blackholed relay now fails a herd after two dial times) | `0b6e308` |
| L1-1 | test defect (flake) | `TestReadBounds` read the waiting count once after `Close`: 70% and 18% failure at `GOMAXPROCS=1` (plain, `-race`) | fixed | `0f57edf` |
| L1-2 | test defect (flake) | the network crash test's relay port was picked by close-then-rebind in the ephemeral range: 1 failing iteration in 21 of `go test ./...`, 0 alone | fixed, cause inferred, rate not re-measured | `2788d21` (FIXED-UNPROVEN) |
| L1-3 | test defect (flake, not reproduced) | `TestStreamAppend` gave a cold TLS connection an absolute 60 ms; reproduced only with an injected stall | fixed | `ec2ba49` |
| L1-51 | test defect (vacuous assertion) | `TestReadBounds` could not fail on the records-per-read cut | fixed (the byte clamp beside it is still unpinned) | `1f6f390` |
| L1-52 | test defect (unpinned boundary) | `Reload`'s wait check survived `>=` to `>` | fixed | `f2a5643` |
| L1-53 | test defect (unpinned boundary) | `Run`'s ahead-of-log guard survived `head+1` to `head+2` | fixed | `0e9ea55` |
| L1-4 | test gap | recovery paths with no test (key-file creation fallback, rotation's last error, adopted-tail sync, multi-listener reload stat) | fixed in part | `261e3c1` |
| L1-31 | degradation (misleading diagnostic) | a producer is told at Error that the relay lost records when it only forgot the stream | comments and guide fixed; **the Error log string is not** | `f4fd455`; section 7.3 |
| L1-32 | degradation (misleading diagnostic) | the shipper warns and counts "the relay holds less than this shipper shipped" for a forgotten stream | comments and guide fixed; **the Warn and decision 93's sentence are not** | `e60ee14`; section 7.3 |
| L1-22 | degradation (misleading diagnostic) | the `Reload` refusal names a "running" write timeout that nothing else reports | comments and guide fixed; **the error string and the reference row are not** | `722ba1e`; section 7.3 |
| L1-41 | degradation (false error text) | a first sequence of 0 is refused with "records pass the largest sequence" | comment only; **the text is not** | `cb109a2`; section 7.3 |
| L1-36 | degradation (misleading error text) | `enrol list` and `enrol revoke` offer a flag they refuse | held | ledger entry L1-36 |
| L1-37 | degradation (usage text) | `quill-ship`'s usage shows `-reason` as optional for `reset`; `tail`, `commit` and `-reason` constraints missing | held | ledger entry L1-37 |
| L1-44 | latent | `keys.Create` writes a key file `keys.Load` refuses and a second `Create` will not replace; no caller reaches it | documented; the code is not changed | `13f59aa`; section 7.3 |
| L1-43 | latent | `keys.Store.Issue` does not check that the retired key belongs to the principal; the only caller passes the caller's own key | documented | `13f59aa` |
| L1-45 | latent | `atomicfile.WriteFile` with `tmp` set leaves the target at the existing temporary file's mode; the one caller is the checkpoint file | documented | `c606171` |
| L1-46 | latent (test support) | `keystest.Relay.TLS` leaves session tickets on; no test dials it with a session cache | documented | `ed2bc19`; section 7.3 |
| L1-15 | degradation (prior) | the checkpoint snapshot holds the topic lock 8.6 ms with 100 full tables (a p99.9 effect) | prior, held (M2); not a defect at about 100 principals | none |

## 9. The coverage statement

**Lenses.** Nine ran and nine returned (`lens_failed` empty): macOS operational (suite, repeat runs, coverage), macOS benchmarks and fuzz, Linux operational, optimisation ingest, optimisation reads, comments server, comments client (client, ship, cmd), comments internal, dead code and debt. The task spoke of two operational lenses; three operational reports came (the macOS half was split in two). Judged against the audit prompt's wave W4 section (comments x3, dead code and debt, operational macOS and Linux, optimisation), none is missing.

**Checked and clean** (each as the lens verified it; an area not listed here was not looked at):

- *Gate's static steps and hygiene* (dead-code lens): `go vet` host, linux, darwin; `staticcheck v0.8.2` default and `all,-ST1000,-ST1003`; `deadcode v0.52.0 -test`; `gofmt -s -l`; `go mod tidy`; one dependency; the pinned tool versions of `hack/gate.sh` equal those of `.github/workflows/ci.yml`; no unmarked TLS exception; no `TODO`, `FIXME`, `XXX` or `HACK`; no comment naming an identifier that no longer exists (4 hits, all prose); every one of the 24 `server.Limits` fields consulted and mapped from the configuration; all 16 configuration fields reach the server; the `server.Config` test seams all read in non-test code; every directory under `testdata/fuzz` names an existing target; no test is assertion-free; every name in the test ledger exists; unmarked duplicate test names are by design.
- *Suite* (operational macOS): no `DATA RACE` in any race run (count 1, count 5 x5, `GOMAXPROCS` 1 and 8); the event totals consistent (780 per iteration, 3,900 at count 5); every skip explained (section 3.3); `TestReadBounds` 0/100 and the network crash test 0/100 alone at 10 CPUs per commit.
- *Performance* (benchmarks lens, Linux lens): no regression on either platform, section 3.6 and 3.7; Decision 19 unchanged; 18 of 18 fuzz targets clean at three minutes; worktree clean; host A's and host B's home listing identical before and after.
- *Optimisation lenses*: connection reuse for the producer, consumer, reader, follower and shipper (one connection per `Client`); a consumer read not dearer than a reader read; idle followers cost no measurable CPU; 4 to 16 followers of one principal beyond `per_principal` show no visible delay; rebuild linear in the records (ratios 1.9 per doubling) with memory independent of them; snapshot, encode, decode and write of a checkpoint linear in the streams and small at the scale cap; client decode 5% of an in-process read; the Linux baselines reproduce; single-sender throughput unchanged by every variant; no fsync touched or proposed to be removed.
- *Comments* (three lenses): every non-test comment block in `server` (399 blocks, 821 lines), `client`, `ship` and `cmd` (423 groups, 994 lines) and `envelope` and `internal/*` (395 groups, 819 lines) read and checked against the code; the test files' comments read, those that state a rule cross-checked; decision numbers cited in comments checked against `docs/design/decisions.md` (server: 6, 7, 9, 12, 14, 16, 18, 20, 26, 41, 42, 44, 46, 48, 53, 55, 56, 64, 66, 68, 72, 75, 76, 77, 79, 86, 88; internal: 4, 5, 8, 9, 12, 14, 18, 27, 34, 42, 53, 55, 56, 66, 68, 69, 78; the one that does not carry its statement is decision 53 at `server/ingest_test.go:543`, L1-30); `docs/reference.md` byte-identical to `quill-relay reference`; every default in the reference matches its constant; the three hand-typed reference sections of `quill-ship` and `quill-relayd` match the binaries; the authorizer-before-topic rule traced in all 13 handlers; "Handler serves nothing over anything but TLS 1.3"; "every 503 carries `Retry-After`"; no comment of the client lens was wrong about a security property, a wire byte or a default; the principal is written raw by `printer.print` but `envelope.Decode` refuses a principal that is not a legal name.

**Not covered, and bounds.**

- *Platform.* The suite, `-race` and the coverage were run on macOS only; the Linux lens ran benchmarks and probes, not the suite. The dead-code lens did not use the Linux hosts, so the conditional skips of section 3.3 were not checked there. One macOS session per figure and one Linux boot; the rates have a binomial standard error of 6 to 7 points at 50 trials.
- *Quietness.* The macOS machine was not quiet (a desktop session); the rates and benchmark figures are for it in that state. The ingest lens's reads of load before each run are in its report.
- *Benchmarks.* No `-race` run of the benchmarks; `BenchmarkSnapshot` not run by the benchmark lens; payloads near 1 KiB not benchmarked; no multi-topic, slow-link, WAN or shipper-path measurement; no cold-cache read or start-up (no privilege to drop the page cache); the effect of a checkpoint's fsync on concurrent acknowledgements not measured; K topics' checkpoint ticks not run; the larger-core Linux case unmeasured; the Linux run of the stream-table cache and the spam test not made.
- *Fuzz.* Three minutes per target, coverage growth not plotted over time; four parsers still growing at the end; the four file-writing targets tried about 100 times fewer inputs than the pure decoders.
- *Tests.* The mutation sample is 12 lines chosen by the lens; "tests that cannot fail" is answered by patterns plus that sample, not exhaustively (L2). Coverage of the re-exec crash helpers' child processes is not collected. `cmd/` branches run in child processes are not in the coverage profile.
- *Documents.* `docs/userguide.md` and `docs/reference.md` read only where a comment's claim rested on them; the user guide's sentences repeating `StreamTTL` (L1-24) and the restart table (L1-38) are cross-checks.
- *Not run by any lens or fix.* The gate by any lens; the extras (the three examples against a real relay, `govulncheck`, the live tier, the crash suite at 1,000 runs, the cross-version skew harness); every "fix written out" of the six held entries; the `-race -count=3` known-flaky runs 50 times alone after the fixes (section 10).

**Process notes from the lenses, for the record.** The reads lens listed the scratch area of the main checkout as a whole once and read one of the owner's drafts there, against the scratch rule; it stopped, used and copied nothing, and a later attempt to list other agents' labels was refused and not repeated. The ingest lens had one remote session die mid-run (that run's result was discarded and redone under `nohup`) and wrote one stray scratch file to the system temporary directory, removed at once. The benchmark lens ran a 3-second warm-up fuzz and deleted its build cache's fuzz directory before the timed runs. The Linux lens left Go telemetry counters (L1-10).

## 10. The gate

Reported, the driving session's runs on macOS (go1.27.4 darwin/arm64, `GOWORK=off`), on `e668467`, the head of `main`, in a fresh detached worktree under the system temporary directory that was removed afterwards; the main checkout was used only for `git` and to read `hack/gate.sh`. I ran none of it.

- **Gate run 1 of up to 3: `FUZZTIME=20s hack/gate.sh`: green, exit 0, final line `OK: gate green`, on the first run.** Steps in the log: one dependency (quill), gofmt, no unmarked TLS exception, `go vet`, `go build`, `go vet` for linux and darwin, `go test -race -count=1 ./...`, staticcheck v0.8.2, deadcode v0.52.0, fuzz, `go mod tidy` (no diff). The log has no `FAIL`, warning or panic line, and the fuzz engine's retry did not fire. Fuzz: 19 `==> fuzz` lines and 18 `fuzz: elapsed` progress lines; the 18 progress lines are the output `hack/fuzz.sh` now prints for each passing target (L1-5), and the 19th `==> fuzz` line is inferred to be the gate's own step header (the driving session did not account for it). The log has no per-step pass or fail lines beyond the `==>` headers, so the gate result rests on the exit status and the final line. Because run 1 passed in full, runs 2 and 3 were not needed and no step was run individually. None of `server.TestReadBounds`, `client.TestStreamAppend` and the client's killed-relay test failed.
- **`GOWORK=off go test -race -count=3 ./...` alone, same worktree: green, exit 0, wall clock 5 m 12 s.** Every package ok (the packages without test files are `examples/consumer`, `examples/local`, `examples/producer` and `live/edgewriter`). Slowest: `server` 307 s, `client` 268 s, `ship` 169 s, `cmd/quill-relayd` 81 s, `build` 68 s, `internal/keys` 57 s, `cmd/quill-relay` 47 s. The three known timing-sensitive tests did not fail in any of the 3 iterations, with `-race`.
- **What this does and does not show.** It is one gate run and three more passing iterations of each known test, four in all: **that does not clear them**, which would need the 50 solo runs the rule asks for; the three were examined and fixed at the cause as far as it was found (L1-1, L1-2, L1-3), and L1-2's cause is inferred. The gate does not run `govulncheck` by design (a comment in `hack/gate.sh`). Not run on the final head: the extras of the earlier waves (the examples against a real relay, `govulncheck`, the live tier, the crash suite at its default 1,000 runs, the cross-version skew harness), and anything of L2. The log files of both runs are in the driving session's scratchpad, not in the repository.
- **Verified by the writer of this amendment (ran): the Linux gate.** `FUZZTIME=20s hack/gate.sh` on host A (go1.27.4 linux/amd64, `GOWORK=off`), on a `git archive` of the head of `main` at the commit that records this pass (it differs from `e668467` in documents only: `git diff --name-only e668467..HEAD` lists no file outside `docs/`), copied into a run directory, made a repository with one commit (the tidy step needs one), and removed afterwards. **Exit 0, final line `OK: gate green`, on the first run.** The log's steps, in order: one dependency, gofmt, no unmarked TLS exception, vet, build, vet for linux and darwin, `go test -race`, staticcheck, deadcode, fuzz, `go mod tidy` (no diff). No `FAIL`, panic or `DATA RACE` line. The log has 19 `==> fuzz` lines: one is the step header (`fuzz (20s per target)`) and 18 are targets, each followed by one `fuzz: elapsed` line, which accounts for the 19 against 18 that the macOS run left inferred. This is one gate run; it does not clear the three known timing-sensitive tests. The first launch of this run failed before it started, on a read-only module-cache leftover in the run directory that a lens had not removed (permission denied on removal; nothing was built); the leftover was removed after `chmod -R u+w`, and the run above is the second launch. Host A's home listing after the run matches the one before the wave.
- **Earlier gate runs, by the fix-skeptics, `FUZZTIME=0`:** each is reported in its item (all exit 0 and `PARTIAL`, section 7.1); two had an unrelated red on the first attempt, see section 11.

## 11. Disclosures, and what the writer of this record checked

The writer is the RECORD writer of wave W4 part 1 (L1): documents only, one commit, in an isolated worktree at `e668467`.

- **Verified by the writer (ran).** `git rev-parse --show-toplevel` printed the worktree and not the main checkout; `git rev-parse HEAD` printed `e668467df51f1410f9dd39be59121c2ed73b6161`; `git rev-list --count 02d957f..HEAD` printed 23 and `git merge-base --is-ancestor 02d957f HEAD` succeeded; `git log --reverse --format='%h %p' 02d957f..HEAD` gave the linear chain of section 7.1 (each commit's parent is the previous one, the first is `02d957f`); the subject of each of the 23 commits ends with its item ids, and a search of their messages for `Signed-off-by`, `Co-authored-by` and attribution lines found none (the one hit for the word "generated" is a sentence about struct tags); `git describe --tags` read `v0.1.5-162-ge668467` and `v0.1.5-139-g02d957f`; every test name this record gives as added by a fix exists in the tree (a grep for each full name with its opening parenthesis (`func TestName(`; a first check without the parenthesis matched a longer name by prefix and let a wrong name through, corrected in this commit) found it in the file the fix named: `internal/keys/file_inplace_test.go`, `server/reloadstat_listeners_test.go`, `server/storage_segment_test.go`, `server/rotate_failure_test.go`, `server/wait_timeout_test.go`, `ship/ahead_test.go`, `client/coldherd_test.go`, `client/crash_test.go`, `internal/streams/victim_test.go`, `internal/wire/errorbody_test.go`); the helpers named in the commits exist (`roomFor` in `server/read.go`, `connGate` in `client/client.go`, `cutRunes` in `internal/wire/errorbody.go`, `var link` in `internal/keys/file.go`, the `execs:` grep in `hack/fuzz.sh`, `docs/audits/reference/linux-run/fsyncprobe.go.txt`); `client/bench_test.go:24` now says `-benchtime 3s`; the baseline now states the ten-sleeps form; `TestSection` and the helpers of the rejected L1-54 are not in the tree.
- **Not re-derived by the writer.** Every lens, skeptic, arbiter, fixer and fix-skeptic run; both gate runs; every measurement of section 3; and every `file:line` of an item, which is as the lens or skeptic gave it at `02d957f` (the commits moved lines in many files, so a line cited for an unfixed or partly fixed defect may have moved). Every reproduction and figure is the party's own and is labelled so.
- **A count in the data that does not add up, and what I did.** The triage summary says "new: 51 items" with 2 prior-held; the 54 items of its own table have 52 of class new and 2 prior-held (L1-9, L1-15), which is what the 52 verdict-bearing items confirm. I used 52.
- **Items that cannot be read as the data states them.** (1) For L1-2, L1-22, L1-31 and L1-32 the final severity is higher than both skeptics' ratings; I report both. (2) For L1-19 the data names the rejected first fix (`MaxConnsPerHost = 1`) and not the fix-skeptic's reasons for rejecting it; the reason I give is inferred and labelled. (3) The parent's failure rate of `TestReadBounds` at `GOMAXPROCS=1`, plain, is 35 of 50 for the lens and the fixer and 43 of 50 for the fix-skeptic on its own build; both are given. (4) The gate record's 19 `==> fuzz` lines against 18 progress lines is explained by inference only.
- **A failure that did not reproduce, observed during the fixes (no id, no entry).** The fixer of L1-1 reports that the first full gate run of `0f57edf`'s worktree "had one unrelated `ship` failure under load" and that the second was green; **no output, test name or rate was kept in the data, so it was not run alone 50 times and I cannot name it**. The fix-skeptic of L1-14 reports that its first gate run of `50c3b0e` failed in `server.TestLeases` (`lease_lost` at `read_test.go:470`, 0.52 s) while the machine was loaded; the test run alone passed 50 of 50 on the fix and 50 of 50 on the parent, and `-race -count=20` on the fix, and the second gate run was green. Neither is one of the three known tests. Both are timing-sensitive observations a later pass (L2, or a rerun) should look at; the rule is that a test that fails once is a finding with its output, and for the first of them there is no output to give.
- **Disclosures from the fix stage.** The fixers of L1-3 and L1-51 to L1-53 kept their scratch copies in the session's scratch directory outside the repository, because the sandbox refused `git` commands that changed into the scratch area of the main checkout (so some copies were made by `git archive` and never initialised as repositories); the fixers of L1-45 and L1-52 ran the gate in their own isolated worktree, since a second one could not be created. A fixer's first commit attempt with `core.hooksPath` disabled was denied by the permission classifier and not retried (L1-46), and another passed `-c core.hooksPath=/dev/null` on its commit (L1-19; the repository has no hook the fixer could see, and it did not list the hooks directory). The fix-skeptic of L1-8 and L1-7 ran its probes on a Linux host and removed its run directory afterwards. No report says that a lens or a fixer pushed, tagged, touched the sibling quill checkout or printed a private key or an unredeemed token (reported; I could not check it).
- **Verified by the writer (ran, screen).** Before committing, a case-sensitive `grep -n -E` over the new and the changed files (the added lines of the changed ones) for the home directory, the system temporary directories, the scratch directory and the label prefixes of the lenses and the wave, for IPv4 addresses, for the names of any user, host or internal product of the machine, and for two names the project never uses (searched as whole words) returned no match, once the loopback address in the crash test's port description was rewritten to `<loopback>`; every file path in the new text was checked for existence in the tree or in `docs/audits/` (the ones not found are the two uncommitted test files of L1-11, which section 5.2 says are not on `main`, short names of files in subdirectories, and files of the sibling dependency or the Go toolchain), and the section cross-references were read against the headings. What is left that is not in the repository is generic fixture and storage names and the sibling dependency's file names that the lenses cited. No private key and no unredeemed token appears in this record.
