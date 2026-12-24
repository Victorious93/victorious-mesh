// Copyright (c) Victorious Mesh authors
// SPDX-License-Identifier: BSD-3-Clause

package com.tailscale.ipn.router

import com.tailscale.ipn.wireguard.SecretStore
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class RouterModelsTest {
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

  private val pin = (1..32).joinToString(":") { "%02X".format(it) }

  @Test
  fun passwordIsStoredApartFromProfiles() {
    val ms = MapStore()
    val store = RouterStore(ms)
    val saved = store.save(RouterProfile(name = " MX5500 ", url = "https://192.168.1.1"), "pw")
    assertEquals("MX5500", saved.name)
    assertEquals("pw", store.password(saved.id))
    assertFalse(ms.m[RouterStore.KEY]!!.contains("pw\""))
    store.delete(saved.id)
    assertNull(store.password(saved.id))
    assertTrue(store.list().isEmpty())
  }

  @Test
  fun editWithoutPasswordKeepsIt() {
    val store = RouterStore(MapStore())
    val a = store.save(RouterProfile(name = "A", url = "https://192.168.1.1"), "pw")
    store.save(a.copy(name = "B"), null)
    assertEquals("pw", store.password(a.id))
    assertEquals("B", store.get(a.id)!!.name)
  }

  @Test
  fun pinIsDroppedWhenAddressChanges() {
    val store = RouterStore(MapStore())
    val a = store.save(RouterProfile(name = "A", url = "https://192.168.1.1"), "pw")
    val pinned = store.setPin(a.id, pin.lowercase().replace(":", ""))!!
    assertEquals(pin, pinned.pinSha256)
    assertEquals(pin, store.save(pinned.copy(name = "renamed"), null).pinSha256)
    assertEquals("", store.save(pinned.copy(url = "https://192.168.1.2"), null).pinSha256)
    val again = store.setPin(a.id, pin)!!
    assertEquals("", store.save(again.copy(route = RouterRoute.MESH), null).pinSha256)
  }

  @Test
  fun httpHasNoPin() {
    val store = RouterStore(MapStore())
    val a = store.save(RouterProfile(name = "A", url = "http://192.168.1.1", pinSha256 = pin), "pw")
    assertFalse(a.isHttps)
    assertEquals("", a.pinSha256)
  }

  @Test
  fun pinNormalization() {
    assertEquals(pin, RouterPlanner.normalizePin(pin.lowercase()))
    assertNull(RouterPlanner.normalizePin("AB:CD"))
    assertNull(RouterPlanner.normalizePin("zz".repeat(32)))
  }

  @Test
  fun targetJsonHasNoPassword() {
    val p = RouterProfile("1", "A", " https://192.168.1.1 ", RouterRoute.MESH, "root", pin)
    val o = Json.parseToJsonElement(RouterPlanner.targetJson(p)).jsonObject
    assertEquals("https://192.168.1.1", o["url"]!!.jsonPrimitive.content)
    assertEquals("mesh", o["route"]!!.jsonPrimitive.content)
    assertEquals(pin, o["pin_sha256"]!!.jsonPrimitive.content)
    assertEquals(setOf("url", "route", "username", "pin_sha256"), o.keys)
    val probeTarget = Json.parseToJsonElement(RouterPlanner.targetJson(p, pinOverride = "")).jsonObject
    assertEquals("", probeTarget["pin_sha256"]!!.jsonPrimitive.content)
  }

  @Test
  fun problems() {
    assertNotNull(RouterPlanner.problem(RouterProfile(name = "", url = "https://192.168.1.1")))
    assertNotNull(RouterPlanner.problem(RouterProfile(name = "A", url = "")))
    assertNotNull(RouterPlanner.problem(RouterProfile(name = "A", url = "https://root:x@192.168.1.1")))
    assertNull(RouterPlanner.problem(RouterProfile(name = "A", url = "https://192.168.1.1")))
    val lan = RouterProfile(name = "A", url = "https://192.168.1.1", route = RouterRoute.LAN)
    assertNotNull(RouterPlanner.blockedNow(lan, killSwitchBlocking = true))
    assertNull(RouterPlanner.blockedNow(lan.copy(route = RouterRoute.MESH), killSwitchBlocking = true))
    assertNull(RouterPlanner.blockedNow(lan, killSwitchBlocking = false))
  }

  @Test
  fun parsesGoResults() {
    val status =
        RouterResult.parse(
            """{"ok":true,"status":{"board":{"hostname":"MX5500","model":"Linksys MX5500","board_name":"linksys,mx5500",
              |"release":{"distribution":"OpenWrt","version":"24.10.0"}},"system":{"uptime":90061,"load":[65536,32768,0],
              |"memory":{"total":1073741824,"available":536870912}},"interfaces":[{"name":"lan","up":true,"proto":"static",
              |"ipv4":["192.168.1.1/24"]}],"errors":{"x":"y"},"future":1}}""".trimMargin())
    assertTrue(status.ok)
    val st = status.status!!
    assertEquals("linksys,mx5500", st.board!!.boardName)
    assertEquals("1d 1h", RouterFormat.uptime(st.system!!.uptime))
    assertEquals("1.00 0.50 0.00", RouterFormat.load(st.system!!.load))
    assertEquals("50% used of 1024 MB", RouterFormat.memory(st.system!!.memory))
    assertEquals("192.168.1.1/24", st.interfaces.single().ipv4.single())
    assertEquals("y", st.errors["x"])

    val probe = RouterResult.parse("""{"ok":true,"probe":{"encrypted":true,"fingerprint":"$pin","self_signed":true,"not_after":"2030-01-01T00:00:00Z"}}""")
    assertTrue(probe.probe!!.selfSigned)
    assertEquals(pin, probe.probe!!.fingerprint)

    val fail = RouterResult.parse("""{"ok":false,"stage":"pin","error":"mismatch"}""")
    assertFalse(fail.ok)
    assertEquals("pin", fail.stage)

    assertFalse(RouterResult.parse("not json").ok)
  }
}
