# Roadmap — Victorious Mesh

Phase plan for the build. Status legend: **done** = merged and CI-green · **next** = first item
to build · **queued** · **owner** = needs the owner (device test, decision or release) ·
**hold** = do not start.

"Done" means compiled and unit-tested in CI. **Nothing has been run on a real device or against
a real Headscale server yet.** Part of the
[Victorious Framework](https://victorious-framework.pages.dev) fleet. Written 2026-12-12.

## Phase 0–4: built (summary)

| Phase | Scope | Status |
|---|---|---|
| 0 | Fork, rebrand to `com.victorious.mesh`, own debug key, Headscale-only login, log upload off | done |
| 1 | Mesh VPN: device list, search, pin, ping, exit nodes, MagicDNS/split DNS, subnet routes, Mesh Drop | done |
| 2 | WireGuard mode, kill switch, auto-connect, tiles and widget | done |
| 3 | Proxy: mesh exit sharing; forced upstream HTTP/HTTPS/SOCKS5/Tor/I2P; per-app routing; DNS tools; per-network DNS; leak checker | done |
| 4 | Fleet bridge envelope v1.1, node status, config backup, fleet theme, VictorLaunch shortcuts, file share, remote shell, Wake-on-LAN, connection log, battery saver | done |

Details for each are in `CHANGELOG.md` and `docs/MANUAL.md`.

## Phase queue

One pull request per item, in this order unless the owner reorders.

| # | Item | Status | Notes |
|---|---|---|---|
| P0 | Device verification against a real Headscale server: login, connect, exit node, WireGuard import, kill switch, forced proxy fail-closed, fleet bridge pairing from droidcommand-AI | owner | Only the owner can run this. Record APK SHA-256, device, Android version and results in fleet acceptance issue tracking. |
| P1 | Fresh debug pre-release built from current `main` | owner | `v0.1.0-debug` is from `7e85ccd` (2026-10-27). `release.yml` is manual; releases need the owner's OK. |
| 1 | Wire `integration/androidvmtest` into CI (or document why it stays manual) | next | Gives a first emulator-level check without a phone. |
| 2 | VictorLinux item 1: copy a peer's mesh address as a VictorLinux base URL | owner | Design in `docs/design/victorlinux-integration.md`. Needs answers to its three open questions (scheme, pin type, tap behaviour). |
| 3 | VictorLinux item 2: optional `/victor/health` reachability check, off by default | queued | After item 2; same design doc. |
| 4 | Phone mesh feasibility write-up | queued | `docs/design/phone-mesh.md` says to write feasibility first. No code. |
| 5 | Phone mesh part 1: offline mesh | queued | Only after item 4 is accepted. |
| 6 | Phone mesh part 2: offline chat / files | queued | After item 5. |
| 7 | Phone mesh part 3: hotspot sharing (Wi-Fi Direct group, reuse `meshproxy`) | queued | Off by default; disclose carrier/Android limits. |
| R1 | Router dashboard phase 1: saved OpenWrt routers, pinned HTTPS / plain HTTP, read-only status over ubus | done | Design and decisions: `docs/design/router-dashboard.md`. Not tried against a real router. |
| R2 | Router dashboard phase 2: VPN interface up/down, Wi-Fi radio on/off (automatic rollback), firewall read-only | done | Not tried on the owner's router. |
| R2b | Firewall changes (port forward on/off) with the same plan, confirm and rollback flow | queued | After the owner has tried R2 on their router. |
| R3 | Public router VPN on/off entry points for VictorLaunch | done | Contract in MANUAL → Launcher shortcuts. VictorLaunch must add Mesh as a router-VPN provider on its side. |
| 8 | ESP32 relay nodes | hold | Design note says "Do not build this." Hardware not approved; protocol is a draft in victormodem. |

## Rules for every item

- Pure-Go logic in a `libtailscale/<pkg>` sub-package with `go test`; thin Kotlin shell.
- Off by default; MANUAL, Help and CHANGELOG updated in the same PR.
- PR states what was not run (device, Headscale, release build).

## Victorious Continuity

Planned under the [shared fleet roadmap](https://github.com/Victorious93/fleet-manifest/blob/main/ROADMAP.md#victorious-continuity). Phase numbers follow the fleet plan.

- [ ] **Phase 1.** Support direct phone-to-phone connections alongside PC sessions. Report reachability separately from trust and app grants. Keep local transfers possible without a PC, mandatory cloud service or wireless debugging.
- [ ] **Phase 6.** Show the route and distinguish discovery failure, unreachable peer, expired trust and denied app access. Allow manual address entry without skipping identity checks. Redact diagnostics and leave firewall changes to the owner.

Test with the PC off, then switch networks and revoke one of two peers. Verify no silent session renewal or permission expansion.

---
_Victorious Framework · Victorious Mesh_
