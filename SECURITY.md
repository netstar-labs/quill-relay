# Security

quill-relay is a network service: one relay daemon accepts records from many producers over TLS 1.3
and writes them into [quill](https://github.com/netstar-labs/quill) logs on its own host, and lets
other processes read those logs. It also ships a client library, a shipper (`quill-ship`) and an
operator command (`quill-relay`).

## Reporting

Report a vulnerability privately, through the repository's Security tab: choose "Report a
vulnerability" (GitHub private vulnerability reporting), rather than opening a public issue. If that
option is not shown, the repository has not enabled it; open an issue that asks for a private contact
and says nothing about the problem itself. Expect an acknowledgement within a week.

Only the latest release is supported; versions are `v0.y.z`, and a fix ships as a new release.

## What the relay defends against

The threat model is [docs/audits/reference/threat-model.md](docs/audits/reference/threat-model.md): its assets, the
five adversaries, and the line of code that enforces each trust boundary. In short:

- **A peer with no enrolled key.** The relay speaks TLS 1.3 only and has no plaintext mode. Each end is
  an Ed25519 key inside a throwaway self-signed certificate; nothing in the certificate is trusted, and
  the key is pinned. Such a peer reaches only the enrolment route, where a token is single-use,
  expires (one hour by default), and is stored only as a hash.
- **An enrolled principal acting beyond its grants.** The principal of a record is taken from the
  authenticated key, never from the request body. The access file says which topics and operations each
  principal may use.
- **A hostile or impersonated relay.** A client pins the relay's key.
- **Record bytes crossing into output.** Payloads, stream ids and reset reasons are bounded and are
  not trusted when they reach the command-line printer, the relay's log, or the rebuild decoder.
- **Resource exhaustion.** Connections, requests in flight, leases, consumer names, enrolment attempts
  and body sizes are bounded, and a refusal is logged under a budget so that a stranger cannot fill the log.

## What it does not defend against

- **A process or user with access to the relay's files.** File modes (0600 files, 0700 directories) are
  the boundary for the key files, the bindings file, the checkpoints and the logs themselves.
- **A compromised relay host or operator.** The relay holds its private key and every record.
- **A reader seeing other principals' records.** Any principal that may read a topic sees every
  record in it with its attribution; isolation is between topics, not within one.
- **Encryption at rest.** Payloads are stored as given.
- **A request that was already admitted when a revocation arrived.** It is not cut; see
  row 66 of [docs/design/decisions.md](docs/design/decisions.md).
- **Network and shared filesystems** under the relay's root, where quill's locks and `fsync` may not
  mean what it assumes; see quill's own security notes.

Where the documents and this file differ, the code and [docs/protocol.md](docs/protocol.md) decide.
