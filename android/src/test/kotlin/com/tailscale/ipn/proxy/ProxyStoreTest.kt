package com.tailscale.ipn.proxy

import com.tailscale.ipn.wireguard.SecretStore
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ProxyStoreTest {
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

  @Test
  fun defaultsAreOff() {
    val s = ProxyStore(MapStore())
    assertFalse(s.mesh().enabled)
    assertEquals(DEFAULT_MESH_PORT, s.mesh().port)
    assertEquals(UpstreamKind.NONE, s.upstream().kind)
    assertEquals(DEFAULT_UPSTREAM_PORT, s.upstream().port)
    assertFalse(s.upstream().forced)
    // Fail-closed is the default for forced mode.
    assertTrue(s.upstream().failClosed)
  }

  @Test
  fun meshRoundTripUsesSameBackingStore() {
    val backing = MapStore()
    val s = ProxyStore(backing)
    s.saveMesh(MeshProxyConfig(enabled = true, port = 2080, username = "alex", password = "s3cret"))
    val again = ProxyStore(backing).mesh()
    assertTrue(again.enabled)
    assertEquals(2080, again.port)
    assertEquals("alex", again.username)
    assertEquals("s3cret", again.password)
    assertFalse("s3cret" in again.toString())
    assertFalse(again.toString().contains("alex") && again.toString().contains("s3cret"))
  }

  @Test
  fun upstreamRoundTripAndUnknownKind() {
    val backing = MapStore()
    ProxyStore(backing)
        .saveUpstream(
            UpstreamProxyConfig(
                kind = UpstreamKind.HTTP,
                host = "10.1.2.3",
                port = 3128,
                username = "u",
                password = "s3cret",
                forced = true,
                failClosed = true,
            )
        )
    val again = ProxyStore(backing).upstream()
    assertEquals(UpstreamKind.HTTP, again.kind)
    assertEquals("10.1.2.3", again.host)
    assertEquals(3128, again.port)
    assertEquals("u", again.username)
    assertEquals("s3cret", again.password)
    assertTrue(again.forced)
    assertTrue(again.failClosed)
    assertFalse("s3cret" in again.toString())

    backing.put("proxy.up.kind", "not-a-kind")
    assertEquals(UpstreamKind.NONE, ProxyStore(backing).upstream().kind)
  }

  @Test
  fun disableMeshClearsEnabledFlagOnly() {
    val backing = MapStore()
    val s = ProxyStore(backing)
    s.saveMesh(MeshProxyConfig(enabled = true, port = 9090, username = "a", password = "b"))
    s.saveMesh(s.mesh().copy(enabled = false))
    val again = ProxyStore(backing).mesh()
    assertFalse(again.enabled)
    assertEquals(9090, again.port)
    assertEquals("a", again.username)
  }

  @Test
  fun failClosedOffIsRemembered() {
    val s = ProxyStore(MapStore())
    s.saveUpstream(UpstreamProxyConfig(kind = UpstreamKind.SOCKS5, host = "203.0.113.5", port = 1080, forced = true, failClosed = false))
    assertFalse(s.upstream().failClosed)
  }
}
