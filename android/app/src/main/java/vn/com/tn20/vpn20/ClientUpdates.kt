package vn.com.tn20.vpn20

import android.app.Activity
import android.app.AlertDialog
import android.app.DownloadManager
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.job.JobInfo
import android.app.job.JobScheduler
import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.Settings
import androidx.core.content.FileProvider
import org.json.JSONObject
import java.io.File
import java.net.URL
import java.security.MessageDigest
import javax.net.ssl.HttpsURLConnection

/** Stable, fixed-repository APK updates. Private VPN profiles are never opened. */
class ClientUpdates(private val context: Context) {
    data class Candidate(val version: String, val url: String, val digest: String, val size: Long) {
        fun json() = JSONObject().put("version",version).put("url",url).put("digest",digest).put("size",size)
    }
    companion object {
        const val INSTALL = "vn.com.tn20.vpn20.INSTALL_UPDATE"
        private const val JOB = 205180
        private const val MAX = 256L * 1024 * 1024
        private val lock = Any()
        private fun version(raw: String): List<Long>? {
            if (!raw.matches(Regex("v?\\d{1,6}\\.\\d{1,6}\\.\\d{1,6}"))) return null
            return raw.removePrefix("v").split('.').map { it.toLong() }
        }
        fun candidate(release: JSONObject, current: String): Candidate? {
            val currentParts = version(current.substringBefore('-')) ?: return null
            val tag = release.optString("tag_name")
            val parts = version(tag) ?: return null
            if (release.optBoolean("draft") || release.optBoolean("prerelease")) return null
            val comparison = parts.indices.firstOrNull { parts[it] != currentParts[it] } ?: return null
            if (parts[comparison] <= currentParts[comparison]) return null
            val name = "VPN20-Client-${tag.removePrefix("v")}-android-arm64.apk"
            val expected = "https://github.com/lehuunghi/vpn/releases/download/$tag/$name"
            val assets = release.optJSONArray("assets") ?: return null
            for (index in 0 until assets.length()) {
                val asset = assets.getJSONObject(index)
                if (asset.optString("name") != name || asset.optString("browser_download_url") != expected) continue
                val digest = asset.optString("digest")
                val size = asset.optLong("size")
                if (size !in 1..MAX || !digest.matches(Regex("sha256:[0-9a-f]{64}"))) continue
                return Candidate(tag.removePrefix("v"),expected,digest,size)
            }
            return null
        }
    }
    private val prefs get() = context.getSharedPreferences("vpn20-updates",Context.MODE_PRIVATE)
    private val manager get() = context.getSystemService(DownloadManager::class.java)
    private val current get() = context.packageManager.getPackageInfo(context.packageName,0).versionName ?: "0.0.0"
    private fun saved(key: String = "candidate"): Candidate? {
        return try {
            val v=JSONObject(prefs.getString(key,null) ?: return null)
            Candidate(v.getString("version"),v.getString("url"),v.getString("digest"),v.getLong("size"))
        } catch (_: Exception) {null}
    }
    fun schedule() {try{scheduleNow()}catch(_:Exception){prefs.edit().putString("message","Chưa bật được tự cập nhật. Bạn vẫn có thể kiểm tra thủ công.").commit()}}
    private fun scheduleNow() {
        val scheduler=context.getSystemService(JobScheduler::class.java)
        if (!prefs.getBoolean("automatic",true)) {
            scheduler.cancel(JOB)
            if(prefs.getBoolean("downloadAutomatic",false)){val id=prefs.getLong("download",-1);if(id>=0)manager.remove(id);prefs.edit().remove("download").remove("downloadCandidate").commit()}
            return
        }
        if (scheduler.getPendingJob(JOB)==null) scheduler.schedule(JobInfo.Builder(JOB,ComponentName(context,UpdateJobService::class.java))
            .setPeriodic(6*60*60*1000L).setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setRequiresBatteryNotLow(true).setPersisted(true).build())
    }
    fun checkAsync(manual: Boolean = false, done: (() -> Unit)? = null): Thread = Thread {
        try {
            if (!manual && (!prefs.getBoolean("automatic",true) || System.currentTimeMillis()-prefs.getLong("checked",0)<6*60*60*1000L)) return@Thread
            if (!Build.SUPPORTED_ABIS.contains("arm64-v8a")) return@Thread
            val connection=URL("https://api.github.com/repos/lehuunghi/vpn/releases/latest").openConnection() as HttpsURLConnection
            val result = try {
                connection.connectTimeout=15000;connection.readTimeout=20000;connection.instanceFollowRedirects=false
                connection.setRequestProperty("Accept","application/vnd.github+json");connection.setRequestProperty("User-Agent","VPN20-Android/$current")
                check(connection.responseCode==200)
                val body=connection.inputStream.use {input ->
                    val output=java.io.ByteArrayOutputStream();val buffer=ByteArray(8192)
                    while(true){val count=input.read(buffer);if(count<0)break;require(output.size()+count<=2*1024*1024);output.write(buffer,0,count)}
                    output.toString("UTF-8")
                }
                candidate(JSONObject(body),current)
            } finally {connection.disconnect()}
            if (Thread.currentThread().isInterrupted) return@Thread
            prefs.edit().putLong("checked",System.currentTimeMillis()).commit()
            if (result==null) {
                val previous=prefs.getLong("download",-1)
                prefs.edit().remove("candidate").remove("downloadCandidate").remove("download").remove("readyVersion").putString("message","Bạn đang dùng bản ổn định mới nhất.").commit()
                if(previous>=0)manager.remove(previous)
                readyFile().delete()
            } else {
                prefs.edit().putString("candidate",result.json().toString()).putString("message","Có phiên bản ${result.version}.").commit()
                if (!manual && prefs.getBoolean("automatic",true) && prefs.getString("blockedVersion",null)!=result.version) enqueue(result,false)
            }
        } catch (_: Exception) {prefs.edit().putString("message","Chưa kiểm tra được bản mới. VPN vẫn hoạt động; sẽ tự thử lại.").commit()}
        finally {done?.invoke()}
    }.apply {name="VPN20 update check";start()}

    private fun enqueue(candidate: Candidate, manual: Boolean) = synchronized(lock) {
        if (prefs.getString("readyVersion",null)==candidate.version && readyFile().isFile) return@synchronized
        val previous=prefs.getLong("download",-1)
        if (previous>=0) manager.query(DownloadManager.Query().setFilterById(previous)).use {cursor ->
            if (cursor.moveToFirst()) {
                val status=cursor.getInt(cursor.getColumnIndexOrThrow(DownloadManager.COLUMN_STATUS))
                if (status in listOf(DownloadManager.STATUS_PENDING,DownloadManager.STATUS_RUNNING,DownloadManager.STATUS_PAUSED)) return@synchronized
                if(status==DownloadManager.STATUS_SUCCESSFUL && saved("downloadCandidate")?.version==candidate.version) {
                    completed(previous)
                    if(prefs.getString("readyVersion",null)==candidate.version && readyFile().isFile)return@synchronized
                }
            }
            manager.remove(previous)
        }
        val directory=context.getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: error("download directory unavailable")
        val filename="VPN20-${candidate.version}.apk"
        val destination=File(directory,filename)
        require(destination.canonicalFile.parentFile==directory.canonicalFile)
        if (destination.exists()) check(destination.delete())
        val request=DownloadManager.Request(Uri.parse(candidate.url)).setTitle("VPN20 ${candidate.version}")
            .setDescription("Tải bản cập nhật Client; giữ hồ sơ Server đã ghép.")
            .setMimeType("application/vnd.android.package-archive").setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE)
            .setAllowedOverMetered(manual || !prefs.getBoolean("wifiOnly",true)).setAllowedOverRoaming(false)
            .setAllowedNetworkTypes(if(!manual && prefs.getBoolean("wifiOnly",true)) DownloadManager.Request.NETWORK_WIFI else DownloadManager.Request.NETWORK_WIFI or DownloadManager.Request.NETWORK_MOBILE)
            .setDestinationInExternalFilesDir(context,Environment.DIRECTORY_DOWNLOADS,filename)
        val id=manager.enqueue(request)
        prefs.edit().putLong("download",id).putBoolean("downloadAutomatic",!manual).putString("downloadCandidate",candidate.json().toString()).putString("candidate",candidate.json().toString()).putString("message",if(!manual && prefs.getBoolean("wifiOnly",true)) "Đang tải bản mới hoặc chờ Wi-Fi." else "Đang tải bản cập nhật…").commit()
    }
    private fun readyFile() = File(context.filesDir,"updates/ready.apk")
    @Suppress("DEPRECATION")
    private fun signers(info: android.content.pm.PackageInfo): Set<String> {
        val signatures=if(Build.VERSION.SDK_INT>=28) info.signingInfo?.apkContentsSigners else info.signatures
        return signatures?.map { MessageDigest.getInstance("SHA-256").digest(it.toByteArray()).joinToString(""){b->"%02x".format(b)} }?.toSet() ?: emptySet()
    }
    @Suppress("DEPRECATION")
    fun completed(id: Long) = synchronized(lock) {
        if (id!=prefs.getLong("download",-1)) return@synchronized
        val candidate=saved("downloadCandidate") ?: return@synchronized
        if(prefs.getString("readyVersion",null)==candidate.version && readyFile().isFile)return@synchronized
        manager.query(DownloadManager.Query().setFilterById(id)).use {cursor ->
            if (!cursor.moveToFirst() || cursor.getInt(cursor.getColumnIndexOrThrow(DownloadManager.COLUMN_STATUS))!=DownloadManager.STATUS_SUCCESSFUL) return@synchronized
        }
        val uri=manager.getUriForDownloadedFile(id) ?: return@synchronized
        val destination=readyFile();destination.parentFile!!.mkdirs()
        val temporary=File(destination.parentFile,"ready.part.apk")
        try {
            val hash=MessageDigest.getInstance("SHA-256");var total=0L
            context.contentResolver.openInputStream(uri)!!.use {input ->temporary.outputStream().use {output ->
                val buffer=ByteArray(65536)
                while(true){val count=input.read(buffer);if(count<0)break;total+=count;require(total<=candidate.size && total<=MAX);hash.update(buffer,0,count);output.write(buffer,0,count)}
            }}
            require(total==candidate.size && "sha256:"+hash.digest().joinToString(""){b->"%02x".format(b)}==candidate.digest)
            val flags=if(Build.VERSION.SDK_INT>=28) PackageManager.GET_SIGNING_CERTIFICATES else PackageManager.GET_SIGNATURES
            val archive=context.packageManager.getPackageArchiveInfo(temporary.absolutePath,flags) ?: error("invalid APK")
            val installed=context.packageManager.getPackageInfo(context.packageName,flags)
            require(archive.packageName==context.packageName && archive.versionName==candidate.version)
            require(signers(archive).isNotEmpty() && signers(archive)==signers(installed))
            require(if(Build.VERSION.SDK_INT>=28) archive.longVersionCode>installed.longVersionCode else archive.versionCode>installed.versionCode)
            check(temporary.renameTo(destination))
            prefs.edit().remove("blockedVersion").putString("readyVersion",candidate.version).putString("message","Bản ${candidate.version} đã sẵn sàng. Bấm để xác nhận cài đặt.").commit()
            val notifications=context.getSystemService(NotificationManager::class.java)
            notifications.createNotificationChannel(NotificationChannel("vpn20-updates","Cập nhật VPN20",NotificationManager.IMPORTANCE_DEFAULT))
            val intent=Intent(context,MainActivity::class.java).setAction(INSTALL)
            val pending=PendingIntent.getActivity(context,JOB,intent,PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
            try {notifications.notify(JOB,Notification.Builder(context,"vpn20-updates").setSmallIcon(R.drawable.ic_vpn20).setContentTitle("VPN20 ${candidate.version} sẵn sàng")
                .setContentText("Xác nhận cài đặt để cập nhật; hồ sơ Server được giữ.").setContentIntent(pending).setAutoCancel(true).build())} catch(_:SecurityException){}
        } catch (_: Exception) {temporary.delete();prefs.edit().remove("download").putString("blockedVersion",candidate.version).putString("message","Không xác minh được APK cập nhật. Bản đang dùng được giữ; đang chờ bản mới hơn.").commit()}
    }
    fun installReady() {try{installReadyNow()}catch(_:Exception){prefs.edit().putString("message","Chưa mở được trình cài đặt. Kiểm tra quyền cài ứng dụng cho VPN20 rồi thử lại.").commit();android.widget.Toast.makeText(context,"Chưa mở được cài đặt cập nhật. Kiểm tra quyền cài ứng dụng.",android.widget.Toast.LENGTH_LONG).show()}}
    @Suppress("DEPRECATION")
    private fun installReadyNow() {
        val activity=context as? Activity ?: return
        if (!readyFile().isFile) {show();return}
        val archive=context.packageManager.getPackageArchiveInfo(readyFile().absolutePath,0) ?: error("invalid cached APK")
        val installed=context.packageManager.getPackageInfo(context.packageName,0)
        if(!(if(Build.VERSION.SDK_INT>=28)archive.longVersionCode>installed.longVersionCode else archive.versionCode>installed.versionCode)) {
            readyFile().delete();prefs.edit().remove("candidate").remove("readyVersion").putString("message","Bản này đã được cài hoặc đã có bản mới hơn.").commit();show();return
        }
        if (!context.packageManager.canRequestPackageInstalls()) {
            prefs.edit().putBoolean("installPending",true).commit()
            activity.startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,Uri.parse("package:${context.packageName}")))
            return
        }
        prefs.edit().putBoolean("installPending",false).commit()
        val uri=FileProvider.getUriForFile(context,"${context.packageName}.updates",readyFile())
        activity.startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(uri,"application/vnd.android.package-archive").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION))
    }
    fun resumeInstall() {if(prefs.getBoolean("installPending",false) && context.packageManager.canRequestPackageInstalls()) installReady()}
    fun show() {
        val activity=context as? Activity ?: return
        val available=saved()
        AlertDialog.Builder(activity).setTitle("Phiên bản & cập nhật")
            .setMessage("VPN20 $current\n\n"+prefs.getString("message","Tự kiểm tra bản mới. APK tải tự động qua Wi-Fi; Android sẽ hỏi xác nhận khi cài."))
            .setPositiveButton(if(available!=null) {if(readyFile().isFile && prefs.getString("readyVersion",null)==available.version) "Cài bản mới" else "Tải bản mới"} else "Kiểm tra ngay") {_,_->
                if(available!=null) {if(readyFile().isFile && prefs.getString("readyVersion",null)==available.version) installReady() else {try{enqueue(available,true)}catch(_:Exception){prefs.edit().putString("message","Chưa tải được bản mới. Kiểm tra mạng và dung lượng trống.").commit()};show()}}
                else checkAsync(true){activity.runOnUiThread{if(!activity.isFinishing && !activity.isDestroyed)show()}}
            }.setNeutralButton("Tùy chọn") {_,_->
                AlertDialog.Builder(activity).setTitle("Tự động cập nhật")
                    .setMultiChoiceItems(arrayOf("Tự kiểm tra và tải bản mới","Chỉ tải tự động qua Wi-Fi"),booleanArrayOf(prefs.getBoolean("automatic",true),prefs.getBoolean("wifiOnly",true))) {_,index,checked ->
                        prefs.edit().putBoolean(if(index==0)"automatic" else "wifiOnly",checked).commit();schedule()
                    }.setPositiveButton("Xong"){_,_->show()}.show().vpn20Frame()
            }.setNegativeButton("Đóng",null).show().vpn20Frame()
    }
}

class UpdateDownloadReceiver: BroadcastReceiver() {
    override fun onReceive(context: Context,intent: Intent) {
        if(intent.action!=DownloadManager.ACTION_DOWNLOAD_COMPLETE)return
        val pending=goAsync();Thread {try{ClientUpdates(context.applicationContext).completed(intent.getLongExtra(DownloadManager.EXTRA_DOWNLOAD_ID,-1))}catch(_:Exception){}finally{pending.finish()}}.start()
    }
}
