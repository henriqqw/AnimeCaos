package com.animecaos.mobile

import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadHelper
import androidx.media3.exoplayer.offline.DownloadManager
import androidx.media3.exoplayer.offline.DownloadService
import java.io.IOException
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.abs
import org.json.JSONArray
import org.json.JSONObject

// Bridges the Go download queue (records and status in the mobile SQLite
// store) with Media3 (download index, cache, foreground DownloadService and
// progress). Go owns what the user asked to download; this host owns signed
// stream resolution and the actual bytes on the device.
@UnstableApi
class DownloadCoordinator(private val app: AnimeCaosApplication) {
    private data class ReportState(val status: String, val progress: Double, val timeMs: Long)

    private val store = DownloadStore.get(app)
    private val main = Handler(Looper.getMainLooper())
    private val pumping = AtomicBoolean(false)
    private val lastReported = HashMap<String, ReportState>()
    private val pendingCancels = HashSet<String>()
    private var ready = false
    private var prepareError = ""
    private var polling = false
    private val claimRetry = Runnable { pump() }

    private val progressPoller = object : Runnable {
        override fun run() {
            polling = false
            var active = false
            for (download in store.downloadManager.currentDownloads) {
                if (isPollable(download.state)) active = true
                if (download.state == Download.STATE_DOWNLOADING) report(download, null)
            }
            if (active) {
                polling = true
                main.postDelayed(this, PROGRESS_POLL_MS)
            }
        }
    }

    private val managerListener = object : DownloadManager.Listener {
        override fun onDownloadChanged(downloadManager: DownloadManager, download: Download, finalException: Exception?) {
            report(download, finalException)
            updateProgressPolling()
            if (download.state == Download.STATE_COMPLETED || download.state == Download.STATE_FAILED) {
                pump()
            }
        }

        override fun onDownloadRemoved(downloadManager: DownloadManager, download: Download) {
            lastReported.remove(download.request.id)
            updateProgressPolling()
        }

        override fun onIdle(downloadManager: DownloadManager) {
            pump()
        }
    }

    init {
        store.downloadManager.addListener(managerListener)
        app.addEventListener { encoded -> onEngineEvent(encoded) }
    }

    // Called after the Go engine finishes Start so the native download index
    // can reconcile interrupted/completed records before claiming new work.
    fun onEngineReady() {
        if (Looper.myLooper() != Looper.getMainLooper()) {
            main.post { onEngineReady() }
            return
        }
        syncFromNative()
    }

    // The activity calls this from onStart so a download left queued by an
    // Android 12+ foreground-service launch restriction can start as soon as
    // the app is visible again.
    fun onAppForeground() {
        if (Looper.myLooper() != Looper.getMainLooper()) {
            main.post { onAppForeground() }
            return
        }
        updateProgressPolling()
        pump()
    }

    private fun onEngineEvent(encoded: String) {
        val envelope = runCatching { JSONObject(encoded) }.getOrNull() ?: return
        when (envelope.optString("name")) {
            "download.request" -> {
                // Asking again for an episode takes back its removal.
                val keys = envelope.optJSONObject("data")?.optJSONArray("keys") ?: JSONArray()
                for (index in 0 until keys.length()) pendingCancels.remove(keys.optString(index))
                pump()
            }
            "download.cancel" -> {
                val keys = envelope.optJSONObject("data")?.optJSONArray("keys") ?: JSONArray()
                for (index in 0 until keys.length()) {
                    val key = keys.optString(index)
                    // A cancel may race with stream resolution (download.plan)
                    // or DownloadHelper.prepare. Remember it while a pump is in
                    // flight so the prepared request is discarded instead of
                    // being added after the Go record was deleted.
                    if (pumping.get()) pendingCancels.add(key)
                    removeNative(key)
                }
            }
        }
    }

    private fun syncFromNative() {
        val items = ArrayList<JSONObject>()
        try {
            val cursor = store.downloadIndex.getDownloads()
            try {
                while (cursor.moveToNext()) {
                    val download = cursor.download
                    val mapped = mapDownload(download, null) ?: continue
                    items.add(
                        JSONObject()
                            .put("key", download.request.id)
                            .put("status", mapped.status)
                            .put("progress", mapped.progress)
                            .put("bytesDownloaded", mapped.bytesDownloaded)
                            .put("totalBytes", mapped.totalBytes)
                            .put("error", mapped.error),
                    )
                }
            } finally {
                runCatching { cursor.close() }
            }
        } catch (_: Throwable) {
            // An unreadable index behaves like an empty one: Go resets
            // interrupted records to queued and the host retries them.
        }
        val args = JSONObject().put("items", JSONArray(items))
        app.callEngineAsync("download.sync", args) {
            ready = true
            pumping.set(false)
            updateProgressPolling()
            pump()
        }
    }

    private fun pump() {
        if (Looper.myLooper() != Looper.getMainLooper()) {
            main.post { pump() }
            return
        }
        if (!ready || !pumping.compareAndSet(false, true)) return
        app.callEngineAsync("download.claim", JSONObject()) { outcome ->
            if (outcome.error != null) {
                // A passing failure must not strand the queue until the app
                // comes back to the foreground.
                pumping.set(false)
                main.removeCallbacks(claimRetry)
                main.postDelayed(claimRetry, CLAIM_RETRY_MS)
                return@callEngineAsync
            }
            outcome.result?.optInt("parallel")?.takeIf { it > 0 }?.let(store.downloadManager::setMaxParallelDownloads)
            val item = outcome.result?.optJSONObject("item")
            // The download service only covers what it already received. Asking the
            // sources for the next episode needs the network too.
            BackgroundWork.set(app, BackgroundWork.EPISODES, item != null || outcome.result?.optBoolean("waiting") == true)
            if (item == null) {
                pumping.set(false)
                pendingCancels.clear()
                return@callEngineAsync
            }
            val key = item.optString("key")
            if (pendingCancels.contains(key)) {
                abortPreparation(key)
                return@callEngineAsync
            }
            prepareDownload(item)
        }
    }

    private fun abortPreparation(key: String) {
        pendingCancels.remove(key)
        pumping.set(false)
        pump()
    }

    private fun isCancelled(key: String): Boolean = pendingCancels.contains(key)

    private fun prepareDownload(item: JSONObject) {
        val key = item.optString("key")
        val anime = item.optJSONObject("anime")
        val episode = item.optJSONObject("episode")
        val audio = item.optString("audio")
        if (key.isBlank() || anime == null || episode == null) {
            failPreparation(key, "registro de download inválido")
            return
        }
        prepareError = ""
        val args = JSONObject()
            .put("anime", anime)
            .put("episode", episode)
            .put("audio", audio)
        app.callEngineAsync("download.plan", args) { outcome ->
            if (isCancelled(key)) {
                abortPreparation(key)
                return@callEngineAsync
            }
            if (outcome.error != null) {
                val message = outcome.error.optString("message").ifBlank { "não foi possível preparar o download" }
                failPreparation(key, message)
                return@callEngineAsync
            }
            val sources = outcome.result?.optJSONArray("sources")
            if (sources == null || sources.length() == 0) {
                failPreparation(key, "nenhuma fonte de vídeo disponível para baixar")
                return@callEngineAsync
            }
            trySource(key, sources, 0)
        }
    }

    private fun trySource(key: String, sources: JSONArray, index: Int) {
        if (isCancelled(key)) {
            abortPreparation(key)
            return
        }
        if (index >= sources.length()) {
            failPreparation(key, prepareError.ifBlank { "não foi possível preparar o download" })
            return
        }
        val source = sources.optJSONObject(index)
        if (source == null) {
            trySource(key, sources, index + 1)
            return
        }
        val url = source.optString("url")
        if (!url.startsWith("https://") && !url.startsWith("http://")) {
            prepareError = "URL de vídeo inválida"
            trySource(key, sources, index + 1)
            return
        }
        val kind = source.optString("kind").lowercase()
        val headers = DownloadHeaders.parse(source.optJSONObject("headers"))
        val data = DownloadHeaders.encode(headers)
        val builder = MediaItem.Builder().setUri(url)
        if (kind == "hls") builder.setMimeType(MimeTypes.APPLICATION_M3U8)
        val mediaItem = builder.build()
        val upstream = DownloadStore.buildHttpDataSourceFactory(headers)
        val helper = try {
            DownloadHelper.Factory()
                .setDataSourceFactory(upstream)
                .create(mediaItem)
        } catch (error: Throwable) {
            prepareError = error.message.orEmpty().ifBlank { "fonte de vídeo inválida" }
            trySource(key, sources, index + 1)
            return
        }
        helper.prepare(object : DownloadHelper.Callback {
            override fun onPrepared(helper: DownloadHelper, isDownloaded: Boolean) {
                if (isCancelled(key)) {
                    runCatching { helper.release() }
                    abortPreparation(key)
                    return
                }
                val request = try {
                    helper.getDownloadRequest(key, data)
                } catch (error: Throwable) {
                    prepareError = error.message.orEmpty().ifBlank { "não foi possível criar o download" }
                    runCatching { helper.release() }
                    trySource(key, sources, index + 1)
                    return
                }
                try {
                    DownloadService.sendAddDownload(
                        app,
                        AnimeCaosDownloadService::class.java,
                        request,
                        true,
                    )
                } catch (_: IllegalStateException) {
                    // Android 12+ may reject a foreground-service launch from
                    // the background. Leave the episode queued in Go so the
                    // next foreground visit (or retry) prepares it again.
                    runCatching { helper.release() }
                    deferBlockedStart(key)
                    return
                } catch (error: Throwable) {
                    prepareError = error.message.orEmpty().ifBlank { "não foi possível iniciar o download" }
                    runCatching { helper.release() }
                    trySource(key, sources, index + 1)
                    return
                }
                runCatching { helper.release() }
                prepareError = ""
                pumping.set(false)
                updateProgressPolling()
                // Keep the Media3 queue one request ahead of the active
                // download so the foreground service does not go idle between
                // episodes of a season.
                pump()
            }

            override fun onPrepareError(helper: DownloadHelper, error: IOException) {
                runCatching { helper.release() }
                if (isCancelled(key)) {
                    abortPreparation(key)
                    return
                }
                prepareError = error.message.orEmpty().ifBlank { "a fonte não respondeu como esperado" }
                trySource(key, sources, index + 1)
            }
        })
    }

    private fun failPreparation(key: String, message: String) {
        pumping.set(false)
        val safeMessage = message.trim().take(320).ifBlank { "não foi possível baixar o episódio" }
        val args = JSONObject()
            .put("key", key)
            .put("status", "failed")
            .put("progress", 0.0)
            .put("bytesDownloaded", 0L)
            .put("totalBytes", 0L)
            .put("error", safeMessage)
        lastReported[key] = ReportState("failed", 0.0, SystemClock.elapsedRealtime())
        app.callEngineAsync("download.update", args) { pump() }
    }

    // Android refuses to start the service from the background. The episode goes
    // back to the queue and onAppForeground takes it up again.
    private fun deferBlockedStart(key: String) {
        lastReported.remove(key)
        pumping.set(false)
        BackgroundWork.set(app, BackgroundWork.EPISODES, false)
        val args = JSONObject()
            .put("key", key)
            .put("status", "queued")
            .put("progress", 0.0)
            .put("bytesDownloaded", 0L)
            .put("totalBytes", 0L)
            .put("error", "")
        app.callEngineAsync("download.update", args) { }
    }

    private fun isPollable(state: Int): Boolean =
        state == Download.STATE_QUEUED ||
            state == Download.STATE_DOWNLOADING ||
            state == Download.STATE_RESTARTING

    private fun updateProgressPolling() {
        if (Looper.myLooper() != Looper.getMainLooper()) {
            main.post { updateProgressPolling() }
            return
        }
        val active = store.downloadManager.currentDownloads.any { isPollable(it.state) }
        if (active) {
            if (!polling) {
                polling = true
                main.postDelayed(progressPoller, PROGRESS_POLL_MS)
            }
        } else if (polling) {
            polling = false
            main.removeCallbacks(progressPoller)
        }
    }

    private fun removeNative(key: String) {
        lastReported.remove(key)
        runCatching {
            DownloadService.sendRemoveDownload(
                app,
                AnimeCaosDownloadService::class.java,
                key,
                false,
            )
        }
        updateProgressPolling()
    }

    private fun report(download: Download, finalException: Exception?) {
        val key = download.request.id
        val mapped = mapDownload(download, finalException) ?: return
        val now = SystemClock.elapsedRealtime()
        val previous = lastReported[key]
        val terminal = mapped.status == "completed" || mapped.status == "failed"
        if (previous != null && previous.status == mapped.status) {
            if (terminal || (abs(previous.progress - mapped.progress) < 1.0 && now - previous.timeMs < 1000)) {
                return
            }
        }
        lastReported[key] = ReportState(mapped.status, mapped.progress, now)
        val args = JSONObject()
            .put("key", key)
            .put("status", mapped.status)
            .put("progress", mapped.progress)
            .put("bytesDownloaded", mapped.bytesDownloaded)
            .put("totalBytes", mapped.totalBytes)
            .put("error", mapped.error)
        app.callEngineAsync("download.update", args) { }
    }

    private data class MappedDownload(
        val status: String,
        val progress: Double,
        val bytesDownloaded: Long,
        val totalBytes: Long,
        val error: String,
    )

    private fun mapDownload(download: Download, finalException: Exception?): MappedDownload? {
        val bytes = download.bytesDownloaded.coerceAtLeast(0L)
        val total = download.contentLength.coerceAtLeast(0L)
        val progress = percentOf(download)
        return when (download.state) {
            Download.STATE_COMPLETED -> MappedDownload("completed", 100.0, bytes, total, "")
            Download.STATE_DOWNLOADING -> MappedDownload("downloading", progress, bytes, total, "")
            Download.STATE_FAILED -> MappedDownload(
                "failed",
                progress,
                bytes,
                total,
                cleanError(finalException?.message).ifBlank { "não foi possível baixar o episódio" },
            )
            Download.STATE_STOPPED -> {
                if (download.failureReason != Download.FAILURE_REASON_NONE) {
                    MappedDownload(
                        "failed",
                        progress,
                        bytes,
                        total,
                        "o download foi interrompido (motivo ${download.failureReason})",
                    )
                } else {
                    MappedDownload("starting", progress, bytes, total, "")
                }
            }
            Download.STATE_QUEUED, Download.STATE_RESTARTING -> MappedDownload("starting", progress, bytes, total, "")
            Download.STATE_REMOVING -> null
            else -> null
        }
    }

    private fun percentOf(download: Download): Double {
        val percent = download.percentDownloaded
        if (!percent.isNaN() && percent >= 0f) return percent.toDouble().coerceIn(0.0, 100.0)
        val total = download.contentLength
        if (total > 0) return (download.bytesDownloaded.toDouble() / total * 100.0).coerceIn(0.0, 100.0)
        return 0.0
    }

    private fun cleanError(message: String?): String =
        message.orEmpty().trim().take(320)

    private companion object {
        const val PROGRESS_POLL_MS = 1000L
        const val CLAIM_RETRY_MS = 5_000L
    }
}
