// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.launch

import com.tailscale.ipn.router.RouterLauncherTarget
import com.tailscale.ipn.router.RouterProfile
import com.tailscale.ipn.router.RouterStore
import com.tailscale.ipn.wireguard.SecretStore
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.w3c.dom.Document
import org.w3c.dom.Element

class RouterVpnPlannerTest {
  private val androidNs = "http://schemas.android.com/apk/res/android"

  private fun srcFile(rel: String): File =
      listOf(File("src/main/$rel"), File("android/src/main/$rel")).firstOrNull { it.exists() }
          ?: error("cannot find src/main/$rel from ${File(".").absolutePath}")

  private fun parse(rel: String): Document =
      DocumentBuilderFactory.newInstance().apply { isNamespaceAware = true }.newDocumentBuilder().parse(srcFile(rel))

  private fun elements(doc: Document, tag: String): List<Element> =
      (0 until doc.getElementsByTagName(tag).length).map { doc.getElementsByTagName(tag).item(it) as Element }

  private fun Element.attr(name: String): String = getAttributeNS(androidNs, name)

  private class MapStore : SecretStore {
    val m = HashMap<String, String>()

    override fun get(key: String) = m[key]

    override fun put(key: String, value: String) {
      m[key] = value
    }

    override fun remove(key: String) {
      m.remove(key)
    }
  }

  private val pinned = RouterProfile("r1", "MX5500", "https://192.168.1.1", pinSha256 = "AA".repeat(32).chunked(2).joinToString(":"))

  @Test
  fun parseIgnoresOtherActions() {
    assertEquals(RouterVpnAction.ON, RouterVpnPlanner.parse(RouterVpnPlanner.ACTION_ON))
    assertEquals(RouterVpnAction.OFF, RouterVpnPlanner.parse(RouterVpnPlanner.ACTION_OFF))
    assertNull(RouterVpnPlanner.parse(MeshControlPlanner.ACTION_CONNECT))
    assertNull(RouterVpnPlanner.parse(null))
    assertNull(RouterVpnPlanner.parse("com.victorious.mango.action.VPN_ON"))
  }

  @Test
  fun screens() {
    assertEquals(RouterVpnScreen.NotSetUp, RouterVpnPlanner.screen(RouterVpnAction.ON, null, pinned))
    val t = RouterLauncherTarget("r1", "wg0")
    assertTrue(RouterVpnPlanner.screen(RouterVpnAction.ON, t, null) is RouterVpnScreen.NeedsDashboard)
    assertTrue(RouterVpnPlanner.screen(RouterVpnAction.ON, t, pinned.copy(pinSha256 = "")) is RouterVpnScreen.NeedsDashboard)
    val on = RouterVpnPlanner.screen(RouterVpnAction.ON, t, pinned) as RouterVpnScreen.Ask
    assertEquals("vpn_up", on.change.kind)
    assertEquals("wg0", on.change.target)
    val off = RouterVpnPlanner.screen(RouterVpnAction.OFF, t, pinned.copy(url = "http://192.168.1.1", pinSha256 = "")) as RouterVpnScreen.Ask
    assertEquals("vpn_down", off.change.kind)
  }

  @Test
  fun launcherTargetStore() {
    val store = RouterStore(MapStore())
    val r = store.save(RouterProfile(name = "MX5500", url = "https://192.168.1.1"), "pw")
    assertFalse(store.setLauncherTarget("missing", "wg0"))
    assertFalse(store.setLauncherTarget(r.id, "wg0; reboot"))
    assertTrue(store.setLauncherTarget(r.id, "wg0"))
    assertEquals(RouterLauncherTarget(r.id, "wg0"), store.launcherTarget())
    store.delete(r.id)
    assertNull(store.launcherTarget())
  }

  @Test
  fun shortcutsAndManifestMatchContract() {
    val byId = elements(parse("res/xml/shortcuts.xml"), "shortcut").associateBy { it.attr("shortcutId") }
    for ((id, action) in mapOf(RouterVpnPlanner.SHORTCUT_ON to RouterVpnPlanner.ACTION_ON, RouterVpnPlanner.SHORTCUT_OFF to RouterVpnPlanner.ACTION_OFF)) {
      val intent = byId[id]!!.getElementsByTagName("intent").item(0) as Element
      assertEquals(action, intent.attr("action"))
      assertEquals("com.victorious.mesh", intent.attr("targetPackage"))
      assertEquals(RouterVpnActivity::class.java.name, intent.attr("targetClass"))
    }
    val activity = elements(parse("AndroidManifest.xml"), "activity").first { it.attr("name") == RouterVpnActivity::class.java.name }
    assertEquals("true", activity.attr("exported"))
    assertEquals("", activity.attr("permission"))
    val actions = (0 until activity.getElementsByTagName("action").length).map {
      (activity.getElementsByTagName("action").item(it) as Element).attr("name")
    }
    assertEquals(setOf(RouterVpnPlanner.ACTION_ON, RouterVpnPlanner.ACTION_OFF), actions.toSet())
  }
}
