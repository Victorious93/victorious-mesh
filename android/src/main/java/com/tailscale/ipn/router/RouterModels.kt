// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.router

import com.tailscale.ipn.wireguard.SecretStore
import java.util.UUID
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

/** How the phone reaches the router. Wire names match the Go core. */
@Serializable
enum class RouterRoute(val wire: String) {
  /** The Wi-Fi this phone is on, outside the VPN (LAN addresses only). */
  @SerialName("lan") LAN("lan"),
  /** Through the VPN: a mesh address, or a LAN behind a subnet router. */
  @SerialName("mesh") MESH("mesh"),
}

/** A saved router. The password is stored separately (see [RouterStore]). */
@Serializable
data class RouterProfile(
    val id: String = "",
    val name: String = "",
    /** https://192.168.1.1 or http://192.168.1.1:80/ubus. */
    val url: String = "",
    val route: RouterRoute = RouterRoute.LAN,
    val username: String = "root",
    /** SHA-256 certificate fingerprint the owner confirmed (https only). */
    val pinSha256: String = "",
) {
  val isHttps: Boolean
    get() = !url.trim().startsWith("http://", ignoreCase = true)
}

/** Wire form passed to the Go core (no password). */
@Serializable
data class RouterTargetJson(
    val url: String,
    val route: String,
    val username: String,
    @SerialName("pin_sha256") val pinSha256: String = "",
)

object RouterPlanner {
  private val json = Json { encodeDefaults = true }

  fun targetJson(p: RouterProfile, pinOverride: String? = null): String =
      json.encodeToString(
          RouterTargetJson.serializer(),
          RouterTargetJson(p.url.trim(), p.route.wire, p.username.trim(), (pinOverride ?: p.pinSha256).trim()))

  /** Checks that need no network. The Go core checks the address itself. */
  fun problem(p: RouterProfile): String? {
    if (p.name.isBlank()) return "name is empty"
    if (p.url.isBlank()) return "router address is empty (for example https://192.168.1.1)"
    if (p.username.isBlank()) return "user name is empty (usually root)"
    if (p.url.contains('@')) return "do not put a user name or password in the address"
    return null
  }

  /** Same layout as `openssl x509 -fingerprint -sha256`, for comparing by eye. */
  fun normalizePin(raw: String): String? {
    val hex = raw.trim().replace(":", "").replace(" ", "").uppercase()
    if (hex.length != 64 || hex.any { it !in "0123456789ABCDEF" }) return null
    return hex.chunked(2).joinToString(":")
  }

  /** Lan-route traffic leaves outside the VPN, so it waits while the kill switch holds traffic. */
  fun blockedNow(p: RouterProfile, killSwitchBlocking: Boolean): String? =
      if (p.route == RouterRoute.LAN && killSwitchBlocking)
          "kill switch is blocking traffic until the mesh is back"
      else null
}

/** The router VPN interface that launcher shortcuts switch. */
@Serializable
data class RouterLauncherTarget(
    @SerialName("router_id") val routerId: String,
    @SerialName("interface") val iface: String,
)

/** Profiles and passwords, both in the encrypted store (never backed up). */
class RouterStore(private val store: SecretStore) {
  private val json = Json { ignoreUnknownKeys = true }

  fun list(): List<RouterProfile> {
    val raw = store.get(KEY) ?: return emptyList()
    return runCatching { json.decodeFromString(ListSerializer(RouterProfile.serializer()), raw) }
        .getOrDefault(emptyList())
  }

  fun get(id: String): RouterProfile? = list().firstOrNull { it.id == id }

  /**
   * Saves [p]. When the address, route or user name changed, the saved
   * certificate fingerprint is dropped so it must be checked again.
   */
  fun save(p: RouterProfile, password: String?): RouterProfile {
    val old = if (p.id.isBlank()) null else get(p.id)
    var clean =
        p.copy(
            id = p.id.ifBlank { UUID.randomUUID().toString() },
            name = p.name.trim(),
            url = p.url.trim(),
            username = p.username.trim(),
            pinSha256 = RouterPlanner.normalizePin(p.pinSha256) ?: "",
        )
    if (old != null && (old.url != clean.url || old.route != clean.route) && clean.pinSha256 == old.pinSha256) {
      clean = clean.copy(pinSha256 = "")
    }
    if (!clean.isHttps) clean = clean.copy(pinSha256 = "")
    write(list().filterNot { it.id == clean.id } + clean)
    if (password != null) store.put(pwKey(clean.id), password)
    return clean
  }

  fun setPin(id: String, pin: String): RouterProfile? {
    val p = get(id) ?: return null
    val n = RouterPlanner.normalizePin(pin) ?: return null
    val updated = p.copy(pinSha256 = n)
    write(list().map { if (it.id == id) updated else it })
    return updated
  }

  fun password(id: String): String? = store.get(pwKey(id))

  fun delete(id: String) {
    write(list().filterNot { it.id == id })
    store.remove(pwKey(id))
    if (launcherTarget()?.routerId == id) store.remove(LAUNCHER_KEY)
  }

  fun launcherTarget(): RouterLauncherTarget? =
      store.get(LAUNCHER_KEY)?.let { raw -> runCatching { json.decodeFromString(RouterLauncherTarget.serializer(), raw) }.getOrNull() }

  /** Only a saved router and a plain interface name are accepted. */
  fun setLauncherTarget(routerId: String, iface: String): Boolean {
    if (get(routerId) == null || !Regex("^[A-Za-z0-9_]{1,64}$").matches(iface)) return false
    store.put(LAUNCHER_KEY, json.encodeToString(RouterLauncherTarget.serializer(), RouterLauncherTarget(routerId, iface)))
    return true
  }

  fun clearLauncherTarget() = store.remove(LAUNCHER_KEY)

  private fun write(l: List<RouterProfile>) =
      store.put(KEY, json.encodeToString(ListSerializer(RouterProfile.serializer()), l))

  companion object {
    const val KEY = "router.profiles"
    const val LAUNCHER_KEY = "router.launcher.target"

    fun pwKey(id: String) = "router.password.$id"
  }
}

// ---- Results from the Go core ------------------------------------------

@Serializable
data class RouterProbe(
    val encrypted: Boolean = false,
    val fingerprint: String = "",
    val subject: String = "",
    val issuer: String = "",
    @SerialName("not_after") val notAfter: String = "",
    @SerialName("self_signed") val selfSigned: Boolean = false,
    @SerialName("matches_saved") val matchesSaved: Boolean = false,
)

@Serializable
data class RouterRelease(
    val distribution: String = "",
    val version: String = "",
    val revision: String = "",
    val target: String = "",
    val description: String = "",
)

@Serializable
data class RouterBoard(
    val hostname: String = "",
    val model: String = "",
    @SerialName("board_name") val boardName: String = "",
    val kernel: String = "",
    val release: RouterRelease = RouterRelease(),
)

@Serializable
data class RouterMemory(
    val total: Long = 0,
    val free: Long = 0,
    val available: Long = 0,
    val buffered: Long = 0,
    val cached: Long = 0,
)

@Serializable
data class RouterSystem(
    val uptime: Long = 0,
    val load: List<Long> = emptyList(),
    val memory: RouterMemory = RouterMemory(),
)

@Serializable
data class RouterInterface(
    val name: String = "",
    val up: Boolean = false,
    val proto: String = "",
    val device: String = "",
    val uptime: Long = 0,
    val ipv4: List<String> = emptyList(),
    val ipv6: List<String> = emptyList(),
)

@Serializable
data class RouterStatus(
    val board: RouterBoard? = null,
    val system: RouterSystem? = null,
    val interfaces: List<RouterInterface> = emptyList(),
    val errors: Map<String, String> = emptyMap(),
)

@Serializable
data class RouterWifiNetwork(
    val section: String = "",
    val ssid: String = "",
    val mode: String = "",
    val network: String = "",
    val encryption: String = "",
    val disabled: Boolean = false,
)

@Serializable
data class RouterRadio(
    val name: String = "",
    val band: String = "",
    val channel: String = "",
    val htmode: String = "",
    val disabled: Boolean = false,
    val networks: List<RouterWifiNetwork> = emptyList(),
)

@Serializable
data class RouterZone(
    val name: String = "",
    val input: String = "",
    val output: String = "",
    val forward: String = "",
    val masq: Boolean = false,
    val network: List<String> = emptyList(),
)

@Serializable
data class RouterPortForward(
    val section: String = "",
    val name: String = "",
    val proto: String = "",
    @SerialName("src_dport") val srcDport: String = "",
    @SerialName("dest_ip") val destIp: String = "",
    @SerialName("dest_port") val destPort: String = "",
    val enabled: Boolean = true,
)

@Serializable
data class RouterFirewall(
    val zones: List<RouterZone> = emptyList(),
    val forwards: List<RouterPortForward> = emptyList(),
)

@Serializable
data class RouterControls(
    val vpn: List<RouterInterface> = emptyList(),
    val radios: List<RouterRadio> = emptyList(),
    val firewall: RouterFirewall? = null,
    val errors: Map<String, String> = emptyMap(),
)

/** One change the owner can ask for. Kinds match the Go core. */
@Serializable
data class RouterChange(val kind: String, val target: String) {
  fun toJson(): String = Json.encodeToString(RouterChange.serializer(), this)

  companion object {
    fun vpn(name: String, up: Boolean) = RouterChange(if (up) "vpn_up" else "vpn_down", name)

    fun radio(name: String, on: Boolean) = RouterChange(if (on) "radio_on" else "radio_off", name)
  }
}

@Serializable
data class RouterPlan(
    val change: RouterChange = RouterChange("", ""),
    val summary: String = "",
    val persistent: Boolean = false,
    @SerialName("rollback_seconds") val rollbackSeconds: Int = 0,
    val warning: String = "",
)

@Serializable
data class RouterApplyResult(
    val applied: Boolean = false,
    val confirmed: Boolean = false,
    @SerialName("rolled_back") val rolledBack: Boolean = false,
    val message: String = "",
    @SerialName("rollback_seconds") val rollbackSeconds: Int = 0,
)

@Serializable
data class RouterResult(
    val ok: Boolean = false,
    val stage: String = "",
    val error: String = "",
    val probe: RouterProbe? = null,
    val status: RouterStatus? = null,
    val controls: RouterControls? = null,
    val plan: RouterPlan? = null,
    val applied: RouterApplyResult? = null,
) {
  companion object {
    private val json = Json { ignoreUnknownKeys = true }

    fun parse(raw: String): RouterResult =
        runCatching { json.decodeFromString(serializer(), raw) }
            .getOrElse { RouterResult(ok = false, stage = "call", error = "unreadable answer from the router module") }
  }
}

/** Plain-language formatting for the dashboard. */
object RouterFormat {
  fun uptime(seconds: Long): String {
    if (seconds <= 0) return "—"
    val d = seconds / 86_400
    val h = (seconds % 86_400) / 3_600
    val m = (seconds % 3_600) / 60
    return when {
      d > 0 -> "${d}d ${h}h"
      h > 0 -> "${h}h ${m}m"
      else -> "${m}m"
    }
  }

  /** Linux load averages arrive scaled by 65536. */
  fun load(raw: List<Long>): String =
      if (raw.isEmpty()) "—" else raw.take(3).joinToString(" ") { String.format(java.util.Locale.US, "%.2f", it / 65536.0) }

  fun memory(m: RouterMemory): String {
    if (m.total <= 0) return "—"
    val free = if (m.available > 0) m.available else m.free
    val usedPct = ((m.total - free) * 100 / m.total).coerceIn(0, 100)
    return "$usedPct% used of ${m.total / (1024 * 1024)} MB"
  }
}
