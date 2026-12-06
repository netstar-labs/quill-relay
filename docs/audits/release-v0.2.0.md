# quill-relay v0.2.0: release notes and record

Prepared 2026-12-02 for the tag `v0.2.0` (annotated, on `501588f`; this file has been corrected since, so the text in the tag differs), following the release procedure. **Status: published as v0.2.0 on 2026-12-03 (UTC), latest release, public repository.** Sections 8 to 10 say what has and has not been run.

Labels: **verified** (a command run in this session, named), **reported** (a record in this repository says so; the record is named),
**inferred** (constructed; the basis is given).

## 1. What this release is

quill-relay is a network overlay for [quill](https://github.com/netstar-labs/quill): remote fan-in of records from many producers into quill
logs on one host, and remote reading of those logs, with named consumers, by processes on other hosts. This is the first release meant for
publication. The tags `v0.1.0` to `v0.1.5` (2026-11-15 and 2026-11-16) were never published; v0.2.0 is `v0.1.5` plus 240 commits, the stage 2
pre-release audit. These notes list the changes a user or operator is likely to meet, grouped by kind, since `v0.1.0`; the complete list is
`git log v0.1.0..v0.2.0` and the changes table at the end of `docs/protocol.md`. A dagger (†) after a commit hash marks a change made after
`v0.1.5`. The tag message was written first and is shorter; where it differs from these notes (it puts "gaps" and "last reload" in `GET stat`, and says
every new log line is budgeted), these notes are right and the tag, which is immutable, is not.

## 2. Version

**Minor, `v0.2.0`**, under the v0 policy: tags stay on `v0`, and a minor bump carries everything but fixes, breaking changes included.

- **Exported API: no removal, no signature change** (verified: `go doc -all` of `client`, `server`, `ship` and `envelope` at `v0.1.0` and at
  `v0.1.5` against HEAD, declarations compared by name and signature; nothing removed or changed; additions only, named in section 4 and in `go doc -all`).
  This compares declarations, not behaviour; behaviour changes are in section 3.
- **Wire version 1 and envelope version 1 are unchanged** (reported: `docs/protocol.md`, changes table). **Checkpoint version 2** is new (after
  `v0.1.5`) and is the one change to stored bytes; a relay reads version 1 files.
- **Quill:** `github.com/netstar-labs/quill v0.2.1`, as at `v0.1.0` (reported: `docs/audits/reference/format-compatibility.md`, section 1).

## 3. Changes that need an operator's attention (the migration steps)

1. **Run `quill-relayd -check` on the existing configuration with the new binary before restarting.** It now refuses, at start, under `-check` and
   on a reload: a `listen` that is not `host:port` (`0da7dd2`†); a `limits.wait` that is not shorter than `limits.write_timeout` (`fb2cd44`†); a
   `checkpoint_interval` under 1 ms (`df0349e`†); a negative `key_grace` (`85b63f2`). A v0.1.0 `-check` passed all four; a v0.1.5 one already refuses the negative `key_grace`. An older start (both versions) already refused a
   negative `key_grace` and a `listen` with no colon, but started on a `limits.wait` at or above `write_timeout`, on a `checkpoint_interval` under 1 ms,
   and on a `listen` with an empty port (`:` or `host:`), on a port the system chose (reported: `docs/userguide.md`, "Upgrading and going back").
2. **Defaults moved** (verified: `server.Default*` at `v0.1.0` against HEAD): `limits.concurrent` 64 to 256 (`d36ae5f`); `limits.records`
   1,048,576 to 65,536 (`bfbb470`†; a request with more records than the limit is 413 `too_large`, so a sender that batched above 65,536
   needs the limit raised). New limits: `limits.slot_wait` 250 ms (`f070f3e`), `limits.leases` 1,024 or a quarter of the process's descriptor limit if lower (`cb47ce5`†),
   `limits.consumers_per_principal` 256 (`12a063f`†). At the default `limits.body_bytes` of 4 MiB the worst case for requests in flight is now 1 GiB
   (256 of 4 MiB), where it was 256 MiB (64 of 4 MiB) (reported: `docs/userguide.md`, sizing).
3. **Deleting a protected or damaged consumer needs the `protect` grant** as well as `consume`; without it the answer is 403 `forbidden` (`e53e728`†).
4. **Key rotation and enrolment are stricter** (`7ac3643`†, `a682703`†, `6a24ac0`†, `193815f`†): a rotation from a key that is retiring or retired is
   refused; a rotation token belongs to the key that asked; a rotation secret is refused while the key it would retire is in its grace; an
   enrolment token's `addr` may name a bracketed host only if it is an IPv6 address. A rotation secret that an older relay issued for a key already in its grace is now
   refused, 403 `enrol_refused` and not spent, where v0.1.0 redeemed it and bound a key with no expiry (A6-17, `6a24ac0`†); the client rotates
   again from its present key.
5. **Going back to an older relay** does not read the version 2 checkpoint: the topic is rebuilt from the whole log, which takes longer, a
   stream whose records retention deleted is forgotten, and a reset that no record has yet followed is undone (reported: `docs/userguide.md`,
   "A relay reads the checkpoints of the earlier relay versions"). The records the sender then sends under the reset's numbering are acknowledged as
   duplicates and not stored, and the acknowledgement looks like success, so **stop every shipper of the topic before the relay goes back**. A
   configuration that names `limits.slot_wait`, `limits.leases` or `limits.consumers_per_principal` is refused whole by an older relay: remove them first.
6. **The `quill-relay` command** changed in ways a script can see: `append` ends on the first SIGINT or SIGTERM and says how many records are
   stored (`7c64885`†, `6d1bc4f`†); integer flags are read in base 10 only (`a0048b0`†); a refused flag or value is named and the usage line follows
   (`beb8cba`†); `commit` refuses `-next` given with `-time` (`c48e959`†); `enrol issue|bind|list|revoke` refuse a `-root` that has no `.relay`
   (`faceea2`), and `issue` and `bind` a principal name of 64 hex digits (`82e62d4`); text a relay supplies is printed with control and
   non-drawing characters escaped (`9526a11`†, `0f247fc`†, `479ad57`†).
7. **The Go client** sends `limit` 262,144 when its caller names none and refuses an answer of more records than it asked for (`8cc2209`†); it
   halves the next batch after a request times out (`cae4a81`).
8. **A read stops before the record that would take its answer past `limits.read_bytes`** (the first record is always returned; `b3e2ab5`), so
   `Reader.Read(offset, limit)` can return fewer than `limit` records while more are stored: a short answer is not the end of the log.
9. **A commit body that names both `next` and `time` with `next` 0 is 400 `malformed`** (`a1f20eb`†); it was a 200 time seek. The Go client's
   `Commit(0)` now sends `{"next":0}`.
10. **A bindings file with no `version` member is refused**, as one of another version is (`2f10ed0`†), so a hand-written `{}` makes the relay answer 503
    until the file is right; a token of another version is refused with its version (`5e9f34e`†).
11. **Statuses**: a take of a lease at the relay-wide cap is 503 `busy` with `Retry-After: 1`, where a relay out of descriptors answered 500
    `storage` (`cb47ce5`†); a new consumer name beyond `limits.consumers_per_principal` is 503 `consumers_full` for that principal only (`12a063f`†).
12. **Go API behaviour** (no signature changed): `Producer.Sync`, `Close`, `Stream.Append`, `ReadWait` and `Follow` return the context's error joined
    with the relay's last retried 5xx or 429, or an unknown-version answer (`4be67ca`†, `1ca1359`†), so `errors.Is` still works and `==` and the text do
    not; `Producer.Close` after a permanent error is joined with `ErrUndelivered` (`6ccc5c9`); `Consumer.Close` cancels a renewal in flight
    (`cf5744e`); a `Client` that holds a `Consumer` opens a second TLS connection, which counts against `limits.conns_per_address` (`5b29fb4`†);
    `Server.Reload` returns nil when a removed topic's log fails to close, and logs it (`0374fd6`†); an `Authorizer` is asked `OpConsume` with an empty
    consumer name, which an implementation that reads an empty name as "anything" would exempt from `limits.consumers_per_principal`; `server.New`
    with `Limits{WriteTimeout: d}` and no `Wait` fails unless `d` is above the default wait of 30 s (`fb2cd44`†). The `quill-relay enrol revoke` success
    sentence is longer and names the `read_timeout` and `wait` windows.

**Client and relay across versions** (reported: `docs/audits/reference/format-compatibility.md`, section 1, the skew pass A6): no stored or wire
format was found that one version writes and the other reads wrongly and silently, across the client-by-relay matrix, upgrade and downgrade over
one root, and kill and restart under the other version. That pass compared `v0.1.0` with a tree after `v0.1.5`; the harness was repaired and
run again (**verified**: `hack/skew.sh v0.1.5 HEAD`, 21 experiments, no divergence beyond the allow-list, Linux, at `43cca7f`†; the Go files
changed since are two string literals, `efae2c5`†). It was not run against the `v0.2.0` tag itself, and `v0.1.0` against `v0.2.0` was not run.

## 4. Additions

- **Visibility of a degraded relay**, so that an operator can tell. `GET …/stat` and `quill-relay stat` gain optional members, each omitted when
  false or zero, so a client that does not know them ignores them: a stalled flush or a full disk (`a57df31`†), a topic's checkpoint that cannot be
  written and its age (`0ae4fd8`†), streams forgotten (`eae7a09`†), holes met by a read (`cf5cae1`†), reopens of a failed log (`d7a42b0`†), stale
  consumers and dropped segments (`dab3231`†). `GET …/consumers` gains `behind_first` and `stale` on a consumer (`dab3231`†), and `quill-relay
  consumers` prints them as `BEHIND-FIRST` and `STALE`. The Go `Stat` and the `SIGUSR1` dump also carry the gaps recorded (`b0e8cf7`†), what the last
  reload did to each part (`55e258b`†), requests in flight, the oldest flush wait and a log that could not be read (`decd27c`†).
  The Go API gains the matching `Stat` and `TopicStat` fields, `Producer.Acked` and `Producer.Gaps`, `ConsumerInfo.BehindFirst` and `.Stale`,
  `StreamState.Resets`, `ship.Config.Rewind`, `server.Limits.SlotWait`, `.Leases` and `.ConsumersPerPrincipal` with their `server.Default*` constants,
  `server.KeysConfig.Check`, `server.ReloadStat`, `server.ReloadPart`, `Server.Reloads`, `Server.NoteReload` and `Keys.Bindings` (verified: the API
  comparison above).
- **Log lines.** Under a budget of one line a minute for each kind: a refusal names its source address and the bound it hit (`5d9282c`†, `7d13066`†)
  and a connection closed by a limit is logged (`cf7bbc5`†). Not budgeted, since an operator action or a single event causes each: the first use of a
  retiring key, once for each key in the life of the process (`2f78eaa`†); a drain that expired and how many requests it cut (`e19e767`†); a reload
  that moves to a key not announced as `next_key` (`3a26e93`†), and the one that completes an announced change (`5d8b7ea`†); every restart-only
  setting a reload finds changed (`49e34e1`). The `serving` and `reloaded` lines carry `next_key=`, `bound_keys=` and `pending_tokens=`, and
  `reloaded topics=` counts the topics served after the reload (`5d8b7ea`†, `1961eba`†, `c2322a8`†); the `SIGUSR1` state is written at the lowest level
  the log keeps, so it shows at `log_level` warn and error (`402408f`†). The shipper logs a Warn at start when the relay's record at its mark is not
  available (`54c8518`†) and when it ships again from the relay's mark (`3dfa15d`†); a client logs a failed lease renewal at Warn once a minute
  (`8d151f1`†).
- **`quill-relay enrol bind` and `issue` take `-init`**, to enrol keys before the relay's first start (`92c82d7`).
- **`quill-ship` has a version, a `version` verb and a version on its first run line** (`cc22349`†).
- **Limits**: `limits.slot_wait` (a request that finds the relay full waits up to 250 ms for a place, `f070f3e`), `limits.leases`,
  `limits.consumers_per_principal`.
- **The Go client logs and counts a gap** an acknowledgement reports (`c5b765f`).
- **`hack/skew.sh`**: a cross-version check between two refs, in the repository and not in the archives (`b703eef`†).

## 5. Fixes

Grouped by what they touch. Each commit's message names the finding it fixes (nine name a test or a fuzz run instead). The ledger
`docs/audits/decisions/stage2-owner-decisions.md` holds the 68 items held for the owner, with the owner's answer, and 48 of these fixes are among
them; the other findings are in the pass records under `docs/audits/passes/`. 129 `fix` commits since `v0.1.0`; the list is the ones a user or
operator could meet.

- **Producer and client**: a producer woken from a backoff when the client closes (`4e573bb`, `bd7a77f`); a timed-out request sent again at
  once and halved (`e0be34b`, `15a6fc2`); an acknowledgement that reaches the request's count only by wrapping is refused (`9ce382b`); a lease
  length from the relay is bounded and renewed no oftener than every 100 ms (`b70f8b6`); a read that goes back for ever stops with an error
  (`ff82cf1`); a lease renewal has its own connection, so a timed-out one cannot close a read's (`5b29fb4`†); an enrolment that fails inside the
  handshake leaves the token good and removes the key file (`1374738`); a `503 busy` during enrolment says the token is unspent (`1b6b334`†);
  commits on a consumer are taken one at a time (`9244b51`†); a symlinked key file keeps its link when rotated (`a8eecf7`).
- **Shipper (`quill-ship`)**: a relay restored from a backup gets back what the edge still holds (`dd141e1`, `3dfa15d`†); a consumer ahead of
  the edge log can be recovered with `reset` (`e820cec`); an idle shipper writes its progress line (`299fcd0`); a failure to read the log's head at
  start ends `Run` (`6ac57e6`); an edge that deletes past an acknowledged batch is a gap, not a stuck shipper (`0878dcd`†, `fcc309a`†).
- **Relay server**: a checkpoint ahead of the log is removed durably before the log serves (`6f5ba45`); the stream table ages by the steady
  clock (`b3e2ab5`); a failed or closed log is 503 or 416, not an empty 200 (`3eb07f9`†); a log that quill failed while idle is taken out of
  service (`d37605f`†); a body cut by the read timeout is 408 `request_timeout` and retried (`d056405`); a stalled log sink stops one request and
  not the topic (`aecf604`†); strangers at `/v1/enrol` no longer share one request bucket (`840717e`†); a relay-wide cap on leases, since each holds a
  descriptor (`cb47ce5`†); a `Serve` after `Close` returns nil (`76dec3d`).
- **Keys and enrolment**: a bindings file that was loaded and is now gone is 503, not 401 (`eac9cd3`†); a binding or pin that is the zero key is
  refused, found by fuzzing (`1e42dc2`, `f365685`); a key file is made under a temporary name and linked into place (`e8b8c31`†); a wait for the
  bindings lock is bounded (`391079b`†); a FIFO named as a key, bindings, access or configuration file is refused, not waited on (`1ffa28f`†,
  `29f4a2f`†, `166ba7e`†); revoking a retired middle key revokes the key it was rotated to (`1a3ac7a`).
- **Daemon**: a stop is acted on while logs open or a reload runs (`5f59a3b`†); queued log records are written before exit (`0e3cda9`†); the relay's
  own log has a non-blocking queue that keeps Warn and Error and evicts Info first (`e0f308c`†, `ee36d34`†).
- **Hostile input**: error bodies cut on a rune boundary and bounded (`9a64fb7`†, `8412a61`); a stranger's certificate text cut at 1 KiB in a log
  line (`53632c7`†); a `Retry-After` of any size or sign is read correctly (`5f00223`, `7081595`).
- **Build**: the release build ignores the builder's Go environment (`d76daac`†), requires an annotated `v0.y.z` tag (`89c5c2d`†), and writes
  archives with `archive/tar` and `compress/gzip`, so their bytes do not depend on the builder's tar (`b056458`†).

## 6. Performance

Six changes, none a behaviour change: an append body held once and sized from its declared length (`552a99f`†); a scan instead of a read in the
start-up rebuild (`6c9d085`†); the envelope buffer sized once per batch (`39707ed`†); read answers grown by doubling (`e668467`†); a principal's
least recently used stream cached across calls (`50c3b0e`†), and the checkpoint snapshot presized and sorted per principal, 4 to 6 times faster
under the topic lock (`f0a50e4`, reported: the commit message). The wait-only call that would save about 10% of process CPU is not in this
release: it waits on a quill release, and the request is filed with quill (issue 2 of `netstar-labs/quill`).

## 7. Known and held

- The owner decided, and nothing changes: A5-26's trade-offs (`Stat` is not exact under load); A4-7 (the four attribution commits stay as they
  are); A5-12 (no elapsed-time Warn and no count of clients behind).
- Still the owner's: the list of names the project never uses (the name screen has not been run with it).
- **Run after the tag, on the branch `w7-audit` (commits `4e7a365` to `3fdcb60`, and the documents commits `9479394` to `4a6cb10` before them); none of it is in the tag.** The audit's waves W5 (the live tier's harness review, its topology and network runs, the real hosts and a clean-room check of the
  published `v0.2.0`), W6 (the A7 gap audit) and part of W7 (the diff-scoped A1 read) have run (reported: [passes/live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md), [passes/a7-gap-audit.md](passes/a7-gap-audit.md), [passes/a1-diff-scoped.md](passes/a1-diff-scoped.md)).
  The items they hold for the owner are in the ledger, [decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md), section "Wave 5 (W7: the diff-scoped A1 read and the A7 gap audit), held items, 2026-12-03": 19 table rows, all open, none applied as code (the document parts of a few are, and `a8acf15` and `0b6bb78` are on `w7-audit`, not in the tag).
  Nothing in this paragraph says that any of those commits is pushed or released.
- **`v0.2.0` is unchanged.** The tag is on `501588f` and is immutable. **Shipped-code changes on `w7-audit` that `v0.2.0` does not have:** `a8acf15` (`quill-ship` Warns with the range the edge deleted below the relay's restored mark, and the `Stat.Gaps` comment says it is not counted) and `0b6bb78`
  (`build/quill-relay` runs `go mod verify` and refuses a module cache that does not match `go.sum`); two further commits change comments in shipped files only (`12ecafc`, `4a6cb10`). **Held code findings that would also need `v0.2.1`:** W5-N1 (a relay 408 `request_timeout` is retried at the same batch size, so a link too slow for `read_timeout` never succeeds; medium; recommended: halve on 408),
  W5-N2 (`quill-relay tail -consumer` ignores its first SIGTERM until the fetched batch is printed and committed) and W5-N3 (a connection cut mid-upload is logged as `WARN kind=malformed` 400; it changes a log line and a counter's name). The other held items whose recommended answer is a code change (A1d-S2, A1d-S3, A1d-C2, A7-B2, W5-S1 and the optional A7-O8) would ship the same way if the owner says yes.
  Whether a `v0.2.1` is cut is the owner's.
- *Update 2026-12-05: no `v0.2.1` was cut. The commits above and the held items the owner took shipped in `v0.3.0` (tag on `05f1f3d`), a minor release because it adds one exported method; see [release-v0.3.0.md](release-v0.3.0.md).*
- **Of the audit, still not run, or run with no record:** the 10x race run of the A1d-code lens; `govulncheck` was run locally after the tag by the completeness critic (no vulnerability in the four shipped targets; see passes/supply-chain.md) and CI runs it (**reported**); decision 19's scale (100 principals, 30,000 records a second was **not reached**: 58 principals with traffic and about 2,100 records a second at most);
  a container run of the linux/amd64 and darwin/amd64 archives (the clean room covered linux/arm64). The two timing flakes of the client tests that W7 found and did not fix are open for the owner ([passes/a7-gap-audit.md](passes/a7-gap-audit.md), last section).

## 8. Pre-flight and verification

| Gate | Result | Source |
|---|---|---|
| gofmt, vet, build, `go test -race`, staticcheck, deadcode, 29 fuzz targets at 20 s, `go mod tidy` | green, exit 0, on the tree of `efae2c5`, macOS | **verified** in this session (`hack/gate.sh`); the log is not in the repository |
| `go test -race -count=3 ./...` | every package ok, macOS at `82ec74b`; Linux (Ubuntu 24.04, 2 vCPU, go1.27.4) at `43cca7f` | **verified**, logs read; `docs/audits/passes/test-benchmark-hardening.md`, section 21 |
| `hack/skew.sh v0.1.5 HEAD` | 21 experiments, no divergence beyond the allow-list, Linux, `43cca7f` | **verified**, same section |
| `go test ./cmd/... ./internal/config/` | ok, at the commit before this one, and at the commit that adds this file (section 10) | **verified** |
| Documents against code | about 830 claims read by three skeptics; no wrong byte layout, status, code, header, member, limit or default | **reported**, same section; corrected in `efae2c5` |
| govulncheck | **not run** here; CI runs it for every shipped target | unexecuted: `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` |
| A1 diff-scoped: the non-test diff `v0.1.5..v0.2.0` read in three lenses | **run after the tag** (28 candidates; 3 CONFIRMED, 3 SPLIT, 22 with no verdict file; two shipped-code fixes on `w7-audit`, 4 items held) | **reported**, [passes/a1-diff-scoped.md](passes/a1-diff-scoped.md); no race run ten times on the interacting packages (three runs of targeted tests) |
| A1 diff-scoped: each new test failing without its fix (`A1d-tests`), A4 refreshed, the completeness critic | **no record** | unexecuted |
| Release rehearsal, in a scratch clone of the repository on the tag | `build/quill-relay` exit 0: four archives, `SHA256SUMS` (all five files verify with `shasum -c`) and the SBOM; the linux/amd64 archive holds `LICENSE`, `README.md`, `SECURITY.md`, `THIRD-PARTY-NOTICES` and the three binaries; the darwin/arm64 `LICENSE` equals the repository's; `quill-relay version` and `quill-ship version` print `v0.2.0` (darwin/arm64 binaries run on the builder); a second build at another path gave an identical `SHA256SUMS`; `go test ./build/` (the refusal of a dirty and of an untagged tree, the archive pins) ok | **verified** in this session, on `49b7587`; the commit that carries these results changes only this file |
| Smoke test of the linux binaries in a container with no Go toolchain | **run after the tag, for the published linux/arm64 archive only**: checksums verify (a tampered archive fails), each command prints `v0.2.0` (`quill-relayd` on its `serving` line), the guide's keygen, enrol, append, read, commit and consumer cycle passes in `alpine:3.20` and `debian:stable-slim`; the linux/amd64 and darwin/amd64 binaries were not run | **reported**, [passes/live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md), clean room |
| The SBOM's contents read | **not run** | unexecuted |
| The live tier and real hosts (W5) | **run after the tag**: the tier at 3 and 8 edges (11 of 11 at 5f9a192; 12 subtests since the harness fixes, run at 3 edges only) and raised to 58 principals with traffic, 200 relay kills, 275 shipper kills, network faults, `quill-relayd` under systemd on a Linux host with a real disk; no duplicate, gap or loss; 3 product findings held (W5-N1 to W5-N3) | **reported**, [passes/live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md) |
| The A7 gap audit (W6) | **run after the tag**: 180 yardstick rows, 24 candidates; documents parts applied, 7 tests added in `d860934`; 3 items held | **reported**, [passes/a7-gap-audit.md](passes/a7-gap-audit.md) |

## 9. Build, tag and publish

The build is `build/quill-relay` (no flag), which refuses a dirty tree and any `HEAD` that is not exactly an annotated `v0.y.z` tag, builds
`quill-relayd`, `quill-ship` and `quill-relay` with `-trimpath`, the pinned toolchain from `go.mod` (`go1.27.4`) and the version stamped in, and
writes four archives (linux and darwin, amd64 and arm64), `SHA256SUMS` and a CycloneDX SBOM into `build/install/` (reported: the script's header).
The tag `v0.2.0` is on `501588f`, which recorded the rehearsal in this file; `49b7587` added the `LICENSE`, the notices and `SECURITY.md` before it, so the
archives carry them (section 8). The tag message is the short form of sections 3 to 6, since the script takes the release notes from the tag. It says
"237 commits" (it is 240), puts "gaps" and "last reload" in `GET stat`, says every new log line is budgeted, and says "leave no rotation secret in
flight"; these notes are right and the tag, which is immutable, is not. The release body on GitHub was corrected to match these notes.

Commands for the release itself (all run on 2026-12-03 except the last, which was not: only `go list -m` through the proxy resolved the tag from a clean environment):

```
GOWORK=off hack/gate.sh
GOWORK=off go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
build/quill-relay                                   # archives, SHA256SUMS, SBOM in build/install/
git push origin main v0.2.0                         # after the repository exists
gh release create v0.2.0 --latest --title "quill-relay v0.2.0" --notes-file <notes> build/install/*
GOWORK=off go install github.com/netstar-labs/quill-relay/cmd/quill-relayd@v0.2.0     # from a clean environment
```

- **Container image:** none is shipped (there is no Dockerfile), so no digest.
- **THIRD-PARTY-NOTICES shipped:** the Go runtime and standard library (BSD-3-Clause, the text of `GOROOT/LICENSE` of go1.27.4, **verified**
  equal to the Go licence text in quill's notice) and quill (Apache-2.0, the licence in `LICENSE`). No other component: `go list -m all` lists
  this module and quill only (**verified**).
- **SBOM:** the script's own, two components, quill and the Go standard library.
- **Rollback:** a bad release is withdrawn with `gh release delete v0.2.0` and a new patch release; a tag that was pushed is immutable (the repository has the
  `immutable-version-tags` ruleset, verified; the release itself is not marked immutable), so the fix is `v0.2.1`, and a `retract v0.2.0` directive in the `go.mod` of the later release marks
  `v0.2.0` bad for module users.

## 10. Repository state at the public flip

Verified with `gh` (read-only) on 2026-12-03 unless marked.

| Item | State |
|---|---|
| `LICENSE` (Apache-2.0, "NetSTAR Global, Inc.", 2026), `THIRD-PARTY-NOTICES`, `SECURITY.md`, `CONTRIBUTING.md` | in the tag (`49b7587`) |
| Dependency `netstar-labs/quill` is public | verified |
| Private-repository names | no `github.com/netstar-labs/<private>` URL in a tracked file, checked against the organisation's non-public repositories; the owner's own list of names was not run (the screen is heuristic). The owner decided the word "handbook" in a few documents is fine |
| Commit authorship | every commit by the one noreply identity (402 at the tag) |
| Repository | `netstar-labs/quill-relay`, public, default branch `main` at `501588f`; the only pushed tag is `v0.2.0` (annotated); the release is published and latest, with four archives, `SHA256SUMS`, the SBOM and `THIRD-PARTY-NOTICES` |
| Description, homepage, topics | set: description as proposed, homepage `pkg.go.dev`, topics `append-only-log`, `durable-log`, `go`, `golang`, `log-shipping`, `platform`, `relay`, `service`, `tls` |
| Rulesets | three active: `immutable-version-tags` (deletion and update of `v*` tags), `protect-main` (deletion, non-fast-forward), `require-checks` (checks `ci` and `pr-issue-link`, non-fast-forward; no bypass, so a change reaches `main` only through a pull request that closes an issue) |
| Security settings | private vulnerability reporting, secret scanning, push protection and Dependabot security updates enabled |
| Labels | the type, severity, effort and status sets exist beside the GitHub defaults |
| Issues and pull requests | none at the flip (0 and 0), so no text to scan |
