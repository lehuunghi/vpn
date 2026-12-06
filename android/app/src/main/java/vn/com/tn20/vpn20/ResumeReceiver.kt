package vn.com.tn20.vpn20

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.VpnService

class ResumeReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action !in listOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED)) return
        val prefs = BackgroundPrefs(context)
        if (!prefs.wanted || !prefs.onBoot || VpnService.prepare(context) != null) return
        try {
            if (Vault(context).load() != null) context.startForegroundService(Intent(context, VPN20Service::class.java).setAction("resume"))
        } catch (_: Exception) {
            ConnectionState.message = "Mở VPN20 để khôi phục kết nối và kiểm tra quyền chạy nền."
        }
    }
}
