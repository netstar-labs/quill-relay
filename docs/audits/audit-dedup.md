# quill-relay audit: duplication

*Audit of quill-relay `f235ae5`, run 2026-11-14 to 2026-11-15 as the A1 adversarial audit. Verdicts are the skeptics' (default REFUTED; every correctness and security finding reproduced on a scratch copy). 'Fixed' names the commit on `main`. The summary and the ledger are in [audit-findings.md](audit-findings.md); what was deliberately not changed is in [audit-followups.md](audit-followups.md).*

**15 findings: 11 CONFIRMED, 1 PLAUSIBLE, 3 REFUTED.** Ranked by verdict, then severity.  

| ID | Verdict | Sev | Outcome | Title |
|---|---|---|---|---|
| F03 | CONFIRMED | low | fixed, `7f9d07c` | Atomic write and dir fsync implemented repeatedly |
| F04 | CONFIRMED | low | fixed, `1889ef6` | Client.postAppend re-implements Client.call |
| F05 | CONFIRMED | low | fixed, `7cfb365` | Batch cutting and 413 halving duplicated in Producer and Stream |
| F10 | CONFIRMED | low | fixed, `a298eec` | Bounded body read duplicated |
| F11 | CONFIRMED | low | fixed, `809aa5b` | server.Check duplicates Config.withDefaults validation |
| F12 | CONFIRMED | low | fixed, `c2c0cc6` | Refusal rows and TLS gate rebuilt inline |
| F16 | CONFIRMED | low | fixed, `28a44a8` | Strict JSON decode and bounded read repeated |
| F20 | CONFIRMED | low | fixed, `92991f0` | Name-rule message repeated as literals |
| F21 | CONFIRMED | low | fixed, `db3178c` | File-lock acquisition written twice |
| F22 | CONFIRMED | low | fixed, `d427114` | last_sum encoding split between server and client |
| F23 | CONFIRMED | low | fixed, `aec634a` | Rate-limited log warning written twice |
| F02 | PLAUSIBLE | low | deferred (PLAUSIBLE, not reproduced) | 32-hex-to-[16]byte parse copied five times |
| F15 | REFUTED | low | refuted, no work | Four backoff schedules; shipper's lacks jitter |
| F18 | REFUTED | low | refuted, no work | Checkpoint stream ordering defined twice |
| F19 | REFUTED | low | refuted, no work | config.Limits and server.Limits duplicated |

### F03: Atomic write and dir fsync implemented repeatedly

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** fixed, `7f9d07c`.
- **Anchors** (at the audited tree `f235ae5`): `server/rebuild.go:115-149`, `internal/keys/file.go:114-139`, `internal/keys/file.go:169-201`, `internal/keys/file.go:172-191`, `internal/keys/file.go:194-201`.

**Claim.** Write temp, Sync, Close, Rename, dir Sync exists in keys.writeFile, keys.Create (partial) and server.writeCheckpoint, with syncDir duplicated.

**Basis.** Every stated fact checks out against HEAD f235ae5. Two full copies of the write-temp, Sync, Close, Rename, dir-Sync sequence exist (internal/keys/file.go:172-192 and server/rebuild.go:117-149). The directory fsync is a named function in keys (file.go:194-201) and is inlined in rebuild.go:143-148. keys.Create (file.go:114-139) shares only the write, Sync, Close and syncDir tail.

**Recommended fix.** Add a small stdlib-only internal package, for example internal/atomicfile. It exports SyncDir(dir) and WriteFile(path string, data []byte, tmp string). When tmp is empty it uses os.CreateTemp(dir, base+".tmp*"), as keys does today. When tmp is non-empty it uses OpenFile(tmp, O_WRONLY|O_CREATE|O_TRUNC, 0o600), as the checkpoint does today. Both modes share the sequence Write, Sync, Close, Rename, Remove-on-error, SyncDir. Replace keys.writeFile with a call to the helper (keys stays on CreateTemp), and replace writeCheckpoint's body after AppendCheckpoint with a call using path+".tmp" and the SyncDir tail. Have keys.Create call atomicfile.SyncDir. Leave Create's O_EXCL no-clobber logic alone, [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The duplication is real, but only two full copies exist. Create is a partial overlap, and only its syncDir call is reusable. The claimed failure (a hardening applied to one copy and not the other) is hypothetical, and both copies currently fsync the file and the directory identically. Whether the refactor is worth a new package is the owner's call.

### F04: Client.postAppend re-implements Client.call

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** fixed, `1889ef6`.
- **Anchors** (at the audited tree `f235ae5`): `client/client.go:279-319`, `client/client.go:357-386`, `client/client.go:277-312`, `client/client.go:354-376`, `client/client.go:336`, `client/client.go:383`, `client/reader.go:86`, `client/reader.go:267`, `client/reader.go:270`, `client/identity.go:207`.

**Claim.** postAppend repeats call's request, learn, bounded read and statusError pipeline; only content type, read limit and 200 handling differ. The unusable-answer error is also hand-built in six places.

**Basis.** I checked every stated fact against client.go, reader.go and identity.go at HEAD. postAppend (client.go:357-386) repeats call (client.go:279-319) step for step: build the request, c.http.Do, defer Close, c.id.learn(resp), a bounded io.ReadAll over io.LimitReader, and statusError for any non-200.

**Recommended fix.** Extract a method `do(ctx, req *http.Request, okLimit int64) (answer []byte, err error)`. It runs Do, defers Close, calls c.id.learn(resp), and reads with LimitReader(okLimit+1) on a 200 and wire.MaxErrorBody+1 otherwise. On a non-200 it returns c.statusError(resp, answer). On a 200 it returns the bytes read, and leaves the oversize check to the caller. call then keeps its own `len(answer) > maxResponse` check and its message. postAppend passes wire.MaxErrorBody and gets the same 4097-byte slice as today, so DecodeAck rejects it with the same error text as now. Neither function's request construction or the timeout moves: control keeps the timeout around call, and postAppend keeps its own. If [...]

**Behaviour changing:** yes. **Changes semantics:** no.

**Skeptic's note.** The duplication is real, but severity is low, not medium. The two paths share no limit constant that could drift: their read limits are deliberately different and are visible in the code. The claimed scenario, a change to shared steps landing in only one path, is plausible but hypothetical. The one place where the difference could show is the 200 oversize check, and a fix that keeps that check in the callers leaves behaviour identical.

### F05: Batch cutting and 413 halving duplicated in Producer and Stream

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** fixed, `7cfb365`.
- **Anchors** (at the audited tree `f235ae5`): `client/stream.go:74-86`, `client/stream.go:102-105`, `client/producer.go:312-325`, `client/producer.go:330-337`, `client/producer.go:313-322`, `client/producer.go:328-337`, `client/stream.go:75-84`, `client/stream.go:100-105`, `client/producer.go:268-283`, `client/stream.go:97-112`.

**Claim.** Stream.Append and Producer.send contain the same batch-cut loop, request encoding loop and 413-halving rule, with similar retry classification.

**Basis.** The duplication is real and the cut and encode loops are line-for-line identical. The claim overreaches in two places: the retry classification is only partly similar, and the severity is too high. Replacing the cut loop with a shared helper keeps the client and server tests green.

**Recommended fix.** Add one unexported helper beside recordOverhead in client/producer.go: `batchLen(count, limit, maxBytes int, payload func(i int) int) int`, which holds the cut loop. Call it from Stream.Append and Producer.send. Producer must still call it under p.mu. Optionally add a small encode helper that takes the id, first and a record iterator, but a shared halve helper is not worth adding because the rule is `if 413 && n > 1 { limit = n/2 }`. Do not unify the retry classification. Skip the record-to-StreamRecord alias unless the field renames inside the Producer are wanted, because the alias buys little on its own. Add a table test of batchLen.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The duplication is real, but about 8 lines are duplicated, one constant is already shared, and tests pin both paths. The divergence scenario is hypothetical, so the claimed medium severity is high and I rate it low. The claim that the retry classification is similar holds only for the backoff line. The 'alias record to StreamRecord' part is cosmetic and widens the diff. The repro changed only the cut loop. It did not exercise the encode helper, the halve helper or the alias, so those parts are not verified.

### F10: Bounded body read duplicated

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify.
- **Outcome:** fixed, `a298eec`.
- **Anchors** (at the audited tree `f235ae5`): `server/http.go:383-390`, `server/http.go:439-446`.

**Claim.** control and handleAppend duplicate MaxBytesReader read and 413/400 mapping.

**Basis.** Verified by reading server/http.go at HEAD f235ae5. The two blocks are the same code apart from the limit expression. Both do io.ReadAll(http.MaxBytesReader(c.w, c.r.Body, <limit>)). Both map *http.MaxBytesError to refuse(413, wire.CodeTooLarge, "the body is over the limit of %d bytes", <limit>). Both map any other read error to refuse(400, wire.CodeMalformed, "the body could not be read").

**Recommended fix.** Add one method in server/http.go: func (c *call) readBody(limit int64) ([]byte, error). It calls io.ReadAll(http.MaxBytesReader(c.w, c.r.Body, limit)). On errors.As(err, &*http.MaxBytesError) it returns refuse(http.StatusRequestEntityTooLarge, wire.CodeTooLarge, "the body is over the limit of %d bytes", limit). Any other error returns refuse(http.StatusBadRequest, wire.CodeMalformed, "the body could not be read"). In control, use body, err := c.readBody(wire.MaxControlBody) and return zero, err on failure. In handleAppend, use body, err := c.readBody(lim.BodyBytes) and return err on failure. Keep the ContentLength pre-check in handleAppend where it is. Standard library only, no new imports.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Only two read sites exist, so the saving is about ten lines. The helper also keeps the 413/400 mapping in one place for any later body-reading handler. The one thing to watch is that the extracted helper must keep passing c.w to MaxBytesReader. That is how the connection gets closed after an oversize body, and decision 38 relies on that behaviour.

### F11: server.Check duplicates Config.withDefaults validation

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** fixed, `809aa5b`.
- **Anchors** (at the audited tree `f235ae5`): `server/server.go:146-195`, `server/server.go:197-217`, `server/server.go:312-325`, `server/server.go:314-326`, `server/server.go:147`, `server/server.go:199`, `server/access.go:61`, `server/http.go:97-106`, `client/client.go:193-202`, `server/server.go:173-184`, `ship/ship.go:108-125`.

**Claim.** Check restates withDefaults' Root and negative-count checks; the bad closure is defined three times; def/dur closures are also copied (cmp.Or covers them).

**Basis.** Every stated fact is present in the code. The claimed failure is a drift risk, not a current bug. I changed a copy to share the validation and it kept the observable behaviour I checked. Two details are slightly off. The `bad` closure at server/access.go:61 is a variant, not a copy: its format also includes `r.path`.

**Recommended fix.** In server/server.go, add a package-level `badConfig(format, args...)` and replace both local `bad` closures (:147 and :199) with it. Add `func (c *Config) validate(auth bool) error` that runs Root, then the Authenticator, Authorizer and *Keys checks only if `auth` is true, then Limits.withDefaults, the negative-count check and validTopics, in the existing order. `withDefaults` calls `validate(true)` and then applies the defaults with `cmp.Or`. `Check` becomes `return cfg.validate(false)`. Optionally replace the `def` and `dur` closures in server/http.go and client/client.go with `*v = cmp.Or(*v, d)`. Do not put the auth checks in front of the Limits check for `Check`. Keep `auth` as a parame [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The drift scenario is hypothetical. Today Check and withDefaults agree on every rule except the deliberate Authenticator and Authorizer exclusion. This is a maintenance-risk dedup, not a live defect, so low severity is right. The drift that the shared helper prevents is exactly the case where `-check` reports usable for a config New refuses.

### F12: Refusal rows and TLS gate rebuilt inline

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** fixed, `c2c0cc6`.
- **Anchors** (at the audited tree `f235ae5`): `server/lease.go:229-286`, `server/lease.go:148-153`, `server/lease.go:280-284`, `server/lease.go:150-153`, `server/lease.go:281-284`, `server/http.go:285`, `server/enrol.go:86`, `server/enrol.go:121`, `server/http.go:306`, `server/enrol.go:117`, `server/http.go:316-318`, `server/enrol.go:17-24`.

**Claim.** lease_held (with Expires+1), 401, 404 refusals and the TLS 1.3 gate are constructed repeatedly; unleased has an awkward body flag/callback.

**Basis.** Every stated duplication exists in the code, and a scratch-copy refactor of the two clearest ones (leaseHeld, tls13) builds, vets and passes the server tests under -race. Only the duplication claim is confirmed. The scenarios are hypothetical drift risks, and the "awkward unleased" part is a style opinion that I do not endorse.

**Recommended fix.** Add `leaseHeld(l *lease) *refusal` (409 lease_held, Expires = l.expires.Unix()+1 with the "never early" comment). Call it from handleLease (lease.go:150) and unleased (lease.go:281). Add `tls13(r *http.Request) bool` and use it in authenticate (http.go:316) and wellFormed (enrol.go:18). Optionally add `unauthenticated()` and `noRoute()` returning the bare refusals. The http.go:285 site must keep adding its own cause and Connection: close. Do not restructure unleased. Its body flag and callback serve two real callers, and the claim that they are awkward is a style judgement. No decision row is touched.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** This is a low-value cleanup. The lease_held rounding duplicate (Expires+1 in two places) is the only copy where drift could matter to clients. The 401 and 404 copies are identical strings in routes that the tests already pin. wellFormed and authenticate share only the TLS 1.3 test. The claim that tightening authenticate does not tighten wellFormed is real only if the shared helper is not introduced, and wellFormed also checks keys.State separately.

### F16: Strict JSON decode and bounded read repeated

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** fixed, `28a44a8`.
- **Anchors** (at the audited tree `f235ae5`): `internal/keys/file.go:54`, `internal/config/config.go:99`, `server/access.go:75`, `internal/wire/control.go:183`, `internal/keys/file.go:57-58`, `internal/keys/file.go:74-77`, `internal/keys/store.go:173-176`, `server/access.go:18-19`, `server/access.go:68-71`.

**Claim.** RejectUnknownMembers decode is written four times and the 4 MiB bounded read three times with two limit constants.

**Basis.** Every factual statement checks out at HEAD f235ae5 by reading the code. Strict decode: keys/file.go:54 `jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true))` (wrapped as decodeStrict, called at file.go:88 and store.go:178), config.go:99, server/access.go:75, wire/control.go:183, so four spellings.

**Recommended fix.** Add to internal/codec (stdlib only) two small helpers. `DecodeStrict(b []byte, v any) error` is exactly `jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true))`. `ReadLimited(r io.Reader, max int) ([]byte, error)` does `ReadAll(LimitReader(r, max+1))` and returns a sentinel such as codec.ErrTooLarge when len > max. Then do four things. (1) Replace keys.decodeStrict, config.go:99, access.go:75 and wire.DecodeControl's inner call with codec.DecodeStrict, keeping the callers' own error wrapping (ErrMalformed, ErrConfig, ErrUnavailable). (2) Replace the three bounded reads with codec.ReadLimited, and let each caller map the sentinel to its existing message, so the text and the error class sta [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The duplication is real and the claimed anchors are exact, but the claimed harm is weak. There is no short-read bug to miss, the four decodes are one-liners, and the two 4 MiB caps are separate operator-file bounds. The cap of 4 MiB on the access file and the key and bindings files is a separate bound per file kind, which looks intentional. A sentinel-error design is needed to keep the three differing error messages byte-identical. wire.DecodeControl is already a named strict decoder for 4 KiB request bodies, so folding it in only changes which function holds the option. Outside the stated sco [...]

### F20: Name-rule message repeated as literals

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** fixed, `92991f0`.
- **Anchors** (at the audited tree `f235ae5`): `server/server.go:206`, `server/access.go:83`, `server/lease.go:98`, `internal/keys/store.go:299`, `internal/keys/store.go:371`, `internal/config/config.go:38`, `server/access.go:87-89`, `server/access.go:93-95`, `envelope/envelope.go:51`, `envelope/envelope.go:91`, `internal/wire/checkpoint.go:63`.

**Claim.** The ValidName rule text is retyped in five strings with 200 hardcoded; access.go repeats an identical topic check.

**Basis.** The core facts hold at HEAD f235ae5, and a byte-identical refactor is possible. I did not run any build or test; the evidence is source reading and grep. (1) The rule text "1 to 200 characters of [a-z0-9_-], no leading underscore" is retyped in exactly five runtime message strings. The 200 is hardcoded in each, although internal/codec/codec.go:78 defines `const MaxName = 200`.

**Recommended fix.** In internal/codec/codec.go, add `const NameRule = "1 to " + "200" + ...` or `func NameRule() string` built with strconv.Itoa(MaxName). It must produce exactly "1 to 200 characters of [a-z0-9_-], no leading underscore". Optionally add `func NameError(kind, name string) string` or `error`, formatting `%s %q: <rule>`. Use it at the five message sites: server/server.go:206, server/access.go:83, server/lease.go:98 and internal/keys/store.go:299 and :371. Fold the duplicated access.go topic check (:87-89 and :93-95) into one local closure with the same message. Leave envelope.go, checkpoint.go and the config.go struct tag alone. For the tag and the two docs files, add one test that asserts they co [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The duplication is real but cosmetic. Decision 32 says Phase 6 may not widen the rule without a new envelope version, so MaxName is unlikely to change. The stale-message scenario would also hit the config tag and the docs, which this fix cannot reach, so the test guard matters as much as the helper. Three of the eleven anchors (envelope.go:51, envelope.go:91, checkpoint.go:63) are not duplicated text and should be dropped from the finding.

### F21: File-lock acquisition written twice

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** fixed, `db3178c`.
- **Anchors** (at the audited tree `f235ae5`): `internal/keys/file.go:147-157`, `internal/keys/store.go:262-271`.

**Claim.** flock acquire is duplicated in keys.Update and Store.change.

**Basis.** Every stated fact verified in the code. The same 8-line lock-file open and flock sequence appears in keys.Update and Store.change. These are the only two Flock sites outside .audit. A lockFile(path) helper that leaves each caller's error handling unchanged keeps observable behaviour identical. I confirmed this by applying it in a scratch copy and running the package tests under -race. The change is a pure refactor.

**Recommended fix.** Add an unexported helper in internal/keys/file.go: func lockFile(path string) (*os.File, error). It opens path+".lock" with O_RDWR|O_CREATE and mode 0o600 and takes syscall.Flock(LOCK_EX). If the flock fails it closes the file before returning the error. In Update, call lockFile(path), wrap the error as fmt.Errorf("key file: %w", err), and keep defer lock.Close(). In Store.change, call lockFile(s.path), return the error bare, and keep defer lock.Close() after s.mu.Lock(). Remove the syscall import from store.go if nothing else there uses it. In the scratch copy the build still passed after the edits, which suggests store.go uses syscall elsewhere, but I did not check.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The failure scenario is hypothetical: today both sites are correct and identical. A divergence would only appear if someone changed one site, for example adding retry on EINTR, a non-blocking flock with timeout, or an fsync of the lock file, and forgot the other. The two sites guard different files, so the risk is maintenance only. The helper must keep the error-wrapping difference at the call sites and must close the file on flock failure, as the original did through its early defer. The lock still releases on Close, as before.

### F22: last_sum encoding split between server and client

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** fixed, `d427114`.
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:266`, `client/stream.go:137-139`, `internal/wire/control.go:114-117`, `internal/wire/control.go:119-126`.

**Claim.** %08x formatting in server and ParseUint parse in client live outside wire.

**Basis.** Every stated fact checks out against HEAD f235ae5. The server formats the sum with %08x and the client parses it with ParseUint(...,16,32) plus a len==8 check, and wire has only the string field and RecordSum, with no Format or Parse helper. A fix of wire.FormatSum and wire.ParseSum with the same bodies preserves behaviour. Two parts of the claim are overstated, as noted below.

**Recommended fix.** In internal/wire/control.go, add `func FormatSum(sum uint32) string { return fmt.Sprintf("%08x", sum) }` and `func ParseSum(s string) (uint32, bool) { if len(s) != 8 { return 0, false }; v, err := strconv.ParseUint(s, 16, 32); return uint32(v), err == nil }`. Then use wire.FormatSum(wire.RecordSum(...)) at server/read.go:266, and `st.LastSum, st.HasSum = wire.ParseSum(resp.Streams[0].LastSum)` at client/stream.go:137-139. Optionally add a round-trip test in wire, including rejection of 7-digit, 9-digit, signed and non-hex input. Wire bytes and client-observable behaviour stay the same, so there is no semantic change. I did not run it.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** This is a real but cosmetic duplication, and low severity is right. The claimed failure scenario of silently disabling rewind checks is weaker than stated, because the ship test at ship/ship_test.go:337 would go red if the two sides drifted. I ran nothing, so the basis is code reading and test inspection only. The behaviour-preserved claim is inferred from the identical expressions, and the pre-existing tests would confirm it.

### F23: Rate-limited log warning written twice

- **Verdict:** CONFIRMED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** fixed, `aec634a`.
- **Anchors** (at the audited tree `f235ae5`): `server/serve.go:~163-195`, `ship/ship.go:156-169`.

**Claim.** server.budget and Shipper.retrying implement the same once-per-minute-with-count logic.

**Basis.** Every stated fact checks out against HEAD f235ae5. server.budget.allow (server/serve.go:174-190) and Shipper.retrying (ship/ship.go:156-170) both implement "let one line through per minute, count the rest, report the count as held_back on the next line".

**Recommended fix.** Add internal/logbudget, a stdlib-only leaf. Move budget, budgetEntry, budgetKeys and allow(key, now) into it unchanged, exported as `Budget{}` with `Allow(key string, now time.Time) (ok bool, held uint64)`. The zero value must stay usable, because server_test does `var b budget`. Window (time.Minute) and key bound stay inside the leaf. server.notice then calls s.budget.Allow(...). Shipper.retrying keeps `s.stat.Retries++` under s.mu, then calls `ok, held := s.warn.Allow("", s.cfg.now())` on a logbudget.Budget field; this replaces the warned and held fields. Do not call Allow while holding s.mu unless the nesting is intended, and log outside any lock as today. Update the white-box test in ser [...]

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** The duplication is real but small, and no behaviour is wrong today. The claimed failure is only that the two could drift apart later. Two points worth noting. The shipper's cadence is currently untested, so the refactor should add a test before or with it. The leaf is keyed and bounded, which is more than the shipper needs. A single-key limiter type used by both would be smaller, but the keyed table stays in the server.

### F02: 32-hex-to-[16]byte parse copied five times

- **Verdict:** PLAUSIBLE. **Severity:** low. **Dimension:** dedup. **Found by:** A-simplify, B-dedup.
- **Outcome:** deferred (PLAUSIBLE, not reproduced).
- **Anchors** (at the audited tree `f235ae5`): `server/read.go:244-252`, `server/rebuild.go:50-56`, `ship/ship.go:137-145`, `client/reader.go:265-271`, `cmd/quill-relay/main.go:562-568`, `server/read.go:232`, `server/read.go:320`, `client/stream.go:131`, `client/stream.go:148`, `ship/ship.go:338`.

**Claim.** The length-guarded hex.Decode into a [16]byte is repeated in five packages, and stream ID hex encoding is inline in six places; envelope has no parser or String.

**Basis.** The core fact holds. Five length-guarded hex.Decode copies into a 16-byte ID exist at exactly the cited lines, and envelope has no parser or String. But two stated or implied facts fail. The "six inline encode places" count is wrong. The panic scenario is hypothetical, because every copy has its guard today. The claimed fix as worded is also not behaviour preserving: StreamID.String would change two %x outputs.

**Recommended fix.** Add only 'func ParseStreamID(s string) (StreamID, error)' to envelope. It should check len(s)==32 first, then call hex.Decode, and return a sentinel error. Each of the five callers keeps its own message and maps the error to its refusal: 400 CodeMalformed, the startup error, the client error, errUsage. Skip StreamID.String unless main.go:268 and examples/producer/main.go:55 switch from %x to %s. The slog and EncodeToString sites can then use the String method. Add a test with a 33-digit, an odd-length and a non-hex id, plus a case for the shared parser's error text if the sentinel is wrapped.

**Behaviour changing:** no. **Changes semantics:** no.

**Skeptic's note.** Pure maintainability. The five copies are correct and guarded today, so there is no panic at HEAD. The 'medium' severity rests on a hypothetical future omission. The two stated numbers are off: five encode sites, not six. Since the fix as worded would alter two outputs, it is not confirmed as a pure dedup. The scratch repro is in /Users/mac/Development/nslabs/quill-relay/.audit/repro/F02/.

### F15: Four backoff schedules; shipper's lacks jitter

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `client/producer.go:295-305`, `client/producer.go:282-290`, `client/stream.go:112-120`, `client/reader.go:135-140`, `ship/ship.go:221-233`, `client/client.go:80-81`, `server/topic.go:257-272`.
- **Decisions touched:** 41, 50.

**Claim.** Backoff exists with jitter in client.backoff and without in ship.check and topic.fail; cancellable sleep is repeated six times.

**Why refuted.** The finding fails as a dedup claim. Two of its stated facts are wrong, its server scenario does not exist, and its fix is not behaviour-preserving. One narrow part is real. ship.check has no jitter, and that is a low-severity issue, not a medium dedup. What is true (verified by reading the code): - client.backoff (client/producer.go:297-305) doubles from base to limit and takes up to a quarter off at random.

### F18: Checkpoint stream ordering defined twice

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `internal/wire/checkpoint.go:77-83`, `internal/wire/checkpoint.go:97`, `internal/wire/checkpoint.go:158`, `internal/streams/streams.go:148-150`, `internal/streams/streams.go:180`.

**Claim.** Order rule exists as wire.Stream.after and separately in streams.Snapshot and Table.Of.

**Why refuted.** The finding as stated is partly false, so it fails the all-facts-verified bar for a dedup claim. Its core is real, but it covers one site (Snapshot), not two. What holds (verified by reading the code). wire.Stream.after (internal/wire/checkpoint.go:78-83) orders by Principal, then by ID bytes. Snapshot's sort comparator (internal/streams/streams.go:148-150) is cmp.Or(strings.Compare(Principal), bytes.Compare(ID)).

### F19: config.Limits and server.Limits duplicated

- **Verdict:** REFUTED. **Severity:** low. **Dimension:** dedup. **Found by:** B-dedup.
- **Outcome:** refuted, no work.
- **Anchors** (at the audited tree `f235ae5`): `server/http.go:23-63`, `server/http.go:66-87`, `server/http.go:90-125`, `internal/config/config.go:65-86`, `internal/config/config.go:145-157`.
- **Decisions touched:** 79, 80.

**Claim.** Every limit is declared, converted and defaulted in five places.

**Why refuted.** The duplication is real: server.Limits (server/http.go:25-57) and config.Limits (internal/config/config.go:65-86) declare the same 20 fields, and ServerLimits (config.go:145-156) copies them one by one. But two parts of the claim fail. The failure scenario is already caught by a test the authors wrote for exactly this duplication. And "defaulted in five places" is wrong, because the config side does no defaulting. 1.
