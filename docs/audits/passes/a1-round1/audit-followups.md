# quill-relay audit: followups and deliberate non-changes

*Written at the end of the A1 audit of `f235ae5` (2026-11-14 to 2026-11-15). The findings and their verdicts are in [audit-findings.md](audit-findings.md). This file records what the pass did **not** change, what it found about its own tooling, and what remains open. Each claim is marked verified (observed in command output this pass), reported (a skeptic's or auditor's statement, which I did not re-run) or inferred.*

## Deferred findings

Neither was reproduced, so neither was changed.

- **F02, PLAUSIBLE, low (dedup):** the length-guarded 32-hex to `[16]byte` parse is copied in five packages. The skeptic confirmed the five copies, but found the auditor's "six inline encode places" wrong and the proposed `StreamID.String` not behaviour-preserving (it would change two `%x` outputs). A narrowed change, a `ParseStreamID` only, would be a safe low-severity dedup. Reported by the skeptic; not re-run.
- **F25, PLAUSIBLE, low (correctness):** `rebuild` removes an ahead-of-log checkpoint with a bare `os.Remove` and never syncs the directory, so after a power loss the removed checkpoint could return once the log has grown past it, and its stale marks would make retries be dropped as duplicates (reported by the skeptic from the code; decision 42 intends the deletion to be effective). Not reproduced: power loss on a real filesystem cannot be tested here. The skeptic's recommended fix is to factor the directory-sync tail of `writeCheckpoint` into a helper and call it after the `Remove`. Not applied.

## Refuted findings that were real nits

Refuted means "no defect at `f235ae5`", not "nothing to say".

- **F13** (rotation grace default applied twice): both sites use one constant, so the values cannot differ today. A future edit could make them drift. Not changed.
- **F58** (README says untagged, baselines say tagged): the README is correct about the tree it described. See "README status" below: it became stale the moment the tag was cut, and was reworded in the commit that is tagged.

## Deliberate non-changes

- **Decision 82 is not rewritten.** `v0.1.0` is tagged on the build machine's baselines. The Linux run is recorded beside them, in `benchmark-baselines.md`, with its own decision.
- **Nothing was pushed.** The tag is local.
- **No dependency was added**, and none was proposed.
- **The auditors' unexamined areas** (the list is in the findings ledger) were not audited by anyone. Two items are worth naming: the read path's peak memory (the user guide says 256 MiB worst case; the D-rest auditor noted the read path copies frames, so its peak may be about twice the body, unmeasured), and the coverage figures (`review.md` says the server is at 92%, `untestable-without-x.md` says 90.7%; not checked).

## The live tier

### Measured flake rate on an unmodified tree (verified)

On `6ca60ae` with no fix applied: 3 failures in 5 runs, then 0 in 5 on a quiet machine, then 3 in 6. Failure messages seen:

- `quill-ship is not running in qrlive-…-edge-N before it is killed: the probe is blind, or the program is already down`, in the scenarios "an edge restored from a copy" and "shipper killed and held down" (the probe in `down()` at `live/live_test.go`);
- `timed out after 20s waiting for a dial of the relay to be refused`, in "relay killed and held down".

Machine load seems to raise the rate (inferred from when the failures fell, not tested). **Not fixed.** A change to the probe or the supervisor is a test-harness change with its own decision. Until then [decision 84](../../../design/decisions.md) governs how a gate counts it.

### The restore scenario's false failure, fixed in `022afd1` (verified)

The message `record N of the restored log is X at the edge and "" at the relay` (`live_test.go`, scenario "an edge restored from a copy") appeared about five times on modified trees and never in 16 runs on the baseline. It looked like a record missing at the relay, which would break the zero-loss rule.

It is not a loss. In a kept failing run (edge-2 of run `4ba1f4e0`):

- the backup's `Head()` was 14465, but its files held records up to 14474; killing the writer left nine unsynced records in the tail, and quill adopts such a tail when the log is reopened;
- the restored log therefore held old-generation (`a`) records up to 14474 and new-generation (`b`) records from 14475, while the test expected every record after the backup head to be a `b` record, and compared only `b` payloads;
- the relay held every record of that stream up to 14842 (the edge's head at the time was 14864; the writer was still running), with payloads identical to the edge log's, no gaps, and the record the test called missing (`a 10677`, sequence 14466) present in both copies (by program over the relay's stored records and the edge log, 0 mismatches over 14423 to 14842).

`022afd1` makes the test compare the last copy of each sequence at the relay. It is a test-only change; it has no unit test because the code it changes is the container test. The gate and the live tier passed on it.

Why the message only showed on modified trees is **not established**. Five hits in roughly 40 modified-tree runs against none in 16 baseline runs is within chance if the true rate is around one in eight (the chance of 16 clean runs at that rate is about 13%, inferred). The window is the writer's unsynced interval at the kill, so it depends on timing.

### Open items

- **F31** failed the strict 3-of-3 rule once (the first message above, in "shipper killed and held down", in 74 ms, before any shipper code ran) and passed twice. The owner waived the strict rule and it was merged (decision 84).
- **Run counts.** The 23 findings merged before the 3-run rule (F29, F44 and the 21 of the first stage-2 run) have less live-tier evidence than the last 25; they were gated under a narrower rule (decision 84, the findings ledger).

## A flake in `TestReadBounds`, caused by F48

One failure in about 50 runs: `read_test.go:194`, "the woken read returned 0 records, wire: unknown version: read response version 123". Version 123 is `{`: the woken read was answered with a JSON refusal instead of frames. It happened once, in the gate of F31 under the full `-race` load of the `server` package, and not again in 20 isolated runs on `main`, 20 on the F31 tree, and 4 full-package `-race` runs on each (all verified).

**Cause (verified by experiment):** F48 (`e7ba68d`) makes a read that was woken from its wait take a request slot again, and `take` does not wait: "the relay being busy is the answer if none is free" (`server/read.go`). The test sets `PerPrincipal: 1`, and the append that wakes the read is made by the same principal, which holds its one slot until its handler returns. If the woken read reaches `take` before the append's handler has released, the read is refused. In a scratch copy of `main` with the append's slot release delayed by 30 ms, `TestReadBounds` failed 3 times in 3 with exactly this message.

So the flake is a race between F48's behaviour and a test written before it, not a loss. It also means the behaviour is real outside the test: a client that long-polls and appends as one principal under a small `PerPrincipal` can have a woken read refused as principal-busy (429), and retries after the refusal's `Retry-After`.

**Fixed in `dd9f745` (test only):** `TestReadBounds` accepts that refusal from the woken read, as F48's own test `TestAWokenReadHoldsARequestSlot` already holds it to account. Verified: with the append's slot release delayed by 30 ms in a scratch copy, the old test failed 3 of 3 and the new one passed 5 of 5 (`-race`); the gate and the live tier passed on the commit. It came after the `v0.1.0` tag (on `9a4b4e8`).

**Still open, for the owner:** whether a refusal is what a client should get, or the retake should wait briefly for a slot (a behaviour change to F48). The followups issue list carries it.

## Defects in the audit process

- **Stage 1 reported 19 false "obsolete" results.** The first fix run was resumed, and its fixers reused worktrees that already held their own earlier commits, so each found its fix "already done". The commits were real. They were pinned as `audit-keep/*` branches and gated in a separate stage-2-only workflow, which merged all of them (the order table in the findings ledger).
- **The first live-tier rule was too narrow.** It forgave one message in one scenario; the flake has two messages in at least three scenarios. It was replaced by decision 84.
- **A cherry-pick landed on `main` by mistake** (`543b9dc`), because a shell step that created a worktree failed, the following `cd` did not run, and `git` ran in the main checkout. The owner reset `main` to `c1308d1` (my attempt to do so was refused by the permission layer; I did not work around it). Since then every step that creates a worktree is checked before any `git` command runs.
- **The restore-scenario message** (above) was a false alarm for a missing record, and it held up F31, F55 and F05, among others, until it was understood.

## README status

The README's status line read "built, not yet audited or tagged". It was reworded in the commit that is tagged `v0.1.0`; a commit cannot name its own tag, so it states the audit and the pending Linux run, not the hash.

## Linux and network runs

Done after the `v0.1.0` tag (decision 82), on the two Linode hosts the owner named, against the owner's thresholds (p99 ack at most 2 s, zero loss); recorded in [benchmark-baselines.md](../../reference/benchmark-baselines.md) with decisions 85 and 86. Every run passed both thresholds. Left open:

- **`limits.concurrent` at 100 senders** (decision 86, now Accepted: 256). The default of 64 refuses bursts with 503 and the retries arrive together; p99 passed, a tail did not. The relay's `Retry-After: 1` for a busy refusal is fixed, and the client waits at least that long (its own backoff has jitter, which the fixed delay overrides), so a refused burst returns together. The owner decides whether the default changes. The relay jittering its `Retry-After` was built and measured and **rejected** (decision 87; the unmerged branch `busy-retry-jitter`, since deleted; its commit is kept as `docs/audits/reference/rejected-busy-retry-jitter.patch`): it took the synchronized-burst p99 from about 1.03 s to 2.01 s. `concurrent: 256` removed every refusal in the same runs, so the owner raised the default to 256 (decision 86, Accepted 2026-11-15; after the `v0.1.0` tag, so the tag still has 64). Not tried: a short bounded wait for a slot before refusing. This is not F15, which the skeptic refuted as a claim about the shipper's and the server's backoffs.
- **Not tested:** a power loss (nothing shows the virtual disk honours `fsync`), a WAN (both hosts share a data centre; one run adds delay and loss in one direction), more than one run per network scenario, and many topics. The driver is kept as `linux-run/qrdrive.go.txt`; the setup was a relay key, an access file, `enrol bind` of generated keys, `setcap cap_net_bind_service` on a copy of `quill-relayd`, and the scenarios in the baselines file. No service unit was installed, so the reboot run restarted the relay by hand.
- **Left on the hosts:** `~/qr-run` (binaries, keys, results, about 45 MB each) and, on the relay host, `~/qr-final` (the source tree) and `~/qr-results*`. The relay is stopped, there are no firewall or `tc` rules from the runs, and the `ufw` rules (22, 80, 443) are as the owner left them.
