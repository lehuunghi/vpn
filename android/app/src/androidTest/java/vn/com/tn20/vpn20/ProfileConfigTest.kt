package vn.com.tn20.vpn20

import com.wireguard.crypto.KeyPair
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class ProfileConfigTest {
    @Test fun localLANUpdatesBothRouteLayersAndKeepsKeys() {
        val client = KeyPair(); val server = KeyPair()
        val text = "[Interface]\nPrivateKey = ${client.privateKey.toBase64()}\nAddress = 10.8.0.2/32\nMTU = 1280\n\n[Peer]\nPublicKey = ${server.publicKey.toBase64()}\nAllowedIPs = 10.8.0.0/24\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 25\n"
        val saved = JSONObject().put("config", text)
        val before = ProfileConfig.effective(saved)
        assertFalse(LANRoutes.covers(ProfileConfig.routes(saved), "192.168.88.77"))
        saved.put("localLanRoutes", "192.168.88.66/24")
        val after = ProfileConfig.effective(saved)
        assertTrue("LAN missing from Android route list", LANRoutes.covers(ProfileConfig.routes(saved), "192.168.88.77"))
        assertTrue("LAN missing from WireGuard", after.toWgUserspaceString().contains("allowed_ip=192.168.88.0/24"))
        assertTrue("private key changed", before.`interface`.keyPair.privateKey == after.`interface`.keyPair.privateKey)
        assertTrue("source config changed", saved.getString("config") == text)
        saved.put("localLanRoutes", "0.0.0.0/0")
        try { ProfileConfig.effective(saved); fail("full tunnel accepted") } catch (_: IllegalArgumentException) { }
    }
}
