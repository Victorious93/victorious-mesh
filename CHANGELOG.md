# Changelog

## Unreleased

### Proxy, Tor, I2P and DNS (Victorious)

- **Fix:** the Go core accepted the scheme `https` but treated it as plaintext HTTP, and the CONNECT dialer never started TLS (no shipped screen offered `https`, so this was reachable only through the core's own parser). `https` is now its own kind with certificate-verified TLS before any CONNECT or credential is sent; certificate failures stop the connection and are never retried in plaintext; there is no insecure option.
- **Hardened:** the per-app policy JSON mapped every non-HTTP proxy kind to SOCKS5; kinds are now passed through exactly so a new kind can never be silently reinterpreted.
- **Fix:** remote proxy ports accept 1–65535 (the 1024 floor remains only for locally bound listeners).
- Staged connection test (reachability, TLS, authentication, negotiation, forwarding); SOCKS5 and CONNECT errors carry their stage.
- Tor backend (external SOCKS service), I2P backend (SAM v3 streams, bounded long-lived session, optional explicit outproxy), v3 `.onion` validation, bounded virtual-address mapping for transparent flows, always-on `.onion`/`.i2p` DNS guard, UDP blocked and no direct fallback under Tor/I2P.
- DNS tools: ten record types, reverse lookups, UDP/TCP/DoT/DoH with verified TLS and strict bootstrap, explicit routes, TTL-aware positive/negative cache, compare, latency, DNSSEC claim reporting, local rules, opt-in bounded history.
- Per-network DNS now states plainly when it is paused by the forced proxy.
- Leak checker separates settings, observed and verified evidence; missing measurement is inconclusive, never passed.
- Deterministic policy precedence (`libtailscale/netpolicy`).
- No new fleet operations; fleet authentication, scopes and confirmations are unchanged.
- No new third-party dependencies (Go standard library `crypto/sha3`; `golang.org/x/net/dns/dnsmessage` was already in `x/net`).

### Added
- Router VPN on/off for launchers: static shortcuts `router_vpn_on` /
  `router_vpn_off` and an exported `RouterVpnActivity` for the actions
  `com.victorious.mesh.action.ROUTER_VPN_ON` / `ROUTER_VPN_OFF` (no
  permission). They switch the VPN interface the owner picked in Router
  dashboard → Controls, always after Mesh's own confirm dialog naming the
  router and interface, with the same delay and overlay protection as the
  mesh shortcuts. Runtime only. **[not device-verified]**
- Router dashboard, phase 2: **Controls** on each saved router show its VPN
  interfaces, Wi-Fi radios and firewall (zones and port forwards,
  read-only). VPN interfaces (VPN protocols only) can be brought up or down
  at runtime; Wi-Fi radios can be turned on or off. Every change is planned
  against the router, shown in plain words, and applied only after a tap.
  Radio changes use rpcd's apply with automatic rollback (60 s); Mesh
  confirms only after it reads the router again, otherwise the router
  restores the old settings by itself. Wi-Fi keys are never read. No new
  permissions. **[not device-verified]**
- Router dashboard, phase 1 (read-only): Settings → Router dashboard saves
  OpenWrt routers and reads model, firmware, uptime, load, memory and
  interfaces over the router's ubus JSON-RPC interface (uhttpd + rpcd, as
  LuCI uses). Home-network, mesh and `fd..` IP literals only; HTTPS needs a
  SHA-256 certificate fingerprint the owner confirms (read without sending
  anything), a mismatch stops before any request; plain HTTP is allowed with
  a warning and never used as a fallback. No redirects, no system proxy.
  Passwords stay in encrypted storage and are never logged, exported or
  backed up. Nothing changes on the router and nothing runs in the
  background. New Go package `libtailscale/routerctl` with `go test`
  coverage against a fake ubus server. No new permissions.
  **[not device-verified]**
- Launcher controls for VictorLaunch: static shortcuts `mesh_connect` /
  `mesh_disconnect` and an exported `MeshControlActivity` for the actions
  `com.victorious.mesh.action.MESH_CONNECT` / `MESH_DISCONNECT` (no
  permission needed). It always shows Mesh's own confirm dialog, never
  toggles silently, uses the normal VPN permission flow, and does not
  change the protected IPNReceiver. **[not device-verified]**
- Mesh file share (**off by default**): Settings → Mesh file share puts
  files you add on a read-only, password-protected web page bound to this
  phone's mesh IP only (never Wi-Fi/cellular). No uploads, no folders, no
  hidden files, 2 GB cap; the password is generated and stored encrypted.
  You can open a peer's share in the browser. **[not device-verified]**
- Remote shell shortcut: Settings → Remote shell saves mesh devices
  (user, port, client) and opens an SSH session in an app that handles
  `ssh://` links, copies the command and opens Termux, or just copies it.
  No passwords are stored; user and host are validated against injection.
  **[not device-verified]**
- Wake-on-LAN: Settings → Wake-on-LAN saves devices (MAC, address, port)
  and sends magic packets on this Wi-Fi (LAN addresses only, refused
  while the kill switch is holding traffic), over the mesh to a subnet-routed
  LAN, or copies a `wakeonlan` command for a mesh device on that LAN.
  **[not device-verified]**
- Per-network DNS (**off by default**): Settings → Per-network DNS picks
  the mesh resolver's upstream DNS servers by Wi-Fi name, any Wi-Fi, or
  mobile data. Pauses itself while the forced proxy is on; adds no route
  or bypass. Location permission is asked only for named Wi-Fi rules.
  **[not device-verified]**
- Connection log (**off by default**): Settings → Connection log keeps a
  local, size-capped (500 entries / 64 KB) list of connects, drops, exit
  node and forced-proxy changes, and kill switch events. No IP addresses;
  never part of a backup. **[not device-verified]**
- Battery saver (**off by default**): Settings → Battery saver slows the
  app's background checks (proxy address re-check 3 → 15 min, Mesh Drop
  list 5 → 30 s, theme retries ×4) on low battery, screen off, or Android
  Battery Saver. Never changes the kill switch, fail-closed, or per-app
  blocking. **[not device-verified]**
- Per-app exit node and proxy choice (**off by default**): in
  Settings → Per-app routing, each app can use the normal route, the
  phone's exit node, its own saved proxy, or Direct. The owning app of each
  new connection is found with `getConnectionOwnerUid` (Android 10+) and the
  flow is sent to the mesh engine, its proxy (SOCKS5 / HTTP CONNECT), a
  direct relay, or dropped. "Block an app if its path is down" is on by
  default. Saved proxies are stored encrypted and never backed up. Only one
  exit node per phone can be used at a time; an app that picks a different
  one is blocked (or uses the normal route when blocking is off).
  **[not device-verified]**

### Security
- `IPNReceiver` (`CONNECT_VPN` / `DISCONNECT_VPN` / `USE_EXIT_NODE`) now
  requires the signature permission
  `com.victorious.mesh.permission.CONTROL_VPN`. Other apps (including
  Tasker) can no longer stop the VPN or change the exit node.
- An external disconnect (IPNReceiver → `StopVPNWorker`) is refused while
  the kill switch is on and armed, so it can never disarm the kill switch.
- Debug signing certificates (droidcommand-AI debug, Victorious Browser
  debug, VictorLaunch debug) are trusted only when `BuildConfig.DEBUG`.
  Release builds trust only the droidcommand-AI release cert for
  `ai.droidcommand.app`; the release theme falls back to built-in.
  **[not device-verified]**

### Fixed
- Forced proxy: the mesh resolver's own outside DNS lookups (DNS over TCP,
  DNS over TLS, and DNS over HTTPS to well-known public resolvers) went
  directly on Wi-Fi/cellular even with Force all traffic on. They now go
  through the proxy and are blocked if it is down. Nothing changes with
  the forced proxy off. **[not device-verified]**
- Fleet theme: provider queries run on a background thread and are debounced; observer registration failures fall back to the built-in theme and retry (capped).
- Leak checker: the HTTP connection is always closed, the "checking" state is always cleared, and only https sighting URLs are used.
- Backup import: forbidden mesh-IP keys are checked on parsed JSON keys (catches escaped/nested keys; no false positives on values).
- Kill switch: the blocking VPN is no longer dropped while a reconnect is starting; it is removed only when the real tunnel is up (mesh or WireGuard).
- Kill switch: restart after the service dies no longer races a stale "user stopping" flag; it reads the saved armed state once and restarts through WorkManager.
- Force all traffic: **Fail closed is now on by default** (existing installs without an explicit choice get it on, and turning forcing on re-enables it). A red warning shows when it is off.
- Force all traffic: a proxy socket that cannot be protected from the VPN is now refused instead of used; the VPN service handle is read under a lock.
- Force all traffic: a proxy hostname is re-resolved periodically and after proxy failures, and routes are rebuilt when its address changes.
- Force all traffic: IPv6 UDP is refused once IPv6 is known to be blocked; the IPv6 status text says "not tested yet" instead of implying traffic might leak.

### Changed
- Gradle `namespace` is `com.victorious.mesh` (`R` / `BuildConfig`). Kotlin
  sources stay `com.tailscale.ipn` (gomobile `libtailscale` + upstream-merge
  deferral; documented in README and MANUAL troubleshooting).
  `applicationId` remains `com.victorious.mesh` for debug and release.
- Versioning is inherited from upstream Tailscale (`mkversion` /
  `tailscale.version`) — an allowed fork exception, documented in README.
- `node.status.get` canonical path is a standalone `BridgeRequest` with v1.1
  envelope fields in `parameters` (auth / replay / expiry; no confirmation
  gating). `remote.command` `actionRef` is a compatible alias. Unknown param
  keys are ignored; only a malformed `args.nodeId` is `invalid_parameters`.

### Added
- **Fleet theme (FLEET_THEME schemaVersion 1).** Reads
  `content://com.victorious.launch.theme/current` on start, observes it,
  and listens for `com.victorious.launch.action.FLEET_THEME_CHANGED`.
  Applies `palette.*` live in Compose. Authenticates VictorLaunch by
  package + cert pin (not the signature permission). SecurityException,
  unpinned provider, or any `schemaVersion` other than 1 falls back to
  the built-in neon theme. Never writes the provider. No new fleet ops.
  **[not device-verified]**
- **Mesh speed / health (Settings → Mesh speed / health).** On-demand
  snapshot of mesh grade, path mix (direct vs relay), lifetime
  engine transfer, backend warnings, and one disco ping to the first
  online IPv4 peer. Not an internet speed test. WireGuard mode
  reports mesh down. No new fleet ops. **[not device-verified]**
- **Tiles & widget (Settings → Tiles & widget).** Off by default.
  Extra Quick Settings tiles (kill switch, mesh-proxy share, status)
  and a home-screen status widget. The original VPN toggle tile is
  unchanged. Components stay disabled until the switch is on. No new
  fleet ops. **[not device-verified]**
- **Forced-proxy DNS and IPv6 (Settings → Proxy).** When Force all
  traffic is on, public DNS goes through the proxy (SOCKS5 UDP
  ASSOCIATE, else DNS over TCP). Mesh / MagicDNS stays on the mesh.
  DNS is fail-closed if the proxy is down. IPv6 is sent through the
  proxy when the upstream supports it; otherwise IPv6 is blocked and
  is never leaked on the underlay. Live DNS and IPv6 status is shown
  on the Proxy screen. Off by default. No new fleet ops.
  **[not device-verified]**
- **VictorGPS stub (Settings → VictorGPS stub).** Off by default. Local
  room profile (lat/lng + optional target-app package). Does not mock
  GPS and is not added to the fleet allowlist. Debug cert recorded
  from victorgps PR #1. No new fleet ops. **[not device-verified]**
- **Leak checker (Settings → Leak checker).** Off by default (on-demand
  only). Reports VPN up/down, kill switch, Direct apps, mesh DNS, and
  a public IP from the per-app endpoint. Cannot test other apps,
  WebRTC/STUN, or pre-VPN sockets. No new fleet ops.
  **[not device-verified]**
- **Auto-connect (Settings → Auto-connect).** Off by default. Starts
  the last mesh or WireGuard tunnel on app open and after boot when
  VPN permission is already granted. Android 12+ may block boot
  starts; Always-on VPN is documented as stronger. No new fleet ops.
  **[not device-verified]**
- **Kill switch (Settings → Kill switch).** Off by default. When the
  mesh or WireGuard is started, an unexpected drop holds a blocking
  VPN and reconnects. Explicit disconnect (main switch / tile) leaves.
  Android Always-on + “Block connections without VPN” is documented as
  stronger. No new fleet ops. **[not device-verified]**
- **Forced full-traffic upstream proxy (Settings → Proxy).** Off by
  default. TUN-to-SOCKS5/HTTP-CONNECT in libtailscale sends app TCP
  (and SOCKS5 UDP ASSOCIATE) through the chosen proxy with credentials.
  Fail-closed blocks those flows if the proxy drops. Mesh IPs stay on
  the mesh; the proxy host is excluded to prevent a routing loop.
  Public DNS and IPv6 are handled by the forced-proxy DNS/IPv6 path
  (see above). No new fleet ops. **[not device-verified]**
- **Per-app routing (Settings → Per-app routing).** Direct bypass via
  `addDisallowedApplication`. Exit node and upstream proxy choices are
  saved but cannot be applied per app on one VpnService (device-wide
  only). On-demand public IP/country check from a configurable endpoint
  (this app's path). No per-app traffic counters. No GPS spoofing. No
  new fleet ops. **[not device-verified]**
- **Proxy (Settings → Proxy).** Off by default. Share this phone as a
  mesh-bound SOCKS5 + HTTP CONNECT listener (userspace proxies in
  libtailscale; bind only this node's mesh IPv4, never 0.0.0.0 / Wi-Fi /
  cellular; optional EncryptedSharedPreferences auth; configurable port;
  persistent notification). Advisory HTTP *upstream* via
  `VpnService.Builder.setHttpProxy` (API 29+; apps may ignore it; no
  credential field). SOCKS5 upstream is saved only. Cannot promise no leak.
  No new fleet operations. **[not device-verified]**
- Per-caller fleet allowlist scope. Victorious Browser
  (`com.victorious.browser`, debug cert pinned; release TBD) may call only
  `mesh.status` and `mesh.ip` / `mesh.ip.get`. All other ops, including
  `node.status.get`, `config.*`, `mesh.up`/`mesh.down`, and every remote
  envelope `op`, return `unauthorized` / `unauthorized_caller`.
  droidcommand-AI stays full-access. Mesh IPs are never logged and must
  never appear in config backups (`FleetRedaction`).
- Fleet `config.export` / `config.import` (UNIFIED_BACKUP, droidcommand-AI
  #236): standalone `BridgeRequest` ops (not `remote.command` actionRefs)
  with v1.1 envelope fields in `parameters`. Advertised on `capabilities.get`
  as `remoteAllowed: false`. Export returns one `UnifiedBackupEntry` for
  `com.victorious.mesh` (control URL, tunnel mode, non-secret prefs, WireGuard
  profile metadata). Secret names refuse with `invalid_parameters`. Import
  supports `dryRun` and `conflictPolicy` skip / overwrite / merge-by-id;
  non-dryRun needs on-phone Approve/Deny; never enables external control.
- Fleet `node.status.get` (STATUS-TRAY): `NodeStatusSnapshot` with mesh / vpn /
  node_health. Advertised on `capabilities.get`. Same v1.1 envelope auth,
  replay, and expiry as remote control. Down services still answer `ok` with
  `state: down`. WireGuard mode reports mesh down and vpn up.
- **WireGuard tunnel mode.** Import a wg-quick `.conf` (file, paste or QR image), manage
  profiles (rename/delete), and connect a standard WireGuard tunnel instead of the mesh.
  Mesh and WireGuard are mutually exclusive on the app's single VpnService. Configs and
  keys are stored encrypted (EncryptedSharedPreferences / Android Keystore).
  Full-tunnel configs without DNS get a public resolver; endpoint IPs are excluded
  from the VPN routes on Android 13+.
- Fleet bridge: `mesh.status` / `mesh.ip.get` report the mesh down while WireGuard mode
  is active, and `mesh.up` is refused in that state. No new operations.
- Fleet bridge remote-control envelope v1.1 (`BRIDGE_PROTOCOL_MAJOR=1`, `MINOR=1`):
  `capabilities.get`, `remote.command`, `macro.step`, `macro.run` on the existing
  Messenger transport. Replay/expiry/nonce cache, destructive `mesh.down` confirmation
  on the phone, and `trigger.*` never authorizes. Legacy `mesh.*` ops stay compatible.
- Fleet envelope v1.1 follow-up (ratified): expiry is `now > timestampMs+ttlMs` or
  future skew `timestampMs > now+120s` only (full 300s TTL is usable). `targetNodeRef`
  blank/malformed → `invalid_parameters`, unknown → `not_found`, known but unpaired →
  `not_paired`. CamelCase envelope + snake_case wrapper unchanged.
