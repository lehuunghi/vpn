package vn.com.tn20.vpn20

import org.junit.Assert.*
import org.junit.Test

class LANRoutesTest {
    @Test fun missingLANAndAddedLAN() {
        assertFalse(LANRoutes.covers(listOf("10.8.0.0/24"), "192.168.88.77"))
        val extra = LANRoutes.normalize("192.168.88.66/24,192.168.88.0/24")
        assertEquals("192.168.88.0/24", extra)
        assertTrue(LANRoutes.covers(listOf("10.8.0.0/24", extra), "192.168.88.77"))
        assertFalse(LANRoutes.covers(listOf(extra), "192.168.89.77"))
        assertEquals("192.168.88.77/32", LANRoutes.normalize("192.168.88.77"))
        assertEquals("172.16.0.0/12", LANRoutes.normalize("172.31.4.8/12"))
    }
    @Test fun rejectDefaultPublicAndMalformedNetworks() {
        for (value in listOf("0.0.0.0/0", "10.0.0.0/1", "172.16.0.0/8", "192.168.0.0/15", "8.8.8.8", "192.168.999.1/24", "192.168.1.1/33", "example.com", "192.168.88.0/24,")) {
            try { LANRoutes.normalize(value); fail("accepted $value") } catch (_: IllegalArgumentException) { }
        }
    }
}
