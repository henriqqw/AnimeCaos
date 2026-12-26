package com.animecaos.mobile

import android.net.Uri
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.TransferListener
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadHelper
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.exoplayer.source.MediaSource
import java.io.IOException

/** Turns a source of the plan, or a finished download, into something Media3 plays. */
@UnstableApi
internal object PlayerSources {
    fun online(source: PlaybackSource): MediaSource {
        val item = MediaItem.Builder().setUri(source.url)
        if (source.hls) item.setMimeType(MimeTypes.APPLICATION_M3U8)
        return DefaultMediaSourceFactory(DownloadStore.buildHttpDataSourceFactory(source.headers)).createMediaSource(item.build())
    }

    // Reads the download from the local cache only: a missing part is an error,
    // never a silent request to the network. Gives null when there is no file.
    fun offline(store: DownloadStore, key: String): MediaSource? {
        val download = runCatching { store.downloadIndex.getDownload(key) }.getOrNull()
        if (download == null || download.state != Download.STATE_COMPLETED) return null
        val cache = CacheDataSource.Factory()
            .setCache(store.cache)
            .setCacheWriteDataSinkFactory(null)
            .setUpstreamDataSourceFactory { OfflineOnlyDataSource() }
        return runCatching { DownloadHelper.createMediaSource(download.request, cache) }.getOrNull()
    }

    private class OfflineOnlyDataSource : DataSource {
        override fun addTransferListener(transferListener: TransferListener) = Unit

        override fun open(dataSpec: DataSpec): Long = throw IOException(MESSAGE)

        override fun read(buffer: ByteArray, offset: Int, length: Int): Int = throw IOException(MESSAGE)

        override fun getUri(): Uri? = null

        override fun close() = Unit
    }

    private const val MESSAGE = "Sem internet: o episódio baixado não está completo no aparelho."
}
