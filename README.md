# quill-relay

A network overlay for [quill](https://github.com/netstar-labs/quill): **remote fan-in** of records from many
producers into quill logs on one host, and **remote reading** of those logs, with named consumers, by processes
on other hosts. The relay host's logs stay ordinary quill logs. One relay, no replication, no consumer groups.

> **Status: v0.3.0.** All seven phases of the
> [build prompt](docs/design/build-prompt.md) are done and every gate is green. The code has had two earlier adversarial audits and the stage 2
> pre-release audit (the records are in [docs/audits/](docs/audits/README.md), and the owner's answer to each item it held in
> [docs/audits/decisions/](docs/audits/decisions/README.md)). `v0.2.0` was the first release meant for publication; `v0.3.0` adds the fixes
> from waves W5 to W7 of that audit, which ran after `v0.2.0`, and one method. What changed, what has and has not been run, and the steps for
> upgrading or going back are in the release notes of [v0.3.0](docs/audits/release-v0.3.0.md) and [v0.2.0](docs/audits/release-v0.2.0.md). Licence: Apache-2.0 ([LICENSE](LICENSE), with
> [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES)); security reports: [SECURITY.md](SECURITY.md); contributing: [CONTRIBUTING.md](CONTRIBUTING.md).
> The benchmark figures are from the build machine;
> the run on a relay's own host (two Linux hosts) is recorded beside them, in the Linux section of the
> [benchmark baselines](docs/audits/reference/benchmark-baselines.md) (decision 82).

```
   producer ── client.Producer ──┐                                    ┌── client.Reader / Consumer ── consumer
   (no local log; one stream)    │   TLS 1.3, pinned keys             │   (read, follow, commit under a lease)
                                 ▼                                    │
   edge quill log ── ship ────► relay (server) ───────────────────────┘
   (stream = edge log ID)        │  per stream: skip what is at or below the high-water mark,
                                 │  append the rest in an envelope, acknowledge after Sync
                                 ▼
                    <root>/<topic>/        one ordinary quill log per declared topic
                    <root>/.relay/         stream checkpoints and key bindings (never inside a log)
                                 ▲
                                 │  quill.OpenReader + envelope.Decode
                    a process on the relay host
```

## Release archives

A release archive holds the three commands (`quill-relayd`, `quill-ship`, `quill-relay`), this README, `LICENSE`,
`SECURITY.md` and `THIRD-PARTY-NOTICES`; it does not hold the documents. The links below are relative to a checkout:
from an archive, read the documents in the repository at the same tag, at
`https://github.com/netstar-labs/quill-relay/tree/<tag>/docs` (for example, `.../tree/v0.3.0/docs`). To verify a
download, put it in one directory with the `SHA256SUMS` file of the same release and run
`shasum -a 256 -c SHA256SUMS --ignore-missing`; it prints `OK` for each listed file present. `quill-relay version` and
`quill-ship version` print the release; `quill-relayd` has no `version` verb, its version is the `version=` attribute
of the `serving` line it logs at start.

## Documents

- **Design** (read first): [scope](docs/design/scope.md) (what is built and the guarantees),
  [review](docs/design/review.md) (what an earlier relay taught), [decisions](docs/design/decisions.md) (every
  choice, with its reason and status), [authentication options](docs/design/auth-options.md), and the
  [build prompt](docs/design/build-prompt.md) (how the build runs, phase by phase).
- **Protocol**: [docs/protocol.md](docs/protocol.md), the normative wire and file formats, frozen by golden tests.
- **Start here**: [introduction](docs/introduction.md), ten minutes to a record sent and read back;
  [executive summary](docs/executive-summary.md).
- **Operations**: [user guide](docs/userguide.md); the generated [command reference](docs/reference.md).
- **Deep dive**: [architecture](docs/architecture.md); [examples](examples/README.md).
- **Audits**: [test ledger](docs/audits/reference/test-ledger.md) (which test can falsify which guarantee),
  [what the tests cannot show and why](docs/audits/reference/untestable-without-x.md),
  [benchmark baselines](docs/audits/reference/benchmark-baselines.md),
  [live topology runs](docs/audits/passes/live-integration.md), and
  [where TLS verification is replaced, and by what](docs/audits/reference/tls-exceptions.md).

## Layout

There is no root package. The import paths are `github.com/netstar-labs/quill-relay/server`, `/client`,
`/envelope` and `/ship`.

| Path | Purpose | Phase |
|---|---|---|
| `envelope/` | The envelope around every stored record: encode and decode, exported for local readers | 1 |
| `internal/wire/` | Append request, ack, record frames, error body, checkpoint file; golden fixtures | 1 |
| `internal/codec/` | What the encodings share: canonical varints, a bounds-checked reader, the name rule | 1 |
| `internal/keys/` | Keys and how they are named, the key file, the enrolment token, the relay's key bindings | 6 |
| `internal/keystest/` | Real keys for this module's tests, and the buffer and the poll they share; its test relay checks a client certificate as the real one does but leaves session tickets on | 6 |
| `internal/config/` | The daemon's configuration file, each field declared with its documentation | 7 |
| `internal/streams/` | The stream table: high-water marks, gaps, eviction, checkpoint, rebuild by scan | 2 |
| `server/` | The relay: topic registry, ingest, reads, leases; `Keys` and `Rules`, which say who a client is and what it may do | 2–4, 6 |
| `client/` | `Dial`, `Producer`, `Reader`, `Consumer`, `Stream`; `Enrol` and `Rotate` | 3–6 |
| `ship/` | The shipper library: one edge quill log delivered to a relay | 5 |
| `cmd/quill-ship/` | The shipper command | 5 |
| `cmd/quill-relayd/` | The daemon | 7 |
| `cmd/quill-relay/` | The client's and operator's tool: append, read, tail, consumers, keys and enrolment | 6–7 |
| `examples/` | A producer, a consumer and a local reader | 7 |
| `live/` | The container topology tier, opt-in | 7 |
| `hack/gate.sh` | The commit gate; `hack/fuzz.sh` runs every fuzz target; `hack/skew.sh` checks two refs against each other (`hack/skewprobe/` is its helper) | — |
| `build/quill-relay` | The release build: archives, checksums and an SBOM | 7 |

## Building and checking

Go 1.27 (the toolchain line in `go.mod`). The only dependency is quill, at a pinned tag.

```sh
GOWORK=off go build ./...
hack/gate.sh            # gofmt, vet, build, test -race, staticcheck, deadcode, fuzz, tidy
build/quill-relay --dev # the three commands for four platforms, with checksums and an SBOM
hack/skew.sh v0.1.0 HEAD # two refs against each other: clients, relays, shippers, upgrades, kills
```

`hack/skew.sh REFA REFB` builds the three commands of each ref in a temporary directory, runs both directions of
every experiment it has (`-list` names them, `-only` picks some) with only those binaries and the helper
`hack/skewprobe`, and exits 1 with the evidence on any difference it cannot explain. That includes every JSON
control body the relay answers with, compared member by member (names and values, the clock and secrets masked),
the acknowledgement bytes, the checkpoint a relay writes and the envelope a record is stored in. The differences that
were decided on purpose (decisions 83 to 94 and the answered entries of `docs/audits/decisions/stage2-owner-decisions.md`)
are a list in the script, each tied to the commit that introduced it, so a ref is allowed a difference only if it
has that commit and shows exactly the new form; the run prints what it allowed. It takes a few minutes, uses ports
it finds by listening on port 0, and removes what it made. It is not part of the gate.
