package vn.com.tn20.vpn20

/** UI state has no dependency on native VPN classes at application launch. */
object ConnectionState {
    @Volatile var serviceRunning = false
    @Volatile var message = "Chưa kết nối. Quét QR để ghép thiết bị."
}
