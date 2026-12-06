package vn.com.tn20.vpn20

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import com.google.zxing.integration.android.IntentIntegrator

class MainActivity : Activity() {
    private lateinit var status: TextView
    private var invite: String? = null
    private val handler = Handler(Looper.getMainLooper())
    private val refresh = object : Runnable {
        override fun run() { status.text = VPN20Service.status; handler.postDelayed(this, 1000) }
    }
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        window.setFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE, android.view.WindowManager.LayoutParams.FLAG_SECURE)
        val layout = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setPadding(40, 64, 40, 24) }
        layout.addView(TextView(this).apply { text = "VPN20 Client"; textSize = 28f })
        layout.addView(TextView(this).apply { text = "Truy cập mạng VPN và LAN. Internet tiếp tục dùng mạng hiện tại." })
        status = TextView(this).apply { textSize = 18f; setPadding(0, 32, 0, 32) }
        layout.addView(status)
        layout.addView(Button(this).apply { text = "Quét QR để ghép thiết bị"; setOnClickListener {
            IntentIntegrator(this@MainActivity).setDesiredBarcodeFormats(IntentIntegrator.QR_CODE)
                .setPrompt("Quét mã mời Android từ quản trị VPN20").setBeepEnabled(false).initiateScan()
        } })
        layout.addView(Button(this).apply { text = "Kết nối"; setOnClickListener { invite = null; authorize() } })
        layout.addView(Button(this).apply { text = "Ngắt kết nối"; setOnClickListener {
            startService(Intent(this@MainActivity, VPN20Service::class.java).setAction("disconnect"))
        } })
        setContentView(layout)
    }
    private fun authorize() {
        val prepare = VpnService.prepare(this)
        if (prepare != null) startActivityForResult(prepare, 20) else startVPN()
    }
    private fun startVPN() {
        val request = Intent(this, VPN20Service::class.java).setAction("connect")
        invite?.let { request.putExtra("invite", it) }; invite = null
        startForegroundService(request)
    }
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == 20) { if (resultCode == RESULT_OK) startVPN() else VPN20Service.status = "Cần cấp quyền VPN để kết nối."; return }
        val result = IntentIntegrator.parseActivityResult(requestCode, resultCode, data)
        result?.contents?.let {
            try {
                val qr = org.json.JSONObject(it)
                require(qr.getInt("version") == 1 && qr.getString("platform") == "android" && it.length < 8192)
                invite = it; authorize()
            } catch (_: Exception) { VPN20Service.status = "QR không phải mã mời Android VPN20 hợp lệ." }
        }
    }
    override fun onResume() { super.onResume(); handler.post(refresh) }
    override fun onPause() { handler.removeCallbacks(refresh); super.onPause() }
}
