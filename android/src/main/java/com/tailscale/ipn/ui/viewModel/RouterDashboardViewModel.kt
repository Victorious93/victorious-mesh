// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.ui.viewModel

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.tailscale.ipn.App
import com.tailscale.ipn.killswitch.KillSwitchStore
import com.tailscale.ipn.router.RouterChange
import com.tailscale.ipn.router.RouterControls
import com.tailscale.ipn.router.RouterLauncherTarget
import com.tailscale.ipn.router.RouterPlan
import com.tailscale.ipn.router.RouterPlanner
import com.tailscale.ipn.router.RouterProbe
import com.tailscale.ipn.router.RouterProfile
import com.tailscale.ipn.router.RouterResult
import com.tailscale.ipn.router.RouterStatus
import com.tailscale.ipn.router.RouterStore
import com.tailscale.ipn.ui.util.set
import com.tailscale.ipn.wireguard.EncryptedPrefsSecretStore
import kotlin.concurrent.thread
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import libtailscale.Libtailscale

/**
 * Router dashboard. Nothing runs in the background: the router is contacted
 * only when the owner taps a button. A change is first planned (nothing
 * changes), shown to the owner, and applied only after they tap Apply.
 */
class RouterDashboardViewModel(app: Application) : AndroidViewModel(app) {
  private val store = RouterStore(EncryptedPrefsSecretStore(App.get().getEncryptedPrefs()))

  val routers: StateFlow<List<RouterProfile>> = MutableStateFlow(store.list())
  val message: StateFlow<String?> = MutableStateFlow(null)
  /** Certificate read by the last probe, waiting for the owner to confirm. */
  val pendingProbe: StateFlow<Pair<String, RouterProbe>?> = MutableStateFlow(null)
  val statuses: StateFlow<Map<String, RouterStatus>> = MutableStateFlow(emptyMap())
  val busy: StateFlow<String?> = MutableStateFlow(null)
  val controls: StateFlow<Map<String, RouterControls>> = MutableStateFlow(emptyMap())
  /** A checked change waiting for the owner's Apply tap. */
  val pendingPlan: StateFlow<Pair<String, RouterPlan>?> = MutableStateFlow(null)
  /** The interface the launcher's Router VPN on/off shortcuts switch. */
  val launcherTarget: StateFlow<RouterLauncherTarget?> = MutableStateFlow(store.launcherTarget())

  fun useForLauncherSwitch(id: String, iface: String) {
    val p = store.get(id) ?: return
    if (store.setLauncherTarget(id, iface)) {
      launcherTarget.set(store.launcherTarget())
      message.set("Router VPN on/off shortcuts now switch $iface on ${p.name}. They always ask first.")
    }
  }

  private fun meshUp(): Boolean = App.get().getAppScopedViewModel().vpnActive.value

  private fun killSwitchBlocking(): Boolean {
    val ks = KillSwitchStore.fromApp().config()
    return ks.enabled && ks.armed && !meshUp()
  }

  /** [password] null or blank while editing keeps the saved one. */
  fun save(p: RouterProfile, password: String): Boolean {
    RouterPlanner.problem(p)?.let {
      message.set("Not saved: $it")
      return false
    }
    val isNew = p.id.isBlank() || store.get(p.id) == null
    if (isNew && password.isEmpty()) {
      message.set("Not saved: password is empty")
      return false
    }
    store.get(p.id)?.let { logoutLater(it) }
    val saved = store.save(p, password.ifEmpty { null })
    routers.set(store.list())
    statuses.set(statuses.value - saved.id)
    message.set(
        if (saved.isHttps && saved.pinSha256.isEmpty()) "Saved ${saved.name}. Next: tap Check certificate."
        else "Saved ${saved.name}")
    return true
  }

  fun delete(id: String) {
    store.get(id)?.let { logoutLater(it) }
    store.delete(id)
    routers.set(store.list())
    launcherTarget.set(store.launcherTarget())
    statuses.set(statuses.value - id)
    controls.set(controls.value - id)
    if (pendingProbe.value?.first == id) pendingProbe.set(null)
    if (pendingPlan.value?.first == id) pendingPlan.set(null)
  }

  /** Reads the certificate only: no request, user name or password is sent. */
  fun probe(id: String) {
    val p = store.get(id) ?: return
    RouterPlanner.blockedNow(p, killSwitchBlocking())?.let {
      message.set("Not checked: $it")
      return
    }
    busy.set(id)
    viewModelScope.launch(Dispatchers.IO) {
      val r = RouterResult.parse(Libtailscale.routerProbe(RouterPlanner.targetJson(p, pinOverride = "")))
      busy.set(null)
      val probe = r.probe
      when {
        !r.ok || probe == null -> message.set("Not reachable: ${r.error}")
        !probe.encrypted -> message.set("${p.name} answers on plain HTTP. The password would cross your network unencrypted.")
        else -> {
          pendingProbe.set(id to probe)
          message.set(null)
        }
      }
    }
  }

  fun trustPendingPin() {
    val (id, probe) = pendingProbe.value ?: return
    val old = store.get(id)
    old?.let { logoutLater(it) }
    val updated = store.setPin(id, probe.fingerprint)
    pendingProbe.set(null)
    routers.set(store.list())
    message.set(if (updated != null) "Certificate saved for ${updated.name}." else "Not saved: fingerprint looks wrong")
  }

  fun dismissProbe() = pendingProbe.set(null)

  fun refresh(id: String) {
    val p = store.get(id) ?: return
    val password = ready(p, "refreshed") ?: return
    busy.set(id)
    viewModelScope.launch(Dispatchers.IO) {
      val r = RouterResult.parse(Libtailscale.routerStatus(RouterPlanner.targetJson(p), password))
      busy.set(null)
      val st = r.status
      if (r.ok && st != null) {
        statuses.set(statuses.value + (id to st))
        message.set(null)
      } else message.set(failText(p, r))
    }
  }

  /** Common checks before talking to the router; null when it may go ahead. */
  private fun ready(p: RouterProfile, verb: String): String? {
    if (p.isHttps && p.pinSha256.isEmpty()) {
      message.set("Check and save ${p.name}'s certificate first.")
      return null
    }
    RouterPlanner.blockedNow(p, killSwitchBlocking())?.let {
      message.set("Not $verb: $it")
      return null
    }
    val password = store.password(p.id)
    if (password == null) message.set("No saved password for ${p.name}. Edit it and type the password.")
    return password
  }

  private fun failText(p: RouterProfile, r: RouterResult): String =
      if (r.stage == "pin")
          "${p.name}: ${r.error}. Nothing was sent. If you changed the router's certificate, tap Check certificate again."
      else "${p.name}: ${r.error}"

  fun loadControls(id: String) {
    val p = store.get(id) ?: return
    val password = ready(p, "read") ?: return
    busy.set(id)
    viewModelScope.launch(Dispatchers.IO) {
      val r = RouterResult.parse(Libtailscale.routerControls(RouterPlanner.targetJson(p), password))
      busy.set(null)
      val c = r.controls
      if (r.ok && c != null) {
        controls.set(controls.value + (id to c))
        message.set(null)
      } else message.set(failText(p, r))
    }
  }

  fun hideControls(id: String) = controls.set(controls.value - id)

  /** Checks the change against the router and shows it. Nothing changes yet. */
  fun plan(id: String, change: RouterChange) {
    val p = store.get(id) ?: return
    val password = ready(p, "checked") ?: return
    busy.set(id)
    viewModelScope.launch(Dispatchers.IO) {
      val r = RouterResult.parse(Libtailscale.routerPlan(RouterPlanner.targetJson(p), password, change.toJson()))
      busy.set(null)
      val plan = r.plan
      if (r.ok && plan != null) {
        pendingPlan.set(id to plan)
        message.set(null)
      } else message.set(failText(p, r))
    }
  }

  fun dismissPlan() = pendingPlan.set(null)

  /** Called only from the Apply button of the plan dialog. */
  fun applyPendingPlan() {
    val (id, plan) = pendingPlan.value ?: return
    pendingPlan.set(null)
    val p = store.get(id) ?: return
    val password = ready(p, "applied") ?: return
    busy.set(id)
    if (plan.persistent) message.set("Applying. Mesh will keep trying to reach ${p.name} for up to ${plan.rollbackSeconds} seconds…")
    viewModelScope.launch(Dispatchers.IO) {
      val r = RouterResult.parse(Libtailscale.routerApply(RouterPlanner.targetJson(p), password, plan.change.toJson()))
      busy.set(null)
      val a = r.applied
      message.set(if (r.ok && a != null) "${p.name}: ${a.message}" else failText(p, r))
      if (r.ok) {
        // Read the result back from the router.
        launch { reloadQuietly(p, password) }
      }
    }
  }

  private fun reloadQuietly(p: RouterProfile, password: String) {
    val r = RouterResult.parse(Libtailscale.routerControls(RouterPlanner.targetJson(p), password))
    r.controls?.let { controls.set(controls.value + (p.id to it)) }
  }

  /** Ends the router session off the main thread (it is a network call). */
  private fun logoutLater(p: RouterProfile) {
    val target = RouterPlanner.targetJson(p)
    thread(name = "router-logout", isDaemon = true) { runCatching { Libtailscale.routerLogout(target) } }
  }

  override fun onCleared() {
    thread(name = "router-logout", isDaemon = true) { runCatching { Libtailscale.routerLogoutAll() } }
    super.onCleared()
  }
}
