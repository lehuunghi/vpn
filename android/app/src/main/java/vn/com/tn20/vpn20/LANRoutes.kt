package vn.com.tn20.vpn20

/** IPv4-only local LAN additions. Never resolve names or accept Internet routes. */
object LANRoutes {
    data class Prefix(val network: Long, val bits: Int) {
        private val mask = (0xffffffffL shl (32 - bits)) and 0xffffffffL
        fun contains(ip: Long) = (ip and mask) == network
        override fun toString() = (3 downTo 0).joinToString(".") { ((network ushr (it * 8)) and 255).toString() } + "/$bits"
    }
    fun address(raw: String): Long {
        val parts = raw.trim().split('.')
        require(parts.size == 4 && parts.all { it.isNotEmpty() && it.length <= 3 && it.all { c -> c in '0'..'9' } }) { "Nhập địa chỉ IPv4, ví dụ 192.168.88.77." }
        val octets = parts.map { it.toInt() }
        require(octets.all { it in 0..255 }) { "Địa chỉ IPv4 không hợp lệ." }
        return octets.fold(0L) { value, n -> (value shl 8) or n.toLong() }
    }
    private fun prefix(raw: String): Prefix {
        val parts = raw.trim().split('/')
        require(parts.size in 1..2) { "Nhập CIDR LAN, ví dụ 192.168.88.0/24." }
        val bits = if (parts.size == 1) 32 else parts[1].toIntOrNull() ?: -1
        require(bits in 1..32) { "Không hỗ trợ tuyến Internet hoặc mask này." }
        val mask = (0xffffffffL shl (32 - bits)) and 0xffffffffL
        return Prefix(address(parts[0]) and mask, bits)
    }
    private fun privatePrefix(p: Prefix) =
        p.bits >= 8 && (p.network ushr 24) == 10L ||
        p.bits >= 12 && (p.network ushr 20) == 0xac1L ||
        p.bits >= 16 && (p.network ushr 16) == 0xc0a8L
    fun normalize(raw: String): String {
        require(raw.length <= 512) { "Tối đa 8 tuyến LAN." }
        if (raw.isBlank()) return ""
        val entries = raw.split(',')
        require(entries.size <= 8 && entries.none { it.isBlank() }) { "Tối đa 8 tuyến LAN, phân tách bằng dấu phẩy." }
        return entries.map { prefix(it).also { p -> require(privatePrefix(p)) { "Chỉ thêm mạng LAN riêng 10.x, 172.16–31.x hoặc 192.168.x." } } }.distinct().joinToString(", ")
    }
    fun covers(routes: List<String>, target: String): Boolean {
        val ip = address(target)
        return routes.any { try { prefix(it).contains(ip) } catch (_: IllegalArgumentException) { false } }
    }
    fun privateAddress(raw: String): Boolean = try { privatePrefix(Prefix(address(raw), 32)) } catch (_: IllegalArgumentException) { false }
}
