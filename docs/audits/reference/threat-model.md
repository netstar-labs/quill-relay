# quill-relay threat model

*Written by pass A3 of the stage 2 audit ([../passes/a3-threat-model.md](../passes/a3-threat-model.md)). The model was drawn from the tree at
`b171f8f` (`main`, after wave W1; `v0.1.5-60`) and then attacked by six lenses against the same tree. Six fixes landed on `main` afterwards
and this document describes HEAD `0ae637f` (`v0.1.5-78`). Every `file:line` below is as read at HEAD: the model step cited `b171f8f`
and the lines in `client/`, `server/`, `internal/codec`, `internal/keys`, `internal/logbudget`, `cmd/` and `ship/` have moved since, so
each was moved by a script over the diff `b171f8f..HEAD` and then read again (section 9 says what was checked). The commit that adds this
file changes only `docs/audits/`. This is the one file of the audit that the project is meant to keep current: when a boundary in
section 5 moves, change its row.*

Update 2026-11-18: the owner answered the held items of pass A3 on 2026-11-18, and all were applied (A3-1, A3-4, A3-5, A3-6, A3-7, A3-8, A3-12, A3-13 and A3-16, and A3-18 to A3-21, which the fixes raised in passing); the applied fixes, the commits and anything still open are in the ledger, ../decisions/stage2-owner-decisions.md. The tables below are as of the audit and are not revised; where a boundary or a finding says that a held item is not applied, it is no longer so. The boundary rows in section 5 were not re-read for these fixes.

Labels: **verified** (run, or the exact lines read, by the party named), **reported** (a lens, a skeptic, an arbiter or a document says
it; the source is named), **inferred** (constructed; the basis is given). The model itself (sections 1 to 5) was written by reading the
code and [scope.md](../../design/scope.md), [decisions.md](../../design/decisions.md) and [protocol.md](../../protocol.md); nothing was
executed in that step, so every enforcement point in section 5 is **verified by read** unless it says otherwise, and every statement in
section 6 that a lens ran something is **reported** from that lens. Where the data says nothing, this document says so.

The protected decisions (2, 3, 12, 18, 19, 25, 27) are the owner's. Where a lead touched one, evidence against it would be reported and not
acted on; no finding of pass A3 argues against any of them (reported: none of the items in the data sets a protected decision).

The adversaries are named T1 to T5 here. The model step called them A1 to A5; they are renamed because `A1` and `A3` are the names of audit
passes and finding ids such as `A1-11` and `A3-4` would otherwise read as adversaries.

## 1. The system in six lines

1. One daemon (`cmd/quill-relayd`) is the single writer of one quill log per topic under `<root>/<topic>/`; its own state is
   `<root>/.relay/` (the bindings file and one checkpoint per topic).
2. Clients speak HTTP/1.1 or HTTP/2 over TLS 1.3 only. Each end is an Ed25519 key inside a throwaway self-signed certificate, and nothing
   in the certificate is trusted.
3. The relay maps a client key to a principal name through `<root>/.relay/bindings`. The access file maps a principal to the topics and
   operations it may use.
4. The relay stores each record in an envelope that carries the principal, the stream id, the stream sequence, the source time and the
   payload.
5. Deduplication is a per-(principal, stream) high-water-mark table, rebuilt from the log and a checkpoint.
6. quill is the storage dependency. It was read and never changed by this pass.

## 2. Assets

| Asset | Where it lives | What protects it |
|---|---|---|
| Acknowledged records and their order | quill segments in `<root>/<topic>/`, written only by the relay | OS file modes (quill v0.2.1 defaults 0600 files, 0700 directories: `config.go:139-147` and `:183` in the quill module, verified by the writer of this record); the acknowledgement is sent only after `log.Sync` (`server/topic.go:186`); the single-writer assertion `server/topic.go:228`; quill's writer lock |
| Attribution of a record to a principal | `Envelope.Principal`, set from the authenticated principal only (`server/topic.go:256-258`, `envelope/envelope.go:56-70`). The principal is a *name* bound to keys, not a key | the `Authenticator` result checked by `envelope.ValidPrincipal` (`server/http.go:425`); the append body has no principal field (`internal/wire/append.go:54-88`) |
| The relay's private key | the key file named by `key` or `next_key`, read by `keys.Load` (`internal/keys/file.go:75`), and in memory in the `tls.Certificate` (`server/keys.go:100-103`) | the mode test `Perm()&0o077 == 0` and "regular file" on the opened file (`internal/keys/file.go:54-72`). No test of the file's owner or of its parent directory |
| Clients' private keys | the client key file (`keys.Create`, `internal/keys/file.go:125`, mode 0600, never overwritten); `Rotate` writes `<path>.new` (`client/identity.go:243-298`) | the same mode test |
| Unredeemed enrolment tokens | the SHA-256 of the secret in `.relay/bindings` (`internal/keys/store.go:70-77`, `Secret.Hash` `internal/keys/file.go:288`). The full bearer token (relay pin, secret, address) exists on the operator's stdout or argv and wherever the operator sends it (`internal/keys/file.go:308`) | a 256-bit random secret; one use; a time to live (default one hour, `cmd/quill-relay/main.go:922`); a constant-time compare over all tokens (`internal/keys/store.go:434-438`); the same 403 for every refusal (`server/enrol.go:122`) |
| The bindings file (key to principal) | `<root>/.relay/bindings`, JSON, replaced whole under `flock` (`internal/keys/store.go:295-351`), strict decode (`internal/keys/store.go:201-203`), re-read when inode, size or mtime change (`internal/keys/store.go:240-256`) | the state directory's mode 0700 and the `ownedBy` uid check on the directory only (`internal/keys/store.go:114-118`, `internal/keys/store.go:144-153`); atomic write at mode 0600 (`internal/atomicfile/atomicfile.go:11-45`). The bindings file itself has no mode test, and nothing but itself records what it has revoked or spent (A3-8, A3-9) |
| The access file | an operator file, strict JSON, reloaded on SIGHUP (`server/access.go:49-106`) | refused if group- or other-writable (`server/access.go:59`); the owner and parent directory are not checked; a bad reload keeps the old rules |
| Consumer offsets | quill consumer files `<root>/<topic>/consumers/<name>` and their `.lock` files; one lease table per topic in memory (`server/lease.go:23-29`, `server/lease.go:171-235`) | the `consume` grant; an exclusive lease with a 128-bit token bound to the principal (`server/lease.go:70-79`). Consumer names are topic-global, not per principal (A3-4, A3-5) |
| The stream table and the checkpoint (dedup state) | memory and `.relay/<topic>.checkpoint` (`server/topic.go:335-364`, `server/rebuild.go:127-135`) | the checkpoint is protected by a CRC-32C only (`internal/wire/checkpoint.go:123`, `internal/wire/checkpoint.go:140`); it is trusted for records at or below its `CentralSeq` (`server/rebuild.go:62-86`) and the log is folded above it |
| Relay availability | the process, its descriptors, request slots, disk, the stream table, the bindings lock | the limits table (`server/http.go:29-93`), `limitListener` (`server/serve.go:92-158`), request slots (`server/http.go:140-221`), the enrolment and rotation budgets (`server/enrol.go:46-105`), the per-principal caps |
| Edge logs | the edge host's quill directory, read by `quill-ship` through `quill.OpenReader` and one protected consumer file (`ship/ship.go:141-158`) | the edge host's OS permissions; the protected consumer; rewind detection (`ship/ship.go:202-236`) |
| The relay's own log | the daemon's standard error | the refusal budget: one line per (principal, kind) a minute (`server/serve.go:173-177`, `internal/logbudget/logbudget.go:32-48`) |

## 3. Adversaries

**T1. A peer with no enrolled key.** Position: any host that can reach the listen port. It can open TCP, complete a TLS 1.3 handshake
with any well-formed Ed25519 key (the handshake deliberately does not test enrolment, `internal/keys/keys.go:154-170`), send a request,
and reach only `POST /v1/enrol` past the 401 (`server/http.go:367-370`). Goals: learn which keys, principals, topics or tokens exist (an
enumeration oracle); guess or steal a token and enrol; exhaust connections, the enrolment budget, CPU or the log; reach any other route.

**T2. An enrolled principal attacking the relay or other principals.** Position: holds a bound key and an access-file entry, possibly a
broad one (`*` topics, consumer prefixes). It can append in its own stream namespace; read whole topics (every principal's records and
attribution are visible to any reader of the topic); take, commit, register and delete consumers by name; reset its own streams; rotate its
own key; and drive every limit up to its bound. Goals: act as or write under another principal; read or write beyond its grants; corrupt,
skip or reroll another principal's consumer offset; erase or reorder acknowledged records; exhaust disk, memory, slots, leases, consumer
names or the checkpoint; keep access after revocation; learn other principals' streams.

**T3. The relay's file system, another local user, the operator's tools.** Position: a local account on the relay host or an edge host, a
backup or restore process, `quill-relay enrol issue|bind|revoke|list` run by an operator, shell history and `ps`, editors, deployment
scripts. It can read or write whatever modes and ownership allow, observe argv and the environment, replace files by rename, restore stale
state, and run the operator CLI concurrently with the daemon. Goals: read the relay or a client private key; read or replace the bindings,
the access file or a checkpoint; steal a token between issue and redeem; make the relay trust forged state; read or tamper with segments.

**T4. A hostile or impersonated relay, as seen by a client, shipper or CLI.** Position: the network path to a client, a DNS or routing
attacker, a relay host whose key was copied, or a compromised relay operator. An impersonator without a pinned key is stopped in the
client's TLS callback (`client/identity.go:78-104`); the realistic hostile case holds a pinned key (compromise, or a stale pin). Goals:
receive a token secret or a lease token; make a client accept another key; make a shipper commit, skip or re-ship records; feed oversized
or malformed bodies; stall producers; read what the client sends.

**T5. Record bytes as input crossing into output.** Position: any appender controls the payload, `SourceAt`, the stream id and sequence
numbers, and the reset `reason` (at most 200 bytes, not checked for UTF-8, `server/read.go:323`). These cross into consumers' programs
(the payload is opaque), the CLI printer (`cmd/quill-relay/main.go:421-480`), the relay's log lines (the reset reason,
`server/read.go:353`), JSON control bodies and the rebuild decoder (`server/rebuild.go:105-111`). Goals: terminal or log injection; a record
that no consumer or rebuild can decode; parser crashes or allocation blow-ups on length, count and varint fields; dedup confusion through
crafted stream ids and sequences.

## 4. Where the lenses stood

| Lens | Adversary | Returned |
|---|---|---|
| A3-stranger | T1 | yes |
| A3-principal-a (isolation and access) | T2 | yes |
| A3-principal-b (resource abuse) | T2 | yes |
| A3-relay-host | T3 | yes |
| A3-hostile-relay | T4 | yes |
| A3-records-as-input | T5 | yes |

All six lenses returned; the data lists no missing lens. Each lens attacked a relay or client built from a scratch copy of the tree at
`b171f8f`; the lens coverage statements, summarised in the pass record, say which of them excluded `docs/audits/` and what each did not do.

## 5. Trust boundaries and where each is enforced

Each boundary is a place where untrusted input becomes trusted, or where a limit is applied. The cites are the lines that enforce it at
HEAD (verified by read, by the model step and again by the writer of this record). Findings that bear on a boundary are named by id; their
text is in the pass record.

**B1 TCP accept.** `limitListener.Accept` (`server/serve.go:103-128`) caps connections in total and per source (an IPv4 address or an IPv6
/64, `server/enrol.go:33-44`); a refused connection is closed before TLS. A 20-second timer runs until the first authenticated request
(`server/serve.go:125`, `server/serve.go:140`). `limitConn.end` returns the place once (`server/serve.go:148-158`). Findings: A3-1 (the
timer is the only bound on a stalled enrolment body), A3-7 (descriptors outside the connection budget).

**B2 TLS handshake.** `Keys.TLSConfig` (`server/keys.go:158-178`): TLS 1.3 minimum (also `server/serve.go:43`), `RequireAnyClientCert`,
`VerifyPeerCertificate: keys.WellFormed`, tickets disabled. `PeerKey` and `certKey` (`internal/keys/keys.go:130-152`) require exactly one
certificate, Ed25519, not of small order (`internal/keys/keys.go:68-92`). Possession of the key is proved by TLS `CertificateVerify`, which Go
checks after `WellFormed` (the comment at `internal/keys/keys.go:154-166`). Finding: A3-17 (the error text embeds the peer's certificate
strings).

**B3 Identity per request.** `Handler` (`server/http.go:351-400`) calls `s.authenticate` first (`server/http.go:417-429`: the TLS 1.3 check,
`Keys.Authenticate` at `server/keys.go:140`, the principal name validated) and maps the proved key through `Store.Lookup`
(`internal/keys/store.go:260-270`, which honours `Expires`). An unreadable bindings file gives 503, never 401 (`internal/keys/store.go:183-215`,
`server/http.go:362-366`). An unknown key gives 401 with `Connection: close` (`server/http.go:371-377`). The principal travels only in the
request context under an unexported key (`server/http.go:398`, `server/http.go:415`). A path that does not clean-route gets 404 before any
handler (`server/http.go:394`, `server/http.go:404-413`). Findings: A3-3 (a stranger's refusal carried no source address in the log), A3-8 (a
restored bindings file is read as the truth).

**B4 Enrolment exception.** Reached only when authentication failed, `s.auth != nil`, the path is exactly `/v1/enrol` and the key is well
formed (`server/http.go:367-370`). `handleEnrol` (`server/enrol.go:112-142`) applies the per-/64 and global per-minute budgets
(`server/enrol.go:57-76`) before any token work. `Store.Redeem` (`internal/keys/store.go:429-463`) binds the key proved in the handshake to
the token's principal, burns the token in the same file replacement and refuses a key already bound; a rotation token retires the old key and
never the redeeming key (`internal/keys/store.go:444`). `Token.String` and `ParseToken` (`internal/keys/file.go:308-335`) carry the relay pin,
the secret and `host:port`; `client.Enrol` (`client/identity.go:176`) pins the relay from the token before sending the secret (no trust on
first use, decision 27). Findings: A3-1 (the slot taken for principal `""` precedes all of this), A3-2 (documentation), A3-8.

**B5 Concurrency slots.** `route` (`server/http.go:523-544`) takes a per-principal and a global slot before the body is read (`slots.take`,
`server/http.go:191-208`); a waiting read gives up its request slot and takes a waiting slot (`server/read.go:93-114`). Findings: A3-1, A3-2.
(A3-6 is about the topic lock, which the slots do not bound.)

**B6 Authorization.** The authorizer is asked in each handler before the topic is looked up: append (`server/http.go:547`), records
(`server/read.go:44`), head, stat and offset (`server/read.go:168`, `server/read.go:183`, `server/read.go:207`), streams (`server/read.go:244`),
reset (`server/read.go:308`), lease (`server/lease.go:164`), commit (`server/lease.go:244`), register and delete through `unleased`
(`server/lease.go:333`), the consumers list (`server/lease.go:355`, and per name `server/lease.go:373`) and the topics list
(`server/read.go:232`). The rule logic is `Rules.Authorize` (`server/access.go:109-133`): no entry means nothing; `consume` needs `read` on the
topic; `protect` is required only when the request sets or clears protection (`server/access.go:121`). Finding: A3-4 (DELETE asks the
question with a zero request, so `protect` is never required).

**B7 Principal namespace.** The stream table is keyed `(principal, streamID)` (`internal/streams/streams.go:29`,
`internal/streams/streams.go:50`, `server/topic.go:121`). `handleStreams` and `handleReset` use only the authenticated principal
(`server/read.go:261`, `server/read.go:329`). The envelope's principal comes from the call (`server/topic.go:256-258`).

**B8 Input bounds.** Body size: a `Content-Length` pre-check and `MaxBytesReader` (`server/http.go:554-559`, `server/http.go:484-501`);
control bodies are 4096 bytes and strict (`internal/wire/control.go:17`, `internal/wire/control.go:198-205`, `internal/codec/strict.go:22`);
the append decode validates the whole body without allocating from counts (`internal/wire/append.go:54-88`, `internal/codec/codec.go:46-77`);
the per-record payload check comes before anything is stored (`server/topic.go:136-142`); records per request (`server/http.go:566`); the read
`limit`, `max_bytes` and `wait` are clamped (`server/read.go:60-81`); names are `[a-z0-9_-]` (`internal/codec/codec.go:90-101`).
Findings: A3-6 (a request within these bounds still holds the topic lock for 0.2 to 0.4 s), A3-13 (the client has no matching bound on a read
answer).

**B9 Consumer lease.** `heldLocked` (`server/lease.go:70-79`): the same principal, a constant-time token compare, unexpired; renewal on every
use. Taking is exclusive (`server/lease.go:199-204`); the per-principal and per-topic bounds are at `server/lease.go:205-216` and
`server/lease.go:108-129`. Findings: A3-5 (the name bound is topic-wide), A3-7 (a lease holds a descriptor).

**B10 Durability and dedup.** The acknowledgement follows `Sync` on the log that assigned the sequence (`server/topic.go:184-197`); a failed log
is retired and rebuilt (`server/topic.go:271-305`); `load` fsyncs the adopted tail and then folds the log (`server/rebuild.go:26-114`); a
checkpoint ahead of the log is removed (`server/rebuild.go:69-86`); a record that fails `envelope.Decode` aborts the whole rebuild
(`server/rebuild.go:105-109`). Decision 43 states the last as intended (reported by two lenses, section 6).

**B11 Files.** The mode test in `readOwned` (`internal/keys/file.go:54-72`); the access file's mode test (`server/access.go:59`); `ownedBy` on the
state directory only (`internal/keys/store.go:144`); `os.MkdirAll(.relay, 0700)` (`server/server.go:386`); atomic replace
(`internal/atomicfile/atomicfile.go:18-45`); `flock` with a 5-second bound (`internal/keys/file.go:202-227`, `internal/keys/store.go:159`,
`internal/keys/store.go:300`). **None of these tests the owner of a key or access file, the parent directory's mode, or a symlink** (the model
step's grep found no `Lstat`, `O_NOFOLLOW` or `Stat_t` in non-test code except at `internal/keys/store.go:149`). Since A3-11 the key and access
files are opened with `O_NONBLOCK` through `codec.OpenFile` (`internal/codec/strict.go:26-33`), so a FIFO is refused by the regular-file test
and no longer waited on. The bindings file at `internal/keys/store.go:184` is opened without that and without a mode test (reported by the
A3-11 fix-skeptic, which ran it: a FIFO named `bindings` still hangs `OpenStore`; the path is fixed under the 0700 state directory, so
planting one needs the relay user's own write access). Findings: A3-9 (prior-refuted), A3-10, A3-11.

**B12 Client to relay.** `identity.tlsConfig` and `verify` (`client/identity.go:78-104`) use `InsecureSkipVerify` with a mandatory pin check
(the one TLS exception, entry 1 of [tls-exceptions.md](tls-exceptions.md)); https only, no proxy, redirects not followed
(`client/client.go:198-228`); response caps (`client/client.go:300`, `client/client.go:337-353`, `internal/wire/errorbody.go:9`); the
acknowledgement must cover exactly the request (`client/client.go:451-462`); `learn` rewrites the pins after any 200 from a pinned relay
(`client/identity.go:114-159`; since A3-15 at most one save every `saveRetry`). Findings: A3-13, A3-14 (prior-deliberate), A3-15, A3-17.

**B13 Operator tools.** `issue`, `bind`, `revoke` and `list` open the same bindings file through `Store` under `flock`
(`cmd/quill-relay/main.go:895-1025`); `enrol` takes the token as an argument or `-` for standard input (`cmd/quill-relay/main.go:851-864`).

**B14 Record bytes and relay strings to output.** The relay stores a payload unparsed. The client's `read` decodes the envelope and validates
the principal name (`client/reader.go:92`, `envelope/envelope.go:91`). The CLI printer quotes text and base64-encodes non-UTF-8, and its JSON
is ASCII-escaped (`cmd/quill-relay/main.go:421-480`); the relay's log lines print only validated names plus the reset reason, through `slog`
(`server/read.go:353`). The printer covers record payloads and does not cover strings the relay chooses (A3-12), and it passes some
invisible printable characters (A3-16).

**B15 Shipper to relay.** `rewound` and `Run` compare the relay's mark and last-record CRC with the edge log and stop or re-ship
(`ship/ship.go:202-236`, `ship/ship.go:384-410`).

## 6. What each lens found clean

Every item below is **reported** by the lens named, and is something the lens *ran* unless it says it read the code. "Clean" means the lens
tried to break the boundary and did not; it is not a proof of absence. The boundary the check bears on is in brackets. The items that did
produce a finding are in section 8 and in the pass record, not here.

### A3-stranger (T1)

- **Handshake oracle** [B2, B3]. Positive control (a really enrolled key gets 200 on `GET /v1/topics`) and negative control (an unenrolled
  well-formed key gets 401 `unauthenticated`). A certificate that names an enrolled key without its private half and one that names an
  unenrolled key without it fail with the same alert, `remote error: tls: error decrypting message`, 1500 of 1500 times each, with the same
  timing (interleaved, means 727 us and 712 us, p50 642 and 642 us, p90 844 and 858 us). By construction as well: `server/keys.go:174` and
  `internal/keys/keys.go:154-170` never consult membership in the handshake.
- **Certificate shapes**, 30 tries each against a real server [B2]: no certificate (`certificate required`); ECDSA P-256 and RSA 2048
  (`bad certificate`); two certificates (`bad certificate`); a 51-certificate junk chain (`error decoding message`, Go's 64 KiB handshake
  message cap); an expired certificate and a 60 KB certificate (both reach 401: dates and size are deliberately not judged); every small-order
  encoding in every sign-bit variant (7 y values times 2, all `bad certificate`; the set matches `internal/keys/keys.go:68-92`).
- **Token route uniformity** [B4]. A non-hex secret, a wrong-length secret, an unknown 64-hex secret, a replayed spent token, an expired
  token, `{}` and `null` all give a byte-identical `403 enrol_refused` (status, headers except `Date`, body); a positive control redeems with
  200. A refusal writes nothing (the bindings file's inode, size and mtime unchanged over 5 refused attempts). Refusal timing: an unknown
  64-hex secret and a spent token have the same p50 (170.75 us and 171.1 us); only a non-hex secret, which never reaches the store, is faster,
  and that depends on the public format and not on any token. Body-shape errors (400, 413) do not depend on the token.
- **Concurrent redemption** [B4]. 40 simultaneous redemptions of one live token from 40 fresh keys, three runs: exactly one 200 each run and
  exactly one new binding per token; the rest are 403 or 429.
- **Rate limits as run** [B1, B4]. The 6th enrolment attempt from one source in a minute is `429 rate_limited` with `Retry-After`; the first
  five are 403. 140 raw TCP connections from one source: exactly 128 kept and 12 closed at once; an enrolled key's connection from that
  source was refused while they were held, and accepted after they closed (the per-address bound works as written, decision 70). The
  total bound of 1024 and the global enrolment bound of 60 were **not run** (they need 8 and 12 source addresses; the host had two) and are
  arithmetic from the code (inferred). The grouping function `source()` was tested: an IPv6 /64 is one source, `::ffff:a.b.c.d` is the IPv4
  address, zones are dropped, an unreadable address is the one zero value.
- **Connection timers** [B1]. A raw connection with no bytes, a finished handshake with no request, and a request sent a byte a second are
  all closed at 10 to 11 seconds (the header timeout, shorter than the documented 20); a stalled enrolment body and an HTTP/2 connection kept
  alive with a PING every 2 seconds are closed at exactly 20 seconds (the authentication timeout is absolute). 3000 aborted connections (close
  at once, garbage, RST, half a ClientHello, an old TLS version, handshake then close) left `connections=0` in the relay's state line.
- **HTTP/2** [B3] (lead 14, refuted). The 401's `Connection: close` ends an h2 connection with GOAWAY; a second stream on it got no answer.
  300 open-ended unauthenticated streams: three answered, then GOAWAY. A 20,000-pair HEADERS and RST_STREAM burst ended with GOAWAY after the
  first 401. Run with a hand-written frame client.
- **TLS as the listener presents it** [B2]. TLS 1.0, 1.1 and 1.2 clients get `protocol version not supported`; 1.3 negotiates
  `TLS_AES_128_GCM_SHA256` with an Ed25519 server certificate; with a client session cache, neither of two connections resumed; ALPN `h2` and
  `http/1.1` are offered and chosen, no ALPN works, an unknown ALPN gets `no application protocol`. (A LibreSSL 3.3.6 `s_client` fails the TLS
  1.3 handshake with `handshake_failure` because that library has no Ed25519 signature scheme: a client-compatibility note, not a defect.)
- **Before the key is known** [B3, B8]. `POST .../append` (and an unknown topic, a long-poll read, a nonsense path, `/v1/keys/rotate`) with
  `Content-Length: 4194304`, `Expect: 100-continue` and no body, from an unenrolled key: 401 in 0 to 2 ms each, no body read, no
  100-continue sent; an unknown topic is not told from a known one. The only file touched before the key is known is the bindings file.
- **Enrolment body fuzz** [B4, B8]. 17 shapes on the live route (deep nesting, duplicate member, BOM, invalid UTF-8, trailing data, a second
  object, wrong member case, 4096 and 4097 spaces, a chunked body without `Content-Length`): no panic, relay alive, no `panicked` in the log.
  `null` and `{"secret":null}` are 403, the same refusal as an empty secret; an upper-case hex secret is accepted as the same secret; neither
  differs between tokens.
- **Plain HTTP sent to the TLS port** [B2]. It gets Go's stock plaintext `400 Client sent an HTTP request to an HTTPS server`, not the relay's
  JSON body (informational: decision 49's JSON-only claim is about the relay's own refusals). A non-TLS record gets a TLS alert.

### A3-principal-a (T2, isolation and access)

- **Authorization before the topic lookup** [B6]. A principal with no grant (append on `events` only) got 403 `forbidden` for head, stat,
  streams, consumers, lease and delete on an existing topic, on the granted topic's routes it may not use, and on a non-existent topic, with
  identical body bytes.
- **Revoked key** [B3]. After `enrol revoke`, the old key got 401 on the next request, for a request that starts after it; a rebind under a fresh key worked.
- **Path and name edges** [B3, B6, B8], with a `*` grant and with ordinary principals: `%2f` in a topic, `%2e%2e`, a double slash, an upper-case
  topic name, `%00`, a trailing slash, an encoded slash before `head`, `%65` for `e` (the same decoded name is used for authorization and
  lookup), an encoded, upper-case or NUL consumer name (400 `malformed` before 403), prefix edges for `b-*` (`b` and `bb` get 403, `b-` is
  allowed). No bypass; unknown routes get 404 `unknown_route`.
- **Topics named like routes** (`head`, `streams`, `consumers`) [B3]: declared and served without a route mix-up.
- **Lease isolation** [B9]. A second principal with the first one's valid token got 409 `lease_lost` on commit, renew and
  `records?consumer=`; without a token it got `lease_held` while the first held the lease and `lease_lost` on commit; the owner's commit worked.
  Release needs the header. The token is 128 random bits compared in constant time (`server/lease.go:70-79`).
- **Protection through the permitted paths** [B6]. `lease` with `protect:'on'` and `register` with `protect:true`, from a principal with no
  `protect` grant, both returned 403. A bad `protect` value gave 400 before 403, as protocol.md documents. (DELETE is the path that does not
  ask: A3-4.)
- **Stream isolation** [B7]. With `streams_per_principal` 3, one principal at 3 streams got 503 `streams_full` for a fourth and for a retry of
  a stream the table already held, while another principal with no streams appended with 200 on the same topic. A principal with a `reset`
  grant resetting another's stream id got 409 `not_rewound`, and `streams?id=` of another's stream returned an empty list.
- **Reset without the grant** [B6]: 403, logged only as a refused request.
- **Attribution** [B7]. The envelope principal comes from the authenticated principal only (`server/topic.go:256-258`); the append body has no
  principal field and the envelope is length-prefixed, so payload bytes cannot spoof it (read: `envelope/envelope.go:46-100`,
  `internal/wire/append.go:54-88`; not exercised with a forged payload beyond the append requests above).
- **Rotation and the key cap** [B3, B4]. One principal rotated 6 times in a minute and the seventh and later were refused 429; `enrol list`
  showed one retired key and five live keys, and the old keys still worked within grace. A retiring key cannot start another rotation
  (`Issue` requires `Expires==0`, `internal/keys/store.go:391-393`; the live attempt was cut off by the rate limit, so this is read, not run).
  `MaxKeysPerPrincipal` counts live bindings plus pending rotation tokens under the file lock (`internal/keys/store.go:397-410`, read).
  `revoke PRINCIPAL` removes bindings and tokens by principal; `revoke KEY` removes the chain (`internal/keys/store.go:508-535`, read).
- **Commit hardening** [B8, B9]. `next=0`, `1`, `99999` and `2^64-1` on a lease whose offset was 40 returned 400 `malformed` or 400 out of
  range; `time=-1`, `0`, `2^62`, `2^63-1` and `-2^63` returned 200 with offset 40 and no 5xx.
- **Consumer listing** [B6]: filtered by the caller's consume rules (a principal with `read` only sees nothing; the `*` principal sees all).
- **Cost of `GET consumers` with 1,024 names** [B5]: 76 ms as one request and as 8 concurrent clients, and the next lease request 16 ms; no
  starvation seen (one run each, not a benchmark).

### A3-principal-b (T2, resource abuse)

- **Fuzz-style client against a race-detector relay build** [B3, B5, B6, B8]: 24 workers, 6 principals, 240 s, 1,736,416 requests over every
  route (mixed methods, edge-number query values, truncated and bit-flipped append bodies, lying record counts, malformed JSON, illegal stream
  ids and consumer names, lease headers): 0 panics, 0 `DATA RACE`, 0 HTTP 500, 0 401. Status mix 200:189,492 400:317,775 403:704,000
  404:485,533 405:12,077 409:23,930 429:1,473 503:2,071 (all `streams_full`), 65 client-side transport timeouts. The relay stayed up; its log
  shows only budgeted refusal lines and rotation notices (168 `request refused` lines for about 1.5 million refusals).
- **Append decoder allocation from counts** [B8]. Read: `internal/wire/append.go:54-88` and `internal/codec/codec.go:46-77`. A body of
  1,048,576 records and a lying count were handled in bounded memory; the maximum RSS of the non-race relay was 171 MB for 8 concurrent
  1 Mi-record requests over two topics (one measured point).
- **Integer edges** [B8]. `from=18446744073709551615` and `999999999999` with `wait=2000` returned an empty 200 after 2.0 s (wait clamped);
  `limit`, `max_bytes` and `wait` all `2^64-1` returned 200 in 5 ms; `from=0` is 400; commit `next=2^64-1` and `2^63` are 400; commit
  `time` at `+/-2^63` and 0 returned 200 with clamped offsets; control JSON with `1e999999999`, a lone surrogate, 2000-deep nesting and unknown
  members: 400, no crash.
- **Reads do not block ingest** [B5]. 8 concurrent readers pulling 10,000-record (4 MiB) answers, 26,873 reads in 14 s, did not move a victim's
  append p99 (baseline 67 ms, under load 58 ms); `GET .../consumers` with 1021 names costs about 17 ms (8 concurrent: 108 ms) and the victim's
  p99 stayed 46 ms; `GET .../offset?time=` at 82,570 and 343,157 calls per 6 to 12 s took 1.2 ms and did not move the victim.
- **Long-poll bounds** [B5]. `wait` is clamped to 30 s (20 s for a consumer read) and holds a waiting slot, not a request slot
  (`server/read.go:93-114`); 16 per principal.
- **Pre-body slot take** [B5]. A request from a principal past its 8 slots is refused 429 before its body is read; a principal's slow upload
  holds only its own slots. A trickling upload was not tested.
- **Rebuild cost** [B10]. 26.2 million records (1.08 GB, 101 segments) folded in 4.2 s with the checkpoint deleted (about 6 million records a
  second, on a scratch relay): not a practical amplifier.
- **Checkpoint and stream table** [B10]. `streams_full` 503 when a principal's 1024 streams are all younger than the idle time; `oldest()`
  is O(1024) per refusal; checkpoint decode is bounded by `MaxGaps` and ordering (read: `internal/wire/checkpoint.go:123`).
- **Reset grant abuse** [B6, B10]. An append-and-reset loop with 8 workers did 84 resets in 12 s (7 a second, each a checkpoint rewrite) and the
  victim's p50 rose from about 40 ms to 180 ms; each successful reset logs a line outside the refusal budget (`server/read.go:353`), which is
  deliberate under decision 9. No finding: it needs the operator-granted `reset` grant and is bounded by fsync rate.
- **Rotation bounds** [B4]. 6 a minute per principal, 8 keys per principal, 4096 entries in the bindings file (`internal/keys/store.go:28-60`);
  each authenticated request does one `os.Stat` of the bindings file (`internal/keys/store.go:240-256`).

### A3-relay-host (T3)

- **Modes as really created** under umask 000 (relay, CLI and client, one user) [B11]: the root and `.relay` 0700; the bindings file,
  `bindings.lock`, the checkpoint, client key files, `<key>.lock` and rotate's `.new` file 0600; the topic directory 0700; segments,
  `quill.lock`, `quill.policy`, `quill.tail`, `quill.format` and the consumers directory 0600 or 0700. Checked with `stat`.
- **Token and private-key leakage** [B4, B13]. After issue, redeem, a second redeem, a malformed token and a token with a letter appended, the
  relay's standard error, the CLI output and the bindings file contain neither the 64-hex secret nor the base64 token (grep count 0). The
  SIGUSR1 state dump holds counts and refusal codes only; relay log lines carry public keys only; the refused-enrolment cause names the key and
  address, not the secret. HTTP error bodies cannot carry paths (`classify`, `server/http.go:243-297`). No pprof, expvar, `KeyLogWriter` or
  `Getenv` except `USER` (grep).
- **Failed enrolments remove the key file they created**; `enrol -out` never overwrites [B13].
- **Symlinks, devices and directories in place of a file** [B11]. A key file that is a symlink to a 0600 file is followed and accepted by
  design (`Update` and `Rotate` say so in comments); a `/dev/zero` symlink is refused (the mode test runs on the opened file); a 0644 key is
  refused; a directory is not regular and is refused (read). An access-file symlink is accepted and the target's mode is the one checked.
- **Hostile bindings contents** through `OpenStore` (a Go test) [B11]: trailing bytes, duplicate member names, a null key (the zero key, of
  small order), bad UTF-8, 1.9 million-deep nesting in a known and an unknown member, int64 extremes in `at` and `expires`, a self-referencing
  `rotated_from`, a 3 MB `by`, escape sequences in `by`, null lists: each is refused with `ErrUnavailable` or accepted without a panic;
  `revoke` on the hostile files returned without looping; `enrol list` prints `by` with `%q` (`cmd/quill-relay/main.go:1015`).
- **Hostile access and key files** through `quill-relayd -check` [B11]: a 5 MB access file, a 5 MB key file (refused at 4 MiB), 1.9 million-deep
  nesting (refused), a 350,000-entry grant list (accepted; a per-request linear scan of an operator-supplied file, not pursued).
- **Hostile configuration** through `-check` [B11]: negative counts, bad durations, a duplicate member, topics `../x` and `.relay`, a topic
  `null` (accepted), `body_bytes`, `records`, `conns` and `concurrent` at int64 or int32 maximum (accepted: there is no upper bound),
  `max_payload_bytes` 2147483647 (accepted by `-check`; quill checks at open). No panics.
- **Hostile checkpoint decode** [B10]. A CRC-fixing fuzz target, 40 s, 10.4 million executions, one seed, over `DecodeCheckpoint`: no panic and
  no accepted-but-not-re-encodable input. A hostile checkpoint needs write access to `.relay`, which already allows binding keys, so the
  unkeyed CRC adds no separate boundary (the lens's judgement; not filed).
- **The bindings lock and the CLI racing the relay and each other** [B11, B13]. 4 parallel `enrol issue` loops of 30, a `revoke` loop of 15
  and 40 client requests of an unrelated principal: no failed request, and the final file held 107 tokens = 120 issued - 13 revoked. 24
  concurrent redemptions with 12 issues and 6 binds: 15 of the 24 redemptions were refused 429 (the A3-1 mechanism, reported by the lens as
  its candidate 4); every redeemed key was present and the file always decoded.
- **`ownedBy`** [B11]. `OpenStore` on a directory owned by another uid is refused before it is read (checked on a root-owned directory), so
  `enrol` run as the wrong user fails loudly (decision 66).
- **An unknown record in a topic** [B10]. A quill record that is not an envelope, written while the relay was stopped: the relay refuses to
  start, naming the record, and the other topic does not start either. This is decision 43 as written; the whole relay, not one topic, is down
  (confirmed independently by A3-records-as-input).
- **Revocation takes effect on the next request** [B3], for a request that starts after it, including while the file is replaced by rename (`enrol revoke` then rc 1 and 401).
- **Atomic replace** [B11]. `atomicfile.WriteFile` writes 0600 and uses a unique temporary name; `keys.Create` links a synced temporary file to
  the target and refuses an existing path, symlinks included, so a planted link makes it fail rather than be followed (read:
  `internal/keys/file.go:125-163`). Not run against a second user.

### A3-hostile-relay (T4)

- **Pin check against a man in the middle** [B12]. A server presenting the pinned relay's real certificate while holding another private key:
  the handshake failed with `tls: invalid signature by the server certificate`, and no request reached the handler (`TestT1ForgedCertificate`
  in the lens's scratch tests). That the client's certificate is sent only after this check passes is inferred from TLS 1.3's order, not captured.
- **A relay with another key**: `ErrPin` with the shown key, no request reached the handler (`TestT2OtherKey`).
- **`Relay-Next-Pin` from something that did not prove a pinned key** [B12]. On a non-200, malformed hex, a key of small order (all zero), a
  leading space, a 200 KB value and a repeated header whose first value is bad, the pins did not change and the key file stayed 0600 and
  loadable (`TestT3NextPin`). Upper-case hex and a repeated header whose first value is valid are accepted by design; the first value wins.
- **A 200 from an intermediary**: not reachable without a TLS session proving a pinned key; `learn` takes the key from the peer certificate Go
  checked (read: `client/identity.go:114-125`).
- **Redirects** [B12]. A 307 to a plaintext address was not followed (0 connections to the target) and the client returned a permanent
  `StatusError` (`TestT6Redirect`; code `client/client.go:225-228`).
- **A 413 loop** [B12]. A relay answering 413 to every append: 10 requests, the batch halved from 1000 to 1, then the producer stopped with the
  permanent 413 and `Close` reported 1000 undelivered records from sequence 1 (`TestT7Always413`). The 413 limit does not grow back, by design.
- **Retry-After** [B12]: capped at 5 minutes, negative and overflowing values handled, both date forms (read; the repository's
  `FuzzRetryAfter` was not re-run).
- **Enrolment token, crafted** [B4, B12]. `ParseToken` is strict (prefix, canonical base64, small-order pin, `ValidAddr` allows only an IP or
  letters, digits, dots and hyphens plus a port; no path, user, query or zone) (read, and `FuzzParseToken` ran 20 s clean). Enrolling against
  a relay with another key or a forged certificate: the secret was never sent (0 requests) and the key file was removed (`TestE1EnrolHostile`).
  The only effect of an attacker-chosen `host:port` in a token is a ClientHello to that address, accepted.
- **Enrolment outcomes** [B12]. A pinned relay answering 500 to `/v1/enrol` and 200 to `/v1/topics` makes `Enrol` return an empty principal
  and no error and keep the key file, as documented; a 307 is treated as "unknown" (key file kept) while `StatusError.Permanent` treats 3xx as
  permanent: an inconsistency with no honest-relay path to it (`TestE1EnrolHostile`).
- **Key file update** [B11, B12]. `UpdateContext` resolves symlinks, locks `<file>.lock` with a bound (`saveWait`, 200 ms), re-reads under the
  lock, and writes temporary file, fsync, rename and directory fsync at mode 0600, so it is atomic and never leaves an unreadable file; `Rotate`
  re-reads under the lock, so a concurrent pin save is not undone and a pin save does not undo the key (read: `internal/keys/file.go:242-280`,
  `client/identity.go:243-298`). A key file is never downgraded: `Load` refuses a version other than 1 before any write.
- **The shipper against a hostile relay** (a scripted relay, a real edge quill log, the real `ship.Run`) [B15]. S1: a relay that acknowledges
  every batch as duplicates without storing: the shipper committed the whole log (consumer offset 11 for 10 records, `Shipped` 0, `Duplicates`
  10); the shipper cannot tell a lie about durability, and that trust is inherent to pinning the relay and to G1 and G2, not a client defect. S2:
  an acknowledgement whose mark is above the edge head: `Run` stopped with `ErrRewound` and did **not** commit the batch. S3: a `State` mark
  above the head: `ErrRewound` before any append. S4: a `State` mark of 0 for a known stream after the shipper had committed: the shipper re-sent
  from the first retained record, as decision 93 describes. A hostile pinned relay can therefore halt a shipper (S2, S3), make it re-send (S4),
  or make it commit without storing (S1).
- **Frame and acknowledgement decoders** [B12]. `FuzzDecodeFrames`, `FuzzDecodeAck`, `FuzzDecodeError`, the envelope `FuzzDecode`,
  `FuzzParseToken` and `FuzzLoadKeyFile`, 20 s each: no failure. `DecodeFrames` needs exactly `count` frames before it trusts `count` (read:
  `internal/wire/frames.go:57-81`); the client sizes nothing from the count beyond 1024 (this is the part A3-13 shows is not enough).
- **Acknowledgement acceptance** [B12]. `postAppend` checks each count against `n` before adding, and `HWM >= first+n-1` (read:
  `client/client.go:451-462`); `AppendAck` and `DecodeAck` enforce the internal consistency of the acknowledgement; `Stream.State` rejects an
  answer about another stream.
- **Response bodies** [B12]. An acknowledgement or error body is read to at most 4097 bytes; a 200 control or read body to 128 MiB plus 1; every
  request runs under a context with `RequestTimeout` (reads: wait plus `RequestTimeout`), so an endless body ends in about a minute (read; the
  128 MiB figure was exercised in `TestM1` and `TestM2`).
- **`InsecureSkipVerify` inventory** [B12]. Listed from the code first: `client/identity.go:88` (production) and `internal/keystest/keystest.go:105`
  (test support); `server/auth_test.go` only reads the field; no other `VerifyConnection`, `RootCAs`, `ClientSessionCache` or `tls.Dial` in
  non-test code; the relay's side sets none (`server/keys.go:158-178`). Both lines carry `tls-exception: #1`. Compared with
  [tls-exceptions.md](tls-exceptions.md): entry 1 names those places, its replacement matches `client/identity.go:78-104`, and all eight test
  names it cites exist (grep). No other TLS verification bypass exists. (The lens read the file at `b171f8f`, where entry 1 named two places;
  at HEAD it also names `hack/skewprobe`, added by pass A6.)
- **Transport hardening** [B12]: `tr.Proxy = nil`, https only, an endpoint with a path, query or user refused, `CheckRedirect` returns the last
  response (read: `client/client.go:198-228`). Not tested: whether the test servers negotiated h2 or HTTP/1.1.
- **`quill-ship`** [B14]: the same hostile refusal message appears escaped in its `slog` output (`TestC2ShipLogEscapes`).
- `go test -race -count=1 ./client ./ship ./internal/keys` from the lens's copy: all three packages ok.

### A3-records-as-input (T5)

- **Every byte value 0x00 to 0xff** as a one-byte payload between `a` and `z`, appended through a real relay and read back with
  `quill-relay read` (text) and `-json` [B14]: the text form is one line per record with C0, DEL and C1 escaped (`\x1b`, `\a`, `\u009b`) and
  invalid UTF-8 shown as `b64:`; the `-json` output has no bytes outside printable ASCII and newline over 269 lines, a Python 3 `-I` parse
  confirmed every line is valid JSON with the fields in order `seq, at, time, len`, `len` equal to the decoded payload length, and the bytes
  round-trip exactly (`payload` below 0x80, `payload_b64` otherwise).
- **Hostile text payloads** [B14]: ANSI CSI, OSC 0 (title), OSC 52 (clipboard), OSC 8 (hyperlink), CR, LF, CRLF, U+2028, U+2029, bidi controls
  (U+202E, U+202C, U+2066, U+2069), zero-width characters (U+200B, U+200D, U+FEFF), tag characters (U+E0041), soft hyphen, C1 as raw bytes and as
  code points, an empty payload, U+FFFE and U+FFFF, and a payload that tries to close the JSON string and forge a `principal` field: all
  printed inertly in both forms. (The invisible printable class that is not inert is A3-16.)
- **Exhaustive in-process sweep** of every Unicode scalar value through the printer in both forms (a scratch test) [B14]: `-json` is ASCII, one
  line and round-trips through `encoding/json` for all; text mode has exactly one newline and four tabs per record and no raw Cc, Cf, Zl, Zp
  or Zs rune. `FuzzPrintRecord` (`cmd/quill-relay/fuzz_cmd_test.go:86`) asserts the same; the lens read it and did not re-run it.
- **The principal in the printed line** is unquoted but cannot carry control bytes: `envelope.Decode` validates it with `codec.ValidName`
  (`envelope/envelope.go:91`) before the record is built (`client/reader.go:92`) [B14].
- **A reset reason** with `ESC ] 0 ; T BEL`, `ESC [ 2 J`, a newline followed by a forged `level=ERROR msg=forged principal=admin`, U+202E, U+009B
  and an invalid byte, sent through `quill-relay reset` to a real relay [B14]: the daemon's log (`server/read.go:353`) holds one line with the
  reason as a quoted string with the controls escaped (checked with `od -c`). No forged second line.
- **Other client-chosen strings reaching relay logs** [B14]: principal and topic are validated names; consumer names pass `codec.ValidName`
  (`server/lease.go:135`); the panic log's `path` and every refusal `cause` go through `slog` quoting (`server/http.go:326`, `server/serve.go:175`);
  enrolment and rotation lines carry key ids, an operator-supplied `by` (`checkBy`, `internal/keys/store.go:353`, refuses non-printable) and the
  remote address. `quill-ship` and the client logger use the same text handler (`cmd/quill-ship/main.go:91`).
- **Server-side error messages** never reflect an unescaped client string to anyone but the sender (`server/read.go:29` uses `%q`; JSON decode
  errors go back to the requester only; `refuse()` messages take numbers, fixed names and the route's allow list; grep over `server/*.go`).
- **Hostile envelope bytes, decode side** [B10, B14]. `envelope.Decode` is typed (`ErrInvalid`, `ErrVersion`), canonical
  (`Append(Decode(b)) == b`) and bounds-checked through `codec.Reader` (`envelope/envelope.go:75-100`, `internal/codec/codec.go:46-77`),
  covered by `FuzzDecode` (read, not re-run). Append side: `first=0`, `first=MaxStreamSeq+1` and a range that would pass `MaxStreamSeq` are 400
  (`internal/wire/append.go:72`, tried live); a record at stream sequence 2^63-2 with `SourceAt` = `MinInt64`, and one with `SourceAt` =
  `MaxInt64` and payload `\x00`, were stored, the relay was restarted (SIGTERM, the lens's own PID) and rebuilt, and `read -json` and `streams`
  returned them exactly.
- **A log another program wrote** [B10]. A scratch quill log whose first record is `not an envelope`, as topic `other` beside a good `events`:
  the relay refuses to start with `relay: topic other: rebuild: record 1 is not an envelope this relay can read: envelope: unknown version:
  110`. Decision 43 as written; one bad topic directory stops the whole daemon at start. Not treated as a defect.
- **Client reading frames** [B12]. `wire.DecodeFrames` and `wire.DecodeError` are bounds-checked and fuzzed; `client/reader.go` returns the good
  prefix before a bad record and then the error; an error body over 4096 bytes is refused. The CLI's JSON `time` for extreme `at` is ASCII.
- **Operator list output** (`enrol list`) prints principal names validated on load (`internal/keys/store.go:226-232`) and `by` with `%q`
  (`cmd/quill-relay/main.go:1015`, `cmd/quill-relay/main.go:1022`).

## 7. The leads the model began with, and what became of each

The model step listed 14 hypotheses before any lens ran. This is where each ended. "No data" means no lens reported on it.

| # | Lead | Outcome |
|---|---|---|
| 1 | Consumer names are topic-global; two principals with overlapping consume patterns can take, commit, delete or register each other's consumer when no lease is live | **Real, by design, verified** by A3-principal-a (one principal deleted a consumer another had created; another deleted one a third could use). It has no item of its own; its consequences are A3-4 and A3-5 |
| 2 | Delete runs with `Protect=false` | **Confirmed**: A3-4 (held) |
| 3 | Ownership and directory trust are not checked for key and access files | Read by the model, confirmed by A3-relay-host for modes and symlinks (accepted by design). The steps that need a second uid were **not run** (one account on the machine). The related candidate A3-9 was classed prior-refuted. No item |
| 4 | A token is a bearer secret in argv, visible to `ps` | **Not tested.** A3-stranger and A3-relay-host both name it as outside what they ran; A3-relay-host read the code for `ps` leakage and found nothing in files, logs or output (section 6). The `-` standard-input form exists (`cmd/quill-relay/main.go:851-864`). No item |
| 5 | Pre-auth capacity | The per-address bound **verified** (128); the totals of 1024 and 60 are arithmetic only. The slot bucket shared by all strangers is A3-1 (held), with its documentation half A3-2 (fixed) |
| 6 | Rebuild is all-or-nothing on a bad record | **Verified** by A3-relay-host and A3-records-as-input; decision 43 as written. No item. An upgrade or downgrade path was not examined (no data) |
| 7 | The checkpoint is an unkeyed CRC-32C | A3-relay-host: needs write access to `.relay`, which already allows binding keys; the decoder fuzzed clean. Not filed |
| 8 | A hostile pinned relay | A3-hostile-relay: S1 to S4 (inherent to trusting the relay); and findings A3-12, A3-13, A3-14 (prior-deliberate), A3-15 |
| 9 | Resource amplification by an enrolled appender | A3-6 (the topic lock, with a 19- to 21-fold disk amplification), A3-5 (consumer names), A3-7 (descriptors). `protect` holders pinning retention: **not run** |
| 10 | Forensic log suppression | A3-3 (fixed) |
| 11 | Attribution is by principal name; a re-enrolment under the same name continues the old streams | No lens reports on it. **No data** |
| 12 | The shipper's stream identity is the edge log's quill id; a cloned edge log collides with its twin | No lens reports on it. **No data** |
| 13 | Revocation lag: an in-flight long poll and a live lease outlive a revocation | Revocation on the next request was verified (section 6); the lag of an in-flight long poll or a lease was **not reported** by any lens |
| 14 | HTTP/2: `Connection: close` may not end an h2 connection | **Refuted** by A3-stranger (GOAWAY, section 6) |

## 8. Findings by boundary

The ledger, with verdicts, reproductions and fix outcomes, is in [../passes/a3-threat-model.md](../passes/a3-threat-model.md). This table says
which boundary each id bears on and where the item stood at HEAD.

| Boundary | Findings | State at HEAD |
|---|---|---|
| B1 accept | A3-7 | held (low) |
| B2 handshake | A3-17 | fixed `53632c7` |
| B3 identity | A3-3, A3-8 | A3-3 fixed `5d9282c`; A3-8 held |
| B4 enrolment | A3-1, A3-2, A3-8 | A3-1 held; A3-2 fixed `3b0fe60`; A3-8 held |
| B5 slots | A3-1, A3-2 | as above |
| B6 authorization | A3-4 | held (medium) |
| B8 input bounds | A3-6, A3-13 | held |
| B9 lease | A3-5, A3-7 | held |
| B11 files | A3-9, A3-10, A3-11 | A3-9 prior-refuted; A3-10 fixed `0ae637f`; A3-11 fixed `1ffa28f` |
| B12 client to relay | A3-13, A3-14, A3-15, A3-17 | A3-13 held; A3-14 prior-deliberate; A3-15 fixed `e1957b5`; A3-17 fixed `53632c7` |
| B14 record bytes and relay strings to output | A3-12, A3-16 | held (low) |
| B7, B10, B13, B15 | none | no finding; see section 6 |

## 9. What the writer of this record checked

- **verified** (ran): a script mapped every `file:line` in sections 2 to 6 from `b171f8f` to HEAD through `git diff -U0 b171f8f HEAD` for the
  file, and refused any line past the end of the file at HEAD. The line's text at HEAD was then printed and read against the claim it
  supports; a cite whose line lay inside a hunk that the fix commits changed was re-read by hand.
- **verified** (read): quill v0.2.1's `config.go:139-147` and `:183` (default mode 0600, directories 0700, `quill.lock` always 0600) and
  `consumer.go:368-370` (`DeleteConsumer` takes the lock and removes the offset file; the lock file is never deleted; no protection argument).
- **not re-derived** by the writer: any lens's run. Every figure in section 6 is the lens's own.
- **correction to the model step**: it cited the stream table as `server/streams.go`; the file is `internal/streams/streams.go`.
- **unexecuted by anyone**: everything that needs a second uid or Linux-only behaviour (see the coverage statement in the pass record).
