# A6 format compatibility: the pass record (wave W2)

*A point-in-time record. The inventory and the skew runs examined the tree at `b171f8f` (`main`, after wave W1 and the owner's answers;
`v0.1.5-60`). The fixes below then landed on `main` one commit each, and this record describes HEAD `b703eef` (`v0.1.5-71`), the tree the
gate ran on. The commit that adds this record and [../reference/format-compatibility.md](../reference/format-compatibility.md) changes
only `docs/audits/`. The reference holds the inventory ledger, the skew experiments and the harness; this file holds every candidate with
its verdict, reproduction, disposition, fix-skeptic outcome and commit, the coverage statement and the gate. Earlier records:
[a1-round4/a1-round4-findings.md](a1-round4/a1-round4-findings.md) (the form this follows) and the owner's answers in
[../decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md). Wave W3 has not started.*

Update 2026-11-18: the owner answered the eight held items of this pass (A6-5, A6-6, A6-9, A6-13, A6-14, A6-16, A6-17 and A6-18; A6-14 and A6-16 are the two whose fixes were rejected in the pass) on 2026-11-18, taking the recommendations. All eight were applied, one commit each, and every fix-skeptic outcome is FIXED-VERIFIED (reported by the driving session); A6-14 was applied as a corrected note and A6-16 as documentation, as the ledger says. One more item that the fixes of this pass raised in passing (A6-21) was fixed with them. The applied fixes, the commits and anything still open are in the ledger, ../decisions/stage2-owner-decisions.md. The tables below are as of the audit and are not revised; where a record says that a held item is not applied, it is no longer so.

Update 2026-11-18 (driving session, after the held items were applied): two things were found on the final tree and fixed. (1) `hack/skew.sh v0.1.0 HEAD` and `hack/skew.sh v0.1.5 HEAD` both exited 1 (verified, run by the driving session): the allow-list did not know the `addr=` attribute that a refusal's log line has carried since A3-3, and it did not know the middle form of the `append` refusal text that `v0.1.5` prints (A1-39 changed it after that tag). Commit e9891e2 adds both as exact-form rules, and commit 376c8c7 adds a presence check so that a relay that has A3-3 must show the attribute. A reviewer who injected six changes into a scratch clone saw the harness fail on five (a different address, a missing status, a reworded new-form text, a swapped ack field pair, a 409 turned 403) and miss the sixth (the attribute dropped altogether), which commit 376c8c7 closes (verified by running it: the harness now exits 1 on that change). (2) `TestADeclaredCountAllocatesNothing` in `internal/wire` failed one run in about twenty under `-race` on a Linux host, before this wave's fixes and after (12 failures in 240 runs: 3 in 120 at `b171f8f` and 9 in 120 at the tree of that day; the later tree failed more often and I did not find out why, inferred to be noise or a shift in the allocation pattern of the test binary, not shown); it reads the process-wide `TotalAlloc`, so a goroutine other than the decoder can add to one run. Commit b3f8892 takes the least of nine runs; 0 failures in 300 runs on the same host afterwards, and a decoder altered to allocate from the declared count still fails it (8,390,568 bytes). The macOS gates of this pass did not see it; the Linux gate did.

Labels: **verified** (run, or the exact lines read, by the party named), **reported** (a lens, a skeptic, an arbiter or a document says it;
the source is named), **inferred** (constructed; the basis is given). Unless a claim says otherwise it is *reported* from the party
that produced it. Findings carry the verdicts of their skeptics (CONFIRMED, PLAUSIBLE, REFUTED); the default verdict is refuted. What
the writer of this record checked is in section 12. Every `file:line` is as read at HEAD; the lens data cited the tree at `b171f8f`
and several lines have moved since (the user guide, two `cmd/` files, the error-code block).

## 1. Summary

**20 items, 18 CONFIRMED and 2 REFUTED; 10 fixed, 6 held for the owner, 2 whose fix was rejected and which stay open, 2 refuted.** No
item is a wrong decode: the pass found no stored or wire format that one version writes and another reads wrongly and silently. The
candidates are test gaps (8), compatibility and boundary behaviours (2 compat, 1 gap), documentation (4), bugs (2), one security item
and two hygiene items. Counts below are from a tally over the ledger of section 3.

| Disposition | Items | Ids |
|---|---:|---|
| Fixed (FIXED-VERIFIED by the fix-skeptic) | 10 | A6-1, A6-2, A6-3, A6-4, A6-7, A6-8, A6-10, A6-11, A6-12, A6-19 |
| Held for the owner | 6 | A6-5, A6-6, A6-9, A6-13, A6-17, A6-18 |
| Fix rejected, open | 2 | A6-14, A6-16 |
| Refuted | 2 | A6-15, A6-20 |

| Severity (final) | Items | Filed severity differs |
|---|---:|---|
| medium | 1 | A6-3 was filed medium and ruled low by both skeptics |
| low | 16 | |
| info | 3 | |

| Kind | Items |
|---|---:|
| test | 8 (A6-1, A6-2, A6-3, A6-4, A6-8, A6-10, A6-11, A6-12) |
| doc | 4 (A6-7, A6-13, A6-14, A6-15) |
| compat | 2 (A6-5, A6-9) |
| bug | 2 (A6-16, A6-19) |
| hygiene | 2 (A6-18, A6-20) |
| gap | 1 (A6-6) |
| security | 1 (A6-17) |

All 20 were classed *new* by triage (none matched a refuted or deliberate earlier finding); each row of section 3 names the nearest earlier
record. Four further candidate tags were merged into three items by triage (A6-7: two, A6-8: one, A6-14: one). The data does not give the
number of raw candidates before triage.

Reading the numbers:

- The only medium item is a test gap with a real consumer: twelve error-code spellings were in no test, and `lease_lost` steers the
  client (`client/client.go:132`, `client/consumer.go:125`). A6-1 closed it (22 of 22 constants killed).
- Held items are all low or info; **A6-17** (a rotation secret the old relay issued to a key already in grace is redeemed by the new relay and binds a
  key with no expiry; security, low) is the one the owner should read first. It is reachable only through state the old version
  wrote, and an operator who revokes the retired key by its id removes the chain (reported, the reproducing skeptic).
- **A6-14** (going back to an older relay undoes a stream reset that no record has followed) stays open: its documentation fix was
  rejected because the advice it gave for a still-running shipper was wrong (section 6).
- Fix-skeptic outcome for all 10 merged fixes is FIXED-VERIFIED (five checks each: the test fails without the thing it holds, root
  cause and siblings, behaviour preserved, no new gap, reachable). The harness commit `b703eef` (not a finding) is FIXED-VERIFIED
  too (section 9).
- No item carries `protected_decision`; the arbiters of A6-5 and A6-18 say explicitly that no protected decision (2, 3, 12, 18, 19,
  25, 27) is argued against. The decisions the items name (4 and 50 for A6-5, 68 for A6-17, 80, 90 and 94 elsewhere) are not on that
  list (inferred by comparing the numbers).
- Gate: green on the first run at `b703eef`, a fresh worktree, `FUZZTIME=20s` (section 10). The flake rule was not invoked.

## 2. Coverage

Five lenses ran and **all five returned** (the data lists none missing). The inventory lens of the audit prompt was split in two by
what it covers; each says what the other half was not looked at.

| Lens | Covered | Clean checks (verified unless noted) | Not covered |
|---|---|---|---|
| A6-inventory-a (stored and wire bytes) | stored envelope, append request, ack, frames, error body and codes, checkpoint v1 and v2, every JSON control body, routes, statuses and headers, the shipper's stream ID, the quill `v0.2.1` formats | independent hand decode (Python, not the repository's code) of every golden against `docs/protocol.md` agrees (checkpoint v2 and v1 with an independent CRC-32C, the empty checkpoints, the frames and ack and envelope examples); a real stored segment decoded by hand matches; the version 1 checkpoint golden is byte-identical to real `v0.1.5` output, crc `4b341033`; a hand-built version 1 checkpoint is read at HEAD with no warning and rewritten as version 2; **215,000 mutated inputs** (bit flips, truncation, insertion, non-minimal varints, with the checkpoint CRC fixed up 80% of the time) through the five Go decoders against an independent Python reference: **0 accept/reject disagreements**; every (status, code) pair in the `refuse(...)` calls (about 50 sites) is a row of the table and the table has no row the code cannot produce; every 503 sets `Retry-After` (read); JSON body decoding of floats, exponents, `-0`, leading zeros, case variants, duplicates, BOM, trailing text, invalid surrogates; frame time unit and the name rule against quill `v0.2.1`; quill formats; formats changed since `v0.1.5` and `v0.1.0` (git diff) | bindings, key file, token, access file, configuration, the pin as a key name, CLI text and exit codes, the keys goldens (part b). Nothing on a Linux host or in a container. The relay-start refusals for a newer envelope or `quill.format` were exercised in-process, not through the daemon |
| A6-inventory-b (files, tokens, CLI, numbers) | bindings file, key file, enrolment token, access file, configuration, the pin as a key name, CLI text and `-json`, exit codes | key and bindings goldens mutated and killed; unknown versions refused loudly (key file v2 and an unknown member from both the `v0.1.5` and HEAD binaries; bindings v2 by 503 and a start refusal; access v2, absent and `1.0`; token prefix `qre2_`); 24 forms through `LoadRules`; configuration mutants; the token golden decoded by hand (82 bytes, matches); bindings strictness; documented output against the binary (`v0.1.5` and HEAD identical by md5 for `read`, `read -json`, `stat`, `streams`, `consumers`, `enrol list`) | part a; relay-side enrolment and rotation routes; the seed-to-public-key relationship in the goldens (read, not checked); the live daemon's `SIGHUP` path with a bad config. About 70 mutation runs; survivors in narrow runs were re-run wide only for B4, B8, B9, B11; J and X survivors were run against `./cmd/...` and `./ship` only. One run (A5) took about ten minutes under load and was killed by failing relay starts; A6 was re-run with a 150 s test timeout |
| A6-skew-a (share 1 and 3) | old and new producer, shipper and reader against old and new relay; SIGKILL under one version with the other started on the same root | matrix, raw wire, shipper cells, restore, kill (both directions, two checkpoint intervals, 3 MB records), retention, consumer follow, short reads, concurrency, oversize (experiments E0 to E11 of the reference) | an upgrade over a root with unredeemed tokens and keys mid-rotation, enrolment and rotation across versions, key and token files across versions, configuration and access files across versions, quill skew; a power loss (SIGKILL keeps the page cache); each cell ran once; the kill's timing is nondeterministic; the concurrency cells ran together on one machine (direction only) |
| A6-skew-b (shares 2, 4, 5) | in-place upgrade and downgrade over one root; enrolment, rotation and key files across versions; configuration divergences classified; a relay built against quill `v0.2.0` | E1 to E11 of the reference | `quill-ship` against an edge log; the access file; wire byte differences; load and timing; `SIGHUP`; `key_grace` at the 24 h default (30 s and 6 s used); the relay's own key rotation (`next_key`); a relay `v0.1.0` built against quill `v0.2.0`; decisions 83 to 94 runtime behaviours (classified, not run) |
| A6-skew-c (shares 6 and 7) | configuration and access files given to the other version; CLI text and exit codes (41 cases); quill skew | E1 to E13 of the reference | relay version flips over a root with unredeemed tokens and mid-rotation keys; kill mid-request; enrolment and rotation across versions; wire-level behaviours of decisions 88, 92 to 94; hostile bytes. No quill newer than the pin exists |

**Checked and clean** (no finding): the version-1 checkpoint round trip, the retry deduplication across an upgrade, a downgrade and a
re-upgrade; marks, consumer offsets and `read -json` across an upgrade; enrolment and rotation across versions at each step (except
A6-17); key files and tokens across versions; the access file's 19 variants under both builds; the wire bytes of both relays for the
raw requests listed in the reference; every record stored through a kill and a restart under the other version (0 lost, doubled,
cut or reordered); the quill formats across `v0.1.0`, `v0.2.0` and `v0.2.1`.

**Not covered anywhere in the pass:** Linux and containers; root and fault injection; a power loss; a kernel crash (never run by an
agent); quill newer than `v0.2.1`; the HTTP/1.1 oversize race beyond the measurements of A6-16; a HEAD shipper against a `v0.1.0`
relay for decision 93. **No silent caps:** the lenses state their bounds above (package sets per mutation, one run per cell); no
experiment was dropped for time that the data does not name.

## 3. The ledger

One row per item, in id order. Severity is filed, then final where they differ. The verdict is that of the skeptics, or of the arbiter
where one ruled (A6-5, A6-10, A6-15, A6-17, A6-18, A6-20). The commit is the fix commit on `main` (it exists and is an ancestor of HEAD, section 12). Titles are the triage titles, with code spans.

| Id | Kind | Severity | Verdict | Disposition | Commit | Title |
|---|---|---|---|---|---|---|
| A6-1 | test | medium | CONFIRMED | fixed | `04df542` | Twelve of the 22 error-code spellings are in no test, and one of them (`lease_lost`) steers deployed clients |
| A6-2 | test | low | CONFIRMED | fixed | `9aff744` | JSON member names of seven bodies and the `Relay-Lease` and `Relay-Next-Pin` header names are not pinned |
| A6-3 | test | medium, ruled low | CONFIRMED | fixed | `c37c83b` | The `last_sum` check (`RecordSum`) has no known-answer test, and both ends of it are the same function |
| A6-4 | test | low | CONFIRMED | fixed | `e04e5e1` | Length-prefix widths of 128 and above, and the 16-gap limit, are in no golden |
| A6-5 | compat | low | CONFIRMED (arbiter) | held | - | An ack or read response of an unknown version is retried until the caller's context ends, and the cause is hidden; an unknown envelope version is permanent |
| A6-6 | gap | low | CONFIRMED | held | - | A commit body that names both `next` and `time` is accepted when `next` is 0 |
| A6-7 | doc | low | CONFIRMED | fixed | `55c7b6f` | No upgrade or rollback order is documented for the configuration file; a rollback with `slot_wait` set is a refused start |
| A6-8 | test | low | CONFIRMED | fixed | `ff8e85c` | Golden and reference failures do not say that a changed byte is a format change; the daemon configuration has no pin that can't be re-recorded, and a config key rename passes after the edits the messages lead to |
| A6-9 | compat | low | CONFIRMED | held | - | Bindings file: a missing `version` member is read as version 1, so `{}` is a valid empty file and every client gets a permanent 401 |
| A6-10 | test | low | CONFIRMED (arbiter) | fixed | `8e7a4f7` | Exit statuses are documented but no test pins their values; `exitRewound` (3) is never exercised at all |
| A6-11 | test | low | CONFIRMED | fixed | `c392df2` | CLI output is pinned only for records and a few lines; the documented `-json` field `time`, its format, and every `stat`, `streams`, `consumers` and revoke line can change unnoticed, and no document specifies them |
| A6-12 | test | low | CONFIRMED | fixed | `4824c18` | Documented limits and the shape of an operator token are not pinned: `MaxEntries` 4096, `MaxKeysPerPrincipal` 8, and the absent `retires` survive mutation |
| A6-13 | doc | info | CONFIRMED | held | - | An enrolment token with an unknown version prefix is refused as "not an enrolment token", unlike every other file |
| A6-14 | doc | low | CONFIRMED | fix rejected, open | rejected, not on `main` | The downgrade note omits that a stream reset not yet followed by a record, and the reset counts, are undone; records re-sent after the reset are then silently counted as duplicates |
| A6-15 | doc | info | REFUTED (arbiter) | refuted | - | `protocol.md`'s Changes table carries no row for what changed after v0.1.0 on the wire: 408 `request_timeout` and the shorter read answer |
| A6-16 | bug | low | CONFIRMED | fix rejected, open | none | An oversize body over HTTP/1.1 is often answered 413 and the connection then closed under the client, so the client sees a reset instead of the 413 (both versions) |
| A6-17 | security | low | CONFIRMED (arbiter) | held | - | A rotation secret issued by the old relay for a key already in grace is redeemed by the new relay and binds a successor with no expiry |
| A6-18 | hygiene | low | CONFIRMED (arbiter) | held | - | `quill-relay` reports a bad integer flag value with the usage line only |
| A6-19 | bug | low | CONFIRMED | fixed | `65f8851` | A reload's restart-only warning reports `in_force=0s` for a setting at its default |
| A6-20 | hygiene | info | REFUTED (arbiter) | refuted | - | `quill-ship` still reads `-batch-bytes` in base 0 after A1-35 made `quill-relay`'s integer flags decimal |

Commit subjects (`git log -1 --format=%s`, read by the writer): `04df542` "test(wire): pin the wire spelling of all 22 error codes
against the status table (A6-1)"; `9aff744` "test(wire): pin the member names of the reset, rotate, enrol, consumers and streams bodies and
both header names by literal (A6-2)"; `c37c83b` "test(wire): pin RecordSum by known answers computed outside the package (A6-3)"; `e04e5e1`
"test(wire): pin length and count prefixes of 128 and above and the 16-gap limit by hand-built goldens (A6-4)"; `55c7b6f`
"docs(userguide): say in what order the binary and the configuration change on an upgrade and a rollback (A6-7)"; `ff8e85c`
"test(config): pin the configuration file's names by a literal, and say in the golden and reference failures that a changed byte or
name is a format change (A6-8)"; `8e7a4f7` "test(cmd): pin the exit statuses of the three programs by number, and run quill-ship run on
a restored edge log to exit 3 (A6-10)"; `c392df2` "test(cmd): pin the text of records, stat, streams, consumers and revoke by
hand-written literals (A6-11)"; `4824c18` "test(keys): pin 4096 entries, eight keys per principal and an operator token without retires
by value (A6-12)"; `65f8851` "fix(relayd): say the default in force, not 0s, when a reload finds a restart-only setting the running
file left out (A6-19)"; `b703eef` "feat(hack): skew.sh, a cross-version check between two refs (A6)".

## 4. The findings that were fixed

Every fix is one commit. A fix-skeptic ran five checks on each (the test fails without the fix, root cause and siblings, behaviour
preserved, no new gap, reachable), by running and in a copy made with `git archive` and its own `git init`. For a test-only change,
"fails without the fix" means that the production code mutated to the defect passes the old suite and fails the new test.

### A6-1: twelve error-code spellings are in no test (medium, CONFIRMED, fixed `04df542`)

*Prior record:* nearest A1-47 (`dca4ebf`: the 416 `gap` code and range, idle and late-response cuts); it did not pin the wire spelling of the other codes.

**Claim.** `docs/protocol.md` freezes the status table, but the wire spelling of 12 codes (`malformed`, `unknown_consumer`,
`unknown_route`, `method_not_allowed`, `lease_lost`, `consumer_ahead`, `not_rewound`, `rate_limited`, `request_timeout`,
`streams_full`, `consumers_full`, `reopening`) can be changed with every test green. `lease_lost` is matched by string in the client
(`client/client.go:132`), so a rename changes what a deployed client does: `client/consumer.go:125` stops its renewal loop only on
`ErrLeaseLost`.

**Reproduction (verified by lens and both skeptics, in scratch copies of `b171f8f`).** B6, `CodeLeaseLost` changed to `"lease_lost_x"`
(`internal/wire/errorbody.go`, now line 32): `go test -count=1 ./envelope ./internal/wire ./server ./client ./cmd/...` printed ok for
every package (server 281 s, client 235 s). X3 (five codes renamed together) and X4 (seven) also survived. No `*_test.go` spells any of the
twelve as a string literal (grep); every test reaches the codes through `wire.Code*`, so a renamed constant moves the server and the tests
together. The TEST-GAP skeptic's full run also saw `ship`'s `TestEdgeRetentionAndTheShipper` fail once (`ship_test.go:162`, a shipper
timeout); it did not investigate it and the `ship` package has no `lease_lost` handling.

**Skeptics.** REFUTE: CONFIRMED, medium ("I could not refute it"; it re-ran B6 and found no guard); TEST-GAP: CONFIRMED, medium. Both
state that eleven of the twelve codes only change a message, since the client decides retry from the status, and that `lease_lost` is the
one that steers behaviour; a rename needs a deliberate edit of one constant block, so it is a test gap and not a present defect.

**Fix.** Rung: need (a test is the whole fix; nothing in the code is wrong). `TestErrorCodeSpellingsAreFrozen`
(`internal/wire/errorbody_test.go:40`): all 22 codes as hand-typed literals with their HTTP status; asserts each constant equals its
literal, that no spelling is listed twice, and that `docs/protocol.md` has a status-table row with that status holding the backticked
code. 65 lines, no production code. Caveat (inferred by the writer): the document cross-check reads `../../docs/protocol.md` by
relative path, which holds while the package stays at that depth; a move fails loudly.

**Fix-skeptic: FIXED-VERIFIED.** Verified: with only `docs/protocol.md` row 409 `lease_lost` edited to status 410 or another code, the
test fails ("has no status-table row for 409 `lease_lost`"); each of the 22 constants renamed one at a time on the fixed tree: 22 of 22
killed; on a copy of `b171f8f`, `lease_lost` to `lease_expired` leaves `go test ./...` green. `FUZZTIME=5s hack/gate.sh` printed "OK: gate green"; `go doc -all` of `client`, `server`,
`ship`, `live`, `envelope` and `internal/wire` byte-identical (1385 lines). Siblings: the 22 spellings occur as literals only at
`internal/wire/errorbody.go:23-44`; `gap` and `reopening` elsewhere are log keys, not codes; the only string-match consumer is
`client/client.go:132`. Limits (inferred from reading): it freezes the spelling and the document's pairing, not the status the server
emits, and a 23rd code added without a row is not caught. The skeptic reported a side effect: its probe copied a file into a directory
outside its scratch label that already existed; it deleted the copy and left the directory empty.

### A6-2: JSON member names and two header names are not pinned (low, CONFIRMED, fixed `9aff744`)

*Prior record:* none; round 4 D2 re-derived the control bodies against `protocol.md` field by field but did not pin names by test.

**Claim.** Pinned by a literal at `b171f8f`: lease, commit, offset, register, head, stat, topics, streams (partly) and the error body.
Not pinned: reset's answer (`was`), rotate's answer (`grace_s`, `expires`), enrol's request and answer (`secret`, `principal`), the
consumers list (`consumers`, `lag`), the streams answer's `last_reset_at`, `resets` and `last_sum`, and the header names
(`internal/wire/control.go:20`, `:169`).

**Reproduction (verified, mutation).** JX1 (`was`, `grace_s`, `consumers`, `last_reset_at`, `last_sum`, `resets` renamed together)
survived `./server ./client ./cmd/... ./internal/streams`; J5 (`principal`), J11 (`secret`), J12 (rotate `expires`), J13 (`lag`), H1 and H2
(the headers) each survived the full server, client and cmd suites. Both skeptics ran the combined mutation (both headers to `X-Relay-*`
and the tags renamed) against `go test ./...`: every package ok, with one `client` failure in the REFUTE skeptic's run,
`TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce/root2` (`crash_test.go:200`, a Sync deadline), which passed alone
(ok, 120 s): a load flake on a shared machine.

**Skeptics.** REFUTE: CONFIRMED, low; TEST-GAP: CONFIRMED, low. Both note that the failure needs a mixed-version pair and a `Relay-Lease`
rename would show as 409 `lease_held`, not silently; the TEST-GAP skeptic did not re-test J5, J11 and J12 individually.

**Fix.** Rung: need (tests only, 44 lines, `internal/wire/control_test.go`). `TestControlBodiesNamedByTheProtocol` (`:96`) pins by literal
every member of every control body (the literals were checked against `docs/protocol.md` lines 195-213, 279, 358-362, 380 by the
fix-skeptic); `TestHeaderNames` (`:126`) pins both header constants. The messages say a wire name must not be re-recorded to match.

**Fix-skeptic: FIXED-VERIFIED.** Verified: both tests pass unmutated; 14 single-token renames of `control.go` all fail
`./internal/wire` in the new test; on a copy of `04df542` six of them (`was`, `grace_s`, both headers, `last_sum`, enrol `secret`) left
`./internal/wire ./server ./client` green. Gate `OK`; `go doc -all` byte-identical (1446 lines). Limit: the header test pins the constants, not each
use site; the grep shows every use goes through the constants. Not executed: a mixed-version relay and client pair (needs two builds).

### A6-3: `RecordSum` has no known-answer test (medium filed, ruled low, CONFIRMED, fixed `c37c83b`)

*Prior record:* nearest F22 (`d427114`, `FormatSum`/`ParseSum` moved the eight-hex format into `internal/wire`); F22 unified the format of `last_sum` only.

**Claim.** The algorithm behind `last_sum`, CRC-32C of the source time as eight big-endian bytes followed by the payload
(`internal/wire/control.go:126-130`), is pinned by no test with a literal value; the byte order or the polynomial can change with the
suites green. Both ends call the same function (`server/read.go:299`; `client/stream.go:43`, `ship/ship.go:220`), and the only test that
touches it computes the expectation with `wire.RecordSum` itself (`server/reset_test.go:42`).

**Reproduction (verified).** H3 (little-endian time) survived `./envelope ./internal/wire ./server ./client ./cmd/... ./internal/streams` and,
in the TEST-GAP skeptic's run, every package including `ship`; H4 (IEEE polynomial) survived in a restricted `-run` of `./internal/wire
./ship ./server` (so confirmed only for those tests). The REFUTE skeptic's little-endian run saw `client` fail once in the network
crash test (`crash_test.go:200`, Sync deadline after 77 s), not re-run, on a loaded machine. The lens verified by an independent CRC-32C in Python that the present
code agrees with `protocol.md`: `RecordSum(1700000000, "hello") = 71947b67` and `RecordSum(-1, empty) = 48674bc7`.

**Skeptics.** REFUTE: CONFIRMED, **low**; TEST-GAP: CONFIRMED, **low**. Their reasoning for the lowering: no live defect, the failure
direction is safe (a shipper stops with `ErrRewound`; no record is lost or skipped), and it needs a deliberate change to a frozen format.

**Fix.** Rung: need (a table of two known answers, 19 lines in `internal/wire/control_test.go`). `TestRecordSumKnownAnswers` (`:35`) pins
`71947b67` and `48674bc7`. The writer recomputed both with an independent pure-Python CRC-32C before writing them.

**Fix-skeptic: FIXED-VERIFIED.** Verified: the test passes unmutated; six mutants fail it (little-endian time, `hello` row only; IEEE
polynomial; payload before time; time dropped; payload dropped; time truncated to 32 bits, the `-1` row only); on `main`, little-endian and IEEE left
`./internal/wire ./server ./client ./ship` green. The skeptic re-derived both literals with its own CRC-32C (it reproduced the standard
check value `e3069283` for `"123456789"`). Gate `OK`. Residual: the `client.RecordSum` wrapper is not pinned on its own (a swapped-argument
wrapper would break the existing shipper and relay tests); only two vectors, and the `-1` row cannot detect a byte-order change.

### A6-4: length-prefix widths of 128 and above and the 16-gap limit are in no golden (low, CONFIRMED, fixed `e04e5e1`)

*Prior record:* none; round 4 D2 re-derived the protocol's worked examples, which do not cover multi-byte length prefixes or the gap limit.

**Claim.** Every multi-byte varint in the goldens is a value, never a length. A principal of 128 to 200 bytes is legal (`protocol.md`: 1
to 200 bytes; `internal/codec/codec.go` `MaxName`), the golden principal is `edge-07` (7 bytes), and `server/topic.go:19-21` budgets two
bytes for the length prefix, the width mutant E6 breaks.

**Reproduction (verified by both skeptics).** E6: `envelope/envelope.go:64`, `binary.AppendUvarint(dst, uint64(len(e.Principal)))` replaced
by `append(dst, byte(len(e.Principal)))`: `go test -count=1 ./envelope ./internal/wire ./server ./client ./ship ./cmd/... ./internal/streams
./internal/config` ok for all packages (server 157 s, client 107 s, ship 91 s). C12: `MaxGaps` 16 to 32 (`internal/wire/checkpoint.go:34`)
survived `./internal/wire ./envelope ./internal/streams ./internal/config`. The lens reported that an earlier tier-2 "kill" of C12
by `TestLeases` was a load flake. The rebuild-refusal scenario (a stored envelope with a one-byte length stops relay start,
`server/rebuild.go:108`) was not run by either skeptic; the fix-skeptic reproduced it (below).

**Skeptics.** REFUTE: CONFIRMED, low; TEST-GAP: CONFIRMED, low (C12's value is shared by encoder and decoder, so doubling it stays
self-consistent and breaks only files already stored).

**Fix.** Rung: need (tests only, hand-built goldens whose bytes come from `protocol.md`, `crc32.Castagnoli` computed in the test).
Added: `TestGoldenEnvelopeLongPrincipal` (`envelope/envelope_test.go:60`), `TestGoldenLengthsOf128AndMore`
(`internal/wire/golden_test.go:130`), `TestGoldenCountsOf128` (`:164`), `TestGoldenCheckpointLongPrincipalAndTheGapLimit` (`:254`),
`TestGoldenCheckpointOf128Streams` (`:288`). An earlier version of this commit left the stream-count prefix (`checkpoint.go:101`) unpinned;
a fix-skeptic's sibling check found it, and the commit was reworked (amended into one commit) to pin the stream count, the frame count and the record count as well.
Each `AppendUvarint` of a length or count in non-test code is now pinned, except the gap count (`checkpoint.go:114`), which cannot reach
128 because of `MaxGaps` (writer and fix-skeptic agree).

**Fix-skeptic: FIXED-VERIFIED.** Verified: 11 mutants (envelope principal length as one byte; checkpoint principal length; stream count;
frame count; record count; frame envelope length; payload length; `MaxGaps` 32 and 15; decode limit raised; encode limit removed): on
the base, 10 of 11 survived `./envelope ./internal/wire` (and the three headline ones survived the whole suite, about nine minutes);
on the fixed tree all 11 are killed by the named test. The finding's scenario reproduced in a scratch server test: appending as a
130-byte principal, deleting the checkpoint and calling `New` failed with "rebuild: record 1 is not an envelope this relay can read:
envelope: invalid: truncated or a bad varint" under the E6 mutant, and passed unmutated. Gate `OK`; `go doc -all` of
`./envelope` and `./internal/wire` identical. Not mutated: the decoder's own length reading (inferred caught by the round trips).
The branch sat on `c37c83b`, not `b171f8f`.

### A6-7: no upgrade or rollback order for the configuration (low, CONFIRMED, fixed `55c7b6f`)

*Prior record:* none; the only skew sentence was `docs/userguide.md` (now 444-446, checkpoint); `scope.md:176` promises "a migration note". The
refusals themselves are the owner's answered A1-22, A1-33, A1-34, A1-35 (applied `fb2cd44`, `0da7dd2`, `df0349e`, `a0048b0`) and are not re-litigated.
Merged tags: `A6-inventory-a#6` (no relay document says what happens on an unknown version, nor gives an order) and `A6-inventory-b#5` (inputs `v0.1.5` accepted that HEAD refuses, and the numeric flag syntax, are recorded nowhere an operator reads; the Changes table has two 2026-11-17 rows and says nothing of them).

**Claim.** The user guide says nothing about the order in which binary and configuration change on an upgrade or a rollback. A
configuration written for the current tree is refused at start by `v0.1.0`, and configurations `v0.1.0` accepted are refused at start
by the current tree.

**Reproduction (verified by the DOC skeptic with both binaries built in scratch; the lens ran the same).** `-check` on one file under
both: `{limits:{slot_wait:"1s"}}` gives `v0.1.0` `invalid configuration ... unknown object member name "slot_wait" within "/limits"`
rc 1 and HEAD usable rc 0; `limits.wait` 3m, or `limits.write_timeout` 20s (default wait 30s), or `checkpoint_interval` 500us, or `listen`
`localhost` are usable under `v0.1.0` and refused (rc 1) by HEAD. `v0.1.0` given `SIGHUP` after the file gained `slot_wait` logs "reload:
the configuration cannot be used; nothing changed" and keeps serving; restarting it on that file exits 1 (lens, skew-c E7). Refusing
code: `server/http.go:135`, `server/server.go:285`, `internal/config/config.go:72`. Grep over `README.md` and `docs/*.md` for
upgrade, downgrade, rollback, skew, migrat, release note: only the checkpoint sentence.

**Skeptics.** REFUTE: CONFIRMED, low; DOC: CONFIRMED, low. Both say the code is not wrong (the refusals are deliberate and loud) and
the document has a gap, not a falsehood.

**Fix.** Rung: a documentation section and one stdlib test. `docs/userguide.md:363-396`, "Upgrading and going back": keep a copy of
the configuration; run the new release's `-check` before installing; install and restart; add new fields only then; to go back, restore
the older release's file before the older binary starts and run the older `-check`; a `SIGHUP` carrying a refused file does not stop a
running relay but the next restart reads the same file. `TestTheUserGuideSaysInWhatOrderToUpgradeAndGoBack`
(`cmd/quill-relayd/upgradedoc_test.go:14`) holds the section to six points.

**Fix-skeptic: FIXED-VERIFIED.** Verified: the test fails with the section removed ("has no ... section") and passes with it; both
binaries run on the same files reproduce each refusal; `-check` really covers the new rules (`cmd/quill-relayd/main.go` `checkFiles`
calls `config.Load` and `server.Check`); a `SIGHUP` with `wait: 3m` keeps the relay serving and a later valid one gives `complete=true`;
gate `OK`; `go doc -all` identical. **Limits the skeptic reported:** (1) the test pins phrases, not order: reversing the going-back
order, or running `-check` after the restart, still passes (deleting the older `-check` step fails it); the test's name claims more than
it checks; (2) the section lists "a `listen` address with no port" as something a newer relay refuses that an older one accepts, which
is exact only for the older `-check`: the older relay's start also fails at bind (`missing port in address`). Neither is corrected.

### A6-8: golden failures do not say a changed byte is a format change; a config key rename passes (low, CONFIRMED, fixed `ff8e85c`)

*Prior record:* none (the first pass did not read the golden fixtures; no later record covers golden failure messages). Merged tag: `A6-inventory-a#7` (no golden failure message says the layout is frozen or forbids re-recording).

**Claim.** The audit prompt asks that a golden's failure message say what was done and forbid re-recording. The `internal/keys` goldens
print only got and want (the only warning is a source comment at the head of `internal/keys/golden_test.go`); the
reference-is-stale message tells the author to regenerate `docs/reference.md`; the configuration file's names are held only by a
hand-written fixture (`full`) and the generated reference, both edited alongside the code. `docs/protocol.md` lines 3-7 say every byte
layout is frozen by a golden test (naming the envelope, wire and keys goldens), and there is none for the access file or the
configuration.

**Reproduction (verified by both skeptics).** In a scratch copy of `b171f8f`: `stream_ttl` renamed to `stream_lifetime` in
`internal/config/config.go`, `config_test.go` and a regenerated `docs/reference.md`; `go test ./internal/config ./cmd/...` printed ok
for all four packages. The REFUTE skeptic also noted the reload log's field name `stream_ttl` (`cmd/quill-relayd/main.go`, a literal
not tied to the tag) is left stale by the rename and no test fails: a second instance of the same gap.

**Skeptics.** REFUTE: CONFIRMED, low; TEST-GAP: CONFIRMED, low. The configuration file is not among the files `protocol.md` lists as frozen by a golden; a rename is loud at the next start; the gap is the missing pin and the unhelpful messages.

**Fix.** Rung: need (tests only, four files). `TestTheNamesOfTheFileAreFrozen` (`internal/config/config_test.go:414`): a hand-written
sorted literal of all 44 names, independent of the fixture, the reference and the tags, with a message that says this is a format
change needing a new version and a recorded decision; `TestAReloadNamesEverySettingThatChangesOnlyAtARestart`
(`cmd/quill-relayd/main_test.go:297`) now requires every name the daemon reports at a reload to be a field of the configuration; every
`internal/keys` golden failure that compares to a golden ends with the shared `changed` sentence (`internal/keys/golden_test.go:19`);
the reference-is-stale message says regenerating is not enough when a name, a verb or a flag changed.

**Fix-skeptic: FIXED-VERIFIED.** Verified: with the same rename, the base stays green and the fixed tree fails two tests ("missing
[stream_ttl], new [stream_lifetime]" and "a reload reports stream_ttl, which is not a field of the configuration file"); gate `OK`;
`go doc -all` identical for the packages checked. Residual (reported): a maintainer who edits the literal list too still passes (the
message forbids it and the diff shows it); the pin covers names, not units or types; the access file's member names have no literal pin
(behaviour fixtures kill all six mutants); the message says "a new version of the file", but the configuration has no version member;
two failures that assert behaviour after loading a golden carry no shared line.

### A6-10: exit statuses are not pinned by number (low, CONFIRMED (arbiter), fixed `8e7a4f7`)

*Prior record:* nearest round 4 D1 (exit codes 0, 1, 2 match `reference.md`, "not filed") and C3; round 4 compared the documented values to the code by reading and did not look for a test that pins them.

**Claim.** `docs/reference.md:7` and the user guide say each program exits 0, 1 or 2 and `quill-ship run` exits 3 for a restored edge
log. The tests compare results to the named constants; renumbering passes the whole suite; the original claim also said that nothing runs
`quill-ship run` to `exitRewound` and that the only literal exit code asserted anywhere is `pgrep`'s.

**Reproduction (verified).** X1 (`exitError` 1 to 4 in `quill-relay`), X2 (`exitUsage` 2 to 3), X3 (`exitRewound` 3 to 9,
`cmd/quill-ship/main.go:39`), X4 (`quill-ship` `exitError` 5), X5 (`quill-relayd` `exitUsage` 7): all survived `go test ./cmd/... ./ship`.
The TEST-GAP skeptic re-ran X3 and X5 and both survived.

**Skeptics and arbiter.** TEST-GAP: CONFIRMED, low. REFUTE: **REFUTED**, info: the claim that `exitRewound` is never exercised and that
the only literal is `pgrep`'s is false: the live tier runs the real `quill-ship` binary under a supervisor that appends `"$name $?"` and counts the literal `ship 3\n`
(`live/live_test.go:860`, and the wait for three such exits), which pins 3 end to end, but the live tier skips unless
`QUILL_RELAY_LIVE_NODES` is set and needs containers. **Arbiter: CONFIRMED, narrowed**: codes 1 and 2 have no pin in any tier, and code
3 has none in the default suite; the original sentences "never exercised at all" and "only literal is `pgrep`'s" are wrong as written.

**Fix.** Rung: need (tests only, 162 lines, three new files). `TestExitStatusesAreTheNumbersDocumented` in each of the three `cmd/`
packages compares the constants to the numbers; `TestRunExitsWithThreeForARestoredEdgeLog` (`cmd/quill-ship/exitstatus_test.go:51`)
runs `quill-ship run` for real against an in-process relay holding mark 100 with an edge log restored to head 30, and requires exit 3 and the word "rewound".

**Fix-skeptic: FIXED-VERIFIED.** Verified: on `ff8e85c`, `exitRewound = 4` leaves `./cmd/quill-ship` green; on the fixed tree nine mutants
(`exitRewound` 4; `exitError` 3, `exitUsage` 64 and `exitOK` 5 in `quill-ship`; `exitError` 3 and `exitUsage` 64 in each of `quill-relay`
and `quill-relayd`) and a tenth (`fail()` returning `exitError` for a rewound edge) are red; `-race -count=15` no flake; gate `OK`;
`go doc -all` identical. Limits: the tests pass on unmutated HEAD, so "failed before" means failing against mutants; the new test calls
`run(context.Background(), ...)`, so if rewind detection broke entirely it would hang to the package timeout instead of failing fast
(demonstrated by mutating `RewoundError.Is`); the OS exit status of a built binary and `reset` driven to exit 3 were not run (inferred
from reading `main.go:48` and `fail()`).

### A6-11: CLI output is pinned only for records and a few lines (low, CONFIRMED, fixed `c392df2`)

*Prior record:* nearest A1-4 (`e758de2`), which tied the reference's flag tables to declared flags, not output text.

**Claim.** `docs/reference.md:258-261` documents the record text and the `-json` field list, `time` among them. Of 20 output-text
mutations, 8 survived the full `cmd` suite (J2 `time` renamed to `ts`, J5 RFC3339Nano, J7 `bytes` label, J8 `hole` wording, J9 `gap A-B`, J10 `seen`,
J11 `DAMAGED`, J19 the revoke sentence); the text of `stat`, `streams`, `consumers`, `enrol revoke`, `reset` and `keygen` is described in no document.

**Reproduction (verified by both skeptics).** In a scratch copy: `s/,"time":"/,"ts":"/` in `cmd/quill-relay/main.go` and, separately,
`hole %d to %d` to `gap %d to %d`: `go test ./cmd/quill-relay -count=1` printed ok for both. No `*_test.go` asserts a `"time"` JSON member
or the string `hole `. The lens reported that `read`, `read -json`, `stat`, `streams`, `consumers` and `enrol list` are identical (md5) between `v0.1.5` and HEAD, so nothing has
drifted. The other 18 mutations were reported by the lens and not re-run by the skeptics.

**Skeptics.** REFUTE: CONFIRMED, low (it also saw the stale `"stream_ttl"` reload label of A6-8); TEST-GAP: CONFIRMED, low.

**Fix.** Rung: tests, plus one extraction. The formatting of `stat`, `streams` and `consumers` moved into three small pure functions,
`writeStats`, `streamLine` and `consumerLine` (`cmd/quill-relay/main.go:598`, `:629`, `:658`), output byte-identical, so a table can reach
holes, gaps, resets and every consumer mark. `cmd/quill-relay/output_test.go` pins by hand-written literals both record forms (text and
`-json`, `time` and its UTC RFC3339 value included, for a text and a not-text payload), `stat` with holes and the dedup-incomplete line,
`streams` with gaps, resets and a non-UTC fractional time printed in UTC to the second, `consumers` with every mark in order, and the
full revoke sentence for a key and for a principal.

**Fix-skeptic: FIXED-VERIFIED.** Verified: of 32 text mutants run on `main`, 19 survived the full `cmd` suite and on the fixed tree 16 of those 19
are killed, each by the matching new test; the three that still survive are `enrol list` line mutants (and the `enrol` line wording and
the token's `Fprint` against `Fprintln` are likewise unpinned); the RFC3339Nano mutant is equivalent in the record printer and
`enrol list` (a whole-second `time.Unix(sec,0)`), killed for `streams` only; the revoke count of 3 was re-derived from the test flow;
the 32-mutant set is the skeptic's own, since the finding's own list of 20 is not in the repository. Gate `OK`;
`go doc -all` of `client`, `envelope`, `server`, `ship`, `live` identical. The finding's documentation half (no document specifies those lines) stays open.

### A6-12: documented limits and the shape of an operator token are not pinned (low, CONFIRMED, fixed `4824c18`)

*Prior record:* nearest A1-29 (`e792af8`, bindings size guard) and A1-9 (`b4fb4b8`, config defaults tied to constants); neither pins `MaxEntries` 4096, `MaxKeysPerPrincipal` 8 or the absent `retires` by value.

**Claim.** `protocol.md` states that the bindings file holds at most 4096 entries (line 467), that a principal gets 429 at eight keys (line 386),
and that `retires` is absent in an operator's token (line 465). None is pinned by value: B8b (`MaxEntries` 4097, `internal/keys/store.go:33`),
B9b (`MaxKeysPerPrincipal` 9, `:38`) and B4/B4b (`Retires` tag `retires,omitempty` to `retires`, `:76`) survived. The golden bindings
file has one token and it carries `retires`.

**Reproduction (verified).** REFUTE skeptic: both limits raised together, `go test ./internal/keys` ok (10.9 s) and
`go test ./server -run 'Enrol|Rotat|Bind|Token'` ok; tag change, `./internal/keys` ok; the wider run for `retires` is the lens's, not
re-observed. TEST-GAP skeptic: both mutations against `./internal/... ./server ./client ./cmd/...` ok. Every test loops to the constant
(`store_test.go:315,559,583-593`, `server/enrol_test.go:387-395`), so none pins 8 or 4096 by value. DefaultGrace 25h survives
`internal/keys` and is killed by the config doc test.

**Skeptics.** REFUTE: CONFIRMED, low; TEST-GAP: CONFIRMED, low.

**Fix.** Rung: need (one new test file, `internal/keys/limits_test.go`, 97 lines, no production code). `TestAPrincipalHoldsEightKeys`
(`:20`) asserts `MaxKeysPerPrincipal == 8` and binds seven keys by literal count; `TestTheFileHoldsFourThousandNinetySixEntries` (`:43`)
asserts `MaxEntries == 4096` and writes a file of 4095 real-key bindings; `TestAnOperatorTokenIsWrittenWithoutRetires` (`:73`) compares the
whole bindings file byte for byte. A first draft with hand-made hex keys was refused by the store as small-order keys, so it uses
`newKey`.

**Fix-skeptic: FIXED-VERIFIED.** Verified: six mutants (`MaxKeysPerPrincipal` 7 and 9, `MaxEntries` 4095 and 4097, `json:"retires"`
without omitempty, the pending-token count deleted at `store.go:404-408`) fail the new tests, each constant mutant twice; the same
combined mutation on the base left `./internal/keys ./server ./cmd/...` green (server 83.7 s); the scenario reproduced through the store
(rotation, 429 mapped at `server/enrol.go:167`); gate `OK`. Residual: `Bind`'s `MaxEntries` check (`store.go:484`) is pinned only
relative to the constant by the existing test (inferred, not mutated). The writer's worktree was based on `c392df2`, not `b171f8f`.

### A6-19: a reload's restart-only warning reports `in_force=0s` for a setting at its default (low, CONFIRMED, fixed `65f8851`)

*Prior record:* nearest second pass C5 (done; a reload names every setting that changes only at a restart) and F51 (`2cbbc03`); the warning exists, its `in_force` value is wrong for omitted settings.

**Claim.** When a `SIGHUP` reload finds a changed restart-only setting that the running file left out, the warning says `in_force=0s`,
which is not the value in force (168h for `stream_ttl`, 2m30s for `limits.write_timeout`).

**Reproduction (verified by both skeptics and by the lens).** A relay started on a file without `stream_ttl`, the file edited to add
`"stream_ttl":"48h"`, `SIGHUP`: `level=WARN msg="reload: this setting changes only at a restart" setting=stream_ttl in_force=0s
in_file=48h0m0s`; with `limits.write_timeout` 5m: `setting=limits.write_timeout in_force=0s in_file=5m0s` while the running timeout is 2m30s.
Cause: the daemon passes the raw start-time `config.File` as `was`, `config.Load` applies no defaults, and `changedAtRestart` formatted
the raw zero fields. A second effect noted by the REFUTE skeptic: editing the file to an explicit default still warned of a change with
`in_file=168h0m0s`.

**Skeptics.** REFUTE: CONFIRMED, low; REPRODUCE: CONFIRMED, low (it ran the daemon). Not pinned by a test or a document.

**Fix.** Rung: stdlib and reuse (`cmp.Or` with the server's own exported `Default*` constants). `changedAtRestart`
(`cmd/quill-relayd/main.go:321-336`; the line that logs `in_force` is `:270`) now resolves both sides with `cmp.Or(value, server.DefaultX)` for the nine defaulted
settings (`streams_per_principal`, `stream_idle`, `stream_ttl`, `checkpoint_interval`, `key_grace`, the four `limits` timeouts), the
constants the server and key store apply (`server/server.go:205-208`, `server/http.go:128-131`, `internal/keys/store.go:120`). Spelling
out a default, or dropping an explicit default, is no longer reported as a change. `TestAReloadSaysTheValueInForceForASettingTheRunningFileLeftOut`
(`cmd/quill-relayd/main_test.go:336`) uses hand-written literal defaults. No log key, message or exported API changed; only the text of a
`WARN` attribute value.

**Fix-skeptic: FIXED-VERIFIED.** Verified: with only `main.go` restored to the base the test fails for all nine settings (`stream_ttl: in
force is reported as "0s", want the default "168h0m0s"`); against the real daemon binary with `kill -HUP`: base `in_force=0s`, fixed
`168h0m0s`, `streams_per_principal` `1024`, `limits.write_timeout` `2m30s`; a running file that spelled the defaults, with the new file
omitting them, gave three spurious warnings on the base and none on the fix; gate `OK`; `go doc -all` of the non-`cmd` packages identical (2108 lines). The nine
defaults were checked against `docs/reference.md:343-351`. Residual (the writer's): a new restart-only setting added without its default would repeat the shape.

## 5. The findings that were held for the owner

Held items are verified like any other and not applied. A held item's fix would change something on the held list; the reason is
given where the data states it.

### A6-5: an ack or read response of an unknown version is retried until the context ends (low, CONFIRMED by the arbiter, held)

*Prior record:* nearest decision 50 (an ack that does not cover the request acknowledges nothing) and P-H1 (ack counts that wrap); both concern an ack that decodes.

**Claim.** Decoding an ack or a record-frames response of version 2 returns `wire.ErrVersion` (`internal/wire/append.go:146-147`,
`internal/wire/frames.go:53-54`), which the client treats as transient: `postAppend` turns every `DecodeAck` error into `unusable(err)`
(`client/client.go:431-438`) and `Reader.readWait` lists `envelope.ErrVersion` and `envelope.ErrInvalid` as permanent but not
`wire.ErrVersion` (`client/reader.go:144`). The caller sees only the context error. An envelope of an unknown version is permanent.

**Reproduction (verified by the lens and by the REPRODUCE skeptic).** A TLS stub answering every request with a 200 and a body starting
`0x02`: `Stream.Append` ended "context deadline exceeded after 3s, 11 requests"; `Reader.ReadWait` the same, 11 requests in 3 s.

**Skeptics and arbiter.** REPRODUCE: CONFIRMED, low. REFUTE: **REFUTED**, info: the retry is the documented rule (the comment on
`postAppend`, decisions 35 and 50), the scenario needs a relay that breaks the rule that a layout changes only with a new version, and
`Stream.OnRetry` and the shipper log do carry the wrapped error. **Arbiter: CONFIRMED**: the rule cited fits a corrupted or truncated
body a retry can fix, not a deliberate different version (a retry returns the same version), and nothing documents what a client does
with an unknown ack or frames version; `docs/protocol.md` says only that an unknown envelope version is reported "not damage"; the
audit prompt's own question is "is an unknown version refused loudly"; the case is unreachable against a relay this tree builds, so the
severity is low. The arbiter conceded the REFUTE skeptic's point that the cause is not wholly hidden (`OnRetry`, the shipper's warn log);
the direct `Producer` drops it (`client/producer.go`, default branch sets `failing`) and `ReadWait` has no `OnRetry`.

**Why held (semantic=true, both skeptics and the arbiter).** Making `wire.ErrVersion` terminal changes exported `Append`, `ReadWait` and
`Producer` behaviour, needs a new exported error or a changed return, and qualifies decision 50 ("the status alone decides a retry").
No protected decision is argued against.

### A6-6: a commit body naming both `next` and `time` is accepted when `next` is 0 (low, CONFIRMED, held)

*Prior record:* none; `docs/protocol.md:244-245` says "exactly one of the two" and the 400 `malformed` row (`:269`) says "both or neither".

**Claim.** `server/lease.go:255`, `(req.Next == 0) == (req.Time == nil)`, treats `next: 0` as absent, because `wire.CommitRequest.Next`
is a `uint64` with `omitempty` (`internal/wire/control.go:49`). So `{"next":0,"time":N}` is a time seek with status 200.

**Reproduction (verified by the lens and by the DOC skeptic, against the handler in a scratch copy).** `PUT` offset `{"next":0,"time":0}`
gave `200 {"offset":1,"lag":20}`; `{"time":0,"next":0}` 200; `{"next":null,"time":0}` 200; `{"next":7,"time":0}` 400 `give exactly one
of next and time`; `{"next":0}` 400; `{}` 400. The existing "both" test uses `Next: 2` (`server/read_test.go`). The only non-test callers
(`client/consumer.go:176`, `:181`) send one field, so only a hand-written client reaches it.

**Skeptics.** REFUTE: CONFIRMED, low (read only; the guard is a pure boolean); DOC: CONFIRMED, low (ran it; the code is the side that is
wrong, not the document).

**Why held.** A fix turns a 200 into a 400: a status for an input is on the held list. Direction (the REFUTE skeptic, inferred): make
`Next` a `*uint64`, or detect key presence, and reject when both pointers are non-nil or both nil. Impact: 0 is never a valid offset and
only the caller's own leased consumer moves.

### A6-9: a missing `version` member of the bindings file is read as version 1 (low, CONFIRMED, held)

*Prior record:* nearest A1-13 (`eac9cd3`, a loaded file that vanishes is 503) and decision 66; A1-13 covers a vanished file, not a present one with no version.

**Claim.** `internal/keys/store.go:172` seeds `data: stored{Version: FileVersion}` before the strict decode, so a file with no `version`
loads as version 1 (`check()` at `:217-221`), while `internal/keys/file.go:86` and `server/access.go:73` refuse an absent version. `{}`
means "nobody is enrolled" and every request gets 401 (permanent for clients) instead of 503 `busy`.

**Reproduction.** Lens, verified against the HEAD daemon with the bindings file replaced under a running relay: `{}` gave `relay: 401
unauthenticated: no accepted credential`; `null` gave 503; a version 2 file gave 503; a file with the version line deleted but the
bindings kept loaded and served 200. Both skeptics, verified at the store: `OpenStore` then `List()`: `{}` and `{"bindings":[],"tokens":[]}` open with no error and list 0 bindings;
`null` and `{"version":0}` are refused with "version 0, want 1"; `Lookup` with `{}` on disk returns not-enrolled (`server/keys.go:150`,
401) and with `{"version":2}` returns the read error (`:147`, 503). The REFUTE skeptic did not run the daemon; the REPRODUCE skeptic read
the 401/503 mapping and did not run the daemon either. `docs/protocol.md` ("a file the relay cannot read or decode is never treated as
empty") and decision 66 ("never a 401 and never nobody is enrolled") are the document side. No test in `internal/keys` feeds a
version-less bindings file.

**Skeptics.** REFUTE: CONFIRMED, low; REPRODUCE: CONFIRMED, low. The relay's own writer always writes version 1 (`store.go:317`), so only
an operator or a tool can leave the state; a future format that drops `version` while keeping bindings would load silently as v1.

**Why held.** The data does not state the reason. Inferred: a fix would refuse a bindings file that is accepted today, which changes
the bindings file's accepted forms (a held category).

### A6-13: a token with an unknown version prefix is refused as "not an enrolment token" (info, CONFIRMED, held)

*Prior record:* none; a fuzz target for `ParseToken` exists (`audit-second-pass.md`) and covers invariants, not the refusal text.

**Claim.** `qre2_...` gets the same words as garbage (`relay client: not an enrolment token`); the key file says `version 2, want 1`
and the bindings and access files name the version. `internal/keys/file.go:317-320` returns `ErrToken` for any other prefix.

**Reproduction.** Lens, with the HEAD binary: `quill-relay enrol -out x.key qre2_<rest of a valid token>` prints `quill-relay enrol:
relay client: not an enrolment token`, exit 1, no key file made. Both skeptics read the code (the REFUTE skeptic did not run the
binary; the DOC skeptic ran `ParseToken` for `qre2_` and for garbage in a scratch test and got the same text; neither ran the CLI path).

**Skeptics.** REFUTE: CONFIRMED, info; DOC: CONFIRMED, info. Neither side is wrong strictly: `docs/protocol.md:341` says only that the
`1` is the version; the refusal is loud, nothing is created, no token is spent, no second token version exists.

**Why held.** Changing the text changes CLI output (semantic if acted on). The DOC skeptic's direction (inferred): wrap `ErrToken` with an
"unknown version" hint when the prefix is `qre` followed by a digit and `_`.

### A6-17: a rotation secret issued by the old relay for a key already in grace is redeemed by the new relay with no expiry (low, CONFIRMED by the arbiter, held)

*Prior record:* nearest A1-11 (applied `7ac3643`) and decision 68. `Issue` refuses a retiring key (`internal/keys/store.go:391`) and `Redeem` refuses
`key == Retires` or an expired `Retires` key (`:444`); a key in grace is not expired, so `Redeem` passes.

**Claim.** After an in-place upgrade from `v0.1.0`, a rotation secret that the old relay issued to a key already retired (in its grace
period) is redeemable on the new relay for the secret's life (5 minutes) while the key is within grace, and binds the new key with
`Expires` 0 (`store.go:458-462`), so it outlives the retirement of the key that minted it. This is the A1-11 hole, reachable only through
state `v0.1.0` wrote.

**Reproduction (verified by the lens and, end to end, by the REPRODUCE skeptic).** World with `key_grace` 30 s. Old relay: `quill-relay
rotate` moves K1 to K2 (K1 in grace); K1 calls `POST /v1/keys/rotate` through the library (`issued`, rc 0); the old relay stopped and
the HEAD relay started on the same root; K3 redeems the secret (`redeemed`, rc 0); K1 asking for another rotation on the new relay is
`403 enrol_refused: rotation refused`; after the grace K1 gives `401 unauthenticated`, K3 authenticates
and `enrol list` shows K3 `bound ... by "rotation of <K1>"` with no `retired, expires`. The REPRODUCE skeptic added: `enrol revoke <K1>`
on the new relay removed 2 keys (K2 and K3), so the chain is reached by revoking K1's id. The arbiter, at the store level with a real
clock and 1 h grace, tried the thief-issues-while-K1-is-live path in both orders; in both the stale token was refused (the new
`Issue` keeps one pending token per retiring key and deletes the older, `store.go:392-395`), so the state cannot be produced by the new
relay alone.

**Skeptics and arbiter.** REPRODUCE: CONFIRMED, low. REFUTE: **REFUTED**, info (did not run it): `Redeem` matches decision 68's literal
text ("after that key has expired"); the old relay had the hole already, with no time limit; the upgrade creates nothing new. **Arbiter:
CONFIRMED**: decision 68's rationale says "without the refusal for a retiring key, a thief holding a copy of the old key could mint a
successor with no end during the grace period", and `Issue` and `Redeem` of one token disagree about what a valid rotation is; the
decision's text and its purpose diverge, which is a gap in the wording, not a defence of the code.

**Why held (semantic=true, the arbiter).** Making `Redeem` refuse a retiring key in grace contradicts the current wording of decision 68,
which the owner would have to amend. It changes no wire format, code or route. Severity low: a 5-minute window that must span an
upgrade, a key in grace, and a thief who already held a working copy of K1, who on `v0.1.0` could have redeemed at once.
Not covered by the arbiter: a running relay over HTTP (the test was at the store, which reads the same bindings file across versions).

### A6-18: `quill-relay` reports a bad integer flag value with the usage line only (low, CONFIRMED by the arbiter, held)

*Prior record:* nearest A1-35 (applied `a0048b0`, decimal flag type); it did not consider the message.

**Claim.** Every integer-flag parse failure (`read -from/-limit`, `commit -next`, `reset -to`, `tail -from`) prints only the usage line and
exits 2; it never says which flag or value was refused. `cmd/quill-relay/main.go:163` sets `fs.SetOutput(io.Discard)` and `parse()`
(`:185-189`) returns the bare `errUsage`, dropping `fs.Parse`'s error; `decimal.Set` builds a precise `strconv` error that is lost.

**Reproduction.** Verified by the REFUTE skeptic (a build of the tree in scratch) and by the arbiter: `read -from 0x10`, `read -from abc`,
`commit -next 0x1F4`, `reset -to 1_0`, `tail -from +5`, `read -limit 1_0` and the unknown flag `read -bogus 1` all give rc 2 and exactly
one usage line. The arbiter built `v0.1.0`: `read -from 0x10` and `read -limit 1_0` were parsed and went on to the key file (rc 1), so the
two forms used to work; `read -from abc` and `read -bogus 1` gave the same usage-only line on both. By contrast the quill CLI says
`invalid value "0x2" for flag -limit: not a plain decimal integer`.

**Skeptics and arbiter.** REFUTE: CONFIRMED, low. DOC: **REFUTED**, info: `docs/userguide.md` says the forms are "refused as a usage error"
(the code agrees), no document promises the flag is named, the behaviour is uniform and tested (`TestIntegerFlagsAreDecimal` asserts exit
2 and a `HasPrefix` on the usage line), and decision 53 is not about CLI text. **Arbiter: CONFIRMED**: the document is silent on message
content, not in conflict; uniformity argues consistency, not correctness (the unknown-flag case is equally uninformative, so the flaw is wider than
claimed); the test pins the exit code and first line and does not forbid a later line naming the flag; and the usage line lists every flag
without saying which failed. The arbiter recorded that the owner may see the usage-only output as deliberate.

**Why held.** A fix changes CLI stderr output, which is a held category. No protected decision is argued against.

## 6. Fixes that were rejected, and findings whose fix did not land

### A6-14: the downgrade note omits what a rollback undoes (low, CONFIRMED, fix REJECTED, open)

*Prior record:* nearest A1-17 (applied `d609408`; the checkpoint version 2 and its Changes row), decisions 14, 34, 36. Merged tag:
`A6-skew-a#0` (rolling back forgets every stream whose records retention deleted; a retry is stored again). The REFUTE skeptic's
point is that the retention-deleted loss is the documented one (`docs/userguide.md:444-446`; decision 14), so `A6-skew-a#0`'s claim that
nothing says what a rollback costs is partly wrong; `A6-skew-b#1` is the primary.

**Claim.** `docs/userguide.md:444-446` says going back rebuilds the topic from the whole log (slower) and that a stream whose records
retention deleted is forgotten. It does not say that a stream reset whose lowered mark has no later record in the log reverts to the old
mark, the reset and gap counters restart at what the log shows, and the stream's last-use time is replaced by the log's time; records a
sender then re-sends under the reset's numbering are acknowledged as duplicates and not stored.

**Reproduction (verified by the lens, skew-b E3).** New relay; S2 of 3 records, `reset -stream S2 -to 1` ("mark 1, was 3"), `streams`
`mark 1 resets 1`; clean stop (checkpoint `5152434b02`); the `v0.1.0` relay logs `checkpoint ignored ... checkpoint version 2`; `streams`
then `mark 3 resets 0` for S2 (the other stream, which had a record after its reset, kept `mark 4 resets 1`); a re-send of S2 records 2 and 3 with
different payloads: `ack {Accepted:0 Duplicates:2 Gap:0 HWM:3}`, the log holding only the original records; a re-upgrade reads the version
1 checkpoint with no warning.

**Skeptics.** REFUTE: CONFIRMED, low (it read decisions 34 and 36, `ship/ship.go`; the run is the lens's); DOC: CONFIRMED, low (the
document is incomplete, the code behaves as designed: `server/read.go:335-345` makes a reset durable only through the checkpoint;
`server/rebuild.go:62-67` skips an unreadable checkpoint; the older decoder accepts only version 1). Both noted a shipper is protected by
`ErrRewound` (`ship/ship.go` `rewound`, `:191-222`) and a direct `client.Stream` caller is not. The DOC skeptic also corrected the
claim: the gap counters are recounted from the log, not zeroed.

**The fix and why it was rejected.** The writer's commit `f2db36d` (after one rework) rewrote the going-back note: a reset that no record
has followed is undone; the mark returns to the log's; the reset count and last use are what the log shows; sent records are acknowledged
as duplicates and not stored; a shipper started after going back stops; a shipper that keeps running stops only while the edge head is
below the mark and then counts duplicates silently; restart every shipper and check `Duplicates`; a direct sender asks for the stream's
state. The fix-skeptic (outcome **REJECTED**) verified that the loss mechanism is described correctly, and that the regex test fails on the old
note for the claimed reasons; and that the gate is green (`hack/gate.sh`). It rejected the advice. Verified by running a
scratch test in the `ship` package: reset a stream to 30 (was 60), drop the checkpoint, restart the relay on the same root; the running
shipper acked records 31 to 70 with `Duplicates:30` and `Shipped:10`, and the relay stored 70 records without the second history's records
31 to 60; a restarted shipper did not stop and showed `Duplicates:0`. `Duplicates` is an in-memory per-process counter
(`ship/ship.go:98`, `:405`), so a restart erases the evidence; `rewound()` compares the relay's mark and the stored record's sum, and once the
running shipper has pushed records past the old mark neither check fires; and `quill-ship` has no `stat` verb (so `Duplicates` is read from
its progress log line); a non-zero `Duplicates` is also legitimate after a crash between ack and commit. The lost records are not
recoverable by a reset (`Reset` lowers the mark to the consumer's offset minus one, already past them). A minor wording defect ("its
reset count to the falls the log shows") was also noted. The note should say: restart or stop the shippers at once, before the edge log writes past the
old mark; read `Duplicates` in the running shipper's progress line before restarting; records dropped as duplicates before a restart
are not recoverable by reset; and the test should pin that corrected advice. The commit is not on `main` and lives only on a branch that
the driver removes at housekeeping, after which it is unreachable.

**State.** The finding is real and the diagnosis right (the skeptic says so); the fix replaced one false reassurance with a weaker one.
`docs/userguide.md:444-446` is unchanged. Not held by the workflow (`hold_id` false); a documentation-only change, to be redone with the
corrections above. Not run: an actual older relay binary (the undo was reproduced by deleting the checkpoint, which the document says
has the same effect on any version).

### A6-16: an oversize body over HTTP/1.1 is often answered 413 and the connection closed under the client (low, CONFIRMED, fix REJECTED, open)

*Prior record:* nearest A1-41 and A1-48 (docs on limit check order and HTTP-layer answers) and decision 48 (slots before the body); no earlier record mentions the HTTP/1.1 reset race. Not skew: both versions behave the same.

**Claim.** For a request whose declared body is over `limits.body_bytes` the relay answers 413 without reading the body
(`server/http.go:553-555`) and closes the connection; a client that speaks HTTP/1.1 and is still writing sees a write error (broken pipe,
connection reset) in a share of attempts and no status. `docs/protocol.md:524` says a client decides to retry "from the status alone"
and a lost connection is retryable, so a non-Go client retries a permanent refusal. The Go library uses HTTP/2 (it clones
`http.DefaultTransport`, `client/client.go:217`) and is unaffected.

**Reproduction.** Lens (skew-a E10, verified): a raw HTTP/1.1 client, 20 posts per size, 413 seen against connection error:
`v0.1.0` relay 15/5 at 4194304, 12/8 at 5000000, 14/6 at 20000000; HEAD relay 18/2, 14/6, 14/6; a sweep around the limit showed the
error at an arbitrary size on each run (a race, not a boundary); the library over HTTP/2: 15 runs at each of four sizes, both
versions, 60 of 60 per version gave 413 with 0 retries. REFUTE skeptic: a minimal `net/http` TLS server with the same pre-check, Go
1.27.4, 20 posts: HTTP/1.1 413 seen 16 and error 4 at 4194305, 18 and 2 at 20000000; HTTP/2 20 and 0, so the race comes from `net/http`
plus the early refusal, not the relay's code. REPRODUCE skeptic: the real relay handler behind a TLS 1.3 test server, 200 posts per size
over three runs, HTTP/1.1 413 seen 189 to 197 with 3 to 11 errors at each size; HTTP/2 200 and 0 every run; the error text was
`write: broken pipe`. Its rate (about 2 to 6%) is lower than the lens's (10 to 30%): "a large share" is overstated on loopback.

**Skeptics.** REFUTE: CONFIRMED, low; REPRODUCE: CONFIRMED, low.

**The fix attempt.** None committed. The writer's conclusion (reported) is that every code change available is a default-limit change and so
semantic. A net/http HTTP/1.1 client sending `Expect: 100-continue` (1 s timeout) against a standalone TLS server with the relay's pre-check
got 413 on 100 of 100 posts at both sizes with 0 connection errors (standalone server, not the relay binary; 40 posts per row for the
second probe, so noisy). A drain sweep on the standalone server: no drain, 256 KiB, or exactly `body_bytes` still resets at 20000000
bytes (2, 4 and 3 errors of 40); exactly `body_bytes` fixes the just-over size; 32 MiB gave no error at both sizes but means reading and
discarding up to 32 MiB of an attacker-sized body per refused request, an arbitrary new limit. Options the writer gave the owner:
(1) document in `protocol.md` that a 413 over HTTP/1.1 may arrive as a connection reset, that a client use `Expect: 100-continue` or
HTTP/2, and soften "from the status alone" (no behaviour change; recommended by the writer); (2) a bounded drain; (3) leave it.
Fix-skeptic: **REJECTED**, as there is no commit, no regression test, no gate run and no diff; it found nothing in the writer's claims it could contradict, and
notes the underlying finding is itself unproven by it against the relay binary. The workflow did not set `hold_id`; the writer calls it a
held finding with `semantic=true`; this record lists it as open and addressed to the owner.

## 7. The refuted items

### A6-15: no Changes row for 408 `request_timeout` and the shorter read answer (info, REFUTED by the arbiter)

*Prior record:* decision 94 (408, accepted 2026-11-16), decision 90 (shorter read answers), A1-41 (`4537556`, put 408 in the refusal table).

**Claim.** Two behaviours a `v0.1.0` client can meet at a newer relay are in `docs/protocol.md`'s tables but not its Changes table
(`:621-633`): the new code 408 `request_timeout` (row at `:545`; `v0.1.0` answered 400 `malformed`) and decision 90's read answer that
stops before the record that would pass `read_bytes`.

**Reproduction (reported, lens skew-a E2 and E8; not re-run by the skeptics).** Half a body under a 2 s read timeout: `v0.1.0` 400
`malformed` ("the body could not be read"), HEAD 408 `request_timeout`; `Read(1,100)` on a log with 3 MB records: 2 records from `v0.1.0`,
1 from HEAD; the iterator and the CLI deliver all records on both.

**Skeptics and arbiter.** DOC: CONFIRMED, info. REFUTE: **REFUTED**. **Arbiter: REFUTED.** The facts are agreed and were confirmed by the arbiter; the
precedent comes from the wrong period: all seven rows that existed at `v0.1.0` are dated 2026-11-13 and record the phased initial
specification, not post-release changes; commits `3eb07f9` (A1-12, an empty 200 became a 503 `reopening`) and `eac9cd3` (A1-13, a 401 became a
503 `busy`) changed status behaviour after `v0.1.0` and added no row, and so did A1-42, A1-48, A1-49, A1-51, the `by` bound and the 64-byte code cap; the
header (`docs/protocol.md:5-7`) requires a Changes note when a *layout* changes, and `:525` says "New codes may be added within version
1" with no note requirement; `v0.1.0`'s own text already said a read stops once its frames reach the size, after at least one record,
so a client treating `len(recs) < limit` as caught up was outside the contract. What remains is a policy preference (log post-release
behaviour changes in the Changes table), which would apply equally to A1-12 and A1-13 and is the owner's to set.

### A6-20: `quill-ship` reads `-batch-bytes` in base 0 (info, REFUTED by the arbiter)

*Prior record:* A1-35 (`a0048b0`), which named the `quill-relay` verbs only.

**Claim.** `cmd/quill-ship/main.go:66` declares `-batch-bytes` with `fs.Int`, so `0x10` is 16, `010000` is 4096 and `1_0` is 10, where
the same spelling is a usage error in `quill-relay` since A1-35. The filed scenario was `-batch-bytes 0524288` reading as octal 174080.

**Reproduction.** Lens (verified): `quill-ship run ... -batch-bytes 0x10` logs `starting` and keeps running, rc 0, under both versions.
Both skeptics ran stdlib `flag.Int` in scratch: `0x10` 16, `010000` 4096, `1_0` 10, `524288` 524288 and **`0524288` a parse error**, because 8 is not
an octal digit, so the filed scenario is wrong: a zero-padded decimal containing 8 or 9 is a loud usage error; only digits 0 to 7 with a leading zero read silently as octal.

**Skeptics and arbiter.** REFUTE: **REFUTED**; DOC: CONFIRMED, info. **Arbiter: REFUTED.** A1-35 made four flags decimal, not "the relay's
integer flags": `-from` (`cmd/quill-relay/main.go:484`, `:512`), `-limit`, `-next` and `-to`, the offset and mark flags; the type's own comment
(`:192-195`) gives the reason (a misread number would move an offset or a mark) and `docs/userguide.md` scopes the rule to exactly those four.
`-batch-bytes` is a read cap on the edge log (`ship.Config.BatchBytes`): a misread changes throughput and nothing about delivery, offsets or deduplication.
A change would alter a flag's accepted input (semantic, held) regardless, so it is at most an optional consistency note.

## 8. The deliberate divergences, classified

The divergences between `v0.1.0` and HEAD that the experiments met are classified in section 6 of
[../reference/format-compatibility.md](../reference/format-compatibility.md): 18 rows, each tied to a decision, an owner-answered item
or a named commit. None is a finding. The twelve of them that `hack/skew.sh` allows by feature (`S2`, `D88`, `D90`, `D93`, `D94`, `A43`,
`A117`, `A122`, `A133`, `A134`, `A135`, `A139`) are in its allow-list, each named by the commit that introduced it. The rest (`-init`,
the `keygen` wording, the refusal of a 64-hex principal, the rotation rules of A1-11 and A1-20, decisions 86 and 92) are listed in the
script and not exercised, so nothing checks them.

Two classifications were made by arbiters and skeptics and stand: the 408 (decision 94) and the shorter read answer (decision 90) are
deliberate and need no Changes row (A6-15); the retention-deleted stream's retry stored again after a downgrade is the documented
consequence of A1-17 (`docs/userguide.md:444-446`).

Not exercised: skew-a E11 names A1-3, A1-12, A1-13, A1-15, A1-38, A1-43 and A1-51 of the owner's answered list as having shown no difference in
its inputs (a failing log's wait, a removed bindings file, signals, CLI numbers); their inputs are in other shares or need root, and
the data of the other lenses does not say they exercised them either. Others of that list were exercised by another lens (A1-11 and
A1-20 by skew-b, A1-22, A1-31, A1-33 to A1-35 and A1-39 by skew-b and skew-c). A1-15 is FIXED-UNPROVEN and stays so (the kernel
behaviour needs root and fault injection).

## 9. The skew harness (not a finding)

Commit `b703eef`, `hack/skew.sh REFA REFB [-only NAME[,NAME...]] [-keep] [-list]` and its helper `hack/skewprobe` (the helper is
added to TLS exception 1 in [../reference/tls-exceptions.md](../reference/tls-exceptions.md), because it pins the relay by the key file's
pins in the same way as the client). Assertions, the allow-list and the evidence are in section 9 of
[../reference/format-compatibility.md](../reference/format-compatibility.md).

**Fix-skeptic: FIXED-VERIFIED.** Verified by running: `v0.1.0` against `b171f8f` exits 0 with all 18 experiments ok in about three minutes
and prints the allowed divergences; 12 mutated commits each exit 1 with evidence (the ack's duplicate and gap swapped, the envelope version
constant, the lease `ttl_ms` renamed, the checkpoint magic, the request header's first and count swapped, the envelope source time as 8 fixed
bytes, lease `lag` renamed, stat `segments` renamed, register `principal` renamed, reset `was` renamed, rotate `grace_s` renamed, and the checkpoint's mark
and last-central order swapped with a valid magic, version and CRC); a comment-only commit exits 0 with no false positive; SIGTERM 143, SIGINT 130, an
unresolvable ref and an unknown `-only` name 2, nothing left running or on disk after any run (13 runs); no bash 4 feature (`bash -n`, a grep
for `declare -A`, `mapfile` and the like; runs on bash 3.2.57); no host, address, user or local path in the script. The gate ran in a
copy of the base and was green with the helper's test. Not run: Linux (the script says bash 3.2 and Linux and was run only on macOS with BSD
`sed`, `tar` and `mktemp`; the Linux behaviour is inferred); a loaded machine against the kill experiment's timing; the weak spots listed
in the reference (the README's wording about a direct checkpoint comparison; a failed `check_has` printing the head of the raw file).

One difference from the lens's recommendation, reported for the owner: skew-a E6 proposed that the harness's retention experiment fail for
the pair (HEAD, `v0.1.0`) "until the owner decides". The committed script instead allows exactly that form as the documented A1-17
consequence and requires the single `checkpoint ignored` notice (`hack/skew.sh:832-853`, read by the writer). A6-14 is not asserted by the
harness (no experiment resets a stream and downgrades); neither is A6-17 (a rotation secret across versions is "a held finding, not a
fixed behaviour", per the script header).

## 10. The gate

**Green, first run, at HEAD `b703eef`, no flake.** A fresh detached worktree of `main` (clean; `git describe` `v0.1.5-71-gb703eef`),
`FUZZTIME=20s hack/gate.sh`, macOS, Go 1.27.4 darwin/arm64: every step passed and the last line was `OK: gate green` (reported by the
gate worker from its log, which is kept). Steps seen: one dependency, gofmt, no unmarked TLS exception, `go vet`, `go build`, `go vet` for
linux and darwin, `go test -race -count=1 ./...` (every package ok; slowest `client` 78.2 s, `server` 79.9 s, `ship` 55.6 s, `build`
31.0 s), staticcheck v0.8.2, deadcode v0.52.0, 18 fuzz targets at 20 s each, `go mod tidy` with no diff. No step stopped early, so none was
run individually.

- **The tree is not `b171f8f`.** The gate ran on `b703eef`, the tree after the A6 fixes; `b171f8f` is an ancestor of it
  (`merge-base --is-ancestor`). The owner's brief said HEAD was `b171f8f` (`v0.1.5-60`); main had moved on by eleven commits, all A6.
- **The flake rule was not invoked,** so there is no verbatim red output, no 50 `alone` runs and no `v0.1.5` worktree. The gate worker's log shows
  nothing of `server.TestReadBounds`, `client.TestStreamAppend` or `address already in use`. The third flake class (the client network
  crash test failing with "address already in use" under `./...`) was never observed in this wave, and the data gives no view on whether the
  rule is right.
- **Flakes the workers did see, for the owner's rule** (none is "address already in use"): the network crash test
  `TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` failed with a Sync deadline ("context deadline exceeded", `crash_test.go:200`)
  in two skeptics' scratch runs of `./client` under load (A6-2 REFUTE: passed alone, 120 s; A6-3 REFUTE: not re-run, after 77 s); the lens
  reported a tier-2 "kill" of `C12` by `TestLeases` that was a load flake, and a `ship` timeout (`TestEdgeRetentionAndTheShipper`,
  `ship_test.go:162`) once in the A6-1 TEST-GAP skeptic's full run, not investigated. All were on a machine that other processes of the
  owner's were using; load average at the driver's gate start was 8.08, 7.56 and 4.81, and 22.71 after.
- Each fix-skeptic also ran `FUZZTIME=5s hack/gate.sh` in a copy of its fix commit: all green (the A6-14 fix too, which was rejected on content, not on the gate). Their
  reports give different numbers of fuzz targets (17, 18, 19 and 25 in different runs). Checked by the driving session (verified, 2026-11-18): 18 `func Fuzz` declarations exist at HEAD and `hack/fuzz.sh` ran all 18 in each of the gates of wave 2 and in the baseline gate; the other figures are not explained and are not relied on.

## 11. Things in the audit prompt that proved wrong or did not fit

- **The inventory lens was split in two** (part a, stored and wire bytes; part b, files, tokens, CLI and numbers), and the skew run in three
  by share. This is a bound, not a defect: each lens's coverage names the part it did not read. The experiments the prompt lists as
  one lens (items 1 to 7) are spread over three lenses and a few were done by two (key files across versions: skew-b E7, skew-c E9).
- **"A golden test beside each encoder" and "every layout is frozen by a golden" do not describe the access file or the configuration.**
  `docs/protocol.md:3-7` names three golden files and says every byte layout is frozen by a golden test; there is none for the access file
  (held by behaviour fixtures) and the configuration has no version at all. The prompt's fields "carries a version", "unknown version
  refused" do not apply to the configuration, the CLI text, the exit statuses, the pin, `last_sum` or the stream ID: those rows say n/a.
  The configuration's names are now held by a literal list (A6-8); the access file's are not.
- **"A newer quill tag than the relay pins" cannot be made.** The sibling checkout has no commit after `v0.2.1`; the module cache holds
  only `v0.2.1`; `v0.1.0` of quill cannot build the relay (`ConsumerOptions.Rewind`, `server/lease.go:151`). Newer was simulated by editing
  `quill.format` to `quill/2` (refused loudly by both shippers and both relayd builds); different was tried with a `v0.2.0` library
  (works).
- **"Confirm each golden FAILS" under a mutation.** Many mutants at `b171f8f` were killed by behaviour tests, not by a golden (the
  record-count and length widths: A6, A7, F3, F4, C2), and the prompt's second question, whether the failure message says what was
  done and forbids re-recording, was "no" for the `internal/keys` goldens (A6-8).
- **"Using only the binaries" and a scratch copy.** A first build made in a copy without its own `git init` stamped the parent
  repository's revision into both binaries, so both read the same revision; each copy needs its own repository (or `-buildvcs=false`).
  `hack/skew.sh` builds from copies with their own `git init` and asserts that the two binaries carry different revisions.
- **A baseline named `b171f8f` with the gate at `b703eef`.** The brief and the task name the tree under audit `b171f8f`; the fixes landed on
  `main` during the wave and the gate ran on the result. The checkpoint at version 2 and the user guide's going-back note are the
  inputs of the format lenses and were read as they stood.
- **The Linux hosts and the container runtime in the owner's brief did not apply to the A6 lenses:** they were told no remote host
  exists in W2, and none was used; every run is darwin/arm64 on loopback. Linux-specific format behaviour (and fsync) is untested here.
- **A filed claim the data corrects:** the original A6-10 text said "the only literal exit code asserted anywhere is `pgrep`'s" and that
  `quill-ship run` is never run to the rewound path; the live tier does both (`live/live_test.go:860`). The record keeps the narrowed finding.
- **The harness is where the audit prompt says "A6 lands the skew harness"** (`docs/design/audit-prompt.md`, wave table): done, as
  `hack/skew.sh`; the prompt's L4 line "an upgrade note saying whether v0.1.0 clients work against a v0.2.0 relay and the reverse, from A6's
  run" can now be written from section 7 of the reference.

## 12. What the writer of this record checked

Verified by the writer, by running or by reading, while writing: `git status --short` was empty before writing; HEAD is `b703eef`; the
commit subjects quoted in section 3 and every other commit named in this record and the reference (31 in all, including the 11 of
section 3) were read with `git log -1`, and all exist and are ancestors of HEAD (`git merge-base --is-ancestor`, none missing); `git diff --name-only b171f8f HEAD` shows the non-test
files changed since the audited tree are `README.md`, `cmd/quill-relay/main.go`, `cmd/quill-relayd/main.go`,
`docs/audits/reference/tls-exceptions.md`, `docs/userguide.md`, `hack/skew.sh` and `hack/skewprobe/main.go`, which is why those lines were
re-read; every `file:line` cited was re-read at HEAD (several lens citations had moved and were corrected: the going-back note is
`docs/userguide.md:444-446` and not 411-413; the lease-lost text is `docs/userguide.md:532` and not 499; the error-code block is
`internal/wire/errorbody.go:23-44`; the wire version byte writes are at `internal/wire/append.go:37` and `:134`, not `wire.go:13`);
the 22 constants of `internal/wire/errorbody.go` were counted; the twelve allow-list features and their commits, the experiment list, and the
`wire`, `kill` and `retention` assertions were read from `hack/skew.sh`; the counts of section 1 come from a tally over a table of the
20 ledger rows (18 CONFIRMED and 2 REFUTED; 10 fixed, 6 held, 2 rejected, 2 refuted; severities 1, 16 and 3 after the ruling; filed 2, 15
and 3). Nothing else in this record was run by the writer: every reproduction, mutation result and fix-skeptic check is **reported** from
the party named. **Inferred** by the writer: the mapping of the lens experiments to the harness's experiment names (from the experiment
list in the script header and the lenses' own "automatable" notes); the reason A6-9 is held (the data does not state it).

**Reported leftovers of the workers, for the driver's housekeeping** (paths omitted by the rules of this record): the A6-1 fix-skeptic copied a file
into a directory outside its scratch label that it did not create, deleted the copy and left the directory empty; the A6-8 fix-skeptic left two
temporary files, named by process id, in a system temporary directory (a sandbox denied the wildcard delete); the A6-12 writer left a copy of one file
and a listing in the session scratchpad outside the repository; the inventory-b lens wrote a regenerated reference through the system temporary directory
for an instant and removed it; the harness fix-skeptic left about 985 test directories under its own scratch label's temporary directory (they come from
a test that does not remove its temporary directories, `client/helpers_test.go`, which predates the harness); the branches and worktrees of the fix writers
(including the rejected A6-14) and their scratch labels are for the driver to remove; the driver's gate log is kept.
