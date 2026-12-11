package vn.com.tn20.vpn20

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.drawable.GradientDrawable
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.FileInputStream

/** Exercises real Android layout, touch targets and confirmation without opening a VPN. */
@RunWith(AndroidJUnit4::class)
class ServerCardsTest {
    private val instrumentation get() = InstrumentationRegistry.getInstrumentation()
    private fun descendants(view: View): List<View> = listOf(view) +
        if (view is ViewGroup) (0 until view.childCount).flatMap { descendants(view.getChildAt(it)) } else emptyList()
    private fun shell(command: String) = instrumentation.uiAutomation.executeShellCommand(command).use { fd ->
        FileInputStream(fd.fileDescriptor).use { it.readBytes().toString(Charsets.UTF_8) }
    }
    private fun configureAppearance(night: Boolean, scale: Float) {
        shell("cmd uimode night ${if (night) "yes" else "no"}")
        shell("settings put system font_scale $scale")
        // Settings writes return before ActivityThread applies configuration.
        // Launching a dialog during that transition can immediately destroy it.
        val deadline = android.os.SystemClock.elapsedRealtime() + 10000
        while (android.os.SystemClock.elapsedRealtime() < deadline) {
            val config = instrumentation.targetContext.resources.configuration
            val actualNight = config.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK == android.content.res.Configuration.UI_MODE_NIGHT_YES
            if (actualNight == night && kotlin.math.abs(config.fontScale - scale) < 0.02f) {
                instrumentation.waitForIdleSync(); return
            }
            android.os.SystemClock.sleep(50)
        }
        fail("Android appearance configuration did not settle before opening the activity")
    }
    private fun capture(activity: MainActivity, name: String) {
        // Only fixture names are present. Never export a real profile/invitation.
        if (!android.os.Build.MODEL.startsWith("sdk_") && !android.os.Build.FINGERPRINT.contains("generic")) return
        val content = activity.findViewById<ViewGroup>(android.R.id.content).getChildAt(0) as android.widget.ScrollView
        val page = content.getChildAt(0)
        val bitmap = Bitmap.createBitmap(page.width, page.height, Bitmap.Config.ARGB_8888)
        val dark = activity.resources.configuration.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK == android.content.res.Configuration.UI_MODE_NIGHT_YES
        bitmap.eraseColor(android.graphics.Color.parseColor(if (dark) "#151918" else "#F6F7F5"))
        page.draw(Canvas(bitmap))
        val pipes = instrumentation.uiAutomation.executeShellCommandRw("dd of=/data/local/tmp/vpn20-cards-$name.png")
        android.os.ParcelFileDescriptor.AutoCloseOutputStream(pipes[1]).use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
        android.os.ParcelFileDescriptor.AutoCloseInputStream(pipes[0]).use { it.readBytes() }
        bitmap.recycle()
    }
    @Test fun separateCardsSelectAndConfirmDeletionInBothThemes() {
        val context = instrumentation.targetContext
        val vault = Vault(context)
        assertFalse("Requires an idle test installation", ConnectionState.serviceRunning)
        assertTrue("Requires empty fixture storage", vault.list().isEmpty())
        val previousScale = shell("settings get system font_scale").trim().toFloatOrNull() ?: 1f
        try {
            val first = vault.add(JSONObject().put("identity", "ui-fixture-office"), "Văn phòng")
            val second = vault.add(JSONObject().put("identity", "ui-fixture-home"), "Nhà riêng")
            vault.add(JSONObject().put("identity", "ui-fixture-backup"), "Dự phòng · Tên server dài vẫn đọc được")
            vault.select(first)
            for ((theme, scale) in listOf("light" to 1f, "dark" to 1f, "large" to 1.5f)) {
                configureAppearance(theme == "dark", scale)
                ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                    instrumentation.waitForIdleSync()
                    scenario.onActivity { activity ->
                        val list = descendants(activity.window.decorView).single { it.tag == "server-list" } as LinearLayout
                        val density = activity.resources.displayMetrics.density
                        assertEquals(3, list.childCount)
                        for (index in 0 until list.childCount) {
                            val row = list.getChildAt(index) as ViewGroup
                            if (index > 0) assertTrue("Server cards touch each other", row.top - list.getChildAt(index - 1).bottom >= 8 * density)
                            assertEquals("Server card corners do not match the compact style", 4 * density, (row.background as GradientDrawable).cornerRadius, 1f)
                            val choose = row.getChildAt(0)
                            val delete = row.getChildAt(2)
                            assertTrue("Selection target too small", choose.height >= 48 * density)
                            assertTrue("Delete target too small", delete.width >= 48 * density && delete.height >= 48 * density)
                            val deleteLabel = delete as TextView
                            assertTrue("Delete label is clipped at large font sizes", deleteLabel.paint.measureText(deleteLabel.text.toString()) <= deleteLabel.width - deleteLabel.compoundPaddingLeft - deleteLabel.compoundPaddingRight)
                            assertTrue("Delete overlaps server selection", delete.left > choose.right)
                            for (label in descendants(choose).filterIsInstance<TextView>()) {
                                assertNotNull(label.layout)
                                assertTrue("Server text is clipped", label.height >= label.layout.height + label.compoundPaddingTop + label.compoundPaddingBottom)
                            }
                        }
                        capture(activity, theme)
                    }
                }
            }
            configureAppearance(false, previousScale)
            ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                scenario.onActivity { activity ->
                    descendants(activity.window.decorView).single { it.tag == "server-select:$second" }.performClick()
                    assertEquals(second, vault.selectedId())
                    assertFalse("Selecting a card started the VPN", ConnectionState.serviceRunning)
                    descendants(activity.window.decorView).single { it.tag == "server-delete:$first" }.performClick()
                    assertNotNull("Delete removed a profile before confirmation", vault.load(first))
                    assertEquals(second, vault.selectedId())
                }
                val device = UiDevice.getInstance(instrumentation)
                assertNotNull(device.wait(Until.findObject(By.res("android:id/button2")), 5000))
                device.findObject(By.res("android:id/button2")).click()
                assertNotNull(vault.load(first))
                scenario.onActivity { activity -> descendants(activity.window.decorView).single { it.tag == "server-delete:$first" }.performClick() }
                assertNotNull(device.wait(Until.findObject(By.res("android:id/button1")), 5000))
                device.findObject(By.res("android:id/button1")).click()
                instrumentation.waitForIdleSync()
                assertNull(vault.load(first))
                assertEquals(second, vault.selectedId())
            }
        } finally {
            context.getSharedPreferences("vpn20", 0).edit().clear().commit()
            shell("settings put system font_scale $previousScale")
            shell("cmd uimode night no")
            ConnectionState.paired = false
        }
    }
}
