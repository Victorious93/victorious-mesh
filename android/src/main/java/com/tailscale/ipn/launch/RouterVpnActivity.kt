// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.launch

import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.os.SystemClock
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.tailscale.ipn.App
import com.tailscale.ipn.MainActivity
import com.tailscale.ipn.killswitch.KillSwitchStore
import com.tailscale.ipn.router.RouterPlanner
import com.tailscale.ipn.router.RouterResult
import com.tailscale.ipn.router.RouterStore
import com.tailscale.ipn.ui.theme.AppTheme
import com.tailscale.ipn.wireguard.EncryptedPrefsSecretStore
import com.victorious.mesh.R
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import libtailscale.Libtailscale

/**
 * Router VPN on/off for launchers (VictorLaunch). Exported with no
 * permission, like MeshControlActivity, so it never acts on its own: it
 * ignores every extra, always shows Mesh's own dialog naming the router and
 * interface, and only a tap on the confirm button brings the interface up or
 * down. The interface is the one the owner picked in Router dashboard.
 */
class RouterVpnActivity : ComponentActivity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    window.decorView.filterTouchesWhenObscured = true
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      runCatching { window.setHideOverlayWindows(true) }
    }
    show(intent)
  }

  override fun onNewIntent(intent: Intent) {
    super.onNewIntent(intent)
    setIntent(intent)
    show(intent)
  }

  private fun show(intent: Intent?) {
    val action = RouterVpnPlanner.parse(intent?.action)
    if (action == null) {
      finish()
      return
    }
    val store = RouterStore(EncryptedPrefsSecretStore(App.get().getEncryptedPrefs()))
    val target = store.launcherTarget()
    val router = target?.let { store.get(it.routerId) }
    val screen = RouterVpnPlanner.screen(action, target, router)
    val shownAt = SystemClock.elapsedRealtime()
    val on = action == RouterVpnAction.ON

    setContent {
      AppTheme {
        var armed by remember(shownAt) { mutableStateOf(false) }
        var working by remember(shownAt) { mutableStateOf(false) }
        var result by remember(shownAt) { mutableStateOf<String?>(null) }
        val scope = rememberCoroutineScope()
        LaunchedEffect(shownAt) {
          delay(MeshControlPlanner.CONFIRM_DELAY_MS)
          armed = RouterVpnPlanner.canConfirm(SystemClock.elapsedRealtime() - shownAt)
        }
        AlertDialog(
            onDismissRequest = { if (!working) finish() },
            containerColor = MaterialTheme.colorScheme.surface,
            titleContentColor = MaterialTheme.colorScheme.primary,
            textContentColor = MaterialTheme.colorScheme.onSurface,
            title = {
              Text(stringResource(if (on) R.string.routervpn_on_title else R.string.routervpn_off_title), fontWeight = FontWeight.Bold)
            },
            text = {
              Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                when (screen) {
                  is RouterVpnScreen.NotSetUp -> Text(stringResource(R.string.routervpn_not_set_up))
                  is RouterVpnScreen.NeedsDashboard -> Text(stringResource(R.string.routervpn_needs_dashboard, screen.reason))
                  is RouterVpnScreen.Ask ->
                      Text(
                          stringResource(
                              if (on) R.string.routervpn_on_body else R.string.routervpn_off_body,
                              screen.change.target,
                              screen.router.name))
                }
                if (working) Text(stringResource(R.string.router_working))
                result?.let { Text(it, color = MaterialTheme.colorScheme.secondary) }
              }
            },
            confirmButton = {
              when {
                result != null -> TextButton(onClick = { finish() }) { Text(stringResource(R.string.meshctl_ok)) }
                screen !is RouterVpnScreen.Ask ->
                    TextButton(
                        onClick = {
                          startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                          finish()
                        }) {
                          Text(stringResource(R.string.routervpn_open_mesh))
                        }
                else ->
                    TextButton(
                        enabled = armed && !working,
                        border = BorderStroke(1.dp, MaterialTheme.colorScheme.primary),
                        onClick = {
                          working = true
                          scope.launch {
                            result = withContext(Dispatchers.IO) { run(screen, store) }
                            working = false
                          }
                        },
                    ) {
                      Text(stringResource(if (on) R.string.routervpn_on else R.string.routervpn_off))
                    }
              }
            },
            dismissButton = {
              if (result == null && !working) TextButton(onClick = { finish() }) { Text(stringResource(R.string.meshctl_cancel)) }
            },
        )
      }
    }
  }

  /** Runs only from the confirm button. Returns the line to show. */
  private fun run(screen: RouterVpnScreen.Ask, store: RouterStore): String {
    val p = screen.router
    val meshUp = runCatching { App.get().getAppScopedViewModel().vpnActive.value }.getOrDefault(false)
    val ks = runCatching { KillSwitchStore.fromApp().config() }.getOrNull()
    RouterPlanner.blockedNow(p, ks != null && ks.enabled && ks.armed && !meshUp)?.let { return "Not changed: $it" }
    val password = store.password(p.id) ?: return "No saved password for ${p.name}. Open Router dashboard and edit it."
    val r = RouterResult.parse(Libtailscale.routerApply(RouterPlanner.targetJson(p), password, screen.change.toJson()))
    val a = r.applied
    return if (r.ok && a != null) a.message else "${p.name}: ${r.error}"
  }
}
