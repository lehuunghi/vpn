package vn.com.tn20.vpn20

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.os.SystemClock
import org.json.JSONObject
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.SocketTimeoutException

object LANCheck {
    fun run(context: Context, target: String, port: Int, http: Boolean): String {
        if (!LANRoutes.privateAddress(target) || port !in 1..65535) return "Nhập IP LAN riêng và cổng từ 1 đến 65535."
        val saved = try { JSONObject(Vault(context).load() ?: return "Ghép thiết bị trước khi kiểm tra.") }
            catch (_: Exception) { return "Không đọc được cấu hình; hãy ghép lại bằng mã mời mới." }
        val config = try { ProfileConfig.effective(saved) } catch (_: Exception) { return "Cấu hình tuyến không hợp lệ; kiểm tra mạng LAN đã nhập." }
        val routes = config.peers.flatMap { p -> p.allowedIps.map { it.toString() } }
        if (!LANRoutes.covers(routes, target)) return "APK chưa có tuyến tới $target. Thêm mạng LAN hoặc IP /32 ở trên rồi Lưu LAN và kết nối lại."
        val manager = context.getSystemService(ConnectivityManager::class.java)
        val addresses = config.`interface`.addresses.map { it.address.hostAddress }.toSet()
        val expectedRoutes = config.peers.flatMap { it.allowedIps }
        val candidates = listOfNotNull(ConnectionState.vpnNetwork) + manager.allNetworks.sortedByDescending { it.networkHandle }
        val network = candidates.firstOrNull {
            manager.getNetworkCapabilities(it)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true &&
                manager.getLinkProperties(it)?.let { properties ->
                    properties.linkAddresses.any { address -> address.address.hostAddress in addresses } &&
                    expectedRoutes.all { prefix -> properties.routes.any { route -> route.destination.prefixLength == prefix.mask && route.destination.address == prefix.address } }
                } == true
        } ?: return "Chưa có mạng VPN20 hoạt động. Bấm Kết nối, chờ rồi kiểm tra lại."
        val number = LANRoutes.address(target)
        val address = InetAddress.getByAddress(ByteArray(4) { ((number ushr ((3-it)*8)) and 255).toByte() })
        var tcpOpened = false
        return try {
            // Bind to the VPN, so a physical-LAN shortcut cannot pass this check.
            network.socketFactory.createSocket().use { socket ->
                socket.connect(InetSocketAddress(address, port), 10000)
                tcpOpened = true
                if (!http) return "Đã thiết lập TCP tới $target:$port qua VPN. Chưa xác nhận dịch vụ trả dữ liệu; thử bằng ứng dụng SMB/RDP tương ứng."
                val deadline = SystemClock.elapsedRealtime() + 10000
                socket.getOutputStream().write("GET / HTTP/1.0\r\nHost: $target\r\nConnection: close\r\n\r\n".toByteArray(Charsets.US_ASCII))
                val line = StringBuilder()
                while (line.length < 256) {
                    val left = deadline-SystemClock.elapsedRealtime()
                    if (left <= 0) throw SocketTimeoutException()
                    socket.soTimeout = left.coerceAtMost(1500).toInt()
                    val value = socket.getInputStream().read()
                    if (value < 0 || value == 10) break
                    if (value != 13) line.append(value.toChar())
                }
                if (Regex("^HTTP/[0-9]+\\.[0-9]+ [1-5][0-9]{2}(?: .*)?$").matches(line)) "Đã nhận phản hồi HTTP từ $target:$port qua VPN. Dịch vụ web có trả dữ liệu."
                else "TCP đã mở nhưng không nhận được phản hồi HTTP hợp lệ. Kiểm tra đúng cổng web; tắt kiểm tra HTTP nếu dùng SMB/RDP hoặc HTTPS."
            }
        } catch (failure: Exception) {
            val code = when (failure) {
                is SocketTimeoutException -> "timeout"
                is java.net.NoRouteToHostException -> "no_route"
                is java.net.ConnectException -> "connect_failed"
                is SecurityException -> "permission_denied"
                else -> "socket_error"
            }
            if (tcpOpened) "TCP đã mở nhưng dịch vụ chưa trả dữ liệu ($code). Bắt tay chưa chứng minh LAN dùng được; kiểm tra chuyển tiếp trên Server và cổng dịch vụ."
            else "Không mở được TCP tới $target:$port qua VPN ($code). Kiểm tra tuyến, dịch vụ và firewall; cổng này phải có dịch vụ đang lắng nghe."
        }
    }
}
