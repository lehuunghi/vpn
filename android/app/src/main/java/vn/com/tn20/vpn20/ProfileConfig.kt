package vn.com.tn20.vpn20

import com.wireguard.config.Config
import com.wireguard.config.InetAddresses
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress

object ProfileConfig {
    fun effective(saved: JSONObject): Config {
        val text = saved.getString("config")
        val base = Config.parse(ByteArrayInputStream(text.toByteArray()))
        val extra = LANRoutes.normalize(saved.optString("localLanRoutes"))
        val internet = saved.optBoolean("internetViaServer", false)
        require(base.peers.size == 1) { "Cấu hình cần một peer Server." }
        require(base.peers.single().endpoint.orElse(null)?.toString() == "127.0.0.1:51830") { "Cần cầu Tailcat nội bộ." }
        require(base.peers.single().allowedIps.none { it.mask == 0 }) { "Cấu hình gốc cần tuyến VPN/LAN." }
        if (extra.isBlank() && !internet) return base
        val routes = (base.peers.single().allowedIps.map { it.toString() } + extra.split(", ").filter { it.isNotBlank() } +
            if (internet) listOf("0.0.0.0/0", "::/0") else emptyList()).distinct()
        val field = Regex("^[\\t ]*AllowedIPs[\\t ]*=[^\\r\\n]*", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
        require(field.findAll(text).count() == 1) { "Cấu hình tuyến không hợp lệ; hãy ghép lại." }
        // The same Config must feed VpnService routes AND WireGuard cryptokey
        // routing. Editing only the Android routes would still drop packets.
        var updated = field.replace(text) { "AllowedIPs = ${routes.joinToString(", ")}" }
        if (internet) {
            val realIPv6 = base.`interface`.addresses.any { it.address is Inet6Address }
            val configured = saved.optString("dns").ifBlank {
                base.`interface`.dnsServers.joinToString(",") { it.hostAddress ?: "" }
            }.ifBlank { "1.1.1.1,1.0.0.1" }
            val dns = configured.split(Regex("[,\\s]+")).filter { it.isNotBlank() }.map {
                val ip = InetAddresses.parse(it)
                require(!ip.isAnyLocalAddress && !ip.isLoopbackAddress && !ip.isMulticastAddress && !ip.isLinkLocalAddress) { "DNS Server không hợp lệ." }
                ip
            }.filter { it is Inet4Address || realIPv6 }
            require(dns.isNotEmpty()) { "Server chưa cấp IPv6; cần DNS IPv4 để dùng Internet." }
            updated = Regex("^[\\t ]*DNS[\\t ]*=[^\\r\\n]*(?:\\r?\\n)?", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE)).replace(updated, "")
            var additions = "DNS = " + (dns.map { it.hostAddress } + base.`interface`.dnsSearchDomains).joinToString(", ") + "\n"
            if (!realIPv6) {
                // Keep IPv6 inside the TUN, never on the physical Internet. The
                // server does not authorize this source; apps fall back to IPv4.
                val bytes = ByteArray(16)
                byteArrayOf(0xfd.toByte(), 0, 0x56, 0x50, 0x4e, 0x32, 0xff.toByte(), 0xff.toByte()).copyInto(bytes)
                base.`interface`.addresses.firstOrNull { it.address is Inet4Address }?.address?.address?.copyInto(bytes, 12)
                additions += "Address = ${InetAddress.getByAddress(bytes).hostAddress}/128\n"
            }
            val section = Regex("^\\[Interface\\][\\t ]*\\r?$", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
            require(section.findAll(updated).count() == 1) { "Cấu hình Interface không hợp lệ." }
            updated = section.replace(updated) { "[Interface]\n" + additions.trimEnd() }
        }
        return Config.parse(ByteArrayInputStream(updated.toByteArray()))
    }
    fun routes(saved: JSONObject) = effective(saved).peers.flatMap { p -> p.allowedIps.map { it.toString() } }
}
