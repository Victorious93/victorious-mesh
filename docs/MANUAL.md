![Victorious Mesh](images/manual/header.svg)

# Victorious Mesh user manual

This is the guide for the Victorious Mesh app on your phone. Screenshots are not in the files yet — each picture below is a placeholder until they are added.

## What it is and its fleet role

Victorious Mesh is the VPN on this phone. It joins Victorious's private network, which is run by a Headscale server he hosts himself. Once it is connected, your phone can reach the other devices on that network, and other fleet apps on this phone ride the same private path.

Android only allows **one** VPN at a time. Victorious Mesh takes that single VPN slot. If another VPN app is already on, this one cannot start until you turn the other one off. Inside this app, the **mesh** and a **WireGuard profile** also cannot run together — connecting one turns the other off.

In the fleet, this app is an **external node**. The controller app **droidcommand-AI** (`ai.droidcommand.app`) can look at status and turn the mesh on or off — but only after you switch that on in Settings. Other fleet apps do not run their own VPN; they use this one.

There is no built-in public login server. You point the app at your Headscale URL first.

## Install and first run

![Install and first run](images/manual/first-run.png)

*Screenshot pending.*

1. **Install the APK.** Get a debug build from the project's CI artifact named `victorious-mesh-debug-apk`, or install a build you made yourself. Open the file on the phone and follow Android's install prompts. You may need to allow installing from that source.
2. **Open the app.** The first time, a short welcome screen explains that this is a mesh VPN. Tap **Get Started**.
3. **Set the Headscale URL.** Before you can log in, go to **Settings → Control server** (from the main screen, the gear icon or your avatar opens Settings). Type the server address, for example `https://headscale.example.com`. It must be **HTTPS on port 443**. If you use another port, the app shows a warning. Tap **Save**. There is no default server.
4. **Log in.**
   - **In a browser:** On the main screen tap **Log in**. The app opens a browser page on your Headscale server so you can sign in. On a TV with no browser, a QR code is shown instead so you can finish login on another device.
   - **With a pre-auth key:** On the Control server screen, after the URL is saved, tap **Log in with a pre-auth key**. Paste a key created on the server (`headscale preauthkeys create --user USER`). You can also reach this from **Settings →** your account row **→** the menu **→ Use an auth key**.
5. **Grant VPN permission.** Android asks to allow Victorious Mesh to set up a VPN connection. Accept it. This is required; the mesh cannot run without it. If another VPN is already active, the app explains that only one VPN can run and offers to open system VPN settings.

After login and permission, use the switch at the top of the main screen to connect.

## Features

This section covers what the app can do today, in the order you will usually meet it. Features that are **not** built yet are listed at the end under **Coming soon**.

### Welcome screen

![Welcome](images/manual/welcome.png)

*Screenshot pending.*

The first launch shows a short intro and **Get Started**. After that, the app remembers you have seen it.

### Main screen: connect and status

![Main screen](images/manual/main.png)

*Screenshot pending.*

- The **switch** at the top starts or stops the mesh VPN.
- The line under the network name shows status such as **Connected**, **Not connected**, **Starting…**, **Login required**, or **Authorization required**.
- A **red health icon** next to the status opens the health screen, which lists connection problems. You can copy a message by tapping and holding it.
- The **gear** (when you are logged out) or your **avatar** (when you are logged in) opens Settings.
- A **help** icon on the main screen opens this manual inside the app.

If you are not connected yet, the main screen shows **Connect** or **Log in**, depending on whether you still need an account. If the Headscale URL is empty, **Log in** takes you to Control server first.

If an administrator must approve this phone, you will see **Admin approval required** and a button to open the admin page.

If your sign-in is about to expire, a banner asks you to reauthenticate. Tap it to log in again.

### Control server

![Control server](images/manual/control-server.png)

*Screenshot pending.*

**Settings → Control server**

1. Enter the Headscale URL (`https://…` on port 443).
2. Tap **Save**.
3. Optionally tap **Log in with a pre-auth key** once a URL is saved.

The new URL is used the next time you log in. A work policy named Login URL, if present, overrides what you type.

### Device list, search, and pinning

When the mesh is **Connected**, the main screen lists other devices.

- **Search:** On Android 13 and newer, tap the search bar to open a full search screen. On older Android, type in the search field on the main screen. Search is hidden on Android TV.
- Devices are grouped by person. **Pinned** devices sit at the top.
- **Tap** a device to open its details (addresses, name, and other info). Tap an address to copy it.
- **Touch and hold** a device for **Ping**, **Copy Mesh DNS hostname**, **Copy IPv4**, **Copy IPv6**, and pin or unpin.

### Ping

From the device menu or the ping icon on a device's details screen, Ping measures how long a round trip takes and shows a small chart. Close the sheet when you are done.

### Exit nodes

![Exit nodes](images/manual/exit-nodes.png)

*Screenshot pending.*

An exit node sends your general internet traffic out through another device on the mesh.

1. On the main screen, tap the **exit node** row.
2. Choose **None** to stop using an exit node, or pick a device that is offering one.
3. **Allow LAN access** keeps local network access while an exit node is on (unless a work policy hides this).
4. **Run as exit node** makes *this* phone an exit node for others. Confirm on that screen; the phone then advertises a default route.
5. If **Mullvad VPN** exit nodes are present on your network, a **Mullvad VPN** row lists countries and cities. If none are set up, an info screen explains Mullvad instead.

If a work policy forces an exit node, you cannot pick a different one. If that node is offline, a warning explains that internet traffic is blocked.

Use **Enable** / **Disable** on the main-screen exit node row to turn the chosen exit node on or off without opening the picker.

### DNS

**Settings → DNS settings**

- See whether mesh DNS is on, plus resolvers, search domains, and split DNS routes (tap a value to copy it).
- **Use Victorious Mesh DNS** turns mesh DNS on or off, unless a work policy hides the switch.

### Per-network DNS

**Settings → Per-network DNS.** Off by default. **[not device-verified]**

Pick which DNS servers the mesh resolver asks, depending on the network the phone is on. With no matching rule, or with the switch off, the network's own DNS is used exactly as before.

1. Turn on **Use per-network DNS**.
2. Add a rule: **Named Wi-Fi** (type the Wi-Fi name), **Any other Wi-Fi**, or **Mobile data**, plus 1 to 4 DNS server IP addresses (for example `1.1.1.1, 9.9.9.9`, or a mesh Pi-hole's mesh IP).
3. The screen shows the current network and one honest status line: **In use** (a rule matches and is applied), **no rule matches** (the network's own DNS is used), **nothing applies yet** (no rule is complete), or **NOT in use** (rules exist but are paused, see below). A rule never looks active while it is being ignored.

A named Wi-Fi rule wins over **Any other Wi-Fi**. Only IP addresses are accepted (no host names). `100.100.100.100`, loopback, and multicast are refused.

**Safety.** This only swaps which upstream servers the mesh resolver forwards to. It adds no route and no bypass, so the kill switch, fail-closed, and per-app blocking work exactly as before. **It is deliberately NOT applied while the forced proxy (Force all traffic) is on.** The screen then says so in red. The reason: the mesh engine's own UDP lookups to the servers in a rule use protected sockets that bypass the proxy, so applying the rule would let DNS go around it. While the forced proxy is on, DNS follows the Proxy settings (through the proxy, fail-closed). Turn the forced proxy off to use the rules. **[Certain]** about the behaviour in code; **[not device-verified]** on a phone.

**Limits.**
- It needs **Use Victorious Mesh DNS** turned on in DNS settings; otherwise it has no effect. **[Likely]**
- If your Headscale server sets its own global DNS servers ("override local DNS"), those win. **[Certain]**
- Android only gives apps the Wi-Fi name if location permission is granted (the app asks only when you add a named Wi-Fi rule) and location is turned on. Without it, named rules never match and **Any other Wi-Fi** is used. **[Certain]**
- Which servers answer is up to the mesh resolver; lookups to these servers leave the phone the same way mesh DNS lookups always do. **[Likely]**

There is **no fleet operation** for this.

### DNS tools

**Settings → DNS tools.** Nothing runs until you tap a button. History is **off** by default.

**Resolver profiles.** Built in: **Network DNS** (the servers the current network handed out, plain DNS on the direct route) and **Mesh / MagicDNS + split DNS** (100.100.100.100, through the mesh, allowed to see private names). You can add your own: **UDP**, **TCP**, **DNS over TLS** (port 853) or **DNS over HTTPS** (an `https://` URL), each with an explicit **route** — *direct* (outside the VPN), *mesh*, *proxy* (the forced proxy) or *Tor* — and optional **Certificate name** and **Bootstrap IPs**. Profiles can be edited, duplicated and deleted.

- **Certificates are always verified** for DoT and DoH, against the name you set (default the server's host). A failure ends the lookup; **there is no plaintext retry**.
- **Bootstrap.** A DoT/DoH server given as a host name needs **bootstrap IP addresses**, or the route must be a proxy/Tor (the far end then resolves the name). The app **never looks the host name up with any other DNS** (not the system's, not your ISP's); without bootstrap IPs the profile is refused.
- **If a route is unavailable the lookup fails.** It is never rerouted to another route.
- **Lookups:** A, AAAA, CNAME, MX, NS, TXT, SOA, PTR, SRV, CAA, plus **reverse lookups** for IPv4 and IPv6 (type PTR with an IP). The result shows the response code, flags, answer / authority / additional sections with TTLs, query time, resolver, transport, route, whether it came from the cache, and a truncation retry over TCP if one happened. **Copy** puts the text (or JSON) on the clipboard.
- **DNSSEC (tick "DNSSEC").** The app asks for DNSSEC data and reports what it got: whether the **resolver claims** it validated the answer (the AD flag), how many signatures came back, and whether the path to the resolver is authenticated (DoT/DoH only). **This app does not validate DNSSEC itself**; an AD flag over plain UDP could be forged and the report says so.
- **Cache.** Answers are cached by their TTL, and negative answers (name does not exist / no such record) for the zone's SOA minimum (at most 15 minutes). SERVFAIL, REFUSED and truncated answers are never cached. Each profile has its own cache, so a mesh answer is never given for a public profile. **Clear cache** empties it; it is also emptied when the proxy/Tor/I2P profile changes and on a network change.
- **Compare resolvers** asks 2–8 profiles the same question (uncached, in parallel) and shows who answered, how fast, and whether they agree. Disagreement can be normal (CDNs, split DNS). **Latency** does five uncached lookups against one profile and shows min/median/max.
- **Local rules** (affect the DNS tools only, not other apps): *host mappings* (`nas.lan 192.168.1.10`), *block* patterns and *allow* patterns (`example.com` exact, `*.example.com` subdomains only; allow beats block). A mapped name is answered locally with no network traffic.
- **History** (off by default): when you turn it on, the last 100 lookups are kept in memory only; turning it off erases it.
- **Private names do not leak.** A **.onion** or **.i2p** name, or a **.local / .home.arpa / .internal / .lan** name, or a reverse lookup of a private/mesh address, is **refused** by any profile that is not marked private, before anything is sent. Public profiles never see them. **Headscale's DNS routes, private zones, search domains and peer names are not touched**: this screen only runs lookups, it does not change the mesh DNS configuration.
- **I2P naming** is a separate diagnostic on the Proxy screen (router address book), not part of public DNS.

**Always-on guard.** DNS queries for `.onion` / `.i2p` that pass through the VPN (to the mesh resolver or any other server) are answered on the phone and never forwarded, whether or not a proxy is configured. This covers plain UDP port-53 queries only: **TCP port-53 queries and DNS over TLS/HTTPS used by an app itself cannot be inspected**, and apps that bring their own encrypted DNS are outside this protection. **[Certain]** about the packet path in tests; **[not device-verified]** end to end on a phone.

### WireGuard

![WireGuard](images/manual/wireguard.png)

*Screenshot pending.*

You can run a standard WireGuard tunnel **instead of** the mesh. They never run at the same time.

1. Open **Settings → WireGuard**.
2. At the top, a **mode banner** shows **Tunnel mode**: **Mesh** or **WireGuard · profile name**, plus **Connected** or **Disconnected**.
3. Add a profile in one of three ways:
   - **Import .conf** — pick a wg-quick file from the system picker.
   - **Paste** — paste the `[Interface]` / `[Peer]` text (you can give it a name).
   - **QR image** — pick a screenshot or photo of a WireGuard QR code.
4. On each profile card you can **Rename**, **Delete**, or **Connect**. Delete asks you to confirm and removes the profile and its keys from this phone. If that profile is the one currently connected, it is disconnected first.
5. Tap **Connect**. Approve the Android VPN permission if asked. The mode banner shows **WireGuard · profile name** and **Connected**. The main screen also shows a banner: **WireGuard is connected** — *The mesh is off. Open WireGuard profiles to disconnect or switch back.* Tap that banner to return to this screen.
6. Tap **Disconnect** on the active card to stop the tunnel, or **Switch back to mesh mode** to return the app to the mesh. Connecting the mesh from the main screen also turns WireGuard off first.

**One tunnel at a time.** Android allows one VPN. Mesh and WireGuard never run together.

While a WireGuard profile is connected, the fleet controller sees the **mesh as down** (not connected, no mesh IPs). Asking it to turn the mesh on (`mesh.up`) is **refused** until you switch back to mesh mode in the app. Turning the mesh off remotely does nothing extra in this mode, because the mesh is already off.

### Proxy

![Proxy](images/manual/proxy.png)

*Screenshot pending.*

**Settings → Proxy**

Two independent features, both **off by default**. **[not device-verified]** — live bind, notification, and leak behaviour on a real phone have not been checked.

#### Share this phone as a mesh proxy

Other devices on the mesh can send **HTTP CONNECT** or **SOCKS5** traffic through this phone, so this phone is an exit for that traffic. Both protocols share one port (the same userspace listeners the mesh engine already has).

1. Connect the mesh first. The listener needs this phone's mesh IPv4.
2. Open **Settings → Proxy**.
3. Turn on **Listen on the mesh IP**.
4. Optionally set a port (1024–65535, default 1080).
5. Optionally set a username and password. Use both or neither. They are stored only in this app's encrypted preferences (Android Keystore).
6. A persistent notification stays up while the listener is running.

**Bind rules.** The listener binds only this phone's own mesh IPv4 (the `100.64`–`100.127` address). It never binds `0.0.0.0`, never Wi‑Fi, and never cellular. Other mesh nodes reach it at `100.x.y.z:port`. IPv6-only nodes cannot start the listener yet.

**While WireGuard mode is on**, the mesh proxy stays off.

There is **no fleet operation** for this. The Fleet Orchestrator must ratify any later remote control.

#### Send this phone through an upstream proxy

This is the other direction: apps on this phone would send internet traffic through an external HTTP or SOCKS5 server.

**What is implemented**

- **HTTP on Android 10 and newer:** the VPN tells Android about that proxy (`VpnService.Builder.setHttpProxy`). That is **advisory**. Apps that ignore the system HTTP proxy do **not** go through it.
- Username and password for an upstream proxy are stored encrypted, but Android's API has **no credential field**, so they cannot be applied.
- If the proxy host is a **literal public or LAN IP**, Android 13+ excludes that IP from the VPN so the phone can still reach the proxy on Wi‑Fi or cellular (avoids a routing loop). With **Force all traffic** on, a **hostname** is resolved and its addresses excluded too; the app re-resolves it every few minutes and after a failed proxy connection, and rebuilds the routes if the address changed. A **mesh IP** upstream is left inside the VPN on purpose.
- **SOCKS5 (advisory):** settings are saved only unless you turn on **Force all traffic**.
- **Force all traffic (off by default):** the mesh engine sends app TCP from the VPN through the proxy (HTTP CONNECT or SOCKS5) and applies username/password. UDP uses SOCKS5 UDP ASSOCIATE when the proxy supports it; otherwise UDP is blocked. Mesh `100.x` / `fd7a:…` addresses stay on the mesh. The proxy host is excluded from the VPN so the phone can still reach it (loop prevention). **[not device-verified]**
- **DNS (when Force all traffic is on):** public DNS (port 53) is sent through the proxy — SOCKS5 UDP ASSOCIATE when the proxy supports it, otherwise DNS over TCP (RFC 7766) via CONNECT or SOCKS5. The mesh resolver's own outside lookups (DNS over TCP and DNS over HTTPS to well-known public resolvers such as 1.1.1.1 or 8.8.8.8) also go through the proxy. Mesh / MagicDNS names stay on the mesh. DNS is fail-closed: if the proxy is down, public lookups are blocked instead of going out on Wi‑Fi or cellular. The Proxy screen shows the live DNS path (waiting / UDP / TCP / blocked). **[not device-verified]**
- **IPv6 (when Force all traffic is on):** IPv6 is sent through the proxy when the upstream supports it; otherwise IPv6 is blocked and is never leaked on the underlay. The Proxy screen shows the live IPv6 path (not tested yet / through the proxy / blocked). Before the first IPv6 flow it shows *not tested yet*; IPv6 still never leaves outside the proxy. **[not device-verified]**
- **Fail closed (on by default):** if the proxy is down, those flows are blocked instead of going around it. Turning **Force all traffic** on switches it back on. If you turn it off, the Proxy screen shows a red warning: app IPv4 TCP then goes directly on Wi‑Fi or cellular whenever the proxy is unreachable. Public DNS, UDP and IPv6 are always fail-closed, even when this switch is off.
- If the app cannot exclude its own connection to the proxy from the VPN (Android `protect` fails), that connection is refused rather than sent anyway. **[not device-verified]**

**Gaps that remain.** ICMP cannot go through SOCKS/CONNECT and is dropped. Apps set to **Direct** in Per-app routing skip the VPN and this path. With per-app exit and proxy on, an app with its own Proxy or a matching Exit node choice uses that instead of the forced proxy. WireGuard mode does not use the forced path. After you change these settings, disconnect and reconnect the mesh.

**Mesh resolver lookups.** With **Use Victorious Mesh DNS** on, apps ask the mesh resolver (100.100.100.100), which then asks outside DNS servers itself. Before this fix, two kinds of those lookups left directly on Wi‑Fi or mobile data even with **Force all traffic** on: DNS over TCP (used for long answers) and DNS over HTTPS to well-known public resolvers (1.1.1.1, 8.8.8.8, 9.9.9.9 and similar). They now go through the proxy too (DNS over TCP port 53, DNS over TLS port 853, and DNS over HTTPS to those resolvers), and are **blocked if the proxy is down**, even if **Fail closed** is off. The Proxy screen's DNS line shows **blocked** when that happens. With **Force all traffic** off, nothing changes. **[not device-verified]**

Limits of this fix:
- The mesh resolver's normal UDP lookups already went into the VPN and through the proxy. **[Likely]**
- A DNS-over-HTTPS server set on your Headscale server that is not a well-known public resolver is not covered. **[Guessing]**
- The connection to your Headscale server and to relay (DERP) servers is not sent through the proxy, on purpose, so the mesh keeps working. **[Certain]**

### Per-app routing

![Per-app routing](images/manual/per-app-routing.png)

*Screenshot pending.*

**Settings → Per-app routing**

Pick a route for each installed app. **[not device-verified]**

1. **Direct** — that app skips the VPN (Wi‑Fi or cellular).
2. **Normal route** — that app uses the phone's normal path: the forced proxy if **Force all traffic** is on, otherwise the phone's exit node if one is on, otherwise straight out.
3. **Exit node** — send that app out through a Headscale exit node.
4. **Proxy** — send that app through one saved proxy (or the one in **Settings → Proxy**).

#### Per-app exit and proxy (off by default)

Exit node and Proxy choices are only **saved** until you turn on **Use per-app exit and proxy choices** at the top of the screen. With it off, nothing changes: every app (except Direct ones) uses the normal route. **[not device-verified]**

When it is on:

- For every new connection, the app that opened it is looked up (Android 10 or newer; the switch is greyed out on older phones) and the connection goes down that app's path.
- **Proxy** apps go through their own saved proxy (SOCKS5 or HTTP CONNECT, with optional username and password). Different apps can use different proxies at the same time. UDP needs a SOCKS5 proxy; public DNS (port 53) from that app goes through its proxy too.
- **Exit node** apps go out through the exit node they picked **only if it is the phone's current exit node**. Android gives the VPN a single tunnel and the mesh picks one exit node for the whole phone, so two apps cannot use two different exit nodes at once. An app that picked the current exit node still uses it even while **Force all traffic** sends everything else through a proxy.
- Apps with an Exit node or Proxy choice are kept inside the VPN even if the split-tunnel list would leave them out. MDM lists still win.
- **Block an app if its path is down** is **on by default**. Then an app whose proxy cannot be reached, whose exit node is not the current one, or whose proxy was deleted gets **no internet** instead of leaking around its choice. If you turn it off, that app falls back to the normal route (or goes direct when its proxy is down) and a red warning shows.
- To catch Proxy apps, the VPN takes all internet traffic. Apps on the normal route with no exit node and no forced proxy are then relayed straight out by the app (TCP and UDP only).
- **Saved proxies** are kept encrypted on this phone and are never put in config backups.

**Limits (per-app exit and proxy).**

- One exit node per phone at a time. A different exit node per app is not possible inside one Android VPN. **[Certain]**
- Ping and other traffic without ports cannot be matched to an app. While any app is set to block on failure, that traffic to the internet is dropped; otherwise it follows the normal route. **[Certain]**
- Lookups that Android answers for an app (normal name lookups through the phone's resolver) are made by the system, not by the app, so they follow the normal route or the mesh DNS, not that app's proxy. The connections themselves still go through the proxy. **[Likely]**
- If Android cannot say which app owns a connection, that connection is dropped while blocking is on, and follows the normal route when it is off. The screen shows how many connections could not be matched. **[Likely]**
- Apps on the normal route lose ping to the internet while a Proxy app is set and no exit node or forced proxy is on. **[Likely]**
- The first packet of each new connection waits for the app lookup, which may add a little delay. **[Guessing]**
- WireGuard mode does not use per-app exit and proxy choices.
- After you change these settings the VPN reconnects by itself when an app moves in or out of the tunnel.

**What IP and country sites see** fetches a public IP (and country if the JSON has one) from a URL you set, on demand only. The request is made by Victorious Mesh itself, so it shows *this* app's path, not the other app's path.

**Limits.** Per-app traffic totals are not tracked (that would need a usage-access permission this screen does not ask for). No GPS spoofing (VictorSpoof owns that). MDM split-tunnel lists still win over these choices. There is **no fleet operation** for this.

### Wake-on-LAN

**Settings → Wake-on-LAN.** **[not device-verified]**

Save a computer's network card address (MAC, like `AA:BB:CC:DD:EE:FF`) and tap **Wake** to send a magic packet. The computer must have Wake-on-LAN turned on in its settings. Pick how the packet gets there:

1. **This Wi-Fi** — sent on the network this phone is on, to `255.255.255.255` or the network's broadcast (for example `192.168.1.255`). This one leaves outside the VPN, so only home-network addresses are allowed, and nothing is sent while the kill switch is holding traffic.
2. **Over the mesh** — sent through the VPN to a LAN reached by a Headscale subnet router. Type the computer's LAN IP or that LAN's broadcast.
3. **Via a mesh device** — copies a `wakeonlan` command to run on a mesh device on that LAN (for example over **Remote shell**).

**Limits.** **Over the mesh** works only if the subnet router still remembers the sleeping computer (unicast). Many routers drop broadcasts from outside the LAN. **[Likely]** `255.255.255.255` cannot cross the mesh. **[Certain]** **Via a mesh device** needs the `wakeonlan` tool on that device; Victorious Mesh cannot make another phone send the packet by itself. **[Certain]** SecureOn passwords are not supported. There is **no fleet operation** for this (a `wol.send` op through a relay node could be proposed to the Fleet Orchestrator).

### Router dashboard (OpenWrt)

**Settings → Router dashboard.** **[not device-verified]**

Save an OpenWrt router and tap **Refresh status** to see its model, host name, firmware, uptime, load, memory and every network interface (up or down, protocol, device and addresses). Mesh talks to the router's **ubus** interface over HTTP(S), the same interface LuCI uses. Nothing runs in the background: the router is contacted only when you tap a button.

**What the router needs.** **[Likely]** Any OpenWrt install with LuCI already has it: `uhttpd`, `uhttpd-mod-ubus` and `rpcd`, with ubus served at `/ubus`, and an rpcd login for the user (LuCI adds one for `root`). Without LuCI, install those packages and add a `login` section to `/etc/config/rpcd`. For HTTPS, install `luci-ssl` (or another TLS setup for uhttpd).

**Adding a router.**

1. **Address:** the router's IP, for example `https://192.168.1.1`. Only home-network (10.x, 172.16–31.x, 192.168.x, 169.254.x), mesh (100.64.0.0/10) and `fd..` IPv6 addresses are accepted. Names like `openwrt.lan` are not accepted. A different port or path can be typed (`https://192.168.1.1:8443/ubus`); the default path is `/ubus`.
2. **Route:** **This Wi-Fi** goes outside the VPN on the network the phone is on, and waits while the kill switch is holding traffic. **Over the mesh** goes through the VPN, for the router's mesh address or its LAN behind a subnet router.
3. **User name and password:** usually `root` and the router's root password. Both are kept in this phone's encrypted storage, never in a backup, a log or a settings export.
4. **Certificate (HTTPS):** tap **Check certificate**. Mesh reads the router's certificate without sending any request, user name or password, and shows its SHA-256 fingerprint. Compare it with the router (`openssl x509 -in /etc/uhttpd.crt -noout -fingerprint -sha256` over SSH) and tap **Trust this certificate**. From then on Mesh talks only to a router that shows that exact certificate. If the certificate changes, Refresh stops before anything is sent and asks you to check it again. Changing the address or route also drops the saved certificate.

**Plain HTTP.** Allowed, because many routers have no HTTPS, but the password then crosses your network as readable text. The screen says so next to the address. Mesh never falls back from HTTPS to HTTP by itself.

**Controls.** Tap **Controls** on a router to see its VPN interfaces, Wi-Fi radios and firewall. Every change is checked against the router first and shown to you in plain words; nothing changes until you tap **Apply**.

- **VPN interfaces** (protocol WireGuard, OpenVPN, OpenConnect, vpnc, strongSwan, PPTP, L2TP, SSTP, ZeroTier or Tailscale): **Bring up** / **Bring down**. This is a runtime switch only and is not saved, so the router's saved setting comes back after a reboot. Other interfaces (LAN, WAN, …) cannot be switched here.
- **Wi-Fi radios:** **Turn on** / **Turn off** saves the radio's `disabled` setting. All Wi-Fi on the router restarts for a few seconds. The router applies it with **automatic undo**: Mesh then tries to read the router again for up to about 50 seconds and confirms only when it can. If it cannot (for example the phone was connected through that radio), the router restores the old settings by itself after 60 seconds. Make radio changes from the other band or over the mesh.
- **Firewall:** zones and port forwards are shown **read-only** for now.
- **Use for router VPN switch** (next to a VPN interface) picks the interface that the **Router VPN on / off** launcher shortcuts switch. See Launcher shortcuts.
- Wi-Fi passwords are never read from the router.

**Limits.** **[Certain]** Firewall changes are not available yet. **[Likely]** With an exit node on, a router on **This Wi-Fi** is still reached directly (that route skips the VPN); a router **Over the mesh** needs the mesh connected. **[Certain]** A login whose rpcd ACL does not allow a section shows "Could not read …" for that section only. There is **no fleet operation** for the dashboard yet.

### Kill switch

![Kill switch](images/manual/kill-switch.png)

*Screenshot pending.*

**Settings → Kill switch**

**Off by default.** **[not device-verified]**

When this is on and you have started the mesh or WireGuard, the app treats that as “the tunnel should stay up”:

1. An unexpected drop (service killed, TUN closed, Always-on restart) holds a **blocking** VPN so apps cannot fall back to Wi‑Fi or cellular, then tries to reconnect. The blocking VPN stays in place while the tunnel restarts and is removed only once the real tunnel is up. Reconnects after the service is killed are scheduled through Android's job system, so they still work from the background.
2. Turn the **main-screen switch** or the Quick Settings tile **off** to leave. That is an explicit disconnect and tears the hold down. A disconnect **broadcast** from another app is refused while the kill switch is armed.
3. A link opens Android’s VPN settings. **Always-on VPN** plus **Block connections without VPN** is the stronger, system-level lock. Use that if you need the OS to refuse traffic whenever this app is not the VPN.

**Limits.** Another app taking the VPN slot (`onRevoke`) cannot be held — the system gives that app the interface. Apps set to **Direct** in Per-app routing still bypass. The blackhole uses documentation addresses (`192.0.2.1` / `2001:db8::1`) and is replaced when the real tunnel comes back. IPv6 hold can fail on some devices. There is **no fleet operation** for this.

### Connection log

**Settings → Connection log.** Off by default. **[not device-verified]**

When **Keep a connection log** is on, the phone keeps a private list of:

- connects, disconnects, and unexpected drops;
- exit node changes (by device name);
- forced-proxy on/off (type only, such as SOCKS5);
- kill switch turned on/off, armed/disarmed, holding traffic, and released.

Each line shows the time, the kind of event, and a short note. **Copy** puts the list on the clipboard; **Clear** deletes it. Turning the log off stops new entries and keeps the old ones until you clear them.

**Size.** Only the newest 500 entries are kept, and never more than 64 KB. The same event repeated within 3 seconds is written once.

**Privacy.** Entries never contain IP addresses (mesh IPs are redacted the same way fleet backups are, and any other IP is redacted too), proxy hosts, or passwords. The log is stored in the app's no-backup folder and is **never part of a settings backup**. Logging can never block or change a connection, the kill switch, or routing; if writing fails, the event is just skipped.

There is **no fleet operation** for reading this log (a `log.connections.get` op could be proposed to the Fleet Orchestrator).

### Auto-connect

![Auto-connect](images/manual/auto-connect.png)

*Screenshot pending.*

**Settings → Auto-connect**

**Off by default.** **[not device-verified]**

When this is on, the last tunnel mode (mesh, or the last WireGuard profile) starts:

1. When you open the app.
2. After the phone finishes booting (after the first unlock).
3. Immediately when you turn this switch on, if VPN permission is already granted.

**Limits.** Android 12 and newer may block a start from boot. **Always-on VPN** in Android settings is more reliable for that. This does not start before the first unlock. It does not start if you have never granted VPN permission (`isAbleToStartVPN` is false). Turning the main switch off still disconnects; the next app open or reboot will start again while this setting is on. There is **no fleet operation** for this.

#### Proxy kinds, ports and what is enforced

**Settings → Proxy → Send this phone through an upstream proxy.** Pick one kind:

| Kind | What it is | Enforced? |
| --- | --- | --- |
| HTTP | HTTP CONNECT over **plain TCP** to the proxy. Username and password go to the proxy unencrypted. | Advisory on Android 10+ (apps may ignore it); enforced with **Force all traffic** |
| HTTPS | HTTP CONNECT **inside TLS** to the proxy. The proxy's certificate must be valid for its name (**Certificate name**, default the host). A certificate error stops the connection; it is **never retried without TLS** and verification cannot be switched off. | Only with **Force all traffic** (Android's own proxy setting cannot do TLS to the proxy) |
| SOCKS5 | SOCKS5 with host names passed to the proxy (the proxy resolves them). | Only with **Force all traffic** |
| I2P SAM | An I2P router's SAM v3 bridge, TCP streams only. | Only with **Force all traffic** |

- **Remote proxy ports may be 1–65535.** Only the port you *share* this phone's own proxy on keeps the 1024–65535 limit (it is a local listener).
- **Advisory vs enforced.** "Advisory" means Android is *asked* to use a proxy and apps may ignore it. "Enforced" means the app's TCP is carried through the proxy by this app's own packet path, so it cannot be ignored. The screen's hint under the kind says which applies.
- **Test connection.** Enter a target (for example `example.com`) and tap **Test connection**. It reports each stage separately: *reachability* (TCP to the proxy), *tls* (certificate check, https only), *authentication*, *negotiation* (the proxy speaks the protocol) and *forwarding* (a real HTTP request crossed the proxy and got a reply). A reachable port is never reported as success. **[Certain]** about the stages in tests against local fake servers; **[not device-verified]**.
- **UDP and IPv6 under a proxy.** HTTP, HTTPS, SAM and Tor carry TCP only: UDP is **blocked**, not sent around the proxy. SOCKS5 UDP works only if the proxy supports UDP ASSOCIATE. IPv6 is blocked if the proxy cannot carry it. ICMP is dropped.
- **Saved proxies** (Per-app routing → Saved proxies) have the same fields; an https proxy stays https (a bug where an unknown kind was silently sent as SOCKS5 is fixed). **Duplicate**, edit and delete are available. Credentials are in encrypted storage only. **Exports and logs never contain a password or a user name** (they show only "credentials: set").
- **URIs.** `http://`, `https://`, `socks5://`, `socks5h://` and `sam://` URIs with an explicit port 1–65535, bracketed IPv6 (`socks5://[2001:db8::1]:1080`) and percent-encoded credentials are understood by the core's parser; nothing else is accepted.

#### Tor

Tor needs a **Tor service on the phone or on a mesh node**; this app does not embed Tor. **[Certain]** — it deliberately uses an external service: embedding tor (C, or the Go `bine`/`tor` wrappers) was not adopted because it would add a second large native library per ABI to the APK, run a second network stack inside the VPN process, and needs its own socket-protect handling; none of that could be verified here.

Setup (either one):

1. **Orbot** (Guardian Project) in its **SOCKS-only / "no VPN"** mode, SOCKS port usually `127.0.0.1:9050`. Orbot must **not** be set to route all traffic by its own VPN: Android allows only **one VPN at a time** and Mesh must keep it. **[Likely]** about Orbot's port and mode names; check Orbot's own screen.
2. A **tor** daemon you run on a mesh node or Termux, with a `SocksPort` bound to the mesh IP (a mesh-hosted gateway you own) or to loopback.

In **Settings → Proxy**, choose **SOCKS5**, host and port as above, then the **Tor** chip, and turn on **Force all traffic**. Then:

- Selected TCP goes to Tor. **Host names reach Tor unresolved** (SOCKS ATYP 3). Tor never falls back to a direct connection, whatever the fail-closed switch says; if Tor is down, matching traffic is blocked. **[Certain]** in tests against a fake Tor SOCKS server.
- **`.onion` names.** A valid **v3** address is required (56-character label with a correct checksum; retired v2 addresses and bad checksums are refused). DNS queries for `.onion` are **answered on the phone and never sent to any DNS server**, even when no proxy is set. Because a VPN flow only has a destination IP, the answer is a **virtual address** from `198.18.0.0/15`; when the app then connects to it, the name is recovered from a bounded table (2048 names, 10-minute expiry) and handed to Tor **by name**. Expired or invalidated mappings **fail closed** (the connection is refused). The table is dropped whenever the proxy profile changes or is turned off. **[Certain]** in real-stack tests; **[not device-verified]**.
- **Public names under Tor** keep going through the mesh resolver (so split DNS and peer names still work); its outside lookups go through Tor as TCP. Names are not rewritten to virtual addresses, so Tor sees an IP, not the name, for ordinary sites. Use the app's own SOCKS settings if you need name-based circuits for them.
- **UDP is blocked** under a Tor profile (Tor does not carry UDP). DNS over TLS (port 853) is also refused while Tor/I2P is required, because its query names cannot be checked.
- **Status you can trust:** the connection test; if the target is `check.torproject.org`, the page shows what the Tor Project's service says (`IsTor`). The app does **not** show bootstrap percentages, circuits or "new identity": those need Tor's ControlPort, which is not wired up, and a circuit change would not guarantee a new identity anyway. They are intentionally absent rather than invented.

#### I2P

You need an **I2P router** (for example i2pd or Java I2P) on the phone, Termux, or a mesh node, with the **SAM bridge enabled** (default port 7656; it is often off by default).

In **Settings → Proxy**, choose **I2P SAM**, host and port of the SAM bridge, and turn on **Force all traffic**. Then:

- `.i2p` and `.b32.i2p` names are resolved **by the router** (address book, SAM `STREAM CONNECT` by name). Like `.onion`, their DNS queries are answered on the phone with virtual addresses and **never go to public DNS**.
- The app speaks SAM v3.0–3.3 (HELLO version negotiation), keeps **one long-lived session** (transient destination), creates it when the first connection needs it (up to **3 minutes**, because a fresh router needs time to build tunnels), re-creates it if the router restarts, answers the router's keepalive PINGs, allows at most **64** open streams, and cancels cleanly. Errors come with the router's own reason (for example *CANT_REACH_PEER*, *unknown name*, *no SAM 3.x*).
- **Test connection** with a `.i2p` name makes a real HTTP request over an I2P stream. The first one can take minutes. **[Certain]** in tests against a fake SAM router; **no live I2P network was used**.
- **Clearnet** is refused unless you set an **I2P outproxy**. For SAM it is the outproxy's `.i2p` name (it must speak HTTP CONNECT) and clearnet connections go to it over I2P. There is no fallback to a direct connection if it is unavailable. The **I2P HTTP proxy** kind (usually 4444) works for HTTP; whether it can carry other protocols depends on your router and is **unverified**; clearnet through it only if you assert (by filling the outproxy box) that your router has an outproxy set.
- **I2P naming diagnostics** (SAM `NAMING LOOKUP`) are separate from DNS: they ask the router's address book only.
- I2P is **not** a general VPN: no UDP, no ICMP, and not every router supports every feature.

#### Where the proxy server is (routing)

- A proxy on a **mesh address** is reached through the mesh (a mesh-hosted gateway you own).
- A proxy on **loopback** (Orbot, i2pd on the phone) is reached on loopback, no VPN route needed.
- A proxy on a **public or LAN IP** is excluded from the VPN with a single `/32` (or `/128`) route so the phone can reach it; a **host name** is resolved and those addresses are excluded and re-checked every few minutes and after a failed connection. App traffic is never broadly exempted. If a socket cannot be protected from the VPN, the connection is refused rather than looped.

#### Routing examples and recovery

**Examples** (all need **Force all traffic** in Settings → Proxy):

1. *Everything through Tor with Orbot:* Orbot in SOCKS-only mode → Proxy: **SOCKS5**, host `127.0.0.1`, port `9050`, chip **Tor** → Force all traffic on → **Test connection** with `check.torproject.org`. Mesh addresses stay on the mesh; other TCP goes through Tor; UDP is blocked.
2. *Tor through a gateway you run on a mesh node:* host = that node's mesh IP, port = its `SocksPort`. The mesh carries the hop; there is no route exclusion and no loop.
3. *One app through a corporate HTTPS proxy:* Per-app routing → Saved proxies → **HTTPS CONNECT (TLS)**, host `proxy.corp.example`, port `443` → give that app the **Upstream proxy** choice. Other apps are unaffected.
4. *I2P sites:* i2pd/Java I2P with SAM enabled → Proxy: **I2P SAM**, `127.0.0.1:7656` → Force all traffic → open `http://something.i2p` in a browser (the name is answered on the phone and the stream is made by your router).
5. *Which resolver sees what:* DNS tools → add a **DoT** profile with bootstrap IPs, route **direct**, and compare it against **Mesh / MagicDNS**.

**Recovery.**

- *No internet after turning on a proxy:* the proxy or Tor/I2P is down and the profile is fail-closed on purpose. Open Settings → Proxy and turn **Force all traffic** off (or fix the proxy) and reconnect. The kill switch is a separate setting and is not changed by these screens.
- *A profile is rejected:* the screen says "Not saved: …" with the reason (for example a bad port, a TLS name on a non-HTTPS proxy, or Tor on an HTTP proxy). Nothing half-applied is left active: a rejected forced profile clears the forced path.
- *Tor/I2P status looks stuck:* run **Test connection**; the failing stage is named (reachability = nothing listening; negotiation = wrong kind of port, for example an HTTP proxy port given as SAM; forwarding = the network behind it, such as a not-yet-ready I2P router). A first I2P test can take minutes.
- *Stale DNS or mappings:* DNS tools → **Clear cache**. Turning the proxy off, changing it, or a network change also empties the DNS cache and the virtual-address table.
- *`.onion` / `.i2p` guard:* turn it off in DNS tools only if you understand that those names can then reach your DNS servers when no Tor/I2P profile is forced.
- *After a router or Orbot restart:* nothing to do. The next connection builds a new I2P session; Tor connections simply work again once the port is up.

**Limitations (what this does not do).**

- It does not embed Tor or I2P, and no live Tor or I2P network has been used to test it.
- Apps that bring their own encrypted DNS (DoH/DoT), use TCP DNS, or hard-code addresses are not covered by name-based protection; under Tor/I2P their traffic still goes to the backend by IP, and DoT (port 853) is refused.
- Domain-based routing is **not** offered: from a VPN flow the app only sees an IP, and an IP shared by a CDN does not identify a site. Only names this app itself answered (`.onion`, `.i2p`) are used as trusted names.
- Per-app attribution needs Android 10+; if the owner of a flow cannot be found, strict per-app rules block it and otherwise it follows the device-wide default.
- DNS tools' DoT/DoH profiles are for the tools only. The per-network DNS rules still take plain IP servers because that is what the mesh resolver accepts.
- Nothing here has been run on a phone or emulator; see the **[not device-verified]** tags.

### Leak checker

![Leak checker](images/manual/leak-checker.png)

*Screenshot pending.*

**Settings → Leak checker**

**Off by default** — nothing runs until you tap **Run check**. **[not device-verified]**

Each line says what **kind of evidence** it rests on:

- **Configuration** — what your settings say should happen (VPN up, kill switch on, proxy fail-closed, mesh DNS, Tor/I2P required but not reachable, per-network DNS rules that are *not* being applied, number of Direct apps). This can never prove behaviour, so it never says "verified".
- **Observed** — something was actually seen. The public-IP check is observed, but only for **this app's** path, and it says **nothing about DNS**.
- **Verified** — the **DNS observation test**: this app looks up a unique random name under a zone you control, then asks your observation service which resolver addresses asked for it. It passes only if the service saw the query and every address it saw is one you listed as expected; it **fails** if the query came from anywhere else; and it is **inconclusive** if the service saw nothing (a drop and a miss look the same), if no observation service is set, or if there is no expected list to compare to.

**Missing measurement is "inconclusive", never "passed".** The headline says *inconclusive — not a clean bill of health* until a DNS observation test passes.

**Observation service.** You need a host you control that is the authoritative name server for a zone (for example `leak.example.org`) and records which source addresses asked for each label, plus an `https://` endpoint that answers `GET ?token=<label>` with `{"resolvers":["203.0.113.5"]}`. The core includes a reference fixture used in its tests (`leakcheck.FixtureServer`). **No public observation service is shipped or assumed.**

**Limits.** This cannot prove other apps are leak-free. WebRTC/STUN, IPv6 outside the tunnel, other apps' own encrypted DNS, and sockets opened before the VPN are not tested. There is **no fleet operation** for this.

### VictorGPS stub

![VictorGPS stub](images/manual/victorgps.png)

*Screenshot pending.*

**Settings → VictorGPS stub**

**Off by default.** **[not device-verified]**

This is a **local room profile** only (latitude, longitude, optional target-app package), matching the profile shape in Victorious93/victorgps PR #1. It does **not** mock GPS. VictorSpoof owns mock location.

Expected pairing app: `com.victorious.gps`. Debug cert SHA-256 `38:AE:B4:F2:B9:A6:40:C5:46:FB:5D:DC:45:EA:79:BE:8E:89:BC:2C:76:9D:3C:87:B6:4B:F9:7A:27:B0:38:49`. Release cert TBD.

**Not on the fleet allowlist.** VictorGPS cannot call the fleet bridge. There is **no fleet operation** for this.

### Tiles & widget

![Tiles and widget](images/manual/tiles-widget.png)

*Screenshot pending.*

**Settings → Tiles & widget**

**Off by default.** **[not device-verified]**

The original **Victorious Mesh** Quick Settings tile still toggles the VPN. This switch only offers extra surfaces:

1. **Kill switch** tile — turns the kill switch setting on or off. It does not start the VPN.
2. **Mesh proxy** tile — starts or stops the mesh-bound share listener. If the mesh is not ready, it opens the app.
3. **Mesh status** tile — shows connected / not connected and this phone's mesh IPv4. Tap opens the app.
4. **Home-screen widget** — same status line, plus a tap that toggles the VPN (opens the app if VPN permission is missing).

After you turn this on, add the tiles from the Quick Settings editor and the widget from the home-screen widget picker. Turning the switch off hides those components again. The original connect tile is unchanged. There is **no fleet operation** for this.

### Battery saver

**Settings → Battery saver.** Off by default. **[not device-verified]**

When **Use battery saver** is on, the app slows its own background checks while any of these is true:

- the battery is at or below the level you pick (10, 15, 20, or 30%) and not charging;
- the screen is off (switch **Also while the screen is off**);
- Android's own Battery Saver is on (switch **Also while Android Battery Saver is on**).

**What slows down while saving**

| Check | Normal | Saving |
|---|---|---|
| Re-check the forced proxy's address | every 3 minutes | every 15 minutes |
| Mesh Drop device list refresh | every 5 seconds | every 30 seconds |
| Fleet theme connection retries | 30 s × attempt | 4 × longer |

A failed proxy connection still re-checks the proxy address straight away, and leaving saver mode re-checks it at once.

**What never changes.** The kill switch, fail-closed, per-app blocking, and the tunnel itself are never touched. The status card shows whether saving is active now and why.

**Limits.**
- Mesh keepalives are run by the mesh engine and are not changed here. The engine already stops them when the phone is idle. **[Likely]**
- Keepalives you typed into a WireGuard profile are not changed, because stretching them can make the tunnel unreachable behind home routers. **[Certain]**
- Actual battery savings have not been measured. **[Guessing]** They are probably small, because the biggest costs are the tunnel and your apps' own traffic.

There is **no fleet operation** for this.

### Mesh speed / health

![Mesh speed / health](images/manual/mesh-health.png)

*Screenshot pending.*

**Settings → Mesh speed / health**

**On demand** — nothing runs until you tap **Run check**. **[not device-verified]**

This page snapshots the mesh on this phone:

1. Overall grade: **OK**, **degraded**, or **down**.
2. Whether the VPN is up and whether the backend is Running.
3. Backend health warnings (same source as the main-screen health icon).
4. Peer path mix: how many peers are online, how many have a **direct** `CurAddr`, and how many are on a DERP or peer relay.
5. Latency: one **disco ping** to the first online IPv4 peer (not ICMP, not a public host).
6. Transfer: lifetime engine read/write bytes and live-peer count.

**This is not an internet speed test.** It does not download from a third-party CDN. “Speed” here is path quality (direct vs relay) plus lifetime tunnel transfer.

**Limits.** WireGuard mode reports mesh **down** — this page is for the mesh, not a WireGuard profile. A mixed path (some direct, some relay) is still OK. All-relay, no online peers, or backend warnings are degraded. High disco-ping latency (250 ms or more) is a warning, not a down grade. There is **no fleet operation** for this.

### Remote shell

**Settings → Remote shell.** **[not device-verified]**

Save a mesh device (for example your VictorSuite Kali or Termux node) with a user name and port, then tap **Open**:

- **SSH app** opens an `ssh://user@host:port` link in an installed SSH app that handles such links (for example ConnectBot or JuiceSSH). If none is installed, the command is copied instead.
- **Termux** copies the `ssh` command and opens Termux; paste it there. Termux's own SSH server usually listens on port **8022**.
- **Copy command** only copies, for example `ssh -p 8022 u0_a123@100.64.0.6`.

The device's current mesh address is looked up when you open it, so a picked device keeps working if its address changes. You can also type a mesh address or MagicDNS name.

**No passwords are saved here.** Use SSH keys, or type the password in your SSH app. User names and addresses are checked, so nothing extra can be slipped into the command.

**Limits.** Which SSH apps open `ssh://` links depends on the app. **[Likely]** Termux cannot be told to run the command by itself without an extra Termux permission and setting, so you paste it. **[Certain]** The session runs inside the SSH app over the mesh. The kill switch, forced proxy, and per-app choices for that app still apply. **[Likely]** There is **no fleet operation** for this.

### Fleet theme

![Fleet theme](images/manual/fleet-theme.png)

*Screenshot pending.*

**VictorLaunch is the source of truth.** There is no theme picker in this app.

**[not device-verified]**

On start, Victorious Mesh reads `content://com.victorious.launch.theme/current` (FLEET_THEME schemaVersion 1). It also watches that URI and listens for `com.victorious.launch.action.FLEET_THEME_CHANGED`. When Victorious changes **Settings → Fleet theme** in VictorLaunch, this app re-queries and applies `palette.*` live. Queries run in the background (not on the main thread), and a burst of change events triggers one query. If the watcher cannot be registered for a reason other than a security refusal, the app keeps the built-in theme and retries a few times.

This app **never writes** the provider. Broadcast extras are a wake-up only — they are not the theme and never authorize.

VictorLaunch is authenticated by **package + signing-cert pin** (`com.victorious.launch`, debug cert `B9:9A:AF:E2:…:4E:4A:69`). The declared signature permission is not enough: the fleet does not share a signing key. The debug cert is pinned in **debug builds only**; release cert TBD, so a release build always uses the built-in theme.

If the query throws `SecurityException`, the provider is missing, the package/cert is not pinned, or `schemaVersion` is not `1`, the app keeps the built-in neon-on-charcoal theme. Ask Victorious to **Trust installed fleet share apps** in VictorLaunch if this app is not pinned there. There is **no fleet operation** for this.

### App split tunneling

**Settings → App split tunneling**

Choose which apps may use the mesh VPN.

1. Tick apps in the list.
2. Open the menu to switch between “selected apps use the mesh” and “selected apps skip the mesh and use the internet directly.”
3. A work policy can lock this list; the screen then explains that only certain apps are included or excluded.

### Mesh network lock

**Settings → Mesh network lock** (shown when the work policy allows it)

This lets devices check keys from the coordination server before trusting them. The screen shows whether lock is on, plus copyable **node key** and **mesh network lock key** values, and a link to Headscale docs.

### Subnet routing

**Settings → Subnet routing** (shown when you are allowed to decide)

- **Use Victorious Mesh subnets** uses routes advertised by other devices.
- You can add, edit, or delete CIDR routes this phone advertises. Routes still need approval on the server. An info button opens Headscale routing docs.

### Permissions, notifications, and Mesh Drop folder

**Settings → Permissions** (not shown on Android TV)

- **Notifications:** See whether they are on, read a short explanation, and jump to system notification settings.
- **Mesh Drop directory:** Pick the folder where incoming files are saved. The first incoming transfer may ask you to pick a folder.

On Android 12 and older, the app may also ask for storage access so Mesh Drop can save files.

### Mesh Drop (send and receive files)

**Receive:** When someone sends you files, a banner or notification appears. Open the sheet to handle items, copy text, or open the Mesh Drop folder.

**Send:** From another app, use Android **Share** and pick Victorious Mesh. Choose a device (recent or all). Sharing needs the mesh to be connected; otherwise you are asked to connect first.

### Mesh file share

**Settings → Mesh file share** (off by default). **[not device-verified]**

Share files with your other mesh devices. Turn on **Share files on the mesh**, then **Add files**. The files are copied into this app (the originals are not touched) and listed on a small, read-only web page at this phone's mesh address, for example `http://100.64.0.9:8090/`.

- Only devices on your mesh can reach it. It listens on the mesh address only, never on Wi‑Fi or cellular.
- Every visit needs the **share password** (the browser asks; any user name works). The password is made for you, kept encrypted on the phone, and can be replaced with **Make a new password**. From a computer: `curl -u mesh:PASSWORD -O http://100.64.0.9:8090/f/notes.txt`.
- Nobody can upload, delete, or see folders or hidden files. Downloads always save as files.
- **Open another device's share** opens a peer's share page in your browser (same port as yours).
- The shared folder is capped at 2 GB. **Stop sharing** removes a file from the share.

**Limits.** Plain `http` inside the mesh: the mesh tunnel itself is encrypted, but the page is not HTTPS. **[Certain]** Another device's share only opens if it runs Victorious Mesh file share on the same port. **[Certain]** Sharing stops while the mesh is down or in WireGuard mode. The kill switch, forced proxy, and per-app blocking are unchanged; the share answers only mesh traffic. **[Likely]** There is **no fleet operation** for this (a read-only `share.status` op could be proposed to the Fleet Orchestrator).

### Accounts

**Settings →** tap your user row (after VPN permission has been granted)

- Switch to another saved account.
- **Add an account** starts a browser login.
- **Reauthenticate** logs in again for the current account.
- **Log out** signs this phone out.
- **Delete** opens a confirmation. That dialog currently sends you to a support web page rather than deleting the network itself.
- The **⋮** menu: **Use an auth key**, or log in to an **alternate server** (a different control URL).

### Launcher shortcuts (VictorLaunch)

Long-press the Victorious Mesh icon (or use VictorLaunch) for **Connect mesh** and **Disconnect mesh**. **[not device-verified]**

- Both **always** open Mesh's own dark confirm dialog first. Nothing connects or disconnects unless you tap **Connect** or **Disconnect** in that dialog; **Cancel**, Back, or tapping outside does nothing.
- The confirm button only becomes tappable after a moment, and taps that pass through another app's overlay are ignored, so a launcher tap cannot land on it by accident.
- If the VPN permission has not been granted yet, **Connect** shows Android's normal VPN permission dialog first. If you are not signed in, the app opens instead.
- If the kill switch is armed, the disconnect dialog says so: confirming turns its protection off until you connect again, the same as the in-app switch. A disconnect you do not confirm never touches the kill switch.
- If the mesh is already in the state you asked for, the dialog only says so.

**For launcher developers.** Explicit intent to `com.victorious.mesh` / `com.tailscale.ipn.launch.MeshControlActivity` with action `com.victorious.mesh.action.MESH_CONNECT` or `com.victorious.mesh.action.MESH_DISCONNECT`. No permission is needed, extras are ignored, and the user always confirms. Static shortcut ids: `mesh_connect`, `mesh_disconnect`. The protected connect/disconnect broadcasts (`IPNReceiver`) are unchanged and still need the signature permission. There is no fleet operation for this.

**Router VPN on / off.** **[not device-verified]** Two more shortcuts, **Router VPN on** and **Router VPN off**, bring one VPN interface on your OpenWrt router up or down. Pick it first: **Settings → Router dashboard → Controls → Use for router VPN switch** next to the VPN interface. The shortcuts follow the same rules as above: Mesh's own dialog names the interface and the router, the confirm button waits a moment, overlays are blocked, and nothing happens without your tap. The switch is runtime only (not saved on the router). If no interface is picked, the router was deleted or its certificate must be checked again, the dialog says so and offers to open Mesh.

**For launcher developers (router VPN).** Explicit intent to `com.victorious.mesh` / `com.tailscale.ipn.launch.RouterVpnActivity` with action `com.victorious.mesh.action.ROUTER_VPN_ON` or `com.victorious.mesh.action.ROUTER_VPN_OFF`. No permission, extras ignored, the user always confirms. Static shortcut ids: `router_vpn_on`, `router_vpn_off`. Separate from the mesh connect/disconnect contract.

### Quick Settings tile

Add the **Victorious Mesh** tile in Android Quick Settings to toggle the VPN without opening the app. You still need VPN permission from the first run. Extra tiles and a home-screen widget stay off until you turn them on under **Settings → Tiles & widget**.

### About

**Settings → About Victorious Mesh** shows the version (tap the version to copy the full string) and acknowledgements. A short note credits the open-source client this app is based on.

### Debug options

On **debug** builds only, Settings includes **MDM settings**, a list of work-policy values. Release builds do not show this.

### Help

This manual is also in the app: tap **Help** on the main screen, or **Settings → Help / Manual**.

### Coming soon

These are **not** in the app yet:

- **Ad blocker**
- **OpenWRT router dashboard**

## Permissions

Victorious Mesh asks for the following. Android's VPN permission is separate from the list in the app store page; you grant it in a system dialog.

| Permission | Why it is there |
|---|---|
| VPN service | Creates the one device-wide VPN so mesh traffic can flow. Without this, the app cannot connect. |
| Internet | Talks to your Headscale server and to other devices on the mesh. |
| Network state | Notices when Wi‑Fi or mobile data changes so the mesh can recover. |
| Wi‑Fi state | Lets the mesh see Wi‑Fi changes (declared for the VPN stack). |
| Change network state | Lets the VPN attach to the system network (declared for the VPN stack). |
| Notifications | Alerts for connection health, sign-in expiry, Mesh Drop, and the persistent mesh-proxy notification while that listener is on. You can leave the VPN status notification off in system settings. |
| Storage (Android 10 and older) | Saves incoming Mesh Drop files on older Android versions. |
| Boot completed | After you turn on Auto-connect, the app may try to start the last tunnel when the phone finishes booting. Android 12+ can still refuse that start. |
| Foreground service | Keeps the VPN running while the app is in the background. |
| Query all packages | Builds the list of installed apps for split tunneling. |
| Location (asked only when needed) | Per-network DNS only: Android shows the Wi-Fi name to apps with location permission. Asked only when you add a named Wi-Fi rule; never used for anything else. |
| Hide overlay windows | The launcher connect/disconnect confirm dialog hides other apps' overlays (Android 12+) so it cannot be tapped through. |

The VPN service itself is not exported to other apps. The connect / disconnect / exit-node broadcast receiver (`com.tailscale.ipn.CONNECT_VPN`, `DISCONNECT_VPN`, `USE_EXIT_NODE`) is protected by the signature permission `com.victorious.mesh.permission.CONTROL_VPN`, so only apps signed with this app's own key can send them. Automation apps such as Tasker can no longer use these broadcasts. A disconnect broadcast is also **refused while the kill switch is on and armed**: another app can never turn the kill switch off. The fleet bridge service *is* exported, but every call is checked (see Fleet integration). Android backup is turned **off** for this app.

## Fleet integration

The controller **droidcommand-AI** (`ai.droidcommand.app`) can:

- Read what this node supports
- Read connection status (running or stopped, control server URL, mesh IP addresses)
- Read a short **status tray** snapshot (`node.status.get`): mesh, VPN, and whether this app is alive. That answer does not include keys or IP addresses. The controller asks with a normal bridge request; turning the mesh off remotely still needs the on-phone tap, but this status read does not.
- **Export** this app's non-secret settings (`config.export`): control server URL, tunnel mode, ordinary prefs, and WireGuard profile names. Never keys, tokens, or passwords.
- **Import** a settings backup (`config.import`) after you tap Approve on this phone. A dry run only shows what would change. Import never turns on fleet remote control.
- Turn the mesh **on**
- Turn the mesh **off**
- Read this phone's mesh IPv4 and IPv6

It cannot read keys, auth keys, or other secrets. It cannot log you in. It cannot start or stop a WireGuard profile, and a settings import never copies WireGuard private keys.

**Victorious Browser** (`com.victorious.browser`) is a read-only fleet app. After you switch on **Allow fleet controller**, it may only ask for connection status and this phone's mesh IP. It cannot turn the mesh on or off, cannot read the status-tray snapshot, and cannot use the newer remote-control commands. Other operations are refused as not authorized. Mesh IP addresses are never written to logs or backups. **[not device-verified]**

**Fleet theme** is not a bridge operation. VictorLaunch publishes the palette; this app only reads it. See **Features → Fleet theme**. **[not device-verified]**

**While WireGuard mode is on:** `mesh.status` reports the mesh as down (`connected: false`, no mesh IPs). `mesh.up` is refused until you switch back to mesh mode in the app. `mesh.down` does not tear down the WireGuard tunnel. The status-tray snapshot also shows the mesh as down and the VPN as up (the WireGuard tunnel).

### External control is off by default

1. Open Victorious Mesh at least once and approve the Android VPN dialog.
2. Go to **Settings**.
3. Switch on **Allow fleet controller (droidcommand-AI)**.

Turn the same switch **off** at any time to block the controller again.

### Package and certificate allowlist

Only these packages are accepted, and only if they are signed with a pinned certificate (SHA-256):

| Package | Scope | Allowed certificates |
|---|---|---|
| `ai.droidcommand.app` | Full | Debug `88:00:51:A6:D9:5D:38:DD:8D:81:E1:93:1E:17:05:48:03:87:D5:93:C3:09:43:53:99:68:E6:EF:11:A0:C8:4D` and release `9E:A7:B3:14:94:5B:0A:62:97:15:6F:F7:06:E7:0C:0A:B1:B7:24:DE:06:D5:09:9C:A5:12:8A:B4:43:F7:2D:8D` |
| `ai.droidcommand.app.debug` | Full | The same two certificates |
| `com.victorious.browser` | Status and mesh IP only | Debug `2D:5D:9E:8B:53:8E:78:51:3D:B5:41:F4:DF:FD:67:BE:27:FF:EC:3F:37:EB:1A:D4:8D:77:83:AE:59:27:C3:E1` (release certificate not set yet) |

**Debug certificates are trusted in debug builds only.** Debug keystores are committed in public repos, so a release build trusts only the droidcommand-AI **release** certificate for `ai.droidcommand.app`. In release, `ai.droidcommand.app.debug` and `com.victorious.browser` (no release certificate yet) are not accepted. The same rule applies to the VictorLaunch theme pin: a release build has no VictorLaunch pin yet and keeps the built-in theme.

Anything else is rejected. Victorious Mesh is signed with its **own** key; it does not share a signing key with the controller.

### Destructive actions need on-phone confirmation

Remote control is gated on this phone:

- **Allowing control** is an on-phone Settings switch. Nothing remote can turn that switch on for you.
- **Turning the mesh on** from the controller is refused until you have opened this app and accepted the Android VPN permission dialog. That system dialog is the on-phone confirmation for handing the VPN slot to Victorious Mesh. It is also refused while a WireGuard profile is connected — you must tap **Switch back to mesh mode** (or disconnect WireGuard) on the phone first.
- **Turning the mesh off** from the newer remote-control commands needs a tap on this phone. You get a notification asking you to **Approve** or **Deny**. Until you approve it, the mesh stays up. A leftover older command can still turn the mesh off without that notification; if you do not want that, leave **Allow fleet controller** off. If WireGuard is already running, turning the mesh off does not stop the WireGuard tunnel.

Nothing in the controller's request — including any “trigger” or “already approved” flag — can skip that tap. The phone never auto-approves a remote turn-off.

### Remote-control envelope (v1.1)

The controller can send a newer kind of request on the same bridge. In plain language:

- It can ask what this phone allows (`capabilities.get`) even when the Settings switch is off. That answer is a list only; it does not turn the mesh on or off.
- It can ask for the status-tray snapshot (`node.status.get`) as its own read-only bridge request (with the same one-time, time-limited fields). That path does not go through the “turn the mesh off” confirmation. An older `remote.command` form still works as a compatible alias.
- It can export or import this app's settings as their own bridge requests (`config.export` / `config.import`), not as a remote command. Import without a dry run always asks you to Approve or Deny on this phone. A dry run only reports the planned diff.
- It can run one mesh action (`remote.command`) or a short list of steps (`macro.step` / `macro.run`). A “dry run” checks the list without doing anything.
- Each request is time-limited (up to five minutes) and can be used only once, so an old or copied command is rejected. A request stamped more than two minutes in the future is also rejected. A command that is a few minutes old is still accepted if it is inside its time limit.
- The command must name this phone. A blank or badly formed name is rejected as invalid. A well-formed name for some other phone is treated as not found. This phone, if the sender is not paired with it, is rejected as not paired.
- The phone decides who is allowed by looking at which app sent the message and how that app is signed. Fields inside the message never grant access.

The controller binds this app by package `com.victorious.mesh` plus the action `com.victorious.mesh.action.BRIDGE`. Debug and release share that package.

Technical field names, errors, and examples are in [FLEET_BRIDGE.md](FLEET_BRIDGE.md).

### How to export and import this app's settings

The fleet controller can ask this phone for a settings snapshot, or offer one
back. That snapshot is **this app only** (`com.victorious.mesh`). It includes
the Headscale / control URL, whether the tunnel is mesh or WireGuard, ordinary
prefs (corporate DNS, want-running, exit-node LAN access), and WireGuard
profile **names**. It does **not** include signing keys, Headscale or Tailscale
auth keys, node keys, WireGuard private or preshared keys, API tokens, or
passwords. If a backup would contain any of those names, the phone refuses it
instead of stripping them.

To restore:

1. The controller can ask for a **dry run** first. That returns a list of what
   would change and writes nothing.
2. A real import posts an **Approve fleet action?** notification. Tap
   **Approve** or **Deny** on this phone. Nothing in the request can skip that
   tap.
3. Choose how clashes are handled: **skip** (default — keep what is already on
   the phone), **overwrite** (take the backup's row), or **merge-by-id** (keep
   live rows and add missing ids).
4. After a restore, **Allow fleet controller** stays **off**. Import cannot
   turn remote control on.

A new WireGuard profile name in a backup does not create a working tunnel —
the private key is never in the file. You still add the `.conf` yourself
under **Settings → WireGuard**.

**[not device-verified]** The envelope, time checks, pairing errors, the Approve/Deny notification, the `node.status.get` snapshot, and settings export/import on a real phone have not been run.

## Troubleshooting and FAQ

**The app will not log in.** Set **Settings → Control server** to your Headscale URL on HTTPS port 443, save, then try **Log in** again.

**Android never asks for VPN permission, or start fails.** Another VPN is probably running. Turn it off (the app can open system VPN settings), then try **Connect** again.

**The switch does nothing.** Grant VPN permission from the main screen. If a work policy forces the VPN on, the switch may be disabled.

**No devices appear.** Confirm status is **Connected**, that other devices are on the same Headscale user/network, and wait a moment for the list to refresh. Try Search.

**Exit node or internet is blocked.** If an organization-chosen exit node is offline, internet traffic is blocked until that node is back or the policy changes.

**Mesh Drop will not save files.** Pick a Mesh Drop directory under **Settings → Permissions**. On older Android, allow storage.

**The fleet controller cannot connect.** Turn on **Allow fleet controller (droidcommand-AI)**. Confirm droidcommand-AI is the signed package on the allowlist. The controller must use this install's node id (`mesh-` plus 32 hex characters). Bind package `com.victorious.mesh` (debug and release share it) and action `com.victorious.mesh.action.BRIDGE`. If you never granted VPN permission, turning the mesh on remotely is refused. If a WireGuard profile is connected, the controller sees the mesh as down and cannot turn the mesh on until you switch back to mesh mode. If the controller asks to turn the mesh **off** and nothing happens, look for an **Approve fleet action?** notification on this phone.

**Why some code still says `com.tailscale.ipn`.** The install id and Gradle namespace (`R` / `BuildConfig`) are `com.victorious.mesh`. The Kotlin source package is still `com.tailscale.ipn` on purpose: a full rename would risk the gomobile `libtailscale` bindings and a large merge against upstream tailscale-android. That move is deferred.

**I turned the controller off but I still see a VPN.** The Settings switch only blocks *remote* control. Use the main-screen switch (or the Quick Settings tile) to stop the VPN yourself.

**Can I use this with a second VPN app?** Not at the same time. Android allows one VPN. Mesh and WireGuard inside this app also cannot run together.

**The mesh will not start, and I use WireGuard.** Open **Settings → WireGuard** and tap **Switch back to mesh mode** (or **Disconnect**), then connect the mesh from the main screen.

**The mesh proxy will not start.** Connect the mesh first (not WireGuard). The listener needs this phone's `100.x` address. Check the port is 1024–65535, and that username and password are both set or both empty. **[not device-verified]**

**Internet still bypasses my upstream proxy.** Advisory HTTP (Android 10+) is not forced. Turn on **Force all traffic** to send VPN TCP, public DNS, and IPv6 through the proxy. UDP still needs SOCKS5 UDP ASSOCIATE. If the proxy cannot carry IPv6, IPv6 is blocked instead of leaking. ICMP, Direct apps, and WireGuard mode are documented gaps. See **Settings → Proxy**.

**The kill switch is on but I still have internet after a drop.** Turn the main switch off only when you want to leave. Direct apps skip the VPN. If another VPN app took the slot, this app cannot hold it. Use Android **Always-on VPN** and **Block connections without VPN** for a system lock. **[not device-verified]**

**Auto-connect did not start after reboot.** Grant VPN permission once first. Android 12+ may block a start from boot — use **Always-on VPN**. The app does not start before the first unlock. **[not device-verified]**

**I cannot find the extra tiles or the widget.** Turn on **Settings → Tiles & widget**, then add them from the Quick Settings editor or the home-screen widget picker. The original Victorious Mesh tile is always available. **[not device-verified]**

**Mesh speed / health looks slow or only shows relay.** This is not an internet speed test. It reports mesh path quality and one disco ping to a peer. Relayed paths are expected when UDP is blocked. WireGuard mode reports mesh down. **[not device-verified]**

**The colors did not follow VictorLaunch.** This app only reads the fleet theme. If VictorLaunch is missing, this app is not pinned there, or the schema is not version 1, it stays on the built-in neon theme. Ask Victorious to **Trust installed fleet share apps**. **[not device-verified]**

**Is there an ad blocker or router dashboard?** Not yet — see **Coming soon**.

**Debug vs release.** Debug and release both install as `com.victorious.mesh`. Debug builds from CI share a fixed debug signature. Release builds use a separate key that is not stored in the project.

## Privacy and data handling

- **Diagnostic log upload is disabled.** The app does not send diagnostic logs to a remote log server. That path is switched off in the build (always reports logging as off; remote upload cannot be turned on). Logs that the VPN core writes stay on the device.
- **There is no in-app bug-report upload.** The old report screen is not linked from Settings, because it targeted that remote log server.
- **Keys stay on this device.** Login and node keys are stored in encrypted app storage. Extra hardware-backed keys use the Android Keystore when the phone supports it. Auth keys you paste are handed to the local VPN engine for login; they are not written to the Control server preference. WireGuard configs, including private keys, stay in the same encrypted on-device store and are not written to logs or error messages. Optional proxy usernames and passwords use that same encrypted store. Android backup for this app is off, so those secrets are not copied to cloud backup.
- **The fleet bridge** returns status and IP addresses only — never keys, tokens, or file contents. Mesh IP addresses are not written to logs or backups. Imported backups are refused if any JSON key (at any depth) is `ipv4`, `ipv6`, `ips`, `mesh.ip` or `mesh.ip.get`; those words used as values are fine.
- **What the intro text still says.** The first-run paragraph mentions that a name, device name, OS version, and IP are used to connect devices. That text is shown in the app; this build does not upload diagnostic logs, and your Headscale server is the control plane you configured.
- **Licensing.** Victorious Mesh is a modified open-source client (BSD-3-Clause). Credit to the original authors belongs in the license files (`LICENSE`, `NOTICE`, `PATENTS`) and on the About screen. This app is not affiliated with or endorsed by those original authors.
