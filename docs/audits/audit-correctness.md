# quill-relay audit: correctness, security and optimisation

*Audit of quill-relay `f235ae5`, run 2026-11-14 to 2026-11-15 as the A1 adversarial audit. Verdicts are the skeptics' (default REFUTED; every correctness and security finding reproduced on a scratch copy). 'Fixed' names the commit on `main`. The summary and the ledger are in [audit-findings.md](audit-findings.md); what was deliberately not changed is in [audit-followups.md](audit-followups.md).*

**28 findings: 23 CONFIRMED, 1 PLAUSIBLE, 4 REFUTED.** Ranked by verdict, then severity.  

| ID | Verdict | Sev | Outcome | Title |
|---|---|---|---|---|
| F29 | CONFIRMED | high | fixed, `af5c0c3` | Revoke misses rotated keys once an intermediate key is pruned |
| F34 | CONFIRMED | medium | fixed, `7b4d921` | scan drops read records on non-gap error |
| F44 | CONFIRMED | medium | fixed, `6ca60ae` | consume alone can read topic records; docs require read |
| F17 | CONFIRMED | low | fixed, `a1cc8e7` | wire.DecodeError is a weaker strict decoder |
| F24 | CONFIRMED | low | fixed, `21ade62` | Adopted unfsynced tail acked as durable after reopen |
| F26 | CONFIRMED | low | fixed, `3c33f24` | topic.close writes checkpoint without ckmu |
| F27 | CONFIRMED | low | fixed, `5b3674a` | Reload can register a topic after Close |
| F28 | CONFIRMED | low | fixed, `e098652` | Shipper.Reset underflows on offset 0 |
| F31 | CONFIRMED | low | fixed, `8de40e7` | Rotate spam stalls key lookups and floods logs |
| F32 | CONFIRMED | low | fixed, `3921795` | client.Enrol deletes key file on ambiguous outcomes |
| F35 | CONFIRMED | low | fixed, `5e2c7ce` | Handler panic gives no JSON body and Debug-only log |
| F36 | CONFIRMED | low | fixed, `8a33bc5` | Unclean paths get non-JSON 307 |
| F37 | CONFIRMED | low | fixed, `eae8df8` | Client cancel during fsync wait counted as 500 storage |
| F39 | CONFIRMED | low | fixed, `5b90d15` | Reader.readWait ignores Retry-After |
| F40 | CONFIRMED | low | fixed, `923a564` | limit=0 returns one record, docs say relay's limit |
| F41 | CONFIRMED | low | fixed, `badd71f` | Reset body without `to` resets mark to 0 |
| F42 | CONFIRMED | low | fixed, `0c33bf5` | Lease release without header takes a new lease |
| F45 | CONFIRMED | low | fixed, `b54393f` | Full-length waiting read outlives the lease |
| F46 | CONFIRMED | low | fixed, `eb56c3c` | handleLease can store a lease on a retired log |
| F47 | CONFIRMED | low | fixed, `d5e9bd0` | Consumers are unbounded; quill never deletes lock files |
| F48 | CONFIRMED | low | fixed, `e7ba68d` | Post-wait read held outside request slots |
| F49 | CONFIRMED | low | fixed, `a3c7f0b` | Client preallocates from response frame count |
| F50 | CONFIRMED | low | fixed, `9e1d8f0` | signal.NotifyContext leaves CLI verbs and daemon uninterruptible |
| F25 | PLAUSIBLE | low | deferred (PLAUSIBLE, not reproduced) | Ahead-of-log checkpoint removal not durable |
| F13 | REFUTED | low | refuted, no work | Key rotation grace default applied twice |
| F30 | REFUTED | low | refuted, no work | Enrolment starved by shared budgets |
| F33 | REFUTED | low | refuted, no work | Bindings file and directory trusted without mode/owner check |
| F43 | REFUTED | low | refuted, no work | DELETE of nonexistent consumer leaves lock file; ENOENT misreported |

### F29: Revoke misses rotated keys once an intermediate key is pruned

- **Verdict:** CONFIRMED. **Severity:** high. **Dimension:** security. **Found by:** C-enrol, D-weighted.
- **Outcome:** fixed, `af5c0c3`.
- **Anchors** (at the audited tree `f235ae5`): `internal/keys/store.go:278`, `internal/keys/store.go:398-418`, `internal/keys/store.go:355-361`, `internal/keys/store.go:393-411`, `internal/keys/store_test.go:333-366`, `docs/design/decisions.md:76`, `docs/userguide.md:324`, `docs/protocol.md:434`, `cmd/quill-relay/main.go:822-825`.
- **Decisions touched:** 68.

**Claim.** Store.Revoke follows RotatedFrom only through bindings still in the file; pruning an expired intermediate key breaks the chain, contradicting decision 68 and the docs.

**Failure scenario.** Chain A->B->C; after grace A and B are pruned; revoke A reports nothing bound (verified by CLI and scratch copy) while C stays authenticated.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F29 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./internal/keys -run TestF29 -count=1 -v`
- Observed:

```
bindings in file: 2
C before revoke: "edge-07" true
Revoke(A) removed 0, err <nil>
C after revoke(A): "edge-07" authenticated=true
f29_test.go:44: C survives revocation of A
--- FAIL: TestF29MiddleKeyPruned
```

- Program: In-package test internal/keys/f29_test.go in the scratch copy, using the existing helpers newClock, openStore (grace 1h) and newKey: c := newClock(); s := openStore(t, t.TempDir(), c) _, a := newKey(t); s.Bind(a, "edge-07", "op") rotate := func(from ID) ID { secret,_ := s.Issue("edge-07","rotation",time.Minute,&from); _,to := newKey(t); s.Redeem(to, secret); return to } b := rotate(a) c.advance(2*time.Hour) // A expires cc := rotate(b) // this write prunes A c.advance(2*time.Hour) // B expires s.Bind(<fresh key>, "other", "op") // any write prunes B n, _ := s.Revoke(a.String()) // n == 0 _, ok, _ := s.Lookup(cc) // ok == true, so C is still authenticated
- Not executed: The CLI path (quill-relay enrol revoke) and the live relay were not run. The CLI prints 'nothing is bound' purely because n==0, as read at main.go:822-825.

**Recommended fix.** In Store.change, right after the expiry pass at store.go:278, repoint children of each pruned binding before deleting it. For each expired binding e, any binding whose RotatedFrom == e.Key gets RotatedFrom = e.RotatedFrom. If e.RotatedFrom is nil, there is no root to point to and the child is left alone. The pruned key must be matched before it is dropped, and chains must be handled in order, for example by repeating until stable or by resolving the root first. A dangling RotatedFrom (pointing at an absent key) is already handled, because Revoke accepts a named key that is not bound. The file format is unchanged. Limitation: this protects revocation of the chain root, which is the stolen key [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** A late revocation (more than the 24h grace after the theft) is realistic. The thief controls the timing of the chain and the key that is left, C, never expires. The failure is silent. The CLI reports 'nothing is bound' and the operator may conclude the key was already gone. Severity is high rather than critical because it needs a stolen key, a two-step rotation, a prune of both older keys, and an operator revoking the root rather than the principal. Revoking the principal still works (store.go:413). The documented workaround is not mentioned anywhere in the docs.

### F34: scan drops read records on non-gap error

- **Verdict:** CONFIRMED. **Severity:** medium. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `7b4d921`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:118-129`, `server/read.go:104-109`, `quill@v0.2.1/read.go:194-203`, `quill@v0.2.1/read.go:255-262`.

**Claim.** scan() forgives only GapError when n>0; other errors discard good frames and return 500.

**Failure scenario.** Segment B unopenable after 100 good records; reader retries same from forever and is wedged. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F34 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF34 -count=1 -v`
- Observed:

```
scan: bytes=3959 n=37 err=open .../t/0000000001.log: permission denied
quill.Read: n=37 err=<nil>
--- PASS: TestF34
```

- Program: In-package test server/f34_test.go in the copy. It opens a real quill log (SegmentBytes 4<<10, SyncAppends) and appends 200 100-byte records across 6 segments. It chmods the second segment file (0000000001.log) to 0, which makes open fail with EACCES, an I/O error and not a GapError. It then calls scan(quillLog{l}, 1, 1000, 1<<20) and, for comparison, l.Read(1, 1000). scan returns 37 good records (3959 bytes) together with a non-nil non-gap error, which handleRead discards (read.go:104-109) and which classify turns into a 500. quill's own Read returns the same 37 records with a nil error.
- Not executed: The full HTTP handler path (500 status on the wire) was not run end to end. It follows from reading handleRead and classify. The client retry loop was not run either; a retry from the same `from` calls the same scan on the same files, so it fails the same way while the fault persists.

**Recommended fix.** In scan, after log.Scan returns, treat any error as deferred once n>0: set err = nil and return the frames. Log the cause once, rate-limited, because the next read starts at the failing sequence and meets the error again (or does not, if it was transient). Do not swallow quill.ErrFailed or ErrClosed, so t.fail still reopens the topic. If Scan may return those after records, keep them as returned errors or confirm that the next read at the head reports them. Add a fake-log test using the topicLog seam (a Scan that delivers k records then returns an I/O error) asserting 200 with k frames, and a second test asserting the error is returned when n==0. The fix turns a 500 into a 200 with a short b [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The failure is confirmed. The "reader wedged forever" wording is overstated. With a persistent fault the reader still cannot get past segment B after the fix. The gain is that the good records before B are delivered. Transient I/O faults (EMFILE, EACCES briefly) and ErrCorrupt in a later segment turn a servable read into a 500. Medium is defensible; low-to-medium for the persistent case. Repro is in the copy only, and the live repository is untouched.

### F44: consume alone can read topic records; docs require read

- **Verdict:** CONFIRMED. **Severity:** medium. **Dimension:** security. **Found by:** C-rest, D-weighted, D-rest.
- **Outcome:** fixed, `6ca60ae`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:38-44`, `server/read.go:37-44`, `server/read.go:73`, `server/lease.go:123`, `server/lease.go:120`, `server/lease.go:192`, `server/lease.go:292`, `server/access.go:118-129`, `server/access.go:118`, `docs/userguide.md:42`, `docs/userguide.md:43`, `docs/protocol.md:463`, `docs/protocol.md:171`, `docs/design/decisions.md:85`.
- **Decisions touched:** 55, 77.

**Claim.** Lease, commit, register, delete and consumer reads are authorized as OpConsume only, so a principal without read can read records; userguide and decision 77 say read is needed while protocol.md says consume suffices.

**Failure scenario.** Principal with only consume on events runs tail -consumer x and prints every record while read gives 403 (verified by running).

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F44 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF44 -count=1 -v`
- Observed:

```
=== RUN   TestF44ConsumeOnlyReads
    f44_test.go:27: plain read as c (consume only): 403
    f44_test.go:30: consumer read as c: seqs=[1 2 3] payloads=["01ee/1" "01ee/2" "01ee/3"]
    f44_test.go:38: head as c: 403
--- PASS: TestF44ConsumeOnlyReads (0.13s)
```

- Program: In-package test server/f44_test.go in the scratch copy. It writes an access file with w={append:[events]} and c={consume:{events:[x]}} (no read), and loads it with LoadRules into cfg.Authorizer (headerAuth, serveHandler). It appends 3 records as w. As c it then: GET /records?from=1 gives 403; POST consumers/x/lease gives 200; GET /records?from=1&consumer=x with the lease token returns frames with seqs 1..3 and their payloads; GET /head gives 403.
- Not executed: The CLI form (quill-ship tail -consumer x against a live relay) was not run, because it needs the live containers. The HTTP handler path it uses was exercised directly.

**Recommended fix.** In server/access.go, Authorize, case OpConsume: return false unless topic(e.Read) holds, then apply the existing protect and consumer-name checks. This matches the userguide, decision 77's principle, and the test authorizer. Add a Rules test: a consume-only principal gets 403 on lease, commit, register, delete and consumer reads. Check docs/protocol.md:463 and the access-file table say consume also requires read. If the owner prefers consume-implies-read, the alternative is to fix userguide.md:42-43 and protocol.md instead, but that contradicts decision 77's stated principle.

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The fix changes what a correct client can observe: access files that grant consume without read start getting 403. No Accepted decision is contradicted. Decision 55 and decision 77 are consistent with requiring read, and no decision says consume implies read. The finding's wording that 'protocol.md says consume suffices' is only an inference from silence; protocol.md never says so explicitly.

### F17: wire.DecodeError is a weaker strict decoder

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** B-dedup.
- **Outcome:** fixed, `a1cc8e7`.
- **Anchors** (at the audited tree `f235ae5`): `internal/wire/errorbody.go:70-83`, `internal/wire/control.go:179-187`, `internal/wire/wire.go:6-9`.
- **Decisions touched:** 35, 56, 78.

**Claim.** DecodeError uses encoding/json while DecodeControl uses jsonv2; they accept different inputs.

**Failure scenario.** Duplicate keys or wrong-case members are accepted by DecodeError but rejected by DecodeControl (verified).

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F17 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./internal/wire -run 'TestF17' -v -count=1`
- Observed:

```
Unmodified copy:
dup: DecodeError={Version:1 Code:busy Message:m ...} err=<nil> | DecodeControl err=wire: malformed: jsontext: duplicate object member name "code"
case: DecodeError={Version:1 Code:gap Message:m ...} err=<nil> | DecodeControl err=wire: malformed: json: cannot unmarshal JSON string into Go wire.ErrorBody: unknown object member name "Version"
ok: both accept.

With the proposed fix applied in the copy only, both inputs are refused by DecodeError. TestErrorBodyIsDecodedStrictly and TestGolden* still pass, including the trailing-newline row and the 4096-byte cap.
```

- Program: In-package test internal/wire/f17_test.go (copy only). It runs DecodeError and DecodeControl[ErrorBody] over three inputs: {"version":1,"code":"gap","code":"busy","message":"m"}, {"Version":1,"CODE":"gap","message":"m"}, and a well-formed body. It logs both results. The fix was applied to the copy's errorbody.go by replacing the json.Decoder block with `e, err := DecodeControl[ErrorBody](b)` and dropping the bytes and io imports. The Version and Code checks were kept.
- Not executed: Full suite, -race and fuzzing (FuzzDecodeError in internal/wire/fuzz_test.go) were not run against the fix. Command: cd .audit/repro/F17 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./internal/wire ./client -race -count=1

**Recommended fix.** In internal/wire/errorbody.go, replace the json.NewDecoder block (lines 70-78) with `e, err := DecodeControl[ErrorBody](b)`, returning the error as is. Keep the length cap and the Version and Code checks, and drop the unused bytes and io imports. Add table rows to TestErrorBodyIsDecodedStrictly for a duplicate "code", a wrong-case member and a duplicate "version". Add duplicate and wrong-case seeds to FuzzDecodeError. This is a small tightening. A body from the relay's EncodeError is unaffected, but a client now falls back to status-only for a duplicate-key or wrong-case body that it used to read.

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** I kept CONFIRMED because the inconsistency with the documented "strict" behaviour is reproduced. The security impact is close to nil: the only caller is the client, the relay is trusted over TLS, and the status decides retries. A reviewer who wants a concrete exploit should treat this as consistency hardening, not a vulnerability. The reproduction lives only in /Users/mac/Development/nslabs/quill-relay/.audit/repro/F17; the repository itself was not modified.

### F24: Adopted unfsynced tail acked as durable after reopen

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-streams.
- **Outcome:** fixed, `21ade62`.
- **Anchors** (at the audited tree `f235ae5`): `server/rebuild.go:77-103`, `server/topic.go:139-142`, `server/topic.go:160`, `server/topic.go:240-274`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/load.go:364-376`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/load.go:392-408`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/flush.go:291-304`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/flush.go:60-64`.
- **Decisions touched:** 6, 17, 42.

**Claim.** quill adopts intact unsynced frames on reopen; relay rebuild folds them and Sync returns immediately, acking duplicates with no fsync.

**Failure scenario.** fsync fails, fail() reopens, records adopted, client retry acked via immediate Sync with no fsync covering them. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F24 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF24 -count=1 -race -v`
- Observed:

```
=== RUN   TestF24AdoptedTailAckedWithoutFsync
    f24_test.go:57: quill adopted: head=6 buffered=0 lastFlushOK=1794666656208290000
    f24_test.go:63: retry ack: {Accepted:0 Duplicates:3 Gap:0 FirstCentral:0 LastCentral:0 HWM:6}
    f24_test.go:64: Sync calls on the reopened log: [6]
    f24_test.go:65: after the ack: lastFlushOK=1794666656208290000 (unchanged=true) buffered=0
    f24_test.go:67: BUG: records 4..6 acked as duplicates, no flush/fsync happened on the reopened log
--- FAIL: TestF24AdoptedTailAckedWithoutFsync
```

- Program: In-package test server/f24_test.go in the scratch copy. It starts a relay and appends stream seq 1..3, then closes it and saves quill.tail and the checkpoint. It reopens, appends seq 4..6 and closes. It then restores the old marker and checkpoint, so frames 4..6 sit intact past the marker, the on-disk state after a death between a flush's write and its fsync. A third relay is started with cfg.open wrapped to record Stat() at open and every Sync call. The client retries seq 4..6. The test asserts Duplicates==3 while Stat().LastFlushOK is unchanged since Open, meaning no flush or fsync ran. The test is -race clean.
- Not executed: Not run: (1) a real fsync failure, because the quill fsx seam is internal and cannot be injected from the relay; (2) a power loss or page-cache drop after the ack, which would show the acked records disappearing (it needs a machine that can be cut, or a device that drops unsynced writes, as in docs/audits/untestable-without-x.md). The restored-marker state was built from frames that an earlier Close had fsynced, so the test proves the byte layout and the absence of any fsync after reopen. It doe [...]

**Recommended fix.** Make the adopted tail durable before the reopened log serves, or track a durable watermark. quill has no public call that fsyncs an adopted tail, because Flush and Sync return early on an empty buffer. Preferred fix, upstream in quill: at the end of Open, fsync the newest segment when recovery adopted frames past the marker offset (info.end > durable). Relay-only fix, stdlib only: in topic.load, after open and before the log is installed, fsync the newest segment file in the topic directory (os.OpenFile on the highest segment, then f.Sync) whenever st.Head exceeds the checkpoint's or marker's durable sequence. The segment file layout is quill's, so this couples the relay to it. Alternative t [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** The window is narrow. It needs an fsync error (the Linux fsyncgate case) or a kill mid-flush, then a retry served after the reopen, then loss of the page cache before the kernel writes it back. Process-only crashes keep the page cache, so the adopted frames survive them. When the adopted frames are lost, the client has been acked for data that is not stored and does not resend it, so records are lost. That would breach G1 for the affected request. The same gap lets checkpointNow write a checkpoint that claims unsynced records, against decision 42. Fix kind is code-bug-fix, because decisions 6, [...]

### F26: topic.close writes checkpoint without ckmu

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-streams.
- **Outcome:** fixed, `3c33f24`.
- **Anchors** (at the audited tree `f235ae5`): `server/topic.go:288-317`, `server/topic.go:321-339`, `server/rebuild.go:122-125`, `server/server.go:282-308`, `server/server.go:384-398`.
- **Decisions touched:** 42, 76.

**Claim.** close() calls writeCheckpoint without ckmu, racing checkpointNow on the shared .tmp path.

**Failure scenario.** Concurrent O_TRUNC writers publish a mixed file or lose a reset. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F26 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test -race -count=1 -run TestF26 -v ./server`
- Observed:

```
Unfixed copy: close logged 'level=WARN msg="checkpoint not written" topic=events err="rename .../.relay/events.checkpoint.tmp .../.relay/events.checkpoint: no such file or directory"' in 67 of 150 iterations (about 20 shown, e.g. iter 100, 101, 102, 104). Final summary: 'runs=150 checkpointNow errors=67 unreadable final files=0'. No mixed or unreadable file was observed. The checkpointNow errors counted exclude errReopening. With the fix applied in the copy: 'runs=150 checkpointNow errors=0 unreadable final files=0 --- PASS'.
```

- Program: server/f26_test.go in the copy. Per iteration: New() with a capturing slog logger, mustAppend one record, fill t.table with 3000 streams via table.Advance under t.mu, set t.dirty=true. Then run tp.checkpointNow() and tp.close() concurrently and wait for both. Count (a) close log lines containing 'checkpoint not written', (b) checkpointNow errors other than errReopening, (c) readCheckpoint(tp.ckPath) failures after both return. Fail if any is non-zero.
- Not executed: Not run: the end-to-end Reload-removal path under a live checkpointer tick or an in-flight reset request. The test calls checkpointNow and close directly. Also not run: the claimed stale-overwrite and mixed-file outcomes, which I could not make happen.

**Recommended fix.** In server/topic.go close(), wrap only the final write in t.ckmu: `t.ckmu.Lock(); err := writeCheckpoint(t.ckPath, &ck); t.ckmu.Unlock(); if err != nil { warn }`. Do not hold t.mu while taking ckmu, because the lock order is ckmu then mu (checkpointNow). close releases mu before this point, so there is no deadlock. This is verified in the copy: the test passes under -race, 150 iterations, 0 failures. It also stops a stale in-flight snapshot from landing after close's final one, since close then waits for the writer. Optionally, update the rebuild.go:122 comment to say that ckmu serialises writers.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The race is real and reproduced, but it is only reachable through Reload removing a topic while the checkpointer or a reset request is mid-checkpoint. Server.Close is not affected. The demonstrated harm is a lost final checkpoint with a warning. The previous checkpoint stays valid, and the checkpoint is only a lower bound, so the rebuild scans forward from it (decision 6). The 'mixed file' outcome is caught by the CRC (decision 36) and costs a rescan. The 'lost reset' outcome did not reproduce: close nils t.log atomically with its snapshot, so a reset arriving afterwards gets errReopening and [...]

### F27: Reload can register a topic after Close

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-streams.
- **Outcome:** fixed, `5b3674a`.
- **Anchors** (at the audited tree `f235ae5`): `server/server.go:255-262`, `server/server.go:267-276`, `server/server.go:282-285`, `server/server.go:404-432`.

**Claim.** Reload does not re-check closed at insertion, leaking an open log and lock.

**Failure scenario.** SIGHUP reload overlaps Close; topic B is inserted after Close snapshot and never closed. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F27 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test -race -count=1 -run TestF27 -v ./server`
- Observed:

```
=== RUN   TestF27ReloadAfterClose
    f27_test.go:50: Reload returned: <nil>
    f27_test.go:51: topics registered after Close: 2, closes of b's log: 0
    f27_test.go:54: second open of b after Close: err=quill: locked by another holder: .../root/b/quill.lock
    f27_test.go:59: LEAK: topic b registered after Close, log never closed
--- FAIL: TestF27ReloadAfterClose (0.32s)
FAIL  (no data race reported)
```

- Program: In-package test /Users/mac/Development/nslabs/quill-relay/.audit/repro/F27/server/f27_test.go. Config comes from testConfig(t), with cfg.open replaced by a wrapper around openQuill. For a Dir ending in "b" the wrapper signals `entered`, blocks on `release`, then returns the log wrapped in a Close-counting struct (countLog). The test starts New(cfg), then runs `go s.Reload([]Topic{topicNamed(testTopic), topicNamed("b")}, Limits{})`. It waits for `entered`, calls s.Close(), closes `release`, and waits for Reload. It then asserts the Close count of b's log is nonzero, and also tries quill.Open on root/b to show the lock is held. It fails with LEAK as shown above.
- Not executed: Nothing needed for the claim was left unrun. Not run: the full suite, and a SIGHUP-vs-SIGTERM overlap in the real daemon, which is serialized by main.go's single select loop.

**Recommended fix.** Have Close take s.reload around its topic snapshot. After setting closed and before `s.allTopics()` at server.go:426, do `s.reload.Lock(); defer s.reload.Unlock()`, or lock at the top of Close after the closed flag is set. A Reload that has already passed its check then finishes its insertion before Close snapshots, so its topics are closed. A Reload that starts later sees `closed` and returns errClosed. Re-checking `closed` under s.mu at insertion, as the finding suggests, is not enough on its own, because Close could still set `closed` and snapshot between that check and the tmu insertion. That variant would also need s.mu held across the tmu insert. The simplest correct fix is Close takin [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The bug is real on the public API but not reachable in the shipped daemon. The reproduction uses the cfg.open seam only to hold Reload inside t.load deterministically. A real slow rebuild or slow open widens the same window. Nothing the owner has Accepted makes this intended.

### F28: Shipper.Reset underflows on offset 0

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-streams.
- **Outcome:** fixed, `e098652`.
- **Anchors** (at the audited tree `f235ae5`): `ship/ship.go:334-335`, `server/read.go:290`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/state.go:291`, `/Users/mac/go/pkg/mod/github.com/netstar-labs/quill@v0.2.1/consumer.go:155-161`.
- **Decisions touched:** 57, 59.

**Claim.** Offset()-1 on uint64 yields MaxUint64 and a misleading 400.

**Failure scenario.** Hand-built consumer file with offset 0 leaves shipper stuck at ErrRewound. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F28 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./ship -run TestF28 -count=1 -v`
- Observed:

```
consumer file "78be71f78793aecef0a585ccd29f8bf0 31 1\n" (before the edit)
offset 0
Reset = 0, 0, relay: 400 malformed: a reset needs a reason of 1 to 200 bytes and a sequence
--- PASS: TestF28 (the test only logs; it asserts nothing)
```

- Program: ship/f28_test.go in the copy, built on the TestRewind helpers. Steps: write 30 records and ship them; copy the log to a backup; write 70 more and ship to HWM 100; restore the backup and write 20 records (head 50, below the relay's mark of 100). Then overwrite dir/consumers/relay with "<id> 0 1\n", Open a Shipper, and call s.Reset(ctx, "test"). The program logs s.consumer.Offset() (0) and the Reset result. The 400 comes from the relay, which implies `to` exceeded MaxStreamSeq. The test does not print `to` before the call, so the MaxUint64 value is inferred from the unguarded subtraction at ship.go:334, not observed.
- Not executed: I did not run a follow-up Run() to confirm the shipper stays at ErrRewound afterwards. That follows from Reset failing and nothing lowering the mark. Command: add a start(t, r, dir, nil) and read <-run.done after the Reset call.

**Recommended fix.** In ship/ship.go Reset, replace line 334 with `if off := s.consumer.Offset(); off > 0 { to = off - 1 }`, so offset 0 gives to=0, meaning nothing shipped. Add a table test with a hand-built offset-0 consumer file. I have not checked that the relay's table.Reset accepts to=0 as a mark. Alternatively, refuse offset 0 as a corrupt consumer file at Open. Either way, no accepted decision is contradicted.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The failure is loud, not silent: Reset returns an error and the shipper keeps refusing to ship, so no data is lost or skipped. The bug itself is real: an unguarded uint64 underflow whose error message misleads. Quill never produces offset 0 (the first consumer offset is the first retained sequence, at least 1), so only a manually edited consumer file triggers it. Low severity is right. The repro copy is in /Users/mac/Development/nslabs/quill-relay/.audit/repro/F28, and the main tree is untouched.

### F31: Rotate spam stalls key lookups and floods logs

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** security. **Found by:** C-enrol.
- **Outcome:** fixed, `8de40e7`.
- **Anchors** (at the audited tree `f235ae5`): `server/enrol.go:115-140`, `server/enrol.go:130`, `internal/keys/store.go:213-229`, `internal/keys/store.go:259-291`, `internal/keys/store.go:297-331`.

**Claim.** handleRotate has no rate limit; each call fsyncs under Store.mu and logs at Info unbudgeted.

**Failure scenario.** One principal looping rotate on 8 connections raised Lookup p99 from ~52us to ~140ms in a scratch copy.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F31 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test -race -count=1 -run TestF31RotateSpam -v ./internal/keys/`
- Observed:

```
baseline n=30207 p50=3.917µs p99=11.042µs max=2.707208ms
under 8 rotators n=1421 p50=10.083µs p99=84.2965ms max=103.889834ms ; rotate calls=203
--- PASS: TestF31RotateSpam (4.58s)
(-race clean, darwin)
```

- Program: File /Users/mac/Development/nslabs/quill-relay/.audit/repro/F31/internal/keys/f31_test.go, package keys, in-package test. It opens a Store with openStore and binds a 'victim' key and an 'attacker' key. A measure() helper loops s.Lookup(victim) with a 50µs sleep for 2 s and returns sorted latencies. Baseline: measure alone. Attack: 8 goroutines loop s.Issue("attacker", "rotation of x", 5*time.Minute, &old), which is exactly what handleRotate calls, while measure() runs again. It logs p50, p99 and max for each run.
- Not executed: I did not run the full server path (TLS handshakes, HTTP POST /v1/keys/rotate over 8 connections), which would also show the Info log volume. I did not run on Linux, so the ms-scale stall there is inferred to be smaller than the darwin figure. To check the server path, write a server-package test with 8 authenticated connections looping POST /v1/keys/rotate and time Authenticate or a stat request from a second principal.

**Recommended fix.** Minimal fix: add a small per-principal fixed-window limiter for handleRotate, like the enrolment limiter in server/enrol.go:55-70. Refuse with 429 rate_limited and Retry-After before calling Issue. Change s.log.Info at enrol.go:130 to the budgeted s.notice, or log it under a budget. This changes behaviour a correct client can observe, because a client that rotates faster than the limit now gets 429, so changes_semantics is true. The proposed "publish snapshot before syncDir" is not recommended. It would let Lookup see a binding or revocation that is not yet durable, which weakens the write-then-publish ordering. If Lookup contention needs fixing separately, let current() return the already-l [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The attack needs an enrolled key, and the per-principal cap of 8 in-flight requests bounds it. Revocation (decision 68) stops it. The measured p99 comes from the store-level path on darwin, where fsync is expensive, so a Linux deployment will see a smaller stall. The stall is real because current() waits on s.mu once the file has been renamed. The repro copy is in /Users/mac/Development/nslabs/quill-relay/.audit/repro/F31. The real tree was not modified.

### F32: client.Enrol deletes key file on ambiguous outcomes

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-enrol.
- **Outcome:** fixed, `3921795`.
- **Anchors** (at the audited tree `f235ae5`): `client/identity.go:143-157`, `server/enrol.go:97-105`, `internal/keys/store.go:283-290`, `internal/keys/file.go:184-191`.

**Claim.** Enrol removes the key file after 5xx or lost answer with failed probe, though the relay may have bound the key.

**Failure scenario.** Response lost and probe fails; key file removed, token burnt, binding orphaned. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F32 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./client -run 'TestF32' -count=1 -v`
- Observed:

```
TestF32Answer503AfterBinding: Enrol err=relay: status 503; key file stat err=...edge.key: no such file or directory; bindings on relay=1 -> BUG: key bound at relay, key file deleted
TestF32LostAnswerProbeFails: Enrol err=Post "https://127.0.0.1:59992/v1/enrol": stream error: stream ID 1; INTERNAL_ERROR; received from peer; key file stat err=...no such file or directory; bindings on relay=1 -> BUG: key bound at relay, key file deleted
```

- Program: In-package test (package client) in .audit/repro/F32/client/f32_test.go, using the existing keyedServer and issueToken helpers. Test 1 wraps the handler so that for /v1/enrol it runs the real handler against an httptest.NewRecorder (the relay binds the key and burns the token) and then writes 503 to the real client. Test 2 runs the real handler against a recorder for the first /v1/enrol, sets deaf=true, and panics with http.ErrAbortHandler. That loses the answer, and the later Topics probe is aborted too. Both tests then os.Stat the key file and open keys.OpenStore(root/.relay).List() to count bindings. Each fails if the file is gone while exactly 1 binding exists, and both failed that way.
- Not executed: A real syncDir or s.load() failure inside Store.change after the rename was not induced. The 503 was injected by a wrapper, which models what handleEnrol returns for that failure. The live containers were not started.

**Recommended fix.** In Enrol, call os.Remove(path) only when the answer proves the key is unbound. That means a StatusError with a 4xx status, 429 included (rate-limited, 403 refused, 400 and 401 all come before any write). It also means failures before the request is sent, such as dialWith. For a 5xx StatusError, run the same Topics() probe as for a lost answer. If the probe succeeds, return "", nil. If the probe fails or the answer was lost, keep the file and return a distinct error saying the outcome is unknown. The error should name the key file and say to run Topics or `enrol list` on the relay, then delete the file or re-run with a fresh token. Update the Enrol doc comment (identity.go:125-127) and the se [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** Strongest rival reading: the double-fault branch (lost answer plus failed probe) is a deliberate trade-off. TestEnrolWhenTheAnswerIsLost asserts "no key file is left" after a deaf relay, and the Enrol doc comment says the file is removed when the relay refuses. Deleting avoids leaving a stale file that blocks re-enrolment, because keys.Create refuses an existing path. That reading does not cover the 5xx-StatusError branch. It skips the probe entirely, and a 5xx after the rename is reachable from Store.change. I did not find a decisions.md row that makes either branch intended. A proxy-generate [...]

### F35: Handler panic gives no JSON body and Debug-only log

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `5e2c7ce`.
- **Anchors** (at the audited tree `f235ae5`): `server/serve.go:45`, `server/http.go:404-425`, `server/http.go:253-311`, `docs/protocol.md:473`, `net/http/server.go:1960-1964`.

**Claim.** No recover exists; panics reset the connection and net/http's log is routed at Debug.

**Failure scenario.** Panicking Authorizer resets every request for a principal, invisible at Info, refusals counter unmoved.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F35 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF35 -count=1 -race -v`
- Observed:

```
f35_test.go:37: client error: Post "https://127.0.0.1:59996/v1/topics/events/append": stream error: stream ID 1; INTERNAL_ERROR; received from peer
f35_test.go:37: client error: ... (same, 2nd request)
f35_test.go:45: INFO-level log output: ""
f35_test.go:46: refusals: 0
--- PASS: TestF35  (race detector clean)
```

- Program: In package server, file .audit/repro/F35/server/f35_test.go (copy only). The Authorizer is `type panicAuth struct{}; func (panicAuth) Authorize(Access) bool { panic("authorizer boom") }`. The test uses testConfig, sets cfg.Authorizer = panicAuth{}, and sets cfg.Logger to slog.NewTextHandler(lockedBuf, Level: LevelInfo). It calls start(t,cfg) and serve(t,s), which run s.Serve on a loopback TLS listener. Twice it POSTs appendPath(testTopic) with header Test-Principal: edge via clientFor(tls). It logs the client error or status/body, the Info-level log buffer, and len(s.refusals).
- Not executed: Not run: a real Keys authenticator or Rules authorizer panicking. The panic was injected through the public Authorizer interface. A panic in another handler path (for example quill) takes the same unrecovered route. Not run: the proposed fix and its regression test.

**Recommended fix.** Add one deferred recover, either in route() or as a wrapper around mux.ServeHTTP in Handler. On a recovered value r: - If r == http.ErrAbortHandler, re-panic it. - Otherwise log at Error with the principal, the path and debug.Stack(). - If no header has been written, send a 500 with Content-Type application/json and the wire 'storage' body, through a refusal so s.refused counts it. The message must not leak the panic value. - Optionally also raise the ErrorLog level to Error. Whether a header was written needs a small ResponseWriter wrapper, or a check inside call. Add a regression test that uses a panicking Authorizer and asserts a 500 with a JSON body, an Error log line and a refusals['sto [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The mechanics are verified, but a panic needs a bug in an Authorizer or handler, so I rate it low rather than the claimed medium. The Authorizer is a public interface, though, and a panic there repeats on every request from that principal. The client sees only an opaque HTTP/2 stream reset, not a connection reset. The fix adds a new observable response, a 500 'storage' body where there was a reset, so changes_semantics is true. It does not contradict any accepted decision. The project manual warns against blanket recover(), but a boundary recover that logs, answers, and re-panics ErrAbortHandl [...]

### F36: Unclean paths get non-JSON 307

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `8a33bc5`.
- **Anchors** (at the audited tree `f235ae5`): `server/http.go:305-309`, `net/http/server.go:2765-2773`, `docs/protocol.md:473`, `docs/protocol.md:518-520`.

**Claim.** ServeMux returns a redirect with non-empty pattern for unclean paths, bypassing the JSON 404.

**Failure scenario.** GET /v1//topics gets 307 text/html; Go Producer treats it as permanent.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F36 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF36 -count=1 -v`
- Observed:

```
/v1//topics            307 ct="text/html; charset=utf-8" loc="/v1/topics" body="<a href=\"/v1/topics\">Temporary Redirect</a>.\n\n"
/v1/./topics           307 ct="text/html; charset=utf-8" loc="/v1/topics"
/v1/x/../topics        307 ct="text/html; charset=utf-8" loc="/v1/topics"
/v1/topics//x/head     307 ct="text/html; charset=utf-8" loc="/v1/topics/x/head"
/v1/nothing            404 ct="application/json" body={"version":1,"code":"unknown_route",...}
/v1//nothing           404 ct="application/json" (the cleaned path matches no route, so the pattern is empty)
/v1/topics/            404 ct="application/json"
```

- Program: In-package test server/f36_test.go in the scratch copy. It used the repo helpers testConfig, start and serveHandler, a client with CheckRedirect returning http.ErrUseLastResponse, and the Test-Principal header "edge". It issued GET for each of the paths above and logged status, Content-Type, Location and body.

**Recommended fix.** In the Handler wrapper, before mux.ServeHTTP, detect a request whose path is not already in cleaned form. Compare r.URL.EscapedPath() with a path.Clean of it, keeping a trailing slash as the stdlib's cleanPath does. If they differ, send the same JSON refusal as the unknown-route case: s.send(w, principal, refuse(404, wire.CodeUnknownRoute, "no such route")). The stdlib's redirect would otherwise never be emitted. A 400 malformed is the alternative. Also fix the other redirect source, the trailing-slash redirect at server.go:2757-2759, so no ServeMux redirect can reach the client. Add a test row beside the existing 404 rows in server/http_test.go that checks GET /v1//topics returns a JSON 404 [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** Verified by running the reproduction. Inferred, not run: that a stock Producer never sends an unclean path. That rests on reading the client path builders and not on a test. The 404-versus-400 choice is the owner's call. The fix changes what a hand-built request observes, which is why changes_semantics is true. The trailing-slash redirect (a route registered as /x/ hit as /x) is not reachable with the current routes, because none is registered with a trailing slash. I did not test it.

### F37: Client cancel during fsync wait counted as 500 storage

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `eae8df8`.
- **Anchors** (at the audited tree `f235ae5`): `server/topic.go:160-165`, `server/http.go:454`, `server/http.go:205-208`, `server/serve.go:201-206`, `quill@v0.2.1/flush.go`.

**Claim.** Sync ctx errors are wrapped as errStorage and counted as storage refusals.

**Failure scenario.** Disk stall causes client timeouts; each is counted as a 500 storage refusal.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F37 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF37 -race -count=1 -v`
- Observed:

```
client error: Post "https://127.0.0.1:60005/v1/topics/events/append": context deadline exceeded
refusals: map[storage:1]
f37_test.go:38: client gone counted as storage: map[storage:1]
--- FAIL: TestF37ClientTimeoutCountedAsStorage (0.73s)   (-race clean, no race reports)
```

- Program: /Users/mac/Development/nslabs/quill-relay/.audit/repro/F37/server/f37_test.go: an in-package test with a topicLog wrapper stallLog whose Sync does `<-ctx.Done(); return ctx.Err()` (what quill's Sync does on a stalled flush, flush.go:322-325). It starts a server with that log, serves s.Handler() over httptest TLS (serveHandler), and POSTs a 3-record append with a 300ms client context timeout. After the client gives up it asserts s.Stat().Refusals["storage"] == 0. The assertion fails with storage:1.
- Not executed: A real disk stall against the live containers was not run (containers must not be started). The stall is modelled by a wrapper that copies quill's documented ctx.Done() behaviour; quill's real flush.go path was only read, not exercised under a blocked fsync.

**Recommended fix.** In topic.append's Sync error branch (topic.go:160-165), return the ctx error unwrapped when ctx.Err() != nil && errors.Is(err, ctx.Err()), and skip the errStorage wrap. Do this after the failed(log, err) check so a genuine ErrFailed is still handled. In classify (http.go), add a case before the errStorage default for context.Canceled and context.DeadlineExceeded. It would build a distinct client-gone refusal, for example a new code or status 499-style row. That refusal is counted under its own key and logged at Debug rather than Warn. The response is not deliverable anyway. The records stay in the log and the retry is deduplicated (decision 42). The same applies to the append error path if c [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** I did not edit the real repo. Everything ran in .audit/repro/F37. The finding's mechanism is accurate; its claimed fix would be a small change to classify plus topic.go. One precision point: the log at refused() is Warn under a per-principal budget, so the log noise is rate-limited, but the counter is not budgeted.

### F39: Reader.readWait ignores Retry-After

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `5b90d15`.
- **Anchors** (at the audited tree `f235ae5`): `client/reader.go:132-140`, `client/producer.go:282`, `client/stream.go:109`, `docs/protocol.md:518-519`.
- **Decisions touched:** 50.

**Claim.** readWait uses only backoff and drops StatusError.RetryAfter, unlike Producer and Stream.

**Failure scenario.** Followers re-poll after ~100ms on 503 with Retry-After 60.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F39 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./client -run TestF39 -race -count=1 -v`
- Observed:

```
f39_test.go:30: err=relay: status 404 requests=2 gap=2.677708ms (Retry-After asked 2s)
f39_test.go:32: re-polled after 2.677708ms despite Retry-After: 2
--- FAIL: TestF39ReadWaitRetryAfter (0.03s)
FAIL
```

- Program: package client // client/f39_test.go in the copy func TestF39ReadWaitRetryAfter(t *testing.T) { var mu sync.Mutex; var at []time.Time h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { mu.Lock(); at = append(at, time.Now()); n := len(at); mu.Unlock() if n == 1 { w.Header().Set("Retry-After", "2"); w.WriteHeader(503); return } w.WriteHeader(404) // permanent: ends the loop }) c := dial(t, serveTLS(t, h), nil) _, err := c.Reader(testTopic).ReadWait(context.Background(), 1, 1) ... if g := at[1].Sub(at[0]); g < 1900*time.Millisecond { t.Errorf("re-polled after %v despite Retry-After: 2", g) } }
- Not executed: I did not run it against a real relay returning 503 busy or reopening on a read. The scripted handler stands in for it, and the client path is the same. I did not run the default-backoff case, where the gap would be about 75-100ms.

**Recommended fix.** In client/reader.go readWait, take the RetryAfter from the error and use the larger delay, as stream.go does. Replace lines 135-137 with:\n\nvar wait time.Duration\nvar se *StatusError\nif errors.As(err, &se) { wait = se.RetryAfter }\nattempt++\nwait = max(wait, backoff(r.c.opt.backoff, r.c.opt.backoffTo, attempt))\nselect { case <-time.After(wait): case <-ctx.Done(): return nil, ctx.Err() }\n\nAdd a test with Retry-After on a read. Optionally factor out a shared helper such as retryDelay(err, attempt). The change only lengthens a client's own wait. It touches no wire format or security behaviour. A correct client can see a longer pause after a 503 that carries Retry-After, but that is what [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** Low severity is right. The failure is a client hammering a relay that has asked it to back off, with a bounded effect: the backoff doubles with attempts, up to 30s. The relay's Retry-After on reads is mostly 1s (busy, reopening), so the practical difference is small. It is still a real deviation from protocol.md:518 and decision 50, and from Producer and Stream. The repro lives only in .audit/repro/F39. The repository itself was not modified.

### F40: limit=0 returns one record, docs say relay's limit

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status, C-rest, D-weighted.
- **Outcome:** fixed, `923a564`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:58-70`, `docs/protocol.md:168`, `server/read.go:20-30`, `server/read.go:58-60`, `server/read.go:70`, `docs/protocol.md:164`, `server/read.go:58`, `client/reader.go:63-65`, `cmd/quill-relay/main.go:347`.

**Claim.** Explicit limit=0 is raised to 1 by max(limit,1); protocol.md says absent or 0 means the relay's limit.

**Failure scenario.** GET records?from=1&limit=0 with 6 records returns count 1 (verified by TLS probe).

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F40 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF40LimitZero -count=1 -v`
- Observed:

```
query "" -> count 6
query "&limit=0" -> count 1
query "&limit=1" -> count 1
--- PASS: TestF40LimitZero
```

- Program: package server import "testing" func TestF40LimitZero(t *testing.T) { cfg := testConfig(t) s := start(t, cfg) ts := serveHandler(t, s) mustAppend(t, s, "edge", sid(1), 1, 6) for _, q := range []string{"", "&limit=0", "&limit=1"} { seqs, _ := frames(t, ts, base+"/records?from=1"+q, "reader", "") t.Logf("query %q -> count %d", q, len(seqs)) } }
- Not executed: The claim's TLS probe against a live relay was not run. The in-process httptest handler exercises the same handleRecords path.

**Recommended fix.** In server/read.go, treat 0 as the relay's limit before clamping: replace line 70 with `if limit == 0 { limit = uint64(lim.ReadRecords) }; limit = min(limit, uint64(lim.ReadRecords))`. Tighten the test at read_test.go:168 to compare the count with the number returned for an absent limit. If the relay's limit were itself 0, ReadRecords would need a floor of 1, but that is outside this claim. Alternatively, change the doc to say limit=0 is treated as 1. The code fix is preferred because the doc is the stated contract.

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** A real doc/code mismatch with a small blast radius. It is observable only by a raw client that sends limit=0 explicitly. The result is an under-read of one record, not data loss, because a follower just asks again. The fix changes what such a client sees, so changes_semantics is true, although it moves the code to match the documented contract.

### F41: Reset body without `to` resets mark to 0

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status, C-rest.
- **Outcome:** fixed, `badd71f`.
- **Anchors** (at the audited tree `f235ae5`): `internal/wire/control.go:131-134`, `server/read.go:286-292`, `internal/streams/streams.go:188-199`, `server/read.go:286-299`, `docs/protocol.md:205`.

**Claim.** ResetRequest.To is a plain uint64, so omitted to means reset to 0.

**Failure scenario.** POST reset with only reason answers 200 hwm:0 and the stream's history is stored twice; not undoable via API.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F41 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF41OmittedTo -count=1 -v`
- Observed:

```
=== RUN   TestF41OmittedTo
    f41_test.go:12: status 200 body {"hwm":0,"was":100}
    f41_test.go:14: after: HWM=0 Resets=1 LastCentral=100
--- PASS: TestF41OmittedTo (0.20s)
PASS
ok  	github.com/netstar-labs/quill-relay/server	0.558s
```

- Program: package server import "testing" func TestF41OmittedTo(t *testing.T) { cfg := testConfig(t) cfg.Authorizer = resetOnly{"operator-edge"} s := start(t, cfg) ts := serveHandler(t, s) mustAppend(t, s, "operator-edge", sid(1), 1, 100) got, _, out := rawCall(t, ts, "POST", resetPath(sid(1)), "operator-edge", "", `{"reason":"only a reason"}`) t.Logf("status %d body %s", got, out) st := streamOf(t, s, "operator-edge", sid(1)) t.Logf("after: HWM=%d Resets=%d LastCentral=%d", st.HWM, st.Resets, st.LastCentral) }
- Not executed: I did not run the 'history stored twice' step end to end, meaning an append of sequences 1..100 after the reset and a check that the log holds both copies. That follows from Table.Reset lowering HWM to 0 and from docs/protocol.md's account of post-reset duplicates, so it is inferred rather than observed. I did not run the full suite or any container.

**Recommended fix.** In internal/wire/control.go, change `ResetRequest.To` to `*uint64` with the same `json:"to"` tag. In server/read.go `handleReset`, add `req.To == nil` to the 400 `malformed` refusal at line 290, then use `*req.To` at lines 290, 299, 310 and 318. Keep the stdlib-only decoder. Add `docs/protocol.md` 400 row text 'no `to`', and add a table row to `TestStreamReset` for the body `{"reason":"r"}` expecting 400. `client.Reset` and the shipper always send `to`, because the field has no omitempty, so correct callers are unaffected. An explicit `"to":0` still works, and decision 57 allows it when the edge consumer's offset is 1.

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** I set changes_semantics to false because no correct client omits `to`. A client that omitted it would now get 400 where it used to get a destructive 200, so this is a stricter wire contract. The protocol doc line should say `to` is required. The `was` value in the response and the 409 `not_rewound` path are unchanged.

### F42: Lease release without header takes a new lease

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-status.
- **Outcome:** fixed, `0c33bf5`.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:133-147`, `server/lease.go:148-183`, `docs/protocol.md:228-237`.

**Claim.** release:true without Relay-Lease falls through to the take path.

**Failure scenario.** Client sends release without token; relay creates consumer and takes a 30s lease.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F42 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF42 -count=1 -v`
- Observed:

```
release without token on new consumer: 200 {"token":"08bf483c...","ttl_ms":30000,"offset":1,"lag":5,"protected":false}
second release without token: 409 {"code":"lease_held","message":"the consumer is leased",...}
local process cannot take consumer 'ghost' (lock held by relay): quill: locked by another holder: .../events/consumers/ghost.lock
--- PASS
```

- Program: In-package test server/f42_test.go in the copy. It uses the existing helpers testConfig, start, serveHandler, mustAppend, rawCall, leasePath and localConsumer, with Lease=30s. It sends POST leasePath("ghost") as alice with an empty lease header and body wire.LeaseRequest{Release:true}, twice, then calls localConsumer(cfg.Root,"ghost").

**Recommended fix.** In handleLease, after the control body is decoded (and before taking t.lmu), add: `if req.Release && c.r.Header.Get(wire.LeaseHeader) == "" { return refuse(http.StatusBadRequest, wire.CodeMalformed, "release needs the %s header", wire.LeaseHeader) }`. Then add a row to the 400 `malformed` entry in docs/protocol.md (about line 254) and a test row in TestLeases. Without this check the consumer is created if absent and the caller holds it for 30 s, unless it is already leased, in which case it gets 409. An alternative reading of the fix is to treat release without a token as a no-op 200, but 400 matches the finding and the protocol's strictness.

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The effect is small. The caller is an authorised principal, so it could take the lease legitimately anyway, and c.allow has already been checked. The harm is a misleading success. A client that means to give a lease up gets a new 30 s lease and a lock on the consumer, which blocks everyone else (including local processes) until the lease expires. It can also create a consumer as a side effect. No real client code path triggers it. I ran only the one targeted test, not the whole suite, and nothing needed -race.

### F45: Full-length waiting read outlives the lease

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-rest.
- **Outcome:** fixed, `b54393f`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:72-92`, `server/lease.go:67-76`, `server/lease.go:52-63`, `server/http.go:72-75`, `client/reader.go:21`.
- **Decisions touched:** 53, 54, 12.

**Claim.** At default Wait cap and Lease of 30s, a full wait ends after the lease expired, so the renew comment cannot work.

**Failure scenario.** Client without background renewal long-polls 30s on idle topic; next commit gets 409 lease_lost. Inferred.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F45 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF45 -race -count=1 -v`
- Observed:

```
wait=200 read: 200 len=2
wait=200 commit right after: 200 {"offset":1}
wait=400 read: 200 len=2
wait=400 commit right after: 409 {"version":1,"code":"lease_lost","message":"relay: no live lease for that token"}
--- PASS: TestF45 (0.82s)
```

- Program: server/f45_test.go in the copy, package server: for _, waitMs := range []string{"200", "400"} { cfg := testConfig(t) cfg.Limits = Limits{Lease: 400 * time.Millisecond, Wait: 400 * time.Millisecond} // same ratio as the 30 s defaults s := start(t, cfg); ts := serveHandler(t, s) l := takeLease(t, ts, "alice", "billing", wire.LeaseRequest{}) st, _, out := rawCall(t, ts, "GET", base+"/records?from=1&consumer=billing&wait="+waitMs, "alice", l.Token, nil) t.Logf("wait=%s read: %d len=%d", waitMs, st, len(out)) st, _, out = rawCall(t, ts, "PUT", offsetPath("billing"), "alice", l.Token, wire.CommitRequest{Next: 1}) t.Logf("wait=%s commit right after: %d %s", waitMs, st, out) }
- Not executed: The literal 30 s / 30 s defaults were not run. The test uses 400 ms / 400 ms, which has the same wait == lease ratio. Not run against the live containers. Command for the real defaults: the same test with Limits{} and wait=30000, which takes about 30 s.

**Recommended fix.** Make the wait unable to outlast the lease. Simplest: in handleRecords, for a consumer read, cut the wait to a share of the lease, e.g. `if consumer != "" { wait = min(wait, lim.Lease*2/3) }` after read.go:72. The read-end renew then always runs on a live lease, and the client already treats an empty answer as "poll again". Alternative: run a ticker during the wait that calls t.renew, so the lease tracks the wait. Either way, add a regression test like server/f45_test.go, which fails on HEAD with 409 lease_lost, and document the cut in docs/protocol.md next to the wait limit. Observable change: a consumer read with a wait near the lease length returns an empty answer sooner than asked, which [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** Verified: the repro ran with -race and -count=1 in the scratch copy. Inferred: the 30 s / 30 s case, from the equal ratio and the code path. The official client avoids the bug through its 20 s pollWait and background renewal. The exposure is a third-party or hand-rolled client that sends wait=30000 without a renewal loop, and a lost lease is loud (409, then re-take), not silent. The deferred renew at read.go:78 is only a no-op-after-expiry once wait >= Lease minus a few ms, so a wait just under 30 s on a loaded relay can hit it too.

### F46: handleLease can store a lease on a retired log

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-rest.
- **Outcome:** fixed, `eb56c3c`.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:126-131`, `server/lease.go:165-176`, `server/topic.go:240-254`, `server/topic.go:321-332`, `server/http.go:219-222`.

**Claim.** handleLease does not re-check t.log after taking lmu, so a lease can be stored on a log fail/close already retired.

**Failure scenario.** Race: lease granted on closed log; renews forever, every commit 503 reopening, flock held. Not run.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F46 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test -race -count=1 -timeout 60s -run TestF46StaleLease -v ./server`
- Observed:

```
=== RUN   TestF46StaleLease
 f46_test.go:80: take: 200 {"token":"d714ca8e...","ttl_ms":30000,"offset":1,"lag":0,"protected":false}
 f46_test.go:89: lease w stored on a log that is closed: true
 f46_test.go:93: renew 0: 200 {...}   (renew 1, renew 2: 200)
 f46_test.go:95: commit 0: 503 {"code":"reopening","message":"relay: the topic's log is being reopened"}   (commit 1, commit 2: 503)
 f46_test.go:98: new take without token: 409 {"code":"lease_held","message":"the consumer is leased",...}
 f46_test.go:99: local consumer (flock): quill: locked by another holder: .../root/events/consumers/w.lock
 f46_test.go:100: lease expires in 29.79s   (each renewal pushes it out again)
--- PASS: TestF46StaleLease (0.32s)
PASS
ok  	github.com/netstar-labs/quill-relay/server	1.654s (-race clean)
```

- Program: In the COPY only, server/lease.go got a repro hook: `if f46Hook != nil { f46Hook() }` between c.log() and t.lmu.Lock(), plus `var f46Hook func()`. server/f46_test.go (copy only) works as follows. A slowLog wraps the real quill log (Close sleeps 3ms, sets closed, and Consumer returns an ownedConsumer that records its owner log) and is wired in through cfg.open. The test sets the hook to close(reached) and then wait on release. A goroutine POSTs a lease for consumer 'w' as 'alice' through serveHandler. After the hook is reached, the test calls tp.fail(log, errInjected), which returns once t.log=nil and dropLeases are done, and then closes release. The request resumes, takes lmu, and log.Consumer succeeds on the not-yet-closed log. The test waits for the old log to close and for the reopen, reads tp.leases['w'], and then issues renew (POST lease with the Relay-Lease token), commit (PUT offs [...]
- Not executed: The race was not hit without the hook: the hook (a pause between c.log() and t.lmu.Lock()) forces an interleaving that the code permits. An earlier unhooked stress run (48 lease loops against 3533 fail cycles) was invalid, because it used httptest.NewServer, so every request got 401, and it proves nothing. To measure natural frequency, run that stress with serveHandler, which is what the final test uses, and the same slowLog. I did not run the whole suite or any live containers.

**Recommended fix.** In handleLease, after t.lmu.Lock() and before log.Consumer (lease.go:130-131), re-check under t.mu that the topic still serves the same log. Lock order lmu then mu is safe: fail and close release t.mu before calling dropLeases, and heldLocked does not take t.mu. Sketch: `t.mu.Lock(); cur := t.log; t.mu.Unlock(); if cur != log { return errReopening }`. This closes the window: if t.log is still log while lmu is held, fail's dropLeases has not yet run and will drop the new lease after the handler releases lmu. If t.log has changed, the caller gets the 503 reopening answer it would have got a moment later. Add a regression test with a pause between c.log() and lmu, as the repro does, but with a [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** The impact is real but gated by a very narrow race: a take must have read the old log from c.log() and then reach lmu after dropLeases, but before the old log's Close. Once it happens, the effect lasts only while a client keeps renewing, so I rate it low rather than the claimed medium. The claimed failure scenario matches what I observed: renews succeed forever, every commit gets 503, and the consumer flock is held (the lock file is separate from the log lock, so quill's Log.Close does not release it). The held lease also blocks new takers with 409 lease_held until the client stops renewing. T [...]

### F47: Consumers are unbounded; quill never deletes lock files

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** security. **Found by:** C-rest, D-rest.
- **Outcome:** fixed, `d5e9bd0`.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:229-257`, `server/lease.go:260-286`, `server/lease.go:165`, `server/lease.go:299`, `server/storage.go:42-48`, `docs/executive-summary.md:21`, `docs/architecture.md:128`, `docs/design/scope.md:62`, `server/lease.go:158`, `server/lease.go:229`, `server/lease.go:260`.

**Claim.** Register, delete and take have no consumer count cap, and lock files are never removed, so every-resource-bounded claims are false and a wildcard principal can fill the directory.

**Failure scenario.** Looping commit with new names created 602 files with no refusal (verified); at scale fills inodes and slows GET consumers.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F47 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./server -run TestF47Unbounded -count=1 -v`
- Observed:

```
f47_test.go:22: after 600 registers: 1200 files in consumers/
f47_test.go:33: after deleting all 600: 600 files remain, 600 are .lock
--- PASS: TestF47Unbounded (7.51s)
All 600 POSTs from one principal succeeded with no 4xx/429 (the get helper fails the test on a non-2xx). Each consumer leaves two files (offset and lock). After DELETE of every consumer, 600 .lock files remain.
```

- Program: server/f47_test.go (in-package test, copy only): cfg := testConfig(t); s := start(t, cfg); ts := serveHandler(t, s); for i<600 { get[wire.ConsumerResponse](t, ts, "POST", base+"/consumers/c"+i, "mallory", "", wire.RegisterRequest{}) }; count entries in <root>/events/consumers; then DELETE each via get[struct{}] and count remaining *.lock entries. The test's testConfig uses the allowAll test authorizer, which models a wildcard consume grant. The test has a stray, meaningless lease loop at the end that does not affect the result.
- Not executed: Real inode exhaustion at scale (millions of files) and the measured slowdown of GET /consumers were not run. Both are inferred from the 600-file result and from handleConsumers listing every file. Running with the real access-file authorizer and a '*' consume grant was not done.

**Recommended fix.** Add a per-topic consumer cap, for example limits.consumers_per_topic with a default. Before creating a consumer in handleRegister and in the lease-create path (lease.go:165), under t.lmu, count the existing consumers with log.Consumers(). Count or cache by name so that a request for a name that already exists is not refused. Refuse a new name over the cap with a documented status and code, such as 429 or 503 with a new code, and add a row to the status table in protocol.md (decision 20) and to the bounds list in architecture.md:128. quill keeps the .lock files after delete, so the cap must count lock files as well as offset files, or the relay must document that deleted names still count tow [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** The finding is real and reproduced. I rate it low rather than medium. Creating names needs a consume grant that is a wildcard or a prefix, which the owner controls. Each file is a few bytes, and inode exhaustion needs on the order of 10^6 or more requests, which per-principal and global concurrency bounds slow but do not prevent. The doc claim 'every resource a client can grow is bounded' is false for consumers. The never-deleted lock file is quill v0.2.1 behaviour and is documented there, so the relay can only mitigate it with a cap. I did not run or test the GET /consumers slowdown claim.

### F48: Post-wait read held outside request slots

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** security. **Found by:** C-rest.
- **Outcome:** fixed, `e7ba68d`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:81-111`, `server/http.go:45-49`, `server/http.go:407-420`.
- **Decisions touched:** 48, 52.

**Claim.** After a wait, scan and write run under waiting limits only, holding up to ~8-12 MiB per request.

**Failure scenario.** 256 waiting reads wake on one append and hold ~2-3 GiB with slow clients. Inferred.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F48 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test -count=1 -run TestF48 -v ./server (also with -race)`
- Observed:

```
Without -race, two runs:
  f48_test.go:57: waiting now 256 (still held after wake); slots in flight 0
  f48_test.go:58: heap before 11 MiB, after wake with stalled clients 1704 MiB (delta 1692 MiB)
  f48_test.go:59: request slots in use: 0 of 64
(second run: waiting 254, delta 1704 MiB)
With -race: 157 still waiting when sampled, delta 1029 MiB, no data race reported. Race overhead and timing differences mean the -race number is not comparable.
```

- Program: server/f48_test.go in the copy. Limits{Wait: 60s, WaitingPerPrincipal: 16, Waiting: 256}. Start 256 HTTP/1.1 GETs on separate connections to /records?from=1&wait=60000, spread over 16 principals p0..p15. Never read or close the responses. Wait until waitingNow(s)==256, then runtime.GC and debug.FreeOSMemory and record HeapAlloc. Append 118 records of 32 KiB (about 3.75 MiB, under the 4 MiB body limit) as principal 'edge'. Sleep 5 s. Record HeapAlloc, s.waiting total and s.slots.total. Finish with ts.CloseClientConnections().
- Not executed: A run against the real daemon over a real network with slow clients, and the Serve path with its connection limits (Conns, ConnsPerAddress). I did not start containers. The test used httptest with a loopback TLS server. Reproduced only with a client that stops reading, which is the claimed scenario. The reproduction used 16 principals, because a single principal is capped at 16 waiting reads.

**Recommended fix.** There are two parts, both in read.go. (1) Behaviour-preserving: drop the extra copy at line 111 by writing the 10-byte frames header and then the body in two c.w.Write calls, or by having scan prepend the header room. This takes the per-request hold from about 6.6 MiB to about 4 to 5 MiB. (2) Bound what is held after the wake. After ReadWait returns nil, re-take a request slot with s.slots.take(c.principal, lim.PerPrincipal, lim.Concurrent, "requests in flight") before the second scan, and return the 503/429 with Retry-After if it is full. Do this after releasing the waiting place, or hold both. This restores the 64 x ~4 MiB bound. It changes what a correct client can observe, because a woke [...]

**Behaviour changing:** yes. **Changes semantics:** yes.

**Skeptic's note.** Verified by running the test: the memory growth (about 1.7 GiB across 256 stalled reads, 0 request slots in use) and that the waiting count stays at 256 during the stalled writes. Verified by reading the code: the double copy at read.go:111 and the absence of any slot re-take. Inferred: that a real slow client behaves like the non-reading test client. WriteTimeout (2m30s) then bounds how long the memory is held, so it is a bounded transient and not a leak. The attacker needs 16 or more authenticated principals with read rights, or one principal per 16 waiting reads, which limits the severity. [...]

### F49: Client preallocates from response frame count

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** security. **Found by:** C-rest.
- **Outcome:** fixed, `a3c7f0b`.
- **Anchors** (at the audited tree `f235ae5`): `client/reader.go:84-88`, `client/client.go:273-275`, `internal/wire/frames.go:49-75`, `internal/wire/wire.go:7-9`.
- **Decisions touched:** 31.

**Claim.** make([]Record,0,Count) is sized from a count bounded only by the 128 MiB cap (about 30x amplification).

**Failure scenario.** Hostile relay sends ~44.7M 3-byte frames; client allocates ~3.9 GB and is OOM-killed. Inferred.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F49 && GOWORK=off GOPRIVATE=github.com/netstar-labs go test ./client -run TestF49 -count=1 -v`
- Observed:

```
f49_test.go:22: body=134217672 bytes (128.0 MiB), frames=22721888, avg 5.91 B/frame, sizeof(Record)=88
f49_test.go:36: err=relay client: record 1: envelope: invalid: empty
f49_test.go:38: TotalAlloc delta = 2.13 GiB; predicted make = 1.86 GiB; amplification vs body = 17.0x
--- PASS: TestF49
```

- Program: In-package test client/f49_test.go in the copy. It builds a body with wire.AppendFramesHeader(nil,n) followed by wire.AppendFrame(frames, seq, 0, nil) for seq=1..N, until the body is just under maxResponse. It serves the body from serveTLS with a handler that writes 200 and the body. It then calls dial(t, ts, nil).Reader("t").Read(1,0) between two runtime.ReadMemStats calls and logs the TotalAlloc delta.
- Not executed: Not run: an actual OOM kill under a memory-limited process or cgroup. The preallocated pages were likely untouched, since decoding failed at record 1, so RSS was not measured. Command to run: GOMEMLIMIT or a cgroup limit around the test with /usr/bin/time -l, using valid envelopes.

**Recommended fix.** In client/reader.go:88, cap the preallocation: recs := make([]Record, 0, min(frames.Count, 1024)). Optionally also cap it at limit when limit > 0. append grows the slice as needed and the results are identical, so a correct client sees no change. Use a fixed cap rather than deriving one from len(body), which would still allow about 15x.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** I corrected the claim's magnitude: about 17x or 1.86 GiB of make, not 30x or 3.9 GB. It is a hostile-relay-only scenario against a pinned and verified relay. The allocation is virtual and mostly untouched unless the frames carry decodable envelopes, which are larger and so reduce the frame count. Low severity stands.

### F50: signal.NotifyContext leaves CLI verbs and daemon uninterruptible

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** correctness. **Found by:** C-rest.
- **Outcome:** fixed, `9e1d8f0`.
- **Anchors** (at the audited tree `f235ae5`): `cmd/quill-relay/main.go:131-135`, `cmd/quill-relay/main.go:203`, `cmd/quill-relay/main.go:441`, `cmd/quill-relay/main.go:518`, `client/reader.go:202-241`, `cmd/quill-relayd/main.go:48`, `cmd/quill-relayd/main.go:120-129`.

**Claim.** NotifyContext is never stopped; verbs ignoring ctx cannot be interrupted and a second signal to relayd is swallowed during drain.

**Failure scenario.** Ctrl-C on stat against a silent relay does nothing for 30s; second SIGTERM during drain ignored. Inferred.

**Reproduction** (performed on a scratch copy, never the repo source).

- Command: `cd /Users/mac/Development/nslabs/quill-relay/.audit/repro/F50 && export GOWORK=off GOPRIVATE=github.com/netstar-labs && go build -o bin-qr ./cmd/quill-relay && go build -o bin-silent ./silent && (./bin-silent & echo $! > silent.pid); sleep 1; ./bin-qr keygen -out id2.key -relay https://127.0.0.1:47124 -pin $(printf 'ab%.0s' $(seq 32)); ./bin-qr stat -identity id2.key -topic events & P=$!; sleep 1; kill -INT $P; sleep 4; kill -0 $P && echo alive; kill -TERM $P; sleep 1; kill -0 $P && echo alive2; kill -KILL $P`
- Observed:

```
SIGINT sent at t=1s
alive at t=5s (4s after SIGINT)
alive at t=6s after second signal (SIGTERM)
elapsed 6s   (process only ended because of SIGKILL)
```

- Program: silent/main.go (in the scratch copy): a TCP listener on 127.0.0.1:47124 that accepts connections and holds them open for a minute, never speaking TLS. The unmodified cmd/quill-relay binary built from the copy runs `stat` against it with a keygen-made identity pinned to that address, and the script sends SIGINT then SIGTERM to it. The earlier attempt with `nc -l` closed the connection and let stat exit with EOF, so it proved nothing.
- Not executed: The relayd drain case: run quill-relayd with a long drain and an in-flight request, send SIGTERM twice, and observe that the second one does not terminate it. Not run because it needs a configured daemon and a request held open. Suggested: build ./cmd/quill-relayd, hold a slow read open, `kill -TERM` it twice. Also not run: waiting the full 30 s for stat to time out by itself; that figure comes from reading client.go:75.

**Recommended fix.** Smallest change, stdlib only, in all three mains (cmd/quill-relay, cmd/quill-relayd, cmd/quill-ship): after creating ctx, add `go func(){ <-ctx.Done(); stop() }()`. This restores default signal handling once the first signal arrives, so a second Ctrl-C or SIGTERM kills the process, including during relayd's drain. For the CLI's first-signal problem, give Reader.Stat, Head, OffsetForTime, Consumers and Client.Topics context-taking variants, or `...Context` forms, so the verbs can pass ctx through to control(). The verbs that currently discard ctx are topics, stat, commit, streams and similar. The client API change is optional; the stop() goroutine alone gives a working second-signal escape.

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** I built binaries and a silent listener only inside the scratch copy at /Users/mac/Development/nslabs/quill-relay/.audit/repro/F50. The first build wrote a binary to /tmp, which I removed. No containers were started and the repository was not edited.

### F25: Ahead-of-log checkpoint removal not durable

- **Verdict:** PLAUSIBLE. **Severity:** low. **Dimension:** correctness. **Found by:** C-streams.
- **Outcome:** deferred (PLAUSIBLE, not reproduced).
- **Anchors** (at the audited tree `f235ae5`): `server/rebuild.go:66-72`, `server/rebuild.go:143-148`, `server/topic.go:278-282`.
- **Decisions touched:** 42, 6.

**Claim.** rebuild removes the checkpoint without fsyncing the directory.

**Failure scenario.** Power loss restores the removed checkpoint after the log grew past it; stale marks cause retries to be dropped as duplicates. Not run.

**Reproduction** (NOT performed; the verdict is PLAUSIBLE).

- Not executed: Not run: I could not simulate a power loss that drops an unsynced directory unlink with the real os package, and the task forbids starting containers or a fault-injecting VM. I only read the code and the decision rows. To check by hand, the test would need an fsync-faithful filesystem shim, or a crash-consistency tool such as a dm-log-writes or dm-flakey device. With it: (1) write a checkpoint with CentralSeq 50 for log L, then restore L's directory so head is 10; (2) start the topic so rebuild [...]

**Recommended fix.** In server/rebuild.go, factor the directory-sync tail of writeCheckpoint (lines 143-148) into a helper such as syncDir(dir string) error. Call it right after os.Remove in the ck.CentralSeq > head case, and return a wrapped error from rebuild if it fails. Treat fs.ErrNotExist from Remove as success. rebuild already returns on a Remove error, and load() closes the log and fail() retries with backoff, so the failure path needs no new handling. The fix uses stdlib only and changes nothing a correct client can observe. It only makes a crash during the window safe.

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** The verdict is PLAUSIBLE rather than CONFIRMED because I did not run or reproduce power loss, so the stale-mark failure is inferred from reading the code. Directory-entry durability on POSIX is reported from general filesystem behaviour and is not tested here. Severity stays low because the window is narrow, the trigger is rare, and a later successful checkpoint write repairs it.

### F13: Key rotation grace default applied twice

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** correctness. **Found by:** A-simplify.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/enrol.go:131-134`, `internal/keys/store.go:112-114`, `server/keys.go:62-76`.

**Claim.** OpenStore and handleRotate each apply DefaultGrace.

**Why refuted.** The defaulting is written twice, but both sites use one constant, so the value the store enforces and the value rotate reports cannot differ in the current code. The claimed failure needs a future edit that nobody has made. This is duplicated code, not a reproducible correctness bug.

### F30: Enrolment starved by shared budgets

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** security. **Found by:** C-enrol.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/enrol.go:52-71`, `server/enrol.go:81`, `server/http.go:280-283`, `server/http.go:415`, `server/http.go:78-79`, `docs/design/decisions.md:79`.
- **Decisions touched:** 71, 70, 68.

**Claim.** Refusals count against the global 60/min bucket and shared principal-empty slots, so about 12 addresses block enrol and rotation.

**Why refuted.** The mechanism is real, but it is the accepted design (decision 71), documented in docs/protocol.md and pinned by tests, so it is not a defect. 12 addresses x 5 attempts = 60 does fill the global bucket, and a further enrol or rotation-redeem then gets 503 busy until the minute rolls. That is the stated behaviour. The finding supplies no new fact that makes it a bug rather than a tradeoff the owner already chose.

### F33: Bindings file and directory trusted without mode/owner check

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** security. **Found by:** C-enrol.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `internal/keys/store.go:105-110`, `internal/keys/store.go:127-140`, `internal/keys/store.go:161-190`, `server/access.go:64-67`, `internal/keys/file.go:71`, `docs/protocol.md:397-401`.
- **Decisions touched:** 66, 72.

**Claim.** Bindings file is opened without mode or owner checks; state dir mode is not checked; access file lacks owner check.

**Why refuted.** The missing checks are real, but the claimed failure needs the operator to loosen the state directory or the bindings file first. Nothing in the code creates that state. The relay creates the directory mode 0700 and the files mode 0600, and it already checks the state directory's owner. I could not show the claimed cross-user takeover.

### F43: DELETE of nonexistent consumer leaves lock file; ENOENT misreported

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** security. **Found by:** C-status.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:247-257`, `quill@v0.2.1/consumer.go:327-336`, `quill@v0.2.1/lock_unix.go:28-34`, `server/access.go:25-31`.

**Claim.** DeleteConsumer creates a lock file for missing names, and any ErrNotExist maps to 404 unknown_consumer.

**Why refuted.** The mechanism is real, but it is not a security issue. DELETE of a missing consumer does leave an empty lock file. The same principal already has a strictly stronger way to create files with those names, so DELETE adds no capability. The ENOENT-to-404 mapping only matters if the consumers directory has been removed from outside the relay, and the relay's own paths never do that.
