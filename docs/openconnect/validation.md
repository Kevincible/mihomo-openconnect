# Validation and integration scope

The release gates are defined in [Validate](../../.github/workflows/validate.yml). They verify the actual outbound against a local ocserv 1.3.0 server; credentials and certificates are generated per fixture. The image's Debian base is pinned by digest and the ocserv package version is pinned. A company VPN is never used by CI.

| Gate | Evidence |
| --- | --- |
| Parsing and safe proxy serialization | `TestOpenConnectConfig`; constructor is lazy and accepts `dtls: false` without disabling application UDP. |
| Username/password and host authentication | Real ocserv exchanges, rejection of wrong credentials, interactive password handler, TOTP against liboath, separate working session after failed auth. |
| TLS certificate verification | Locally generated CA trusted explicitly; the same gateway rejected without that CA. |
| TCP, UDP, DNS | Multi-packet TCP echo, UDP echo and DNS response transmitted to private tunnel addresses. |
| DTLS and fallback | Assert negotiated DTLS in normal operation; exercise disabled DTLS and blocked UDP transport while application UDP still works over TLS. |
| Gateway proxy chain | Real HTTP CONNECT proxy in front of the VPN; all application transports traverse that VPN. |
| Cancellation and concurrency | Eight concurrent dials after a canceled dial, one shared stack, concurrent repeated Close. |
| Reconnect and configuration | Session restart with unchanged stack, container pause/resume, server restart, address and MTU replacement, old connection closure and new traffic. |
| MTU changes | DTLS echo latency, loss, cancellation and compressed traffic. IPv4/IPv6 TCP retransmission after a reduction, subsequent increase, concurrent close and stack replacement fallback. |
| Buffer and atomic operations | The UDP forwarder releases its cloned reference and delivers independent bytes. ARM64 race tests cover both CAS outcomes. |
| Data races | The dependency tests and integration suite run with `-race`. |
| Existing Mihomo functions | Adapter/group/provider, configuration/cycle detection, DNS, rules, OpenVPN, VLESS, Snell, JLS, ShadowTLS, TLSMirror and Hysteria regression suites on Linux/macOS. |
| Targets | CLI builds for Linux/macOS/Windows amd64 and arm64, plus build without gVisor. |
| Update/release guards | Git-history tests cover old tags, branch updates, tag promotion, rewritten history, input idempotency, incomplete platform sets and mixed-source artifacts. |

Local execution on macOS arm64 also exercises the actual adapter through loopback-published Docker ocserv. Tests are limited to the relevant functionality; UI automation is not run. Workflow logs are the authoritative evidence for each published version.

## Host work outside this repository

This repository delivers the generic outbound, complete versioned Go source and CLI releases. The original plan places company policy updates, keychain/interactive UI, system service management and whale-nio's C ABI/XCFramework packaging in their existing host components.

For whale-nio, pin the source tag in the `Vendor/mihomo-openconnect` submodule, prepare the dependencies in the build copy and use the generated module file with `with_gvisor`. Use the existing c-archive → XCFramework flow so Mihomo and sing-openconnect share one Go runtime. Manage the system Packet Tunnel MTU separately from the negotiated outbound VPN MTU.

Before deploying to a real company gateway or iOS, validate that environment's authentication, iOS arm64/simulator linking, company DNS/rules, ordinary proxies, sleep/wake, network transitions, resource release and peak extension memory. These checks require the host app and gateway; a CLI/ocserv result is not evidence that those environments have passed.

`OPENCONNECT,COMPANY` is validated for split include/exclude routes, split DNS matching, automatic DNS through the VPN, first-use configuration discovery, and route/DNS-only changes without replacing the IP stack. DNS regressions cover cache replacement, manual policy precedence, disabled rules, bootstrap resolver isolation and failure without public DNS fallback. The ocserv integration suite exercises the actual server-supplied configuration and DNS service on port 53, alongside the existing traffic and lifecycle cases.

The current library's normalized route API cannot prove every original route's provenance. The rule therefore ignores all default `/0` routes and imports only prefix-based split routes and split DNS domains. Search domains and `TunnelAllDNS` are not treated as split policy. Invalid updates preserve the last valid configuration. Keep explicit company rules for unsupported protocol/port restrictions and destinations not supplied by the gateway; this feature does not install OS routes.

CLI binary size and VPN stack memory vary with target and workload. The release manifests provide binary hashes and build inputs; iOS resource/performance claims require actual host measurements and are not inferred from CGO=0 or pure Go.
