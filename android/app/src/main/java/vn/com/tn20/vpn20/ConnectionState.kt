package vn.com.tn20.vpn20

/** UI state has no dependency on native VPN classes at application launch. */
object ConnectionState {
    @Volatile var activeServerId = ""
    @Volatile var serviceRunning = false
    @Volatile var paired = false
    @Volatile var backgroundLockHeld = false
    @Volatile var alwaysOn = false
    @Volatile var vpnNetwork: android.net.Network? = null
    @Volatile var transportStats = "no session"
    @Volatile var tunnelStats = "{}"
    @Volatile var physicalNetwork = "none"
    @Volatile var path = "disconnected"
    @Volatile var routesReady = false
    @Volatile var internetViaServer = false
    @Volatile var snapshotAt = 0L
    @Volatile var sessionRestarts = 0
    @Volatile var lastRestart = "none"
    @Volatile var lastLANCheck = "Chưa kiểm tra LAN"
    @Volatile var routes = ""
    @Volatile var message = "Chưa kết nối"
}
