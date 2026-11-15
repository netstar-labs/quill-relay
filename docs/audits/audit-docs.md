# quill-relay audit: documentation against code

*Audit of quill-relay `f235ae5`, run 2026-11-14 to 2026-11-15 as the A1 adversarial audit. Verdicts are the skeptics' (default REFUTED; every correctness and security finding reproduced on a scratch copy). 'Fixed' names the commit on `main`. The summary and the ledger are in [audit-findings.md](audit-findings.md); what was deliberately not changed is in [audit-followups.md](audit-followups.md).*

**13 findings: 11 CONFIRMED, 0 PLAUSIBLE, 2 REFUTED.** Ranked by verdict, then severity.  

| ID | Verdict | Sev | Outcome | Title |
|---|---|---|---|---|
| F38 | CONFIRMED | low | fixed, `bfa569d` | Order of checks not followed on lease/register/delete |
| F51 | CONFIRMED | low | fixed, `2cbbc03` | SIGHUP silently ignores stream settings and key_grace |
| F52 | CONFIRMED | low | fixed, `d693476` | FlushBytes is constant 8 MiB, not tied to body limit |
| F53 | CONFIRMED | low | fixed, `836307d` | Decision 47 still states Serve takes *tls.Config |
| F54 | CONFIRMED | low | fixed, `9e8b6b5` | Fingerprint wording survives after decision 64 |
| F55 | CONFIRMED | low | fixed, `77a7b35` | scope.md G6 and review.md omit the record-at-mark check |
| F56 | CONFIRMED | low | fixed, `6300656` | Executive summary overstates exactly-once and rewind detection |
| F57 | CONFIRMED | low | fixed, `a515e42` | protocol.md commit answer omits that lag may be absent |
| F59 | CONFIRMED | low | fixed, `c8d8b27` | max_payload_bytes default doc wrong; -check misses quill validation |
| F60 | CONFIRMED | low | fixed, `07bc9b9` | SIGHUP topics and limits are not independent parts |
| F61 | CONFIRMED | low | fixed, `c1308d1` | Baselines blame 64 request slots but benchmark lifts to 256 |
| F58 | REFUTED | low | refuted, no work | README says v0.1.0 untagged; baselines say tagged |
| F62 | REFUTED | low | refuted, no work | README misdescribes internal/streams |

### F38: Order of checks not followed on lease/register/delete

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** C-status, D-weighted.
- **Outcome:** fixed, `bfa569d`.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:104-129`, `server/lease.go:260-275`, `server/lease.go:187-199`, `docs/protocol.md:522-541`, `docs/protocol.md:537-540`, `server/lease.go:105-123`.
- **Decisions touched:** 46, 55.

**Claim.** protocol.md puts 403 before 404 and 413/400, but handleLease and unleased check name, read body and protect value before allow.

**Basis.** Every stated fact checks out. protocol.md "The order of checks" lists 403 at step 5, 404 unknown_topic at step 6, and 413/400 for body size then content at step 7, and it says a request is refused by the first of these that applies. The code differs on three routes, and I ran it to confirm. handleLease, and unleased (used by register and delete), run consumerName (400 on a bad name) first.

**Recommended fix.** Amend docs/protocol.md "The order of checks" to say that on the consumer routes the consumer name (400) is checked first. On lease and register, the body (413, then 400) and the protect value (400) are also checked before authorisation (403), because the Authorizer is asked whether the request changes protection and the answer is in the body. Authorisation still precedes the topic lookup (404), so the guarantee that matters is unchanged. Also fix the comment on c.allow at server/http.go:347, which says it is the first thing every handler does. No code change. Behaviour is unchanged, and no test needs to change.

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** I tried to refute the finding. The only refuting evidence would be an earlier authorisation in a wrapper, or a decision that fixes the order. I found neither: route() and Handler() never call allow, and decisions 46 and 55 only require authorisation before the topic lookup. The leak is small: a forbidden caller can see whether its body or name is well-formed, but not whether the topic exists, since 403 still precedes 404. Making the code authorise first would not be free for lease and register. It would need an authorisation call before the body is read and another after, or a call that treats [...]

### F51: SIGHUP silently ignores stream settings and key_grace

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** fixed, `2cbbc03`.
- **Anchors** (at the audited tree `f235ae5`): `internal/config/config.go:33`, `internal/config/config.go:37`, `internal/config/config.go:41-45`, `cmd/quill-relayd/main.go:170-176`, `cmd/quill-relayd/main.go:185-188`, `server/server.go:248`, `server/keys.go:86-104`, `docs/userguide.md:236-239`, `docs/design/decisions.md:34`.

**Claim.** Reference and reload log do not say stream and grace settings change only at restart.

**Basis.** Every stated fact checks out against HEAD, but the severity is overstated: the user guide already documents the restriction. (1) Restart-only is real. `server.Reload` replaces only topics and limits (server/server.go:247-312). The stream settings are read from `s.cfg` fixed at `New`, e.g. StreamTTL at server/topic.go:301, 329 and 347.

**Recommended fix.** Minimal fix: append ' It changes only at a restart.' to the doc tags of streams_per_principal, stream_idle, stream_ttl, checkpoint_interval and key_grace in internal/config/config.go:41-45. Then regenerate docs/reference.md with `go run ./cmd/quill-relay reference > docs/reference.md`, because the staleness test at cmd/quill-relay/main_test.go:513 requires it. Optionally, extend the `fixed` list at cmd/quill-relayd/main.go:170-172 with these five fields so the reload log warns on a difference. That second part only adds a log line and does not affect any client-visible behaviour. It is not needed to fix the documentation gap. The four timeouts have the same gap in the log, so treat them the [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The claim's wording 'Reference and reload log do not say' is accurate. The scenario's 'silently' is overstated: docs/userguide.md:239 documents it. The optional reload warning would compare against `was`, which is the startup config and is never updated. It would therefore repeat on every SIGHUP while the file differs, which is the same as the existing listen/root/access warnings.

### F52: FlushBytes is constant 8 MiB, not tied to body limit

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted, D-rest.
- **Outcome:** fixed, `d693476`.
- **Anchors** (at the audited tree `f235ae5`): `docs/design/decisions.md:83`, `server/topic.go:27-32`, `server/topic.go:70-75`, `server/http.go:26`, `server/http.go:107-108`, `internal/config/config.go:66`, `docs/architecture.md:75`, `docs/userguide.md:263`, `server/topic.go:32`, `server/topic.go:70`, `server/topic.go:187`.
- **Decisions touched:** 75.

**Claim.** Decision 75 and architecture.md say the flush threshold exceeds the largest request, but it is 2*DefaultBodyBytes regardless of limits.body_bytes.

**Basis.** Every fact holds, and I ran a quill-level reproduction. relayFlushBytes is the constant 2*DefaultBodyBytes (8 MiB, server/topic.go:32). newTopic applies it whenever the topic sets no FlushBytes (server/topic.go:70-71). Limits.BodyBytes is operator-configurable and validated only for being non-negative (server/http.go:91, defaulted at :107-108), so it can exceed 4 MiB. Nothing derives FlushBytes from it.

**Recommended fix.** Reword the docs only, with no code change. In decisions.md:83 and architecture.md:75-79, say FlushBytes is a fixed 8 MiB (twice the default 4 MiB body limit) and is not derived from limits.body_bytes. Say that one default-sized request stays below it, but several queued requests, or a body_bytes of 8 MiB or more, can still make quill flush inline under the topic lock. Say that an operator who raises body_bytes should set the topic's flush_bytes above the largest request plus whatever is queued. Replace 'never'/'no append' with 'normally does not'. Adjust userguide.md:263 to say '8 MiB (a fixed figure, not tied to body_bytes)'. Deriving FlushBytes from Limits.BodyBytes in code would change me [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** The claimed severity of medium looks too high. The failure only costs an fsync inside the topic lock on large-body deployments, which is a performance cost and affects neither correctness nor durability. The finding's scenarios are right. The first needs an operator to raise body_bytes to 8 MiB or more. The second needs two or more large (about 4 MiB) requests queued in the same linger window, which is unusual because the measured workloads were 100-record requests. Scratch files are in /Users/mac/Development/nslabs/quill-relay/.audit/repro/F52/ (go.mod, go.sum, main.go); the repo's tracked fi [...]

### F53: Decision 47 still states Serve takes *tls.Config

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** fixed, `836307d`.
- **Anchors** (at the audited tree `f235ae5`): `docs/design/decisions.md:55`, `docs/design/decisions.md:71`, `server/serve.go:26`.
- **Decisions touched:** 47, 63.

**Claim.** Decision 47 conflicts with decision 63 and the code.

**Basis.** Decision 47 states a signature that decision 63 and the code contradict, and nothing in the doc marks 47 as superseded. Every fact in the claim checks out. The embedder compile error is inferred from the signature mismatch, not compiled.

**Recommended fix.** In docs/design/decisions.md, edit row 47. Change the signature to `(*Server).Serve(net.Listener)` and say that the TLS configuration is the Keys' own (`Keys.TLSConfig`), with MinVersion raised to 1.3. Add \"(revised by decision 63)\" to the status or decision text, following the style of decision 57's \"(it revises decision 9)\". Optionally add \"(it revises decision 47)\" to row 63's status. Edit docs only; do not touch server/serve.go.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The fix writes down a change that decision 63 already made and the code already implements, so it does not contradict an accepted decision. Row 47 would be reworded, but only to match row 63, which is also Accepted. That is why I classed it docs-to-match-code rather than revises-accepted-decision. If the owner wants accepted rows left untouched, adding the \"revised by 63\" note alone is the minimum. The claim says an embedder would hit a compile error. That is plausible only for a reader who relied on row 47 and not on the code or godoc. The godoc at server/serve.go:20-22 is correct, so sever [...]

### F54: Fingerprint wording survives after decision 64

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** fixed, `9e8b6b5`.
- **Anchors** (at the audited tree `f235ae5`): `docs/design/decisions.md:35`, `docs/design/decisions.md:72`, `docs/design/auth-options.md:57`, `docs/design/auth-options.md:76`, `cmd/quill-relay/main.go:76`, `internal/keys/file.go:244-249`.
- **Decisions touched:** 27, 64.

**Claim.** Decision 27 and auth-options.md still say fingerprint.

**Basis.** Verified by reading the files. Decision 27 (decisions.md:35), auth-options.md:57 and auth-options.md:76 still say "fingerprint". Decision 64 (Accepted 2026-11-13) says a key is named by its 64-hex public half and "There is no separate fingerprint". The code agrees with decision 64: the token carries the key itself as Pin, and revoke takes a key or a principal. Two parts of the claim are off.

**Recommended fix.** Edit three sites only. docs/design/decisions.md:35: "the relay key's fingerprint" becomes "the relay's key (its 64-hex public half, decision 64)". docs/design/auth-options.md:57: "the relay key's fingerprint" becomes "the relay's key", and "verifies the relay against the fingerprint" becomes "verifies the relay against that key". docs/design/auth-options.md:76: "<principal|fingerprint>" becomes "<principal|key>". Optionally change auth-options.md:58 to "key" as well. Do NOT edit decisions.md:72, which is decision 64 and must keep the word. This aligns decision 27's wording with decision 64 and does not contradict any Accepted row. No code changes, so behaviour is byte-for-byte unchanged.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Confirmed as stale wording with low impact. The failure scenario is weaker than the claim suggests. The revoke command rejects a computed fingerprint, but with a clear 'nothing is bound or issued' error, and no tool outputs a fingerprint, so only an operator who follows auth-options.md:76 literally and hashes the key is affected. The claim's anchor at decisions.md:72 is mis-cited, because it is decision 64 itself and correct. The blanket 'replace fingerprint with key' fix must exclude that row.

### F55: scope.md G6 and review.md omit the record-at-mark check

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** fixed, `77a7b35`.
- **Anchors** (at the audited tree `f235ae5`): `docs/design/scope.md:59`, `docs/design/review.md:57-58`, `docs/design/decisions.md:66`, `ship/ship.go:210-214`, `ship/ship.go:334`, `docs/userguide.md:178-180`.
- **Decisions touched:** 58, 9.

**Claim.** They describe rewind detection as mark-above-head only; decision 58 and the shipper also compare the record at the mark.

**Basis.** Every fact in the claim checks out against the code and docs. scope.md G6 and review.md describe detection only as the relay's mark being above the edge head. Decision 58 (Accepted 2026-11-13) and the shipper also compare a CRC-32C of the record at the mark, so the two docs are an incomplete statement of what the code does.

**Recommended fix.** Edit two docs and leave the code alone. In scope.md G6, change 'because the relay's high-water mark for the stream is above the edge head' to 'because the relay's high-water mark for the stream is above the edge head, or the record the relay stored at its mark differs from the edge log's record at that sequence (a CRC-32C compare, decision 58)'. Make the same addition in review.md:57-58, for example 'from the stream's high-water mark, which is then above the edge head, or from a checksum of the record at the mark when the head has passed it (decision 58)'. Do not copy decision 58's 'at start' wording. The shipper checks at start and on every acknowledgement, as the userguide says. Optionally [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Confidence is high that the finding is real. The failure scenario (a reader concludes writes past the mark go undetected) is plausible only for someone who reads G6 alone. The userguide, decision 58 and the audits already carry the full story, and G6's headline 'Rewind is never silent' is true except in the two limits decision 58 lists. Severity stays low. Because only prose changes, no test or wire-format impact follows. Reading only, I confirmed that RewoundError carries a Differs flag at ship/ship.go:213. I did not check that the userguide or the CLI message distinguishes the two cases.

### F56: Executive summary overstates exactly-once and rewind detection

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted, D-rest.
- **Outcome:** fixed, `6300656`.
- **Anchors** (at the audited tree `f235ae5`): `docs/executive-summary.md:8`, `docs/executive-summary.md:17`, `docs/executive-summary.md:19`, `docs/design/scope.md:49`, `docs/design/scope.md:59`, `docs/design/decisions.md:22`, `docs/design/decisions.md:66`, `docs/audits/untestable-without-x.md:17`, `ship/ship.go:189`, `ship/ship.go:210`, `server/read.go:244`.
- **Decisions touched:** 14, 58, 57, 9.

**Claim.** Summary says exactly once and restored backups are not mistaken, without stream_ttl, eviction, dedup-incomplete, reset, lost-buffer and identical-record-at-mark caveats.

**Basis.** Every fact checks out against the repo at HEAD. docs/executive-summary.md:8 says "each exactly once". Row 17 says "A record is stored once ... A sender may retry anything ... the relay recognises what it already has". Row 19 says "The shipper stops and asks for a decision before it would let new records be skipped". None of these carries a caveat. The project's own documents state the caveats.

**Recommended fix.** Edit docs/executive-summary.md only. The change touches no code, so it is behaviour-preserving, and it brings the summary into line with the accepted G2, decisions 14 and 58, and untestable-without-x.md. (1) Line 8: replace "each exactly once" with "each stored at most once per stream the relay still remembers". (2) Row 17: change to "A record is stored at most once per remembered stream", with the note "A sender may retry anything, through crashes of either end, while the relay still remembers the stream (7 days idle by default; an evicted or expired stream is stored again; after a rebuild from a truncated log, dedup may be incomplete)". (3) Row 19: change to "A restored backup is detected [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The finding is correct as a docs-only overstatement. I rate it low, not medium, because the project's own design, user guide and audit documents state each caveat accurately and the code behaves as those documents say. The one inaccuracy in the claim's list is the lost-buffer caveat, which the summary already carries at lines 24-25. The fix does not contradict any Accepted decision. It aligns the summary with G2 and decisions 14 and 58.

### F57: protocol.md commit answer omits that lag may be absent

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** fixed, `a515e42`.
- **Anchors** (at the audited tree `f235ae5`): `docs/protocol.md:240`, `docs/protocol.md:187`, `internal/wire/control.go:46-49`, `server/lease.go:220-224`.

**Claim.** OffsetResponse.Lag is omitempty so a commit at head answers without lag.

**Basis.** Every fact in the claim holds, and the doc fix is behaviour-preserving. OffsetResponse.Lag is tagged `json:"lag,omitempty"`, and the commit handler returns it. A commit that leaves the consumer at head+1 has lag 0, so the field is omitted. docs/protocol.md:240 shows only `{"offset":42,"lag":8}` and never says lag can be missing. The lease answer is documented as always carrying lag.

**Recommended fix.** Edit docs/protocol.md:240 to say that `lag` is absent when it is 0, that is, when the committed offset is head+1, and that a client reads a missing `lag` as 0. Optionally add the same note to the GET …/offset?time= row at line 187, which never carries lag. Make no code change. Dropping omitempty would alter the wire format and the pinned test at control_test.go:20.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** One imprecision in the claim: 'a commit at head' really means a commit to head+1, the next sequence to be written. That is the only state where lag is 0 here, because commits are bounded to the first retained sequence through head+1. The fix is a one-sentence docs change.

### F59: max_payload_bytes default doc wrong; -check misses quill validation

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-rest.
- **Outcome:** fixed, `c8d8b27`.
- **Anchors** (at the audited tree `f235ae5`): `docs/reference.md:315`, `internal/config/config.go:58`, `server/server.go:314`, `cmd/quill-relayd/main.go:145`, `docs/reference.md:287`, `docs/userguide.md:64`.
- **Decisions touched:** 79.

**Claim.** Reference says 64 MiB but the ceiling is 64 MiB-32, and server.Check does not run quill validation so -check passes configs the daemon refuses.

**Basis.** Both facts hold in the code and I reproduced them with built binaries. (1) The documented default "64 MiB" is really 64 MiB minus 32 bytes (67108832). quill defines maxFrameBody = 64<<20 (codec.go:29) and maxPayloadBytes = maxFrameBody-32 (codec.go:34). This is exported as quill.MaxPayloadBytes (config.go:182) and is the default and ceiling (config.go:213-214, 258-259).

**Recommended fix.** Docs only. (a) Change the doc tag at internal/config/config.go:58 to "(64 MiB minus 32 bytes, 67108832, which is also the ceiling)". Regenerate docs/reference.md:315, because the reference is generated from those tags (decision 79). (b) Reword docs/reference.md:287 and the quill-relayd usage text, and fix the server.Check comment at server/server.go:312-313, to say that -check validates the file, key files, access file and the relay's own rules, but not quill's per-log limits, which are checked when each log opens at start. Optionally add a sentence to docs/userguide.md:64 that -check does not open the logs. Do not add a quill dry-run to Check. quill exposes no validator, and opening a log w [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The finding is correct on both facts, but "medium" overstates it. The mismatch is 32 bytes in a default that nobody sets by hand, and the failure is a loud, immediate exit 1 at start before any traffic is served. The only misleading part is the over-implication that -check equals "New would accept". A docs fix preserves all behaviour. A code fix would either contradict accepted decision 79 or require duplicating quill's rules in the relay. The reproduction artifacts (binaries, key, config, root dir) are left under /Users/mac/Development/nslabs/quill-relay/.audit/repro/F59.

### F60: SIGHUP topics and limits are not independent parts

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-rest.
- **Outcome:** fixed, `07bc9b9`.
- **Anchors** (at the audited tree `f235ae5`): `docs/userguide.md:234`, `docs/userguide.md:242`, `cmd/quill-relayd/main.go:187`, `server/server.go:196`, `server/server.go:227`.

**Claim.** Userguide says each part stands alone, but topics and limits are one Reload call and a bad topic blocks the limits.

**Basis.** Every stated fact checks out in the code and the doc. The userguide says each part stands alone, and its table lists topics and limits as separate rows. The daemon applies topics and limits in one s.Reload call, and that call is all-or-nothing, so a bad topic leaves the limits unchanged. The accurate wording is "access rules" and "keys" independent, "topics + limits" one part.

**Recommended fix.** In docs/userguide.md:242-244, reword so the parts are access rules, the relay's keys, and topics together with limits. For example: 'The access rules, the relay's keys, and the topics together with the limits are applied as three parts. One that cannot be applied is logged as an error and left as it was, and the rest is applied. The topics and the limits are one part: if a new topic cannot be opened or a limit is invalid, neither the topic changes nor the limits are applied until the file is fixed.' Optionally make the same change to the comment at cmd/quill-relayd/main.go:161-163. This is a docs and comment change only, with no code edit.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Severity low is right: this is a doc inaccuracy, the failure is logged loudly ('reload: the topics and limits were not changed', main.go:182,187), and the all-or-nothing code behaviour is intended, tested and documented in the Reload doc comment. Splitting topics from limits in code would be a behaviour change and a design question, not part of this finding. The finding's 'verified' label was not backed by a live SIGHUP run, but code reading and the existing tests confirm it. The audit-copy dirs under .audit/repro hold the same doc text, which I ignored as evidence.

### F61: Baselines blame 64 request slots but benchmark lifts to 256

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** docs. **Found by:** D-rest.
- **Outcome:** fixed, `c1308d1`.
- **Anchors** (at the audited tree `f235ae5`): `docs/audits/benchmark-baselines.md:38`, `client/bench_test.go:51`, `client/bench_test.go:54`, `server/http.go:141`.

**Claim.** benchmark-baselines.md attributes latency to queueing for 64 slots, but the bench uses 256 and slots refuse rather than queue.

**Basis.** Verified by reading the code at HEAD. The doc says that at 100 senders of 100 records "the requests are also queueing for the relay's 64 request slots". The benchmark's relay is built with Limits{Concurrent: 256}, so the bound is not 64 there. And the slot mechanism refuses rather than queues, so no request waits on a slot at any bound. 100 senders, each with one request in flight, are always under 256.

**Recommended fix.** Edit docs/audits/benchmark-baselines.md lines 38-40. Drop the claim about queueing for 64 request slots, and either say nothing about slots or state that the benchmark lifts the bound to 256 and that slots refuse rather than queue. Suggested wording: "At 100 senders of 100 records the requests also contend for the topic's lock, which is where the rest of the 86 ms goes. (The benchmark lifts the relay's request bound to 256; a full bound refuses with 503, it does not queue.)" Do not extend the attribution beyond the lock unless it is measured, because the doc gives no measurement for it either.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** One caveat on the 86 ms attribution. The doc says the rest of the 86 ms goes to slot and lock waiting, but that was never measured, so only the slot half is shown wrong here. The topic-lock half remains an unmeasured inference and may deserve its own label. The doc's header says the figures were taken at commit 7262962 plus the benchmark file; I did not check whether the 256 lift was in the benchmark at that time, because history is off-limits. At HEAD the benchmark does lift it, and the doc describes the HEAD benchmark's repeat command.

### F58: README says v0.1.0 untagged; baselines say tagged

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** docs. **Found by:** D-weighted.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `README.md:7-9`, `docs/audits/benchmark-baselines.md:76`, `docs/design/decisions.md:90`.
- **Decisions touched:** 82.

**Claim.** README, benchmark-baselines.md and decision 82 disagree on whether v0.1.0 is tagged.

**Why refuted.** The three texts do not contradict each other. The README is accurate about the tree today: no tag exists. Decision 82 and the baselines line state the basis on which the tag will be made. They do not claim that a tag exists now. The only residue is loose present-tense wording in the baselines line, which is below the bar for a finding.

### F62: README misdescribes internal/streams

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** docs. **Found by:** D-rest.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `README.md:56`, `internal/streams/streams.go:1`, `server/rebuild.go:45`.

**Claim.** README says streams does checkpoint and rebuild by scan; it has neither.

**Why refuted.** The claim "it has neither" is false as stated. internal/streams contains the in-memory halves of both checkpoint and rebuild. Only the file I/O and the log scan live in server. The README row is a loose summary that matches the package's own doc comment, so it is not a misdescription that would send a reader to the wrong place.
