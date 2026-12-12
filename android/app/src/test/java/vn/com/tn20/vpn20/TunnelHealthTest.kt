package vn.com.tn20.vpn20

import org.junit.Assert.*
import org.junit.Test

class TunnelHealthTest {
    @Test fun replacementRequiresAHandshakeFromTheNewSession() {
        val health = TunnelHealth()
        assertTrue(health.handshakeReady(100000, 110000))
        health.sessionReplaced(100000)
        assertFalse("Old handshake must not prove new session works", health.handshakeReady(100000, 110000))
        assertTrue(health.handshakeReady(110000, 111000))
        health.tunnelReplaced()
        assertTrue(health.handshakeReady(120000, 121000))
        assertFalse(health.handshakeReady(120000, 301000))
    }
    @Test fun lostControlPongsDoNotInterruptFlowingVPNPackets() {
        val health = TunnelHealth()
        assertFalse(health.recycleAfterProbeFailures(3, 100000, 110000))
        assertFalse(health.recycleAfterProbeFailures(50, 100000, 140000))
        assertTrue(health.recycleAfterProbeFailures(3, 100000, 146000))
        assertFalse(health.recycleAfterProbeFailures(2, 0, 146000))
        assertTrue(health.recycleAfterProbeFailures(3, 0, 146000))
    }
}
