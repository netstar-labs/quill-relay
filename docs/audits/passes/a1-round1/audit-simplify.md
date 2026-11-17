# quill-relay audit: simpler pathways

*Audit of quill-relay `f235ae5`, run 2026-11-14 to 2026-11-15 as the A1 adversarial audit. Verdicts are the skeptics' (default REFUTED; every correctness and security finding reproduced on a scratch copy). 'Fixed' names the commit on `main`. The summary and the ledger are in [audit-findings.md](audit-findings.md); what was deliberately not changed is in [audit-followups.md](audit-followups.md).*

**6 findings: 3 CONFIRMED, 0 PLAUSIBLE, 3 REFUTED.** Ranked by verdict, then severity.  

| ID | Verdict | Sev | Outcome | Title |
|---|---|---|---|---|
| F01 | CONFIRMED | low | fixed, `f713210` | Zero-value defaulting hand-rolled; cmp.Or |
| F06 | CONFIRMED | low | fixed, `0af6a90` | handleStat reads stats twice |
| F14 | CONFIRMED | low | fixed, `cbe4c6d` | Defensive checks for impossible states |
| F07 | REFUTED | low | refuted, no work | handleStreams clones whole table for one stream |
| F08 | REFUTED | low | refuted, no work | Dead ErrPayloadTooLarge mapping in topic.store |
| F09 | REFUTED | low | refuted, no work | Redundant keys.State re-check in enrol and rotate |

### F01: Zero-value defaulting hand-rolled; cmp.Or

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** fixed, `f713210`.
- **Anchors** (at the audited tree `f235ae5`): `server/http.go:97-128`, `client/client.go:193-210`, `server/server.go:173-184`, `ship/ship.go:117-131`.

**Claim.** def/dur closures and zero-default ifs are repeated in four places; cmp.Or replaces them.

**Basis.** Every stated fact checks out, with one imprecision. The closures exist in only two files, server/http.go and client/client.go. server/server.go and ship/ship.go use plain zero-test ifs. cmp.Or(x, D) is identical to the zero-test form for every int, Duration and string. The edit is a pure style refactor. cmp.Or only applies to comparable types, so the nil-func and nil-pointer defaults cannot move to it.

**Recommended fix.** Delete the def/dur closures in server/http.go:97-106 and client/client.go:193-202. Replace each call with `x = cmp.Or(x, D)`, for example `l.Records = cmp.Or(l.Records, DefaultRecords)`. Keep the statement order (Conns before ConnsPerAddress). Optionally do the same for the int, string and Duration ifs in server/server.go:167-184 and ship/ship.go:117-131 (Consumer, BatchBytes, progress, the Stream* fields and drain). Leave the nil-func defaults (now, open) as ifs, because cmp.Or does not accept func types. Add the `cmp` import where it is missing.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The claim's own severity is medium, but this is a readability cleanup that saves about 10 lines per file with no defect or risk, so low is the honest grade. The claim of "four places" is accurate only if closures and plain ifs are counted together. The closures are in two places and the ifs are in the other two. The cmp.Or form also applies only to the int, string and Duration fields, not to every default in those blocks.

### F06: handleStat reads stats twice

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** fixed, `0af6a90`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:154-160`, `server/topic.go:341-355`, `server/topic.go:345-347`.

**Claim.** handleStat calls log.Stat and t.stat, which clones resets and calls Stat again to learn one bool.

**Basis.** Every stated fact checks out against HEAD f235ae5. handleStat (server/read.go:154) calls log.Stat(). It then calls t.stat() (server/read.go:160) only to read .DedupIncomplete. t.stat() (server/topic.go:341-355) takes t.mu and computes DedupIncomplete from t.table.IncompleteAt and cfg.now() (lines 345-347). It also does table.Len() and slices.Clone(t.resets) (348-349), and calls t.log.Stat() a second time (351-352).

**Recommended fix.** In server/topic.go add a helper, for example: func (t *topic) dedupIncomplete() bool { t.mu.Lock(); defer t.mu.Unlock(); return t.dedupIncompleteLocked() }. Put the table-nil check and the expression from lines 345-347 in a dedupIncompleteLocked method that returns false when t.table is nil. Have topic.stat() use dedupIncompleteLocked, and change read.go:160 to t.dedupIncomplete(). handleStat then takes the log lock once, and t.mu once for a short, log-free section. It also stops cloning resets and walking the table for a single bool.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The redundancy is real, but the impact is small. /stat is a rarely called control route, and the second Log.Stat is a short critical section. It also runs under t.mu, so it adds a lock-order nesting (t.mu then l.mu) that the fix removes. Treat it as a tidy-up, not a performance fix. The "contended under append load" scenario is a plausible inference I did not benchmark. One nuance: t.stat() locks t.mu separately from c.log() (http.go:364), so the existing code was already not a single atomic snapshot. The fix does not change that.

### F14: Defensive checks for impossible states

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** fixed, `cbe4c6d`.
- **Anchors** (at the audited tree `f235ae5`): `server/topic.go:345-350`, `server/server.go:342-353`, `server/server.go:269-276`, `server/serve.go:48-53`.

**Claim.** topic.stat nil-table guard and ConnContext type assertion guard unreachable states.

**Basis.** Both guards cover states that no code path in the repo or in net/http can produce. Removing them preserves behaviour in every reachable state. One qualification: the ConnContext guard fails soft, and a direct assertion would turn a future violation into a process crash (see note). (1) topic.stat nil-table guard.

**Recommended fix.** In server/topic.go stat(), remove the `if t.table != nil {` wrapper and keep the four body lines (IncompleteAt, DedupIncomplete, Streams/Evicted/Expired, Resets) unconditional. In server/serve.go ConnContext, replace the `if tc, ok := c.(*tls.Conn); ok { c = tc.NetConn() }` block with `return context.WithValue(ctx, connKey{}, c.(*tls.Conn).NetConn())`. Do not touch the `t.log != nil` check in stat() or the comma-ok `.(*limitConn)` in http.go:292. The first is a real reopen state. The second serves tests and handler use without Serve.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Confidence is high for the table guard, which is pure dead code. It is high but less clear-cut for the ConnContext guard, for two reasons. First, the direct assertion changes the failure mode of a future violation. `http.Server.Serve` calls ConnContext in its accept loop (net/http/server.go:3599), outside the per-connection goroutine's recover, so a failed assertion would crash the whole process instead of quietly storing the raw conn. That cannot happen today, but if the owner wants fail-soft behaviour for a future non-TLS serve path, keep the comma-ok form and delete only the table guard. Se [...]

### F07: handleStreams clones whole table for one stream

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:215-239`, `internal/streams/streams.go:172-182`, `client/stream.go:130-141`.
- **Decisions touched:** 14, 58.

**Claim.** With ?id= the handler clones and sorts all streams instead of using Table.Get.

**Why refuted.** The claim's central fact is wrong. The handler does not clone the whole table: Table.Of copies only the authenticated principal's streams, and it does so once per request. The mechanism (clone and sort that principal's streams under t.mu, then filter) is real. But the claimed scenario of each State() call doing this is overstated, because the only caller runs once at shipper start.

### F08: Dead ErrPayloadTooLarge mapping in topic.store

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/topic.go:192-194`, `server/topic.go:121-127`, `server/topic.go:216-217`, `server/topic.go:34-35`.
- **Decisions touched:** 20, 35, 40, 50.

**Claim.** The errors.Is(quill.ErrPayloadTooLarge) branch cannot fire given the pre-check and batch splitting.

**Why refuted.** The branch is unreachable against the pinned real quill v0.2.1, so the claim's reachability facts hold. I still refute it as a simplify. The branch is the only guard on two constants the relay hand-mirrors from quill, and no test shows that deleting it preserves behaviour. If the mirror drifts, deletion turns a client 413 into a retried 500, which breaks decision 20. I did not run anything.

### F09: Redundant keys.State re-check in enrol and rotate

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** simplify. **Found by:** A-simplify.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/enrol.go:84-87`, `server/enrol.go:119-122`, `server/http.go:280-283`, `server/enrol.go:17-23`, `server/keys.go:131-135`.

**Claim.** handleEnrol and handleRotate re-check keys.State for an error already ruled out, leaving unreachable 401 branches.

**Why refuted.** The factual premise holds: the two 401 branches are unreachable through Handler. The proposed fix is not a simplification, though, because it keeps the same dead error branch and adds a context key. I refute it as a simplify finding. I did not run anything. Why the branches are dead: - keys.State is a pure function of *tls.ConnectionState (internal/keys/keys.go:176-181).
