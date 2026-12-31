# Stack

Dependency decisions. Before adding one, record its reason and operational cost
here. Exact versions live in [go.mod](../../go.mod) and the lockfiles of the
[console](../../web/console/package.json) and [site](../../site/package.json).
Tool versions live in `.node-version` and the workflows. Do not duplicate
versions or keep a task status table in this file.

## Decided

| Area | Choice | Reason |
|---|---|---|
| Core | Go; minimum declared in go.mod | Networking, TLS, concurrency and single-binary distribution |
| HTTP and proxy | stdlib net/http, crypto/tls, httputil.ReverseProxy | No additional HTTP framework |
| Public certificates | x/crypto/acme/autocert and an in-house DNS-01 manager on x/crypto/acme | Reuse the protocol; keep storage and renewal bounded |
| DNS-01: Cloudflare | Cloudflare API with net/http | Default adapter; no new modules |
| DNS-01: `builtin` | Minimal in-house authoritative DNS server (`internal/acmedns`) on `golang.org/x/net/dns/dnsmessage` and `net`; reuses `internal/ratelimit` | Issuance without a third-party account or API (acme-dns pattern inside the same process). No new modules. The wire format is checked against `dig` in a test that is skipped when `dig` is not installed |
| DNS-01: Hetzner | Hetzner Cloud DNS API (RRSets, `add_records`/`remove_records` by name and type, Actions) with net/http | Second managed provider, no new modules. Schema taken from the official OpenAPI spec; **the TXT quoting is not stated in it**, and it is isolated in `hetznerTXTValue` until tested against a real zone |
| DNS-01: RFC 2136 | Dynamic UPDATE signed with TSIG (RFC 8945) over TCP; `golang.org/x/net/dns/dnsmessage` and `crypto/hmac` | Independence from the DNS provider (BIND, PowerDNS, Knot). `x/net` was already an indirect dependency in go.mod and becomes direct: **zero new modules**. The in-house TSIG is checked against BIND's `nsupdate` in a test that is skipped when it is not installed; SHA-2 algorithms only |
| Shared product helpers | Private stdlib-only Go module `github.com/octaviosantacruz/productkit`, pinned to an exact version in `go.mod`; local development uses an ignored `go.work` joining the sibling checkout, clean/offline builds use a private module proxy or pinned checksum | Shared identity-assertion contract and verifier used by Ozal, Custodia and other products; no runtime service or third-party dependency |
| OIDC client | coreos/go-oidc and x/oauth2 | Issuer verification, tokens and flow; reused for CI |
| JOSE | go-jose/v4 | Signatures and JWTs with an existing library |
| Passkeys | go-webauthn/webauthn | Do not implement WebAuthn or its primitives from scratch |
| Persistence | modernc.org/sqlite, explicit SQL and embedded migrations | Local state without an external service or cgo |
| Tunnels | hashicorp/yamux over mTLS | Reused multiplexing; identity and permissions are Ozal's own |
| Configuration | Strict JSON, `file:`/`env:` secret references | Validation and persistence without resolving secrets to disk |
| Console | React, TypeScript, Vite, Tailwind and Radix primitives (shadcn/ui pattern) | Static React SPA embedded in the binary; Node is only needed at build time. |
| Public site | Static Astro, Tailwind and an optional Go/WASM engine | Accessible content without a Node server |
| Typography | Self-hosted Geist Sans/Mono, OFL | Local assets and a CSP without font providers |
| Country flags | Radian UI flags 1.1.0 SVGs (MIT), imported for the 232 two-letter country codes by `scripts/flags/import.mjs`; not committed, embedded only when present at build time | Served by the login host itself: no CDN and no change to the page's CSP. A build without them shows the country code |
| IP to country | An operator-supplied table such as DB-IP Lite (CC BY 4.0), read by `internal/ipcountry` with the standard library | Optional and offline: no lookup service, no address leaves the host |
| CLI | Standard `flag`; separate `ozalctl` for SSH operation | Installation and automation; routine work from the console |
| Telegram / GitHub App | net/http adapters | Optional, referenced locally, minimal permissions |
| Audit | JSONL, SHA-256 and Ed25519 checkpoints | Local contract with explicit evidence limits |
| Tests | Native testing, httptest, race and fuzz | Regressions in decisions, adapters and boundaries |
| Release | GoReleaser, SHA-256 and SBOM with syft | Build tools; not runtime dependencies |

The console source is `web/console`; `scripts/build-console.sh` builds it into
`internal/admin/console`, which the Go binary embeds with `embed.FS`. Commit the
built output with its source. Vite generates external scripts compatible with
the project's CSP. The
administrative token lives in the tab's memory; after a reload, the edge returns
it from an `HttpOnly` cookie limited to its resume endpoint. No SSR or
meta-framework is needed: the console is a static SPA behind the admin listener.

The console is a static SPA embedded in the Go binary; Node is not a runtime
dependency. Keep the sign-in entry small and load the console after
authentication. Bundle limits and behavior parity are in the [console frontend
contract](console-react-migration.md); the CSP contract is in
[engineering](../engineering.md#console-asset-and-csp-contract).

The Linux CI and release jobs prepare dependencies with lockfiles and a pinned
Node version, and use `OZAL_REQUIRE_FRONTEND=1` to fail when frontend checks
are skipped. Check the job result in CI when validating a release.

<a id="public-origin-certificate-contract"></a>

## Public certificate contract

The composition root connects `GetCertificate` to the listener. The ACME account
is separate per directory and environment. Complete cert/key generations are
validated and persisted before activation. There is one writer; renewal is
serial with timeouts and backoff; cleanup removes only our own TXT records by
ID and recovers its state. A valid certificate is kept if renewal fails; without
one, TLS fails closed.

A wildcard covers one label level; the apex needs an additional name. The
manager accepts the bounded set of names supported by the configuration. Do not
turn it into an arbitrary platform without a new decision. Details are in the
[engineering guide](../engineering.md#certificates). CertMagic remains an
alternative if maintaining the in-house manager costs more than it saves; it is
not a current dependency.

## Private renewal

The renewal service uses Go crypto/x509 and Ed25519, SSH coordination and a
systemd timer. Keys are per host, CSRs are public, and rollback respects
revocation. It needs no Python or OpenSSL at runtime. The CA and its rollover
are separate from the leaf certificates. See the
[contract](../engineering.md#tunnels).

## Decide when there is a need

Prefer the standard library, explicit SQL and cgo-free dependencies. The edge's
access path must not depend on a mandatory hosted database. Add a dependency
only for an approved product requirement, and document its security and
operational costs here before adopting it.
