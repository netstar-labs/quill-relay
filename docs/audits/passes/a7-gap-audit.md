# quill-relay audit: the A7 gap audit (stage 2, wave W6)

*A point-in-time record of the A7 gap audit of [docs/design/audit-prompt.md](../../design/audit-prompt.md) (the prompt names its output `gap-audit.md`; this record is the one that
carries it). **Tree: the tag `v0.2.0`, commit `501588f`**, which the three sweepers read through a `git archive` copy in scratch (the working repository moved by documents-only commits
while they ran; each sweeper says which of its findings those touch). The lens reports were written on the evening of 2026-12-02, local time (UTC-7), which is 2026-12-03 in UTC; the
skeptics' rulings, the fixes and the ledger entries are of 2026-12-03. Written after the tag and the release of `v0.2.0`; nothing here changes the tag.*

*Labels. **Verified** = run, or the exact lines read, by the sweeper or skeptic that the line names (its scratch tree is under `docs/_scratch/`, which is gitignored and not in the
repository, so none of that evidence is in a clone). **Verified here** = checked by the writer of this record with git or grep, command named. **Reported** = a scratch report, the ledger,
a commit message or the audit session's note says it, and the writer did not check it. **Inferred** = constructed; the basis is given. The finding form is the prompt's: claim, grounds, warrant, backing, rebuttal.
A skeptic's verdict file is the authority on which candidates stand; the default verdict is refuted, and a candidate with no verdict file is listed as such and not counted as standing.*

The pass is the prompt's W6: the yardstick written first, three sweepers each against the numbered yardstick (they name the row and the search that came up empty), and a skeptic on every
gap. Its rule is "a gap's fix may be to withdraw the promise"; two of the outcomes below are exactly that.

## Outcome

180 yardstick rows, three sweepers, 24 candidates (A7-B1 to B4, A7-V1 to V10, A7-O1 to O10). **No candidate changes a format, a route, a status, a header, a default or a guarantee**, and none
touches the decisions the sweepers were told not to reopen (2, 3, 12, 18, 19, 25, 27) (reported, the three reports each say so).

| Series | Sweeper | Candidates | Verdict files | CONFIRMED | SPLIT | REFUTED | No verdict file |
|---|---|---|---|---|---|---|---|
| B (built, wired) | `A7-promised-built-wired` | 4 | 4 | B1, B2 | B4 | B3 | |
| V (verified, documented) | `A7-wired-verified-documented` | 10 | 1 | V9 | | V1 (see below) | V2 to V8, V10 |
| O (operable) | `A7-operable-handed-closed` | 10 | 10 | O2 | O1, O3, O4, O5, O7, O8, O9, O10 | O6 | |
| **All** | | **24** | **15** | **4** | **9** | **2 (and V1)** | **8 (V2 to V8, V10)** |

SPLIT means the skeptic confirmed part of the claim and refuted part; the verdict files use no word between CONFIRMED and REFUTED, so this record does not collapse them. V1 has no verdict file: it is
refuted on a reading of the test suite that the sweeper's search missed (reported, the audit session's note; **verified here** below). The ledger's "Not attacked, not run" paragraph says the skeptic checks of V1 to V8 and
V10 by mutation were not run when it was written.

Held for the owner: A7-B2, A7-O8 (code part) and A7-O2 (code part), in the ledger. Applied: the documents parts of O1 to O10, B1, B4 and V9, in `84698a8`, `bdabade` and `d9f6c78`; the tests of V2 to V8 in `d860934`.

## Step 0: the yardstick

One auditor wrote `docs/_scratch/a7-yardstick/yardstick.md` before any sweeper started: **180 rows**, `Y-1` to `Y-180`, each a verbatim quote with its source (`file:line`, or `commit:<hash>`) and a check, not a verdict.
The prompt expects 100 to 180; the file reached 180 only after **15 rows were merged into neighbours** (each carries two or three quotes), and says so. Rows by source (**verified** by the author, counted by script):

| Group | Rows |
|---|---|
| (a) `scope.md`: G1 to G10 and every limit | 27 |
| (b) `build-prompt.md`: T1 to T26, the phase deliverables, both release stages | 41 |
| (c) decisions that promise a follow-up or a later action (all 94 read; 14 listed) | 14 |
| (d) README, introduction, executive summary, user guide, generated reference | 28 |
| (e) `protocol.md`: the status table (21 status rows besides 200), headers, the 9 lines with MUST or MUST NOT | 35 |
| (f) TODO, "not yet", "later", "for now", "future" in source, tests, documents and commit messages | 6 |
| (g) the CI workflow, the build script, the examples | 6 |
| (h) the stage 1 and stage 2 records' own held, deferred, not-run and open lists | 12 |
| (i) the release notes, SECURITY.md, CONTRIBUTING.md | 11 |
| **Total** | **180** (the groups add up: **verified here**, 27+41+14+28+35+6+6+12+11) |

The quotes were checked by script against their cited lines (8 mismatches on the first pass, all corrected). **Read in full** by the author: `scope.md`, `build-prompt.md`, `decisions.md`, README, SECURITY, CONTRIBUTING, the
introduction, the executive summary, the user guide (949 lines), `protocol.md`, the CI workflows, `hack/gate.sh`. **Read in part:** `reference.md` and the release notes (long table cells cut), `build/quill-relay` (lines 1 to 80 of 147),
`hack/skew.sh` (header only), the ledger (opening, headings, closing sections), and most audit records (headings, held and not-run sections). **Only grepped:** the 298 tracked files outside `docs/audits` for TODO-like words (**result: no TODO, FIXME, XXX or HACK
and no "for now" in any tracked file outside the audit records**), and the 402 commit messages (a broad pattern gave 126 line hits, counted and **not read**: "a sweeper should re-run it"; a narrow pattern gave 17 hits, all read). The sweepers' coverage of the commit messages is
therefore thinner than the yardstick's group (f) suggests; whether any sweeper read the 126 hits is **not recorded**.

## The three sweepers

| Sweeper | MET | GAP | Not applicable | Notes |
|---|---|---|---|---|
| `A7-promised-built-wired` | 156 | 4 | 20 | every one of the 24 `limits.*`, the 5 stream, checkpoint and key fields and the 10 topic fields reaches code; every status and code of the protocol table has a producing path and none is produced that the table lacks; `docs/reference.md` regenerated from the code is byte-identical |
| `A7-wired-verified-documented` | 131 | 7 test + 1 test-and-doc (Y-92) | 39 (+2 documents gaps: Y-83 fixed at HEAD, Y-176 an owner step) | of the 131 MET rows, 85 cite a test the sweeper read or a binary or probe it ran, and 46 rest on the ledger's test name plus a check that the function exists (or a grep); all 315 test names in the ledger exist in the tree |
| `A7-operable-handed-closed` | 57 | 15 | 108 (106 off its axis; Y-163 prior-held and Y-175 not run) | the install path ran in scratch on loopback; 23 stage 1 findings (21 marked fixed, F02 and F25 deferred in the ledger) were re-verified by reading the code: **all 23 hold** |

Each sweeper's rows add to 180 (**verified here**: 156+4+20, 131+7+1+2+39, 57+15+108). Reported, the three reports.

### What the sweepers ran

Everything in a scratch copy, `GOWORK=off`, **no `go test` anywhere** (the rule of this pass): `go build` and `go vet`; `go run ./cmd/quill-relay reference` against `docs/reference.md` (identical); a relay on loopback with the introduction's whole walk-through, each CLI verb and signal
(`SIGHUP`, `SIGUSR1`, `SIGTERM`, `SIGINT`, `SIGKILL`); `-check` on bad configurations (each refusal the guide names); a live limit probe (`limits.conns: 2`, then raised by `SIGHUP`); `build/quill-relay --dev` (four archives, `SHA256SUMS`, SBOM, contents); the three examples; a replaced relay key;
a restored bindings file; the published release assets downloaded and their checksums verified; `gh` read-only on labels, rulesets and repository settings; scripts over the markdown for links, anchors and backticked paths and phrases. `govulncheck`, `hack/skew.sh` (only `-list`), `hack/gate.sh`, the live tier,
fuzz targets and the container smoke test were **not run**.

## The B series: built and wired

### A7-B1 The bindings reader does not hold `tokens[].hash` to "64 hex digits"

Gap, low; skeptic **CONFIRMED**, info (`docs/_scratch/doc-skeptic-3/verdicts.md`); semantic no.

- **Claim.** `docs/protocol.md:499` says the field is "SHA-256 of the token's secret, 64 hex digits"; the reader accepts any 64-byte string (`internal/keys/store.go:237`, the only test), so a hand-edited file with a non-hex or upper-case hash loads, lists as pending, and can never be redeemed.
- **Grounds.** Reproduced twice (sweeper and skeptic): a bindings file whose token hash is 64 `Z` loads and `quill-relay enrol list` prints the token, exit 0; 64 upper-case `A` loads; 63 and 65 characters fail. `Redeem` compares the stored string to the lowercase hex of the presented secret's hash (`store.go:487-491`).
- **Warrant.** The protocol names a form that the reader does not enforce while it enforces every other field.
- **Backing.** Y-121; the second-pass record ("one observation, not changed"), which the sweeper found is **not a ledger entry**.
- **Rebuttal (the reason for the fix chosen).** Only a hand-edited file can differ, and tightening the check would make a hand-seeded file a 503 for every request, worse than one dead token. The protocol states no reader MUST there.
- **Done.** The promise was withdrawn: `d9f6c78` rewords the row (the relay writes 64 lowercase hex digits; a reader takes any 64-byte string and compares it as written) and enters it in the changes table (reported: the commit message; **verified here** that the commit changes `docs/protocol.md` only). No code change.

### A7-B2 Four strings that earlier records call wrong are still in the tree

Gap, low; skeptic **CONFIRMED**, semantic yes (`doc-skeptic-3/verdicts.md`); **held** (ledger A7-B2).

- **Claim.** (1) `client/producer.go:537` says "records it acknowledged earlier are missing" for a gap that may be a forgotten stream; (2) `ship/ship.go:223` says "the relay holds less than this shipper shipped", same cause; (3) `internal/wire/append.go:76` says "stream sequences 0 + N records pass
  the largest sequence" for `first = 0`, which does not pass it, and the text reaches a client as a 400 body (`server/http.go:721-723`); (4) `server/server.go:303` calls the compared write timeout "running" although it can be the lowered stored value.
- **Grounds.** The four lines read by the sweeper and the skeptic; the code's own comments (`producer.go:529-531`, `ship.go:204-214`, `server.go:297-301`) admit the two causes or the lowered value.
- **Warrant.** An on-call reading (1) or (2) after a `stream_ttl` expiry starts a data-loss investigation where there is none.
- **Backing.** Prior-listed with no id: L1-22, L1-31, L1-32, L1-41 (the ledger's wave 4 "Points raised in passing" and `verification-optimization.md` section 7.3). A1d-S4 is the same line as (4).
- **Rebuttal.** Deliberate: the strings are log forms compared by `hack/skew.sh` (`:943`, `:948`) and pinned by tests (`ship/running_restore_test.go:169` and `:206`), and decision 93 words the same sentence; a reword changes the allow-list, the tests and the decision together, so it is not a documents fix.
- **Held.** Recommended: reword (1) and (2) to "may be missing: the relay lost them or forgot the stream", give (3) "stream sequences start at 1", say "in force" in (4), in one commit. Confidence medium. Runner-up: leave them, as the earlier records did. Owner's answer: open.

### A7-B3 "The module's line count by package" was promised and is in no document

Gap, info; skeptic **REFUTED** (`doc-skeptic-3/verdicts.md`). `build-prompt.md:226` is an item of "what to hand back at each stop", a message to the owner at the end of phase 7, not a promise to a reader of the repository; the baseline-table half of the item exists;
a count written now would go stale. No change. (The sweeper's own counts at `501588f`, by `wc -l`, are in its report if the owner wants them.)

### A7-B4 The harness inventory the audit README promises does not exist

Gap, info; skeptic **SPLIT** (`doc-skeptic-3/verdicts.md`). As filed, refuted: the inventory exists, as section 13 of [test-benchmark-hardening.md](test-benchmark-hardening.md). The README sentence that said it "joins them in a later wave" was stale. **Done:** `bdabade` has the audits
README name section 13 instead (reported, the commit message; **verified here** that `docs/audits/README.md` says "The harness inventory is section 13 of passes/test-benchmark-hardening.md").

**Looked at and not candidates** (the sweeper's observations): decisions 28, 29 and the `doc.go` files (prior-held: "Not changed (minor, stale history)"); the archive carries the README but not `docs/`; the repository has a remote although two documents said it did not (fixed in the release notes since); `OPTIONS *` is answered by `net/http`
(inferred, not run); two timing-sensitive test failures "seen once, not reproduced" in the ledger remain open (the section "Timing flakes seen in the client tests (W7)" below). *Update 2026-12-04: both were fixed by a margin (`fed7ef2`, `d72e5d8`; the last section's note).*

## The V series: tests that reach the path and assert its result

Ten candidates, all tests except V9. **Every one is a reading plus an empty search, not a failing run**: the sweeper ran no test and no mutant, and said the mutation of each is described, not run. All are non-semantic.

| Id | Documented behaviour | The gap and its mutation | What became of it |
|---|---|---|---|
| A7-V1 | `protocol.md:328`: a key not bound gets 401 and `Connection: close` | no test asserts the connection is closed after a 401 (grep for `resp.Close` and `"Connection"`); mutation: delete `server/http.go:433` | **Refuted** (audit session's note). **Verified here:** `TestUnenrolledKeysAreRefusedAlikeAndLoggedUnderABudget` (`server/auth_test.go:686`) ends, at `:743`, with `waitFor(... k.s.Stat().Conns <= 1)` under the comment "None of those connections is kept, though the clients kept theirs open", after 40 refusals sent on one client made with `k.http(stranger, true)` (the second argument is `h2`: an HTTP/2 client). The sweeper's grep did not look at connection counts. **Inferred, not run:** that the assertion fails if `http.go:433` is deleted (the sweeper's own rebuttal says `net/http` turns the header into a graceful shutdown over HTTP/2, which is the path this test uses); over HTTP/1.1 the header is still pinned by no test, so the refutation is of the claim as filed (no test asserts the connection is closed), not of a mutation |
| A7-V2 | `protocol.md:342`: pin writes at least five seconds apart | the test calls `learn` 50 times and clears `retryAt` by hand, so "five seconds" is nowhere in it; mutation: `client/identity.go:60` to 1 s | test added in `d860934`: `TestASaveOfPinsHoldsTheNextOffForFiveSeconds` [client], which reads `retryAt` from the identity and bounds the spacing between four and five seconds |
| A7-V3 | the user guide: a 30 s drain, a 2 s stop wait, a 2 s reload wait | the only drain test sets 200 ms and the other holds the request 100 ms; the two daemon constants are replaced by tests; mutation: `server/server.go:213` to 1 s | tests added in `d860934`: `TestTheDrainPeriodDefaultIsThirtySeconds` [server], `TestTheStopAndTheReloadWaitTwoSeconds` [quill-relayd]. The sweeper's side note, that the 400 a `header_timeout` writes is asserted only as "not a 2xx" (`server/http_test.go:620-622`), is **not addressed** by `d860934` (**verified here**: the commit does not touch that test). *Closed 2026-12-06: `TestAHeaderTimeoutAnswers400OnlyInARequestLineOrAHeaderName` [server] pins the guide's sentence case by case: a 400 when the timeout falls in the request line or a header name, a close with no answer when nothing was sent, in a header value or after a whole header line. The 400 is `net/http`'s; the test fails, all five cases, when the relay stops applying `header_timeout` (run).* |
| A7-V4 | the client's literals: 16 MiB buffer, 30 s request timeout, 10 s append wait, lease 30 s and 10 minutes at most, renewal not oftener than 100 ms, 262,144 records | every test names the constant itself; `grep` for the three `Default*` names in tests is empty; mutation: `client/reader.go:26` to `1 << 20` | test added in `d860934`: `TestTheDefaultsTheDocsStateAreTheClientsConstants` [client] |
| A7-V5 | one hour default life of an enrolment token (guide, protocol, SECURITY.md) | every `enrol issue` test names `-ttl` or redeems at once; mutation: `cmd/quill-relay/main.go:1139` to a minute | test added in `d860934`: `TestATokenIssuedWithoutATTLExpiresAnHourAfterIssue` [quill-relay], reading the listing's issue and expiry times |
| A7-V6 | `scope.md:158`: six key rotations a minute | the test compares with the constant `rotationsPerMinute`; mutation: that constant to 60 | `d860934` changes `server/enrol_test.go` to `granted != 6` with a comment (**verified here**) |
| A7-V7 | hourly progress line, a 5 s idle recheck, a 1 MiB batch | every test that depends on them overrides them; mutation: `ship/ship.go:158` to a minute | test added in `d860934`: `TestTheShippersDefaultsAreTheDocumentedFigures` [ship] |
| A7-V8 | `append`: a trailing CR is removed, a blank line is a record, a line of 4 MiB or more is refused | no test has a CR or a blank line (the long-line tests use 5 MiB); mutation: skip empty lines at `cmd/quill-relay/main.go:458` | CR and blank line: test added in `d860934`, `TestAppendStoresABlankLineAsAnEmptyRecordAndDropsTheCarriageReturns` [quill-relay] (input `"a\r\n\r\nb"`, three records). **The 4 MiB scanner boundary is not tried** (**verified here**: the new test has no long line, and the existing ones use 5 MiB): a line of 4 MiB minus one byte stored and one of 4 MiB refused remain unpinned. *Closed 2026-12-06: `TestAppendTakesALineJustUnder4MiBAndRefusesOneOf4MiB` [quill-relay], against a relay that takes 8 MiB bodies so that the refusal can only be the reader's; it fails with the reader's limit one byte higher and one byte lower (both run).* |
| A7-V9 | doc: a 64-hex principal name is refused by `enrol issue` and `enrol bind`, and no document says so | skeptic **CONFIRMED**, info (`doc-skeptic-3`): reproduced; precision: the refusal is for a name `ParseID` accepts, so write "64 hex digits that read as a key" | applied in `84698a8` (reported: the commit message); **verified here** that `docs/userguide.md:115` has the sentence in that form |
| A7-V10 | `examples/README.md`: three commands, and the consumer shows a gap "reported, not skipped" | the examples are compiled by the gate and run by no test; the sweeper built and ran all three against a built relay and they worked; mutation: not applicable | **Held, open**: no test runs the examples; not a ledger entry (the ledger's "Not attacked, not run" paragraph names V10). Cheapest alternative the sweeper named: say in the README that the examples are compile-checked only. **Not recorded:** whether the owner was asked. *Closed 2026-12-06: `TestTheExamplesRunAsTheREADMESays` [examples] builds the three programs and runs them as the README does, against a relay in its process: `producer` twice, `local` on the topic's directory, and `consumer` three times, the second across a gap the size cap made (it must print "records 11 to 1010 are gone"), each ended by an interrupt. It fails when the consumer skips the gap silently and when it commits one record short (both run).* |

**Whether the `d860934` tests were themselves tested:** the commit message says the figures were "asserted only against their own constants or not at all" and that the tests pin the documents' literals; it records no run of a mutant, and no fix-skeptic outcome for it is among the sources. **Not recorded.** Each of the eight tests
is therefore, as far as this record can say, a reading of the document's figure written into a test, whose power to fail on the mutation the sweeper named was not shown.

**Weak spots the sweeper left open** (its own list): the 46 MET rows that rest on the ledger's test names (`[L]`) could hide a test that asserts less than its name (it asked for a second reader to sample ten; *read, all 46, on 2026-12-06: [a7-second-reader.md](a7-second-reader.md)*); whether `TestStatusTableRowByRow` and its family cover every row of the guide's refusal table with its `Retry-After` is shown by grep, not read;
`quill-ship`'s options were not checked against their tests beyond the ledger's names.

## The O series: operable and handed closed

The sweeper's question: can an operator with only the released archives and the repository's documents operate this? **Result** (reported): install path ran end to end on loopback; the upgrade `-check` refusals, signals and exit statuses ran; 23 stage 1 fixes read in the code, all hold; release hygiene (LICENSE diffed against the canonical text, THIRD-PARTY-NOTICES byte-identical in the archive and
as an asset, SECURITY.md and CONTRIBUTING.md statement by statement, labels, three active rulesets with no bypass actor, repository settings) true as written; a heuristic name, host, address, path and e-mail screen over 331 tracked files and 403 commits found no IPv4 literal other than loopback and documentation ranges, no home path, no host name with a public TLD (the one non-placeholder e-mail is the repository's single noreply identity; 4 `noreply@` attribution trailers and 33 `Signed-off-by` are A4-7, prior-held). The screen is a heuristic: **only the owner can run the owner's list of names.**

Figures that must be the relay's own measurement (a table of nine in the report): seven sourced; **two were not**: the "about 1.7 GiB of heap with 256 large reads in flight" (a pre-fix reproduction in an in-process harness) and "against 1.07 GiB live" (the sweeper found no source; the skeptic found one, below).

| Id | Lens (class, severity) | Skeptic | What it was and what was done |
|---|---|---|---|
| A7-O1 | doc, medium | **SPLIT**, low (`doc-skeptic-1`) | no path from a release archive to a running relay. Skeptic: the user guide's commands use bare names, so only the introduction (the from-source tutorial) uses `../bin/`; nobody promised an install section. Real part: the archive's README links to `docs/` that the archive lacks. Fixed in `bdabade` (README: what an archive holds, how to verify it, where the documents are) |
| A7-O2 | doc, low-medium | **CONFIRMED**, low (`doc-skeptic-3`) | no service guidance, and `quill-relayd` has no `version` verb (its version is `version=` on the `serving` line). Doc part: `84698a8` (supervisor and stop timeout, the version's place). **Code part held** (ledger A7-O2, a `quill-relayd version` verb: recommended no) |
| A7-O3 | doc, medium | **SPLIT**, low, "mostly a suggestion; the stated scenario is refuted" (`doc-skeptic-1`) | no upgrade order. Skeptic refuted the rotation-in-flight scenario (the A6-17 gap is fixed in `6a24ac0`). Done: `84698a8` adds the upgrade-order statement with the evidence it rests on (**verified here**: `docs/userguide.md:590`) |
| A7-O4 | doc, medium | **SPLIT**, low (`doc-skeptic-2`) | sizing has no disk-per-record, checkpoint or cap rule. Holds: no operator document gives them; quill's own cap rule (`MaxBytes + SegmentBytes + MaxBufferBytes + max(MaxBatchBytes, MaxPayloadBytes + 34)`) is not repeated, so `max_bytes` is not a ceiling on what a topic writes; the skeptic measured 42 bytes for a 4-byte payload and a 2-character principal and 203 for a five-stream checkpoint (28 + 5 x 35). **The lens's arithmetic was wrong:** 30,000 records of 256 bytes an hour is 27.6 GB of payload, not "about 0.8 GB". Done: `84698a8` (the stored size of a record and a checkpoint, the cap rule and a worked example). The table's memory in the process is **not measured**. *Measured 2026-12-06: `BenchmarkTableBytesPerStream` [internal/streams], 64 principals of 1,024 streams, five runs each, the same to the byte: 165.5 bytes a stream when a principal's streams share its name, 181.5 when each holds its own (a name of 16 bytes), and 256 more with all 16 gaps recorded (421.5 and 437.5); macOS arm64, go1.27.4. The arithmetic agrees: a `wire.Stream` is 120 bytes in a 128-byte allocation, the rest is the map slot, and 16 gaps are 16 x 16 bytes. The user guide's sizing gives the figure.* |
| A7-O5 | hygiene, low-medium | **SPLIT**, low (`doc-skeptic-2`) | two Sizing figures borrowed or unsourced. **The lens was wrong that 1.07 GiB has no source:** decision 90 and the L2 record give 1,442 MiB live before and 1,048 MiB after the fix, measured by a fix-skeptic on macOS arm64. The lens was right that "about 1.7 GiB of heap" is a pre-fix figure (1,704 MiB after the wake in the F48 reproduction; decision 90 gives 2.7 GiB live before), so the sentence pairs a pre-fix heap with a post-fix live number. The lock-hold figures (0.14 us a record, 9 ms at 65,536) are the relay's own, measured on a shared Mac, only missing from the baselines file. Done: `84698a8` ("the recorded live heap figure in place of a mixed one"); the README's stale line on the relay-host run in `bdabade` |
| A7-O6 | doc, low-medium | **REFUTED** as a gap of substance, two small residues (`doc-skeptic-1`) | no statement of what healthy looks like. The guide says per attribute what is a fault; a "Healthy" paragraph is a nice-to-have nobody promised. Residues: the dump's `dedup_incomplete` and `resets`, and that `limits=` prints Go field names: added in `84698a8` |
| A7-O7 | doc, medium | **SPLIT**, low, mostly a suggestion (`doc-skeptic-2`) | refusals and log lines with no meaning or action (404, 429 `principal_busy`, 500; the handler-panic, checkpoint-ignored, dedup-incomplete and reopening lines). Done: `84698a8` ("the 404 remedy and three unnamed log lines") |
| A7-O8 | doc, medium; optional code, semantic | **SPLIT** (`doc-skeptic-3`): the runbook gap **CONFIRMED**, low-medium; "producers retry silently" **prior-refuted**, info | no procedure for a lost or compromised relay key. Skeptic ran it: with a new key in place, `stat` fails at once naming the pin, `append` prints nothing for 30 s (the lens said over two minutes; not re-run) and then "may or may not be stored: context canceled"; **`quill-ship` does not retry silently** (it Warns, at most once a minute). The cause is read: the retry branch records `p.answer` only for a `StatusError` or an unknown version, and the pin error is neither. A1 round 4 section D1 refuted the same point at info. Doc part: `84698a8` (the runbook, "If the relay's key is lost or compromised", `docs/userguide.md:974`); its step 3 was wrong (`enrol revoke NAME` removes every key of the principal) and was corrected in `4a6cb10`. **Code part held** (ledger A7-O8: surface the pin mismatch in the producer's final error; recommended yes, optional) |
| A7-O9 | doc, medium | **SPLIT**, low (`doc-skeptic-2`) | no procedure for taking a backup, and the files outside the root are not listed (the relay key, the access file, the configuration). Done: `84698a8` ("what a backup must copy"). Not tried by the skeptic: a copy of a live root (one attempt did not overlap writes) |
| A7-O10 | doc, low | **SPLIT**, low (`doc-skeptic-1`) | clock assumptions in no operator document. The lens's scenario (a host a day ahead expires fresh tokens) is false; a narrow residue stands. Done: `84698a8` ("the clock limit of decision 89"; **verified here**: `docs/userguide.md:838-840`) |

**What was applied where.** The documents parts of the O series are in `84698a8` (`docs/userguide.md`, 127 insertions), `bdabade` (README), `d9f6c78` (protocol) and `12ecafc` (two Go doc comments); the docs skeptic then found 21 faults in those five commits and `4a6cb10` corrected them (see [a1-diff-scoped.md](a1-diff-scoped.md)). The audit session's note says the documents parts of A7-O8 and A7-O2 were applied in `5f9a192`;
**git does not agree** (`git show --stat 5f9a192`: it changes the ledger and `docs/userguide.md` by 11 lines for `quill-ship run` and `tail -consumer`, the W5 items), and `84698a8` carries the runbook and the supervisor text. This record follows git.

**Severities, lens against skeptic.** The ledger's table keeps the lens's severity for A7-O8 ("medium") and A7-O2 ("low-medium"); the skeptic's are low-medium and low. Both are given here.

**Not checked by the operable sweeper:** `go test`, `govulncheck` and the container smoke test of the Linux binaries (Y-175); the owner's list of names; the enrol 503 and 429 paths, the `drain expired` path, `quill-ship reset` and exit 3, `-json` printing, the consumer example (not forced); nothing was run on the remote hosts or in a container, and no listener was opened on a non-loopback address. 106 rows are off its axis.

## Fixes and their fix-skeptic outcomes

| Commit | What | Finding | Outcome |
|---|---|---|---|
| `a8acf15` | `ship`: `takeBack` Warns with `from` and `to` when the edge log deleted records the relay lacks before they were shipped again; the `Stat.Gaps` comment says the range is not counted; the existing restore test asserts the line | A1d-C1 (lens A1d, W7) | **FIXED-VERIFIED** (reported, audit session's note; the verdict file is not among the sources) |
| `0b6bb78` | `build/quill-relay` runs `go mod verify` and exits 1 naming the module cache when it does not match `go.sum`; `TestReleaseRefusesAModuleCacheThatDoesNotMatchGoSum` | A1d-C3 (lens A1d, W7) | **FIXED-VERIFIED** (reported, audit session's note) |
| `4e7a365` | `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease`: the lease is 9 s, not 900 ms, and the wait ends on the second request, not after a sleep of one lease (**verified here**, `git show 4e7a365`) | a timing flake, see the last section | **FIXED-VERIFIED** (reported, audit session's note), on the margin argument, not on a reproduction: see the last section |
| `d860934` | seven new tests and one assertion changed (V2 to V8) | A7-V2 to V8 | not recorded |

`a8acf15` and `0b6bb78` change shipped code and shipped build tooling on `w7-audit`; `v0.2.0` is unchanged and a release with them would be `v0.2.1` or later. Nothing here says anything is pushed or released.

## Held for the owner

Ledger: [decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md), "Wave 5 (W7: the diff-scoped A1 read and the A7 gap audit), held items, 2026-12-03". All answers are **open**. *Update 2026-12-04: the owner answered all three (A7-B2 applied in `667b267`, A7-O8 in `e17b3b0`, A7-O2 no change); the ledger entries say how.*

| Ledger id | Recommended |
|---|---|
| A7-B2 | reword (1), (2) and (4) with the allow-list, the tests and decision 93 in one change; give (3) a message |
| A7-O8 (code) | optional: surface the pin mismatch in the producer's final error |
| A7-O2 (code) | no: the `serving` line carries `version=`, now documented |

**Open and not in the ledger:** A7-V10 (the examples are run by no test); the 4 MiB boundary of A7-V8; the `header_timeout` 400 assertion of A7-V3's side note; the table's memory in the process (A7-O4, not measured); the 46 MET rows that rest on a test name only. The two timing flakes below. *Update 2026-12-06: the flakes were fixed on 2026-12-04, and A7-V10, the 4 MiB boundary, the `header_timeout` 400 and A7-O4's memory are closed (their rows above). The 46 MET rows that rest on a test name alone are still open: the sweeper asked for a second reader to read ten of them against their tests; that has not been done.* *Later on 2026-12-06: a second reader read all 46 against their tests with planted bugs (16 MET, 28 WEAK, 1 UNMET, 1 not testable as cited), and each is now closed, by a new test where no test caught a planted bug and by the catching test cited where one did; see [a7-second-reader.md](a7-second-reader.md).*

## What was not covered, and what was not run

- No `go test`, `hack/gate.sh`, `hack/skew.sh`, fuzz target, live tier, `govulncheck` or container run by any sweeper (the rule of the pass).
- The skeptics' mutation checks of V1 to V8 and V10 were not run when the ledger was written; whether any ran since is **not recorded** beyond V1.
- The yardstick's commit-message grep (126 hits) was counted and not read; no sweeper's report says it read them.
- The sweepers read the tag `501588f`; the documents commits after it (`9479394` to `4a6cb10`) were not audited by them, except that the docs skeptic re-read five of them.
- Whether the O-series skeptics tested the applied text of `84698a8` against the behaviour: the docs skeptic did, for the claims it names (21 faults, corrected); the lost-key steps were not run again after `4a6cb10`.

## Where the sources disagree

- The brief's "doc parts applied in `5f9a192`" against git: `84698a8`, `bdabade` and `d9f6c78` (above).
- The sweeper's severity for A7-O8 and A7-O2 against the skeptic's (above); the ledger keeps the sweeper's.
- A7-O5: the lens said 1.07 GiB has no source; the skeptic found decision 90. A7-O4: the lens's 0.8 GB an hour is 27.6 GB by the skeptic's arithmetic (**verified here**: 30,000 x 256 x 3,600 = 27,648,000,000).
- The prompt names the output `gap-audit.md`; the audit session's note names `a7-gap-audit.md`; this is the second.

## Timing flakes seen in the client tests (W7)

Three client tests were seen to fail under repetition or load while this wave's commits were tested. **Only the first was changed. Its failure was reproduced (1 in 50 under `-race`, 1 in 50 under `GOMAXPROCS=1`, at `501588f`), but the fix was not measured again over 50 runs under those conditions: it rests on the margin argument and on the test failing when either half of the fix is removed.** The counts below are those of the audit session's note (the audit session); **the run logs, the machine, the load and the dates of those 50-run batches are not among the sources and are not recorded.**
No other number is added here.

| Test | Seen | State |
|---|---|---|
| `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease` [client, `client/consumerrenew_test.go`] | the commit message of `4e7a365` says "one run in fifty failed under load"; **the original flake was reproduced under stress and not in plain runs:** at `501588f`, `go test -count=50` of this test failed once in 50 under `-race` (0.99 s) and once in 50 under `GOMAXPROCS=1` (0.92 s) (verified by the completeness critic from the stress run's log, kept in the audit session's scratch directory, not in the repository), and 0 times in 50 plain runs (the audit session's note) | **fixed by a margin, `4e7a365`** |
| `TestStreamAppendShrinksTheBatchWhenARequestTimesOut` [client, `client/slowlink_test.go:76`] | failed 2 of 50 runs under `-race` (brief) | **unfixed; open**; *fixed by a margin 2026-12-04*, `fed7ef2` |
| `TestReadRefusesMoreRecordsThanAskedFor` [client, `client/readlimit_test.go:57`] | "asked for limit=, want 262144", once in 50 runs (brief); **cause not found** | **unfixed; open**; *fixed by a margin 2026-12-04*, `d72e5d8` |

### `TestARenewalOnADeadConnectionIsRetriedOnANewOneWithinTheLease` (fixed, `4e7a365`)

- **What the test is for.** A lease renewal that went into a dead connection is retried on a new one inside the lease (A5-7's recovery, kept by L2-75's lease lane). The test kills the connection (a black hole), then requires the relay to hear a second lease request by the end of the lease.
- **The two accounts of the flake disagree, and this record does not choose.** The commit message says one run in fifty failed under load; the audit session's note says 50 plain runs before the fix did not reproduce it. Both can be true (a loaded run is not a plain run), but **no run that failed is recorded**, so the original failure's text and rate are **not recorded**.
- **The argument the fix rests on (verified here by reading the commit and the test).** With `ttl = 900 ms` the second request is made at two thirds of the lease, leaving about 300 ms to dial a new connection in; a loaded machine can take longer than that, and then the test loses a race that the lease is not meant to be. The fix sets the lease to 9 s, so that third of it is 3 s, and replaces `time.Sleep(ttl)` with a wait that ends on the second request or at the end of the lease, polling every 10 ms. **This is a margin argument.** It was not shown that the old margin is what failed.
- **What the commit says was checked** (reported, its message): the test still fails without the connection close and without the third-of-lease bound, "both checked by reverting each". Runs after the fix: **not recorded** (the fix-skeptic's outcome is reported as FIXED-VERIFIED in the audit session's note; its runs are not among the sources).
- **A tension the owner should see** (inferred, from the audit prompt's section 4): the rule is "a known flake is a finding for L1 and L2, never skipped, and no timeout is lengthened to hide it". The fix lengthens a lease constant in a test from 900 ms to 9 s and changes a fixed wait to a bounded poll. That is not a product timeout, and the test's own assertion (a second request inside the lease) is unchanged, so it is arguably not "hiding"; but it is a lengthening, and it was not made on a reproduction.
- **A cost:** the test now takes up to 9 s where it took 0.9 s (inferred from the constants, not timed).

### `TestStreamAppendShrinksTheBatchWhenARequestTimesOut` (unfixed)

- **Where it fails.** `client/slowlink_test.go:75` is the line `if _, err := st.Append(ctx, 65, streamRecords(65, 32)); err != nil || len(retries) != 2` and the `Fatalf` at `:76` reads "the next Append: %v after %d retries in all" (**verified here**, reading the file). So a failure at that line is a call after the batch has shrunk that either errored or caused a retry count other than two. The failing run's message is **not recorded**; this is inferred from the line number alone.
- **Not one of the two known flakes** of the audit prompt, section 4 (`server.TestReadBounds`, `client.TestStreamAppend`): it is a different test in the same package that tests the same slow-link recovery.
- **State.** Unfixed and not a ledger entry. Cause: not recorded.

### `TestReadRefusesMoreRecordsThanAskedFor` (unfixed)

- **Where it fails.** `client/readlimit_test.go:57` is the assertion `t.Errorf("%s: asked for limit=%v, want %s", ...)` (**verified here**). The recorded message ends "asked for limit=, want 262144": one of the three table cases that expect `maxAnswerRecords` (262,144) saw an empty value.
- **A hint, inferred and unproven:** the scripted relay stores `r.URL.Query().Get("limit")` for every request that is not `/head`, and a value never stored would print as `<nil>`, not as an empty string; so an empty value means a request without a `limit` parameter reached the scripted relay since the previous case. Which request, and why, **was not found**.
- **State.** Unfixed. Cause not found. Not a ledger entry.

### What the owner has to decide

Both unfixed tests are, under the rule of the audit prompt's section 4 (in the spirit of decision 84), **red when they fail in a gate**, because neither is on the list of named known flakes, and the rule says a known flake is a finding, never skipped, with no timeout lengthened. The owner's choices (this record recommends none: the sources give no rate on the unmodified tree, so no comparison against a baseline can be made):

1. Treat them as findings for L1 or L2 style work: run each alone 50 times at the commit and at `v0.1.5`, interleaved, on one host, per the rule, and then either find the cause or add them to the known list with the rates.
2. Accept the margin fix of `4e7a365` as the answer for the renewal test, knowing it rests on the margin argument, or ask for a reproduction first.

**Not done:** the 50-run comparison against `v0.1.5` for any of the three tests; any run on Linux; the cause of either unfixed failure.

*Update 2026-12-04: the owner chose to fix by margin (ledger entry W7-X1, "Owner's answer"). The renewal test passed 50 of 50 under `-race` and 50 of 50 under `-race` with `GOMAXPROCS=1` at `7edd426`; the slow-link test and the read-limit test were changed (`fed7ef2`, `d72e5d8`), each with a before-and-after count under injected stalls or a stray request in the ledger entry. The comparison against `v0.1.5` was not run.*
