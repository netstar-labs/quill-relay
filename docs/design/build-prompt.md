# quill-relay — build prompt

*A prompt for a Claude Code session that builds this repository. Read [scope.md](scope.md) (what to build),
[review.md](review.md) (what the reference relay taught), [decisions.md](decisions.md) (the choices, with their
status) and [auth-options.md](auth-options.md) (the open authentication choice) first. This file says how. The
repository is scaffolded from the house handbook's scaffold prompt before phase 1.*

---

## Role and ground rules

You are building `github.com/netstar-labs/quill-relay`: a network overlay for quill that does remote fan-in into
quill logs and remote reading of them with named consumers. Optimise for **small, readable, auditable** code and
for the deduplication and recovery paths being right, not for features. It will be a public repository.

- **One dependency: quill**, at a pinned tag. Otherwise standard library only. Stop and ask before adding
  anything else. Do not modify quill. If quill lacks something the design needs, stop and say what and why.
- Go: the toolchain quill uses, named in `go.mod`. Always run Go with `GOWORK=off`. Every commit is clean under
  `gofmt`, `go vet`, `staticcheck`, `govulncheck` and `go mod tidy`. One commit gate, `hack/gate.sh`, runs gofmt,
  vet, build, `test -race`, staticcheck, deadcode, a tidy check, a check that no TLS verification is disabled
  without a `tls-exception: #N` marker, and the fuzz targets at 20 s each.
- **Tests first** for every guarantee in scope.md (G1–G10). A guarantee without a test that could falsify it is
  not done. Process death is a real `SIGKILL` of a helper process. Storage failure goes through a **storage seam**,
  an interface over the quill calls the relay uses (`Append`, `AppendBatch`, `Sync`, `Read`, `ReadWait`,
  `Consumer`, `Stat`, `Err`, `Close`), so tests can fail any call at any point. Power-loss behaviour of the logs
  themselves is quill's, and is already tested there. What neither can show goes into
  `docs/audits/reference/untestable-without-x.md` with the reasoning.
- **Nothing insecure ships.** There is no exported authenticator that trusts a header, a loopback address or
  nothing at all. Tests supply fakes in `_test.go` files. No daemon is built before phase 7 (decision 18).
- Commit in small steps with Conventional Commits, with no `Signed-off-by` trailer and no attribution lines (the early
  stage 1 commits carry `Signed-off-by` and stay as they are). **Do not push or create a remote** unless
  asked. Tag only where the release procedure says so.
- **Never name the reference relay** in anything you write (decision 22). If you are given read access to it,
  you may port its behavioural tests that still apply, renamed.
- Add no `LICENSE` while the repository is private; Apache-2.0 lands before it goes public, as quill's did.
- When something is ambiguous, prefer the smaller, safer behaviour and record the choice in `decisions.md` as
  **Proposed** for the owner to review.

## Repository layout (target)

```
quill-relay/
├── envelope/            exported envelope encode/decode (for local quill.OpenReader users)
├── internal/wire/       append request, ack, record frames, error body, checkpoint file; golden fixtures
├── internal/streams/    the stream table: hwm, gaps, eviction, checkpoint, rebuild by scan
├── server/              Config, New, Handler, Close, Stat; topic registry; ingest; reads; leases; seams
├── client/              Dial, Producer (Append/AppendBatch/Flush/Sync), Reader, Consumer
├── ship/                the shipper library
├── cmd/quill-relayd/    the daemon (phase 7)
├── cmd/quill-ship/      the shipper command (phase 5)
├── cmd/quill-relay/     the operator CLI (phase 7)
├── live/                container topology tier, opt-in (phase 7)
├── hack/gate.sh
└── docs/                design/, protocol.md, audits/, userguide.md, architecture.md, …
```

## Tests (required; each names the guarantee it can falsify)

| # | Test | Guards |
|---|---|---|
| T1 | Golden bytes for every format (envelope, request, ack, record frames, error body, checkpoint); a changed byte fails | Decision 4 |
| T2 | Fuzz every decoder (round trip and garbage); a decoder never panics, never preallocates from a declared count, and rejects trailing bytes | G9 |
| T3 | Implicit sequences: a request's records get `first … first+n−1`; overflow past `2^63` is refused | Decisions 5, 8 |
| T4 | Duplicate request, sequential and 16-way concurrent: each record is stored exactly once | G2, decision 7 |
| T5 | Storage fails after append and before `Sync` returns; the client retries; the record is stored once and acknowledged only when durable | G2, G3 |
| T6 | `SIGKILL` the relay at randomised points across 1,000 runs with a writer retrying the same stream; the central log holds every acknowledged record exactly once, in stream order | G1, G2, G4 |
| T7 | Checkpoint older than the head: rebuild by scan restores every high-water mark. A checkpoint ahead of the log (tampered) is never trusted beyond the log | Decision 6 |
| T8 | A forward scan meeting a retention gap marks the topic `dedup_incomplete` and warns; the relay starts | Decision 6 |
| T9 | `ErrFailed` on a topic log: in-flight requests get 5xx; the relay reopens the log and rebuilds; retries are stored once | G2, G3 |
| T10 | Status classification, row by row against decision 20's table, including "storage error is never 4xx" | G10 |
| T11 | Every bound in scope.md is hit and refused with its documented status; nothing grows past it (memory sampled) | G9 |
| T12 | Stream table full: idle eviction works; an active stream is never evicted; refusal when none is idle | Decision 14 |
| T13 | Client: `Retry-After` in seconds and as an HTTP-date; 413 halves the batch; a 4xx is permanent; a 5xx backs off; a response dropped after durable is retried and deduplicated | G10, decision 17 |
| T14 | Client buffer bound: relay down, buffer full, so `ErrBackpressure`; nothing is silently dropped | Decision 21 |
| T15 | A remote read across a retention gap and across a hole returns 416 with `{from, to}`; the client surfaces `*GapError`; `Follow` resumes from `To + 1` | G7 |
| T16 | Lease: exclusive; expiry releases the quill consumer lock; a commit without the lease is refused; a second client gets 409 | Decision 12 |
| T17 | Remote protected consumer: central retention keeps its unread segments; `ConsumerTTL` releases them | Decision 11, G8 |
| T18 | Remote commit then relay `SIGKILL`: the commit survives | G8 |
| T19 | Shipper: edge retention cannot delete unshipped segments while the relay is down, except under caps or `ConsumerTTL`, which produce a gap recorded at both ends | G5, decision 10 |
| T20 | Shipper: a wiped edge becomes a new stream with nothing skipped; a restored edge gives `ErrRewound` and ships nothing until `reset`; the reset is logged | G6, decision 9 |
| T21 | Shipper `SIGKILL` between ack and commit: the resend is deduplicated | G2 |
| T22 | No plaintext: the client refuses `http://`; the server has no plaintext path | Decision 16 |
| T23 | Auth (phase 6): oracle test with a positive control, TLS configuration invariants, access rules per operation, reload revokes without a restart, refusal logging under a budget | Decision 18, auth-options.md |
| T24 | A principal sees only its own streams and the topics it may see | Decision 18 |
| T25 | Live tier (opt-in, Apple `container` on the owner's Mac; see "Live topology tier" below): one relay plus 3 and 8 edges. Scenarios:<br>• relay `SIGKILL`, held and mid-flight<br>• shipper and edge-writer kill<br>• a partition<br>• an unenrolled client and a forbidden topic<br>• a connection flood<br>• a remote consumer following through a relay restart<br>• token enrolment across hosts<br>• an edge restored from a copy (rewind)<br>• relay key rotation with two pins<br>Every fault is asserted in effect before recovery is claimed | All |
| T26 | Enrolment:<br>• a token is single-use, and expires<br>• two concurrent redemptions bind exactly one key<br>• bad, expired and spent tokens get byte-identical answers (oracle test with a positive control)<br>• a client refuses before sending the secret when the relay's key does not match the token's fingerprint<br>• the bound key is the handshake key, never one named in the body<br>• a missing key file is an error, never a new key<br>• rotation retires the old key after the grace period<br>• revocation takes effect without a restart<br>• the endpoint's rate limit holds | Decision 27 |

## Live topology tier (Apple `container`)

T25 runs on the owner's Mac with **Apple's `container` CLI** (1.7.1 installed, verified 2026-11-13), in `live/`. It
is excluded from the ordinary suite and CI: every test skips unless `QUILL_RELAY_LIVE_NODES=<edges>` is set. CI
only type-checks it. Run it as:

```sh
container system start                       # the apiserver is not started by default
QUILL_RELAY_LIVE_NODES=3 GOWORK=off go test -count=1 -timeout 30m -v ./live/
QUILL_RELAY_LIVE_NODES=8 GOWORK=off go test -count=1 -timeout 30m -v ./live/
```

These rules come from the reference's working tier and its audit, so use them unless you find a reason not to:

- **Images and binaries.**
  - One small Linux image (`alpine:3.20`), pulled once.
  - The binaries are cross-compiled on the host with `GOOS=linux GOARCH=$(go env GOARCH)` and bind-mounted
    read-only. Nothing is built inside a container.
  - Each container has a memory cap (`-m 256m`) and its own data directory, bind-mounted from a per-run temp
    directory.
- **Restart processes, never containers.**
  - Restarting a container gives it a new IP and invalidates every peer's address.
  - Each container instead runs a small supervisor loop that starts the relay, the shipper or the edge writer,
    and restarts it in place.
  - A kill is a `SIGKILL` of the process, delivered by `container exec`.
- **Faults are held open by flag files** that the supervisor polls (for example, "stay down until the flag is
  removed"). Every fault is **asserted in effect** before anything is claimed about recovery: the process is
  absent, the dial times out, the key is refused. Every payload carries the run, the scenario and the source
  host, so an assertion can tell whose records it sees.
- **Partitions** use `iptables` DROP at the relay for one edge's address. This needs `--cap-add CAP_NET_ADMIN`,
  and `apk add iptables` once at bring-up, which needs a package mirror. If that install fails, only the
  partition scenario skips, saying why. A cut edge's dial must **time out, not be refused**, while another edge
  still reaches the relay.
- **Not available: `netem`** (no latency, loss, reordering or bandwidth shaping). Slow-link behaviour stays in the
  hermetic suite (T13). List this in `docs/audits/reference/untestable-without-x.md`.
- **Assert durability, not acknowledgement, where they differ.** The reference's tier first failed on its own
  harness by requiring every *acknowledged* append to survive a writer crash, when the library acknowledges before
  durability. Here a relay ack **is** durable (G1), but a direct client's `Append` is not: assert against
  `Sync` results.
- **Teardown.** The harness owns its containers and removes them by run-scoped name, also on failure and on
  interrupt. A leftover container from an earlier run is removed at start, never reused.
- **Record each run** in `docs/audits/passes/live-integration.md`: date, edge count, `container` version, each
  scenario's result, and any harness bug found. A harness bug is reported as one, not as a product finding.

## Phased execution

Stop after each phase and hand back (see below). Do not start the next phase until the owner says so.

0. **Owner decisions before phase 1**: decision 25 (`SourceAt` resolution) and decision 19 (scale). **Both were
   settled 2026-11-13**, so phase 1 may start once the repository is scaffolded.
1. **Formats and the protocol.**
   - `envelope`, and every encoding in `internal/wire`.
   - `docs/protocol.md` (normative), including the status table (decision 20).
   - Golden fixtures and fuzz targets.
   - Tests: T1, T2, T3.
2. **Ingest core, in process, no network.**
   - The topic registry: open the declared quill logs, close them.
   - The stream table, with deduplication, gaps and eviction.
   - The checkpoint, and rebuild by forward scan.
   - Durable ack through `Sync` outside the per-topic lock.
   - Reopen after `ErrFailed`.
   - The storage seam.
   - Tests: T4–T9, T12.
3. **Network ingest and the direct client.**
   - `server.Handler` on `net/http` with the `Authenticator` and `Authorizer` seams (fakes in tests).
   - `POST …/append`, the status ladder, and the limits: body cap, concurrency per principal and global,
     connections, timeouts.
   - `client` `Dial`, `Producer`, `Append`, `AppendBatch`, `Flush`, `Sync`, `Close`, buffering bounds,
     retry and backoff, `Retry-After`, 413 halving.
   - Tests: T10, T11 (ingest part), T13, T14, T22, and T6 re-run over the network.
4. **Remote reading and consumers.**
   - Records, wait, head, stat, offset by time, topics, and the caller's streams.
   - Leases; commit, seek, register with protection, delete.
   - `client` `Reader` and `Consumer` with quill's shapes: `Read`, `ReadWait`, `Records`, `Follow`, `Commit`,
     `Lag`, `SeekToTime`.
   - Gaps over the wire.
   - Tests: T11 (read part), T15–T18, T24 (with fakes).
5. **The shipper.**
   - `ship` and `cmd/quill-ship`: `OpenReader` on the edge, the protected consumer, stream = edge log ID,
     batching by bytes, commit after ack.
   - Gap shipping, rewind detection, the `reset` verb and endpoint.
   - An hourly progress line, and warnings under a budget.
   - Tests: T19, T20, T21.
6. **Authentication and authorisation: option 1 with token enrolment** (decided, decisions 18 and 27; the rules
   are in [auth-options.md](auth-options.md)). If phases 1–5 found anything that argues against it, say so at
   phase 5's stop rather than building around it.
   - The pinned-key `Authenticator` and its client side:
     - TLS 1.3 only, with session tickets disabled;
     - a shape-only peer check during the handshake, and membership checked after it;
     - client pinning by hand, with two pins, behind a `tls-exception: #N` marker.
   - The access file and `Authorizer`, by topic, operation, consumer name or prefix, protection, and reset.
   - Enrolment by one-time token, self-service key rotation, and the `keygen`, `enrol issue`, `enrol` and
     `enrol revoke` verbs, with manual enrolment as the fallback.
   - Reload without a restart, and refusal logging with budgets.
   - `server.New` refuses to start without a real authenticator outside tests.
   - Tests: T23, T24 against the real implementation, and T26.
7. **Daemon, CLI, docs and release readiness.**
   - `cmd/quill-relayd`: a strict JSON config; `SIGHUP` reload (decision 26); on `SIGTERM`, drain, checkpoint
     and close.
   - `cmd/quill-relay`: append, read, tail with `-json`, stat, streams, consumers, commit, reset.
   - Examples.
   - Documentation: `docs/introduction.md`, `docs/executive-summary.md`, `docs/userguide.md` (including
     enrolment, rotation, rewind recovery, and sizing), `docs/architecture.md`, and a generated
     `docs/reference.md`.
   - `docs/audits/` seeded: the test ledger, untestable-without-x, and benchmark baselines (ingest throughput
     and ack latency at 1, 10 and 100 concurrent streams; read and follow latency). These are measured against
     decision 19's target and against decision 7's claim.
   - The live tier, T25, on Apple `container` (see "Live topology tier"), run at 3 and 8 edges and recorded.
   - CI: Linux and macOS, `-race`, the fuzz budget, `govulncheck`, `staticcheck`, `deadcode`, the tidy gate,
     and the live tier type-checked.
   - A build script with version stamping and an SBOM.
   - A self-review of deduplication, recovery and leases before the audit.
   - Replace every figure taken from the reference (decision 22).

## Release procedure

**Stage 1 — this build, ending at v0.1.0.**

1. Phases 0–7 are done and each was handed back.
2. Every gate is green on a clean tree: `hack/gate.sh`, the fuzz budget, the crash suite (T6), the live tier, and
   the benchmark baselines recorded.
3. Run the **A1 adversarial audit** (the house prompt, with the A2 dimensions, a skeptic per candidate told to
   refute it, a reproduction of every correctness or security finding, and apply-and-reverify) **as a workflow,
   in a fresh session with no build context**.
4. Fix everything that survives the skeptics. Re-run every gate. Update `docs/audits/` and `decisions.md`.
5. Tag `v0.1.0` and stop. Do not push unless asked.

**Stage 2 — a later session, ending at v0.2.0**: the complete house audit sequence as a workflow, as quill's
stage 2; the prompt of record is [audit-prompt.md](audit-prompt.md). Weight it toward **A3 threat model** (a network-facing service), **A5 silent degradation** (deduplication
and rewind), **A6 format compatibility** (envelope, checkpoint), and **L3/L3b live topology**.

## What to hand back at each stop

- What was built and what was cut, and anything in this design you found wrong. Say so plainly rather than
  working around it.
- `gate.sh` output, the test count, and the T-numbers that now pass.
- Every new or revised entry in `decisions.md`, and every open question.
- At phase 5's stop: anything phases 1–5 learnt that argues against option 1 with token enrolment.
- At phase 7: the baseline table against decision 19, and the module's line count by package.

## Out of scope — do not build

- Replication, several relays, or relay-to-relay forwarding.
- Consumer groups or rebalancing.
- Streaming responses (v0.1 uses long polls).
- Client-created topics.
- Transactions or cross-topic atomicity.
- Compression, per-record keys, compaction, transforms.
- Webhooks, WebSockets, browser clients.
- Compatibility with the reference relay.
- Any dependency other than quill.
- Any change to quill.
- Any authentication code before phase 6, and any authentication model other than option 1 with token
  enrolment.

Each is a non-goal (scope.md) or a recorded decision. If one seems necessary to meet a guarantee, stop and ask.
