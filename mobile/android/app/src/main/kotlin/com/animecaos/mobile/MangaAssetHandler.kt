package com.animecaos.mobile

import android.net.Uri
import android.util.Base64
import android.webkit.WebResourceResponse
import androidx.webkit.WebViewAssetLoader
import java.io.ByteArrayInputStream
import java.net.HttpURLConnection
import java.net.URI
import java.net.URL
import org.json.JSONObject

private const val MANGA_USER_AGENT = "AnimeCaos (+https://github.com/henriqqw/AnimeCaos)"
private val FORBIDDEN_REQUEST_HEADERS = setOf("host", "connection", "content-length", "accept-encoding")

private fun failureResponse(status: Int, reason: String): WebResourceResponse =
    WebResourceResponse("text/plain", "utf-8", status, reason, emptyMap(), ByteArrayInputStream(ByteArray(0)))

private fun fetchUpstreamImage(target: String, headers: Map<String, String>): WebResourceResponse {
    var connection: HttpURLConnection? = null
    return try {
        connection = (URL(target).openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 20_000
            readTimeout = 30_000
            instanceFollowRedirects = true
            setRequestProperty("User-Agent", MANGA_USER_AGENT)
            setRequestProperty("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
            headers.forEach { (name, value) ->
                if (value.isNotBlank() && name.lowercase() !in FORBIDDEN_REQUEST_HEADERS) {
                    setRequestProperty(name, value)
                }
            }
        }
        val status = connection.responseCode
        val reason = connection.responseMessage ?: if (status in 200..299) "OK" else "Upstream error"
        if (status !in 200..299) {
            runCatching { connection.errorStream?.close() }
            connection.disconnect()
            return failureResponse(status, reason)
        }
        val contentType = connection.contentType?.substringBefore(';')?.trim()?.ifEmpty { "image/jpeg" } ?: "image/jpeg"
        val responseHeaders = mutableMapOf("Cache-Control" to "public, max-age=3600")
        val contentLength = connection.contentLengthLong
        if (contentLength > 0) responseHeaders["Content-Length"] = contentLength.toString()
        WebResourceResponse(contentType, null, status, reason, responseHeaders, connection.inputStream)
    } catch (_: Throwable) {
        runCatching { connection?.disconnect() }
        failureResponse(502, "Bad Gateway")
    }
}

// Serves MangaDex pages through the https://appassets.androidplatform.net/manga/
// origin. The WebView only sees opaque app-origin URLs; the signed CDN URL and
// required headers stay in the trusted host. WebView calls handle() on a worker
// thread, so the blocking engine call does not touch the UI thread.
internal class MangaAssetHandler(
    private val app: AnimeCaosApplication,
) : WebViewAssetLoader.PathHandler {
    override fun handle(path: String): WebResourceResponse? {
        val segments = path.trim('/').split('/')
        if (segments.size != 2) return failureResponse(404, "Not Found")
        val chapterId = runCatching { Uri.decode(segments[0]) }.getOrNull().orEmpty()
        val index = segments[1].toIntOrNull() ?: return failureResponse(404, "Not Found")
        if (chapterId.isBlank() || chapterId.length > 160 || index < 0 || index > 10000) return failureResponse(404, "Not Found")

        val args = JSONObject().put("chapterId", chapterId).put("index", index)
        val outcome = app.callEngineBlocking("manga.page", args)
        val source = outcome.result ?: return failureResponse(503, "Service Unavailable")
        val target = source.optString("url")
        if (target.isBlank()) return failureResponse(404, "Not Found")
        val headers = LinkedHashMap<String, String>()
        source.optJSONObject("headers")?.let { values ->
            values.keys().forEach { name ->
                val value = values.optString(name)
                if (value.isNotBlank()) headers[name] = value
            }
        }
        return fetchUpstreamImage(target, headers)
    }
}

// Proxies MangaDex cover art with the User-Agent the edge requires. JS only
// passes the MangaDex cover URL encoded as URL-safe base64 without padding;
// any other host is rejected so this path cannot become an open proxy.
internal class MangaCoverHandler : WebViewAssetLoader.PathHandler {
    override fun handle(path: String): WebResourceResponse? {
        val encoded = path.trim('/')
        if (encoded.isEmpty() || encoded.length > 1024) return failureResponse(404, "Not Found")
        val decoded = runCatching {
            String(Base64.decode(encoded, Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING), Charsets.UTF_8)
        }.getOrNull() ?: return failureResponse(404, "Not Found")
        val uri = runCatching { URI(decoded) }.getOrNull() ?: return failureResponse(404, "Not Found")
        if (uri.scheme != "https" || uri.host != "uploads.mangadex.org") return failureResponse(404, "Not Found")
        return fetchUpstreamImage(decoded, emptyMap())
    }
}
