# Architecture — Victorious Mesh

Describes the code **as it is** on `main` (`8036a19`, read 2026-12-12). Part of the
[Victorious Framework](https://victorious-framework.pages.dev) fleet.

## 1. Layout

```
libtailscale/            Go core, exported to Android through gomobile (one AAR)
  backend.go, tailscale.go, localapi.go, callbacks.go   upstream engine glue
  victorious.go          Victorious additions to the exported API
  upstreamproxy/         forced upstream proxy: HTTP CONNECT, HTTPS, SOCKS5, Tor, I2P (SAM v3),
                         staged tests, DNS guard, fail-closed gate
  meshproxy/             share this phone as a CONNECT/SOCKS5 exit on its mesh address only
  perapp/                per-app classification and policy (normal / exit node / proxy / direct)
  netpolicy/             single precedence order for routing, proxy and DNS decisions
  dnstools/              UDP/TCP/DoT/DoH lookups, cache, harness
  wgquick/               wg-quick .conf parser for WireGuard mode
  meshshare/             read-only, password-protected mesh file share
  leakcheck/             leak checker (settings / observed / verified evidence)
  routerctl/             OpenWrt ubus JSON-RPC client for the router dashboard (pinned TLS, read-only)
  netx/, ifaceparse/, ranges_calc/   helpers
android/                 Kotlin + Compose app (namespace and applicationId com.victorious.mesh)
  src/main/java/com/tailscale/ipn/
    ui/view, ui/viewModel, ui/model, ui/util, ui/theme   Compose screens and state
    fleet/               FleetBridgeService (Messenger), FleetProtocol, NodeStatus,
                         ConfigBackup, fleet theme receiver/client
    wireguard/ proxy/ routing/ dns/ killswitch/ autoconnect/ battery/ connlog/
    share/ wol/ router/ launch/ tiles/ mdm/   feature packages
  src/test/kotlin/       JVM unit tests (fleet, proxy, wireguard, tiles, ui util/notifier)
  keystore/              public debug keystore (release keys are CI secrets only)
integration/androidvmtest/   Android VM integration harness (Docker; not in CI)
scripts/                 build-aar.sh, license-header check, deeplink probe
docs/                    MANUAL.md (user guide), FLEET_BRIDGE.md, REFERENCE.md, design/
```

Counts at `8036a19`: about 246 Kotlin files under `android/src`, 42 of them tests.

## 2. Runtime structure

- One Android `VpnService` (upstream `IPNService`) carries the mesh **or** a WireGuard profile,
  never both. Android allows one VPN per app, and Mesh is the fleet's single VPN owner.
- The Go engine runs in-process through the AAR. Kotlin talks to it through the local API and
  callback interfaces in `libtailscale`.
- Routing decisions (exit node, per-app policy, upstream proxy, per-network DNS) are resolved by
  `libtailscale/netpolicy` so the order is deterministic and testable in plain Go.
- Optional listeners (mesh proxy, file share) bind to the mesh address only, never Wi-Fi or cellular.

## 3. Fleet bridge

- `fleet/FleetBridgeService.kt`: exported Messenger service, action
  `com.victorious.mesh.action.BRIDGE`. Caller identity is the Messenger sending UID, mapped to a
  package and checked against a package + certificate SHA-256 allowlist.
- `fleet/FleetProtocol.kt`: fleet envelope v1.1 (`protocol_major` 1, `protocol_minor` 1) plus the
  older `mesh.*` ops. Operations: `capabilities.get`, `mesh.status`, `mesh.up`, `mesh.down`,
  `mesh.ip.get`, `node.status.get`, `config.export`, `config.import`, `remote.command`,
  `macro.step`, `macro.run`. Full table and errors: `docs/FLEET_BRIDGE.md`.
- Gates, in order: caller pin → external-control switch (off by default) → op scope (Browser is
  read-only) → on-phone confirm for destructive ops.
- `NodeStatus.kt`: status-tray snapshot with no keys or IPs.
- `ConfigBackup.kt`: non-secret settings export/import; import needs an on-phone confirm and forces
  external control off.
- Fleet theme: read from VictorLaunch's provider when present; otherwise the built-in neon theme.

## 4. Build pipeline

`scripts/build-aar.sh` (gomobile, NDK 26.1) → `android/libs/libtailscale.aar` → Gradle
`assembleDebug`. CI (`android.yml`) runs pure-Go tests first, then the AAR, APK and JVM tests.
Version numbers come from git history, so shallow checkouts give wrong versions.

## 5. Decisions

- **Stay close to upstream.** Package names and engine structure are upstream's so upstream fixes
  can still be merged. Victorious code lives in separate packages.
- **Pure-Go first.** New network logic goes into a `libtailscale/<pkg>` sub-package with plain
  `go test` coverage, so it is tested without gomobile or a device.
- **Separate trust.** Mesh does not share a signing key with droidcommand-AI or the fleet release
  key; trust is a pin on this side.

## 6. Known gaps

- No device, emulator or real Headscale run has been recorded.
- `integration/androidvmtest` is not wired into CI.
- The latest published APK predates most features (see README).
- VictorLinux integration and phone Wi-Fi mesh are design-only (`docs/design/`).

---
_Victorious Framework · Victorious Mesh_
