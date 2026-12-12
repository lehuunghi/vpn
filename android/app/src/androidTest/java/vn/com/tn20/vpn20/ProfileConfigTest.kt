package vn.com.tn20.vpn20

import com.wireguard.crypto.KeyPair
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class ProfileConfigTest {
    @Test fun legacyInlineDNSAndInternetRoutesDoNotCaptureSplitInternet() {
        val text="[Interface]\nPrivateKey = ${KeyPair().privateKey.toBase64()}\nAddress = 10.8.0.2/32, fd00:5650:4e32:ffff::a08:2/128\nDNS = 198.18.200.53, corp.test\n\n[Peer]\nPublicKey = ${KeyPair().publicKey.toBase64()}\nAllowedIPs = 10.8.0.0/24, 192.168.0.0/21, 0.0.0.0/0, ::/0, 0.0.0.0/1, 128.0.0.0/1, ::/1, 8000::/1\nEndpoint = 127.0.0.1:51830\n"
        val saved=JSONObject().put("config",text).put("identity","kept")
        val split=ProfileConfig.effective(saved)
        assertTrue(split.`interface`.dnsServers.isEmpty())
        assertTrue(split.`interface`.dnsSearchDomains.isEmpty())
        assertEquals(1,split.`interface`.addresses.size)
        assertEquals(2,split.peers.single().allowedIps.size)
        assertTrue(LANRoutes.covers(ProfileConfig.routes(saved),"192.168.7.77"))
        assertFalse(LANRoutes.covers(ProfileConfig.routes(saved),"1.1.1.1"))
        val updated=ProfileConfig.withNetwork(saved,"""{"version":1,"routes":["10.8.0.0/24","192.168.88.0/24"],"dns":"198.18.200.53"}""")
        assertFalse(ProfileConfig.sameNetwork(saved,updated))
        assertTrue(ProfileConfig.sameNetwork(updated,JSONObject(updated.toString()).put("name","renamed")))
        assertFalse(ProfileConfig.sameNetwork(updated,JSONObject(updated.toString()).put("internetViaServer",true)))
        assertTrue(LANRoutes.covers(ProfileConfig.routes(updated),"192.168.88.77"))
        assertFalse(LANRoutes.covers(ProfileConfig.routes(updated),"192.168.7.77"))
        assertEquals(split.`interface`.keyPair.privateKey,ProfileConfig.effective(updated).`interface`.keyPair.privateKey)
        assertEquals("kept",updated.getString("identity"))
        assertEquals(text,saved.getString("config"))
        for (routes in listOf("0.0.0.0/0","::/1","127.0.0.1/32")) {
            try { ProfileConfig.withNetwork(saved,"""{"version":1,"routes":["$routes"]}""");fail("unsafe snapshot accepted") } catch(_:Exception) { }
        }
    }
    @Test fun internetToggleKeepsIdentityAndRestoresSplitRoutesAndDNS() {
        val client=KeyPair(); val server=KeyPair()
        val text="[Interface]\nPrivateKey = ${client.privateKey.toBase64()}\nAddress = 10.8.0.2/32\nMTU = 1280\n\n[Peer]\nPublicKey = ${server.publicKey.toBase64()}\nAllowedIPs = 10.8.0.0/24\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 25\n"
        val saved=JSONObject().put("config",text).put("identity","kept").put("localLanRoutes","192.168.88.0/24").put("dns","198.18.200.53")
        val before=ProfileConfig.effective(saved)
        saved.put("internetViaServer",true)
        val full=ProfileConfig.effective(saved)
        assertTrue(full.peers.single().allowedIps.any {it.toString()=="0.0.0.0/0"})
        assertTrue(full.peers.single().allowedIps.any {it.toString()=="::/0"})
        assertEquals("198.18.200.53",full.`interface`.dnsServers.single().hostAddress)
        assertTrue(full.`interface`.addresses.any {it.address is java.net.Inet6Address})
        assertEquals(before.`interface`.keyPair.privateKey,full.`interface`.keyPair.privateKey)
        assertEquals(text,saved.getString("config")); assertEquals("kept",saved.getString("identity"))
        saved.put("internetViaServer",false)
        val split=ProfileConfig.effective(saved)
        assertEquals(before.toWgUserspaceString(),split.toWgUserspaceString())
        assertTrue(split.`interface`.dnsServers.isEmpty())
        assertFalse(split.`interface`.addresses.any {it.address is java.net.Inet6Address})
    }
    @Test fun fullTunnelRejectsInvalidDNSAndUsesIPv4FallbackForOldProfiles() {
        val text="[Interface]\nPrivateKey = ${KeyPair().privateKey.toBase64()}\nAddress = 10.8.0.2/32\n\n[Peer]\nPublicKey = ${KeyPair().publicKey.toBase64()}\nAllowedIPs = 10.8.0.0/24\nEndpoint = 127.0.0.1:51830\n"
        val saved=JSONObject().put("config",text).put("internetViaServer",true)
        assertEquals(setOf("1.1.1.1","1.0.0.1"),ProfileConfig.effective(saved).`interface`.dnsServers.map {it.hostAddress}.toSet())
        for(dns in listOf("127.0.0.1","0.0.0.0","224.0.0.1","fe80::1","::1","not-an-ip")) {
            saved.put("dns",dns)
            try {ProfileConfig.effective(saved);fail("invalid DNS accepted")} catch(_:Exception) { }
            assertEquals(text,saved.getString("config"))
        }
    }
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
