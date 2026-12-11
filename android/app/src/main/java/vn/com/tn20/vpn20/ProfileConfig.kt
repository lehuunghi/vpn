package vn.com.tn20.vpn20

import com.wireguard.config.Config
import com.wireguard.config.InetAddresses
import com.wireguard.config.InetNetwork
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress

object ProfileConfig {
    fun sameNetwork(left: JSONObject, right: JSONObject): Boolean {
        val a=effective(left);val b=effective(right)
        return a.`interface`.addresses.toSet()==b.`interface`.addresses.toSet() &&
            a.`interface`.dnsServers.toSet()==b.`interface`.dnsServers.toSet() &&
            a.`interface`.dnsSearchDomains.toSet()==b.`interface`.dnsSearchDomains.toSet() &&
            a.peers.single().allowedIps.toSet()==b.peers.single().allowedIps.toSet()
    }
    fun withNetwork(saved: JSONObject, data: String): JSONObject {
        require(data.length <= 16384)
        val snapshot = JSONObject(data)
        require(snapshot.getInt("version") == 1 && snapshot.optString("dns").length <= 512)
        val list = snapshot.getJSONArray("routes")
        require(list.length() in 1..64)
        val routes = (0 until list.length()).map { InetNetwork.parse(list.getString(it)).also { route ->
            require(route.mask > 1 && !route.address.isLoopbackAddress && !route.address.isMulticastAddress)
        }.toString() }.distinct()
        val result = JSONObject(saved.toString())
        val field = Regex("^[\\t ]*AllowedIPs[\\t ]*=[^\\r\\n]*", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
        require(field.findAll(result.getString("config")).count() == 1)
        result.put("config", field.replace(result.getString("config")) { "AllowedIPs = ${routes.joinToString(", ")}" })
        result.put("dns", snapshot.optString("dns"))
        effective(result)
        return result
    }

    fun effective(saved: JSONObject): Config {
        val text = saved.getString("config")
        val base = Config.parse(ByteArrayInputStream(text.toByteArray()))
        val extra = LANRoutes.normalize(saved.optString("localLanRoutes"))
        val internet = saved.optBoolean("internetViaServer", false)
        require(base.peers.size == 1) { "Cấu hình cần một peer Server." }
        require(base.peers.single().endpoint.orElse(null)?.toString() == "127.0.0.1:51830") { "Cần cầu Tailcat nội bộ." }
        val lan = base.peers.single().allowedIps.filter { it.mask > 1 }.map { it.toString() } + extra.split(", ").filter { it.isNotBlank() }
        require(lan.isNotEmpty()) { "Thiếu tuyến VPN/LAN. Cấu hình LAN trên Server rồi ghép lại thiết bị." }
        val routes = (lan +
            if (internet) listOf("0.0.0.0/0", "::/0") else emptyList()).distinct()
        val field = Regex("^[\\t ]*AllowedIPs[\\t ]*=[^\\r\\n]*", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
        require(field.findAll(text).count() == 1) { "Cấu hình tuyến không hợp lệ; hãy ghép lại." }
        // The same Config must feed VpnService routes AND WireGuard cryptokey
        // routing. Editing only the Android routes would still drop packets.
        var updated = field.replace(text) { "AllowedIPs = ${routes.joinToString(", ")}" }
        // Legacy profiles can contain full-mode DNS and the synthetic IPv6
        // address. Always derive both modes from the actual server addresses.
        val addresses = base.`interface`.addresses.filterNot { network ->
            if (network.mask != 128 || network.address !is Inet6Address) false else {
                val bytes = network.address.address
                val prefix = byteArrayOf(0xfd.toByte(), 0, 0x56, 0x50, 0x4e, 0x32, 0xff.toByte(), 0xff.toByte(), 0, 0, 0, 0)
                bytes.take(12) == prefix.toList() && (bytes.takeLast(4) == listOf<Byte>(0, 0, 0, 2) ||
                    base.`interface`.addresses.any { it.address is Inet4Address && it.address.address.toList() == bytes.takeLast(4) })
            }
        }
        require(addresses.isNotEmpty()) { "Server chưa cấp địa chỉ VPN hợp lệ." }
        updated = Regex("^[\\t ]*Address[\\t ]*=[^\\r\\n]*(?:\\r?\\n)?", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE)).replace(updated, "")
        updated = Regex("^[\\t ]*DNS[\\t ]*=[^\\r\\n]*(?:\\r?\\n)?", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE)).replace(updated, "")
        var additions = "Address = ${addresses.joinToString(", ")}\n"
        if (internet) {
            val realIPv6 = addresses.any { it.address is Inet6Address }
            val configured = saved.optString("dns").ifBlank {
                base.`interface`.dnsServers.joinToString(",") { it.hostAddress ?: "" }
            }.ifBlank { "1.1.1.1,1.0.0.1" }
            val dns = configured.split(Regex("[,\\s]+")).filter { it.isNotBlank() }.map {
                val ip = InetAddresses.parse(it)
                require(!ip.isAnyLocalAddress && !ip.isLoopbackAddress && !ip.isMulticastAddress && !ip.isLinkLocalAddress) { "DNS Server không hợp lệ." }
                ip
            }.filter { it is Inet4Address || realIPv6 }
            require(dns.isNotEmpty()) { "Server chưa cấp IPv6; cần DNS IPv4 để dùng Internet." }
            additions += "DNS = " + (dns.map { it.hostAddress } + base.`interface`.dnsSearchDomains).joinToString(", ") + "\n"
            if (!realIPv6) {
                // Keep IPv6 inside the TUN, never on the physical Internet. The
                // server does not authorize this source; apps fall back to IPv4.
                val bytes = ByteArray(16)
                byteArrayOf(0xfd.toByte(), 0, 0x56, 0x50, 0x4e, 0x32, 0xff.toByte(), 0xff.toByte()).copyInto(bytes)
                base.`interface`.addresses.firstOrNull { it.address is Inet4Address }?.address?.address?.copyInto(bytes, 12)
                additions += "Address = ${InetAddress.getByAddress(bytes).hostAddress}/128\n"
            }
        }
        val section = Regex("^\\[Interface\\][\\t ]*\\r?$", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
        require(section.findAll(updated).count() == 1) { "Cấu hình Interface không hợp lệ." }
        updated = section.replace(updated) { "[Interface]\n" + additions.trimEnd() }
        return Config.parse(ByteArrayInputStream(updated.toByteArray()))
    }
    fun routes(saved: JSONObject) = effective(saved).peers.flatMap { p -> p.allowedIps.map { it.toString() } }
}
