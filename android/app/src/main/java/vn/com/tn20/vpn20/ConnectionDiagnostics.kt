package vn.com.tn20.vpn20

import android.content.Context
import android.net.ConnectivityManager
import android.os.Build
import android.os.PowerManager
import mobile.Mobile

/** Only explicitly selected state/counters. Never loads Vault, invitation,
 * Tailcat address, raw WireGuard IPC, hardware IDs or exception messages. */
object ConnectionDiagnostics {
    fun report(context: Context): String {
        val power = context.getSystemService(PowerManager::class.java)
        val manager = context.getSystemService(ConnectivityManager::class.java)
        val version = context.packageManager.getPackageInfo(context.packageName, 0).versionName
        return listOf(
            "VPN20 Android $version",
            "Android ${Build.VERSION.RELEASE} / API ${Build.VERSION.SDK_INT} / ${Build.MANUFACTURER} ${Build.MODEL}",
            "status=${ConnectionState.message}",
            "physical=${ConnectionState.physicalNetwork} path=${ConnectionState.path}",
            "native_network=${Mobile.androidNetworkState()}",
            "routes_ready=${ConnectionState.routesReady} routes=${ConnectionState.routes}",
            "internet_via_server=${ConnectionState.internetViaServer}",
            "service=${ConnectionState.serviceRunning} wanted=${BackgroundPrefs(context).wanted} always_on=${ConnectionState.alwaysOn}",
            "battery_exempt=${power.isIgnoringBatteryOptimizations(context.packageName)} saver=${power.isPowerSaveMode} idle=${power.isDeviceIdleMode} wake=${ConnectionState.backgroundLockHeld} data_saver=${manager.restrictBackgroundStatus}",
            "transport=${ConnectionState.transportStats}",
            "tunnel=${ConnectionState.tunnelStats}",
            "packets_now=${Mobile.tunnelPackets()}",
            "protected_udp=${Mobile.protectedUDPSockets()} protected_tcp=${Mobile.protectedTCPSockets()} protect_failed=${Mobile.failedSocketProtections()}",
            "protected_local=${Mobile.protectedLocalSockets()} bootstrap_dns_queries=${Mobile.protectedDNSQueries()}",
            "restarts=${ConnectionState.sessionRestarts} reason=${ConnectionState.lastRestart}",
            "snapshot_age_seconds=${if (ConnectionState.snapshotAt > 0) (android.os.SystemClock.elapsedRealtime()-ConnectionState.snapshotAt)/1000 else -1}",
            "lan_check=${ConnectionState.lastLANCheck}"
        ).joinToString("\n")
    }
}
