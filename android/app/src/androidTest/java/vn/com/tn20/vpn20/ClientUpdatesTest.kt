package vn.com.tn20.vpn20

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class ClientUpdatesTest {
    private fun release()=JSONObject("""{"tag_name":"v1.8.1","draft":false,"prerelease":false,"assets":[{"name":"VPN20-Client-1.8.1-android-arm64.apk","browser_download_url":"https://github.com/lehuunghi/vpn/releases/download/v1.8.1/VPN20-Client-1.8.1-android-arm64.apk","digest":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","size":12345}]}""")
    @Test fun updatesOnlyAcceptNewStableAPKFromThisRepository() {
        assertEquals("1.8.1",ClientUpdates.candidate(release(),"1.8.0")?.version)
        assertNull(ClientUpdates.candidate(release(),"1.8.1"))
        assertNull(ClientUpdates.candidate(release(),"2.0.0"))
        for(field in listOf("draft","prerelease")) assertNull(ClientUpdates.candidate(release().put(field,true),"1.8.0"))
        assertNull(ClientUpdates.candidate(release().put("tag_name","v1.8.1-preview.1"),"1.8.0"))
        for(field in listOf("name","browser_download_url","digest","size")) {
            val value=release()
            value.getJSONArray("assets").getJSONObject(0).put(field,if(field=="size")-1 else "invalid")
            assertNull(ClientUpdates.candidate(value,"1.8.0"))
        }
    }
}
