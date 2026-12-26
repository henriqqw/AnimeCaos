package com.animecaos.mobile

import android.app.Activity
import android.app.AlertDialog
import android.app.PictureInPictureParams
import android.content.pm.PackageManager
import android.content.res.Configuration
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.Rational
import android.view.WindowManager
import android.widget.Toast
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.ForwardingPlayer
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.Tracks
import androidx.media3.common.VideoSize
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.HttpDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.session.MediaSession
import java.lang.ref.WeakReference
import org.json.JSONObject

// Native Media3 player. The WebView never receives stream URLs: Go emits
// player.open to the trusted host loop, and this activity plays the sources,
// saves progress through history.save and asks Go for the plan of the next or
// previous episode.
@androidx.annotation.OptIn(UnstableApi::class)
class PlayerActivity : Activity(), Player.Listener, PlayerScreen.Actions {
    /** What "Tentar novamente" should load. */
    private data class PlanRequest(val episode: JSONObject, val audio: String, val startMs: Long?)

    private val app get() = application as AnimeCaosApplication
    private val handler = Handler(Looper.getMainLooper())
    private val progress = ProgressLog()
    private lateinit var player: ExoPlayer
    private lateinit var screen: PlayerScreen
    private lateinit var session: MediaSession
    private var plan: PlaybackPlan? = null
    private var sourceIndex = 0
    private var lastPositionMs = 0L
    private var ended = false
    // Whether this plan already played: a failure after that usually means that
    // its signed addresses expired, and a new plan solves it.
    private var played = false
    private var retry: PlanRequest? = null
    // Drops the answer of a request that another one replaced.
    private var requestNumber = 0
    private var skips: List<SkipRange> = emptyList()
    private var skipsRequested = false
    private var currentSkip: SkipRange? = null
    private var released = false
    private var resumed = false
    private var started = false

    private val ticker = object : Runnable {
        private var ticks = 0

        override fun run() {
            updateSkip()
            if (++ticks % TICKS_PER_SAVE == 0) saveProgress()
            handler.postDelayed(this, TICK_MS)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val first = PlaybackPlan.parse(app.activePlayerPlan)
        app.activePlayerPlan = null
        if (first == null || !first.playable) {
            finish()
            return
        }
        closeCurrent()
        current = WeakReference(this)
        configureWindow()
        screen = PlayerScreen(this, this)
        screen.allowPictureInPicture(canFloat)
        setContentView(screen)
        player = ExoPlayer.Builder(this)
            .setAudioAttributes(
                AudioAttributes.Builder().setUsage(C.USAGE_MEDIA).setContentType(C.AUDIO_CONTENT_TYPE_MOVIE).build(),
                true,
            )
            .setHandleAudioBecomingNoisy(true)
            .setSeekBackIncrementMs(PlayerScreen.SEEK_SECONDS * 1000L)
            .setSeekForwardIncrementMs(PlayerScreen.SEEK_SECONDS * 1000L)
            .build()
        player.addListener(this)
        val controls = EpisodeControls(player)
        screen.video.player = controls
        // Gives the headset and the floating window their play and episode buttons.
        session = MediaSession.Builder(this, controls).build()
        play(first, first.startPositionMs)
        if (first.startPositionMs > 3_000) toast("Retomando de ${formatTime(first.startPositionMs)}")
    }

    override fun onStart() {
        super.onStart()
        started = true
    }

    override fun onResume() {
        super.onResume()
        resumed = true
        handler.removeCallbacks(ticker)
        handler.postDelayed(ticker, TICK_MS)
    }

    // The floating window keeps the activity paused and playing. In any other
    // case nothing shows the video, and there is no background service: it stops
    // here and waits for the user to press play again.
    override fun onPause() {
        resumed = false
        if (!isInPictureInPictureMode) suspendPlayback()
        super.onPause()
    }

    override fun onStop() {
        started = false
        suspendPlayback()
        super.onStop()
    }

    override fun onDestroy() {
        releasePlayback()
        if (current?.get() === this) current = null
        super.onDestroy()
    }

    // Safe to call twice: another episode releases the floating player before
    // Android destroys its activity.
    private fun releasePlayback() {
        if (released) return
        suspendPlayback()
        released = true
        requestNumber++
        handler.removeCallbacksAndMessages(null)
        if (::session.isInitialized) session.release()
        if (::screen.isInitialized) screen.video.player = null
        if (::player.isInitialized) player.release()
    }

    private fun suspendPlayback() {
        handler.removeCallbacks(ticker)
        if (released || !::player.isInitialized) return
        player.pause()
        saveProgress()
    }

    override fun onUserLeaveHint() {
        super.onUserLeaveHint()
        if (::player.isInitialized && player.isPlaying) enterFloatingWindow()
    }

    override fun onPictureInPictureModeChanged(floating: Boolean, newConfig: Configuration) {
        super.onPictureInPictureModeChanged(floating, newConfig)
        if (released || !::screen.isInitialized) return
        screen.setCompact(floating)
        // Leaving the window while stopped means that the user closed it.
        if (!floating && !started) finish()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) hideSystemBars()
    }

    // region Media3 events

    override fun onPlaybackStateChanged(state: Int) {
        updateKeepScreenOn()
        when (state) {
            Player.STATE_READY -> {
                played = true
                requestSkips()
            }
            Player.STATE_ENDED -> onEpisodeEnded()
            else -> Unit
        }
    }

    override fun onPlayWhenReadyChanged(playWhenReady: Boolean, reason: Int) = updateKeepScreenOn()

    override fun onTracksChanged(tracks: Tracks) = updateChoices()

    override fun onVideoSizeChanged(size: VideoSize) {
        if (canFloat && size.width > 0 && size.height > 0) runCatching { setPictureInPictureParams(floatingParams()) }
    }

    override fun onPlayerError(error: PlaybackException) {
        val plan = plan ?: return
        lastPositionMs = maxOf(lastPositionMs, player.currentPosition)
        when {
            played && !plan.offline -> {
                played = false
                request(PlanRequest(plan.episode, plan.audio, lastPositionMs), "Reconectando…")
            }
            sourceIndex + 1 < plan.sources.size -> {
                toast("Fonte indisponível. Tentando outra…")
                playSource(sourceIndex + 1, lastPositionMs)
            }
            else -> fail("Não foi possível reproduzir este episódio.", failureDetail(plan, error), PlanRequest(plan.episode, plan.audio, lastPositionMs))
        }
    }

    // endregion

    // region Playback

    private fun play(next: PlaybackPlan, startMs: Long) {
        plan = next
        ended = false
        played = false
        retry = null
        skips = emptyList()
        skipsRequested = false
        currentSkip = null
        progress.reset()
        screen.hideError()
        screen.showLoading(null)
        screen.showSkip(null)
        lastPositionMs = startMs.coerceAtLeast(0)
        playSource(0, lastPositionMs)
    }

    private fun playSource(index: Int, positionMs: Long) {
        val plan = plan ?: return
        sourceIndex = index
        screen.showTitle(plan.animeTitle, plan.subtitle(index))
        updateChoices()
        val media = if (plan.downloadKey != null) {
            PlayerSources.offline(DownloadStore.get(this), plan.downloadKey)
        } else {
            PlayerSources.online(plan.sources[index])
        }
        if (media == null) {
            fail(
                "Episódio não está disponível offline.",
                "O arquivo baixado não foi encontrado no aparelho. Baixe o episódio novamente para assistir sem internet.",
                PlanRequest(plan.episode, plan.audio, positionMs),
            )
            return
        }
        player.setMediaSource(media, positionMs)
        player.prepare()
        player.playWhenReady = resumed || isInPictureInPictureMode || !started
    }

    private fun onEpisodeEnded() {
        if (ended) return
        ended = true
        screen.showSkip(null)
        saveProgress(completed = true)
        val plan = plan ?: return
        if (plan.autoplay && plan.nextEpisode != null) {
            openEpisode(plan.nextEpisode, "Carregando próximo episódio…")
        } else {
            toast("Episódio concluído")
        }
    }

    private fun openEpisode(episode: JSONObject?, message: String) {
        val plan = plan ?: return
        if (episode == null) return
        saveProgress()
        player.pause()
        request(PlanRequest(episode, plan.audio, startMs = null), message)
    }

    private fun request(request: PlanRequest, message: String) {
        val anime = plan?.anime ?: return
        val number = ++requestNumber
        screen.hideError()
        screen.showLoading(message)
        val args = JSONObject()
            .put("anime", anime)
            .put("episode", request.episode)
            .put("audio", request.audio)
            .put("resume", request.startMs == null)
        app.callEngineAsync("player.plan", args) { outcome ->
            if (isFinishing || isDestroyed || number != requestNumber) return@callEngineAsync
            val next = outcome.result?.let(PlaybackPlan::parse)?.takeIf { it.playable }
            if (next == null) {
                val detail = outcome.error?.optString("message").orEmpty()
                    .ifBlank { "Nenhuma fonte de vídeo disponível para este episódio." }
                fail("Não foi possível carregar o episódio.", detail, request)
            } else {
                play(next, request.startMs ?: next.startPositionMs)
            }
        }
    }

    private fun fail(title: String, detail: String, retry: PlanRequest) {
        this.retry = retry
        screen.showError(title, detail)
    }

    private fun failureDetail(plan: PlaybackPlan, error: PlaybackException): String {
        if (plan.offline) {
            return "O arquivo local está incompleto ou foi removido. Baixe o episódio novamente para assistir sem internet."
        }
        val status = generateSequence<Throwable>(error) { it.cause }
            .filterIsInstance<HttpDataSource.InvalidResponseCodeException>()
            .firstOrNull()?.responseCode
        return when {
            status != null -> "A fonte de vídeo recusou a conexão (HTTP $status)."
            error.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT -> "A conexão com a fonte de vídeo expirou."
            error.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED -> "Não foi possível conectar à fonte de vídeo."
            else -> "A fonte de vídeo não respondeu como esperado."
        }
    }

    private fun saveProgress(completed: Boolean = false) {
        val plan = plan ?: return
        if (ended && !completed) return
        val duration = player.duration.takeIf { it != C.TIME_UNSET && it > 0 } ?: 0L
        val position = if (completed) duration else player.currentPosition.coerceAtLeast(0)
        if (!progress.accepts(plan.session, position, duration, completed)) return
        val args = JSONObject()
            .put("anime", plan.anime)
            .put("episode", plan.episode)
            .put("position", position / 1000.0)
            .put("duration", duration / 1000.0)
            .put("completed", completed)
        val app = app
        app.callEngineAsync("history.save", args) { outcome ->
            if (outcome.error == null) {
                app.publishHostEvent("history.changed", JSONObject().put("episodeId", plan.episodeId).put("completed", completed))
            }
        }
    }

    // endregion

    // region Openings and endings

    private fun requestSkips() {
        val plan = plan ?: return
        if (skipsRequested || plan.skipMode == SkipMode.OFF || player.duration <= 0) return
        skipsRequested = true
        val args = JSONObject().put("anime", plan.anime).put("episode", plan.episode).put("duration", player.duration / 1000.0)
        app.callEngineAsync("player.skips", args) { outcome ->
            if (this.plan === plan) skips = SkipRange.parse(outcome.result)
        }
    }

    private fun updateSkip() {
        val found = if (ended) null else skips.firstOrNull { it.contains(player.currentPosition) }
        if (found === currentSkip) return
        currentSkip = found
        if (found != null && plan?.skipMode == SkipMode.AUTO) {
            onSkip()
            toast(found.label.replaceFirst("Pular", "Pulando"))
        } else {
            screen.showSkip(found?.label)
        }
    }

    override fun onSkip() {
        val range = currentSkip ?: return
        player.seekTo(range.endMs)
        screen.showSkip(null)
    }

    // endregion

    // region Choices of the user

    override fun onBack() = finish()

    override fun onRetry() {
        val request = retry ?: return
        this.request(request, "Tentando novamente…")
    }

    override fun onSeekBy(seconds: Int) {
        if (seconds < 0) player.seekBack() else player.seekForward()
    }

    override fun onSource() {
        val plan = plan ?: return
        val labels = plan.sources.mapIndexed { index, source -> source.label(index) }
        choose("Fonte do vídeo", labels, sourceIndex) { index ->
            if (index != sourceIndex) playSource(index, player.currentPosition.coerceAtLeast(0))
        }
    }

    override fun onQuality() {
        val heights = videoHeights()
        val limit = player.trackSelectionParameters.maxVideoHeight
        val labels = listOf("Automática") + heights.map { "${it}p" }
        choose("Qualidade do vídeo", labels, heights.indexOf(limit) + 1) { index ->
            val height = if (index == 0) Int.MAX_VALUE else heights[index - 1]
            player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
                .setMaxVideoSize(Int.MAX_VALUE, height)
                .setForceHighestSupportedBitrate(index != 0)
                .build()
        }
    }

    override fun onPictureInPicture() = enterFloatingWindow()

    private fun choose(title: String, labels: List<String>, selected: Int, onChoice: (Int) -> Unit) {
        AlertDialog.Builder(this)
            .setTitle(title)
            .setSingleChoiceItems(labels.toTypedArray(), selected) { dialog, index ->
                dialog.dismiss()
                onChoice(index)
            }
            .show()
    }

    private fun updateChoices() = screen.offer(quality = videoHeights().size > 1, source = (plan?.sources?.size ?: 0) > 1)

    private fun videoHeights(): List<Int> =
        player.currentTracks.groups
            .filter { it.type == C.TRACK_TYPE_VIDEO }
            .flatMap { group -> (0 until group.length).filter(group::isTrackSupported).map { group.getTrackFormat(it).height } }
            .filter { it > 0 }
            .distinct()
            .sortedDescending()

    // endregion

    // region Window

    private val canFloat: Boolean get() = packageManager.hasSystemFeature(PackageManager.FEATURE_PICTURE_IN_PICTURE)

    private fun enterFloatingWindow() {
        if (canFloat) runCatching { enterPictureInPictureMode(floatingParams()) }
    }

    private fun floatingParams(): PictureInPictureParams {
        val size = player.videoSize
        val ratio = if (size.width > 0 && size.height > 0) size.width.toDouble() / size.height else 16.0 / 9
        // Android refuses a ratio outside 1:2.39 and 2.39:1.
        return PictureInPictureParams.Builder()
            .setAspectRatio(Rational((ratio.coerceIn(0.42, 2.38) * 1000).toInt(), 1000))
            .build()
    }

    private fun updateKeepScreenOn() {
        val state = player.playbackState
        screen.keepScreenOn = player.playWhenReady && (state == Player.STATE_READY || state == Player.STATE_BUFFERING)
    }

    private fun configureWindow() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes = window.attributes.apply {
                layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
            }
        }
    }

    private fun hideSystemBars() {
        val controller = WindowInsetsControllerCompat(window, window.decorView)
        controller.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        controller.hide(WindowInsetsCompat.Type.systemBars())
    }

    private fun toast(message: String) = Toast.makeText(this, message, Toast.LENGTH_SHORT).show()

    // endregion

    /** Makes "next" and "previous" mean the episode: Media3 only knows the one that is playing. */
    private inner class EpisodeControls(player: Player) : ForwardingPlayer(player) {
        override fun getAvailableCommands(): Player.Commands =
            super.getAvailableCommands().buildUpon()
                .removeAll(*EPISODE_COMMANDS)
                .addIf(Player.COMMAND_SEEK_TO_NEXT, plan?.nextEpisode != null)
                .addIf(Player.COMMAND_SEEK_TO_NEXT_MEDIA_ITEM, plan?.nextEpisode != null)
                .addIf(Player.COMMAND_SEEK_TO_PREVIOUS, plan?.previousEpisode != null)
                .addIf(Player.COMMAND_SEEK_TO_PREVIOUS_MEDIA_ITEM, plan?.previousEpisode != null)
                .build()

        override fun isCommandAvailable(command: Int): Boolean = availableCommands.contains(command)

        override fun seekToNext() = openEpisode(plan?.nextEpisode, "Carregando próximo episódio…")

        override fun seekToNextMediaItem() = seekToNext()

        override fun seekToPrevious() = openEpisode(plan?.previousEpisode, "Carregando episódio anterior…")

        override fun seekToPreviousMediaItem() = seekToPrevious()
    }

    companion object {
        private const val TICK_MS = 500L
        private const val TICKS_PER_SAVE = 20
        private val EPISODE_COMMANDS = intArrayOf(
            Player.COMMAND_SEEK_TO_NEXT,
            Player.COMMAND_SEEK_TO_NEXT_MEDIA_ITEM,
            Player.COMMAND_SEEK_TO_PREVIOUS,
            Player.COMMAND_SEEK_TO_PREVIOUS_MEDIA_ITEM,
        )

        private var current: WeakReference<PlayerActivity>? = null

        // A floating player lives in a task of its own, so opening another
        // episode would leave two of them playing.
        fun closeCurrent() {
            current?.get()?.run {
                releasePlayback()
                finish()
            }
            current = null
        }
    }
}
