package com.animecaos.mobile

import android.app.Activity
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.TextUtils
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.datasource.HttpDataSource
import androidx.media3.datasource.TransferListener
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadHelper
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.ui.AspectRatioFrameLayout
import androidx.media3.ui.PlayerView
import java.io.IOException
import java.util.Locale
import kotlin.math.abs
import org.json.JSONArray
import org.json.JSONObject

// Native ExoPlayer/Media3 player. The WebView never receives stream URLs: Go
// emits player.open to the trusted host loop and this activity resolves and
// plays the sources, persists progress through history.save, and can request
// the next episode plan using the same Go resolver as the catalog.
@androidx.annotation.OptIn(UnstableApi::class)
class PlayerActivity : Activity(), Player.Listener {
    private enum class ErrorMode { NONE, RETRY_CURRENT, RETRY_NEXT }

    private data class PlaybackSource(
        val url: String,
        val kind: String,
        val headers: Map<String, String>,
        val audio: String,
        val source: String,
    )

    private data class PlaybackPlan(
        val session: String,
        val animeJson: String,
        val episodeJson: String,
        val nextEpisodeJson: String?,
        val audio: String,
        val autoplay: Boolean,
        val startPosition: Double,
        val offline: Boolean,
        val downloadKey: String?,
        val sources: List<PlaybackSource>,
    )

    private val handler = Handler(Looper.getMainLooper())
    private lateinit var player: ExoPlayer
    private lateinit var playerView: PlayerView
    private lateinit var titleText: TextView
    private lateinit var subtitleText: TextView
    private lateinit var loadingOverlay: View
    private lateinit var loadingText: TextView
    private lateinit var errorOverlay: View
    private lateinit var errorTitle: TextView
    private lateinit var errorMessage: TextView

    private var currentPlan: PlaybackPlan? = null
    private var sourceIndex = 0
    private var episodeEnded = false
    private var errorMode = ErrorMode.NONE
    private var lastPositionMs = 0L
    private var lastSavedSession: String? = null
    private var lastSavedPositionSec = -1.0
    private var lastSavedCompleted = false
    private var foreground = true

    private val progressSaver = object : Runnable {
        override fun run() {
            if (isFinishing || isDestroyed) return
            if (!episodeEnded && currentPlan != null && player.playbackState != Player.STATE_IDLE) {
                saveProgress(completed = false)
            }
            handler.postDelayed(this, PROGRESS_INTERVAL_MS)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        configureWindow()
        buildViews()
        val app = application as AnimeCaosApplication
        val encoded = app.activePlayerPlan
        app.activePlayerPlan = null
        val plan = encoded?.let { raw -> runCatching { parsePlan(JSONObject(raw)) }.getOrNull() }
        if (plan == null || !isPlayable(plan)) {
            finish()
            return
        }
        val audioAttributes = AudioAttributes.Builder()
            .setUsage(C.USAGE_MEDIA)
            .setContentType(C.AUDIO_CONTENT_TYPE_MOVIE)
            .build()
        player = ExoPlayer.Builder(this)
            .setAudioAttributes(audioAttributes, true)
            .setHandleAudioBecomingNoisy(true)
            .build()
        player.addListener(this)
        playerView.player = player
        startPlan(plan, (plan.startPosition * 1000).toLong().coerceAtLeast(0L), announceResume = plan.startPosition > 3.0)
    }

    override fun onResume() {
        super.onResume()
        foreground = true
        handler.removeCallbacks(progressSaver)
        handler.postDelayed(progressSaver, PROGRESS_INTERVAL_MS)
    }

    override fun onPause() {
        foreground = false
        handler.removeCallbacks(progressSaver)
        pausePlayback()
        if (!episodeEnded && currentPlan != null && ::player.isInitialized) {
            runCatching { saveProgress(completed = false) }
        }
        super.onPause()
    }

    override fun onStop() {
        foreground = false
        pausePlayback()
        if (!episodeEnded && currentPlan != null && ::player.isInitialized) {
            runCatching { saveProgress(completed = false) }
        }
        super.onStop()
    }

    // The player has no foreground media service or notification, so audio and
    // video must stop as soon as the activity leaves the foreground (Home,
    // screen lock, task switch). Returning keeps the player paused until the
    // user resumes it manually.
    private fun pausePlayback() {
        if (!::player.isInitialized) return
        runCatching {
            if (player.playWhenReady || player.isPlaying) player.pause()
        }
    }

    override fun onDestroy() {
        handler.removeCallbacksAndMessages(null)
        if (!episodeEnded && currentPlan != null && ::player.isInitialized) {
            runCatching { saveProgress(completed = false) }
        }
        if (::playerView.isInitialized) runCatching { playerView.player = null }
        if (::player.isInitialized) runCatching { player.release() }
        super.onDestroy()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) hideSystemBars()
    }

    override fun onPlaybackStateChanged(playbackState: Int) {
        when (playbackState) {
            Player.STATE_READY -> {
                hideLoading()
                if (errorMode == ErrorMode.RETRY_CURRENT) hideError()
            }
            Player.STATE_ENDED -> handleEnded()
            else -> Unit
        }
    }

    override fun onIsPlayingChanged(isPlaying: Boolean) {
        if (isPlaying) {
            hideLoading()
            hideError()
        }
    }

    override fun onPlayerError(error: PlaybackException) {
        val plan = currentPlan
        val position = runCatching { player.currentPosition }.getOrDefault(lastPositionMs).coerceAtLeast(0L)
        if (position > 0) lastPositionMs = position
        if (plan != null && sourceIndex + 1 < plan.sources.size) {
            sourceIndex++
            updateTitle(plan)
            Toast.makeText(this, "Fonte indisponível. Tentando outra…", Toast.LENGTH_SHORT).show()
            handler.post { playCurrentSource(lastPositionMs) }
            return
        }
        hideLoading()
        showPlaybackFailure(error)
    }

    private fun configureWindow() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes = window.attributes.apply {
                layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
            }
        }
        hideSystemBars()
    }

    private fun hideSystemBars() {
        val controller = WindowInsetsControllerCompat(window, window.decorView)
        controller.hide(WindowInsetsCompat.Type.systemBars())
        controller.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
    }

    private fun buildViews() {
        val root = FrameLayout(this).apply { setBackgroundColor(Color.BLACK) }
        playerView = PlayerView(this).apply {
            layoutParams = FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
            useController = true
            setShowBuffering(PlayerView.SHOW_BUFFERING_ALWAYS)
            setControllerShowTimeoutMs(3500)
            setControllerHideOnTouch(true)
            resizeMode = AspectRatioFrameLayout.RESIZE_MODE_FIT
            setKeepContentOnPlayerReset(false)
            setBackgroundColor(Color.BLACK)
        }
        root.addView(playerView)

        val titlePanel = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            background = GradientDrawable().apply {
                setColor(Color.argb(150, 0, 0, 0))
                cornerRadius = dp(8).toFloat()
            }
            setPadding(dp(12), dp(6), dp(12), dp(6))
            isClickable = false
            isFocusable = false
        }
        titleText = TextView(this).apply {
            setTextColor(Color.WHITE)
            textSize = 14f
            setTypeface(typeface, Typeface.BOLD)
            maxLines = 1
            ellipsize = TextUtils.TruncateAt.END
        }
        subtitleText = TextView(this).apply {
            setTextColor(Color.argb(220, 255, 255, 255))
            textSize = 12f
            maxLines = 1
            ellipsize = TextUtils.TruncateAt.END
        }
        titlePanel.addView(titleText)
        titlePanel.addView(subtitleText)
        val titleParams = FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT,
            ViewGroup.LayoutParams.WRAP_CONTENT,
            Gravity.TOP or Gravity.START,
        ).apply { setMargins(dp(14), dp(12), dp(48), 0) }
        root.addView(titlePanel, titleParams)

        loadingText = TextView(this).apply {
            setTextColor(Color.WHITE)
            textSize = 14f
            gravity = Gravity.CENTER
            setPadding(0, dp(10), 0, 0)
        }
        val loadingPanel = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(24), dp(24), dp(24), dp(24))
            isClickable = true
            isFocusable = true
            addView(ProgressBar(this@PlayerActivity), LinearLayout.LayoutParams(dp(40), dp(40)))
            addView(loadingText, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        }
        loadingOverlay = FrameLayout(this).apply {
            setBackgroundColor(Color.argb(110, 0, 0, 0))
            addView(loadingPanel, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
            visibility = View.GONE
        }
        root.addView(loadingOverlay, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))

        errorTitle = TextView(this).apply {
            setTextColor(Color.WHITE)
            textSize = 19f
            setTypeface(typeface, Typeface.BOLD)
            gravity = Gravity.CENTER
        }
        errorMessage = TextView(this).apply {
            setTextColor(Color.rgb(210, 210, 210))
            textSize = 14f
            gravity = Gravity.CENTER
            setPadding(0, dp(10), 0, dp(18))
        }
        val retry = Button(this).apply {
            text = "Tentar novamente"
            setOnClickListener { onRetryClicked() }
        }
        val close = Button(this).apply {
            text = "Fechar"
            setOnClickListener { finish() }
        }
        val errorPanel = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(28), dp(24), dp(28), dp(24))
            addView(errorTitle, LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT))
            addView(errorMessage, LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT))
            addView(retry, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
            addView(close, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        }
        errorOverlay = FrameLayout(this).apply {
            setBackgroundColor(Color.argb(220, 0, 0, 0))
            isClickable = true
            isFocusable = true
            addView(errorPanel, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.CENTER))
            visibility = View.GONE
        }
        root.addView(errorOverlay, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        setContentView(root)
    }

    private fun startPlan(plan: PlaybackPlan, startPositionMs: Long, announceResume: Boolean) {
        currentPlan = plan
        sourceIndex = 0
        episodeEnded = false
        errorMode = ErrorMode.NONE
        lastPositionMs = startPositionMs.coerceAtLeast(0L)
        lastSavedSession = null
        lastSavedPositionSec = -1.0
        lastSavedCompleted = false
        updateTitle(plan)
        hideError()
        hideLoading()
        playCurrentSource(lastPositionMs)
        if (announceResume) {
            Toast.makeText(this, "Retomando de ${formatTime(lastPositionMs)}", Toast.LENGTH_SHORT).show()
        }
    }

    private fun playCurrentSource(positionMs: Long) {
        val plan = currentPlan ?: return
        if (plan.offline) {
            playOfflineSource(plan, positionMs)
            return
        }
        val source = plan.sources.getOrNull(sourceIndex) ?: run {
            showPlaybackFailure(null)
            return
        }
        val headers = LinkedHashMap(source.headers)
        val userAgentEntry = headers.entries.firstOrNull { it.key.equals("User-Agent", ignoreCase = true) }
        val userAgent = userAgentEntry?.value?.takeIf { it.isNotBlank() } ?: DEFAULT_USER_AGENT
        headers.keys.removeAll { it.equals("User-Agent", ignoreCase = true) }
        val dataSourceFactory = DefaultHttpDataSource.Factory()
            .setUserAgent(userAgent)
            .setDefaultRequestProperties(headers)
            .setConnectTimeoutMs(15_000)
            .setReadTimeoutMs(20_000)
            .setAllowCrossProtocolRedirects(true)
        val itemBuilder = MediaItem.Builder().setUri(source.url)
        if (source.kind == "hls") itemBuilder.setMimeType(MimeTypes.APPLICATION_M3U8)
        val mediaSource = DefaultMediaSourceFactory(dataSourceFactory).createMediaSource(itemBuilder.build())
        player.setMediaSource(mediaSource, positionMs.coerceAtLeast(0L))
        player.prepare()
        player.playWhenReady = foreground
    }

    private fun isPlayable(plan: PlaybackPlan): Boolean =
        if (plan.offline) !plan.downloadKey.isNullOrBlank() else plan.sources.isNotEmpty()

    // Plays a completed Media3 download from the local cache. The upstream
    // source always fails so playback can never silently fall back to the
    // network; a missing cache span surfaces as a normal playback error.
    private fun playOfflineSource(plan: PlaybackPlan, positionMs: Long) {
        val key = plan.downloadKey
        if (key.isNullOrBlank()) {
            showPlaybackFailure(null)
            return
        }
        val store = DownloadStore.get(this)
        val download = runCatching { store.downloadIndex.getDownload(key) }.getOrNull()
        if (download == null || download.state != Download.STATE_COMPLETED) {
            showError(
                "Episódio não está disponível offline.",
                "O arquivo baixado não foi encontrado no aparelho. Baixe o episódio novamente para assistir sem internet.",
                ErrorMode.RETRY_CURRENT,
            )
            return
        }
        val cacheFactory = CacheDataSource.Factory()
            .setCache(store.cache)
            .setCacheWriteDataSinkFactory(null)
            .setUpstreamDataSourceFactory { OfflineOnlyDataSource() }
        val mediaSource = runCatching {
            DownloadHelper.createMediaSource(download.request, cacheFactory)
        }.getOrNull()
        if (mediaSource == null) {
            showPlaybackFailure(null)
            return
        }
        player.setMediaSource(mediaSource, positionMs.coerceAtLeast(0L))
        player.prepare()
        player.playWhenReady = foreground
    }

    private fun handleEnded() {
        if (episodeEnded) return
        episodeEnded = true
        val durationMs = player.duration.takeIf { it != C.TIME_UNSET && it > 0 } ?: lastPositionMs
        lastPositionMs = durationMs.coerceAtLeast(0L)
        saveProgress(completed = true)
        val plan = currentPlan ?: return
        if (plan.autoplay && plan.nextEpisodeJson != null) {
            showLoading("Carregando próximo episódio…")
            requestNextPlan()
        } else {
            Toast.makeText(this, "Episódio concluído", Toast.LENGTH_SHORT).show()
        }
    }

    private fun requestNextPlan() {
        val plan = currentPlan ?: return
        val next = plan.nextEpisodeJson ?: return
        requestPlan(
            animeJson = plan.animeJson,
            episodeJson = next,
            audio = plan.audio,
            resume = false,
            isNext = true,
            startOverrideMs = null,
        )
    }

    private fun requestPlan(
        animeJson: String,
        episodeJson: String,
        audio: String,
        resume: Boolean,
        isNext: Boolean,
        startOverrideMs: Long?,
    ) {
        val app = application as AnimeCaosApplication
        val args = runCatching {
            JSONObject()
                .put("anime", JSONObject(animeJson))
                .put("episode", JSONObject(episodeJson))
                .put("audio", audio)
                .put("resume", resume)
        }.getOrNull() ?: return
        app.callEngineAsync("player.plan", args) { outcome ->
            if (isFinishing || isDestroyed) return@callEngineAsync
            val failureTitle = if (isNext) "Não foi possível carregar o próximo episódio." else "Não foi possível reproduzir este episódio."
            val mode = if (isNext) ErrorMode.RETRY_NEXT else ErrorMode.RETRY_CURRENT
            val error = outcome.error
            val result = outcome.result
            if (error != null || result == null) {
                hideLoading()
                val message = error?.optString("message").orEmpty().ifBlank { "Tente novamente em instantes." }
                showError(failureTitle, message, mode)
                return@callEngineAsync
            }
            val nextPlan = runCatching { parsePlan(result) }.getOrNull()
            if (nextPlan == null || !isPlayable(nextPlan)) {
                hideLoading()
                showError(failureTitle, "Nenhuma fonte de vídeo disponível para este episódio.", mode)
                return@callEngineAsync
            }
            hideLoading()
            val startMs = startOverrideMs ?: (nextPlan.startPosition * 1000).toLong().coerceAtLeast(0L)
            startPlan(nextPlan, startMs, announceResume = !isNext && startOverrideMs == null && nextPlan.startPosition > 3.0)
        }
    }

    private fun onRetryClicked() {
        val plan = currentPlan ?: return
        val mode = errorMode
        hideError()
        when (mode) {
            ErrorMode.RETRY_NEXT -> {
                showLoading("Carregando próximo episódio…")
                requestNextPlan()
            }
            ErrorMode.RETRY_CURRENT -> {
                showLoading("Tentando novamente…")
                val current = runCatching { player.currentPosition }.getOrDefault(lastPositionMs).coerceAtLeast(0L)
                val startAt = if (episodeEnded) 0L else maxOf(lastPositionMs, current)
                episodeEnded = false
                requestPlan(
                    animeJson = plan.animeJson,
                    episodeJson = plan.episodeJson,
                    audio = plan.audio,
                    resume = false,
                    isNext = false,
                    startOverrideMs = startAt,
                )
            }
            ErrorMode.NONE -> Unit
        }
    }

    private fun showPlaybackFailure(error: PlaybackException?) {
        if (currentPlan?.offline == true) {
            showError(
                "Não foi possível reproduzir o episódio baixado.",
                "O arquivo local está incompleto ou foi removido. Baixe o episódio novamente para assistir sem internet.",
                ErrorMode.RETRY_CURRENT,
            )
            return
        }
        var status: Int? = null
        var cursor: Throwable? = error
        while (cursor != null) {
            if (cursor is HttpDataSource.InvalidResponseCodeException) {
                status = cursor.responseCode
                break
            }
            cursor = cursor.cause
        }
        val detail = when {
            status != null -> "A fonte de vídeo recusou a conexão (HTTP $status)."
            error?.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT -> "A conexão com a fonte de vídeo expirou."
            error?.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED -> "Não foi possível conectar à fonte de vídeo."
            else -> "A fonte de vídeo não respondeu como esperado."
        }
        showError("Não foi possível reproduzir este episódio.", detail, ErrorMode.RETRY_CURRENT)
    }

    private fun saveProgress(completed: Boolean) {
        val plan = currentPlan ?: return
        if (!::player.isInitialized) return
        val durationMs = player.duration.takeIf { it != C.TIME_UNSET && it > 0 } ?: 0L
        val rawPositionMs = when {
            completed && durationMs > 0 -> durationMs
            completed -> lastPositionMs
            else -> player.currentPosition.coerceAtLeast(0L)
        }
        if (!completed && rawPositionMs <= 0L && durationMs <= 0L) return
        val durationSec = durationMs / 1000.0
        var positionSec = rawPositionMs / 1000.0
        if (durationSec > 0 && positionSec > durationSec) positionSec = durationSec
        if (lastSavedSession == plan.session && lastSavedCompleted == completed && !completed && abs(lastSavedPositionSec - positionSec) < 0.5) {
            return
        }
        lastSavedSession = plan.session
        lastSavedPositionSec = positionSec
        lastSavedCompleted = completed
        val args = runCatching {
            JSONObject()
                .put("anime", JSONObject(plan.animeJson))
                .put("episode", JSONObject(plan.episodeJson))
                .put("position", positionSec)
                .put("duration", durationSec)
                .put("completed", completed)
        }.getOrNull() ?: return
        val app = application as AnimeCaosApplication
        app.callEngineAsync("history.save", args) { outcome ->
            if (outcome.error != null) return@callEngineAsync
            val episodeId = runCatching { JSONObject(plan.episodeJson).optString("id") }.getOrDefault("")
            app.publishHostEvent(
                "history.changed",
                JSONObject().put("episodeId", episodeId).put("completed", completed),
            )
        }
    }

    private fun updateTitle(plan: PlaybackPlan) {
        val anime = runCatching { JSONObject(plan.animeJson) }.getOrNull()
        val episode = runCatching { JSONObject(plan.episodeJson) }.getOrNull()
        val animeTitle = anime?.optString("title").orEmpty().ifBlank { "AnimeCaos" }
        val number = episode?.optDouble("number", 0.0)?.takeIf { !it.isNaN() } ?: 0.0
        val episodeTitle = episode?.optString("title").orEmpty()
        val label = if (number > 0) "EP ${formatNumber(number)}" else "Episódio"
        val currentSource = plan.sources.getOrNull(sourceIndex)
        val audio = audioLabel(currentSource?.audio?.takeIf { it.isNotBlank() } ?: plan.audio)
        subtitleText.text = listOfNotNull(
            audio.takeIf { it.isNotBlank() },
            episodeTitle.takeIf { it.isNotBlank() && !it.equals(animeTitle, ignoreCase = true) },
        ).joinToString(" · ").ifBlank { " " }
        titleText.text = "$animeTitle · $label"
    }

    private fun audioLabel(audio: String): String = when {
        audio.contains("dub", ignoreCase = true) -> "Dublado"
        audio.contains("leg", ignoreCase = true) -> "Legendado"
        else -> ""
    }

    private fun showLoading(message: String) {
        loadingText.text = message
        loadingOverlay.visibility = View.VISIBLE
    }

    private fun hideLoading() {
        if (::loadingOverlay.isInitialized) loadingOverlay.visibility = View.GONE
    }

    private fun showError(title: String, message: String, mode: ErrorMode) {
        errorMode = mode
        errorTitle.text = title
        errorMessage.text = message
        errorOverlay.visibility = View.VISIBLE
    }

    private fun hideError() {
        if (::errorOverlay.isInitialized) errorOverlay.visibility = View.GONE
        errorMode = ErrorMode.NONE
    }

    private fun parsePlan(obj: JSONObject): PlaybackPlan {
        val anime = obj.optJSONObject("anime") ?: throw IllegalArgumentException("plano sem anime")
        val episode = obj.optJSONObject("episode") ?: throw IllegalArgumentException("plano sem episódio")
        val next = obj.optJSONObject("nextEpisode")
        val array = obj.optJSONArray("sources") ?: JSONArray()
        val sources = ArrayList<PlaybackSource>()
        for (index in 0 until array.length()) {
            val item = array.optJSONObject(index) ?: continue
            val url = item.optString("url")
            if (!url.startsWith("https://") && !url.startsWith("http://")) continue
            val headers = LinkedHashMap<String, String>()
            item.optJSONObject("headers")?.let { values ->
                values.keys().forEach { name ->
                    val value = values.optString(name)
                    if (value.isNotBlank()) headers[name] = value
                }
            }
            val kind = if (item.optString("kind").equals("hls", ignoreCase = true)) "hls" else "file"
            sources.add(PlaybackSource(url, kind, headers, item.optString("audio"), item.optString("source")))
        }
        val start = obj.optDouble("startPosition", 0.0).let { if (it.isNaN() || it.isInfinite()) 0.0 else it }
        val downloadKey = obj.optString("downloadKey").takeIf { it.isNotBlank() }
        return PlaybackPlan(
            session = obj.optString("session"),
            animeJson = anime.toString(),
            episodeJson = episode.toString(),
            nextEpisodeJson = next?.toString(),
            audio = obj.optString("audio"),
            autoplay = obj.optBoolean("autoplay", false),
            startPosition = start,
            offline = obj.optBoolean("offline", false) && downloadKey != null,
            downloadKey = downloadKey,
            sources = sources,
        )
    }

    private class OfflineOnlyDataSource : DataSource {
        override fun addTransferListener(transferListener: TransferListener) = Unit

        override fun open(dataSpec: DataSpec): Long = throw IOException(OFFLINE_MESSAGE)

        override fun read(buffer: ByteArray, offset: Int, length: Int): Int = throw IOException(OFFLINE_MESSAGE)

        override fun getUri(): Uri? = null

        override fun close() = Unit
    }

    private fun formatNumber(value: Double): String =
        if (value == Math.floor(value) && !value.isInfinite()) value.toLong().toString() else String.format(Locale.US, "%.1f", value)

    private fun formatTime(milliseconds: Long): String {
        val totalSeconds = (milliseconds / 1000).coerceAtLeast(0)
        val hours = totalSeconds / 3600
        val minutes = (totalSeconds % 3600) / 60
        val seconds = totalSeconds % 60
        return if (hours > 0) String.format(Locale.US, "%d:%02d:%02d", hours, minutes, seconds)
        else String.format(Locale.US, "%d:%02d", minutes, seconds)
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    private companion object {
        const val PROGRESS_INTERVAL_MS = 10_000L
        const val DEFAULT_USER_AGENT = "Mozilla/5.0 (Linux; Android 14) AnimeCaos/3.3"
        const val OFFLINE_MESSAGE = "Sem internet: o episódio baixado não está completo no aparelho."
    }
}
