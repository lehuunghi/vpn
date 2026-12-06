package vn.com.tn20.vpn20

import com.wireguard.config.Config
import org.json.JSONObject
import java.io.ByteArrayInputStream

object ProfileConfig {
    fun effective(saved: JSONObject): Config {
        val text = saved.getString("config")
        val base = Config.parse(ByteArrayInputStream(text.toByteArray()))
        val extra = LANRoutes.normalize(saved.optString("localLanRoutes"))
        if (extra.isBlank()) return base
        require(base.peers.size == 1) { "Cấu hình cần một peer Server." }
        val routes = (base.peers.single().allowedIps.map { it.toString() } + extra.split(", ")).distinct()
        val field = Regex("^[\\t ]*AllowedIPs[\\t ]*=[^\\r\\n]*", setOf(RegexOption.MULTILINE, RegexOption.IGNORE_CASE))
        require(field.findAll(text).count() == 1) { "Cấu hình tuyến không hợp lệ; hãy ghép lại." }
        // The same Config must feed VpnService routes AND WireGuard cryptokey
        // routing. Editing only the Android routes would still drop packets.
        val updated = field.replace(text) { "AllowedIPs = ${routes.joinToString(", ")}" }
        return Config.parse(ByteArrayInputStream(updated.toByteArray()))
    }
    fun routes(saved: JSONObject) = effective(saved).peers.flatMap { p -> p.allowedIps.map { it.toString() } }
}
