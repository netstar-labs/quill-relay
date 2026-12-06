# quill-relay v0.3.0: release notes and record

Prepared 2026-12-05 for the tag `v0.3.0` (annotated, tag object `25820a9`, on `05f1f3d`; this file has been corrected since, so it differs from
the file in the tag). **Status: published as v0.3.0 on 2026-12-05 (UTC), latest release.** The tag message is the short form of sections 2 to
6; where the two differ, this file is right. Sections 7 and 8 say what has and has not been run.

Labels: **verified** (a command run for this release, named), **reported** (a record in this repository says so; the record is named),
**inferred** (constructed; the basis is given).

## 1. What this release is

`v0.2.0` plus 54 commits to `da5e132`, and the commits that add this file. They are the waves W5 to W7 of the stage 2 audit, which ran after
`v0.2.0` was tagged (the live tier and real hosts, the A7 gap audit and the diff-scoped A1 read), and the owner's answers to the 19 items those
waves held. Each answer, with its commits and its measurements, is in the ledger,
[decisions/stage2-owner-decisions.md](decisions/stage2-owner-decisions.md), section "Wave 5 (W7: the diff-scoped A1 read and the A7 gap audit),
held items, 2026-12-03". Of the 54 commits, 16 change shipped code (one of them for performance), 14 change only tests (one of them the live tier's harness), 23
only documents or comments, and one is a CI dependency (verified: the files each commit changes). The complete list is `git log v0.2.0..v0.3.0`.

## 2. Version

**Minor, `v0.3.0`**, under the v0 policy ([release-v0.2.0.md](release-v0.2.0.md), section 2): a patch carries fixes only, and this release
adds one exported method.

- **Exported API: one addition, no removal and no signature change.** `Producer.MaybeStored()` (`a3809a5`) is the only declaration added
  (verified: `go doc -all` of `client`, `server`, `ship` and `envelope` at `v0.2.0` against `da5e132`; the other differences are doc comments).
- **Wire version 1, envelope version 1 and checkpoint version 2 are unchanged.** The four rows the protocol's changes table gained since
  `v0.2.0` all read "Text only, no byte changed" (reported: `docs/protocol.md`, changes table); no version constant changed (verified: the diff of
  `server/` and `internal/config/`).
- **No configuration key, default or limit changed** (verified: no `json:` tag and no `Default…` value changed between `v0.2.0` and `da5e132`).
- **Dependencies unchanged:** `go.mod` and `go.sum` are byte for byte those of `v0.2.0` (verified); quill is `v0.2.1`.

## 3. Changes that need an operator's attention

1. **Two answers changed status** (both with `Retry-After: 1`, the client's cue to wait and ask again):
   - `POST /v1/enrol` and `POST /v1/keys/rotate` answer 503 `busy`, where they answered 500 `storage`, when the key bindings' lock was held
     past its 5-second wait or the file could not be read. Nothing was bound and no token was spent or issued. The log line carries
     `bound=key_store` (`86ea405`, A1d-S2).
   - `GET …/head`, `…/stat`, `…/offset` and `…/consumers` answer 503 `busy` when the topic's figures cannot be read in 250 ms (a stalled disk holds
     the log's lock), where they waited for the disk however long it took. A client that goes away now gives its request slot back at once. The log
     line carries `bound=locked_figures` and the `topic` (`29b3e05`, A1d-S3).
   - **A client older than `v0.3.0` does not retry a GET answered 503 `busy`**, so `quill-relay stat` of a `v0.2.0` build fails where it used to
     wait (inferred: `d4516b6` adds that retry to the client). Upgrade the clients that read figures with the relay or after it.
2. **Log lines and counters a script or an alert may match:**
   - A connection cut while it sends a body is counted under `client_gone` and logged at Debug as "request abandoned", where it was a Warn
     `request refused kind=malformed status=400 cause=<nil>` counted under `malformed` (`57dcaf4`, W5-N3). An alert on `malformed` may fall
     quiet for this cause; a malformed body from a client that is still there is still 400 `malformed`.
   - Four strings are reworded (`667b267`, A7-B2). The producer's Error and the shipper's Warn for a gap say the records may be missing (the
     relay lost them or forgot the stream), where they said the relay had lost them, and the shipper's Warn no longer starts "the relay holds less
     than this shipper shipped". A request whose first sequence is 0 is refused with "stream sequences start at 1". Reload's refusal of a wait
     that is not shorter than the write timeout calls that timeout "in force", not "running". Prefixes, attributes and punctuation are as before.
   - `quill-ship` Warns with the range the edge deleted below the relay's restored mark (`a8acf15`, A1d-C1).
3. **The commands:**
   - `quill-relay append` says "at least N of M records are stored" when a request whose answer was lost may have stored records the count
     lacks (`a3809a5`, A1d-C2).
   - `quill-relay tail -consumer` ends on the first SIGINT or SIGTERM after the record it is committing, not after the whole fetched batch
     (`b52eb9f`, W5-N2).
   - `quill-ship run` waits up to 5 seconds, with one Warn "waiting for the edge log", for an edge log that is not there yet, and then fails as
     before; an interrupt during the wait exits 0 (`f19ad85`, W5-S1).
4. **The Go client:**
   - A 408 `request_timeout` halves a batch of more than one record in `Stream` and `Producer`, as the client's own timeout does; a link too slow
     for the relay's `read_timeout` used to be retried at the same size and never succeed (`4a3ae1e`, W5-N1).
   - A GET answered 503 `busy` with a `Retry-After` is asked again after that wait, within `RequestTimeout` (`d4516b6`).
   - A connection that has received nothing for 10 seconds is sent an HTTP/2 ping and closed if it is not answered within another 10, so the
     next request goes on a new connection (`46d4607`, W5-N4).
   - A Producer that gives up on a relay whose key is not pinned says so: its error matches `ErrPin` (`e17b3b0`, A7-O8).
5. **Going back to `v0.2.0`** is the binary alone: no stored byte, configuration key or default changed (inferred from section 2; not run).
   A `v0.2.0` relay answers enrolment and the figures routes as described in item 1, the old way.

## 4. Additions

- `Producer.MaybeStored()` reports whether the relay may hold records that `Acked` does not count: a request carrying records still
  unacknowledged ended with no answer or a 5xx (`a3809a5`).
- The release output carries `THIRD-PARTY-NOTICES` as an asset of its own, and `SHA256SUMS` lists every file published (`c57f9e2`, W5-N5 in part).
  `build/quill-relay` runs `go mod verify` and refuses a module cache that does not match `go.sum` (`0b6bb78`).

## 5. Fixes

Those of section 3, and:

- Each topic has its own checkpointer, so a topic whose `Sync` stalls holds up only its own checkpoint and idle-failure watch, not every
  topic's (`4046551`, A1d-S1).

## 6. Performance

- The commits of different consumers of one topic no longer wait for each other: a lease has its own lock for its consumer handle
  (`3d33ccb`, W5-T4). At 48 producers and 4 named consumers, the median commit fell from 103–110 ms to 45–48 ms on macOS and from
  6.6–7.3 ms to 3.2–3.9 ms on Linux, and on Linux the consumers kept up where they had fallen behind (reported: the ledger, W5-T4; two
  runs per cell of a scratch experiment).
- Measured at the client with each append waiting for its acknowledgement, the append's latency did not change measurably at 12 producers. At 24
  producers it was about 1 ms higher at the median and 5 ms at p99, cause not established. At 48 its p99 fell from 156–176 ms to 31–41 ms
  (reported: the ledger, W5-T4, "Isolation run on host A"). The owner decided on no code change for the 24-producer figure.
- The user guide asks consumers to commit every few hundred records or about once a second, not after each record (`a375b28`).

## 7. Known and held

- **Nothing of the W5 to W7 section is waiting.** 14 items are applied, W5-N5 in part (no provenance attestation is published), and 4 need no
  change by the owner's decision: A1d-C1 (no count of a range lost in a restore), A7-O2 (`quill-relayd` has no `version` verb; the `serving` line
  carries `version=`), W5-F1 (`tail -consumer` ends when the relay restarts) and W5-T2 (a key rotation counts against the per-address enrolment
  limit). W5-T3 is applied as a sentence in the guide: `min_free_bytes` is checked about once a minute (reported: the ledger).
- **The items held in earlier waves** are as [release-v0.2.0.md](release-v0.2.0.md), section 7, says.
- **The live tier was run at 3 edges only** on the code of this release (section 8). Its 8-edge run and the real hosts of wave W5 are recorded
  in `d171678` and earlier commits, so they predate 14 of the 16 shipped-code commits (verified: `git merge-base --is-ancestor`; the runs are
  reported in [passes/live-l3b-and-real-hosts.md](passes/live-l3b-and-real-hosts.md)), and they were not repeated.
- **Not run for this release:** the guide's enrol, append, read and commit cycle with the archived binaries (only their `version` was run),
  the linux/amd64 and darwin/amd64 binaries, and decision 19's scale.

## 8. Pre-flight and verification

| Gate | Result | Source |
|---|---|---|
| `hack/gate.sh` (gofmt, vet, build, `go test -race`, staticcheck, deadcode, the fuzz targets at 20 s, `go mod tidy`) | green on `da5e132`, macOS, in a fresh worktree | **verified** |
| CI on each pull request of this release | green (`ci`, `static`, `test` on macOS and Ubuntu, `fuzz`, `pr-issue-link`) | **verified**, `gh pr checks` |
| `hack/skew.sh v0.2.0 HEAD` | no divergence beyond the allow-list, at `1374b1b`, which holds every shipped-code change of this release (no non-test Go file changed after it) | **verified** |
| Live tier, 3 edges (`QUILL_RELAY_LIVE_NODES=3 go test -count=1 -v ./live/`) | 12 of 12 scenarios passed in 108 s on the tree of `da5e132`; no container left | **verified** |
| govulncheck `v1.9.0` | "No vulnerabilities found.", exit 0, on the tree of `da5e132` | **verified** |
| Release rehearsal, in a scratch clone with a local annotated tag `v0.3.0` on `8832037` (the commit before this one; it differs in this table only) | `build/quill-relay` exit 0: four archives, the SBOM, `THIRD-PARTY-NOTICES` and `SHA256SUMS`, which lists the other six and verifies with `shasum -c`; the darwin/arm64 archive holds the three binaries, `LICENSE`, `README.md`, `SECURITY.md` and `THIRD-PARTY-NOTICES`, its `LICENSE` and notices equal to the repository's; `quill-relay version` and `quill-ship version` print `v0.3.0` on macOS, and the linux/arm64 ones in `alpine:3.20`; the SBOM names quill `v0.2.1` and go1.27.4 | **verified** |
| The release build, in a clean clone on the tag (`05f1f3d`) | `build/quill-relay` exit 0; the seven files of `build/install/` are the release's assets | **verified** |
| The published release, after the tag | "quill-relay v0.3.0", latest, not a draft or a prerelease, seven assets; a fresh download of every asset verifies with `shasum -a 256 -c SHA256SUMS`, and the SHA-256 digest GitHub records for each of the other six assets equals its line in `SHA256SUMS` | **verified**, `gh release download` and `gh release view --json assets` |
| The module proxy, from a clean environment | `go list -m github.com/netstar-labs/quill-relay@v0.3.0` resolves to `05f1f3d`; `go install …/cmd/quill-relay@v0.3.0` builds, and its `quill-relay version` prints `dev` (only `build/quill-relay` stamps the version, as at `v0.2.0`; the archives are the versioned binaries) | **verified** |

## 9. Build, tag and publish

As for `v0.2.0` (its section 9): the build is `build/quill-relay`, which refuses a dirty tree and any `HEAD` that is not exactly an annotated
`v0.y.z` tag, and writes four archives (linux and darwin, amd64 and arm64), `SHA256SUMS`, the SBOM and `THIRD-PARTY-NOTICES` into
`build/install/`. All the commands below were run on 2026-12-05; their results are in section 8.

```
GOWORK=off hack/gate.sh
GOWORK=off go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
git tag -a v0.3.0 -F <tag message>                  # on main, at the merge of this file
build/quill-relay                                   # in a clean clone on the tag
git push origin v0.3.0
gh release create v0.3.0 --latest --title "quill-relay v0.3.0" --notes-file <notes> build/install/*
GOWORK=off go install github.com/netstar-labs/quill-relay/cmd/quill-relayd@v0.3.0     # from a clean environment
```

- **Rollback:** a pushed `v*` tag is immutable (the `immutable-version-tags` ruleset). A bad release is withdrawn with
  `gh release delete v0.3.0` and fixed by a `v0.3.1`, whose `go.mod` can `retract v0.3.0`.
