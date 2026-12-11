package vn.com.tn20.vpn20

import android.graphics.Bitmap
import android.graphics.Canvas
import android.view.View
import android.view.ViewGroup
import android.view.inspector.WindowInspector
import android.widget.Button
import android.widget.TextView
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Direction
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class OptionsMenuTest {
    private val instrumentation get() = InstrumentationRegistry.getInstrumentation()
    private fun descendants(view: View): List<View> = listOf(view) +
        if (view is ViewGroup) (0 until view.childCount).flatMap { descendants(view.getChildAt(it)) } else emptyList()
    private fun capture(root: View, filename: String) {
        if (!android.os.Build.MODEL.startsWith("sdk_") && !android.os.Build.FINGERPRINT.contains("generic")) return
        val bitmap = Bitmap.createBitmap(root.width, root.height, Bitmap.Config.ARGB_8888)
        root.draw(Canvas(bitmap))
        val pipes = instrumentation.uiAutomation.executeShellCommandRw("dd of=/data/local/tmp/$filename")
        android.os.ParcelFileDescriptor.AutoCloseOutputStream(pipes[1]).use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
        android.os.ParcelFileDescriptor.AutoCloseInputStream(pipes[0]).use { it.readBytes() }
        bitmap.recycle()
    }
    @Test fun menuMovesSettingsOffHomeAndPreservesVPNPreferences() {
        val context = instrumentation.targetContext
        val prefs = BackgroundPrefs(context)
        val originalBoot = prefs.onBoot
        val originalWanted = prefs.wanted
        assertFalse("Requires an idle fixture", ConnectionState.serviceRunning)
        val device = UiDevice.getInstance(instrumentation)
        try {
            ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                scenario.onActivity { activity ->
                    val views = descendants(activity.window.decorView)
                    assertFalse(views.filterIsInstance<TextView>().any { it.text.toString() == "Phiên bản & cập nhật" })
                    assertNull(views.firstOrNull { it.tag == "background-settings" })
                    val more = views.single { it.tag == "app-options" }
                    val density = activity.resources.displayMetrics.density
                    assertTrue(more.width + 1 >= 48 * density && more.height + 1 >= 48 * density)
                    more.performClick()
                }
                assertNotNull(device.wait(Until.findObject(By.text("Cập nhật")), 5000))
                assertNotNull(device.findObject(By.text("Kết nối nền")))
                scenario.onActivity {
                    val popup = WindowInspector.getGlobalWindowViews().first { root -> descendants(root).filterIsInstance<TextView>().any { it.text.toString() == "Cập nhật" } }
                    capture(popup, "vpn20-options-menu.png")
                }
                device.findObject(By.text("Cập nhật")).click()
                assertNotNull(device.wait(Until.findObject(By.text("Phiên bản & cập nhật")), 5000))
                assertNotNull(device.findObject(By.textStartsWith("VPN20 ${context.packageManager.getPackageInfo(context.packageName, 0).versionName}")))
                device.findObject(By.res("android:id/button2")).click()
                scenario.onActivity { activity -> descendants(activity.window.decorView).single { it.tag == "app-options" }.performClick() }
                assertNotNull(device.wait(Until.findObject(By.text("Kết nối nền")), 5000))
                device.findObject(By.text("Kết nối nền")).click()
                assertNotNull(device.wait(Until.findObject(By.text("Cho phép chạy nền")), 5000))
                instrumentation.waitForIdleSync()
                scenario.onActivity { activity ->
                    val root = WindowInspector.getGlobalWindowViews().first { view -> descendants(view).any { it.tag == "background-settings" } }
                    val views = descendants(root)
                    val battery = views.single { it.tag == "background-battery" }
                    val allow = views.single { it.tag == "background-allow" }
                    assertTrue("Battery text touches its action", allow.top - battery.bottom >= 10 * activity.resources.displayMetrics.density)
                    assertTrue(views.filterIsInstance<Button>().any { it.text.toString() == "Thiết lập VPN luôn bật" })
                    capture(root, "vpn20-background-settings.png")
                }
                var boot = device.findObject(By.text("Kết nối lại khi khởi động máy"))
                for (attempt in 0 until 3) {
                    if (boot != null && !boot.visibleBounds.isEmpty) break
                    device.findObject(By.scrollable(true))?.scroll(Direction.DOWN, 0.6f)
                    boot = device.findObject(By.text("Kết nối lại khi khởi động máy"))
                }
                assertNotNull("Boot setting missing from background dialog", boot)
                boot!!.click(); instrumentation.waitForIdleSync()
                assertEquals(!originalBoot, prefs.onBoot)
                assertEquals("Changing boot preference changed the running VPN request", originalWanted, prefs.wanted)
                boot = device.findObject(By.text("Kết nối lại khi khởi động máy"))
                boot.click(); instrumentation.waitForIdleSync()
                assertEquals(originalBoot, prefs.onBoot)
                device.findObject(By.res("android:id/button2")).click()
                assertFalse("Opening settings started a VPN", ConnectionState.serviceRunning)
            }
        } finally {
            prefs.onBoot = originalBoot
            assertEquals(originalWanted, prefs.wanted)
        }
    }
}
