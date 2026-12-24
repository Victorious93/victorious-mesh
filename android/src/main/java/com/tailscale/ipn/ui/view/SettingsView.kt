// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.ui.view

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.tooling.preview.Preview
import androidx.lifecycle.viewmodel.compose.viewModel
import com.victorious.mesh.BuildConfig
import com.victorious.mesh.R
import com.tailscale.ipn.fleet.FleetSettings
import com.tailscale.ipn.mdm.AlwaysNeverUserDecides
import com.tailscale.ipn.mdm.MDMSettings
import com.tailscale.ipn.mdm.ShowHide
import com.tailscale.ipn.ui.Links
import com.tailscale.ipn.ui.theme.link
import com.tailscale.ipn.ui.theme.listItem
import com.tailscale.ipn.ui.util.AndroidTVUtil
import com.tailscale.ipn.ui.util.AndroidTVUtil.isAndroidTV
import com.tailscale.ipn.ui.util.AppVersion
import com.tailscale.ipn.ui.util.Lists
import com.tailscale.ipn.ui.util.set
import com.tailscale.ipn.ui.viewModel.AppViewModel
import com.tailscale.ipn.ui.viewModel.SettingsNav
import com.tailscale.ipn.ui.viewModel.SettingsViewModel

@Composable
fun SettingsView(
    settingsNav: SettingsNav,
    viewModel: SettingsViewModel = viewModel(),
    appViewModel: AppViewModel = viewModel(),
) {
  val handler = LocalUriHandler.current

  val user by viewModel.loggedInUser.collectAsState()
  val isAdmin by viewModel.isAdmin.collectAsState()
  val managedByOrganization by viewModel.managedByOrganization.collectAsState()
  val tailnetLockEnabled by viewModel.tailNetLockEnabled.collectAsState()
  val corpDNSEnabled by viewModel.corpDNSEnabled.collectAsState()
  val isVPNPrepared by appViewModel.vpnPrepared.collectAsState()
  val showTailnetLock by MDMSettings.manageTailnetLock.flow.collectAsState()
  val useTailscaleSubnets by MDMSettings.useTailscaleSubnets.flow.collectAsState()
  val isClientRemoteLoggingEnabled by viewModel.isClientRemoteLoggingEnabled.collectAsState()
  var showDisableLoggingDialog by remember { mutableStateOf(false) }

  Scaffold(
      topBar = {
        Header(titleRes = R.string.settings_title, onBack = settingsNav.onNavigateBackHome)
      }
  ) { innerPadding ->
    Column(modifier = Modifier.padding(innerPadding).verticalScroll(rememberScrollState())) {
      if (isVPNPrepared) {
        UserView(
            profile = user,
            actionState = UserActionState.NAV,
            onClick = settingsNav.onNavigateToUserSwitcher,
        )
      }

      Lists.SectionDivider()
      Setting.Text(
          R.string.vm_control_server,
          subtitle =
              com.tailscale.ipn.ui.util.ControlServer.get().ifBlank {
                stringResource(R.string.vm_control_server_not_set)
              },
          onClick = settingsNav.onNavigateToControlServer,
      )

      // Victorious Mesh: the hosted admin console link is Tailscale-SaaS only.
      if (false && isAdmin && !isAndroidTV()) {
        Lists.ItemDivider()
        AdminTextView { handler.openUri(Links.ADMIN_URL) }
      }

      Lists.SectionDivider()
      Setting.Text(
          R.string.dns_settings,
          subtitle =
              corpDNSEnabled?.let {
                stringResource(
                    if (it) R.string.using_tailscale_dns else R.string.not_using_tailscale_dns
                )
              },
          onClick = settingsNav.onNavigateToDNSSettings,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.pndns_title,
          subtitle = stringResource(R.string.pndns_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("perNetworkDns") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.wireguard_title,
          subtitle = stringResource(R.string.wireguard_settings_subtitle),
          onClick = settingsNav.onNavigateToWireGuard,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.proxy_title,
          subtitle = stringResource(R.string.proxy_settings_subtitle),
          onClick = settingsNav.onNavigateToProxy,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.meshshare_title,
          subtitle = stringResource(R.string.meshshare_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("meshShare") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.perapp_title,
          subtitle = stringResource(R.string.perapp_settings_subtitle),
          onClick = settingsNav.onNavigateToPerAppRouting,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.wol_title,
          subtitle = stringResource(R.string.wol_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("wakeOnLan") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.router_title,
          subtitle = stringResource(R.string.router_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("routerDashboard") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.killswitch_title,
          subtitle = stringResource(R.string.killswitch_settings_subtitle),
          onClick = settingsNav.onNavigateToKillSwitch,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.autoconnect_title,
          subtitle = stringResource(R.string.autoconnect_settings_subtitle),
          onClick = settingsNav.onNavigateToAutoConnect,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.dnstools_title,
          subtitle = stringResource(R.string.dnstools_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("dnsTools") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.leakcheck_title,
          subtitle = stringResource(R.string.leakcheck_settings_subtitle),
          onClick = settingsNav.onNavigateToLeakChecker,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.connlog_title,
          subtitle = stringResource(R.string.connlog_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("connectionLog") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.victorgps_title,
          subtitle = stringResource(R.string.victorgps_settings_subtitle),
          onClick = settingsNav.onNavigateToVictorGps,
      )

      if (!isAndroidTV()) {
        Lists.ItemDivider()
        Setting.Text(
            R.string.extratiles_title,
            subtitle = stringResource(R.string.extratiles_settings_subtitle),
            onClick = settingsNav.onNavigateToTilesWidget,
        )
      }

      Lists.ItemDivider()
      Setting.Text(
          R.string.battery_title,
          subtitle = stringResource(R.string.battery_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("batterySaver") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.meshhealth_title,
          subtitle = stringResource(R.string.meshhealth_settings_subtitle),
          onClick = settingsNav.onNavigateToMeshHealth,
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.shell_title,
          subtitle = stringResource(R.string.shell_settings_subtitle),
          onClick = { settingsNav.onNavigateToRoute("remoteShell") },
      )

      Lists.ItemDivider()
      Setting.Text(
          R.string.split_tunneling,
          subtitle = stringResource(R.string.filter_apps_allowed_to_access_tailscale),
          onClick = settingsNav.onNavigateToSplitTunneling,
      )

      if (showTailnetLock.value == ShowHide.Show) {
        Lists.ItemDivider()
        Setting.Text(
            R.string.tailnet_lock,
            subtitle =
                tailnetLockEnabled?.let {
                  stringResource(if (it) R.string.enabled else R.string.disabled)
                },
            onClick = settingsNav.onNavigateToTailnetLock,
        )
      }
      if (useTailscaleSubnets.value == AlwaysNeverUserDecides.UserDecides) {
        Lists.ItemDivider()
        Setting.Text(R.string.subnet_routing, onClick = settingsNav.onNavigateToSubnetRouting)
      }

      Lists.ItemDivider()
      val fleetCtx = LocalContext.current
      var fleetEnabled by remember { mutableStateOf(FleetSettings.isExternalControlEnabled(fleetCtx)) }
      Setting.Switch(
          titleRes = R.string.fleet_allow_controller,
          subtitle = stringResource(R.string.fleet_allow_controller_subtitle),
          isOn = fleetEnabled,
          onToggle = {
            FleetSettings.setExternalControlEnabled(fleetCtx, it)
            fleetEnabled = it
          },
      )

      // Victorious Mesh: remote log upload is permanently disabled; toggle removed.

      if (!AndroidTVUtil.isAndroidTV()) {
        Lists.ItemDivider()
        Setting.Text(R.string.permissions, onClick = settingsNav.onNavigateToPermissions)
      }

      managedByOrganization.value?.let {
        Lists.ItemDivider()
        Setting.Text(
            title = stringResource(R.string.managed_by_orgName, it),
            onClick = settingsNav.onNavigateToManagedBy,
        )
      }

      Lists.ItemDivider()
      Setting.Text(R.string.help_settings_row, onClick = settingsNav.onNavigateToHelp)

      // Victorious Mesh: bug reports go to Tailscale's log server; hidden.
      Lists.SectionDivider()
      Setting.Text(
          R.string.about_tailscale,
          subtitle = "${stringResource(id = R.string.version)} ${AppVersion.Short()}",
          onClick = settingsNav.onNavigateToAbout,
      )

      // TODO: put a heading for the debug section
      if (BuildConfig.DEBUG) {
        Lists.SectionDivider()
        Lists.MutedHeader(text = stringResource(R.string.internal_debug_options))
        Setting.Text(R.string.mdm_settings, onClick = settingsNav.onNavigateToMDMSettings)
      }
    }
  }

  if (showDisableLoggingDialog) {
    AlertDialog(
        onDismissRequest = { showDisableLoggingDialog = false },
        title = { Text(stringResource(R.string.client_remote_logging_disable_confirm_title)) },
        text = { Text(stringResource(R.string.client_remote_logging_disable_confirm_message)) },
        confirmButton = {
          TextButton(
              onClick = {
                showDisableLoggingDialog = false
                viewModel.toggleIsClientRemoteLoggingEnabled()
              }
          ) {
            Text(
                stringResource(R.string.client_remote_logging_disable_confirm_button),
                color = MaterialTheme.colorScheme.error,
            )
          }
        },
        dismissButton = {
          TextButton(onClick = { showDisableLoggingDialog = false }) {
            Text(stringResource(R.string.cancel))
          }
        },
    )
  }
}

object Setting {
  @Composable
  fun Text(
      titleRes: Int = 0,
      title: String? = null,
      subtitle: String? = null,
      destructive: Boolean = false,
      enabled: Boolean = true,
      onClick: (() -> Unit)? = null,
  ) {
    var modifier: Modifier = Modifier
    if (enabled) {
      onClick?.let { modifier = modifier.clickable(onClick = it) }
    }
    ListItem(
        modifier = modifier,
        colors = MaterialTheme.colorScheme.listItem,
        headlineContent = {
          Text(
              title ?: stringResource(titleRes),
              style = MaterialTheme.typography.bodyMedium,
              color = if (destructive) MaterialTheme.colorScheme.error else Color.Unspecified,
          )
        },
        supportingContent =
            subtitle?.let {
              {
                Text(
                    it,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
              }
            },
    )
  }

  @Composable
  fun Switch(
      titleRes: Int = 0,
      title: String? = null,
      subtitle: String? = null,
      isOn: Boolean,
      enabled: Boolean = true,
      onToggle: (Boolean) -> Unit = {},
  ) {
    ListItem(
        colors = MaterialTheme.colorScheme.listItem,
        headlineContent = {
          Text(
              title ?: stringResource(titleRes),
              style = MaterialTheme.typography.bodyMedium,
          )
        },
        supportingContent =
            subtitle?.let {
              {
                Text(
                    it,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
              }
            },
        trailingContent = {
          TintedSwitch(checked = isOn, onCheckedChange = onToggle, enabled = enabled)
        },
    )
  }
}

@Composable
fun AdminTextView(onNavigateToAdminConsole: () -> Unit) {
  val adminStr = buildAnnotatedString {
    append(stringResource(id = R.string.settings_admin_prefix))

    pushStringAnnotation(tag = "link", annotation = Links.ADMIN_URL)
    withStyle(
        style =
            SpanStyle(
                color = MaterialTheme.colorScheme.link,
                textDecoration = TextDecoration.Underline,
            )
    ) {
      append(stringResource(id = R.string.settings_admin_link))
    }
  }

  Lists.InfoItem(adminStr, onClick = onNavigateToAdminConsole)
}

@Preview
@Composable
fun SettingsPreview() {
  val vm = SettingsViewModel()
  vm.corpDNSEnabled.set(true)
  vm.tailNetLockEnabled.set(true)
  vm.isAdmin.set(true)
  vm.managedByOrganization.set("Tails and Scales Inc.")
  SettingsView(SettingsNav({}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}), vm)
}
