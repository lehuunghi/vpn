package vn.com.tn20.vpn20

import android.content.Context

/** Only non-secret user intent lives here; keys/profile remain in Vault. */
class BackgroundPrefs(context: Context) {
    private val prefs = context.getSharedPreferences("vpn20-runtime", Context.MODE_PRIVATE)
    var wanted: Boolean
        get() = prefs.getBoolean("wanted", false)
        set(value) { check(prefs.edit().putBoolean("wanted", value).commit()) }
    var onBoot: Boolean
        get() = prefs.getBoolean("onBoot", true)
        set(value) { check(prefs.edit().putBoolean("onBoot", value).commit()) }
}
