package vn.com.tn20.vpn20

/** UI state has no dependency on native VPN classes at application launch. */
object ConnectionState {
    @Volatile var serviceRunning = false
    @Volatile var paired = false
    @Volatile var backgroundLockHeld = false
    @Volatile var alwaysOn = false
    @Volatile var vpnNetwork: android.net.Network? = null
    @Volatile var transportStats = "no session"
    @Volatile var routes = ""
    @Volatile var message = "Chưa kết nối"
}
