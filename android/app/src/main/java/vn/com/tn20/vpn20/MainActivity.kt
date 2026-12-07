package vn.com.tn20.vpn20

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.PowerManager
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import android.widget.Button
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.Switch
import android.widget.TextView
import android.widget.EditText
import android.widget.CheckBox
import android.text.InputType
import org.json.JSONObject
import java.util.concurrent.Executors
import com.google.zxing.integration.android.IntentIntegrator

class MainActivity : Activity() {
    private lateinit var status: TextView
    private lateinit var paired: TextView
    private lateinit var battery: TextView
    private lateinit var connectButton: Button
    private lateinit var disconnectButton: Button
    private var profileError = false
    private var invite: String? = null
    private var pendingLanRoutes: String? = null
    private var pendingInternet: Boolean? = null
    private lateinit var internetOption: CheckBox
    private lateinit var lanRoutesInput: EditText
    private lateinit var lanSummary: TextView
    private lateinit var lanResult: TextView
    private val diagnostics = Executors.newSingleThreadExecutor()
    private val handler = Handler(Looper.getMainLooper())
    private val navy = Color.rgb(21, 49, 67)
    private val muted = Color.rgb(91, 113, 126)
    private val teal = Color.rgb(56, 202, 190)
    private fun dp(value: Int) = (value * resources.displayMetrics.density).toInt()
    private fun shape(color: Int, radius: Int = 20) = GradientDrawable().apply { setColor(color); cornerRadius = dp(radius).toFloat() }
    private fun label(value: String, size: Float, color: Int = navy, bold: Boolean = false) = TextView(this).apply {
        text = value; textSize = size; setTextColor(color)
        if (bold) setTypeface(typeface, Typeface.BOLD)
    }
    private fun column() = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
    private fun space(parent: LinearLayout, height: Int) { parent.addView(View(this), LinearLayout.LayoutParams(1, dp(height))) }
    private fun card(parent: LinearLayout, color: Int = Color.WHITE): LinearLayout = column().apply {
        background = shape(color); setPadding(dp(22), dp(22), dp(22), dp(22)); elevation = dp(2).toFloat()
        parent.addView(this, LinearLayout.LayoutParams(-1, -2).apply { bottomMargin = dp(18) })
    }
    private fun button(value: String, primary: Boolean = false, action: () -> Unit) = Button(this).apply {
        text = value; isAllCaps = false; textSize = 16f; setTextColor(if (primary) navy else Color.WHITE)
        background = shape(if (primary) teal else navy, 14); minHeight = dp(52)
        setPadding(dp(12), dp(10), dp(12), dp(10)); setOnClickListener { action() }
        layoutParams = LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(12) }
    }
    private val refresh = object : Runnable {
        override fun run() { status.text = ConnectionState.message; lanSummary.text = "Tuyến trên APK: ${ConnectionState.routes.ifBlank { "chưa có cấu hình" }}"; updateConnectionControls(); updateBattery(); handler.postDelayed(this, 1000) }
    }
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        invite = state?.getString("pendingInvite")
        pendingLanRoutes = state?.getString("pendingLanRoutes")
        pendingInternet = if (state?.containsKey("internetViaServer") == true) state.getBoolean("internetViaServer") else null
        window.setFlags(WindowManager.LayoutParams.FLAG_SECURE, WindowManager.LayoutParams.FLAG_SECURE)
        window.statusBarColor = Color.rgb(243, 247, 250)
        window.navigationBarColor = Color.rgb(243, 247, 250)
        window.decorView.systemUiVisibility = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR or View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR
        val scroll = ScrollView(this).apply { isFillViewport = true; setBackgroundColor(Color.rgb(243, 247, 250)) }
        val layout = column().apply { setPadding(dp(22), dp(20), dp(22), dp(24)); isFocusableInTouchMode = true }
        scroll.addView(layout)
        scroll.setOnApplyWindowInsetsListener { view, insets ->
            view.setPadding(0, insets.systemWindowInsetTop, 0, insets.systemWindowInsetBottom); insets
        }
        val brand = LinearLayout(this).apply { gravity = Gravity.CENTER_VERTICAL }
        brand.addView(ImageView(this).apply { setImageResource(R.drawable.ic_vpn20); contentDescription = "Biểu tượng VPN20" }, LinearLayout.LayoutParams(dp(64), dp(64)))
        brand.addView(column().apply { addView(label(getString(R.string.app_name), 25f, bold = true)); addView(label("Mạng riêng của bạn", 14f, muted)) })
        layout.addView(brand); space(layout, 24)
        card(layout, navy).apply {
            addView(label("KẾT NỐI VPN", 12f, teal, true)); space(this, 14)
            status = label(ConnectionState.message, 22f, Color.WHITE, true); addView(status)
            space(this, 10); addView(label("Truy cập VPN/LAN và lựa chọn đường Internet của bạn.", 14f, Color.rgb(192, 211, 220)))
            internetOption = CheckBox(this@MainActivity).apply {
                text = "Dùng Internet qua Server"; setTextColor(Color.WHITE); textSize = 16f
                buttonTintList = android.content.res.ColorStateList.valueOf(teal)
                isChecked = pendingInternet ?: false
                setOnCheckedChangeListener { _, checked -> pendingInternet = checked }
            }; addView(internetOption)
            addView(label("Tích rồi bấm Kết nối để dùng Internet của Server. Bỏ tích rồi Kết nối để chỉ VPN/LAN, Internet dùng mạng hiện tại.", 13f, Color.rgb(192, 211, 220)))
            connectButton = button("Ghép thiết bị", true) { invite = null; if (ConnectionState.paired) authorize() else scan() }
            addView(connectButton)
            disconnectButton = button("Ngắt kết nối") {
                BackgroundPrefs(this@MainActivity).wanted = false
                if (VpnService.prepare(this@MainActivity) == null) startService(Intent(this@MainActivity, VPN20Service::class.java).setAction("disconnect"))
                else ConnectionState.message = "Đã ngắt kết nối"
            }
            addView(disconnectButton)
        }
        card(layout).apply {
            addView(label("Thiết bị của bạn", 18f, bold = true)); space(this, 8)
            paired = label("Chưa ghép thiết bị", 14f, muted); addView(paired)
            addView(button("Quét QR để ghép thiết bị") { scan() })
            addView(button("Nhập gói mời") {
                startActivityForResult(Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("application/json"), 30)
            })
        }
        addLANPanel(layout)
        card(layout).apply {
            addView(label("Kết nối nền", 18f, bold = true)); space(this, 8)
            addView(label("VPN tiếp tục hoạt động khi bạn đóng giao diện. Bấm Ngắt kết nối khi bạn muốn tắt VPN.", 14f, muted)); space(this, 10)
            battery = label("", 14f, muted); addView(battery)
            addView(button("Cho phép chạy nền") { allowBackground() })
            addView(button("Thiết lập VPN luôn bật") {
                try { startActivity(Intent(Settings.ACTION_VPN_SETTINGS)) }
                catch (_: Exception) { startActivity(Intent(Settings.ACTION_SETTINGS)) }
            })
            addView(label("Chọn VPN20 trong cài đặt VPN rồi bật VPN luôn bật để Android tự khôi phục. Giữ chế độ chặn kết nối ngoài VPN tắt nếu muốn Internet tiếp tục đi ngoài VPN.", 12f, muted))
            addView(Switch(this@MainActivity).apply {
                text = "Kết nối lại khi khởi động máy"; textSize = 14f; setTextColor(navy); setPadding(0, dp(16), 0, 0)
                isChecked = BackgroundPrefs(this@MainActivity).onBoot
                setOnCheckedChangeListener { _, checked -> BackgroundPrefs(this@MainActivity).onBoot = checked }
            })
            space(this, 10); addView(label("Nếu Android hoặc hãng điện thoại hạn chế chạy nền, hãy đặt Pin của VPN20 thành Không hạn chế. Buộc dừng ứng dụng sẽ dừng VPN.", 12f, muted))
        }
        layout.addView(label("Kết nối riêng tư · Cấu hình lưu an toàn trên thiết bị", 12f, muted).apply { gravity = Gravity.CENTER })
        setContentView(scroll)
        layout.requestFocus()
        window.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_HIDDEN or WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE)
    }
    private fun addLANPanel(layout: LinearLayout) {
        card(layout).apply {
            addView(label("Mạng LAN", 18f, bold = true)); space(this, 8)
            lanSummary = label("Chưa có cấu hình", 14f, muted); addView(lanSummary)
            addView(label("Bổ sung mạng LAN riêng trên thiết bị, không đổi khóa hoặc ghép lại. Dịch vụ và firewall phía Server vẫn phải cho phép truy cập.", 14f, muted))
            lanRoutesInput = EditText(this@MainActivity).apply {
                hint = "192.168.88.0/24 hoặc 192.168.88.77/32"; contentDescription = "Mạng LAN bổ sung"
                isSingleLine = true; textSize = 14f
            }; addView(lanRoutesInput)
            addView(button("Lưu LAN và kết nối lại", true) { setLANRoutes(lanRoutesInput.text.toString()) })
            space(this, 14); addView(label("Kiểm tra qua VPN", 16f, bold = true))
            val target = EditText(this@MainActivity).apply { hint = "IP máy LAN, ví dụ 192.168.88.77"; contentDescription = "IP LAN kiểm tra"; isSingleLine = true; inputType = InputType.TYPE_CLASS_PHONE }
            val port = EditText(this@MainActivity).apply { hint = "Cổng dịch vụ"; setText("80"); contentDescription = "Cổng LAN kiểm tra"; inputType = InputType.TYPE_CLASS_NUMBER }
            val http = CheckBox(this@MainActivity).apply { text = "Kiểm tra phản hồi HTTP (web thường)"; isChecked = true }
            addView(target); addView(port); addView(http)
            addView(label("Cổng này chỉ dùng để kiểm tra, không giới hạn cổng được đi qua VPN. Tắt HTTP khi thử SMB/RDP hoặc HTTPS.", 13f, muted))
            val check = button("Kiểm tra LAN") {}
            check.setOnClickListener {
                val ip = target.text.toString().trim(); val value = port.text.toString().toIntOrNull() ?: 0; val web = http.isChecked
                check.isEnabled = false; lanResult.text = "Đang kiểm tra qua mạng VPN…"
                diagnostics.execute {
                    val result = try { LANCheck.run(this@MainActivity, ip, value, web) } catch (_: Exception) { "Không thực hiện được kiểm tra; thử lại khi VPN đã bật." }
                    ConnectionState.lastLANCheck = result
                    handler.post { if (!isFinishing && !isDestroyed) { lanResult.text = result; check.isEnabled = true } }
                }
            }; addView(check)
            lanResult = label("Chọn IP và một dịch vụ thực sự đang chạy. TCP mở chưa chắc dịch vụ đã trả dữ liệu.", 14f, muted); addView(lanResult)
            addView(button("Sao chép chẩn đoán kết nối") {
                val text = try { ConnectionDiagnostics.report(this@MainActivity) } catch (_: Exception) { "Chưa đọc được chẩn đoán; thử lại khi VPN hoạt động." }
                getSystemService(android.content.ClipboardManager::class.java).setPrimaryClip(android.content.ClipData.newPlainText("VPN20", text))
                android.widget.Toast.makeText(this@MainActivity, "Đã sao chép trạng thái và số đếm gói; không gồm khóa hoặc mã mời.", android.widget.Toast.LENGTH_LONG).show()
            })
        }
    }
    internal fun setLANRoutes(value: String) {
        if (!ConnectionState.paired) { lanResult.text = "Quét QR để ghép thiết bị trước."; return }
        try { pendingLanRoutes = LANRoutes.normalize(value); invite = null; authorize() }
        catch (e: IllegalArgumentException) { lanResult.text = e.message ?: "Tuyến LAN không hợp lệ." }
    }
    internal fun setInternetEnabled(value: Boolean) { internetOption.isChecked = value; invite = null; authorize() }
    private fun scan() {
        if (checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) requestPermissions(arrayOf(Manifest.permission.CAMERA), 22)
        else openScanner()
    }
    private fun updateConnectionControls() {
        if (ConnectionState.paired) profileError = false
        val caption = if (ConnectionState.paired) "Kết nối" else "Ghép thiết bị"
        if (connectButton.text.toString() != caption) connectButton.text = caption
        disconnectButton.visibility = if (ConnectionState.paired) View.VISIBLE else View.GONE
        paired.text = if (profileError) "Cần ghép lại thiết bị." else if (ConnectionState.paired) "Đã ghép thiết bị. Bạn có thể kết nối ngay." else "Quét QR hoặc nhập gói mời để bắt đầu."
    }
    private fun openScanner() {
        IntentIntegrator(this).setCaptureActivity(ScannerActivity::class.java)
            .setDesiredBarcodeFormats(IntentIntegrator.QR_CODE).setOrientationLocked(false)
            .setPrompt("Đặt mã QR vào khung để ghép thiết bị").setBeepEnabled(false).initiateScan()
    }
    private fun updateBattery() {
        val manager = getSystemService(PowerManager::class.java)
        battery.text = if (manager.isIgnoringBatteryOptimizations(packageName)) "Đã miễn tối ưu pin. ${if (ConnectionState.alwaysOn) "VPN luôn bật đang hoạt động." else "Có thể bật VPN luôn bật trong cài đặt Android."}"
            else "Tối ưu pin đang bật. Cho phép chạy nền để giữ kết nối ổn định hơn."
    }
    private fun allowBackground() {
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), 21)
        } else openBatterySettings()
    }
    private fun openBatterySettings() {
        val manager = getSystemService(PowerManager::class.java)
        try {
            if (!manager.isIgnoringBatteryOptimizations(packageName)) startActivity(Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:$packageName")))
            else startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:$packageName")))
        } catch (_: Exception) { startActivity(Intent(Settings.ACTION_SETTINGS)) }
    }
    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, results: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, results)
        if (requestCode == 21) openBatterySettings()
        if (requestCode == 22) {
            if (results.firstOrNull() == PackageManager.PERMISSION_GRANTED) openScanner()
            else ConnectionState.message = "Cần quyền camera để quét QR. Bạn cũng có thể chọn Nhập gói mời."
        }
    }
    internal fun authorize() {
        val prepare = VpnService.prepare(this)
        if (prepare != null) startActivityForResult(prepare, 20) else startVPN()
    }
    private fun startVPN() {
        ConnectionState.message = "Đang kết nối…"
        val request = Intent(this, VPN20Service::class.java).setAction("connect")
        request.putExtra("internetViaServer", internetOption.isChecked)
        invite?.let { request.putExtra("invite", it) }; invite = null
        pendingLanRoutes?.let { request.putExtra("lanRoutes", it) }; pendingLanRoutes = null
        try { startForegroundService(request) } catch (_: Exception) { ConnectionState.message = "Không khởi động được VPN. Kiểm tra quyền VPN và chạy nền." }
    }
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == 20) { if (resultCode == RESULT_OK) startVPN() else ConnectionState.message = "Cần cấp quyền VPN để kết nối."; return }
        if (requestCode == 30) {
            if (resultCode == RESULT_OK) try {
                val bytes = contentResolver.openInputStream(data?.data ?: error("missing file"))?.use { input ->
                    val buffer = ByteArray(8193); var at = 0
                    while (at < buffer.size) { val count = input.read(buffer, at, buffer.size - at); if (count < 0) break; at += count }
                    require(at < buffer.size); buffer.copyOf(at)
                } ?: error("missing file")
                acceptInvite(bytes.toString(Charsets.UTF_8))
            } catch (_: Exception) { ConnectionState.message = "Không đọc được gói mời. Chọn file JSON VPN20 còn hạn." }
            return
        }
        val result = IntentIntegrator.parseActivityResult(requestCode, resultCode, data)
        result?.contents?.let { acceptInvite(it) }
    }
    internal fun acceptInvite(contents: String) {
        try {
            val qr = org.json.JSONObject(contents)
            require(qr.getInt("version") == 1 && qr.getString("platform") in listOf("client", "android") && contents.length < 8192)
            invite = contents; authorize()
        } catch (_: Exception) { ConnectionState.message = "QR không phải mã mời VPN20 hợp lệ." }
    }
    override fun onSaveInstanceState(state: Bundle) { invite?.let { state.putString("pendingInvite", it) }; pendingLanRoutes?.let { state.putString("pendingLanRoutes", it) }; state.putBoolean("internetViaServer", internetOption.isChecked); super.onSaveInstanceState(state) }
    override fun onResume() {
        super.onResume(); handler.post(refresh)
        try {
            val saved = Vault(this).load()?.let { JSONObject(it) }
            ConnectionState.paired = saved != null; profileError = false
            if (saved != null) {
                ConnectionState.routes = ProfileConfig.routes(saved).joinToString(", "); lanRoutesInput.setText(saved.optString("localLanRoutes"))
                ConnectionState.internetViaServer = saved.optBoolean("internetViaServer", false)
                if (pendingInternet == null) internetOption.isChecked = ConnectionState.internetViaServer
            }
        }
        catch (_: Exception) { ConnectionState.paired = false; profileError = true }
        updateConnectionControls()
    }
    override fun onPause() { handler.removeCallbacks(refresh); super.onPause() }
    override fun onDestroy() { diagnostics.shutdownNow(); super.onDestroy() }
}
