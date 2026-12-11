package vn.com.tn20.vpn20

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import android.os.PowerManager
import android.os.SystemClock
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
import java.util.concurrent.atomic.AtomicLong
import java.util.concurrent.ConcurrentHashMap

/** The only VpnService: WireGuard owns its TUN, Tailcat owns protected sockets. */
class VPN20Service : VpnService() {
    private var status: String
        get() = ConnectionState.message
        set(value) {
            if (destroyed) return
            ConnectionState.message = value
            getSystemService(NotificationManager::class.java).notify(20, notification(value))
        }
    private val worker = Executors.newSingleThreadScheduledExecutor()
    private var wireGuardTunnel: mobile.Tunnel? = null
    private var vpnInterface: ParcelFileDescriptor? = null
    private var interfacePredecessors = emptySet<Network>()
    private var activeConfig: Config? = null
    private val tunnelLock = Any()
    private var session: Session? = null
    private var profile: JSONObject? = null
    @Volatile private var wanted = false
    @Volatile private var networkChanged = false
    @Volatile private var tunnelUp = false
    @Volatile private var destroyed = false
    private val requests = AtomicLong()
    private var pathFailures = 0
    private var lastHandshakeRequest = 0L
    private var unhealthySince = 0L
    private val health = TunnelHealth()
    private var underlyingSignature = ""
    @Volatile private var underlyingNetwork: Network? = null
    private val wakeGuard = Any()
    private val wakeLock by lazy { getSystemService(PowerManager::class.java).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "VPN20:transport").apply { setReferenceCounted(false) } }
    private var lastWakeLease = 0L
    private val networks by lazy { getSystemService(ConnectivityManager::class.java) }
    private val knownNetworks = ConcurrentHashMap.newKeySet<Network>()
    private val callback = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) { knownNetworks.add(network); scheduleNetworkUpdate() }
        override fun onLost(network: Network) { knownNetworks.remove(network); scheduleNetworkUpdate() }
        override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) { scheduleNetworkUpdate() }
        override fun onLinkPropertiesChanged(network: Network, properties: android.net.LinkProperties) { scheduleNetworkUpdate() }
    }
    private fun scheduleNetworkUpdate() {
        if (!destroyed && !worker.isShutdown) try {
            worker.execute { if (!destroyed && wanted) { updateUnderlyingNetwork(); if (networkChanged) maintain() } }
        } catch (_: java.util.concurrent.RejectedExecutionException) { }
    }
    private fun renewWakeLease() = synchronized(wakeGuard) {
        if (!wanted || destroyed) return@synchronized
        val now = SystemClock.elapsedRealtime()
        // A bounded lease also releases the CPU if the worker ever stops making
        // progress. No screen lock; only while the user wants an active VPN.
        if (!wakeLock.isHeld || now - lastWakeLease > 300000) {
            wakeLock.acquire(600000); lastWakeLease = now
        }
        ConnectionState.backgroundLockHeld = wakeLock.isHeld
    }
    private fun releaseWakeLease() = synchronized(wakeGuard) {
        if (wakeLock.isHeld) wakeLock.release()
        ConnectionState.backgroundLockHeld = false
    }
    private fun updateUnderlyingNetwork() {
        val chosen = knownNetworks.mapNotNull { network ->
            val caps = networks.getNetworkCapabilities(network) ?: return@mapNotNull null
            if (!caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN) || !caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)) return@mapNotNull null
            val score = (if (caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)) 100 else 0) + when {
                caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) -> 30
                caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) -> 20
                caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) -> 10
                else -> 0
            }
            network to score
        }.maxByOrNull { it.second }?.first
        val properties = chosen?.let { networks.getLinkProperties(it) }
        // Android's sandbox denies Go interface enumeration; its CLI fallback
        // can infer the VPN's own address after /0 is installed. Publish actual
        // underlay addresses before a Tailcat engine/netcheck is constructed.
        if (chosen != null && properties?.interfaceName.isNullOrBlank()) return
        val physical = PhysicalNetwork.snapshot(properties)
        val previousNetwork = underlyingNetwork
        // A protected IPv4 source probe for 464XLAT must bind to the new
        // physical Network, including during a Wi-Fi/cellular transition.
        underlyingNetwork = chosen
        Mobile.updateAndroidNetworkState(physical)
        val signature = listOf(chosen?.networkHandle, physical, properties?.dnsServers?.sortedBy { it.hostAddress }).joinToString("|")
        val caps = chosen?.let { networks.getNetworkCapabilities(it) }
        val kind = when {
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true -> "wifi"
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) == true -> "cellular"
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) == true -> "ethernet"
            else -> "none"
        }
        ConnectionState.physicalNetwork = "$kind ipv4=${properties?.linkAddresses?.any { it.address is java.net.Inet4Address } == true} ipv6=${properties?.linkAddresses?.any { it.address is java.net.Inet6Address } == true}"
        if (chosen != previousNetwork || signature != underlyingSignature) {
            underlyingSignature = signature
            setUnderlyingNetworks(chosen?.let { arrayOf(it) })
            networkChanged = true
        }
    }
    override fun onCreate() {
        super.onCreate()
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel("vpn", "Kết nối VPN20", NotificationManager.IMPORTANCE_LOW))
        startForeground(20, notification("Đang khởi động kết nối VPN…"))
        ConnectionState.serviceRunning = true
        ConnectionState.message = "Đang khôi phục kết nối…"
        Mobile.setProtector(object : Protector {
            override fun resolve(host: String): String = try {
                underlyingNetwork?.getAllByName(host)?.mapNotNull { it.hostAddress }?.joinToString(",") ?: ""
            } catch (_: Exception) { "" }
            override fun protectLocal(fd: Long): Boolean = this@VPN20Service.protect(fd.toInt())
            override fun protect(fd: Long): Boolean {
                if (!this@VPN20Service.protect(fd.toInt())) return false
                return try {
                    underlyingNetwork?.let { network ->
                        ParcelFileDescriptor.fromFd(fd.toInt()).use { network.bindSocket(it.fileDescriptor) }
                    }
                    true
                } catch (_: Exception) { false }
            }
        })
        // Initial callbacks describe networks already used by the first Tailcat
        // connection. Do not tear it down while its first LAN packets arrive.
        knownNetworks.addAll(networks.allNetworks.filter {
            val capabilities = networks.getNetworkCapabilities(it)
            capabilities?.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN) == true &&
                capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
        })
        updateUnderlyingNetwork()
        networks.registerNetworkCallback(NetworkRequest.Builder().addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN).build(), callback)
        worker.scheduleWithFixedDelay({ if (wanted) maintain() }, 3, 5, TimeUnit.SECONDS)
    }
    private fun notification(message: String): Notification {
        val open = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        val disconnect = PendingIntent.getService(this, 1, Intent(this, VPN20Service::class.java).setAction("disconnect"), PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        return Notification.Builder(this, "vpn").setContentTitle(getString(R.string.app_name))
            .setContentText(message).setSmallIcon(R.drawable.ic_vpn_status)
            .setOngoing(true).setOnlyAlertOnce(true).setContentIntent(open)
            .addAction(Notification.Action.Builder(null, "Ngắt kết nối", disconnect).build()).build()
    }
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        super.onStartCommand(intent, flags, startId)
        val requestID = requests.incrementAndGet()
        val systemAlwaysOn = Build.VERSION.SDK_INT >= 29 && isAlwaysOn
        ConnectionState.alwaysOn = systemAlwaysOn
        if (intent?.action == "remove") {
            val id = intent.getStringExtra("serverId") ?: ""
            worker.execute {
                if (destroyed || requestID != requests.get()) return@execute
                try {
                    val active = profile?.optString("id") == id
                    if (active && systemAlwaysOn) {
                        status = "Tắt VPN luôn bật trong cài đặt Android trước khi xóa Server đang dùng."
                        return@execute
                    }
                    if (active) {
                        wanted = false; BackgroundPrefs(this).wanted = false; releaseWakeLease()
                        shutdownTunnel(); profile = null
                        ConnectionState.routes = ""; ConnectionState.internetViaServer = false
                    }
                    Vault(this).remove(id, active)
                    ConnectionState.paired = Vault(this).list().isNotEmpty()
                    if (!wanted) { status = "Đã xóa Server."; stopSelfResult(startId) }
                } catch (_: Exception) { status = "Chưa xóa được Server. Hãy ngắt VPN và thử lại." }
            }
            return if (wanted) START_STICKY else START_NOT_STICKY
        }
        if (intent?.action == "disconnect") {
            if (systemAlwaysOn) {
                wanted = true; BackgroundPrefs(this).wanted = true; renewWakeLease()
                status = "VPN luôn bật đang hoạt động. Tắt VPN luôn bật trong cài đặt Android để ngắt."
                return START_STICKY
            }
            BackgroundPrefs(this).wanted = false
            wanted = false
            releaseWakeLease()
            worker.execute {
                if (destroyed || requestID != requests.get()) return@execute
                wanted = false; BackgroundPrefs(this).wanted = false
                shutdownTunnel(); status = "Đã ngắt kết nối"; stopSelfResult(startId)
            }
            return START_NOT_STICKY
        }
        if ((intent == null || intent.action == "resume") && ((!BackgroundPrefs(this).wanted && !systemAlwaysOn) || VpnService.prepare(this) != null)) {
            stopSelfResult(startId)
            return START_NOT_STICKY
        }
        val previousWanted = wanted
        wanted = true
        renewWakeLease()
        val invite = intent?.getStringExtra("invite")
        val enrollOnly = intent?.getBooleanExtra("enrollOnly", false) == true
        val requestedServer = try { intent?.getStringExtra("serverId")
            ?: if (intent == null || intent.action == "resume") Vault(this).resumeId() else Vault(this).selectedId() } catch (_: Exception) { "" }
        val internet = if (intent?.hasExtra("internetViaServer") == true) intent.getBooleanExtra("internetViaServer", false) else null
        val reconnect = intent?.action == "connect" && invite == null
        worker.execute {
            try {
                if (invite != null) {
                    status = "Đang ghép thiết bị…"
                    val keys = KeyPair()
                    val identity = Mobile.newIdentity()
                    val response = JSONObject(Mobile.enroll(invite, keys.publicKey.toBase64(), identity))
                    val config = response.getString("config").replace("[Interface]\n", "[Interface]\nPrivateKey = ${keys.privateKey.toBase64()}\n")
                    response.put("config", config).put("identity", identity)
                    // Validate before persisting; a malformed server response never
                    // overwrites a working profile.
                    response.put("localLanRoutes", "")
                    response.put("internetViaServer", false)
                    ProfileConfig.effective(response)
                    if (destroyed || requestID != requests.get()) return@execute
                    Vault(this).add(response, intent?.getStringExtra("serverName") ?: "Server mới")
                    if (enrollOnly) {
                        wanted = previousWanted; BackgroundPrefs(this).wanted = previousWanted
                        status = "Đã thêm server. Chọn server và bấm Kết nối."
                        if (!previousWanted) { releaseWakeLease(); stopSelfResult(startId) }
                        return@execute
                    }
                    shutdownTunnel()
                }
                val next = JSONObject(Vault(this).load(if (invite != null) null else requestedServer) ?: error("Quét QR để ghép thiết bị trước."))
                if (destroyed || requestID != requests.get()) return@execute
                // A server change must release the old TUN, routes and DNS.
                if (profile?.optString("id") != next.optString("id")) shutdownTunnel()
                profile = next
                ConnectionState.activeServerId = next.getString("id")
                if (internet != null && internet != profile!!.optBoolean("internetViaServer", false)) {
                    val updated = JSONObject(profile.toString())
                    if (internet != null) updated.put("internetViaServer", internet)
                    ProfileConfig.effective(updated)
                    Vault(this).save(updated.toString())
                    shutdownTunnel()
                    profile = updated
                } else if (reconnect) shutdownTunnel(keepInterface = true)
                if (destroyed || requestID != requests.get()) return@execute
                ConnectionState.paired = true
                ConnectionState.routes = ProfileConfig.routes(profile!!).joinToString(", ")
                ConnectionState.internetViaServer = profile!!.optBoolean("internetViaServer", false)
                ConnectionState.activeServerId = profile!!.getString("id")
                BackgroundPrefs(this).wanted = true
                wanted = true; maintain(requestID)
            } catch (_: Exception) {
                if (destroyed || requestID != requests.get()) return@execute
                if (previousWanted && profile != null) {
                    wanted = true; BackgroundPrefs(this).wanted = true
                    status = "Chưa cập nhật được. Giữ cấu hình VPN đã lưu; kiểm tra mã mời hoặc tuyến LAN."
                    return@execute
                }
                BackgroundPrefs(this).wanted = false
                wanted = false; releaseWakeLease(); shutdownTunnel()
                status = "Không ghép/kết nối được. Kiểm tra Internet, quyền VPN hoặc tạo mã mời mới."
                stopSelfResult(startId)
            }
        }
        return START_STICKY
    }
    private fun maintain(expectedRequest: Long = requests.get()) {
        if (destroyed || !wanted || expectedRequest != requests.get()) return
        try {
            renewWakeLease()
            ConnectionState.alwaysOn = Build.VERSION.SDK_INT >= 29 && isAlwaysOn
            var saved = profile ?: return
            ConnectionState.activeServerId = saved.getString("id")
            updateUnderlyingNetwork()
            if (underlyingNetwork == null) {
                ConnectionState.path = "offline"
                status = "Chưa có mạng Internet. VPN20 sẽ kết nối lại khi có mạng."
                return
            }
            var requestHandshake = false
            if (networkChanged || session?.isClosed != false) {
                ConnectionState.lastRestart = if (networkChanged) "physical_network_changed" else "udp_session_closed"
                ConnectionState.sessionRestarts++
                health.sessionReplaced(wireGuardTunnel?.latestHandshakeMillis() ?: 0L)
                networkChanged = false
                session?.close(); session = null
                status = "Đang thiết lập lại kết nối…"
                session = Mobile.connect(saved.getString("address"), saved.getString("identity"))
                if (!tunnelUp) {
                    // Refresh published LAN routes for an already paired device.
                    // Old/offline servers keep the last validated local snapshot.
                    try {
                        val updated = ProfileConfig.withNetwork(saved, session!!.networkConfig())
                        if (destroyed || !wanted || expectedRequest != requests.get()) return
                        if (vpnInterface != null && !ProfileConfig.sameNetwork(saved,updated)) synchronized(tunnelLock) {
                            vpnInterface?.close();vpnInterface=null
                            ConnectionState.routesReady=false
                        }
                        Vault(this).save(updated.toString())
                        profile = updated; saved = updated
                    } catch (_: Exception) { }
                }
                requestHandshake = true
            }
            if (!wanted || expectedRequest != requests.get()) { session?.close(); session = null; return }
            if (!tunnelUp) {
                synchronized(tunnelLock) {
                    if (!wanted || expectedRequest != requests.get()) return
                    val config = ProfileConfig.effective(saved)
                    ConnectionState.routes = config.peers.flatMap { p -> p.allowedIps.map { it.toString() } }.joinToString(", ")
                    if (vpnInterface == null) {
                        val builder = Builder().setSession(getString(R.string.app_name)).setMtu(1280).setBlocking(true)
                        underlyingNetwork?.let { builder.setUnderlyingNetworks(arrayOf(it)) }
                        config.`interface`.addresses.forEach { builder.addAddress(it.address, it.mask) }
                        config.`interface`.dnsServers.forEach { builder.addDnsServer(it) }
                        config.`interface`.dnsSearchDomains.forEach { builder.addSearchDomain(it) }
                        config.peers.forEach { peer -> peer.allowedIps.forEach { builder.addRoute(it.address, it.mask) } }
                        builder.allowFamily(OsConstants.AF_INET).allowFamily(OsConstants.AF_INET6)
                        if (Build.VERSION.SDK_INT >= 29) builder.setMetered(false)
                        interfacePredecessors = networks.allNetworks.filter {
                            networks.getNetworkCapabilities(it)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true
                        }.toSet()
                        vpnInterface = builder.establish() ?: error("Cần cấp quyền VPN.")
                    }
                    // WireGuard owns only a duplicate. Retaining the original
                    // keeps Android's Network/routes while native WG restarts.
                    val fd = ParcelFileDescriptor.dup(vpnInterface!!.fileDescriptor).use { it.detachFd() }
                    wireGuardTunnel = Mobile.startTunnel(fd.toLong(), config.toWgUserspaceString())
                    activeConfig = config
                    tunnelUp = true
                    health.tunnelReplaced()
                    requestHandshake = true
                }
            }
            val path = session?.path() ?: "disconnected"
            ConnectionState.path = path
            ConnectionState.transportStats = session?.stats() ?: "no session"
            ConnectionState.tunnelStats = wireGuardTunnel?.stats() ?: "{}"
            ConnectionState.snapshotAt = SystemClock.elapsedRealtime()
            val lastReceived = session?.lastReceivedMillis() ?: 0L
            val wallNow = System.currentTimeMillis()
            if (path == "reconnecting" || path == "disconnected") {
                pathFailures++
                if (health.recycleAfterProbeFailures(pathFailures, lastReceived, wallNow)) { session?.close(); session = null; pathFailures = 0 }
            } else pathFailures = 0
            val at = wireGuardTunnel?.latestHandshakeMillis() ?: 0L
            val handshake = health.handshakeReady(at, wallNow)
            val routeReady = androidRoutesReady()
            ConnectionState.routesReady = routeReady
            val now = SystemClock.elapsedRealtime()
            if ((requestHandshake || !handshake) && now - lastHandshakeRequest >= 10000) {
                wireGuardTunnel?.requestHandshake(); lastHandshakeRequest = now
            }
            if (handshake && routeReady) unhealthySince = 0L
            else if (path == "direct" || path == "relay") {
                if (unhealthySince == 0L) unhealthySince = now
                if (now - unhealthySince >= 60000) {
                    // Recover a stalled WireGuard device, not merely the UI or
                    // Tailcat session. Keep keys/routes and the foreground VPN.
                    // A new WireGuard device gets a new loopback source port.
                    // Recreate its bridge too: a live Session deliberately pins
                    // its first source and would reject the replacement port.
                    shutdownTunnel(keepInterface = routeReady)
                }
            }
            if (handshake && routeReady && (path == "direct" || path == "relay")) Vault(this).connected(saved.getString("id"))
            status = if (!handshake) "Đang chờ WireGuard bắt tay. Kiểm tra máy chủ và quyền thiết bị."
                else if (!routeReady) "Đang chờ Android áp dụng tuyến VPN…"
                else when (path) {
                    "direct" -> "Đã kết nối · Trực tiếp"
                    "relay" -> "Đã kết nối · Qua relay"
                    else -> if (health.recentData(lastReceived, wallNow)) "Đã kết nối · Đang kiểm tra đường truyền"
                        else "Mất đường truyền · Đang kết nối lại…"
                }
        } catch (_: Exception) {
            session?.close(); session = null
            status = "Mất kết nối. VPN20 tự thử lại; kiểm tra Internet và máy chủ."
        }
    }
    private fun androidRoutesReady(): Boolean {
        val config = activeConfig ?: return false
        val network = networks.activeNetwork ?: return false
        if (network in interfacePredecessors || networks.getNetworkCapabilities(network)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) != true) return false
        val properties = networks.getLinkProperties(network) ?: return false
        val addresses = config.`interface`.addresses.map { it.address }.toSet()
        if (properties.linkAddresses.none { it.address in addresses }) return false
        val routes = config.peers.flatMap { it.allowedIps }
        if (!routes.all { prefix -> properties.routes.any { route -> route.destination.prefixLength == prefix.mask && route.destination.address == prefix.address } }) return false
        ConnectionState.vpnNetwork = network
        return true
    }
    private fun shutdownTunnel(keepInterface: Boolean = false) {
        unhealthySince = 0L; pathFailures = 0; lastHandshakeRequest = 0L
        session?.close(); session = null
        synchronized(tunnelLock) {
            wireGuardTunnel?.close(); wireGuardTunnel = null
            activeConfig = null
            tunnelUp = false
            ConnectionState.routesReady = false
            if (!keepInterface) {
                ConnectionState.activeServerId = ""
                vpnInterface?.close(); vpnInterface = null
                interfacePredecessors = emptySet()
                ConnectionState.vpnNetwork = null
            }
        }
    }
    override fun onRevoke() { BackgroundPrefs(this).wanted = false; wanted = false; releaseWakeLease(); status = "Quyền VPN đã bị thu hồi."; shutdownTunnel(); stopSelf(); super.onRevoke() }
    override fun onDestroy() {
        destroyed = true
        requests.incrementAndGet()
        ConnectionState.serviceRunning = false
        if (BackgroundPrefs(this).wanted) ConnectionState.message = "Đang khôi phục kết nối…"
        wanted = false
        releaseWakeLease()
        try { networks.unregisterNetworkCallback(callback) } catch (_: Exception) {}
        shutdownTunnel(); worker.shutdownNow()
        stopForeground(STOP_FOREGROUND_REMOVE)
        super.onDestroy()
    }
}
