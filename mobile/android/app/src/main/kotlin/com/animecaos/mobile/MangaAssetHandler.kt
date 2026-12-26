package com.animecaos.mobile

import android.net.Uri
import android.util.Base64
import android.webkit.WebResourceResponse
import androidx.webkit.WebViewAssetLoader
import java.io.ByteArrayInputStream
import java.io.FilterInputStream
import java.net.HttpURLConnection
import java.net.URI
import java.net.URL
import java.util.zip.ZipFile
import org.json.JSONObject

private const val MANGA_USER_AGENT = "AnimeCaos (+https://github.com/henriqqw/AnimeCaos)"
private val FORBIDDEN_REQUEST_HEADERS = setOf("host", "connection", "content-length", "accept-encoding")
private val IMAGE_CACHE_HEADERS = mapOf("Cache-Control" to "private, max-age=3600")

private fun failureResponse(status: Int, reason: String): WebResourceResponse =
    WebResourceResponse("text/plain", "utf-8", status, reason, emptyMap(), ByteArrayInputStream(ByteArray(0)))

// Gives null when the server does not answer with an image, so the caller can
// try another address.
private fun fetchImage(target: String, headers: Map<String, String>): WebResourceResponse? {
    var connection: HttpURLConnection? = null
    return try {
        connection = (URL(target).openConnection() as HttpURLConnection).apply {
            connectTimeout = 10_000
            readTimeout = 20_000
            setRequestProperty("User-Agent", MANGA_USER_AGENT)
            setRequestProperty("Accept", "image/avif,image/webp,image/*;q=0.8")
            headers.forEach { (name, value) ->
                if (value.isNotBlank() && name.lowercase() !in FORBIDDEN_REQUEST_HEADERS) setRequestProperty(name, value)
            }
        }
        val type = connection.contentType?.substringBefore(';')?.trim()?.lowercase().orEmpty()
        if (connection.responseCode != 200 || !type.startsWith("image/")) {
            connection.disconnect()
            return null
        }
        WebResourceResponse(type, null, 200, "OK", IMAGE_CACHE_HEADERS, connection.inputStream)
    } catch (_: Exception) {
        connection?.disconnect()
        null
    }
}

// Reads one page of a downloaded chapter. The ZIP closes with the stream.
private fun readArchivedPage(file: String, entryName: String): WebResourceResponse? {
    var archive: ZipFile? = null
    return try {
        archive = ZipFile(file)
        val opened = archive
        val entry = opened.getEntry(entryName) ?: throw IllegalArgumentException("página ausente")
        val stream = object : FilterInputStream(opened.getInputStream(entry)) {
            override fun close() {
                super.close()
                opened.close()
            }
        }
        val type = when (entryName.substringAfterLast('.').lowercase()) {
            "png" -> "image/png"
            "webp" -> "image/webp"
            "gif" -> "image/gif"
            "avif" -> "image/avif"
            else -> "image/jpeg"
        }
        WebResourceResponse(type, null, 200, "OK", IMAGE_CACHE_HEADERS, stream)
    } catch (_: Exception) {
        archive?.close()
        null
    }
}

// Serves MangaDex pages through https://appassets.androidplatform.net/manga/.
// The WebView only sees opaque app-origin URLs; the signed CDN URL, its headers
// and the path of a downloaded chapter stay in the host. WebView calls handle()
// on a worker thread, so the blocking engine call does not touch the UI thread.
internal class MangaAssetHandler(
    private val app: AnimeCaosApplication,
) : WebViewAssetLoader.PathHandler {
    override fun handle(path: String): WebResourceResponse {
        val segments = path.trim('/').split('/')
        val chapterId = segments.getOrNull(0)?.let(Uri::decode).orEmpty()
        val index = segments.getOrNull(1)?.toIntOrNull()
        if (segments.size != 2 || chapterId.isBlank() || chapterId.length > 160 || index == null || index !in 0..10_000) {
            return failureResponse(404, "Not Found")
        }
        // The addresses expire: after every one of them fails, ask once for new
        // ones.
        return page(chapterId, index, refresh = false)
            ?: page(chapterId, index, refresh = true)
            ?: failureResponse(503, "Service Unavailable")
    }

    private fun page(chapterId: String, index: Int, refresh: Boolean): WebResourceResponse? {
        val args = JSONObject().put("chapterId", chapterId).put("index", index).put("refresh", refresh)
        val source = app.callEngineBlocking("manga.page", args).result ?: return null
        val file = source.optString("file")
        if (file.isNotBlank()) return readArchivedPage(file, source.optString("entry"))
        val headers = DownloadHeaders.parse(source.optJSONObject("headers"))
        val urls = source.optJSONArray("urls") ?: return null
        return (0 until urls.length()).firstNotNullOfOrNull { fetchImage(urls.optString(it), headers) }
    }
}

// Proxies MangaDex cover art with the User-Agent the edge requires. JS only
// passes the MangaDex cover URL encoded as URL-safe base64 without padding;
// any other host is rejected so this path cannot become an open proxy.
internal class MangaCoverHandler : WebViewAssetLoader.PathHandler {
    override fun handle(path: String): WebResourceResponse {
        val encoded = path.trim('/')
        if (encoded.isEmpty() || encoded.length > 1024) return failureResponse(404, "Not Found")
        val decoded = runCatching {
            String(Base64.decode(encoded, Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING), Charsets.UTF_8)
        }.getOrNull() ?: return failureResponse(404, "Not Found")
        val uri = runCatching { URI(decoded) }.getOrNull()
        if (uri == null || uri.scheme != "https" || uri.host != "uploads.mangadex.org") return failureResponse(404, "Not Found")
        return fetchImage(decoded, emptyMap()) ?: failureResponse(502, "Bad Gateway")
    }
}
