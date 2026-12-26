package com.animecaos.mobile

import org.json.JSONObject

/** Request headers of a video source, as Go sends them and as Media3 keeps them. */
internal object DownloadHeaders {
    fun parse(values: JSONObject?): Map<String, String> {
        if (values == null) return emptyMap()
        val headers = LinkedHashMap<String, String>()
        values.keys().forEach { name ->
            val value = values.optString(name)
            if (name.isNotBlank() && value.isNotBlank()) headers[name] = value
        }
        return headers
    }

    // Headers travel in DownloadRequest.data, not in cache keys: Media3 rebuilds
    // the source from the request, and the custom downloader reads them back for
    // every segment.
    fun encode(headers: Map<String, String>): ByteArray =
        JSONObject().put("headers", JSONObject(headers)).toString().toByteArray(Charsets.UTF_8)

    fun decode(data: ByteArray?): Map<String, String> {
        if (data == null || data.isEmpty()) return emptyMap()
        val encoded = runCatching { JSONObject(String(data, Charsets.UTF_8)) }.getOrNull()
        return parse(encoded?.optJSONObject("headers"))
    }
}
