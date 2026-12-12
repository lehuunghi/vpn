package vn.com.tn20.vpn20

import android.Manifest
import android.app.AlertDialog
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
import android.widget.ImageButton
import android.widget.PopupMenu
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
    private var battery: TextView? = null
    private var backgroundDialog: AlertDialog? = null
    private lateinit var connectButton: Button
    private lateinit var disconnectButton: Button
    private lateinit var connectionIcon: ImageView
    private lateinit var internetHint: TextView
    private var profileError = false
    private var invite: String? = null
    private var pendingInternet: Boolean? = null
    private var optionServerId = ""
    private lateinit var internetOption: CheckBox
    private lateinit var serverList: LinearLayout
    private var serverSignature = ""
    private var serverName = "Server mới"
    private var renderedServer = ""
    private val handler = Handler(Looper.getMainLooper())
    private val dark get() = resources.configuration.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK == android.content.res.Configuration.UI_MODE_NIGHT_YES
    private val navy get() = Color.parseColor(if (dark) "#EDF2EF" else "#202725")
    private val muted get() = Color.parseColor(if (dark) "#A8B8B0" else "#66726D")
    private val teal get() = Color.parseColor(if (dark) "#62D6B7" else "#127A65")
    private val canvas get() = Color.parseColor(if (dark) "#151918" else "#F6F7F5")
    private val surface get() = Color.parseColor(if (dark) "#1D2421" else "#FFFFFF")
    private val line get() = Color.parseColor(if (dark) "#343E38" else "#E3E8E5")
    private val selectedSurface get() = Color.parseColor(if (dark) "#203D33" else "#EDF8F3")
    private fun dp(value: Int) = (value * resources.displayMetrics.density).toInt()
    private fun shape(color: Int, radius: Int = 4) = GradientDrawable().apply { setColor(color); cornerRadius = dp(radius).toFloat() }
    private fun label(value: String, size: Float, color: Int = navy, bold: Boolean = false) = TextView(this).apply {
        text = value; textSize = size; setTextColor(color)
        if (bold) setTypeface(typeface, Typeface.BOLD)
    }
    private fun column() = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
    private fun space(parent: LinearLayout, height: Int) { parent.addView(View(this), LinearLayout.LayoutParams(1, dp(height))) }
    private fun card(parent: LinearLayout, color: Int = surface): LinearLayout = column().apply {
        background = shape(color).apply { setStroke(dp(1), line) }; setPadding(dp(16), dp(16), dp(16), dp(16))
        parent.addView(this, LinearLayout.LayoutParams(-1, -2).apply { bottomMargin = dp(10) })
    }
    private fun button(value: String, primary: Boolean = false, action: () -> Unit) = Button(this).apply {
        text = value; isAllCaps = false; textSize = 15f; setTextColor(if (primary) (if (dark) Color.parseColor("#10271F") else Color.WHITE) else navy)
        background = android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(Color.parseColor("#20000000")), shape(if (primary) teal else surface).apply { if (!primary) setStroke(dp(1), line) }, null); minHeight = dp(50)
        setPadding(dp(12), dp(10), dp(12), dp(10)); setOnClickListener { action() }
        layoutParams = LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(12) }
    }
    private fun icon(resource: Int, color: Int) = ImageView(this).apply {
        setImageResource(resource); imageTintList = android.content.res.ColorStateList.valueOf(color)
        importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
    }
    private val refresh = object : Runnable {
        override fun run() { if(status.text.toString()!=ConnectionState.message)status.text = ConnectionState.message; status.setTextColor(if (ConnectionState.message.startsWith("Đã kết nối")) teal else muted); refreshServers(); updateConnectionControls(); updateBattery(); handler.postDelayed(this, 1000) }
    }
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        invite = state?.getString("pendingInvite")
        serverName = state?.getString("serverName") ?: "Server mới"
        pendingInternet = if (state?.containsKey("internetViaServer") == true) state.getBoolean("internetViaServer") else null
        optionServerId = state?.getString("optionServerId") ?: ""
        window.setFlags(WindowManager.LayoutParams.FLAG_SECURE, WindowManager.LayoutParams.FLAG_SECURE)
        window.statusBarColor = canvas
        window.navigationBarColor = canvas
        window.decorView.systemUiVisibility = if (dark) 0 else View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR or View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR
        val scroll = ScrollView(this).apply { isFillViewport = true; setBackgroundColor(canvas) }
        val layout = column().apply { setPadding(dp(16), dp(18), dp(16), dp(20)); isFocusableInTouchMode = true }
        scroll.addView(layout)
        scroll.setOnApplyWindowInsetsListener { view, insets ->
            view.setPadding(0, insets.systemWindowInsetTop, 0, insets.systemWindowInsetBottom); insets
        }
        val brand = LinearLayout(this).apply { gravity = Gravity.CENTER_VERTICAL }
        brand.addView(ImageView(this).apply { setImageResource(R.drawable.ic_vpn20); contentDescription = "Biểu tượng VPN20" }, LinearLayout.LayoutParams(dp(48), dp(48)))
        brand.addView(column().apply { addView(label(getString(R.string.app_name), 22f, bold = true)); addView(label("Mạng riêng của bạn", 12f, muted)) }, LinearLayout.LayoutParams(0, -2, 1f).apply { marginStart = dp(10) })
        brand.addView(ImageButton(this).apply {
            setImageResource(R.drawable.ic_more); imageTintList = android.content.res.ColorStateList.valueOf(navy)
            contentDescription = "Tùy chọn"; tag = "app-options"
            background = android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(Color.parseColor("#18000000")), shape(Color.TRANSPARENT), shape(Color.WHITE))
            setOnClickListener { showOptions(this) }
        }, LinearLayout.LayoutParams(dp(48), dp(48)).apply { marginStart = dp(4) })
        layout.addView(brand); space(layout, 16)
        card(layout).apply {
            addView(label("Kết nối của bạn", 12f, muted)); space(this, 10)
            val compact = resources.configuration.screenWidthDp >= 360 && resources.configuration.fontScale <= 1.15f
            val summary = LinearLayout(this@MainActivity).apply {
                orientation = if (compact) LinearLayout.HORIZONTAL else LinearLayout.VERTICAL
                gravity = Gravity.CENTER_VERTICAL
            }
            val details = LinearLayout(this@MainActivity).apply { gravity = Gravity.CENTER_VERTICAL }
            connectionIcon = icon(R.drawable.ic_connection, muted)
            details.addView(connectionIcon, LinearLayout.LayoutParams(dp(26), dp(26)).apply { marginEnd = dp(12) })
            details.addView(column().apply {
                paired = label("", 20f, navy, true); addView(paired)
                space(this, 5)
                status = label(ConnectionState.message, 12f, muted).apply { accessibilityLiveRegion = View.ACCESSIBILITY_LIVE_REGION_POLITE }
                addView(status)
            }, LinearLayout.LayoutParams(0, -2, 1f))
            summary.addView(details, if (compact) LinearLayout.LayoutParams(0, -2, 1f) else LinearLayout.LayoutParams(-1, -2))
            val actions = column()
            connectButton = button("Ghép thiết bị", true) { invite = null; if (ConnectionState.paired) authorize() else scan() }
            actions.addView(connectButton, LinearLayout.LayoutParams(-1, -2))
            disconnectButton = button("Ngắt kết nối") {
                BackgroundPrefs(this@MainActivity).wanted = false
                if (VpnService.prepare(this@MainActivity) == null) startService(Intent(this@MainActivity, VPN20Service::class.java).setAction("disconnect"))
                else ConnectionState.message = "Đã ngắt kết nối"
            }
            disconnectButton.setTextColor(teal)
            actions.addView(disconnectButton, LinearLayout.LayoutParams(-1, -2))
            summary.addView(actions, LinearLayout.LayoutParams(if (compact) dp(122) else -1, -2).apply {
                if (compact) marginStart = dp(12) else topMargin = dp(16)
            })
            addView(summary)
        }
        card(layout).apply {
            addView(label("Server của bạn", 18f, bold = true))
            space(this, 12)
            serverList = column().apply { tag = "server-list" }; addView(serverList)
            val addServer = button("+ Thêm server") {
                val name = EditText(this@MainActivity).apply { hint = "Tên server"; setText("Server mới"); isSingleLine = true }
                AlertDialog.Builder(this@MainActivity).setTitle("Thêm server").setView(name)
                    .setPositiveButton("Quét QR") { _, _ -> serverName = name.text.toString().trim().take(48).ifBlank { "Server mới" }; scan() }
                    .setNeutralButton("Gói mời") { _, _ ->
                        serverName = name.text.toString().trim().take(48).ifBlank { "Server mới" }
                        startActivityForResult(Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("application/json"), 30)
                    }.setNegativeButton("Hủy", null).show().vpn20Frame()
            }
            addServer.setTextColor(teal)
            addView(addServer, LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(12) })
        }
        card(layout).apply {
            internetOption = CheckBox(this@MainActivity).apply {
                text = "Dùng Internet qua Server"; setTextColor(navy); textSize = 15f; minHeight = dp(48)
                buttonTintList = android.content.res.ColorStateList.valueOf(teal)
                isChecked = pendingInternet ?: false
                setOnCheckedChangeListener { _, checked -> pendingInternet = checked; optionServerId = renderedServer; updateInternetHint(); updateConnectionControls() }
            }; addView(internetOption)
            internetHint = label("", 12f, muted)
            addView(internetHint, LinearLayout.LayoutParams(-1, -2).apply { marginStart = dp(6) })
            updateInternetHint()
        }
        layout.addView(label("Hồ sơ được lưu an toàn trên thiết bị của bạn", 11f, muted).apply { gravity = Gravity.CENTER })
        setContentView(scroll)
        layout.requestFocus()
        window.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_HIDDEN or WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE)
        ClientUpdates(this).apply { schedule();checkAsync();if(intent.action==ClientUpdates.INSTALL){intent.action=null;installReady()} }
    }
    private fun showOptions(anchor: View) {
        PopupMenu(this, anchor, Gravity.END).apply {
            menu.add(0, 1, 0, "Cập nhật")
            menu.add(0, 2, 1, "Kết nối nền")
            setOnMenuItemClickListener { item ->
                when (item.itemId) { 1 -> ClientUpdates(this@MainActivity).show(); 2 -> showBackgroundSettings() }
                true
            }
            show()
        }
    }
    private fun showBackgroundSettings() {
        backgroundDialog?.dismiss()
        val content = column().apply { tag = "background-settings"; setPadding(dp(20), dp(8), dp(20), dp(20)) }
        content.addView(label("VPN tiếp tục hoạt động khi bạn đóng giao diện. Bấm Ngắt kết nối khi bạn muốn tắt VPN.", 14f, muted).apply { setLineSpacing(dp(3).toFloat(), 1f) })
        space(content, 16)
        val batteryLabel = label("", 14f, muted).apply { tag = "background-battery"; setLineSpacing(dp(3).toFloat(), 1f) }
        battery = batteryLabel; content.addView(batteryLabel); updateBattery()
        content.addView(button("Cho phép chạy nền") { allowBackground() }.apply { tag = "background-allow" })
        space(content, 8)
        content.addView(button("Thiết lập VPN luôn bật") {
            try { startActivity(Intent(Settings.ACTION_VPN_SETTINGS)) }
            catch (_: Exception) { startActivity(Intent(Settings.ACTION_SETTINGS)) }
        })
        content.addView(label("Chọn VPN20 trong cài đặt VPN rồi bật VPN luôn bật để Android tự khôi phục. Giữ chế độ chặn kết nối ngoài VPN tắt nếu muốn Internet tiếp tục đi ngoài VPN.", 12f, muted).apply {
            setLineSpacing(dp(3).toFloat(), 1f)
            layoutParams = LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(14); bottomMargin = dp(16) }
        })
        content.addView(Switch(this).apply {
            text = "Kết nối lại khi khởi động máy"; textSize = 14f; setTextColor(navy); minHeight = dp(48)
            isChecked = BackgroundPrefs(this@MainActivity).onBoot
            setOnCheckedChangeListener { _, checked -> BackgroundPrefs(this@MainActivity).onBoot = checked }
        })
        content.addView(label("Nếu Android hoặc hãng điện thoại hạn chế chạy nền, hãy đặt Pin của VPN20 thành Không hạn chế. Buộc dừng ứng dụng sẽ dừng VPN.", 12f, muted).apply {
            setLineSpacing(dp(3).toFloat(), 1f)
            layoutParams = LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(16) }
        })
        backgroundDialog = AlertDialog.Builder(this).setTitle("Kết nối nền")
            .setView(ScrollView(this).apply { addView(content) }).setNegativeButton("Đóng", null).create().apply {
                setOnDismissListener { if (battery === batteryLabel) battery = null; backgroundDialog = null }
                show(); vpn20Frame()
            }
    }
    private fun refreshServers() {
        try {
            val vault = Vault(this)
            val entries = vault.list()
            val selected = vault.selectedId()
            val signature = entries.joinToString { it.toString() } + selected + ConnectionState.activeServerId + ConnectionState.serviceRunning
            if (signature != serverSignature) {
                serverSignature = signature
                serverList.removeAllViews()
                entries.forEachIndexed { index, entry ->
                    val id = entry.getString("id")
                    val name = entry.getString("name")
                    val active = id == ConnectionState.activeServerId && ConnectionState.serviceRunning
                    val row = LinearLayout(this).apply {
                        tag = "server-row:$id"; gravity = Gravity.CENTER_VERTICAL
                        background = shape(if (id == selected) selectedSurface else surface).apply { setStroke(dp(1), if (id == selected) teal else line) }
                    }
                    val choose = LinearLayout(this).apply {
                        tag = "server-select:$id"; gravity = Gravity.CENTER_VERTICAL
                        minimumHeight = dp(72); setPadding(dp(12), dp(12), dp(8), dp(12))
                        background = android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(Color.parseColor("#18127A65")), shape(Color.TRANSPARENT), shape(Color.WHITE))
                        isClickable = true; isFocusable = true; isSelected = id == selected
                        contentDescription = "$name${if (active) ", Đang dùng" else if (id == selected) ", Đã chọn" else ""}. Chọn server"
                        accessibilityDelegate = object : View.AccessibilityDelegate() {
                            override fun onInitializeAccessibilityNodeInfo(host: View, info: android.view.accessibility.AccessibilityNodeInfo) {
                                super.onInitializeAccessibilityNodeInfo(host, info); info.className = Button::class.java.name
                            }
                        }
                        setOnClickListener { vault.select(id); pendingInternet = null; refreshServers(); updateConnectionControls() }
                    }
                    choose.addView(icon(R.drawable.ic_server, teal), LinearLayout.LayoutParams(dp(24), dp(24)).apply { marginEnd = dp(12) })
                    choose.addView(column().apply {
                        importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS
                        addView(label(name, 16f, bold = true))
                        if (active || id == selected) {
                            space(this, 5)
                            addView(label(if (active) "✓ Đang dùng" else "Đã chọn", 11f, teal, true))
                        }
                    }, LinearLayout.LayoutParams(0, -2, 1f))
                    row.addView(choose, LinearLayout.LayoutParams(0, -2, 1f))
                    row.addView(View(this).apply { setBackgroundColor(line); importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO }, LinearLayout.LayoutParams(dp(1), dp(28)))
                    val delete = button("Xóa") {
                        AlertDialog.Builder(this).setTitle("Xóa $name?")
                            .setMessage("Xóa hồ sơ khỏi thiết bị này. Nếu đang dùng, VPN sẽ ngắt và không tự chuyển Server khác. Máy chủ và hồ sơ khác được giữ nguyên.")
                            .setPositiveButton("Xóa") { _, _ -> removeServer(id) }.setNegativeButton("Hủy", null).show().vpn20Frame()
                    }.apply {
                        tag = "server-delete:$id"; contentDescription = "Xóa server $name"; setTextColor(muted)
                        setPadding(dp(4), dp(10), dp(4), dp(10)); maxLines = 1
                        background = android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(Color.parseColor("#18000000")), shape(Color.TRANSPARENT), shape(Color.WHITE))
                    }
                    val deleteWidth = dp(60) + ((resources.configuration.fontScale - 1f).coerceAtLeast(0f) * dp(24)).toInt()
                    row.addView(delete, LinearLayout.LayoutParams(deleteWidth, -2).apply { marginStart = dp(4); marginEnd = dp(4) })
                    serverList.addView(row, LinearLayout.LayoutParams(-1, -2).apply { if (index > 0) topMargin = dp(10) })
                }
                if (entries.isEmpty()) serverList.addView(label("Thêm server bằng QR hoặc gói mời để bắt đầu.", 14f, muted))
            }
            val summaryId = if (ConnectionState.serviceRunning) ConnectionState.activeServerId else selected
            paired.text = entries.firstOrNull { it.optString("id") == summaryId }?.optString("name") ?: "Chưa có server"
            ConnectionState.paired = entries.isNotEmpty()
            if (selected != renderedServer) {
                renderedServer = selected
                val profile = vault.load()?.let { JSONObject(it) }
                val checked = if (optionServerId == selected) pendingInternet ?: (profile?.optBoolean("internetViaServer", false) ?: false)
                    else profile?.optBoolean("internetViaServer", false) ?: false
                pendingInternet = checked; optionServerId = selected
                internetOption.isChecked = checked
            }
        } catch (_: Exception) { profileError = true; ConnectionState.paired = false }
    }
    internal fun removeServer(id: String) {
        try {
            if (ConnectionState.serviceRunning && ConnectionState.activeServerId == id && ConnectionState.alwaysOn) {
                AlertDialog.Builder(this).setTitle("Tắt VPN luôn bật trước")
                    .setMessage("Android đang yêu cầu giữ VPN luôn bật. Tắt tùy chọn đó trong cài đặt VPN trước khi xóa Server đang dùng.")
                    .setPositiveButton("Mở cài đặt VPN") { _, _ -> startActivity(Intent(Settings.ACTION_VPN_SETTINGS)) }
                    .setNegativeButton("Đóng", null).show().vpn20Frame()
                return
            }
            if (ConnectionState.serviceRunning) {
                startService(Intent(this, VPN20Service::class.java).setAction("remove").putExtra("serverId", id))
            } else {
                val vault = Vault(this)
                val wasActive = vault.resumeId() == id
                if (wasActive) BackgroundPrefs(this).wanted = false
                vault.remove(id, wasActive)
            }
            pendingInternet = null; serverSignature = ""; renderedServer = ""; refreshServers(); updateConnectionControls()
        } catch (_: Exception) { ConnectionState.message = "Chưa xóa được Server. Hãy ngắt VPN và thử lại." }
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
        val running = ConnectionState.serviceRunning
        val activeSelected = running && ConnectionState.activeServerId == renderedServer
        val appliedInternet = try { Vault(this).load()?.let { JSONObject(it).optBoolean("internetViaServer", false) } ?: false } catch (_: Exception) { false }
        connectButton.visibility = if (activeSelected && pendingInternet == appliedInternet) View.GONE else View.VISIBLE
        disconnectButton.visibility = if (running) View.VISIBLE else View.GONE
        (disconnectButton.layoutParams as LinearLayout.LayoutParams).topMargin = if (running && connectButton.visibility == View.VISIBLE) dp(8) else 0
        connectionIcon.imageTintList = android.content.res.ColorStateList.valueOf(if (running && ConnectionState.message.startsWith("Đã kết nối")) teal else muted)
        if (profileError) paired.text = if (profileError) "Cần ghép lại thiết bị." else if (ConnectionState.paired) "Đã ghép thiết bị. Bạn có thể kết nối ngay." else "Quét QR hoặc nhập gói mời để bắt đầu."
    }
    private fun updateInternetHint() {
        if (!::internetHint.isInitialized) return
        internetHint.text = if (internetOption.isChecked) "Internet đi qua Server. Áp dụng khi bấm Kết nối." else "Internet dùng mạng hiện tại. LAN qua VPN. Áp dụng khi bấm Kết nối."
    }
    private fun openScanner() {
        IntentIntegrator(this).setCaptureActivity(ScannerActivity::class.java)
            .setDesiredBarcodeFormats(IntentIntegrator.QR_CODE).setOrientationLocked(false)
            .setPrompt("Đặt mã QR vào khung để ghép thiết bị").setBeepEnabled(false).initiateScan()
    }
    private fun updateBattery() {
        val manager = getSystemService(PowerManager::class.java)
        battery?.text = if (manager.isIgnoringBatteryOptimizations(packageName)) "Đã miễn tối ưu pin. ${if (ConnectionState.alwaysOn) "VPN luôn bật đang hoạt động." else "Có thể bật VPN luôn bật trong cài đặt Android."}"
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
        try {
        val request = Intent(this, VPN20Service::class.java).setAction("connect")
        request.putExtra("internetViaServer", internetOption.isChecked)
        request.putExtra("serverId", Vault(this).selectedId())
        request.putExtra("serverName", serverName)
        request.putExtra("enrollOnly", invite != null)
        invite?.let { request.putExtra("invite", it) }; invite = null
        startForegroundService(request)
        } catch (_: Exception) { ConnectionState.message = "Không khởi động được VPN. Kiểm tra cấu hình đã lưu, quyền VPN và chạy nền." }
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
    override fun onSaveInstanceState(state: Bundle) { invite?.let { state.putString("pendingInvite", it) }; state.putBoolean("internetViaServer", internetOption.isChecked); state.putString("optionServerId", optionServerId); state.putString("serverName", serverName); super.onSaveInstanceState(state) }
    override fun onResume() {
        super.onResume(); handler.post(refresh)
        renderedServer = ""; refreshServers()
        updateConnectionControls()
        ClientUpdates(this).resumeInstall()
    }
    override fun onNewIntent(next: Intent) {super.onNewIntent(next);setIntent(next);if(next.action==ClientUpdates.INSTALL){next.action=null;ClientUpdates(this).installReady()}}
    override fun onPause() { handler.removeCallbacks(refresh); super.onPause() }
    override fun onDestroy() { backgroundDialog?.dismiss(); super.onDestroy() }
}
