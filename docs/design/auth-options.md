# quill-relay — authentication options and decision

*Status: **decided 2026-11-13**: **option 1, pinned-key mTLS, with enrolment by one-time token (method B)**
(decisions 18 and 27), built in phase 6. Phases 1–5 build against the `Authenticator` and `Authorizer` seams.
The comparison below is kept as the record of why, and as the starting point if option 3 or 4 is ever added.*

## What any choice must satisfy

- **Identity comes from the credential, never from the request body** (review.md). The principal string is
  what stream IDs, access rules and logs are keyed on.
- **Revocation takes effect without a restart** (decision 26); a credential problem never silently creates a new
  identity.
- **No enrolment oracle**: an unenrolled client cannot tell, from timing or alerts, whether a given identity is
  enrolled. This is tested with a positive control.
- **Standard library only.** Every option below can be built with `crypto/tls`, `crypto/x509` and
  `crypto/ed25519`, with no dependency (verified 2026-11-13 with `go doc` on go1.27.3: `tls.Config.VerifyPeerCertificate`,
  `SessionTicketsDisabled`, `RequireAndVerifyClientCert`, `x509.CreateCertificate`, `ParseRevocationList`,
  `Certificate.URIs` and `ed25519.Sign` all exist; `x509.Certificate.Verify` documents that it "doesn't do any
  revocation checking"; `crypto/tls` mentions PSK only for session resumption).
- **Authorisation is the same whatever the authentication.** An access file maps each principal to:
  - the topics it may append to;
  - the topics it may read;
  - the consumer names it may lease, by exact name or prefix, and whether it may set protection;
  - whether it may reset streams.

## The three options asked about

| | **1. Pinned-key mTLS** | **2. Private-CA mTLS** | **3. Server TLS + bearer tokens** |
|---|---|---|---|
| **How identity works** | Each client has an Ed25519 key, carried in a throwaway self-signed certificate (Go has no RFC 7250 raw public keys). The relay's access file maps key to principal. Clients pin the relay's key. | Clients hold x509 certificates issued by your CA. The relay verifies the chain; the principal comes from the certificate (a SAN or the subject). Clients verify the relay through the same CA. | Clients verify the relay's certificate (CA or pinned). Each request carries a high-entropy token; the relay stores only a hash of each token and maps it to a principal. |
| **Pros** | No CA to run. One line per client to enrol. Strong identity: the private key never leaves the client. The reference relay proved the pattern and its oracle and invariant tests in audit (review.md). Smallest moving parts for under ~100 clients. | Standard tooling (openssl, step, cfssl, cert-manager). Certificate expiry gives built-in rotation pressure. Fits an organisation that already runs a PKI. Clients verify the relay normally, with no custom verification code. | Easiest client: any HTTP library works, nothing to generate. **Survives TLS-terminating load balancers and proxies**, which mTLS does not. Rotation is just issuing a new token. Revocation is instant: delete the hash and reload. |
| **Cons** | The client must set `InsecureSkipVerify` and pin by hand: custom verification code that must be gated and audited. Membership must be checked after the handshake, or TLS alerts become an enrolment oracle. Session tickets must be disabled. Rotating the relay's key is an outage until every client has the new pin, unless two pins are allowed. No expiry. | You run a CA and its key's security. **Go does not check CRLs or OCSP for you**: revocation means loading a CRL yourself or keeping lifetimes short. The principal has to be parsed from certificate fields, a classic place for confusion bugs. Renewal automation is on you. | **A bearer token is the whole credential**: anything that logs headers, a debug proxy or a leaked shell history hands it over. It is replayable while valid. Identity is weaker than a private key, since the secret is shared with the server, mitigated by storing hashes. Needs a secure way to deliver tokens. |
| **Revocation and rotation** | Edit the access file and reload. Client keys rotate by enrolling the new key, then removing the old. | CRL reload or short lifetimes. Rotation by reissue. | Delete or add a hash and reload. |
| **Operational burden** | Low: one file. | Medium to high: a CA, issuance and renewal. | Low, plus token distribution. |
| **Build cost and risk here** | Medium: custom verification. The reference's lessons cover it. | Low to medium: standard verification plus CRL handling. | Low: the most familiar code, but constant-time comparison and log redaction are required. |
| **Best when** | One owner, under ~100 known machines, direct TLS reachability. | An existing PKI, or many teams enrolling clients. | Clients behind proxies or load balancers, short-lived or third-party clients. |

## Other options that exist

| | **4. Relay as its own CA (short-lived certificates)** | **5. Server TLS + signed requests** | **6. Network-layer identity (WireGuard, Tailscale, private VLAN)** | **7. SPIFFE / SPIRE workload identity** |
|---|---|---|---|---|
| **How it works** | A client enrols its long-term Ed25519 key once (option 1's enrolment). It then calls `/v1/certs/renew` to get an x509 certificate valid for hours, signed by the relay's own CA key, and connects with ordinary mTLS. | Each request carries a signature with the client's Ed25519 key over method, path, a body digest, a timestamp and a nonce (HTTP Message Signatures, RFC 9421, or a smaller house scheme). TLS protects only the channel. | The relay listens only on a private network interface. The tunnel authenticates the peer, and the relay maps peer IP to principal. | Workloads get x509-SVIDs from a SPIRE agent; the principal is the SPIFFE ID in the URI SAN; the relay trusts the SPIRE bundle. |
| **Pros** | Expiry without running a separate CA. Revocation is "stop renewing", within hours. Ordinary mTLS on the wire, with no `InsecureSkipVerify` on the relay side. | Private-key identity that **survives TLS-terminating proxies**. A per-request signature is not replayable outside its window. | Zero application auth code. Encrypts everything. Often already deployed. | Automated rotation and attestation. Industry standard for workload identity. |
| **Cons** | The most code of any option: an issuance endpoint and a renewal loop in the client. Depends on clocks. Compromise of the relay's CA key is total. | Canonicalisation and replay protection (a nonce cache, clock skew) are a classic bug source. The body must be buffered to hash it. | Identity is an IP address. Coarse access rules. **Trusts everything on the network.** Unsuitable alone. | A whole extra infrastructure to run. Overkill for one relay. |
| **Verdict** | A strong v0.2 upgrade path from option 1, if expiry matters. | Only if proxies are unavoidable **and** tokens are judged too weak. | Defence in depth beside 1–3, never instead of them. | Only if SPIRE is already in your estate. |

## Enrolment under option 1 (decision 27, accepted 2026-11-13: method B, with A as the fallback)

Under option 1 every client creates its own Ed25519 key, and the private key never leaves the client. Two facts
must then be bound: **the relay learns** "this public key is principal X", and **the client learns** "this is
the relay's public key", its pin. Producers, shippers and remote consumers enrol the same way; what each may do
is set by the access rules, not by the credential.

| Method | How it works | Pros | Cons | Verdict |
|---|---|---|---|---|
| **A. Manual** | `quill-relay keygen` writes the key (mode 0600) and prints the public key. The operator adds the binding and reloads, then hands the client the relay's pin. | No enrolment endpoint to attack. | Two error-prone copy steps per client. | Kept as the fallback. |
| **B. One-time enrolment token** | `quill-relay enrol issue -principal edge-07` prints a token carrying the relay address, **the relay's key** and a secret; it is single-use and short-lived (1 h default). The client runs `enrol <token>`: it creates its key and connects presenting it. It **verifies the relay against that key before sending anything**, then sends the secret. The relay binds **the key from the TLS handshake** to the principal and burns the token. | One string carries both facts in both directions, with proof the client holds its key. There is no first-use window an attacker can intercept. | It needs an endpoint reachable before enrolment; that endpoint must be rate-limited and must not become an oracle. | **Primary.** It is the pattern of `kubeadm join` (token plus CA-cert hash) and of Tailscale auth keys. |
| **C. Pending approval** (TOFU with a human gate) | An unknown key is refused, but its fingerprint is queued, and the operator approves it as a principal. | Nothing is handed out in advance. | Approving safely still needs an out-of-band fingerprint check. The queue is a table an attacker can fill. The client still needs the pin. | Not built. B covers the need. |
| **D. Client-side TOFU of the relay key** (`known_hosts` style) | The first connection saves whatever key the relay shows. | No pin to distribute. | **The first connection can be intercepted**, after which the attacker is trusted permanently. | Not built. B carries the pin. |
| **E. Relay-side TOFU** (auto-enrol unknown keys) | Any new key is accepted. | No setup at all. | Anyone who reaches the port becomes a principal. | Never. |

**Rules for method B:**
- **Tokens.**
  - The relay stores only a hash of each token and compares it in constant time.
  - Each token names its principal, its expiry and who issued it.
  - Redemption is atomic: one token yields one binding.
  - Expired and redeemed tokens are pruned.
- **The enrolment endpoint, `POST /v1/enrol`**, is the only route an unenrolled key can reach.
  - It accepts any well-formed Ed25519 client certificate during the handshake, as option 1 already does.
  - It is rate-limited per source address and globally.
  - It returns one uniform failure for a bad, expired or spent token, so it cannot reveal which principals or
    tokens exist.
  - Every attempt is logged, under a budget.
- **Storage.** The operator owns the access *rules* (decision 18). The relay owns the key *bindings*, which it
  writes (temp file, fsync, rename) to `<root>/.relay/bindings` (decision 24), so the two never write the same
  file. Revocation removes a binding through `quill-relay enrol revoke <principal|key>` and takes effect
  for every request that starts after it (a request already admitted is not cut: decision 66).
- **Keys on clients.** A key is created only by `keygen` or `enrol`. A missing or wrongly-moded key file is an
  error, never a new identity. The reference relay silently minted a new key when the path was mistyped
  (review.md).
- **Client key rotation is self-service.**
  - A client authenticated with its current key calls `POST /v1/keys/rotate`.
  - It proves possession of the new key in a second handshake.
  - The relay binds the new key to the same principal and retires the old one after a grace period (24 h
    default).
- **Relay key rotation.** Clients hold two pins, current and next. The next pin is announced on the
  authenticated channel, so rotating the relay's key is not an outage.
- **Residual risk.** A stolen, unredeemed token can be used by whoever redeems it first. Short lifetimes, single
  use, and logged redemption with the source address narrow this but do not remove it. Clients for which that is
  unacceptable use method A.

**Not available in the standard library** (so ruled out under the no-dependency rule): TLS with external
pre-shared keys (`crypto/tls` does not implement it), RFC 7250 raw public keys, and Noise-protocol transports.

## Decision (accepted 2026-11-13; it was the recommendation)

**Option 1 (pinned-key mTLS) for v0.1, with three changes from the reference:**
- **The access file is reloaded on `SIGHUP`**, so revocation needs no restart.
- **Clients accept two relay pins**, current and next, so rotating the relay's key is not a fleet-wide outage.
- **Enrolment by one-time token** (method B above, decision 27), with manual enrolment as the fallback.

Implement it behind the seams so that **option 3** can be added later as a second `Authenticator` for clients that
must sit behind a proxy, and **option 4** can replace manual key rotation, if needed. It fits the accepted scale
(decision 19) and one owner. **Revisit it if either changes**: many teams enrolling clients points to option 2,
and clients behind TLS-terminating proxies point to option 3.
