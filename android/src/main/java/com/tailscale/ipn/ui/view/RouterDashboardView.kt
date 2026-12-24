// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.ui.view

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.tailscale.ipn.router.RouterChange
import com.tailscale.ipn.router.RouterControls
import com.tailscale.ipn.router.RouterFormat
import com.tailscale.ipn.router.RouterProfile
import com.tailscale.ipn.router.RouterRoute
import com.tailscale.ipn.router.RouterStatus
import com.tailscale.ipn.ui.viewModel.RouterDashboardViewModel
import com.victorious.mesh.R

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun RouterDashboardView(onBack: BackNavigation, model: RouterDashboardViewModel = viewModel()) {
  val routers by model.routers.collectAsState()
  val message by model.message.collectAsState()
  val statuses by model.statuses.collectAsState()
  val busy by model.busy.collectAsState()
  val pending by model.pendingProbe.collectAsState()
  val controls by model.controls.collectAsState()
  val pendingPlan by model.pendingPlan.collectAsState()
  val launcherTarget by model.launcherTarget.collectAsState()

  var editingId by remember { mutableStateOf("") }
  var name by remember { mutableStateOf("") }
  var url by remember { mutableStateOf("https://192.168.1.1") }
  var route by remember { mutableStateOf(RouterRoute.LAN) }
  var username by remember { mutableStateOf("root") }
  var password by remember { mutableStateOf("") }
  val reset = {
    editingId = ""
    name = ""
    url = "https://192.168.1.1"
    route = RouterRoute.LAN
    username = "root"
    password = ""
  }

  pending?.let { (id, probe) ->
    val routerName = routers.firstOrNull { it.id == id }?.name ?: ""
    AlertDialog(
        onDismissRequest = { model.dismissProbe() },
        title = { Text(stringResource(R.string.router_pin_title, routerName)) },
        text = {
          Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(R.string.router_pin_body))
            Text(probe.fingerprint, fontFamily = FontFamily.Monospace, style = MaterialTheme.typography.bodySmall)
            if (probe.subject.isNotEmpty()) Text(stringResource(R.string.router_pin_subject, probe.subject), style = MaterialTheme.typography.bodySmall)
            if (probe.notAfter.isNotEmpty()) Text(stringResource(R.string.router_pin_expires, probe.notAfter), style = MaterialTheme.typography.bodySmall)
            if (probe.selfSigned) Text(stringResource(R.string.router_pin_self_signed), style = MaterialTheme.typography.bodySmall)
            Text(stringResource(R.string.router_pin_how), style = MaterialTheme.typography.bodySmall)
            Text("openssl x509 -in /etc/uhttpd.crt -noout -fingerprint -sha256", fontFamily = FontFamily.Monospace, style = MaterialTheme.typography.bodySmall)
          }
        },
        confirmButton = { TextButton(onClick = { model.trustPendingPin() }) { Text(stringResource(R.string.router_pin_trust)) } },
        dismissButton = { TextButton(onClick = { model.dismissProbe() }) { Text(stringResource(R.string.router_cancel)) } },
    )
  }

  pendingPlan?.let { (id, plan) ->
    val routerName = routers.firstOrNull { it.id == id }?.name ?: ""
    AlertDialog(
        onDismissRequest = { model.dismissPlan() },
        title = { Text(stringResource(R.string.router_plan_title, routerName)) },
        text = {
          Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(plan.summary)
            if (plan.warning.isNotEmpty()) Text(plan.warning, color = MaterialTheme.colorScheme.secondary, style = MaterialTheme.typography.bodySmall)
          }
        },
        confirmButton = { TextButton(onClick = { model.applyPendingPlan() }) { Text(stringResource(R.string.router_apply)) } },
        dismissButton = { TextButton(onClick = { model.dismissPlan() }) { Text(stringResource(R.string.router_cancel)) } },
    )
  }

  Scaffold(topBar = { Header(R.string.router_title, onBack = onBack) }) { inner ->
    Column(
        Modifier.padding(inner).padding(horizontal = 16.dp).verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
      RouterCard {
        Text(
            stringResource(R.string.router_heading),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.Bold,
            color = MaterialTheme.colorScheme.primary,
        )
        Text(stringResource(R.string.router_body), style = MaterialTheme.typography.bodyMedium)
        if (routers.isEmpty()) Text(stringResource(R.string.router_empty), style = MaterialTheme.typography.bodySmall)
        message?.let { Text(it, color = MaterialTheme.colorScheme.secondary, style = MaterialTheme.typography.bodySmall) }
      }

      routers.forEach { r ->
        RouterCard {
          Text(r.name, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.onSurface)
          Text(
              "${r.url} · ${routeLabel(r.route)} · ${r.username}",
              style = MaterialTheme.typography.bodySmall,
              color = MaterialTheme.colorScheme.onSurfaceVariant,
          )
          Text(
              when {
                !r.isHttps -> stringResource(R.string.router_plain_http)
                r.pinSha256.isEmpty() -> stringResource(R.string.router_no_pin)
                else -> stringResource(R.string.router_pinned, r.pinSha256.take(23) + "…")
              },
              style = MaterialTheme.typography.bodySmall,
              color = if (!r.isHttps || r.pinSha256.isEmpty()) MaterialTheme.colorScheme.secondary else MaterialTheme.colorScheme.onSurfaceVariant,
          )
          statuses[r.id]?.let { StatusBlock(it) }
          controls[r.id]?.let { c ->
            ControlsBlock(
                c,
                enabled = busy == null,
                switchIface = launcherTarget?.takeIf { it.routerId == r.id }?.iface,
                onUseForSwitch = { iface -> model.useForLauncherSwitch(r.id, iface) },
            ) { change ->
              model.plan(r.id, change)
            }
          }
          if (busy == r.id) Text(stringResource(R.string.router_working), style = MaterialTheme.typography.bodySmall)
          FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            TextButton(enabled = busy == null, onClick = { model.refresh(r.id) }) { Text(stringResource(R.string.router_refresh)) }
            if (controls[r.id] == null) {
              TextButton(enabled = busy == null, onClick = { model.loadControls(r.id) }) { Text(stringResource(R.string.router_controls)) }
            } else {
              TextButton(onClick = { model.hideControls(r.id) }) { Text(stringResource(R.string.router_controls_hide)) }
            }
            if (r.isHttps) {
              TextButton(enabled = busy == null, onClick = { model.probe(r.id) }) { Text(stringResource(R.string.router_check_cert)) }
            }
            TextButton(
                onClick = {
                  editingId = r.id
                  name = r.name
                  url = r.url
                  route = r.route
                  username = r.username
                  password = ""
                }) {
                  Text(stringResource(R.string.router_edit))
                }
            TextButton(
                onClick = {
                  model.delete(r.id)
                  if (editingId == r.id) reset()
                }) {
                  Text(stringResource(R.string.router_delete), color = MaterialTheme.colorScheme.secondary)
                }
          }
        }
      }

      RouterCard {
        Text(
            if (editingId.isEmpty()) stringResource(R.string.router_add) else stringResource(R.string.router_editing, name),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.Bold,
            color = MaterialTheme.colorScheme.primary,
        )
        OutlinedTextField(name, { name = it }, label = { Text(stringResource(R.string.router_name)) }, singleLine = true, modifier = Modifier.fillMaxWidth())
        OutlinedTextField(
            url,
            { url = it.trim() },
            label = { Text(stringResource(R.string.router_url)) },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
            modifier = Modifier.fillMaxWidth())
        if (url.startsWith("http://", ignoreCase = true)) {
          Text(stringResource(R.string.router_http_warning), color = MaterialTheme.colorScheme.secondary, style = MaterialTheme.typography.bodySmall)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
          RouterRoute.entries.forEach { rr ->
            FilterChip(selected = route == rr, onClick = { route = rr }, label = { Text(routeLabel(rr)) })
          }
        }
        Text(
            stringResource(if (route == RouterRoute.LAN) R.string.router_route_lan_help else R.string.router_route_mesh_help),
            style = MaterialTheme.typography.bodySmall,
        )
        OutlinedTextField(username, { username = it.trim() }, label = { Text(stringResource(R.string.router_username)) }, singleLine = true, modifier = Modifier.fillMaxWidth())
        OutlinedTextField(
            password,
            { password = it },
            label = {
              Text(stringResource(if (editingId.isEmpty()) R.string.router_password else R.string.router_password_keep))
            },
            singleLine = true,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth())
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
          TextButton(
              onClick = {
                val existingPin = routers.firstOrNull { it.id == editingId }?.pinSha256 ?: ""
                if (model.save(RouterProfile(editingId, name, url, route, username, existingPin), password)) reset()
              }) {
                Text(stringResource(R.string.router_save))
              }
          if (editingId.isNotEmpty()) TextButton(onClick = reset) { Text(stringResource(R.string.router_cancel)) }
        }
      }

      Text(
          stringResource(R.string.router_not_device_verified),
          style = MaterialTheme.typography.bodySmall,
          color = MaterialTheme.colorScheme.onSurfaceVariant,
      )
    }
  }
}

@Composable
private fun StatusBlock(st: RouterStatus) {
  Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
    st.board?.let { b ->
      Text(
          listOf(b.model, b.hostname).filter { it.isNotBlank() }.distinct().joinToString(" · "),
          fontWeight = FontWeight.Bold,
          color = MaterialTheme.colorScheme.onSurface,
      )
      val rel = b.release.description.ifBlank { "${b.release.distribution} ${b.release.version}".trim() }
      if (rel.isNotBlank()) Text(rel, style = MaterialTheme.typography.bodySmall)
    }
    st.system?.let { s ->
      Text(
          stringResource(R.string.router_system_line, RouterFormat.uptime(s.uptime), RouterFormat.load(s.load), RouterFormat.memory(s.memory)),
          style = MaterialTheme.typography.bodySmall,
      )
    }
    if (st.interfaces.isNotEmpty()) {
      Text(stringResource(R.string.router_interfaces), fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary)
      st.interfaces.forEach { i ->
        val state = stringResource(if (i.up) R.string.router_iface_up else R.string.router_iface_down)
        val addrs = (i.ipv4 + i.ipv6).joinToString(", ")
        Text(
            "${i.name} · $state · ${i.proto}" + (if (i.device.isNotBlank()) " · ${i.device}" else "") + (if (addrs.isNotBlank()) " · $addrs" else ""),
            style = MaterialTheme.typography.bodySmall,
            color = if (i.up) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.secondary,
        )
      }
    }
    st.errors.forEach { (section, err) ->
      Text(stringResource(R.string.router_section_error, section, err), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.secondary)
    }
  }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ControlsBlock(
    c: RouterControls,
    enabled: Boolean,
    switchIface: String?,
    onUseForSwitch: (String) -> Unit,
    onChange: (RouterChange) -> Unit,
) {
  Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
    Text(stringResource(R.string.router_vpn_heading), fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary)
    if (c.vpn.isEmpty() && c.errors["vpn"] == null) Text(stringResource(R.string.router_vpn_none), style = MaterialTheme.typography.bodySmall)
    c.vpn.forEach { i ->
      FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            "${i.name} · ${i.proto} · " + stringResource(if (i.up) R.string.router_iface_up else R.string.router_iface_down) +
                (if (switchIface == i.name) " · " + stringResource(R.string.router_vpn_is_switch) else ""),
            style = MaterialTheme.typography.bodySmall,
            modifier = Modifier.padding(top = 12.dp),
        )
        TextButton(enabled = enabled, onClick = { onChange(RouterChange.vpn(i.name, !i.up)) }) {
          Text(stringResource(if (i.up) R.string.router_vpn_down else R.string.router_vpn_up))
        }
        if (switchIface != i.name) {
          TextButton(onClick = { onUseForSwitch(i.name) }) { Text(stringResource(R.string.router_vpn_use_for_switch)) }
        }
      }
    }

    Text(stringResource(R.string.router_wifi_heading), fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary)
    c.radios.forEach { radio ->
      val ssids = radio.networks.map { it.ssid }.filter { it.isNotBlank() }.joinToString(", ")
      FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            listOf(radio.name, radio.band, if (radio.channel.isNotBlank()) "ch ${radio.channel}" else "", ssids)
                .filter { it.isNotBlank() }
                .joinToString(" · ") +
                " · " +
                stringResource(if (radio.disabled) R.string.router_radio_is_off else R.string.router_radio_is_on),
            style = MaterialTheme.typography.bodySmall,
            modifier = Modifier.padding(top = 12.dp),
        )
        TextButton(enabled = enabled, onClick = { onChange(RouterChange.radio(radio.name, radio.disabled)) }) {
          Text(stringResource(if (radio.disabled) R.string.router_radio_on else R.string.router_radio_off))
        }
      }
    }

    c.firewall?.let { fw ->
      Text(stringResource(R.string.router_fw_heading), fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary)
      fw.zones.forEach { z ->
        Text(
            "${z.name}: in ${z.input.ifBlank { "—" }}, out ${z.output.ifBlank { "—" }}, forward ${z.forward.ifBlank { "—" }}" +
                (if (z.masq) " · NAT" else "") +
                (if (z.network.isNotEmpty()) " · ${z.network.joinToString(", ")}" else ""),
            style = MaterialTheme.typography.bodySmall,
        )
      }
      if (fw.forwards.isEmpty()) Text(stringResource(R.string.router_fw_no_forwards), style = MaterialTheme.typography.bodySmall)
      fw.forwards.forEach { f ->
        Text(
            "${f.name.ifBlank { f.section }}: ${f.proto.ifBlank { "tcp udp" }} ${f.srcDport} → ${f.destIp}:${f.destPort.ifBlank { f.srcDport }}" +
                (if (!f.enabled) " · " + stringResource(R.string.router_fw_disabled) else ""),
            style = MaterialTheme.typography.bodySmall,
            color = if (f.enabled) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.onSurfaceVariant,
        )
      }
      Text(stringResource(R.string.router_fw_read_only), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
    c.errors.forEach { (section, err) ->
      Text(stringResource(R.string.router_section_error, section, err), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.secondary)
    }
  }
}

@Composable
private fun routeLabel(r: RouterRoute): String =
    stringResource(if (r == RouterRoute.LAN) R.string.router_route_lan else R.string.router_route_mesh)

@Composable
private fun RouterCard(content: @Composable () -> Unit) {
  val brush =
      Brush.horizontalGradient(listOf(MaterialTheme.colorScheme.primary, MaterialTheme.colorScheme.secondary))
  Box(
      Modifier.fillMaxWidth()
          .clip(RoundedCornerShape(16.dp))
          .background(brush)
          .padding(2.dp)
          .clip(RoundedCornerShape(14.dp))
          .background(MaterialTheme.colorScheme.surface)
          .padding(16.dp),
  ) { Column(verticalArrangement = Arrangement.spacedBy(10.dp)) { content() } }
}
