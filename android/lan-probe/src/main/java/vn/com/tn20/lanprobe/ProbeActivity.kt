package vn.com.tn20.lanprobe

import android.app.Activity
import android.os.Bundle
import android.widget.TextView
import java.net.InetSocketAddress
import java.net.Socket
import java.net.URL
import javax.net.ssl.HttpsURLConnection

/** CI-only, different UID, no VPN APIs or binding to a Network. Literal fixed
 * fixture destination; no URLs, invitation, credentials or storage involved. */
class ProbeActivity : Activity() {
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        val result = TextView(this).apply { text = "VPN20_PROBE_WAITING"; textSize = 22f }
        setContentView(result)
        Thread {
            val text = try {
                if (intent.getStringExtra("mode") == "physical") {
                    // Ordinary app process: no protect(), Network binding or
                    // VPN API. Fixture DNS cannot resolve/serve this HTTPS URL.
                    val connection = URL("https://tailcat.dev/derpmap.json").openConnection() as HttpsURLConnection
                    try {
                        connection.connectTimeout = 15000; connection.readTimeout = 15000
                        check(connection.responseCode == 200)
                        check(connection.inputStream.bufferedReader().readText().contains("Regions"))
                    } finally { connection.disconnect() }
                } else Socket().use { socket ->
                    val host = if (intent.getStringExtra("mode") == "internet") "vpn20-fixture.test" else "192.168.200.1"
                    socket.connect(InetSocketAddress(host, 18991), 15000)
                    socket.soTimeout = 15000
                    socket.getOutputStream().write("GET / HTTP/1.0\r\nHost: 192.168.200.1\r\nConnection: close\r\n\r\n".toByteArray(Charsets.US_ASCII))
                    val response = socket.getInputStream().bufferedReader(Charsets.US_ASCII).readText()
                    check(response.startsWith("HTTP/1.") && response.contains("VPN20 LAN HTTP response"))
                }
                "VPN20_PROBE_OK"
            } catch (_: Exception) { "VPN20_PROBE_FAILED" }
            runOnUiThread { result.text = text }
        }.start()
    }
}
