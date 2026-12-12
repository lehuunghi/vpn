package vn.com.tn20.vpn20

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

/** Private keys and profile are encrypted using an unexportable Android key. */
class Vault(context: Context) {
    companion object { private val lock = Any() }
    private val prefs = context.getSharedPreferences("vpn20", Context.MODE_PRIVATE)
    private fun key(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getKey("vpn20-profile", null) as? SecretKey)?.let { return it }
        return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply {
            init(KeyGenParameterSpec.Builder("vpn20-profile", KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
        }.generateKey()
    }
    private fun write(value: String, clearBackup: Boolean = false) {
        val c = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, key()) }
        val bytes = c.doFinal(value.toByteArray(Charsets.UTF_8))
        val edit = prefs.edit().putString("profile", Base64.encodeToString(c.iv + bytes, Base64.NO_WRAP))
        if (clearBackup) edit.remove("profile-v1-backup")
        check(edit.commit())
    }
    private fun read(): String? {
        val encoded = prefs.getString("profile", null) ?: return null
        val bytes = Base64.decode(encoded, Base64.NO_WRAP)
        val c = Cipher.getInstance("AES/GCM/NoPadding").apply {
            init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, bytes.copyOfRange(0, 12)))
        }
        return String(c.doFinal(bytes.copyOfRange(12, bytes.size)), Charsets.UTF_8)
    }
    private fun collection(): JSONObject {
        val raw = read() ?: return JSONObject().put("version", 2).put("servers", JSONArray())
        val value = JSONObject(raw)
        if (value.optInt("version") == 2 && value.has("servers")) return value
        require(!value.has("servers") && value.optInt("version") in 0..1) { "Phiên bản cấu hình không được hỗ trợ." }
        // Commit the encrypted collection in one transaction; retain the old
        // ciphertext as a migration backup. Never regenerate existing keys.
        val id = UUID.randomUUID().toString()
        value.put("id", id).put("name", "Server hiện có")
        val migrated = JSONObject().put("version", 2).put("selected", id).put("lastConnected", id)
            .put("servers", JSONArray().put(value))
        check(prefs.edit().putString("profile-v1-backup", prefs.getString("profile", null)).commit())
        write(migrated.toString())
        return migrated
    }
    fun list(): List<JSONObject> = synchronized(lock) {
        val all = collection().getJSONArray("servers")
        (0 until all.length()).map { i -> val p = all.getJSONObject(i)
            JSONObject().put("id", p.getString("id")).put("name", p.optString("name", "Server")) }
    }
    fun selectedId(): String = synchronized(lock) { collection().optString("selected") }
    fun resumeId(): String = synchronized(lock) { collection().optString("lastConnected") }
    fun select(id: String) = synchronized(lock) {
        val c = collection(); require(find(c, id) != null) { "Server không tồn tại." }
        c.put("selected", id); write(c.toString())
    }
    private fun find(c: JSONObject, id: String): JSONObject? {
        val all = c.getJSONArray("servers")
        return (0 until all.length()).map { all.getJSONObject(it) }.firstOrNull { it.optString("id") == id }
    }
    fun load(id: String? = null): String? = synchronized(lock) {
        val c = collection(); find(c, id ?: c.optString("selected"))?.toString()
    }
    fun save(value: String) = synchronized(lock) {
        val c = collection(); val next = JSONObject(value)
        val id = next.optString("id").ifBlank { c.optString("selected").ifBlank { UUID.randomUUID().toString() } }
        next.put("id", id)
        if (next.optString("name").isBlank()) next.put("name", find(c, id)?.optString("name") ?: "Server")
        val all = c.getJSONArray("servers")
        val index = (0 until all.length()).firstOrNull { all.getJSONObject(it).optString("id") == id }
        if (index == null) all.put(next) else all.put(index, next)
        if (c.optString("selected").isBlank()) c.put("selected", id)
        write(c.toString())
    }
    fun add(value: JSONObject, name: String): String = synchronized(lock) {
        val id = UUID.randomUUID().toString()
        value.put("id", id).put("name", name.trim().take(48).ifBlank { "Server mới" })
        save(value.toString()); select(id); id
    }
    fun connected(id: String) = synchronized(lock) {
        val c = collection()
        if (find(c, id) != null && c.optString("lastConnected") != id) { c.put("lastConnected", id); write(c.toString()) }
    }
    fun remove(id: String, wasActive: Boolean = false) = synchronized(lock) {
        val c = collection()
        require(find(c, id) != null) { "Server không tồn tại." }
        val all = c.getJSONArray("servers")
        val remaining = JSONArray()
        for (i in 0 until all.length()) if (all.getJSONObject(i).optString("id") != id) remaining.put(all.getJSONObject(i))
        c.put("servers", remaining)
        if (wasActive || c.optString("lastConnected") == id) c.put("lastConnected", "")
        if (c.optString("selected") == id) c.put("selected", c.optString("lastConnected").ifBlank {
            if (remaining.length() > 0) remaining.getJSONObject(0).getString("id") else ""
        })
        write(c.toString(), clearBackup = true)
    }
}
