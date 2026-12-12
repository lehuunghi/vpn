package vn.com.tn20.vpn20

import android.net.LinkProperties
import org.json.JSONArray
import org.json.JSONObject

/** Feed the same underlay used by protected sockets to native endpoint discovery. */
object PhysicalNetwork {
    fun snapshot(properties: LinkProperties?): String {
        val name = properties?.interfaceName ?: ""
        val index = try { java.net.NetworkInterface.getByName(name)?.index ?: 0 } catch (_: Exception) { 0 }
        val addresses = properties?.linkAddresses?.mapNotNull { link ->
            link.address.hostAddress?.substringBefore('%')?.let { "$it/${link.prefixLength}" }
        }?.distinct()?.sorted() ?: emptyList()
        return JSONObject().put("name", name).put("index", index.coerceAtLeast(0))
            .put("mtu", properties?.mtu ?: 0).put("addresses", JSONArray(addresses))
            .put("revision", properties?.hashCode() ?: 0).toString()
    }
}
