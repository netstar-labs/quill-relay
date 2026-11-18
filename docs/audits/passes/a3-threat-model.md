# A3 threat model and six lenses: the pass record (wave W2)

*A point-in-time record. The model and the six lenses examined the tree at `b171f8f` (`main`, after wave W1 and the owner's answers;
`v0.1.5-60`). Six fixes then landed on `main`, one commit each, and this record describes HEAD `0ae637f` (`v0.1.5-78`), the tree the gate
ran on. The commit that adds this record and [../reference/threat-model.md](../reference/threat-model.md) changes only `docs/audits/`.
The reference holds the model (assets, adversaries, boundaries with the line that enforces each, and what each lens found clean); this
file holds every candidate with its verdict, severity, attack scenario, reproduction, disposition, fix-skeptic outcome and commit, the
held items, the coverage statement, the gate and what in the audit prompt did not fit. Earlier records:
[a1-round4/a1-round4-findings.md](a1-round4/a1-round4-findings.md), [a6-format-compatibility.md](a6-format-compatibility.md) (the form this
follows) and the owner's answers in [../decisions/stage2-owner-decisions.md](../decisions/stage2-owner-decisions.md). Wave W3 has not
started.*

Update 2026-11-18: the owner answered the nine held items of this pass (A3-1, A3-4, A3-5, A3-6, A3-7, A3-8, A3-12, A3-13 and A3-16) on 2026-11-18, taking the recommendations. All nine were applied, one commit each, and every fix-skeptic outcome is FIXED-VERIFIED (reported by the driving session). Four more items that the fixes of this pass raised in passing (A3-18, A3-19, A3-20 and A3-21) were fixed with them. The applied fixes, the commits, the fix-skeptics' outcomes and anything still open are in the ledger, ../decisions/stage2-owner-decisions.md. The tables below are as of the audit and are not revised; where a record says that a held item is not applied, it is no longer so. One statement of this record is corrected in place: the fuzz target count in section 8.

Labels: **verified** (run, or the exact lines read, by the party named), **reported** (a lens, a skeptic, an arbiter, a fix writer or a
document says it; the source is named), **inferred** (constructed; the basis is given). Unless a claim says otherwise it is *reported* from
the party that produced it. Findings carry the verdicts of their skeptics (CONFIRMED, PLAUSIBLE, REFUTED); the default verdict is refuted.
What the writer of this record checked is in section 10. A `file:line` is as read at HEAD unless it says `(b171f8f)`: the data cited the
tree at `b171f8f`, and every line in a file that the fixes or the A6 commits changed was moved by a script over `git diff b171f8f HEAD`. For
a finding that was fixed, the lines of the defect no longer say what they said, so those are cited at `b171f8f` and the fix is described by
the names that are at HEAD. Finding ids are cited as text.

## 1. Summary

**17 items: 15 new, 2 classed prior by triage. All 15 new items are CONFIRMED. 6 fixed, 9 held for the owner, 2 prior-classed with no
disposition.** No item sets a protected decision (2, 3, 12, 18, 19, 25, 27) as the thing the evidence is against (reported: the data sets
none). The data holds no item in which a peer with no enrolled key reads, writes or authenticates; the strangers' items are denial and log
items (A3-1, A3-3, A3-17). The highest final severity is medium, on one item (A3-4). The data does not give the number of raw candidates before
triage; it names three pairs that triage merged (A3-1, A3-5, A3-12), and says A3-3 and A3-17 overlap (kept apart).

| Disposition | Items | Ids |
|---|---:|---|
| Fixed (FIXED-VERIFIED by the fix-skeptic) | 6 | A3-2, A3-3, A3-10, A3-11, A3-15, A3-17 |
| Held for the owner | 9 | A3-1, A3-4, A3-5, A3-6, A3-7, A3-8, A3-12, A3-13, A3-16 |
| Prior-refuted (not re-litigated) | 1 | A3-9 (F33) |
| Prior-deliberate (not re-litigated) | 1 | A3-14 (S8) |

| Final severity | Items | Ids; filed severity where it differs |
|---|---:|---|
| medium | 1 | A3-4 (filed high) |
| low | 13 | A3-1 (filed medium), A3-2, A3-3, A3-5 (filed medium), A3-6 (filed medium), A3-7, A3-8 (filed medium), A3-11, A3-12 (filed medium), A3-13 (filed medium), A3-15, A3-16, A3-17 |
| info | 1 | A3-10 (filed low) |
| not rated | 2 | A3-9 and A3-14 are prior-classed; both were filed low |

| Kind | Items |
|---|---:|
| security | 5 new (A3-1, A3-4, A3-5, A3-12, A3-13) and A3-9 (prior) |
| degradation | 4 (A3-6, A3-7, A3-15, A3-17) |
| doc | 3 (A3-2, A3-8, A3-10) |
| gap | 1 new (A3-3) and A3-14 (prior) |
| bug | 1 (A3-11) |
| hygiene | 1 (A3-16) |

Counts are from a tally over the ledger of section 3.

Reading the numbers:

- **A3-4 is the one item to read first.** A principal with a `consume` grant matching a consumer's name, and no `protect` grant, can remove
  that consumer with `DELETE`, including one the operator declared in `protected_consumers`. Protection ends with the consumer. It was
  reproduced by the REPRODUCE skeptic and the arbiter. The arbiter's text and the workflow's severity field do not agree (section 4, A3-4).
- **Four items are about one stranger or one principal using a resource that others share** (A3-1, A3-5, A3-6, A3-7); **two are the client-side
  mirror, a pinned relay making the client spend memory, disk or log** (A3-13, A3-15). None loses an acknowledged record. Only A3-15 was fixed;
  A3-1, A3-5, A3-6, A3-7 and A3-13 are held because the fix, as far as the data says, changes a limit, a status, a default or a header.
- **The oracle question the audit prompt asks first came out clean** (reference section 6): an unenrolled key and an enrolled key whose private
  half the peer lacks cannot be told apart in the handshake (1500 of 1500, the same alert, the same timing), and every enrolment refusal is
  byte-identical.
- **A3-12, A3-13 and A3-15 are a pinned relay acting on the client; A3-14 is classed prior.** The hostile-relay lens separated what is inherent
  to trusting the relay (S1 to S4 in the reference), but the data does not separate what a stolen relay key adds beyond what the relay already
  controls, as lead 8 of the model asked.
- All 6 fixes are FIXED-VERIFIED. Two carry residuals the fix-skeptic named and that stand at HEAD (A3-3: a stranger can still hide among many
  sources; A3-15: three places still say every gap is logged at Error, which the writer of this record confirmed at HEAD, sections 4 and 5).
- The gate on HEAD `0ae637f` was green on its first run (section 7). It was **not** run at `b171f8f`, and the data holds no Linux run.

## 2. How the pass ran

All of this is **reported** from the workflow's data; the writer of this record did not run any of it.

1. **The model.** One read-only step drew the assets, adversaries, trust boundaries and 14 leads from the code and the three design
   documents. Nothing was executed. The result is [../reference/threat-model.md](../reference/threat-model.md).
2. **Six lenses**, each against a relay or client built from a scratch copy of `b171f8f`: A3-stranger, A3-principal-a (isolation and access),
   A3-principal-b (resource abuse), A3-relay-host, A3-hostile-relay and A3-records-as-input. All six returned. The audit prompt names one
   `A3-principal` lens; the run used two, and the data does not say why.
3. **Triage** classed each candidate as new, prior-refuted or prior-deliberate, merged duplicates (the `also` tags below) and set a severity.
4. **Skeptics.** Each new item had two (REFUTE and REPRODUCE for code; REFUTE and DOC where the claim was about a document or a guarantee).
   Where they split, an arbiter decided: A3-3, A3-4 and A3-17.
5. **Fix writers and fix-skeptics.** Six items were fixed on branches and merged one commit each. Each fix was attacked with five checks: the
   regression test fails without the fix; the root cause and its sibling routes; behaviour is preserved (the gate, and `go doc`); the diff
   adds no new gap; the path is reachable from a real request.

## 3. The ledger

One row per item, in id order. Final severity is the workflow's field; a prior-classed item has none. Verdict is the skeptics' (the arbiter's
where there was one). Commit is the fix commit on `main`; where there is none, the cell says why. Titles are the triage titles, verbatim.

| Id | Kind | Filed | Final | Class | Verdict | Disposition | Commit | Title |
|---|---|---|---|---|---|---|---|---|
| A3-1 | security | medium | low | new | CONFIRMED | held | - | All strangers share one 8-slot request bucket on /v1/enrol, so two addresses and 8 attempts a minute block enrolment |
| A3-2 | doc | low | low | new | CONFIRMED | fixed | `3b0fe60` | protocol.md describes the concurrency slots as a client's own and does not list 429 principal_busy among the answers of /v1/enrol |
| A3-3 | gap | low | low | new | CONFIRMED (arbiter) | fixed | `5d9282c` | A stranger's refusals leave no source address in the relay's log at the default level, and an unbudgeted flood at debug |
| A3-4 | security | high | medium | new | CONFIRMED (arbiter) | held | - | DELETE on a consumer clears its protection without the protect grant, and retention then deletes the records it held |
| A3-5 | security | medium | low | new | CONFIRMED | held | - | One principal with a consume prefix can exhaust the topic-wide consumer-name bound, permanently, for every other principal |
| A3-6 | degradation | medium | low | new | CONFIRMED | held | - | One principal's tiny-record appends hold a topic's lock for ~0.2-0.4 s each, so every other principal on that topic waits seconds |
| A3-7 | degradation | low | low | new | CONFIRMED | held | - | Each live consumer lease holds a file descriptor that the connection limit does not budget |
| A3-8 | doc | medium | low | new | CONFIRMED | held | - | A restore of the root brings back revoked keys and spent one-time tokens, and the guide does not say so |
| A3-9 | security | low | - | prior-refuted (F33) | - | no disposition in the data | - | The state directory, the bindings file and the topic logs get no mode check, so the key-file and access-file strictness stops at the identity map and the data |
| A3-10 | doc | low | info | new | CONFIRMED | fixed | `0ae637f` | The guide offers local direct reading of a topic without saying that the access file does not apply to it or that file modes are the only barrier |
| A3-11 | bug | low | low | new | CONFIRMED | fixed | `1ffa28f` | A key file or access file that is a FIFO (or any path whose open blocks) stops `-check` and, on SIGHUP, keeps the first SIGTERM from stopping the daemon |
| A3-12 | security | medium | low | new | CONFIRMED | held | - | quill-relay CLI prints relay-supplied strings to the terminal unescaped |
| A3-13 | security | medium | low | new | CONFIRMED | held | - | A read answer is decoded into memory with no check against the limit asked for: 9 MiB on the wire became about 1.6 GiB of client heap |
| A3-14 | gap | low | - | prior-deliberate (S8) | - | no disposition in the data | - | A key that was pinned and has been retired can rewrite the client's pins, so a stolen relay key outlives the rotation |
| A3-15 | degradation | low | low | new | CONFIRMED | fixed | `e1957b5` | A relay can make the client do an fsync'd key-file rewrite per answer, and log one Error line per acknowledgement |
| A3-16 | hygiene | low | low | new | CONFIRMED | held | - | Text-mode record printer still emits some invisible printable characters (variation selectors, Hangul filler, braille blank, combining stacks) |
| A3-17 | degradation | low | low | new | CONFIRMED (arbiter) | fixed | `53632c7` | A stranger's malformed client certificate makes the relay write one unbudgeted log line of about twice the certificate's size (about 120 KB), at debug level only |

## 4. The candidates

Each entry gives the claim, the reproduction as the lens and the skeptics ran it, the attack scenario, the skeptics' and arbiter's
reasoning, and what happened. A figure or a quoted output is the party's own; where two parties measured the same thing both are given.
"Triage note" is the note triage attached to the item; "nearest prior" is the earlier record it was compared with.

### A3-1 All strangers share one 8-slot request bucket on /v1/enrol

Kind security; filed medium, final **low**; new; CONFIRMED; **held**. Found by A3-stranger (candidate 0) and A3-relay-host (candidate 4),
merged by triage as the same defect. Nearest prior: F30 (the 12-address fill of the 60-a-minute enrolment budget, refuted; decision 71);
the round 4 notes on the shared empty-principal slot bucket (read, not reproduced, not filed). Triage note: a variant of F30 with a different
cost, so new; the fix is likely semantic (status or limit semantics).

**Claim.** Every request that reaches `POST /v1/enrol` without a bound key is counted under the principal name `""` in the request-slot
table. The default per-principal bound is 8, so 8 stalled enrolment requests from any strangers make every other enrolment attempt,
including a real client's, answer 429 `principal_busy`. This happens inside the documented enrolment budgets (5 per address, 60 in all per
minute).

**Code (verified by the lens and both skeptics, by read).** `server/http.go:367-369` calls the route with principal `""` for the enrolment
exception. `server/http.go:534` takes a slot for that principal before `handleEnrol` runs. `server/http.go:74` is
`DefaultPerPrincipal = 8`. `server/enrol.go:115` counts the
attempt and `server/enrol.go:123` reads the body (4096-byte cap), so a request that sends headers and withholds the body keeps its slot.
`server/serve.go:125` is the only bound on that hold: the 20-second authentication timeout.

**Reproduction (reported).**
- *Lens (A3-stranger).* A relay built from the scratch copy, default limits, dual-stack listener so IPv4 and IPv6 count as two sources: 4
  stalled enrolment POSTs from each of 2 sources (8 attempts, under 5 per address and 60 in all); 1.5 s later a legitimate enrolment with a
  fresh valid token from the same IPv4 source got `429 {"code":"principal_busy","message":"more than 8 requests in flight for this
  principal"}`. The stalled connections were all closed by the relay at 20 s. The real CLI gave `quill-relay enrol: relay: 429
  principal_busy: ...`, non-zero exit, no retry. Rival check: with only the per-principal bound lifted for `""` in a scratch copy, the same hold
  left the legitimate enrolment 200 OK, so the slot bucket is the cause and not the attempt budget or the connection limits. The refused token
  is not burnt.
- *Lens (A3-relay-host), the same mechanism.* 24 concurrent redemptions with 12 issues and 6 binds: 15 of the 24 redemptions were refused 429.
  Every request on `/v1/enrol` runs under `""`, so all enrolments share one bucket; the ninth concurrent enrolment gets 429 `principal_busy`
  with no `Retry-After`, and `client.Enrol` treats any 4xx as a refusal, removes the key file and returns the error (`client/identity.go:209-214`).
- *REFUTE skeptic.* Ran a test on a scratch copy with only the enrolment attempt budgets lifted: 8 TLS connections with throwaway keys each
  sent `POST /v1/enrol` with `Content-Length: 64` and no body; `client.Enrol` with a fresh valid token returned `relay: 429 principal_busy:
  more than 8 requests in flight for this principal`; after the 8 connections closed the same call succeeded. That test used one address, so
  the "two addresses within 5 per address" part is arithmetic, not run.
- *REPRODUCE skeptic.* A separate scratch build, dual-stack, default limits. Raw HTTP: 4 stalled connections from each of two addresses; 1.5 s
  later a fresh connection got `429 principal_busy`; all 8 held connections were closed at exactly 20.00 s; the relay's own log recorded only
  `level=WARN msg="request refused" principal="" kind=principal_busy held_back=0 status=429 cause=<nil>` with no address. The real CLI with a
  valid token, exit 1, the same message byte for byte. The same token was redeemed once the holds were released. Boundary: with exactly 7 held
  connections a fresh token redeemed (`enrolled as edge-07`); with 8 it did not, which isolates the per-principal bound and rules out the
  per-address (5), total (60) and connection (128) bounds. `protocol.md` item 4's "holds one of its own slots" is false for principal `""`.

**Scenario.** A stranger with a few source addresses (one IPv6 /48 gives 65,536 /64 sources, each counted separately) waits until the
operator has issued an enrolment token for a new edge host (one hour). From each of 5 addresses it sends `POST /v1/enrol` with
`Content-Length: 64` and no body, 5 per address per minute, renewing every 20 s; each holds one of the 8 slots. The edge host's `quill-relay
enrol` gets 429 `principal_busy` every time and exits; the relay's log shows at most one `principal="" kind=principal_busy` line a minute and
no address (A3-3, now fixed). The host stays un-enrolled as long as the stranger keeps it up, at about 25 handshakes a minute.

**Skeptics.** REFUTE: CONFIRMED, severity low (it could not refute the mechanism; the impact is narrow: only enrolment, a hold bounded at 20 s,
about 5 addresses for a sustained denial, the token not burnt, decision 71 already accepts that strangers can exhaust the 60-a-minute budget,
no data harmed). REPRODUCE: CONFIRMED, severity medium. The final severity, low, is the workflow's; no arbiter ruled and the data does not
give its reasoning.

**Disposition: held.** The data names no fix. What it gives: the cause is the shared `""` bucket (the rival check above), and triage says the fix is
likely a status or limit change. The documentation half is A3-2 and is fixed.

### A3-2 protocol.md describes the slots as a client's own and does not list 429 principal_busy for /v1/enrol

Kind doc; low; new; CONFIRMED; **fixed `3b0fe60`**. Nearest prior: A1-41 and A1-48 (round 4; fixed edits to the statuses and the order of
checks in `protocol.md`). Triage note: the documentation half of A3-1; a doc defect whatever is done to the code.

**Claim.** At `b171f8f` `docs/protocol.md` said (item 4 of "The order of checks", lines 573-574 there) that a client that sends its body slowly
"holds one of its own slots", and listed 403, 429 `rate_limited` and 503 `busy` for `POST /v1/enrol` (lines 352-372 there). In the code
the slot of a caller with no principal belongs to all such callers together and the route can answer 429 `principal_busy`.

**Skeptics.** REFUTE: CONFIRMED, low. DOC: CONFIRMED, low. Both verified the code by read (the slots are taken at `server/http.go:534` before
`handleEnrol`; the 429 is immediate and carries no `Retry-After`) and both softened the claim: the general status table already had a
`principal_busy` row (so a client that follows it is not left with an unknown status), and the shipped CLI's retry policy was not traced.

**Fix (reported; the commit changes `docs/protocol.md` and `server/enrol_test.go` only, verified by the writer from `git show --stat`).**
Three edits to `docs/protocol.md`; no code. At HEAD the text is at `docs/protocol.md:376` (the enrolment bullet: the next caller is refused at
once with 429 `principal_busy` and no `Retry-After`), `:556` (the status-table row, which now adds "Callers with no principal share one
principal's requests in flight (`POST /v1/enrol`)") and `:582-583` (item 4). Two tests: `TestStrangersShareOneBucketOfSlotsAtEnrol` (server,
real TLS 1.3 listener, `per_principal=2`: two strangers hold their places with slow bodies, a third gets 429 `principal_busy`, a bound
principal's `GET /v1/topics` still gets 200, after release a stranger gets 403 `enrol_refused`) and
`TestProtocolSaysStrangersShareTheirSlotsAndEnrolCanBeBusy` (reads `docs/protocol.md` by heading text).

**Fix-skeptic: FIXED-VERIFIED (reported).** (1) With only `docs/protocol.md` put back to the parent's content, the document test failed with three
errors, one per claimed gap, and the code test passed on the old document; a mutation giving strangers a slot bucket per remote address
made the code test fail ("timed out waiting for two strangers to hold their places"). With the fix both pass under `-race`, `-count=1` and
`-count=20`. (2) Root cause and siblings: `handleRotate`'s 429 (a principal's key table full) and the lease 429 are already documented and
are reached only by authenticated principals; `/v1/enrol` is the only route a key with no principal reaches. (3) `hack/gate.sh` at
`FUZZTIME=5s` green; `go doc -all` byte-identical. (4) No production code, so no new gap. (5) Reachable: the CLI path was traced by code, not
run. Nit: the new bullet says the refused caller "retries with backoff", but the shipped `client.Enrol` makes one call and the CLI exits with
the error (the token is not spent, so re-running works); the sentence is the generic client duty of the status table, not a claim about the
CLI. **Residual:** if the owner later separates the buckets (A3-1), that bullet and item 4 change with it, and the document test is what will
say so.

### A3-3 A stranger's refusals leave no source address in the relay's log at the default level, and an unbudgeted flood at debug

Kind gap; low; new; CONFIRMED by the arbiter; **fixed `5d9282c`**. Nearest prior: decision 71 and `docs/design/review.md` ("Refusals leave a
trace": one line per (principal, kind) per minute); F31 and F23 (budgeted lines on other routes). Triage note: the budget is deliberate;
its consequence for strangers was never examined; overlaps A3-17 and A3-stranger's debug observation, kept apart because the fix differs.

**Claim and grounds (reported by the lens, from the code at `b171f8f`).** At the default level a stranger's 401, 429, 503, 400 and slot-hold
refusals are logged under principal `""` at one line per (kind, minute) and none carries the source address (`server/serve.go:170-174` and
`internal/logbudget/logbudget.go:30-46` at `b171f8f`; the 401 and `""` refusals sent through `s.send(w, "", ref)` at `server/http.go:372-376`
and `server/serve.go:197-200` there). Only `enrol_refused` (`server/enrol.go:135`) names key and address, also one line a minute. Observed
lines: `kind=principal_busy held_back=0 status=429 cause=<nil>`, `kind=malformed ... held_back=7 status=400 cause=<nil>`, and
`kind=unauthenticated held_back=149 status=401 cause="the key <64 hex> is not enrolled"` (149 of 150 requests in a minute reduced to one
line, no address). At `log_level` debug `net/http`'s `ErrorLog` was wired to the logger at Debug outside the budget (`server/serve.go:50` at
`b171f8f`): a run of about 3000 mixed aborted handshakes made 1,174 `http: TLS handshake error from <addr>: ...` lines in about a second.

**Skeptics.** REFUTE: PLAUSIBLE, low: the mechanism holds but the one-line-per-minute budget is the documented design, decision 71 covers
enrolment only, the default level is info (`docs/reference.md:352`), the debug half is an operator opt-in. DOC: REFUTED, info: the documents say
what the code does; no document promises an address or a bounded log at debug.

**Arbiter: CONFIRMED, low.** The audit prompt asks (A3) whether "any ... log line differs for an enrolled and an unenrolled key" and (A5)
whether an operator could tell what happened, naming "refusals logged at most once a minute hiding a flood"; so the gap is in scope even if
no document promises it, and the design intent "refusals leave a trace" is not met for strangers: every stranger shares principal `""`, the
line names the first request's key or none, and no address, and the relay does not log accepts. The arbiter ran it on a scratch copy: at info,
150 requests from 3 unenrolled keys plus 250 aborted handshakes wrote exactly 1 line, naming one key and no address (the decoy case follows);
at debug the same traffic wrote 250 `TLS handshake error` lines for 250 handshakes, with no budget. The claim's own 1,174-line figure was
not re-run. The arbiter also noted that a failed handshake frees its connection slot at once, so the per-address cap bounds concurrency and
not rate.

**Fix (reported).** Two changes in one commit (`git show --stat`, verified by the writer: `docs/userguide.md`, `server/http.go`,
`server/serve.go`, `server/strangerlog_test.go`). (1) Every refusal line now carries `addr`, the source address of the request the line was
written for (`send` takes the request and passes `source(req.RemoteAddr)` to `refused`, at `server/serve.go:217` at HEAD). An IPv6 source is
logged as its /64, the unit of the per-address limits (inferred acceptable by the writer; an owner who wants the full address changes
`refused`). (2) `net/http`'s `ErrorLog` is now `serverLog` (`server/serve.go:53`, `:187-199`), which spends the existing budget: one line a
minute for "http: TLS handshake error" and one for any other `net/http` line, with `held_back`; nothing is spent below Debug. Tests:
`TestAStrangersRefusalNamesItsSourceAddress` (a 401 and a 405 on `/v1/enrol`) and `TestFailedHandshakesAtDebugAreLoggedUnderABudget` (30
failed handshakes make 1 line; after 60 s the next carries `held_back=29`).

**Fix-skeptic: FIXED-VERIFIED (reported).** With the production change reverted both tests fail for the claimed reasons (no `addr`; "30 failed
handshakes logged as 30 lines") and pass with it, `-count=30 -race`. Every refusal goes through one `send` to `refused` to `notice` path
(seven call sites checked, plus the panic recovery); a scratch probe over real TLS logged `addr` on a `principal_busy` 429, a `malformed` 400, an
`enrol_refused` 403 and a 404 for an enrolled principal. The gate at `FUZZTIME=5s` was green and `go doc -all` identical. The one behaviour change
is the point of the fix: refusal lines gain an `addr` key and Debug `net/http` lines are rate-limited. **Residuals (reported):** one `addr` per kind
per minute, so a stranger can still hide among many sources; the address of one request is a lead, not a list (inferred from the design).
A pre-existing Debug line "request abandoned" has no `addr` and no budget, but is reachable only through an authenticated append whose client
gave up (the fix-skeptic traced `errAbandoned`); it is outside this finding.

### A3-4 DELETE on a consumer clears its protection without the protect grant, and retention then deletes the records it held

Kind security; filed **high**, final **medium** (see below); new; CONFIRMED by the arbiter; **held**. Nearest prior: A1-51 (applied; `protocol.md`
documents DELETE as reachable with `consume` alone and says nothing of protection) and F43 (refuted: a lock file left by DELETE adds no
capability). Triage note: a different consequence from F43 and A1-51; the fix is semantic (it changes what a grant allows).

**Claim.** A principal holding only a `consume` grant matching a consumer's name can `DELETE` that consumer, including one protected by
another principal or declared in `protected_consumers`. Protection ends with the consumer and quill's retention then deletes the records it
held back. The `protect` grant, which `protocol.md` says may "set and clear a consumer's protection", is not consulted on this path.

**Code (verified by read by the lens, both skeptics and the arbiter).** `handleDelete` passes no `protect` to `unleased`, which asks
`server/lease.go:333` `c.allow(OpConsume, name, req.Protect)` with the zero request, so `Protect` is always false; `Authorize` demands
`e.Protect` only when `a.Protect` is true (`server/access.go:121`); `DeleteConsumer` in quill v0.2.1 takes no protection argument
(`consumer.go:368-370`, read by the writer of this record).

**Reproduction (reported).**
- *Lens.* TLS 1.3 with pinned-key enrolment, real requests. Run 1: an admin with `protect` registered `shared` with `{protect:true}`; a second
  principal with `consume` on `shared` and no `protect` took and released a lease, then `DELETE .../consumers/shared` returned 200 `{}`; the
  list showed `shared` gone; a third principal re-registered it and got `{offset:1,protected:false}`. Run 2 (`protected_consumers: [c-keep]`,
  retention 3 s, `segment_bytes` 400, `segment_max_age` 1 s, 39 records): after 8 s `first=1` with 10 segments and `c-keep` protected at offset
  1; `DELETE c-keep` by a principal with `consume c-*` and no `protect` returned 200; `stat` then showed `first=18, 26, 30, 34, 38, 40` at 3 s
  steps and `records=0` at +18 s. The relay's log carried "deleted segment past a consumer's offset; it has lost records". A lease with
  `protect:'on'` and a register with `protect:true` without the grant both returned 403.
- *REPRODUCE skeptic.* The same run on a separate build: before, `stat` `first=1`, 39 records, 11 segments, `c-keep` protected at offset 1;
  control: registering a new protected consumer without the grant, 403; `DELETE c-keep` 200 `{}`; `first=13, 21, 29, 33, 37, 40` with `records=0`.
  The relay log had `deleted segment` lines at INFO and **no** "past a consumer" line (0 hits). Run 1 reproduced with `bob` and `shared`.
- *Arbiter.* Ran both paths against the real authorizer with a principal holding `read` and `consume c-*` and no `protect`. Commit-forward: a
  lease with no `protect` field and `commit next=head+1` (offset 41) left the consumer `Protected:true`; after 6 s old records were swept
  (`first=37`); five new batches were appended; 6 s later `first=41` with `records=20`, so the new records were held. DELETE: 200, the list
  empty, records 1 to 36 swept like commit-forward. That later records are then not held is **inferred** from the empty list; nothing was
  appended after the delete. Refusals, both 403 `forbidden`: register with `protect:true` on a new consumer, and a lease with `protect:'off'`
  on `c-keep`.

**Scenario.** An enrolled principal `carol` with `{read:[events], consume:{events:['c-*']}}` and no `protect`; the operator declared
`protected_consumers ['c-keep']` so a slow batch consumer's unread data survives retention. Carol (or whoever has her key) sends `DELETE
/v1/topics/events/consumers/c-keep`; the relay answers 200, the consumer file is removed, and within the next retention pass the unread
segments are deleted. Variant: two principals whose patterns overlap, one deletes the other's protected consumer and re-registers it
unprotected.

**Skeptics.** REFUTE: **REFUTED**, severity low: `docs/protocol.md:503` and `server/access.go:28` say `consume` includes delete; a `consume`
holder can already make retention drop what a consumer held by leasing it with no `protect` field and committing `next=head+1`; the
precondition is an operator-granted pattern. REPRODUCE: **CONFIRMED**, severity medium.

**Arbiter: CONFIRMED.** REFUTE's equivalence "DELETE gives no power over retention that consume does not already give" holds only for the
records the consumer holds now (commit-forward leaves the flag set; DELETE removes it, and for a registered consumer permanently; for a
`protected_consumers` consumer it returns when the relay restarts, which REPRODUCE reported from `docs/reference.md:322` and nobody tested).
The `protect` grant gates setting and clearing the flag; DELETE is an inconsistent way round that gate. REPRODUCE's framing of the loss of the
held records as new is wrong for the same reason, and its severity "too high". The claim that the loss is attributable to a warn line is wrong
for DELETE (0 hits). The arbiter's verdict text calls the finding "a real but low-severity semantic inconsistency, not a high-severity
bypass" and says "REFUTE's severity of low is right". **The workflow's severity field for this item says medium.** The data does not
reconcile the two; this record carries the field (medium) and the arbiter's text and leaves the choice to the owner.

**Disposition: held** (it changes what a grant allows). The question the data puts to the owner: should `DELETE` of a protected consumer
require `protect`? The data gives no other fix.

### A3-5 One principal with a consume prefix can exhaust the topic-wide consumer-name bound, permanently, for every other principal

Kind security; filed medium, final **low**; new; CONFIRMED; **held**. Found by A3-principal-a (candidate 1) and A3-principal-b (candidate 1),
merged. Nearest prior: F47 (fixed `d5e9bd0`; `roomForLocked`, default 1024) and A1-51's answer (`protocol.md` says a deleted name still counts
and only the operator frees it). Triage note: the cross-principal consequence F47's fix did not consider; the fix is semantic (a new limit or a
changed rule).

**Claim.** `limits.consumers_per_topic` is one bound for the whole topic and a name is never freed by deleting its consumer (quill keeps the
lock file). A principal whose `consume` grant is a prefix can register consumers until the topic is at the bound; then every other principal's
first use of a new consumer name on that topic gets 503 `consumers_full`, until the operator deletes lock files on the relay host. Deleting
the attacker's consumers frees nothing.

**Code (verified by read by both skeptics).** `server/lease.go:108-129` `roomForLocked` counts distinct names from the consumers directory
(offset and `.lock` files) against the limit and is keyed by nothing principal-specific; `register` (`server/lease.go:288-300`) and the lease
take (`server/lease.go:214`) both call it; `handleDelete` (`server/lease.go:310-318`) removes only the offset file (quill's `DeleteConsumer`
leaves the lock file, `consumer.go:368-370`). The per-principal bound on this resource: none (`LeasesPerPrincipal`,
`server/lease.go:205-216`, bounds live leases, not names).

**Reproduction (reported).** *Lens:* at the default 1024, one principal (`read events`, `consume m-*`) sent 982 `POST .../consumers/m-N`
requests (57 s, one at a time) until the 983rd returned 503 `consumers_full` ("the topic is at its limit of 1024 consumer names"); three other
principals each got 503 on a lease for a new name; an existing consumer still took its lease (200); after the attacker `DELETE`d 100 of its
own, another principal still got 503; 1024 names (2048 files) on disk; a second topic unaffected; at a limit of 40 it stopped at 38.
*REPRODUCE skeptic* (in-process: real `server.New`, real access file, real quill logs, a test authenticator, `httptest` handler, not the
mutual-TLS listener): the attacker registered 1023 names after another had registered one; its 1024th returned 503 `consumers_full` with
`Retry-After: 60`; three principals got 503 on new names; existing `b-1` 200; after 100 deletes still 503; 1948 files, 1024 distinct names. The
skeptic's "second topic register: 403" was a probe error (grant mismatch) and shows nothing; the second-topic claim rests on the lens and on code
(inferred).

**Scenario.** A team's CI principal with `consume {events:['ci-*']}`, whose key is stolen or whose script mints a name per run
(`ci-<timestamp>`), registers names to the bound; nobody, the billing principal included, can create a new consumer on `events` (503, retried
forever by the client) and only an operator with shell access who removes lock files restores service. `Retry-After: 60` says to retry but the
condition never clears.

**Skeptics.** REFUTE: CONFIRMED, low (documented design limit, needs a prefix or `*` grant, existing consumers keep working, recovery
documented, no record affected). REPRODUCE: CONFIRMED, low, "medium as the ceiling if the deployment hands out wide prefix grants to untrusted
scripts".

**Disposition: held.** The data names no fix beyond "a new limit or a changed rule".

### A3-6 One principal's tiny-record appends hold a topic's lock for about 0.2 to 0.4 s each

Kind degradation; filed medium, final **low**; new; CONFIRMED; **held**. Nearest prior: decisions 7 and 40 (one topic-lock hold for validate,
store and table update, accepted); M2 in the second-pass record; A1-14 (fixed). Triage note: cross-principal latency from tiny-record
requests within the limits was not examined; possibly semantic if the fix changes a bound (G9) or the hold structure under decision 40.

**Claim.** An enrolled principal with only an append grant, within its limits (8 requests in flight, 1 Mi records, a 4 MiB body), can raise
every other principal's ack latency on the same topic from tens of milliseconds to several seconds. A 2 MiB body of 1,048,576 empty records
(2 bytes each) is about 19 times larger when stored and holds the topic lock for 0.2 to 0.4 s; the lock has no fairness between principals.

**Code (verified by read by the lens and both skeptics).** `topic.append` takes `t.mu` (`server/topic.go:96-121`) and holds it through the
validation loop over every record (`server/topic.go:130-138`), `store` (`server/topic.go:170-232`, all batches under one hold, decision 40)
and the table update; `Sync` is after the unlock (`server/topic.go:186`). `server/http.go:566` admits 1 Mi records; the body limit is 4 MiB.

**Reproduction (reported).** *Lens* (darwin arm64, non-race relay from the scratch copy, one victim appending one record every 20 ms on `t1`,
real HTTPS): baseline p50 49 ms, p99 82 ms (n=104); one attacker loop p50 339 ms, p99 444 ms; 4 attackers p50 1.37 s, max 2.24 s; 8 attackers
p50 2.74 s, max 3.04 s (n=8 in 20 s) in one run and p50 3.4 to 6.4 s in two others. Control: the same victim on `t2` while 4 attackers hammered
`t1`: p50 33 ms, p99 159 ms. An instrumented scratch build: the victim's request showed lock wait 3.10 to 3.83 s, hold 7 to 14 us, sync 106 to
178 ms, while each attacker request showed a hold of 390 to 440 ms under contention (190 to 243 ms alone). Disk: two 1 Mi-record requests
produced 81,892 KiB in the topic directory, about 39 bytes a record. *REFUTE skeptic* (in-process, calling `s.append`): one request alone took
490 ms; with 4 looping attackers five victim 1-record appends were acked in 2.40 to 2.77 s. *REPRODUCE skeptic* (separate build): baseline
p50 20.4 ms, p99 38.1 ms; 1 attacker p50 352 ms; 4 attackers p50 964 ms in one run and 1.70 s in a repeat; 8 attackers p50 1.06 s (with some
attacker 429 `principal_busy`); the control on `t2` p50 14.8 ms; 8 attackers with about 4 MiB bodies of 1000-byte records (4,173 records) p50
243 ms, p99 799 ms, so the tiny-record case was 4 to 7 times worse in that run; disk 360,710,425 records in 15,210,407,967 bytes, 42.2 bytes a
record, about 21 times the wire size. The 2 to 6 s figures of the lens were not reproduced by the skeptics; the order of magnitude and the
per-topic scope were.

**Scenario.** One enrolled producer (or a bug in one) granted append on `t1` opens 8 connections and loops 1,048,576-record empty-payload
appends; every other principal on `t1` sees acks of 1.4 to 3 s or more instead of about 50 ms, producer timeouts and retries pile up; about 170
MB/s of log is written for a few Mbit/s of upload (4.8 GB in about 28 s in the lens's test); retention caps are off by default (`max_bytes`
off, reported from the docs by the lens). A principal name of up to 200 characters would make the amplification larger (inferred from the
envelope layout, not measured).

**Skeptics.** REFUTE: CONFIRMED, low (the delay is not specific to tiny records: 1 KiB records at the body limit gave a 1.26 s p50 in the
lens's own rebuttal; it follows from the single-writer, single-fsync design of decisions 3 and 7, and decision 19 sizes the relay for
cooperating principals; nothing is lost or refused; other topics unaffected). REPRODUCE: CONFIRMED, medium, "low-to-medium if the owner treats
hostile appenders as out of model". The skeptic noted that the delay exceeds the project's 2 s p99 acknowledgement threshold at 4 attackers
(reported by the skeptic; the threshold is the owner's).

**Disposition: held.** The data names no fix.

### A3-7 Each live consumer lease holds a file descriptor that the connection limit does not budget

Kind degradation; low; new; CONFIRMED; **held**. Nearest prior: the round 4 C5 "did not cover" note (file-descriptor exhaustion, bounded by
reading, not tested). Never filed; first reproduction.

**Claim.** A lease keeps one quill consumer open (about one descriptor), up to 64 per principal per topic with no relay-wide cap, while
`limits.conns` is set to half the descriptor limit (`server/http.go:115`, `server/serve.go:161-167`). With a low hard `NOFILE` limit a few principals
taking leases exhaust the descriptors: lease takes return 500 `storage`, checkpoints are not written, quill cannot publish its tail marker,
and retention keeps every segment.

**Code (verified by read by both skeptics).** `server/lease.go:240-262` keeps the consumer open in the lease until it ends (the skeptics read
the `log.Consumer` call at `server/lease.go:217`); the bounds are per principal per topic (`server/lease.go:195-216`) and `roomForLocked`
(`server/lease.go:108-129`) counts names, not live leases; nothing budgets lease descriptors (a grep for `RLIMIT`, `Setrlimit` and `NOFILE`
found none).

**Reproduction (reported).** *Lens:* `ulimit -Sn 160 -Hn 160`; one principal took 64 leases on `t1` and 64 on `t2`, a second took 64 on `t1`:
`lsof` on the relay went from 16 to 146 descriptors for the first 128 leases; with the third principal 24 and 50 of the takes returned 500 with
`fcntl .../consumers: too many open files`; the log then had `checkpoint not written ... t1.checkpoint.tmp: too many open files`, `cannot publish
quill.tail; readers keep the old marker` and `consumer file could not be read; the age sweep keeps every segment`. *REPRODUCE skeptic* (darwin):
run 1 at 160: 64 leases on `t1`, 16 of 64 on `t2`, 64 more on `t1`; 48 takes on `t2` returned 500 `storage` (`fcntl .../t2/consumers: too many
open files`), and the tail-marker publish failed once and recovered (`background operation recovered`); lease descriptors dropped from 147 back
to 16 after the leases expired. Run 2 at a hard limit of 1024 with 16 topics and `consume '*'` (`per_principal` raised to 64 so one principal
could issue the takes in parallel): one principal alone took about 980 leases and 79 takes returned 500; the table was full from about +9 s
to the end. In the skeptic's runs `checkpoint not written` and the age-sweep line did **not** appear, and a bystander's append and topics
calls succeeded during saturation; the effect on others is timing-dependent.

**Scenario.** An enrolled principal with `consume '*'` on many topics, on a relay run with a low hard `NOFILE` limit, takes 64 leases per
topic with distinct names; new connections and segment or checkpoint opens then fail for every principal until the leases expire (30 s each,
renewable by a read), and retention stalls while the consumer files cannot be read.

**Skeptics.** REFUTE: CONFIRMED, low: a typical hard limit (524288 under systemd) makes it moot; it needs an operator-pinned low limit and a
broad `consume` grant; "at a hard limit of 1024, roughly 1000 descriptors remain, and two principals with `consume '*'` over 8 topics (2 times 8
times 64 = 1024 leases) are enough"; leases expire at 30 s. REPRODUCE: CONFIRMED, low.

**Disposition: held.** REPRODUCE: a relay-wide lease cap or counting lease descriptors in the `conns` budget would likely change a default limit or
add a configuration field, and changing the 500 to a 503 would change a status; both are on the held list.

### A3-8 A restore of the root brings back revoked keys and spent one-time tokens, and the guide does not say so

Kind doc; filed medium, final **low**; new; CONFIRMED; **held**. Nearest prior: S1 and decision 93 (restore and the shipper's resend); A1-13
(a removed bindings file is 503). Triage note: no earlier pass considered the bindings file in a restore.

**Claim.** Restoring `<root>/.relay/bindings` from any older copy silently re-enables every key revoked since the copy was made and makes every
token redeemed since then redeemable again. `docs/userguide.md` "Backing up and restoring a relay" says to restore the root as a whole and lists
only record loss, shipper resend, forgotten streams, the checkpoint precaution and consumer offsets; it does not mention revocation, bindings or tokens.

**Code (verified by read by the lens and both skeptics).** The relay re-reads the file whenever its inode, size or mtime change
(`internal/keys/store.go:240-256`) and keeps no record of what it has revoked or spent outside that file; `Redeem` looks only at the tokens in the
loaded file (`internal/keys/store.go:429-463`); `Revoke` only edits that file (`internal/keys/store.go:508-535`).
`docs/protocol.md:469-473` (then) promised a 503 for a file that was read and is gone, and nothing about one replaced by an older one.

**Reproduction (reported).** *Lens* (the relay built from the scratch copy): `enrol revoke bob`, then bob's key got 401 (`topics` rc=1); a `cp -p`
of the earlier bindings copy renamed back over `.relay/bindings`: bob's key got 200 on its next request, no relay log line, no restart, no
signal. A token issued for `dave`, bindings copied, redeemed (`enrolled as dave`), copy restored, the same token redeemed with a new key:
`enrolled as dave` again, and `enrol list` showed the second key bound. *REFUTE skeptic* ran a store-level test (`keys.OpenStore`, `Bind`,
`Issue`, `Revoke`, `Redeem`, then the older copy renamed over `bindings`) and saw "revoked key back as bob" and "spent token redeemed again as
dave". *DOC skeptic* ran the end to end case on a relay: the revoked key's `topics` printed 401 then the list after the rename; 0 new relay log
lines; the spent token redeemed twice; the first key's binding was rolled back too.

**Scenario.** A client key is stolen and the operator revokes it. Two days later the relay host is rebuilt from a nightly backup taken before the
revocation, following the guide's "restore the root as a whole". The stolen key authenticates again as the principal it had, with whatever the
access file grants it, and nothing in the log marks the return. The same restore re-arms an unexpired token that a client had already redeemed.

**Skeptics.** REFUTE: CONFIRMED, low (needs operator access to the state directory; spent tokens only return within their time to live, one hour by
default; the fix is one documentation sentence with no behaviour change). DOC: CONFIRMED, **medium** ("a security-relevant side effect a
reader cannot learn from the guide"; the code does what decision 66 says, so the omission is in the guide). The final severity, low, is the
workflow's; no arbiter ruled.

**Disposition: held.** The data does not say why a documentation fix was held: REFUTE and DOC both describe it as additive and not a behaviour
change. The sentence both name: say in "Backing up and restoring a relay" that restoring `.relay/bindings` from an older copy re-enables keys
revoked since and re-arms tokens redeemed since.

### A3-9 The state directory, the bindings file and the topic logs get no mode check

Kind security; filed low; **prior-refuted** (F33); no verdict, no disposition in the data. Found by A3-relay-host (candidate 1).

**Claim (reported).** The relay refuses a key file that others can read (`internal/keys/file.go:64`) and an access file that others can write
(`server/access.go:59`), but checks no mode on `<root>/.relay`, `.relay/bindings`, the topic directories or segment files and logs nothing about
them; only the owner of `.relay` is checked (`internal/keys/store.go:144-153`). The relay and the CLI create all of them 0700 or 0600 under any
umask, so the gap shows only where something else made or restored them wider.

**Grounds (reported by the lens, run).** With umask 000 every file the relay and CLI create had the modes the reference lists. With `.relay`
chmod 777 and `bindings` chmod 666 the relay started and served with no log line; a 0644 file renamed into `.relay` that bound a second key
to `alice` was admitted (`topics` rc=0, an append under `alice` stored). With the topic directory `chmod -R go+rX` the relay restarted
silently and kept appending into the 0644 segment (modes unchanged after three appends). Code: `os.MkdirAll(.relay, 0700)` does not change an
existing directory (`server/server.go:386`); `snapshot.read` opens the bindings with no `Stat` of the mode (`internal/keys/store.go:183-204`).

**Prior (reported).** F33 (`audit-correctness.md`, refuted): "the missing checks are real, but the claimed failure needs the operator to
loosen the state directory or the bindings file first; the relay creates 0700/0600 and already checks the state directory's owner". Triage:
same mechanism and precondition; topic directories and segment files were not in F33's text and the acceptance runs are new evidence, but the
consequence is the one F33 refuted; not re-litigated. A3-10 (the documentation of local reading) is the nearest related finding.

### A3-10 The guide offers local direct reading of a topic without saying that the access file does not apply to it

Kind doc; filed low, final **info**; new; CONFIRMED; **fixed `0ae637f`**. Nearest prior: none (a grep of `docs/audits` and `docs/design` found no
earlier statement on direct local reading). Triage note: a documentation gap; relates to A3-9 only through the modes F33 refused.

**Claim and grounds.** `docs/userguide.md` (the "On the relay host" paragraph, line 328 at HEAD) and `docs/design/scope.md:94` present
`quill.OpenReader` on the relay host as a supported way to read a topic. Nowhere was it said that this reads every principal's records with
their principals, outside the access file, which governs network requests only, and that what keeps other local accounts out is the OS mode of
`<root>` and the topic directories, which the relay never checks. The envelope returns the principal of each record, so a direct reader sees
attribution too (`envelope.Decode`, `envelope/envelope.go:56-100`); quill's defaults are 0700 and 0600 (verified under umask 000 by the lens;
read by the writer, `config.go:139-147`).

**Scenario.** An operator gives a monitoring account a shell on the relay host while the access file denies that account's principal the
topic. The account reads the topic directory directly if the modes allow it and sees all of it; the guide gave no cue that the access file
would not protect this.

**Skeptics.** REFUTE: CONFIRMED, info ("skip the network" says in plain words that the relay's network checks do not apply; the scenario needs
the operator to loosen the quill default modes). DOC: CONFIRMED, low (the document is incomplete, the code is not wrong).

**Fix (reported; `git show --stat` by the writer: `docs/userguide.md` +7, `docs/design/scope.md` +4/-1, and `cmd/quill-relayd/localreaddoc_test.go`).**
One added paragraph in the guide (at `docs/userguide.md:336-341` per the fix-skeptic) and one sentence in scope, held by the text test
`TestTheDocumentsSayThatReadingATopicOnTheHostIsOutsideTheAccessFile`. No code changed.

**Fix-skeptic: FIXED-VERIFIED (reported).** With only the two documents restored to the parent's text the test failed with six errors (the three
points, for each file); with the fix it passes; the test is a regex over prose, so it holds the points and not the wording. The gate at
`FUZZTIME=5s` green, `go doc -all` identical. The scenario was run in a probe test under umask 0: a principal with no access entry got 403 over
the network, and a direct `quill.OpenReader` on the running relay's topic directory returned `principal="alice" payload="secret"`; the root and
topic directories were `drwx------` and the files `-rw-------` (verified as modes; the effect on another OS account is inferred).
**Residuals (reported):** other short mentions of the local-read path carry no caveat (`docs/protocol.md:28`, `README.md:25-26`,
`docs/architecture.md:27`, `docs/userguide.md:16`, `examples/local/main.go`, `examples/README.md:10`); and the new text says "quill creates
them" where the root is created by the relay (`server/server.go:386`), and names only the directories where the 0600 segment files also
keep other accounts out. Both are conservative and do not weaken the warning.

### A3-11 A key file or access file that is a FIFO stops `-check` and, on SIGHUP, keeps the first SIGTERM from stopping the daemon

Kind bug; low; new; CONFIRMED; **fixed `1ffa28f`**. Nearest prior: A1-32 (fixed `5f59a3b`: a stop during start-up or reload acted on at once) and
F50 (fixed: a second signal ends the program); the audit prompt lists FIFOs as an attack. Triage note: a blocking open, not slow work, so
new although the symptom resembles A1-32.

**Claim.** At `b171f8f` `readOwned` (`internal/keys/file.go:54-64`) and `Rules.Reload` (`server/access.go:51-60`) called `os.Open` first and
tested `IsRegular` on the opened file after. A FIFO with no writer blocks in the open, so the test is never reached; `quill-relayd -check`
hangs and, during a reload, the reload goroutine blocks and the stop path (`<-reloading`) waits for it.

**Reproduction (reported).** *Lens:* `-check` with `key` or `access` naming a FIFO hung past 3 s (the first SIGTERM was absorbed, a second one
ended it); a `/dev/zero` symlink was refused correctly, as were a 0644 key and a non-JSON file. Live: with `access.json` replaced by a FIFO
and SIGHUP sent, requests kept being served; after one SIGTERM the process was still alive 4 s later (log: "stopping: finishing the requests
in flight", no "stopped"); a second SIGTERM ended it. *REFUTE skeptic:* a test calling `server.LoadRules` on a `syscall.Mkfifo` path did not
return after 2 s; a built `quill-relayd -check` with a FIFO key and access file was still running after 3 s and survived one SIGTERM. The live
SIGHUP-then-SIGTERM sequence was read, not run. *REPRODUCE skeptic:* ran all three cases (FIFO access file under `-check`, FIFO key file under
`-check`, live relay with SIGHUP then SIGTERM, "ALIVE 4s after first SIGTERM", exit 143 after the second, not the clean exit 0); the hung
network mount variant was not exercised.

**Scenario.** An operator or a deployment script with a bad `access` path, or a hung network mount: `quill-relayd -check` in a pre-deploy step
never returns, or a SIGHUP after the file was swapped leaves the daemon unable to finish a clean SIGTERM until a second signal or SIGKILL.

**Skeptics.** REFUTE: CONFIRMED, low. REPRODUCE: CONFIRMED, low.

**Fix (reported).** A 3-line helper `codec.OpenFile` opens with `O_RDONLY|O_NONBLOCK` (`internal/codec/strict.go:26-33`) and is used at the two
sites (`internal/keys/file.go:55`, `server/access.go:50`), so a FIFO with no writer opens at once and the existing regular-file test refuses it.
Commit contents (verified by the writer, `git show --stat`): `internal/codec/strict.go`, `internal/keys/file.go`, `server/access.go` and two
new tests. Tests: `TestLoadRefusesAFIFOWithoutBlocking` and `TestAccessFileThatIsAFIFOIsRefusedWithoutBlocking`. An earlier version of this
fix also changed `internal/config` (`-config`); the fix-skeptic's concern about a changed CLI acceptance led to dropping it (below).

**Fix-skeptic: FIXED-VERIFIED (reported).** With only the production change reverted both tests fail (3 s timeouts) and with it they pass,
`-race -count=1`; the built binaries: a FIFO key or access file under `-check` hung (killed after 8 s) before, and after exits 1 with "it must be
a regular file ..."; in the daemon scenario the reverted build was still running 6 s after SIGTERM and the fixed build logs "reload: the access
rules were not changed ... must be a regular file", keeps the old rules, logs "stopped" and exits 0. Every `keys.Load` caller (the daemon's
`-check` and start, the reload's `nextPin`, the rekey, the client and shipper identity, the CLI) goes through `readOwned` and is fixed
together; `quill-relay topics -identity <FIFO>` exits 1 on the fixed binary and hung on the reverted one. The gate at `FUZZTIME=5s` green;
`go doc -all` identical for the non-internal packages. `GOOS=windows` already fails to build at the parent (`syscall.LOCK_EX`), so only
Linux and macOS are supported. The behaviour was executed on macOS only; the kernel rule that an `O_NONBLOCK` read-only open of a FIFO with no
writer succeeds at once is reported (`fifo(7)`) and is the same on Linux, not run there. Cheapest check on Linux: `GOWORK=off go test -race
-count=1 -run 'FIFO' ./internal/keys ./server`.

**Not fixed, raised by this fix, and without an id in the ledger (section 5):** (a) the same hang for a FIFO given as `-config`
(`internal/config` still reads it with `os.ReadFile`); the only fix makes `-config` refuse a pipe such as `-config <(...)` or `/dev/stdin`, a
CLI-visible change in acceptance, exit code and text, so it is **held for the owner** (the fix writer's classification); (b) the bindings file
at `internal/keys/store.go:184` is the same open-before-test pattern: a FIFO named `bindings` under the 0700 state directory still hangs
`OpenStore` (the fix-skeptic ran it); it needs the relay user's own write access; the fix-skeptic judged it not semantic and recommended listing it;
(c) the "hung network mount" half of the scenario cannot be addressed by `O_NONBLOCK`.

### A3-12 The `quill-relay` CLI prints relay-supplied strings to the terminal unescaped

Kind security; filed medium, final **low**; new; CONFIRMED; **held**. Found by A3-hostile-relay (candidate 0, primary: it also covers the
enrolment success line) and A3-records-as-input (candidate 0). Nearest prior: decision 80 and the round 4 C6 clean note (record output over every
Unicode scalar value); both cover record payloads only. Triage note: metadata strings were outside decision 80's reach, so new; the fix changes
CLI output, likely semantic.

**Claim.** Four values that a relay chooses reach the operator's terminal raw: topic names (`topics`), consumer names (`consumers`), the principal
in `enrol`'s success line, and the `Message` of any refusal (every verb's error line). A relay, or whoever hands the operator an enrolment token
naming their own relay, can emit ESC, OSC and CSI sequences. Records are quoted or ASCII-escaped (decision 80); this metadata is not.

**Code (verified by read by the lens and both skeptics).** `fmt.Fprintln(stdout, name)` for `topics` (`cmd/quill-relay/main.go:279`);
`ci.Name` for `consumers` (printed through `consumerLine`, `cmd/quill-relay/main.go:659` at HEAD; it was inline at line 642 at `b171f8f`); the `enrol` success line (`cmd/quill-relay/main.go:871`); the error line `%v`
(`cmd/quill-relay/main.go:176`) with `StatusError.Error` embedding the relay's `Message` (`client/client.go:136-140`); `client.Enrol` returns
`resp.Principal` unchecked (`client/identity.go:210`); `client.Topics` and `Consumers` return the relay's strings unchecked; the only name check
on the client is for a topic name the caller supplies (`client/producer.go:140`).

**Reproduction (verified by the lens and by the REPRODUCE skeptic, each with a scripted TLS relay holding the pinned key and a CLI built from a
scratch copy).** Outputs, with the control bytes shown escaped: `topics` stdout `"ok\n\x1b]0;PWNED\a\x1b[2Jevil\n"`; `stat` against a 403
stderr `"quill-relay stat: relay: 403 forbidden: denied \x1b]0;PWNED\a\x1b[2J\n"`; `enrol` with a token for that relay stdout `"enrolled as
\x1b]0;PWNED\a\x1b[2Jroot; the key file is ...\n"`; the skeptic's `consumers` stdout `"\x1b]0;PWNED\a\x1b[2Jevil offset 1 lag 2\n"`. The
same message through `quill-ship` was escaped (`\x1b` in stderr) because it logs through `slog`'s text handler (lens, verified). How a real
terminal emulator reacts was not observed; only the bytes reaching stdout and stderr (A3-records-as-input).

**Scenario.** The attacker runs a relay, or controls one the victim pins, and sends the victim an enrolment token for it by the usual
out-of-band channel. The victim runs `quill-relay enrol -out k TOKEN`; the pinned handshake succeeds; the relay answers a principal made of
`ESC [2K ESC [1A ...`. The success line is rewritten or erased so the key file path or the principal is not what the victim reads; on terminals
that accept OSC 52 the clipboard is set. The same applies to `topics`, `consumers` and any error line from a pinned relay later.

**Skeptics.** REFUTE: CONFIRMED, low (the attacker must already be a relay the client pins, or the victim redeemed the attacker's token; no code
execution or data corruption; a conforming relay sends only `[a-z0-9_-]` names, so a fix costs it nothing). REPRODUCE: CONFIRMED, low;
"the fix is not held if done CLI-side (see held_reason)", but the held reason is not in the data.

**Disposition: held** (triage: the fix changes CLI output). The data names no fix other than escaping or validating these strings in the CLI.

### A3-13 A read answer is decoded into memory with no check against the limit asked for

Kind security; filed medium, final **low**; new; CONFIRMED; **held**. Nearest prior: F49 (fixed `a3c7f0b`, in the tree: the preallocation is
`make([]Record, 0, min(frames.Count, 1024))` at `client/reader.go:90`). Triage note: F49 fixed the preallocation only; the measured amplification
is the residual, a different consequence, so new.

**Claim.** The client accepts a read answer of up to 128 MiB (`maxResponse`, `client/client.go:300`) with any number of frames, whatever `limit`
it sent, and builds a `Record` plus a principal string per frame (`client/reader.go:85-105`, no comparison with `limit`). With the smallest
valid envelope (26 bytes a frame in the lens's run, 21 in the skeptics') a 127 MiB body is about 5 million records; the client advertises
`Accept-Encoding: gzip` (Go's default; the transport is `http.DefaultTransport.Clone()`, `client/client.go:218`), so the same answer crosses the
wire as about 9 MB. A relay the client pins can exhaust the memory of a small consumer host. A control call (`Topics`) accepts 128 MiB too but
costs about 2 times.

**Reproduction (reported).** *Lens:* a scripted pinned relay answered `Reader.Read(1, 1)` (limit 1) with 134,217,660 bytes holding 5,049,308
records; the call returned all 5,049,308 records, err nil; process `Sys` (sampled every 10 ms) went from 397 MiB to 1996 MiB at the peak, so at
least 1.6 GiB was the client's. Gzip variant: 127 MiB decompressed, 9300 KiB on the wire, the client sent `Accept-Encoding: gzip` and returned
5,049,308 records for limit 1. `Topics()` with a 127 MiB body of 1,303,084 names: `Sys` 279 MiB to 549 MiB. *REFUTE skeptic* (per-record
decode rebuilt in a scratch test: 5,000,000 frames in a 132.9 MB body, envelope 21 bytes): `Sys` 386 MiB to 1720 MiB, 652 MiB live heap, 3253 MiB
`TotalAlloc`. *REPRODUCE skeptic* (a TLS test server pinned by the client): plain, 5,010,473 records from a 126 MiB body, `Read(1, limit=1)`
returned all of them, `Sys` 530 MiB to 1832 MiB, `HeapAlloc` 127 to 1487 MiB, `TotalAlloc` delta 2792 MiB; gzip, 9228 KiB on the wire, `Sys`
530 to 2024 MiB; at 16 MiB, 645,911 records for limit 1 and a `TotalAlloc` delta of 374 MiB (about 24 times), so the amplification is linear
in the frame count. The REPRODUCE skeptic's `Sys` delta (1.3 to 1.5 GiB) is lower than the lens's 1.6 GiB; the `TotalAlloc` figure is the
deterministic one. The out-of-memory kill on a 1 GiB host and the restart loop are inferred from the allocation size, not observed.

**Scenario.** The pinned relay (a stolen key, a hostile operator, a retired but still pinned key during a rotation window) or a
token-for-attacker enrolment: the victim's consumer process (an edge host with 1 GiB of RAM) calls `Read`, `Follow` or `Consumer.Read` and the
relay answers 9 MB gzip; the client allocates about 1.6 GiB and is killed, again on each restart; a producer or shipper sharing the process goes
with it.

**Skeptics.** REFUTE: CONFIRMED, low (the attacker must be the pinned relay, which can already stall the client; about 12 times amplification
against 2 times for control bodies; `limits.read_bytes` has no upper bound, so a smaller fixed cap changes behaviour for large configurations; the
figure is a sampled `Sys` bound). REPRODUCE: CONFIRMED, low. REPRODUCE: honouring `limit` when it is above 0 only enforces the documented `Read`
contract and needs no new wire field and no default change; bounding the case where `limit <= 0` means lowering `maxResponse` or bounding the frame
count, which changes a default limit, and disabling gzip changes a header the client sends.

**Disposition: held.** The data does not say why the `limit` half, which REPRODUCE says is not held, was not applied.

### A3-14 A key that was pinned and has been retired can rewrite the client's pins

Kind gap; filed low; **prior-deliberate** (S8); no verdict, no disposition in the data. Found by A3-hostile-relay (candidate 1).

**Claim (reported).** After any 200 over a connection whose key was pinned, the client's pins become exactly that key plus whatever
`Relay-Next-Pin` says, and the key file is rewritten (`learn`, `client/identity.go:114-159`; `docs/protocol.md:317-321` at `b171f8f`). A holder of an
old relay key K1 (stolen or retired in a rotation) who can man-in-the-middle a client that still pins K1 can announce an attacker key KA: the
client's pins become {K1, KA}, the real relay's current key K2 is dropped, and the client can no longer reach the real relay until its file
is fixed by hand.

**Grounds (verified by the lens, run).** A client file pinning {K1, K2}; a scripted relay holding K1 answered 200 with `Relay-Next-Pin: K3`: the
key file's pins became {K1, K3}; a connection to the real relay holding K2 then failed with `relay client: the relay's key is not pinned: it
showed <K2>`. A non-200, malformed, small-order, whitespace-padded, 200 KB and first-of-repeated header values changed nothing; the file
stayed 0600 and loadable. Scenario: the attacker has K1's private key (the relay host was imaged before a rotation) and sits on the client's
network path; after the operator retires K1 the client keeps talking only to whoever holds K1 or KA; the producer buffers up to
`MaxBufferBytes` and then returns `ErrBackpressure`.

**Prior (reported).** S8 (`audit-second-pass.md`: "reproduced, by design: decision 69 and protocol.md say a client's pins after a 200 are exactly
the key proven on that connection and the one announced"); the owner on 2026-11-16: "S8: leave (decision 69 is the rule)"; listed under "What
is open on purpose". Triage: same rule and same lockout as S8; the attacker-chosen announced key and the stolen-key framing were not stated
under S8, so the owner may want to see it, but it is not a new defect and is not re-litigated. The A3-15 fix does not change this rule (it
spaces the saves, not the pins).

### A3-15 A relay can make the client do an fsync'd key-file rewrite per answer, and log one Error line per acknowledgement

Kind degradation; low; new; CONFIRMED; **fixed `e1957b5`**. Nearest prior: P-F4 (fixed: a non-zero ack `Gap` is logged at Error and counted) and
S7 (fixed: the key-file lock wait bounded to 200 ms); decision 69. Triage note: relay-triggered client-side effects with no rate bound; the
P-F4 and S7 fixes bound other things.

**Claim.** `learn` wrote the key file (temporary file, fsync, rename, directory fsync) every time `Relay-Next-Pin` changed the pins and the last
save had succeeded, with the 5-second retry set only after a failed save (`client/identity.go:110-155` at `b171f8f`, the `retryAt` set at line
149 only on failure); and the producer logged an Error for every acknowledgement whose `Gap` was non-zero with no budget (`client/producer.go:486-494`
at `b171f8f`). A relay that alternates two next-pins, or says `Gap` on every acknowledgement, turns each request into a disk write or a log
record.

**Reproduction (reported).** *Lens:* 100 sequential `Topics()` calls against a scripted relay alternating `Relay-Next-Pin` between two keys:
100 requests in 1.09 s and 100 distinct key-file inodes (a full durable rewrite each); 500 `SyncAppend`s against a relay acking `Gap=7` each
time: 500 Error records and `Gaps()=500`. *REPRODUCE skeptic:* the same on its own scripted TLS relays: 100 `Topics()` in 2.70 s (including its
own per-iteration stat and reload) with 100 distinct inodes and 100 Info records; 500 acks with `Gap=7`: 500 Error records and `Gaps()=500`; a
control with a constant next-pin: 1 save, 1 inode, 1 record. *REFUTE skeptic* read the lines and did not run it.

**Scenario.** The pinned relay answers every 200 with a different `Relay-Next-Pin` from a set of two (and `Gap>0` on appends): one durable
rewrite of the client's key file and one Error log line per request, until the disk or the log's partition is full or worn.

**Skeptics.** REFUTE: CONFIRMED, low (only the pinned relay can trigger it and it can already refuse, stall or drop everything; the default client
logger discards, so the log flood needs a caller-supplied logger; each successful rewrite also emits an Info line the claim does not mention).
REPRODUCE: CONFIRMED, low.

**Fix (reported; `git show --stat`, verified by the writer: `client/identity.go`, `client/producer.go`, `ship/ship.go`, three test files,
`docs/protocol.md`).** `learn` now sets `retryAt = now + saveRetry` after every save attempt, not only a failed one (`saveRetry` is 5 s,
`client/identity.go:60`; `retryAt` at `:151`), so key-file rewrites are at least 5 s apart; the pins still take effect in memory at once.
The producer's Error line goes through `logbudget` once a minute with `held_back`, and `Producer.Gaps()` still counts every gap
(`client/producer.go:116`, `:502`). Sibling fixed: `ship/ship.go` logged an Info line per acknowledgement with `Gap>0` with no budget; it now
goes through `Shipper.relayGap` (`ship/ship.go:119`, `:177`, `:412`). Tests: `TestARelayChangingItsNextKeyWithEveryAnswerCausesOneSavePerInterval`,
`TestAGapInEveryAcknowledgementIsLoggedOnceAMinuteAndCountedEveryTime` and `TestARelaysGapReportsAreLoggedOnceAMinuteWithTheCountHeldBack`;
`TestThePinsFollowTheRelay` was changed to set `id.retry = 0`, since the immediacy it asserted is what is now bounded.

**Fix-skeptic: FIXED-VERIFIED (reported).** With the three production files reverted, both client tests fail for the claimed reasons ("50
answers that each changed the pins rewrote the key file 50 times, want 1 within saveRetry"; "40 log lines for 40 acknowledgements with a gap
within a minute, want 1"); the ship test cannot compile without the fix, so it has no red run of its own. An end to end test in the scratch copy
(a real TLS relay alternating `Relay-Next-Pin` and answering every append with `Gap=7`, 40 appends): reverted 40 key-file rewrites, 40 Error and
40 Info lines; fixed 1 rewrite, 1 Error and 1 Info line, `Gaps()=40`. The gate green; `go doc -all` byte-identical. **Behaviour caveat
(inferred from the code and protocol text, not tested):** a second real change of pins within 5 s of the first is written with the first
answer after the interval; two rotations inside 5 s with a client restart between them would leave an out-of-date file.
**Residuals, named by the fix-skeptic and confirmed at HEAD by the writer of this record (verified by read):** the exported comments still say
every gap is logged: `client/producer.go:178-179` ("The Producer has logged each at Error through the client's Logger"),
`client/client.go:47-48` (the `Options.Logger` comment) and `docs/userguide.md:197` ("producer logs it at `Error` through the client's `Logger`,
and `Producer.Gaps()` counts them"). Also, the `relayGap` call site in `ship/ship.go` has no test that would catch its removal (the fix-skeptic's
grep found no test file containing "recorded a gap"; inferred).

### A3-16 Text-mode record printer still emits some invisible printable characters

Kind hygiene; low; new; CONFIRMED; **held**. Nearest prior: decision 80 and the round 4 C6 clean note ("no raw control or bidi character in text",
checked over every Unicode scalar value). Triage note: C6 covered control, format and bidi characters; the invisible printable class (variation
selectors, Hangul filler, braille blank, combining stacks) was not; changing text output is semantic.

**Claim.** In the default (non `-json`) form the payload is quoted with `strconv.AppendQuote` (`cmd/quill-relay/main.go:451`, chosen when
`utf8.Valid`, `cmd/quill-relay/main.go:422`). That escapes every control, format (Cf), line and paragraph separator and non-ASCII space
character but passes any rune `strconv.IsPrint` accepts, including U+FE0F and U+E0100 to U+E01EF (variation selectors, Mn), U+3164 (Hangul filler),
U+2800 (braille blank) and unbounded runs of combining marks. A producer can make a record whose visible text differs from its bytes in the form
an operator reads with `read` or `tail`.

**Reproduction (verified by the lens, run; confirmed by both skeptics on a one-record test).** Payloads through a real relay containing those
code points were read back: the output line contained them as raw UTF-8, while U+202E, U+2066, U+200B, U+FEFF, U+E0041, U+2028, U+2029,
U+00AD and U+009B were printed as `\u` escapes. An exhaustive in-process test over every Unicode scalar value found no raw Cc, Cf, Zl, Zp or Zs
rune in text mode and `-json` output ASCII-only and round-tripping for every one; the raw categories in text mode were only L, M, N, P and S.
REFUTE skeptic's `print` of `"ok" + U+FE0F U+E0100 U+3164 U+2800 U+0301 U+0301` gave `"ok<raw bytes>"` in text and an ASCII-escaped form in
`-json`.

**Scenario.** An enrolled appender appends `ok` followed by variation selectors encoding other text; an operator inspecting the topic with
`quill-relay read` sees `"ok"` with nothing after it, while a script that copies the line forward carries the hidden bytes. Impact: confusion
in a human review, not a break of any guarantee.

**Skeptics.** REFUTE: CONFIRMED, low ("documented, not changed" or an escape for the invisible set; decision 80 promises only that nothing in a
payload reaches a terminal as a control sequence). DOC: CONFIRMED, low: the documents are silent about which characters the text form leaves
raw and that `-json` is the exact form; a one-line note in `docs/reference.md` under `read` ("text form passes invisible but printable
characters through, use `-json` for exact bytes") is a documentation-only fix that would not be held; changing the printer would change the
output of `read` and `tail` and would be.

**Disposition: held.** Neither option was applied.

### A3-17 A stranger's malformed client certificate makes the relay write one unbudgeted log line of about twice the certificate's size

Kind degradation; low; new; CONFIRMED by the arbiter; **fixed `53632c7`**. Nearest prior: F31 and F23 (fixed, budgeted lines on other routes);
decision 79. Triage note: debug level only; the defect is the unbudgeted line whose size and content a stranger controls; overlaps A3-3, kept
apart because the fix differs.

**Claim and grounds (reported by the lens, run).** The relay's `net/http` `ErrorLog` was wired straight into the relay logger at Debug, outside
the budget that bounds every other client-reachable line (`server/serve.go:50` at `b171f8f`). When a handshake fails because the peer's certificate
does not parse, the message embeds the peer's own certificate strings (`internal/keys/keys.go:138` at `b171f8f` wraps the `x509` error with
`%v`; Go 1.27.4's `crypto/x509` parser says `x509: cannot parse URI %q: %s`). A scratch client sent a self-signed Ed25519 certificate with a
60,000-byte invalid URI SAN to a relay at `log_level` debug: the relay wrote `level=DEBUG msg="http: TLS handshake error from <addr>: tls: failed
to parse client certificate: x509: cannot parse URI "http://exaaa...` of 120,277 bytes; the quoting kept ESC and newline bytes inert (`od -c`
shows `\x1b` escapes only). At `log_level` info the same request wrote no handshake line (0 matches, a 374-byte log).

**Skeptics.** REFUTE: **REFUTED**, info (opt-in debug; about twice the bytes the attacker sends, so no amplification; the budget was never a rule
for all Debug output; the same ran stdlib-only: a 60,000-byte invalid-URI certificate is 60,251 bytes of DER and `x509.ParseCertificate`
returns a 120,103-byte error string). REPRODUCE: **CONFIRMED**, low: a relay at debug wrote one 120,299-byte line for a 60,258-byte
certificate, five more identical lines for five more connections (six lines, a 722,066-byte log); at info nothing; no forged second line
(`level=ERROR fake` appears only inside the quoted message).

**Arbiter: CONFIRMED, low.** The facts reproduce; REFUTE argues worth, not truth. The per-address cap (`server/serve.go:103-128`) bounds concurrent
connections, not their rate, since a failed handshake closes the connection at once: five sequential connections in about 10 ms each produced a full
120 KB line. The log growth is about 2 times the attacker's bytes: linear, opt-in. Two things in the claim are wrong: the "records dropped and
counted" sentence is false for this path (`cfg.Server(logger, ...)` passes the synchronous `slog` text handler on standard error; the 1024-slot
async queue is quill's logger only), and "the per-/64 connection cap" understates the rate. Injection is confirmed closed.

**Fix (reported; `git show --stat`, verified by the writer: nine files).** The text originates in `crypto/tls` inside the client's single
`http.Do`, so it is bounded once there: `client.do` returns its error through `shortened()` (`client/client.go:340`, defined at `:377`), which,
only when the message exceeds 1 KiB, wraps it in a `cutError` whose `Error()` is cut by `logbudget.Cut` (`internal/logbudget/logbudget.go:54`) at
a rune boundary with "...(cut)" and whose `Unwrap` returns the original, so `errors.Is`, `errors.As`, `timedOut` and `notConnected` are
unaffected. The relay's `serverLog` (`server/serve.go:187-199`) cuts the same way before spending the budget. Test support:
`keystest.Unparseable` and `keystest.ServeUnparseable` (a raw TLS listener, since `httptest` refuses a certificate that does not parse). Tests:
`TestATransportErrorDoesNotCarryAStrangersCertificateWhole` (client), `TestAFailedHandshakeLineDoesNotCarryAStrangersCertificateWhole` (server),
`TestARetryLineDoesNotCarryAStrangersCertificateWhole` (ship) and `TestCutKeepsWholeRunesAndSaysItCut`. An earlier version of this fix cut
only the relay's line; the skeptic's concern that the shipper is a sibling (a peer's certificate string reaches the client through `crypto/tls`
before the pin check and so reached `Shipper.retrying`'s Warn line at the default level, 120,380 bytes of log in the new ship test) led to
the root-cause fix above.

**Fix-skeptic: FIXED-VERIFIED (reported).** With only `client/client.go` and `server/serve.go` restored to the parent (`Cut` retained so it
compiles) all three behavioural tests fail at about 120 KB (client error 120,241 bytes; server debug line 120,264; ship retry line 120,380) and pass
with the fix, `-race -count=5`. The CLI: `quill-ship reset` and `run` against a TLS listener presenting a 60 KB unparseable certificate wrote
120,322 and 120,464 bytes to standard error before and 1,108 and 1,250 after, both still carrying the "failed to parse" text; the producer never
carries the transport text (it returns "records not acknowledged", 123 bytes with or without the fix, because transport errors are retried).
The gate at `FUZZTIME=5s` green; `go doc -all` byte-identical for the exported packages; the one behaviour change is an error or log message
over 1 KiB, which only a peer produces (error text is not a documented contract: inferred). Not covered: a relay at debug under a real per-/64
connection flood (the per-line bound is shown; the one-line-a-minute budget predates this fix, A3-3).

## 5. The held items, by id

This is what the owner is asked to decide. The data's held list is below with what the data gives for each; where it gives no recommended fix,
the cell says so. None of them is entered in `docs/audits/decisions/stage2-owner-decisions.md` yet (the writer of this record was limited to
the two files named in the task and this index; a grep of that file for `A3-` found nothing): the driver adds them there.

| Id | Sev | What the owner decides | Why held | What the data gives |
|---|---|---|---|---|
| A3-1 | low | Whether strangers should share one slot bucket on `/v1/enrol` (a per-address bucket, an exemption, or a lower hold time) | the fix changes a limit or a status (triage: likely semantic) | the cause (rival check); no fix |
| A3-4 | medium (arbiter text: low) | Whether `DELETE` of a protected consumer requires `protect` | changes what a grant allows | the question; no other fix |
| A3-5 | low | A per-principal bound on consumer names, or the operator-frees-lock-files rule | a new limit or a changed rule | none |
| A3-6 | low | Whether the topic lock may be held 0.2 to 0.4 s by one request within the limits (a per-request record bound, or a lock-fairness change) | may change a bound (G9) or the hold structure under decision 40 | none |
| A3-7 | low | Whether lease descriptors are counted in the `conns` budget, or a relay-wide lease cap exists | a default limit or a configuration field, and a 500 to 503 status change | the two options named by REPRODUCE |
| A3-8 | low | One sentence in "Backing up and restoring a relay" that a restore of `.relay/bindings` re-enables revoked keys and re-arms redeemed tokens | not stated in the data (REFUTE and DOC call it additive) | the sentence |
| A3-12 | low | Escape or validate the relay's topic, consumer and principal names and refusal messages in the CLI | changes CLI output (triage: likely semantic) | none beyond "in the CLI" |
| A3-13 | low | Make the client refuse a read answer with more records than `limit`; bound the case `limit <= 0`; the gzip header | the complete fix touches a default limit or a header; the data does not say why the `limit` half was not applied | the `limit` half (REPRODUCE) |
| A3-16 | low | Escape the invisible printable class in text mode, or say in `docs/reference.md` that `-json` is the exact form | changing text output is semantic | both options (REFUTE, DOC) |

Items raised in passing, **without an id in the ledger** (the driver should give each one): (a) a FIFO as `-config` hangs the daemon's `-check`
and start (A3-11's fix writer: held, a CLI-visible change); (b) the bindings file is opened before any mode test, so a FIFO named `bindings`
hangs `OpenStore` (A3-11's fix-skeptic: ran it; not semantic); (c) the three stale statements that every gap is logged (A3-15, section 4);
(d) the Debug "request abandoned" line is unbudgeted and has no `addr` (A3-3's fix-skeptic: authenticated principals only).

## 6. Coverage

All six lenses returned. Every lens ran against the tree at `b171f8f` from a scratch copy. Five of the six say they excluded `docs/audits/`;
A3-records-as-input's statement does not say. Nothing in the repository was edited by any lens. The figures are in section 6 of the reference; this section is what each lens did **not** cover, and the
checked-and-clean statement is the reference's section 6.

**Checked and clean.** See [../reference/threat-model.md](../reference/threat-model.md) section 6 for every check by lens and boundary.
Boundaries B7 (principal namespace), B10 (durability and dedup, apart from decision 43's behaviour), B13 (operator tools) and B15 (shipper to
relay) have no finding.

**Not covered, by lens (reported).**

- *A3-stranger.* (a) The 1024 total connection bound and the 60 global enrolment bound need 8 and 12 source addresses and the host had two, so
  both are arithmetic from the code (inferred), not measured. (b) No network-scale or CPU-saturation test; no stranger handshake-rate ceiling was
  found or measured. (c) No HTTP/2 flood beyond the frame tests listed. (d) Lead 4 (token in argv, `ps`) and the file-ownership leads belong to
  the local-user lens and were not tested. (e) The effect of the finding on key rotation is inferred from code. **A slip the lens disclosed:**
  early in the run one scratch client key file's private seed (a throwaway key made for that relay in scratch) was printed to the lens's own
  terminal output; that principal was revoked and the key file deleted before further use, and no private key or unredeemed token appears in
  its report.
- *A3-principal-a.* No timing side channel measurement (403 against 404 latency; the two answers are byte-identical when authorization fails);
  no HTTP/2-specific behaviour; no race between lease expiry and commit under the race detector; no descriptor exhaustion from leases across
  many topics (A3-7 was found by another lens); the lock held across consumer creation (`lmu`) and its effect on other principals' lease
  renewals not measured; the pre-authentication enrolment bucket noted as an observation only (it became A3-1); Linux and kernel-level
  properties, file ownership and symlinks, token theft and the client side belong to other lenses.
- *A3-principal-b.* Darwin arm64 only, loopback, so fsync costs differ from production. HTTP/2 not driven (the scratch transport negotiated
  HTTP/1.1); slow-trickle uploads reasoned from `server/http.go` only; thundering-herd wake-ups in `slots.acquire` under global saturation read,
  not run (needs 32 principals); read cost on logs with tens of thousands of segments not exercised (the largest log tested had 145 segments and
  37.7 million records; the `OffsetForTime` copy is inferred from a quill comment); memory beyond one 2-topic point (decision 48's 1 GiB figure
  counts bodies only and the 16 MiB store buffer per hot topic is extra: inferred from one 171 MB measurement); protected consumers pinning
  retention (lead 9) not run; no coverage-guided `go test -fuzz` on append bodies. No quill defect found. Instrumented timing builds changed
  only the scratch copy.
- *A3-relay-host.* Everything that needs a second uid (another local user holding or poisoning a lock, replacing a file in a group-writable
  directory, reading a 0644 segment) is inferred from mode bits and code; the cross-uid check to run on Linux is `sudo -u other` doing the
  rename of A3-8's restore. Linux-only behaviour (`flock` on NFS, mtime granularity of the bindings re-read for same-size in-place edits,
  `fs.protected_hardlinks` and `Create`'s link) read, not run. The hard-link fallback `createInPlace` and a lock-file pre-creation attack in a
  sticky shared directory read, not exploited. Leads 1, 2, 5, 8, 9, 10, 11, 12, 13 and 14 were not examined (lead 5 touched through A3-1).
- *A3-hostile-relay.* Client side only. The relay-side behaviour a hostile client sees belongs to other lenses. A live rotation of the
  relay's key against a real relay (decision 69's stale-connection re-pin) inferred, not run. No hostile HTTP/2 beyond the standard library's
  (RST and ping floods, SETTINGS). Not tested on Windows or non-Linux key-file semantics; the tests ran on macOS. The timing of the 5 s save
  retry not tested. The hostile relays were scripted TLS servers using the repository's own test keys, never a built relay daemon.
- *A3-records-as-input.* No lease, offset or authorization logic (leads 1 and 2); no file ownership or symlinks (lead 3); no checkpoint trust
  (lead 7); no enrolment budgets or connection capacity (lead 5); no HTTP/2 (lead 14); `quill-ship`'s reading of edge-log bytes only read for
  its logging path, not run; no Windows or non-UTF-8 terminal behaviour. Existing fuzz targets were read, not re-run for time; the lens's
  exhaustive rune sweep stands in for `FuzzPrintRecord`. It could not observe how a real terminal emulator reacts to the escape sequences of
  A3-12.

**Not covered by any lens, consolidated (reported or inferred from the above).** Model leads 4, 11, 12 and 13 have no reported result
(reference section 7). The 1024-connection and 60-enrolment totals were never measured. Nothing that needs a second uid or the Linux kernel
was run by any lens. The lenses that state their platform ran on macOS; none reports a Linux run.

**Auditors that did not return:** none. The data's `missing` list is empty.

## 7. The gate

All of this is **reported** from the gate runs the driver's agents made; the writer of this record ran none of it.

**The commit.** The task text named the tree under audit as `b171f8f` and also told the gate to run on main's HEAD, which is `0ae637f`
(`v0.1.5-78`); `b171f8f` is an ancestor of it (verified by the gate agent with `git merge-base --is-ancestor`), with 18 commits between them. The gate ran on `0ae637f`.
**The gate has not been run at `b171f8f` itself**, which was the baseline the owner's note asked to be checked. That is a gap, not a pass.

**Run 1: `FUZZTIME=20s hack/gate.sh`, fresh detached worktree at `0ae637f`, macOS. Green on the first run, exit 0, no `FAIL` in the log.** All
22 test packages ok under `go test -race -count=1 ./...` (client 78.3 s, server 81.3 s, ship 57.2 s, build 27.6 s). Steps in order: one
dependency, `gofmt`, TLS-exception markers, `go vet`, `go build`, `go vet` for `GOOS=linux` and `darwin`, `go test -race`, staticcheck v0.8.2,
deadcode v0.52.0 (empty), the fuzz targets at 20 s each, `go mod tidy` with no diff. The machine was loaded (load average 7.94 at the start,
28.40 at the end, with other `go test` processes running). **Flake accounting: none was needed**, so neither flake class of audit prompt section
4 was exercised, and the data holds no evidence on whether either rule is right. (The client crash test re-executes itself as helper
processes during the gate, so it runs concurrently with other packages' tests; reported by the gate agent from the process list.) No step was
left unrun.

**Further checks, all on `0ae637f` in a fresh worktree, macOS (reported):**

- `govulncheck` v1.9.0 (the version CI pins, `ci.yml:76`), `GOWORK=off`, for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` over `./...`:
  each printed "No vulnerabilities found." (database updated 2026-11-11). The exit codes were not captured, so the pass rests on that output.
- `go test -race -count=3 ./...`: 18 packages ok, no `FAIL`, no race report, 4:18.89. The "address already in use" crash-test flake did not
  appear.
- `build/quill-relay --dev`: four archives (linux and darwin, amd64 and arm64, 8.5 to 9.6 MB), a CycloneDX 1.5 SBOM listing quill v0.2.1 and Go
  1.27.4 with the commit, and `SHA256SUMS` (5 lines); `shasum -a 256 -c` all OK.
- The examples (producer, consumer, local) against a daemon on loopback with a port picked by binding port 0: producer 1000 records durable; consumer
  stopped after 383, restarted at 384 with no repeat; local 1 to 1000 with principal `edge`. Run as compiled binaries, not `go run`
  (examples/README.md writes `go run`; same code).
- The live tier at 3 and at 8 edges, first run each, so decision 84's three-run allowance was not needed: 3 edges, `TestLive` 101.81 s, all 11
  subtests; 8 edges, 127.68 s, all 11 subtests (container CLI version 1.7.1). `container ls -a` showed no containers before and after both runs; the
  live tier removed its own.

**What audit prompt section 4 and section 8 ask for and the data does not hold:** the gate on Linux (the owner's hosts); the crash suite (T6) "at its
full count" as a separate item; the screen of tracked files and commit messages for the names the project never uses and for hosts, addresses
and personal paths. The first two are not in the data; the third is not in the data (the writer of this record screened its own two files, section 10).

## 8. What in the audit prompt did not fit

- **The tree.** The prompt and the task name `b171f8f` as the tree under audit; main moved during the wave (commit `c251365`, the A6 record, was
  on main before the fixes; the A3-2 fix-skeptic noted the branch base moved from `b171f8f` to `c251365`). The gate was therefore run on a later
  tree (section 7).
- **The fuzz target count (corrected 2026-11-18).** The prompt says 18 fuzz targets at `v0.1.5`, and 18 is right: 18 `func Fuzz` declarations exist, and all 18 ran
  in both W2 gates and in the baseline gate (verified by the driving session from the gate logs and `git grep`; the 18 declarations were counted again by `git grep` at `84dd72f`
  for this correction, verified). This record first said that the first gate run at `0ae637f` reported 17 at 20 s each, that the fix-skeptics' runs reported 17, 19, 18, 18 and
  18 at their commits, and that the data did not reconcile 17 with 18. For the gates that was wrong: the gate ran 18, not 17. This correction settles the count for the gates only;
  it does not explain the other figures in the fix-skeptics' reports (17 and 19), which stay as reported, as does the list of differing numbers in
  [a6-format-compatibility.md](a6-format-compatibility.md).
- **One `A3-principal` lens.** The prompt names one; the run used two (a: isolation and access; b: resource abuse). Two things the prompt's
  `A3-principal` text lists have no reported result: "a mark poisoned so that a later legitimate record is skipped" and the timing of 403 against
  404 (principal-a says timing was not measured).
- **The model's file path.** The model step cited the stream table as `server/streams.go`; it is `internal/streams/streams.go`. Several line
  cites in the model data (`internal/keys/store.go` for `Issue` and the key cap, `internal/keys/keys.go:51-60` for the small-order table,
  `internal/wire/append.go:90-92` for the stream sequence bound, `cmd/quill-relay/main.go:1005`) did not land on the code they described at the
  tree and were replaced in the reference by the lines the writer found (reference section 9).
- **Reading a red gate.** Not exercised (the gate was green), so the owner's question whether the rule and its third flake class are right
  has no evidence from this wave.
- **Severity.** For A3-4 the workflow's severity field (medium) and the arbiter's text (low) disagree; for A3-1, A3-6 and A3-8 the final severity
  (low) is set without an arbiter while one skeptic rated it medium, and the data gives no reasoning. The
  prompt's wording that every CRITICAL or HIGH is reproduced was met: the one filed high (A3-4) was reproduced by the REPRODUCE skeptic and the arbiter.
- **Siblings with no id.** A3-11's fix writer and fix-skeptic each raised a sibling outside the finding's wording (the `-config` FIFO, the
  bindings FIFO); the data gives them no id (section 5).

## 9. Disclosures

- **The lens slip** (A3-stranger, section 6): a throwaway private seed was printed to that lens's own terminal output; the principal was
  revoked and the key deleted. No private key or unredeemed token appears in this record.
- **No host, address, user or local path** is named in this record or the reference; local paths are `<repo>`. The loopback listener addresses
  of the lenses' runs are not repeated (the log lines quoted above show `<addr>` or "loopback").
- **A scratch-only reproduction**: every lens and skeptic ran in a scratch copy; none edited the repository; the repository's own tests added by
  the six fixes are the only code from this wave.

## 10. What the writer of this record checked

The writer is the RECORD writer of wave W2: documents only, one commit, the two files and the index.

- **verified** (ran): `git status --short` empty before writing; the six fix commits and `b171f8f` all exist and are ancestors of HEAD
  (`git merge-base --is-ancestor`); `git describe` reads `v0.1.5-78-g0ae637f`; `git show --stat` of each fix commit, quoted in section 4; the
  new tests named in section 4 exist (`grep -rl`); `grep` finds 18 `func Fuzz` declarations at HEAD; `grep` finds the three stale "every gap is
  logged at Error" statements of A3-15 at HEAD; the `docs/protocol.md` text of A3-2 at HEAD; `codec.OpenFile` and its two call sites at HEAD;
  quill v0.2.1 `config.go:139-147` and `consumer.go:368-370`.
- **verified** (read): every `file:line` of an unfixed defect was moved from `b171f8f` to HEAD by a script over `git diff -U0 b171f8f HEAD` and
  the text at the mapped line was read against the claim it supports; some of the data's line cites did not land on the code they described
  (section 8) and were replaced by the lines found by reading.
- **not re-derived** by the writer: any lens, skeptic or fix-skeptic run. Every reproduction and figure in section 4 is the party's own,
  and is labelled so; none was paraphrased into a claim it does not make. Where two parties measured the same thing, both are given.
- **missing in the data and said so**: the raw candidate count before triage; the reason a documentation fix was held (A3-8) and a `limit` fix
  not applied (A3-13); the held reason for A3-12 that REPRODUCE refers to; the reasoning behind the final severities of A3-1 and A3-8; any
  disposition for the two prior-classed items; the gate at `b171f8f`, on Linux, and the T6 crash suite as a separate step.
- **screened** (read): the two new files and the index were searched for hosts, addresses, user names, local paths and the names the project
  never uses before the commit.
