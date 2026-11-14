# quill-relay

A network overlay for [quill](https://github.com/netstar-labs/quill): **remote fan-in** of records from many
producers into quill logs on one host, and **remote reading** of those logs, with named consumers, by processes
on other hosts. The relay host's logs stay ordinary quill logs. One relay, no replication, no consumer groups.

> **Status: phase 6 of 7.** The formats are frozen. The relay takes appends and serves reads and named
> consumers over TLS 1.3, with every limit of the design; the client library has a `Producer`, a `Reader` and a
> `Consumer`; the shipper delivers an edge quill log, detects a rewound log and stops until an explicit
> reset; and each end knows the other by its key: clients enrol with a one-time token, and an access file says
> what each may do. **There is no daemon yet**: `quill-relayd`, the rest of the operator CLI and the user
> guide are phase 7. The build runs in seven phases ([build prompt](docs/design/build-prompt.md)), and the
> layout table says which phase delivers what.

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

## Documents

- **Design** (read first): [scope](docs/design/scope.md) (what is built and the guarantees),
  [review](docs/design/review.md) (what an earlier relay taught), [decisions](docs/design/decisions.md) (every
  choice, with its reason and status), [authentication options](docs/design/auth-options.md), and the
  [build prompt](docs/design/build-prompt.md) (how the build runs, phase by phase).
- **Protocol**: [docs/protocol.md](docs/protocol.md), the normative wire and file formats, frozen by golden tests.
- **Start here, deep dive, operations, examples**: the introduction, executive summary, architecture, user
  guide, command reference and examples are written in phase 7, against the software as built.
- **Audits**: [what the tests cannot show and why](docs/audits/untestable-without-x.md) and
  [where TLS verification is replaced, and by what](docs/audits/tls-exceptions.md); the test ledger, the
  benchmark baselines and the live-topology runs come in phase 7.

## Layout

There is no root package. The import paths are `github.com/netstar-labs/quill-relay/server`, `/client`,
`/envelope` and `/ship`.

| Path | Purpose | Phase |
|---|---|---|
| `envelope/` | The envelope around every stored record: encode and decode, exported for local readers | 1 |
| `internal/wire/` | Append request, ack, record frames, error body, checkpoint file; golden fixtures | 1 |
| `internal/codec/` | What the encodings share: canonical varints, a bounds-checked reader, the name rule | 1 |
| `internal/keys/` | Keys and how they are named, the key file, the enrolment token, the relay's key bindings | 6 |
| `internal/keystest/` | Real keys for this module's tests; nothing in it weakens a check | 6 |
| `internal/streams/` | The stream table: high-water marks, gaps, eviction, checkpoint, rebuild by scan | 2 |
| `server/` | The relay: topic registry, ingest, reads, leases; `Keys` and `Rules`, which say who a client is and what it may do | 2–4, 6 |
| `client/` | `Dial`, `Producer`, `Reader`, `Consumer`, `Stream`; `Enrol` and `Rotate` | 3–6 |
| `ship/` | The shipper library: one edge quill log delivered to a relay | 5 |
| `cmd/quill-ship/` | The shipper command | 5 |
| `cmd/quill-relayd/` | The daemon | 7 |
| `cmd/quill-relay/` | The operator CLI: keys and enrolment now, the rest in phase 7 | 6–7 |
| `live/` | The container topology tier, opt-in | 7 |
| `hack/gate.sh` | The commit gate; `hack/fuzz.sh` runs every fuzz target | — |

## Building and checking

Go 1.27 (the toolchain line in `go.mod`). The only dependency is quill, at a pinned tag.

```sh
GOWORK=off go build ./...
hack/gate.sh            # gofmt, vet, build, test -race, staticcheck, deadcode, fuzz, tidy
```
