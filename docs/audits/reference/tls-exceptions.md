# quill-relay — TLS exceptions

*Every line of Go in this repository that sets `InsecureSkipVerify` must carry `tls-exception: #N` on the same
line, where N is an entry below. `hack/gate.sh` and CI fail on a line that does not. This file is the list
until the repository has an issue tracker; then each entry becomes an issue with the same number.*

| # | Where | What is turned off | What replaces it | Tests |
|---|---|---|---|---|
| 1 | `client/identity.go`, the client's `tls.Config`; `internal/keystest`, the same configuration for tests that must present a certificate the client library never would; `hack/skewprobe`, the helper of `hack/skew.sh`, which pins the relay by the key file's pins in the same way | Go's verification of the relay's certificate chain, host name and validity dates | **The relay is pinned by its key.** The relay's certificate is a wrapper for an Ed25519 key and no authority signed it, so there is no chain and no name to verify (decision 18; Go has no raw public keys). `VerifyPeerCertificate` requires exactly one certificate, carrying an Ed25519 key that is not of small order and that is one of the client's pins (at most two). TLS 1.3 then proves the relay holds that key, in `CertificateVerify`, before the client sends anything | `TestTheClientTLSConfigurationInvariants`, `TestTheClientRefusesAnImpostorShowingTheRelaysKey`, `TestTheClientRefusesPlaintext` (a relay with another key, and a web certificate), `TestATokenForAnotherRelayKeyIsNotSentToThisOne`, `TestTheRelayKeyRotatesWithTwoPins`, `TestKeysOfSmallOrderAreRefused` |

## What exception 1 does not cover

- **The relay's side has no exception.** The relay's configuration never sets `InsecureSkipVerify`. It asks
  for any client certificate (`RequireAnyClientCert`), checks its shape in the handshake, and decides who the
  key is afterwards, on every request (`TestTheTLSConfigurationInvariants`,
  `TestAForgedCertificateDoesNotRevealEnrolment`).
- **Expiry.** A pinned key has no validity period. A relay key is retired by rotating it (two pins), and a
  client key by rotation or revocation.
