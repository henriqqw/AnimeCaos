package com.animecaos.mobile

import android.app.Notification
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadManager
import androidx.media3.exoplayer.offline.DownloadNotificationHelper
import androidx.media3.exoplayer.offline.DownloadService
import androidx.media3.exoplayer.scheduler.Scheduler

// Media3 foreground service for offline episode downloads. It shares the
// DownloadManager singleton in DownloadStore with DownloadCoordinator and
// PlayerActivity so the download index, cache and progress notifications stay
// in sync across the app process.
@UnstableApi
class AnimeCaosDownloadService : DownloadService(
    FOREGROUND_NOTIFICATION_ID,
    DownloadService.DEFAULT_FOREGROUND_NOTIFICATION_UPDATE_INTERVAL,
    CHANNEL_ID,
    R.string.download_channel_name,
    R.string.download_channel_description,
) {
    override fun getDownloadManager(): DownloadManager = DownloadStore.get(this).downloadManager

    override fun getScheduler(): Scheduler? = null

    override fun getForegroundNotification(downloads: MutableList<Download>, notMetRequirements: Int): Notification {
        return DownloadNotificationHelper(this, CHANNEL_ID).buildProgressNotification(
            this,
            R.drawable.ic_download_notification,
            null,
            null,
            downloads,
            notMetRequirements,
        )
    }

    private companion object {
        const val CHANNEL_ID = "animecaos_downloads"
        const val FOREGROUND_NOTIFICATION_ID = 7311
    }
}
