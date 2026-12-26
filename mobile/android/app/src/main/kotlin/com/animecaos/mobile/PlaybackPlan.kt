package com.animecaos.mobile

import java.util.Locale
import kotlin.math.abs
import org.json.JSONArray
import org.json.JSONObject

internal data class PlaybackSource(
    val url: String,
    val hls: Boolean,
    val headers: Map<String, String>,
    val audio: String,
    val name: String,
    val quality: String,
) {
    fun label(position: Int): String =
        listOf(name.ifBlank { "Fonte ${position + 1}" }, quality, audioLabel(audio)).filter { it.isNotBlank() }.joinToString(" · ")
}

/** What Go resolved for one episode. The anime and episodes go back to Go as they came. */
internal data class PlaybackPlan(
    val session: String,
    val anime: JSONObject,
    val episode: JSONObject,
    val previousEpisode: JSONObject?,
    val nextEpisode: JSONObject?,
    val audio: String,
    val autoplay: Boolean,
    val skipMode: SkipMode,
    val startPositionMs: Long,
    val downloadKey: String?,
    val sources: List<PlaybackSource>,
) {
    val offline: Boolean get() = downloadKey != null
    val playable: Boolean get() = offline || sources.isNotEmpty()
    val animeTitle: String get() = anime.optString("title").ifBlank { "AnimeCaos" }
    val episodeId: String get() = episode.optString("id")

    val episodeLabel: String
        get() {
            val number = episode.optDouble("number", 0.0)
            return if (number > 0) "Episódio ${formatEpisodeNumber(number)}" else "Episódio"
        }

    fun subtitle(sourceIndex: Int): String {
        val title = episode.optString("title").takeUnless { it.equals(animeTitle, true) || it.equals(episodeLabel, true) }
        val spoken = sources.getOrNull(sourceIndex)?.audio?.takeIf { it.isNotBlank() } ?: audio
        return listOf(episodeLabel, title.orEmpty(), audioLabel(spoken), if (offline) "Baixado" else "")
            .filter { it.isNotBlank() }
            .joinToString(" · ")
    }

    companion object {
        fun parse(encoded: String?): PlaybackPlan? = encoded?.let { runCatching { parse(JSONObject(it)) }.getOrNull() }

        fun parse(value: JSONObject): PlaybackPlan? {
            val anime = value.optJSONObject("anime") ?: return null
            val episode = value.optJSONObject("episode") ?: return null
            val start = value.optDouble("startPosition", 0.0).takeIf { it.isFinite() && it > 0 } ?: 0.0
            return PlaybackPlan(
                session = value.optString("session"),
                anime = anime,
                episode = episode,
                previousEpisode = value.optJSONObject("previousEpisode"),
                nextEpisode = value.optJSONObject("nextEpisode"),
                audio = value.optString("audio"),
                autoplay = value.optBoolean("autoplay", false),
                skipMode = SkipMode.of(value.optString("skipMode")),
                startPositionMs = (start * 1000).toLong(),
                downloadKey = value.optString("downloadKey").takeIf { it.isNotBlank() && value.optBoolean("offline", false) },
                sources = parseSources(value.optJSONArray("sources")),
            )
        }

        private fun parseSources(values: JSONArray?): List<PlaybackSource> {
            if (values == null) return emptyList()
            return (0 until values.length()).mapNotNull { index ->
                val item = values.optJSONObject(index) ?: return@mapNotNull null
                val url = item.optString("url")
                if (!url.startsWith("https://") && !url.startsWith("http://")) return@mapNotNull null
                PlaybackSource(
                    url = url,
                    hls = item.optString("kind").equals("hls", ignoreCase = true),
                    headers = DownloadHeaders.parse(item.optJSONObject("headers")),
                    audio = item.optString("audio"),
                    name = item.optString("source"),
                    quality = item.optString("quality"),
                )
            }
        }
    }
}

internal enum class SkipMode {
    ASK, AUTO, OFF;

    companion object {
        fun of(value: String): SkipMode = when (value) {
            "auto" -> AUTO
            "off" -> OFF
            else -> ASK
        }
    }
}

/** A stretch that viewers marked on AniSkip. */
internal data class SkipRange(val kind: String, val startMs: Long, val endMs: Long) {
    val label: String
        get() = when (kind) {
            "op", "mixed-op" -> "Pular abertura"
            "ed", "mixed-ed" -> "Pular encerramento"
            "recap" -> "Pular recapitulação"
            else -> "Pular trecho"
        }

    // The last second does not count: a seek that lands there would offer the
    // same button again.
    fun contains(positionMs: Long): Boolean = positionMs >= startMs && positionMs < endMs - 1_000

    companion object {
        fun parse(result: JSONObject?): List<SkipRange> {
            val values = result?.optJSONArray("skips") ?: return emptyList()
            return (0 until values.length()).mapNotNull { index ->
                val item = values.optJSONObject(index) ?: return@mapNotNull null
                val start = item.optDouble("start", -1.0)
                val end = item.optDouble("end", -1.0)
                if (start < 0 || end <= start) null else SkipRange(item.optString("kind"), (start * 1000).toLong(), (end * 1000).toLong())
            }
        }
    }
}

/** Decides which history writes are worth making. */
internal class ProgressLog {
    private var session: String? = null
    private var positionMs = -1L
    private var completed = false

    fun accepts(session: String, positionMs: Long, durationMs: Long, completed: Boolean): Boolean {
        if (!completed && positionMs <= 0 && durationMs <= 0) return false
        if (this.session == session && this.completed == completed && (completed || abs(this.positionMs - positionMs) < 500)) return false
        this.session = session
        this.positionMs = positionMs
        this.completed = completed
        return true
    }

    fun reset() {
        session = null
    }
}

internal fun audioLabel(audio: String): String = when {
    audio.contains("dub", ignoreCase = true) -> "Dublado"
    audio.contains("leg", ignoreCase = true) -> "Legendado"
    else -> ""
}

internal fun formatEpisodeNumber(value: Double): String =
    if (value == Math.floor(value) && value.isFinite()) value.toLong().toString() else String.format(Locale.US, "%.1f", value)

internal fun formatTime(milliseconds: Long): String {
    val seconds = (milliseconds / 1000).coerceAtLeast(0)
    val hours = seconds / 3600
    return if (hours > 0) {
        String.format(Locale.US, "%d:%02d:%02d", hours, seconds % 3600 / 60, seconds % 60)
    } else {
        String.format(Locale.US, "%d:%02d", seconds / 60, seconds % 60)
    }
}
