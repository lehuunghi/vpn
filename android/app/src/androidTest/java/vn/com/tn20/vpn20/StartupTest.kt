package vn.com.tn20.vpn20

import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.TextView
import android.net.VpnService
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.content.Intent
import android.Manifest
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Canvas
import android.os.Build
import android.os.PowerManager
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.filters.LargeTest
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import com.wireguard.crypto.KeyPair
import mobile.Mobile
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.FileInputStream
import java.io.File
import java.io.FileOutputStream
import java.net.InetSocketAddress
import java.net.Socket
import java.util.regex.Pattern

/** Runs Android framework and packaged JNI code, rather than a JVM mock. */
@RunWith(AndroidJUnit4::class)
class StartupTest {
    private var exerciseCellularHandoff=true
    private fun shell(command: String): String {
        val fd = InstrumentationRegistry.getInstrumentation().uiAutomation.executeShellCommand(command)
        return fd.use { FileInputStream(it.fileDescriptor).use { input -> input.readBytes().toString(Charsets.UTF_8) } }
    }
    private fun foreground(scenario: ActivityScenario<MainActivity>) {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        // Match the launcher Intent tracked by ActivityScenario. The app now
        // handles onNewIntent for APK update notifications and stores it.
        shell("am start -W -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -n ${context.packageName}/${MainActivity::class.java.name}")
        scenario.moveToState(Lifecycle.State.RESUMED)
    }
    private fun assertLAN(stage: String) {
      val attempts = if (stage == "initial") 3 else 1
      for (attempt in 1..attempts) try {
        val before = org.json.JSONObject(Mobile.tunnelPackets())
        Socket().use { socket ->
            socket.connect(InetSocketAddress("192.168.200.1", 18990), 15000)
            socket.soTimeout = 15000
            val payload = "VPN20 Android encrypted LAN ".repeat(800).toByteArray()
            socket.getOutputStream().write(payload)
            val received = ByteArray(payload.size)
            var at = 0
            while (at < received.size) {
                val count = socket.getInputStream().read(received, at, received.size - at)
                assertTrue("LAN echo ended early", count > 0); at += count
            }
            assertArrayEquals(payload, received)
            val after = org.json.JSONObject(Mobile.tunnelPackets())
            assertTrue("LAN $stage bypassed VPN TUN outbound", after.getLong("tun_out_bytes")-before.optLong("tun_out_bytes") >= payload.size)
            assertTrue("LAN $stage bypassed VPN TUN inbound", after.getLong("tun_in_bytes")-before.optLong("tun_in_bytes") >= payload.size)
        }
        return
      } catch (failure: Exception) {
        if (attempt < attempts) { Thread.sleep(1000); continue }
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val networks = context.getSystemService(ConnectivityManager::class.java)
        val activeVPN = networks.getNetworkCapabilities(networks.activeNetwork)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN)
        throw AssertionError("LAN $stage failed: ${ConnectionState.message}; ${ConnectionState.transportStats}; activeVPN=$activeVPN", failure)
      }
    }
    private fun assertOtherAppLAN(stage: String, internet: Boolean = false) {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val before = org.json.JSONObject(Mobile.tunnelPackets())
        shell("am force-stop vn.com.tn20.lanprobe")
        shell("am start -W -n vn.com.tn20.lanprobe/.ProbeActivity --es mode ${if (internet) "internet" else "lan"}")
        val device = UiDevice.getInstance(instrumentation)
        assertTrue("Other app LAN $stage failed", device.wait(Until.hasObject(By.text("VPN20_PROBE_OK")), 25000))
        val after = org.json.JSONObject(Mobile.tunnelPackets())
        assertTrue("Other app bypassed VPN outbound", after.getLong("tun_out_bytes") > before.optLong("tun_out_bytes"))
        assertTrue("Other app bypassed VPN inbound", after.getLong("tun_in_bytes") > before.optLong("tun_in_bytes"))
    }
    private fun awaitPhysical(kind: String) {
        val deadline = System.currentTimeMillis()+90000
        while (System.currentTimeMillis()<deadline && (!ConnectionState.physicalNetwork.startsWith(kind) || !ConnectionState.message.startsWith("Đã kết nối"))) Thread.sleep(300)
        assertTrue("Did not restore $kind: ${ConnectionState.message}; ${ConnectionState.physicalNetwork}", ConnectionState.physicalNetwork.startsWith(kind) && ConnectionState.message.startsWith("Đã kết nối"))
    }
    private fun assertOtherAppPhysicalInternet(stage: String) {
        shell("am force-stop vn.com.tn20.lanprobe")
        shell("am start -W -n vn.com.tn20.lanprobe/.ProbeActivity --es mode physical")
        assertTrue("Ordinary Internet/DNS $stage failed while LAN VPN is active", UiDevice.getInstance(InstrumentationRegistry.getInstrumentation()).wait(Until.hasObject(By.text("VPN20_PROBE_OK")), 35000))
    }
    private fun measureTunnelThroughput() {
        val total = 2 * 1024 * 1024
        val payload = ByteArray(65536) { (it and 255).toByte() }
        Socket().use { socket ->
            socket.connect(InetSocketAddress("192.168.200.1", 18990), 15000)
            socket.soTimeout = 60000
            val start = android.os.SystemClock.elapsedRealtime()
            val error = java.util.concurrent.atomic.AtomicReference<Throwable?>()
            val writer = Thread {
                try { repeat(total / payload.size) { socket.getOutputStream().write(payload) } }
                catch (failure: Throwable) { error.set(failure); socket.close() }
            }.apply { start() }
            try {
                var received = 0
                val buffer = ByteArray(65536)
                while (received < total) {
                    val count = socket.getInputStream().read(buffer, 0, minOf(buffer.size, total - received))
                    check(count > 0)
                    for (index in 0 until count) check(buffer[index] == ((received + index) and 255).toByte())
                    received += count
                }
                val elapsed = maxOf(1L, android.os.SystemClock.elapsedRealtime() - start)
                val report = org.json.JSONObject().put("bytes_each_direction", total).put("elapsed_ms", elapsed)
                    .put("echo_mbps", total * 8.0 / elapsed / 1000.0).put("path", ConnectionState.path)
                    .put("backend", InstrumentationRegistry.getArguments().getString("serverBackend"))
                    .put("cellular_handoff",if(exerciseCellularHandoff) "requested" else "unavailable_before_vpn")
                File(InstrumentationRegistry.getInstrumentation().targetContext.filesDir, "ci-throughput.json").writeText(report.toString())
                android.util.Log.i("VPN20Throughput",report.toString())
            } finally { socket.close(); writer.join(5000) }
            error.get()?.let { throw AssertionError("Bulk tunnel writer failed", it) }
            assertFalse("Bulk tunnel writer leaked", writer.isAlive)
        }
    }
    private fun assertPlatformInternetMode(full: Boolean) {
        val context=InstrumentationRegistry.getInstrumentation().targetContext
        val manager=context.getSystemService(ConnectivityManager::class.java)
        val properties=manager.getLinkProperties(manager.activeNetwork)!!
        val defaults=properties.routes.filter {it.type==android.net.RouteInfo.RTN_UNICAST && it.destination.prefixLength==0}
        assertEquals("Android IPv4 default route differs",full,defaults.any {it.destination.address is java.net.Inet4Address})
        assertEquals("Android IPv6 default route differs",full,defaults.any {it.destination.address is java.net.Inet6Address})
        assertEquals("Android VPN DNS was not applied/restored",full,properties.dnsServers.any {it.hostAddress=="198.18.200.53"})
    }
    @Test fun qrCameraOpensAndReturns() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val device = UiDevice.getInstance(instrumentation)
        // Include the packaged Go runtime, as on a device used for VPN already.
        assertTrue(Mobile.newIdentity().isNotBlank())
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.onActivity { activity ->
                descendants(activity.window.decorView).filterIsInstance<Button>()
                    .single { it.text.toString() == "+ Thêm server" }.performClick()
            }
            val scan = device.wait(Until.findObject(By.res("android", "button1")), 10000)
            assertNotNull("Add server did not offer QR enrollment", scan)
            scan.click()
            if (instrumentation.targetContext.checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) {
                val selector = By.res(Pattern.compile(".*:id/permission_allow_(foreground_only_)?button"))
                var permission = device.wait(Until.findObject(selector), 15000)
                assertNotNull("Camera permission dialog was not shown", permission)
                // On a busy emulator the dialog can move between finding and
                // tapping it. Verify the real grant instead of assuming one
                // injected tap succeeded; never bypass the permission dialog.
                val grantDeadline = System.currentTimeMillis() + 15000
                while (instrumentation.targetContext.checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED && System.currentTimeMillis() < grantDeadline) {
                    try { permission?.click() } catch (_: androidx.test.uiautomator.StaleObjectException) {}
                    Thread.sleep(300)
                    permission = device.findObject(selector)
                }
                assertEquals("Android did not grant camera permission", PackageManager.PERMISSION_GRANTED, instrumentation.targetContext.checkSelfPermission(Manifest.permission.CAMERA))
            }
            var preview = false
            val deadline = System.currentTimeMillis() + 30000
            while (!preview && System.currentTimeMillis() < deadline) {
                instrumentation.runOnMainSync {
                    val capture = ActivityLifecycleMonitorRegistry.getInstance()
                        .getActivitiesInStage(Stage.RESUMED)
                        .filterIsInstance<com.journeyapps.barcodescanner.CaptureActivity>().firstOrNull()
                    val view = capture?.findViewById<com.journeyapps.barcodescanner.DecoratedBarcodeView>(R.id.qr_preview)
                    preview = view?.barcodeView?.isPreviewActive == true
                }
                if (!preview) Thread.sleep(200)
            }
            assertTrue("QR camera preview did not start", preview)
            device.pressBack()
            instrumentation.waitForIdleSync()
            scenario.onActivity { assertFalse(it.isFinishing) }
        }
    }
    private fun descendants(view: View): List<View> = listOf(view) +
        if (view is ViewGroup) (0 until view.childCount).flatMap { descendants(view.getChildAt(it)) } else emptyList()

    private fun acceptConsent() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        if (VpnService.prepare(instrumentation.targetContext) != null) {
            val device = UiDevice.getInstance(instrumentation)
            val consent = device.wait(Until.findObject(By.res("android", "button1")), 10000)
            assertNotNull("Android VPN consent was not shown", consent)
            consent.click()
        }
    }

    @LargeTest @Test fun tailcatEnrollmentAndEncryptedLAN() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        assertTrue("Power tests require a disposable emulator", Build.MODEL.startsWith("sdk_") || Build.FINGERPRINT.contains("generic"))
        val descriptor = instrumentation.uiAutomation.executeShellCommand("cat /data/local/tmp/vpn20-invite.json")
        val invite = descriptor.use { FileInputStream(it.fileDescriptor).use { input -> input.readBytes().toString(Charsets.UTF_8) } }
        assertTrue("Android fixture invitation missing", invite.startsWith("{"))
        if(InstrumentationRegistry.getArguments().getString("serverBackend")=="relay" && InstrumentationRegistry.getArguments().getString("allowMissingCellular")=="true") {
            // Optional hardware preflight, before pairing or starting any VPN.
            // Default CI remains strict. Never turn a failed VPN handoff into a skip.
            assertFalse(ConnectionState.serviceRunning)
            shell("svc data enable");shell("svc wifi disable")
            val manager=context.getSystemService(ConnectivityManager::class.java)
            fun cellularAvailable()=manager.allNetworks.any { network ->manager.getNetworkCapabilities(network)?.let {it.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) && it.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) && it.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)}==true}
            val deadline=System.currentTimeMillis()+20000
            while(System.currentTimeMillis()<deadline && !cellularAvailable())Thread.sleep(300)
            exerciseCellularHandoff=cellularAvailable()
            android.util.Log.i("VPN20Coverage","Cellular Internet before any VPN: $exerciseCellularHandoff")
            shell("svc wifi enable")
            val wifiDeadline=System.currentTimeMillis()+30000
            while(System.currentTimeMillis()<wifiDeadline && manager.allNetworks.none {network ->manager.getNetworkCapabilities(network)?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)==true})Thread.sleep(300)
        }
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            try {
                scenario.onActivity { it.acceptInvite(invite) }
                acceptConsent()
                val pairedDeadline = System.currentTimeMillis() + 90000
                while (System.currentTimeMillis() < pairedDeadline && Vault(context).list().isEmpty()) Thread.sleep(300)
                assertEquals("Enrollment did not save a server", 1, Vault(context).list().size)
                // Reproduce an old profile with inline server DNS and no LAN.
                // Connecting must refresh only its networks, keeping its keys.
                val old=org.json.JSONObject(Vault(context).load()!!)
                old.put("config",old.getString("config").replace("[Interface]\n","[Interface]\nDNS = 198.18.200.53, corp.test\n")
                    .replace(Regex("(?im)^AllowedIPs = .*"),"AllowedIPs = 10.8.0.0/24"))
                Vault(context).save(old.toString())
                // Adding a server saves it without opening a VPN. Connecting is
                // a separate user action in the multi-server interface.
                scenario.onActivity { it.authorize() }
                val deadline = System.currentTimeMillis() + 90000
                while (System.currentTimeMillis() < deadline && !ConnectionState.message.startsWith("Đã kết nối")) {
                    if (ConnectionState.message.startsWith("Không ghép/kết nối")) break
                    Thread.sleep(300)
                }
                assertTrue(ConnectionState.message, ConnectionState.message.startsWith("Đã kết nối"))
                val before = org.json.JSONObject(Vault(context).load()!!)
                assertEquals(old.getString("identity"),before.getString("identity"))
                assertTrue("Server enrollment did not supply LAN", LANRoutes.covers(ProfileConfig.routes(before), "192.168.200.1"))
                val after = org.json.JSONObject(Vault(context).load()!!)
                assertTrue("Connection changed identity", before.getString("identity") == after.getString("identity"))
                assertTrue("LAN route not saved", LANRoutes.covers(ProfileConfig.routes(after), "192.168.200.1"))
                assertLAN("initial")
                // A successful DERP tunnel alone does not validate discovery.
                // Kernel fixtures permit UDP: require an actual direct probe
                // and working encrypted LAN data before measuring throughput.
                if (InstrumentationRegistry.getArguments().getString("serverBackend") != "relay") {
                    val directDeadline = System.currentTimeMillis() + 30000
                    while (System.currentTimeMillis() < directDeadline && ConnectionState.path != "direct") Thread.sleep(300)
                    assertEquals("Android failed to discover the available UDP path", "direct", ConnectionState.path)
                    assertLAN("direct-path")
                }
                val nativeNetwork = org.json.JSONObject(Mobile.androidNetworkState())
                assertTrue("Native discovery did not receive Android underlay", nativeNetwork.getBoolean("underlay_match"))
                assertTrue(nativeNetwork.getBoolean("default_route"))
                measureTunnelThroughput()
                val http = LANCheck.run(context, "192.168.200.1", 18991, true)
                assertTrue("VPN-bound HTTP diagnostic did not receive service data: $http", http.startsWith("Đã nhận phản hồi HTTP"))
                assertTrue("Tailcat UDP sockets bypassed VpnService.protect", Mobile.protectedUDPSockets() > 0)
                assertTrue("Tailcat TCP sockets bypassed VpnService.protect", Mobile.protectedTCPSockets() > 0)
                assertOtherAppLAN("initial")
                assertOtherAppPhysicalInternet("initial-split")
                foreground(scenario)
                val diagnostic = ConnectionDiagnostics.report(context)
                assertTrue(diagnostic.contains("tun_out_packets"))
                assertFalse(diagnostic.contains(after.getString("identity")))
                assertFalse(diagnostic.contains(after.getString("address")))
                assertFalse(diagnostic.contains("private_key="))
                scenario.onActivity { it.setInternetEnabled(true) }
                val fullDeadline=System.currentTimeMillis()+90000
                while(System.currentTimeMillis()<fullDeadline && !ConnectionState.message.startsWith("Đã kết nối")) Thread.sleep(300)
                assertTrue(ConnectionState.message,ConnectionState.message.startsWith("Đã kết nối"))
                val fullProfile=org.json.JSONObject(Vault(context).load()!!)
                assertTrue(fullProfile.getBoolean("internetViaServer"))
                assertPlatformInternetMode(true)
                val fullNetwork = org.json.JSONObject(Mobile.androidNetworkState())
                assertTrue("Full tunnel replaced underlay discovery with the VPN interface", fullNetwork.getBoolean("underlay_match"))
                assertTrue(fullNetwork.getBoolean("default_route"))
                assertEquals(after.getString("config"),fullProfile.getString("config"))
                assertEquals(after.getString("identity"),fullProfile.getString("identity"))
                assertTrue("Full tunnel bootstrap DNS/HTTPS failed",Mobile.checkBootstrap())
                assertTrue("Loopback sockets were not protected",Mobile.protectedLocalSockets()>=2)
                assertTrue("Bootstrap did not use physical Network resolver",Mobile.protectedDNSQueries()>0)
                assertLAN("full-mode")
                assertOtherAppLAN("internet-and-DNS",true)
                foreground(scenario)
                if (InstrumentationRegistry.getArguments().getString("serverBackend") == "relay") {
                    assertTrue("Windows router fixture must force DERP", ConnectionState.message.contains("Qua relay"))
                    if(exerciseCellularHandoff) {
                    shell("svc data enable")
                    shell("svc wifi disable")
                    awaitPhysical("cellular")
                    assertLAN("cellular-handoff")
                    assertOtherAppLAN("cellular-handoff")
                    shell("svc wifi enable")
                    awaitPhysical("wifi")
                    assertLAN("wifi-return")
                    assertOtherAppLAN("wifi-return")
                    foreground(scenario)
                    }
                }
                assertTrue(BackgroundPrefs(context).wanted)
                // Simulate the user's battery exemption on a disposable emulator.
                shell("dumpsys deviceidle whitelist +${context.packageName}")
                shell("dumpsys battery unplug")
                shell("dumpsys battery set status 3")
                shell("dumpsys battery set level 50")
                var powerCommand = shell("cmd power set-mode 1")
                val power = context.getSystemService(PowerManager::class.java)
                val saving = System.currentTimeMillis() + 10000
                while (!power.isPowerSaveMode && System.currentTimeMillis() < saving) {
                    // BatteryService broadcasts unplug/level changes asynchronously.
                    Thread.sleep(500); powerCommand = shell("cmd power set-mode 1")
                }
                assertTrue("Battery Saver was not enabled: $powerCommand", power.isPowerSaveMode)
                scenario.moveToState(Lifecycle.State.CREATED)
                UiDevice.getInstance(instrumentation).pressHome()
                // Reproduce a real app switch, then a screen-off idle interval
                // longer than WireGuard's 180-second rejected-key window.
                shell("am start -W -a android.settings.SETTINGS")
                UiDevice.getInstance(instrumentation).sleep()
                val idle = shell("dumpsys deviceidle force-idle")
                assertTrue("Could not enter forced Doze: $idle", shell("dumpsys deviceidle").contains("mState=IDLE"))
                Thread.sleep(190000)
                assertTrue("Closing UI stopped VPN service", ConnectionState.serviceRunning)
                assertTrue("Active VPN lost its CPU wake lease", ConnectionState.backgroundLockHeld)
                assertTrue("Idle VPN lost its handshake: ${ConnectionState.message}", ConnectionState.message.startsWith("Đã kết nối"))
                assertLAN("background-saver")
                val backgroundHTTP = LANCheck.run(context, "192.168.200.1", 18991, true)
                assertTrue(backgroundHTTP, backgroundHTTP.startsWith("Đã nhận phản hồi HTTP"))
                shell("dumpsys deviceidle unforce")
                UiDevice.getInstance(instrumentation).wakeUp()
                foreground(scenario)
                assertOtherAppLAN("after-doze")
                assertOtherAppLAN("internet-after-doze",true)
                foreground(scenario)
                val networkBefore = context.getSystemService(ConnectivityManager::class.java).activeNetwork
                scenario.onActivity { it.authorize() }
                val restarted = System.currentTimeMillis() + 90000
                while (System.currentTimeMillis() < restarted && !ConnectionState.message.startsWith("Đã kết nối")) Thread.sleep(300)
                assertTrue(ConnectionState.message, ConnectionState.message.startsWith("Đã kết nối"))
                assertEquals("Native reconnect replaced Android VPN network", networkBefore, context.getSystemService(ConnectivityManager::class.java).activeNetwork)
                assertLAN("explicit-reconnect")
                assertTrue("Full-mode native reconnect broke physical bootstrap",Mobile.checkBootstrap())
                assertOtherAppLAN("internet-after-reconnect",true)
                foreground(scenario)
                scenario.onActivity {it.setInternetEnabled(false)}
                val splitDeadline=System.currentTimeMillis()+90000
                while(System.currentTimeMillis()<splitDeadline && !ConnectionState.message.startsWith("Đã kết nối")) Thread.sleep(300)
                assertTrue(ConnectionState.message,ConnectionState.message.startsWith("Đã kết nối"))
                val splitProfile=org.json.JSONObject(Vault(context).load()!!)
                assertFalse(splitProfile.getBoolean("internetViaServer"))
                assertPlatformInternetMode(false)
                assertFalse(ProfileConfig.effective(splitProfile).peers.single().allowedIps.any {it.mask==0})
                val activeServer = Vault(context).selectedId()
                val inactiveServer = Vault(context).add(org.json.JSONObject().put("identity", "unused-test-identity"), "Inactive test")
                scenario.onActivity { it.removeServer(inactiveServer) }
                val removalDeadline = System.currentTimeMillis() + 15000
                while (System.currentTimeMillis() < removalDeadline && Vault(context).load(inactiveServer) != null) Thread.sleep(100)
                assertNull("Inactive server was not removed", Vault(context).load(inactiveServer))
                assertEquals(activeServer, ConnectionState.activeServerId)
                assertTrue("Inactive removal stopped requested VPN", BackgroundPrefs(context).wanted)
                assertLAN("after inactive removal")
                assertEquals(after.getString("config"),splitProfile.getString("config"))
                assertLAN("split-restored")
                assertOtherAppLAN("split-restored")
                assertOtherAppPhysicalInternet("split-restored")
                foreground(scenario)
                // A later Connect must win over an earlier asynchronous Stop.
                scenario.onActivity { activity ->
                    val buttons = descendants(activity.window.decorView).filterIsInstance<Button>()
                    buttons.single { it.text.toString() == "Ngắt kết nối" }.performClick()
                    buttons.single { it.text.toString() == "Kết nối" }.performClick()
                }
                val reconnected = System.currentTimeMillis() + 90000
                while (System.currentTimeMillis() < reconnected && !ConnectionState.message.startsWith("Đã kết nối")) Thread.sleep(300)
                assertTrue(ConnectionState.message, ConnectionState.message.startsWith("Đã kết nối"))
                assertTrue("Latest Connect lost reconnect preference", BackgroundPrefs(context).wanted)
                assertLAN("reconnected")
                scenario.onActivity { it.removeServer(activeServer) }
                val activeRemovalDeadline = System.currentTimeMillis() + 15000
                while (System.currentTimeMillis() < activeRemovalDeadline && (Vault(context).load(activeServer) != null || ConnectionState.serviceRunning)) Thread.sleep(100)
                assertNull("Active server was not removed", Vault(context).load(activeServer))
                assertFalse("Active removal kept reconnect enabled", BackgroundPrefs(context).wanted)
                assertEquals("", Vault(context).resumeId())
                assertFalse("Removal leaked CPU wake lock", ConnectionState.backgroundLockHeld)
            } finally {
                shell("svc wifi enable")
                shell("dumpsys deviceidle unforce")
                UiDevice.getInstance(instrumentation).wakeUp()
                shell("cmd power set-mode 0")
                shell("dumpsys battery reset")
                shell("dumpsys deviceidle whitelist -${context.packageName}")
                foreground(scenario)
                scenario.onActivity { activity ->
                    descendants(activity.window.decorView).filterIsInstance<Button>()
                        .single { it.text.toString() == "Ngắt kết nối" }.performClick()
                }
                val deadline = System.currentTimeMillis() + 10000
                while (System.currentTimeMillis() < deadline && !ConnectionState.message.startsWith("Đã ngắt")) Thread.sleep(100)
                context.getSharedPreferences("vpn20", 0).edit().clear().commit()
                assertFalse("Disconnect left automatic reconnect enabled", BackgroundPrefs(context).wanted)
                assertFalse("Disconnect leaked the CPU wake lock", ConnectionState.backgroundLockHeld)
            }
        }
    }

    @Test fun coldLaunchAndRecreate() {
        assertNull(Vault(InstrumentationRegistry.getInstrumentation().targetContext).load())
        ConnectionState.message = "Chưa kết nối"
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.onActivity { activity ->
                val views = descendants(activity.window.decorView)
                assertTrue(views.filterIsInstance<TextView>().any { it.text.toString().startsWith("VPN20 Client") })
                val buttons = views.filterIsInstance<Button>().map { it.text.toString() }
                assertTrue(buttons.containsAll(listOf("Ghép thiết bị", "+ Thêm server")))
                assertFalse("Background controls still occupy the home screen", buttons.contains("Cho phép chạy nền"))
                assertNotNull(views.singleOrNull { it.contentDescription == "Tùy chọn" })
                assertTrue("Application icon missing", activity.applicationInfo.icon != 0)
                val service = activity.packageManager.getServiceInfo(android.content.ComponentName(activity, VPN20Service::class.java), PackageManager.GET_META_DATA)
                assertTrue("Always-on VPN was opted out", service.metaData.getBoolean("android.net.VpnService.SUPPORTS_ALWAYS_ON"))
            }
            scenario.recreate()
            scenario.onActivity { activity -> assertFalse(activity.isFinishing) }
            InstrumentationRegistry.getInstrumentation().waitForIdleSync()
            scenario.onActivity { activity ->
                val content = activity.findViewById<android.view.ViewGroup>(android.R.id.content).getChildAt(0)
                val bitmap = Bitmap.createBitmap(content.width, content.height, Bitmap.Config.ARGB_8888)
                content.draw(Canvas(bitmap))
                FileOutputStream(File(activity.cacheDir, "ui-preview.png")).use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
                if (Build.VERSION.SDK_INT >= 31 && (Build.MODEL.startsWith("sdk_") || Build.FINGERPRINT.contains("generic"))) {
                    // Gradle removes the test app after execution. Export this
                    // non-secret UI preview through shell-owned pipes first.
                    val pipes = InstrumentationRegistry.getInstrumentation().uiAutomation.executeShellCommandRw("dd of=/data/local/tmp/vpn20-ui.png")
                    android.os.ParcelFileDescriptor.AutoCloseOutputStream(pipes[1]).use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
                    android.os.ParcelFileDescriptor.AutoCloseInputStream(pipes[0]).use { it.readBytes() }
                }
                bitmap.recycle()
            }
        }
    }

    @Test fun malformedSavedProfileDoesNotCrash() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        assertNull("Requires a fresh test installation", Vault(context).load())
        val prefs = context.getSharedPreferences("vpn20", 0)
        try {
            assertTrue(prefs.edit().putString("profile", "invalid-ciphertext").commit())
            ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                scenario.onActivity { activity ->
                    assertFalse(activity.isFinishing)
                    assertTrue(descendants(activity.window.decorView).filterIsInstance<TextView>().any { it.text.toString() == "Cần ghép lại thiết bị." })
                }
            }
        } finally { prefs.edit().clear().commit() }
    }

    @Test fun packagedNativeLibrariesAndEncryptedStorage() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        assertTrue(Mobile.newIdentity().isNotBlank())
        assertTrue(Mobile.wireGuardVersion().isNotBlank())
        assertEquals(44, KeyPair().publicKey.toBase64().length)
        val vault = Vault(context)
        val existing = vault.load()
        // This is a fresh disposable emulator: never replace a real device profile.
        assertNull(existing)
        val prefs = context.getSharedPreferences("vpn20", 0)
        try {
            // Write a genuine v1 ciphertext under the existing Keystore alias,
            // then migrate it through the same entry point used on upgrade.
            vault.save("{\"instrumentation\":true}") // initializes the Keystore key
            val old = org.json.JSONObject().put("identity", Mobile.newIdentity())
                .put("config", "existing-private-config").put("localLanRoutes", "192.168.88.0/24")
                .put("internetViaServer", true)
            val ks = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
            val cipher = javax.crypto.Cipher.getInstance("AES/GCM/NoPadding").apply {
                init(javax.crypto.Cipher.ENCRYPT_MODE, ks.getKey("vpn20-profile", null))
            }
            val ciphertext = android.util.Base64.encodeToString(cipher.iv + cipher.doFinal(old.toString().toByteArray()), android.util.Base64.NO_WRAP)
            assertTrue(prefs.edit().putString("profile", ciphertext).commit())
            val migrated = org.json.JSONObject(Vault(context).load()!!)
            assertEquals(old.getString("identity"), migrated.getString("identity"))
            assertEquals(old.getString("config"), migrated.getString("config"))
            assertEquals("192.168.88.0/24", migrated.getString("localLanRoutes"))
            assertTrue(migrated.getBoolean("internetViaServer"))
            assertEquals(ciphertext, prefs.getString("profile-v1-backup", null))
            val first = migrated.getString("id")
            val second = vault.add(org.json.JSONObject().put("identity", "second-identity").put("internetViaServer", false), "Second")
            assertEquals(2, Vault(context).list().size)
            assertEquals(second, vault.selectedId())
            assertEquals("Selecting a server changed the last successful connection", first, vault.resumeId())
            assertFalse(org.json.JSONObject(vault.load()!!).getBoolean("internetViaServer"))
            vault.select(first)
            assertTrue(org.json.JSONObject(vault.load()!!).getBoolean("internetViaServer"))
            vault.connected(second)
            assertEquals(second, Vault(context).resumeId())
            assertEquals(first, vault.selectedId())
            assertFalse("Plaintext profile was stored in preferences", prefs.getString("profile", "")!!.contains("second-identity"))
        } finally { prefs.edit().clear().commit() }
    }

    @Test fun vpnConsentAndUnpairedServiceDoNotCrash() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        assertNull(Vault(context).load())
        val device = UiDevice.getInstance(instrumentation)
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.onActivity { activity ->
                activity.authorize()
            }
            if (VpnService.prepare(context) != null) {
                val consent = device.wait(Until.findObject(By.res("android", "button1")), 10000)
                assertNotNull("Android VPN consent was not shown", consent)
                consent.click()
            }
            val deadline = System.currentTimeMillis() + 20000
            while (System.currentTimeMillis() < deadline && !ConnectionState.message.startsWith("Không ghép/kết nối")) {
                Thread.sleep(200)
            }
            assertNull("VPN consent was not accepted", VpnService.prepare(context))
            assertTrue(ConnectionState.message, ConnectionState.message.startsWith("Không ghép/kết nối"))
            scenario.onActivity { activity -> assertFalse(activity.isFinishing) }
        }
    }
}
