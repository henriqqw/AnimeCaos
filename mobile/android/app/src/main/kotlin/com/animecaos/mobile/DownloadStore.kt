package com.animecaos.mobile

import android.content.Context
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.UnstableApi
import androidx.media3.database.StandaloneDatabaseProvider
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.datasource.cache.Cache
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.datasource.cache.NoOpCacheEvictor
import androidx.media3.datasource.cache.SimpleCache
import androidx.media3.exoplayer.hls.offline.HlsDownloader
import androidx.media3.exoplayer.offline.DefaultDownloadIndex
import androidx.media3.exoplayer.offline.DownloadManager
import androidx.media3.exoplayer.offline.DownloadRequest
import androidx.media3.exoplayer.offline.Downloader
import androidx.media3.exoplayer.offline.DownloaderFactory
import androidx.media3.exoplayer.offline.ProgressiveDownloader
import java.io.File
import java.util.concurrent.Executor
import java.util.concurrent.Executors
import org.json.JSONObject

// Owns the single Media3 cache, download index and DownloadManager shared by
// the trusted download service, the coordinator and the offline player. The
// cache is never evicted automatically: an episode stays available offline
// until the user removes its download.
@UnstableApi
class DownloadStore private constructor(context: Context) {
    private val appContext = context.applicationContext
    private val databaseProvider = StandaloneDatabaseProvider(appContext)
    val cache: Cache = SimpleCache(
        File(appContext.filesDir, "downloads/cache"),
        NoOpCacheEvictor(),
        databaseProvider,
    )
    val downloadIndex = DefaultDownloadIndex(databaseProvider)
    private val downloaderExecutor = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-downloader").apply { isDaemon = true }
    }
    val downloadManager = DownloadManager(
        appContext,
        downloadIndex,
        AnimeDownloaderFactory(cache, downloaderExecutor),
    )

    init {
        downloadManager.setMaxParallelDownloads(1)
        downloadManager.setMinRetryCount(3)
        // DownloadManager used directly starts paused; the coordinator owns the
        // queue and keeps this unpaused while the app process is alive.
        downloadManager.resumeDownloads()
    }

    companion object {
        private const val DEFAULT_USER_AGENT = "Mozilla/5.0 (Linux; Android 14) AnimeCaos/3.3"

        @Volatile
        private var instance: DownloadStore? = null

        fun get(context: Context): DownloadStore =
            instance ?: synchronized(this) {
                instance ?: DownloadStore(context.applicationContext).also { instance = it }
            }

        fun buildHttpDataSourceFactory(headers: Map<String, String>): DefaultHttpDataSource.Factory {
            val cleaned = LinkedHashMap<String, String>()
            for ((name, value) in headers) {
                if (name.isNotBlank() && value.isNotBlank()) cleaned[name] = value
            }
            val userAgent = cleaned.entries
                .firstOrNull { it.key.equals("User-Agent", ignoreCase = true) }
                ?.value
                ?.takeIf { it.isNotBlank() }
                ?: DEFAULT_USER_AGENT
            cleaned.keys.removeAll { it.equals("User-Agent", ignoreCase = true) }
            return DefaultHttpDataSource.Factory()
                .setUserAgent(userAgent)
                .setDefaultRequestProperties(cleaned)
                .setConnectTimeoutMs(15_000)
                .setReadTimeoutMs(30_000)
                .setAllowCrossProtocolRedirects(true)
        }

        // Request headers travel in DownloadRequest.data, not in cache keys:
        // Media3 reconstructs the source from the request and the custom
        // downloader reads the headers back for every segment request.
        fun encodeDownloadData(headers: Map<String, String>): ByteArray {
            val encoded = JSONObject()
            val values = JSONObject()
            for ((name, value) in headers) {
                if (name.isNotBlank() && value.isNotBlank()) values.put(name, value)
            }
            encoded.put("headers", values)
            return encoded.toString().toByteArray(Charsets.UTF_8)
        }

        fun parseDownloadHeaders(data: ByteArray?): Map<String, String> {
            if (data == null || data.isEmpty()) return emptyMap()
            val encoded = runCatching { JSONObject(String(data, Charsets.UTF_8)) }.getOrNull() ?: return emptyMap()
            val values = encoded.optJSONObject("headers") ?: return emptyMap()
            val headers = LinkedHashMap<String, String>()
            values.keys().forEach { name ->
                val value = values.optString(name)
                if (name.isNotBlank() && value.isNotBlank()) headers[name] = value
            }
            return headers
        }

        fun parseHeaders(values: JSONObject?): Map<String, String> {
            if (values == null) return emptyMap()
            val headers = LinkedHashMap<String, String>()
            values.keys().forEach { name ->
                val value = values.optString(name)
                if (name.isNotBlank() && value.isNotBlank()) headers[name] = value
            }
            return headers
        }
    }
}

@UnstableApi
private class AnimeDownloaderFactory(
    private val cache: Cache,
    private val executor: Executor,
) : DownloaderFactory {
    override fun createDownloader(request: DownloadRequest): Downloader {
        val upstream: DataSource.Factory = DownloadStore.buildHttpDataSourceFactory(
            DownloadStore.parseDownloadHeaders(request.data),
        )
        val cacheFactory = CacheDataSource.Factory()
            .setCache(cache)
            .setUpstreamDataSourceFactory(upstream)
        val mediaItem = request.toMediaItem()
        val isHls = request.mimeType == MimeTypes.APPLICATION_M3U8 ||
            mediaItem.localConfiguration?.mimeType == MimeTypes.APPLICATION_M3U8
        return if (isHls) {
            HlsDownloader.Factory(cacheFactory)
                .setExecutor(executor)
                .create(mediaItem)
        } else {
            ProgressiveDownloader(mediaItem, cacheFactory, executor)
        }
    }
}
