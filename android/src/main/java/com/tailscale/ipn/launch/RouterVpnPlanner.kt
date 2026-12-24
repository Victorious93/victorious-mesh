// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.launch

import com.tailscale.ipn.router.RouterChange
import com.tailscale.ipn.router.RouterLauncherTarget
import com.tailscale.ipn.router.RouterProfile

enum class RouterVpnAction {
  ON,
  OFF,
}

/** What the router VPN confirm screen shows. */
sealed class RouterVpnScreen {
  /** No router VPN chosen yet in Router dashboard → Controls. */
  data object NotSetUp : RouterVpnScreen()

  /** The chosen router was deleted, or its certificate must be checked again. */
  data class NeedsDashboard(val reason: String) : RouterVpnScreen()

  /** Ready to ask: [change] runs only after the owner taps confirm. */
  data class Ask(val router: RouterProfile, val change: RouterChange) : RouterVpnScreen()
}

/**
 * Router VPN switch for launchers (VictorLaunch). Contract (do not change):
 * shortcut ids [SHORTCUT_ON]/[SHORTCUT_OFF], actions [ACTION_ON]/[ACTION_OFF],
 * handled by RouterVpnActivity. Same rules as the mesh shortcuts: extras are
 * ignored and nothing happens without a tap in Mesh's own dialog.
 */
object RouterVpnPlanner {
  const val ACTION_ON = "com.victorious.mesh.action.ROUTER_VPN_ON"
  const val ACTION_OFF = "com.victorious.mesh.action.ROUTER_VPN_OFF"
  const val SHORTCUT_ON = "router_vpn_on"
  const val SHORTCUT_OFF = "router_vpn_off"

  fun parse(action: String?): RouterVpnAction? =
      when (action) {
        ACTION_ON -> RouterVpnAction.ON
        ACTION_OFF -> RouterVpnAction.OFF
        else -> null
      }

  fun canConfirm(shownForMs: Long): Boolean = MeshControlPlanner.canConfirm(shownForMs)

  fun screen(action: RouterVpnAction, target: RouterLauncherTarget?, router: RouterProfile?): RouterVpnScreen {
    if (target == null) return RouterVpnScreen.NotSetUp
    if (router == null) return RouterVpnScreen.NeedsDashboard("the router chosen for the VPN switch was deleted")
    if (router.isHttps && router.pinSha256.isEmpty())
        return RouterVpnScreen.NeedsDashboard("${router.name}'s certificate must be checked again")
    return RouterVpnScreen.Ask(router, RouterChange.vpn(target.iface, up = action == RouterVpnAction.ON))
  }
}
