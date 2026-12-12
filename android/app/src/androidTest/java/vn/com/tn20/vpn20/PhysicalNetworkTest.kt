package vn.com.tn20.vpn20

import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import mobile.Mobile
import org.json.JSONObject
import org.json.JSONArray
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class PhysicalNetworkTest {
    @Test fun frameworkSnapshotSuppliesNativeIPv4IPv6AndNetworkLoss() {
        assertFalse("Requires an idle test installation", ConnectionState.serviceRunning)
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val manager = context.getSystemService(ConnectivityManager::class.java)
        val physical = manager.allNetworks.firstOrNull { network ->
            manager.getNetworkCapabilities(network)?.let { it.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN) && it.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) } == true
        }?.let { manager.getLinkProperties(it) }
        try {
            // LinkAddress constructors are hidden in the public Android SDK.
            // Exercise both families through the real JNI/netmon boundary;
            // use the framework-owned LinkProperties for live restoration.
            val dualStack = JSONObject().put("name", "vpn20-test-underlay").put("index", 7).put("mtu", 1420)
                .put("addresses", JSONArray(listOf("192.0.2.20/24", "2001:db8::20/64", "fe80::20/64")))
            Mobile.updateAndroidNetworkState(dualStack.toString())
            val state = JSONObject(Mobile.androidNetworkState())
            assertEquals(1, state.getInt("interfaces"))
            assertEquals(1, state.getInt("ipv4"))
            assertEquals(1, state.getInt("ipv6"))
            assertTrue(state.getBoolean("have_ipv4")); assertTrue(state.getBoolean("have_ipv6"))
            assertTrue(state.getBoolean("default_route")); assertTrue(state.getBoolean("underlay_match"))
            assertFalse("Diagnostics exposed an IP address", state.toString().contains("192.0.2.20"))
            assertFalse(state.toString().contains("2001:db8"))
            try { Mobile.updateAndroidNetworkState("invalid") } catch (_: Exception) { }
            assertEquals("Corrupt snapshot cleared the working network", 1, JSONObject(Mobile.androidNetworkState()).getInt("interfaces"))
            Mobile.updateAndroidNetworkState(PhysicalNetwork.snapshot(null))
            val lost = JSONObject(Mobile.androidNetworkState())
            assertEquals(0, lost.getInt("interfaces"))
            assertFalse(lost.getBoolean("have_ipv4")); assertFalse(lost.getBoolean("have_ipv6"))
            assertFalse(lost.getBoolean("default_route"))
        } finally {
            Mobile.updateAndroidNetworkState(PhysicalNetwork.snapshot(physical))
        }
    }
}
