# Router dashboard (OpenWrt) — design and decisions

Living guide for the Victorious Mesh router dashboard. Part of the
[Victorious Framework](https://victorious-framework.pages.dev) fleet. Started 2026-12-24.

## Goal

Control the owner's OpenWrt routers from Victorious Mesh, so VictorLaunch's
**Router VPN** switch can hand off to Mesh (or to VictorMango, whichever
publishes the contract), not only to VictorMango.

Owner's router per their notes: Linksys MX5500 running OpenWrt. **Not confirmed
against the device; OpenWrt version unknown.**

## How Mesh talks to the router

- **ubus JSON-RPC over HTTP(S)**, served by `uhttpd` with `uhttpd-mod-ubus`, with
  sessions and ACLs from `rpcd`. This is the interface LuCI uses.
- Request: `POST /ubus`, body
  `{"jsonrpc":"2.0","id":1,"method":"call","params":[sid, object, method, args]}`.
  Answer: `"result":[status, {data}]` (data omitted when empty), or a JSON-RPC
  `"error"` such as `-32002 Access denied`. Source: uhttpd `ubus.c`, read 2026-12-24
  (the bare-prefix POST is the "legacy" format, which always returns the array).
- Login: `sid = 00000000000000000000000000000000`, `session.login` with
  `username`, `password`, `timeout`; answer has `ubus_rpc_session`, `timeout`,
  `expires`. rpcd checks the `login` sections of `/etc/config/rpcd` (`$p$root` means
  the system password of root). Source: rpcd `session.c`.
- Expired session: calls return `-32002`; the client logs in again once and retries.
- Reads used in phase 1: `system board`, `system info`, `network.interface dump`.
  **[Likely]** field names; parsed tolerantly; not checked on a real router.
- Changes (phase 2): `uci set` → `uci apply {rollback:true, timeout:N}` →
  `uci confirm`. rpcd snapshots the configs, commits, and **restores them if
  confirm does not arrive within the timeout**. Source: rpcd `uci.c`. This is the
  safety net if a change cuts the phone off from the router.

## Decisions

| # | Decision | Why |
|---|---|---|
| D1 | Network logic in Go (`libtailscale/routerctl`), thin Kotlin shell | Repo rule "pure-Go first"; testable with `httptest` without a device. Go sockets are not subject to Android's cleartext policy, and the LAN route can use the existing protected dialer. |
| D2 | Literal IPs only: 10/8, 172.16/12, 192.168/16, 169.254/16, 100.64/10 (mesh), fc00::/7 | No DNS lookups or rebinding; the dashboard can never be pointed at a public host. |
| D3 | HTTPS needs a pinned SHA-256 leaf fingerprint, confirmed by the owner after a probe that sends nothing | Home routers use self-signed certificates. The pin replaces chain checks and is mandatory, so this is not an "insecure" mode (repo invariant 7). A mismatch stops before the request, so the password never reaches the wrong device. |
| D4 | Plain HTTP allowed, with a warning on screen, never as a fallback | Many OpenWrt installs have no HTTPS. Hiding the option would push owners to worse workarounds. |
| D5 | Two routes: **This Wi-Fi** (protected socket outside the VPN, waits while the kill switch holds) and **Over the mesh** (normal socket through the VPN) | Same model as Wake-on-LAN, so the kill switch keeps its meaning. |
| D6 | No redirects, no system proxy, 1 MiB answer cap, 20 s request timeout | A router answer cannot send the client elsewhere. |
| D7 | Password in EncryptedSharedPreferences under its own key; sessions only in Go memory; logout when the screen closes or a router is edited or deleted | Repo invariant 3. Not in ConfigBackup (its payload is an explicit field list). |
| D8 | No background polling; nothing runs until the owner taps | "Off by default" (invariant 4) and battery. |
| D9 | Phase 1 is read-only | A change to the live router needs the confirm and rollback design below first. |
| D10 | Only VPN-protocol interfaces can be switched, and only at runtime | Bringing LAN or WAN down could cut the owner off with no automatic undo; runtime up/down has none, so it is limited to interfaces whose loss does not lock anyone out, and a reboot restores the saved state. |
| D11 | Saved changes always use apply with rollback, never a plain commit | If a change cuts the phone off, the router undoes it by itself. |

## Phases

1. **R1, done:** saved routers, certificate check and pin, read-only status. PR "Router dashboard phase 1".
2. **R2, built (PR "Router dashboard phase 2"):** changes. Each change is built as a list of `uci set` lines, shown to the owner
   in plain words ("Turn off Wi-Fi radio1 (5 GHz)"), applied only after a tap with
   `uci apply rollback:true timeout:30`, then Mesh re-reads the router and sends
   `uci confirm`. If the phone loses the router, rpcd restores the old settings on its own.
   Planned controls, smallest first:
   - VPN interface up/down at runtime (`network.interface.<name> up/down`, not saved, reverts on reboot).
   - Wi-Fi radio on/off (`wireless.<radio>.disabled`).
   - Firewall: zones and port forwards read-only (built); changes are R2b.
   As built: Wi-Fi rollback window 60 s; Mesh polls `system board` with the
   applying session every 2 s until 10 s before the window ends, then stops
   without confirming. `uci set` failures and refused applies run `uci revert`.
   Wi-Fi reads copy only whitelisted fields (ssid, mode, network, encryption,
   disabled), never `key` or other secrets (tested). A session that is waiting
   to confirm is never logged out.
   Before testing R2 on the owner's live router, ask for: OpenWrt version, VPN interface name
   (for example `wg0`), and whether a short Wi-Fi drop is acceptable.
3. **R3, built (PR "Router VPN on/off for launchers"):** public entry points for VictorLaunch, mirroring the existing launcher shortcuts:
   - Static shortcuts `router_vpn_on` / `router_vpn_off`, and actions
     `com.victorious.mesh.action.ROUTER_VPN_ON` / `ROUTER_VPN_OFF` on an exported confirm activity.
   - Always Mesh's own confirm dialog (which router, which interface), never a silent toggle.
   - VictorLaunch keeps discovering whichever app publishes the contract (VictorMango or Mesh).
     The VictorLaunch side is not changed from this repo.
   - As built: the owner picks one router + VPN interface in Controls ("Use for router VPN
     switch"); stored as `router.launcher.target` in encrypted prefs and cleared when that router
     is deleted. Activity `com.tailscale.ipn.launch.RouterVpnActivity`, theme `Theme.MeshControl`.
   - What VictorLaunch needs (reported to its build, not done here): treat `com.victorious.mesh`
     as a second router-VPN provider in `FleetVpnToggles`, resolving shortcuts `router_vpn_on` /
     `router_vpn_off` first, else the two actions on `RouterVpnActivity`. Today VictorLaunch only
     looks at `com.victorious.mango` for the router VPN.

## Not verified

- Nothing has run against a real OpenWrt router or on a phone.
- ubus field names for `system board` / `system info` / `network.interface dump` are from
  general OpenWrt knowledge, not from the owner's router.
- Default rpcd session and apply timeouts are not relied on: the client sends its own values.
- `network.interface up/down` taking `{"interface": name}` is **[Likely]**, not checked on a router.
- Whether the MX5500 reconnects Wi-Fi within the 50 s confirm window after `wifi reload` is unknown.

---
_Victorious Framework · Victorious Mesh_
