package vn.com.tn20.vpn20

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Intent
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.VpnService
import android.os.Build
import android.system.OsConstants
import com.wireguard.config.Config
import com.wireguard.crypto.KeyPair
import mobile.Mobile
import mobile.Protector
import mobile.Session
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/** The only VpnService: WireGuard owns its TUN, Tailcat owns protected sockets. */
class VPN20Service : VpnService() {
    private var status: String
        get() = ConnectionState.message
        set(value) { ConnectionState.message = value }
    private val worker = Executors.newSingleThreadScheduledExecutor()
    private var wireGuardTunnel: mobile.Tunnel? = null
    private val tunnelLock = Any()
    private var session: Session? = null
    private var profile: JSONObject? = null
    @Volatile private var wanted = false
    @Volatile private var networkChanged = false
    @Volatile private var tunnelUp = false
    private var pathFailures = 0
    private val networks by lazy { getSystemService(ConnectivityManager::class.java) }
    private val callback = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) { networkChanged = true }
        override fun onLost(network: Network) { networkChanged = true }
    }
    override fun onCreate() {
        super.onCreate()
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel("vpn", "Kết nối VPN20", NotificationManager.IMPORTANCE_LOW))
        startForeground(20, Notification.Builder(this, "vpn").setContentTitle("VPN20 Client")
            .setContentText("Kết nối VPN và LAN").setSmallIcon(android.R.drawable.ic_lock_lock).build())
        Mobile.setProtector(object : Protector { override fun protect(fd: Long): Boolean = this@VPN20Service.protect(fd.toInt()) })
        networks.registerNetworkCallback(NetworkRequest.Builder().addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN).build(), callback)
        worker.scheduleWithFixedDelay({ if (wanted) maintain() }, 3, 5, TimeUnit.SECONDS)
    }
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        super.onStartCommand(intent, flags, startId)
        if (intent?.action == "disconnect") {
            wanted = false
            worker.execute { shutdownTunnel(); status = "Đã ngắt kết nối"; stopSelf() }
            return START_NOT_STICKY
        }
        wanted = true
        val invite = intent?.getStringExtra("invite")
        if (invite != null && tunnelUp) {
            status = "Ngắt kết nối trước khi ghép với máy chủ khác."
            return START_NOT_STICKY
        }
        worker.execute {
            try {
                if (invite != null) {
                    wanted = false; shutdownTunnel()
                    status = "Đang ghép thiết bị…"
                    val keys = KeyPair()
                    val identity = Mobile.newIdentity()
                    val response = JSONObject(Mobile.enroll(invite, keys.publicKey.toBase64(), identity))
                    val config = response.getString("config").replace("[Interface]\n", "[Interface]\nPrivateKey = ${keys.privateKey.toBase64()}\n")
                    response.put("config", config).put("identity", identity)
                    // Validate before persisting; a malformed server response never
                    // overwrites a working profile.
                    Config.parse(ByteArrayInputStream(config.toByteArray()))
                    Vault(this).save(response.toString())
                }
                profile = JSONObject(Vault(this).load() ?: error("Quét QR để ghép thiết bị trước."))
                wanted = true; maintain()
            } catch (_: Exception) {
                wanted = false; shutdownTunnel()
                status = "Không ghép/kết nối được. Kiểm tra Internet, quyền VPN hoặc tạo mã mời mới."
                stopSelf()
            }
        }
        return START_NOT_STICKY
    }
    private fun maintain() {
        try {
            val saved = profile ?: return
            if (networkChanged || session?.isClosed != false) {
                networkChanged = false
                session?.close(); session = null
                status = "Đang thiết lập lại kết nối…"
                session = Mobile.connect(saved.getString("address"), saved.getString("identity"))
            }
            if (!wanted) { session?.close(); session = null; return }
            if (!tunnelUp) {
                synchronized(tunnelLock) {
                    if (!wanted) return
                    val config = Config.parse(ByteArrayInputStream(saved.getString("config").toByteArray()))
                    val builder = Builder().setSession("VPN20").setMtu(1280).setBlocking(true)
                    config.`interface`.addresses.forEach { builder.addAddress(it.address, it.mask) }
                    config.`interface`.dnsServers.forEach { builder.addDnsServer(it) }
                    config.`interface`.dnsSearchDomains.forEach { builder.addSearchDomain(it) }
                    config.peers.forEach { peer -> peer.allowedIps.forEach { builder.addRoute(it.address, it.mask) } }
                    builder.allowFamily(OsConstants.AF_INET).allowFamily(OsConstants.AF_INET6)
                    if (Build.VERSION.SDK_INT >= 29) builder.setMetered(false)
                    val descriptor = builder.establish() ?: error("Cần cấp quyền VPN.")
                    val fd = descriptor.detachFd()
                    descriptor.close()
                    wireGuardTunnel = Mobile.startTunnel(fd.toLong(), config.toWgUserspaceString())
                    tunnelUp = true
                }
            }
            val path = session?.path() ?: "disconnected"
            if (path == "reconnecting" || path == "disconnected") {
                pathFailures++
                if (pathFailures >= 3) { session?.close(); session = null; pathFailures = 0 }
            } else pathFailures = 0
            val at = wireGuardTunnel?.latestHandshakeMillis() ?: 0L
            val handshake = at > 0 && System.currentTimeMillis() - at < 180000
            status = if (!handshake) "Đang chờ WireGuard bắt tay. Kiểm tra máy chủ và quyền thiết bị."
                else when (path) {
                    "direct" -> "Đã kết nối · Trực tiếp"
                    "relay" -> "Đã kết nối · Qua relay"
                    else -> "Mất đường truyền · Đang kết nối lại…"
                }
        } catch (_: Exception) {
            session?.close(); session = null
            status = "Mất kết nối. VPN20 tự thử lại; kiểm tra Internet và máy chủ."
        }
    }
    private fun shutdownTunnel() {
        session?.close(); session = null
        synchronized(tunnelLock) {
            wireGuardTunnel?.close(); wireGuardTunnel = null
            tunnelUp = false
        }
    }
    override fun onRevoke() { wanted = false; status = "Quyền VPN đã bị thu hồi."; shutdownTunnel(); stopSelf(); super.onRevoke() }
    override fun onDestroy() {
        wanted = false
        try { networks.unregisterNetworkCallback(callback) } catch (_: Exception) {}
        shutdownTunnel(); worker.shutdownNow()
        super.onDestroy()
    }
}
