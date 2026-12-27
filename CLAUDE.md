# CLAUDE.md — Victorious Mesh

Orientation for Claude Code and other coding agents. Read this first, then
[`ARCHITECTURE.md`](ARCHITECTURE.md) and the phase queue in [`ROADMAP.md`](ROADMAP.md).
User-facing behaviour is documented in [`docs/MANUAL.md`](docs/MANUAL.md) (also built into the
app as Help); fleet bridge details are in [`docs/FLEET_BRIDGE.md`](docs/FLEET_BRIDGE.md).

Part of the [Victorious Framework](https://victorious-framework.pages.dev) fleet. Written
2026-12-12 from the code on `main` at `8036a19`.

## Purpose

Victorious Mesh (`com.victorious.mesh`) is a mesh VPN for Android that connects to the owner's
own self-hosted Headscale server. It is a fork of
[tailscale/tailscale-android](https://github.com/tailscale/tailscale-android): a Go core
(`libtailscale/`, built into an AAR with gomobile) plus a Kotlin/Compose app (`android/`).
It also runs standalone WireGuard profiles, upstream proxies (HTTP/HTTPS/SOCKS5/Tor/I2P),
per-app routing, DNS tools, a leak checker, a mesh file share, Wake-on-LAN and a fleet bridge.

## Current phase

All feature work listed in the README is merged and CI-green, but **nothing has been run on a
real device or against a real Headscale server** (README "Testing status"). The published
`v0.1.0-debug` APK (2026-10-30, commit `7e85ccd`) is older than most features. Next items are
in `ROADMAP.md`; P0 is device verification, which only the owner can do.

## Fleet role

- Connection class: **EXTERNAL_NODE**. Controller: droidcommand-AI (`ai.droidcommand.app`).
- Transport: Android Messenger bridge, action `com.victorious.mesh.action.BRIDGE`.
- Protocol: shared fleet JSON envelope, `protocol_major` 1, `protocol_minor` 1.
- Pairing: caller package + signing-certificate SHA-256, checked on this side. Mesh keeps its
  **own** signing keys; it never shares the fleet release key. Victorious Browser is a
  read-only consumer (`mesh.status`, `mesh.ip` / `mesh.ip.get`).
- External control is **off by default** (Settings switch). Destructive ops need an on-phone tap.
- Mesh owns the one Android `VpnService` for the fleet; other fleet apps must not start their own VPN.

## Verified environment (read from the repo, not run here)

- Go: `go 1.27.1` (`go.mod`), gomobile installed by `scripts/build-aar.sh`.
- JDK 17 (CI), Gradle wrapper 9.6.0.
- Android SDK platform 36, build-tools 36.0.0, NDK `26.1.10909125`.
- `minSdk` 26, `compileSdk`/`targetSdk` from `androidApiLevel=36` in `android/gradle.properties`.
- `versionCode`/`versionName` are computed from git history (`mkversion`); CI checks out with
  `fetch-depth: 0` for that reason.
- ABIs: arm64-v8a, armeabi-v7a.

## Build / test

```sh
export ANDROID_HOME=/path/to/android-sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/26.1.10909125
go test $(go list ./libtailscale/... | grep -v '/libtailscale$')   # pure-Go packages
./scripts/build-aar.sh                                             # -> android/libs/libtailscale.aar
cd android
./gradlew assembleDebug                                            # android/build/outputs/apk/debug/
./gradlew testDebugUnitTest                                        # JVM unit tests
```

The root `libtailscale` package itself needs the gomobile build; only its sub-packages run
under plain `go test`. Debug builds sign with the committed public key
`android/keystore/victorious-mesh-debug.jks`; release keys come only from CI secrets.

## CI

- `.github/workflows/android.yml` ("Android CI"): push and PR to `main`. Runs the pure-Go tests,
  builds the AAR, `assembleDebug`, `testDebugUnitTest`, and uploads the
  `victorious-mesh-debug-apk` artifact. Green on `main` as of 2026-11-30.
- `.github/workflows/release.yml`: manual (`workflow_dispatch`) only. Releases are the owner's call.
- `.github/workflows/fdroid-ping.yml`: fleet F-Droid index ping.

## Architecture boundaries

- Kotlin source keeps the upstream package `com.tailscale.ipn`; product identity is the
  `applicationId`/`namespace` `com.victorious.mesh`. Do not mass-rename packages.
- New Victorious features go in their own packages (`fleet/`, `proxy/`, `routing/`, `dns/`,
  `killswitch/`, `wireguard/`, `share/`, `wol/`, …) and, on the Go side, their own
  `libtailscale/<pkg>` sub-packages with plain `go test` coverage.
- Policy precedence for routing/proxy/DNS is decided in one place: `libtailscale/netpolicy`.
- Reuse the existing proxy stack (`libtailscale/meshproxy`, `upstreamproxy`). Do not add a second one.
- Keep upstream attribution intact: `LICENSE`, `PATENTS`, `NOTICE`, license headers
  (`scripts/check_license_headers.sh`).

## Security invariants (do not weaken)

1. No default control server and no Tailscale account. The server must be HTTPS on port 443.
2. Diagnostic log upload stays permanently disabled.
3. Keys and saved credentials live in encrypted storage; Android backup is off.
4. Every optional feature is **off by default**.
5. Fleet bridge: off by default, callers pinned by package + certificate, destructive ops need an
   on-phone confirm, `config.import` never enables remote control.
6. Forced upstream proxy fails closed by default, DNS included; Tor/I2P never fall back to direct.
7. Certificate failures are never retried in plaintext; there is no "insecure" option.
8. Connection log holds no IP addresses and is size-capped.
9. No release signing keys or passwords in Git.

## Working method

- One pull request per roadmap item. Docs (MANUAL, CHANGELOG, this file, `ROADMAP.md`) change in
  the same PR as the code.
- State plainly what was **not** run (device, Headscale server, release build). Mark user-facing
  claims **[not device-verified]** until the owner reports a phone result.
- Do not merge, publish releases or change the fleet allowlist without the owner's explicit OK.

---
_Victorious Framework · Victorious Mesh_

## Standing documentation rule

Whenever you add a feature, add new code, or merge a PR that changes behavior in this repo, you MUST:

1. Update this repo's README to mirror the change, so a reader knows what the project does now.
2. Record the change for the Fleet Guide handbook (the offline fleet to-do manual maintained by the Fleet Guide bot), so the handbook stays current.

Shared fleet standard: [victorious-fleet CLAUDE.md](https://github.com/Victorious93/victorious-fleet/blob/main/CLAUDE.md) and [fleet-manifest ROADMAP.md](https://github.com/Victorious93/fleet-manifest/blob/main/ROADMAP.md).
