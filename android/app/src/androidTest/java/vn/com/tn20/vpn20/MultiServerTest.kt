package vn.com.tn20.vpn20

import androidx.test.core.app.ApplicationProvider
import android.content.Context
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.CheckBox
import androidx.test.core.app.ActivityScenario
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class MultiServerTest {
    @Test fun confirmedRemovalPreservesOtherServerAndClearsResume() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        val vault = Vault(context)
        assertTrue("Requires a fresh test installation", vault.list().isEmpty())
        try {
            val first = vault.add(JSONObject().put("identity", "private-first").put("internetViaServer", true), "First")
            vault.connected(first)
            val second = vault.add(JSONObject().put("identity", "private-second"), "Second")
            vault.select(first)
            ActivityScenario.launch(MainActivity::class.java).use { scenario ->
                scenario.onActivity { activity -> views(activity.window.decorView).filterIsInstance<Button>().first { it.text.toString() == "Xóa" }.performClick() }
                val instrumentation = androidx.test.platform.app.InstrumentationRegistry.getInstrumentation()
                val device = androidx.test.uiautomator.UiDevice.getInstance(instrumentation)
                device.wait(androidx.test.uiautomator.Until.findObject(androidx.test.uiautomator.By.res("android", "button2")), 5000).click()
                assertEquals("Cancel deleted a server", 2, vault.list().size)
                scenario.onActivity { activity -> views(activity.window.decorView).filterIsInstance<Button>().first { it.text.toString() == "Xóa" }.performClick() }
                device.wait(androidx.test.uiautomator.Until.findObject(androidx.test.uiautomator.By.res("android", "button1")), 5000).click()
                // The service serializes removal with tunnel operations on its
                // worker. A UI click can return before that transaction commits.
                val deadline = android.os.SystemClock.elapsedRealtime() + 10_000
                while (vault.load(first) != null && android.os.SystemClock.elapsedRealtime() < deadline) {
                    android.os.SystemClock.sleep(50)
                }
                assertNull(vault.load(first))
                assertEquals(second, vault.selectedId())
                assertEquals("Deleted server left automatic resume enabled", "", vault.resumeId())
                assertTrue("Remaining private key changed", JSONObject(vault.load(second)!!).getString("identity") == "private-second")
                assertFalse(context.getSharedPreferences("vpn20", 0).contains("profile-v1-backup"))
            }
            vault.remove(second)
            assertTrue(vault.list().isEmpty())
        } finally { context.getSharedPreferences("vpn20", 0).edit().clear().commit() }
    }
    @Test fun independentServersAndResumeSelection() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        val vault = Vault(context)
        assertTrue("Requires a fresh disposable test installation", vault.list().isEmpty())
        try {
        val a = vault.add(JSONObject().put("identity", "identity-a").put("config", "config-a").put("internetViaServer", true).put("localLanRoutes", "192.168.88.0/24"), "Nhà")
        vault.connected(a)
        val b = vault.add(JSONObject().put("identity", "identity-b").put("config", "config-b"), "Văn phòng")
        assertNotEquals(a, b)
        assertEquals(b, vault.selectedId())
        assertEquals(a, vault.resumeId())
        assertEquals("identity-a", JSONObject(vault.load(a)!!).getString("identity"))
        assertFalse(JSONObject(vault.load(b)!!).optBoolean("internetViaServer"))
        vault.select(a)
        assertEquals("192.168.88.0/24", JSONObject(vault.load()!!).getString("localLanRoutes"))
        assertTrue(vault.list().size >= 2)
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.onActivity { activity ->
                val option = views(activity.window.decorView).filterIsInstance<CheckBox>().single()
                assertTrue("Selected server did not restore its Internet option", option.isChecked)
                option.isChecked = false
            }
            scenario.recreate()
            scenario.onActivity { activity ->
                assertFalse("Recreation discarded an unapplied Internet choice", views(activity.window.decorView).filterIsInstance<CheckBox>().single().isChecked)
                views(activity.window.decorView).filterIsInstance<Button>().single { it.text.toString().contains("Văn phòng") }.performClick()
                assertFalse("Internet choice leaked to another server", views(activity.window.decorView).filterIsInstance<CheckBox>().single().isChecked)
                views(activity.window.decorView).filterIsInstance<Button>().single { it.text.toString().contains("Nhà") }.performClick()
                assertTrue("Switching back did not restore saved preference", views(activity.window.decorView).filterIsInstance<CheckBox>().single().isChecked)
            }
        }
        } finally { context.getSharedPreferences("vpn20", Context.MODE_PRIVATE).edit().clear().commit() }
    }
    private fun views(view: View): List<View> = listOf(view) +
        if (view is ViewGroup) (0 until view.childCount).flatMap { views(view.getChildAt(it)) } else emptyList()
}
