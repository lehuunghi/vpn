package vn.com.tn20.vpn20

/** Data and control probes are independent. A lost disco pong must not close
 * a UDP session that is still receiving authenticated VPN frames. */
class TunnelHealth {
    private var handshakeFloor = 0L
    fun sessionReplaced(previousHandshake: Long) { handshakeFloor = previousHandshake }
    fun tunnelReplaced() { handshakeFloor = 0L }
    fun handshakeReady(at: Long, now: Long): Boolean =
        at > handshakeFloor && at > 0 && now - at in -30000L until 180000L
    fun recentData(lastReceived: Long, now: Long): Boolean =
        lastReceived > 0 && now - lastReceived in 0L until 45000L
    fun recycleAfterProbeFailures(failures: Int, lastReceived: Long, now: Long): Boolean =
        failures >= 3 && !recentData(lastReceived, now)
}
