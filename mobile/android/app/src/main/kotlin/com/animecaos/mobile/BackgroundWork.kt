package com.animecaos.mobile

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import androidx.annotation.StringRes
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat

// What the app is doing that needs the network after it leaves the screen.
// Android cuts the network of an app in the background, and only a foreground
// service keeps it: without one, a login fails because the browser is in front.
internal object BackgroundWork {
    const val LOGIN = "login"
    const val EPISODES = "episodes"
    const val MANGA = "manga"
    const val SYNC = "sync"

    // The first one under way names the notification.
    private val labels = linkedMapOf(
        LOGIN to R.string.work_login,
        EPISODES to R.string.work_episodes,
        MANGA to R.string.work_manga,
        SYNC to R.string.work_sync,
    )
    private val main = Handler(Looper.getMainLooper())
    private val active = HashSet<String>()
    private var service: BackgroundWorkService? = null

    fun set(context: Context, kind: String, on: Boolean) =
        setAll(context, setOf(kind), if (on) listOf(kind) else emptyList())

    /** Of the kinds in [scope], leaves active only those in [current]. */
    fun setAll(context: Context, scope: Set<String>, current: Collection<String>) {
        val started = synchronized(active) {
            val before = active.toSet()
            active.removeAll(scope)
            active.addAll(current.filter { it in scope && it in labels })
            if (active == before) return
            before.isEmpty()
        }
        if (started) start(context) else main.post { service?.refresh() }
    }

    /** Starts the service that Android refused while the app was off the screen. */
    fun ensureRunning(context: Context) {
        if (label() != null && service == null) start(context)
    }

    @StringRes
    fun label(): Int? = synchronized(active) { labels.entries.firstOrNull { it.key in active }?.value }

    fun attach(running: BackgroundWorkService?) {
        service = running
    }

    // Called on the thread that found the work, not posted to the main one: by
    // then the browser could already cover the app. A refusal leaves the work
    // running as long as Android allows.
    private fun start(context: Context) {
        runCatching { ContextCompat.startForegroundService(context, Intent(context, BackgroundWorkService::class.java)) }
    }
}

class BackgroundWorkService : Service() {
    private var lastStart = 0

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        val channel = NotificationChannel(CHANNEL_ID, getString(R.string.work_channel_name), NotificationManager.IMPORTANCE_LOW)
        channel.description = getString(R.string.work_channel_description)
        getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
        BackgroundWork.attach(this)
    }

    // The work may have ended before Android created the service. It still has
    // to show itself first: a service that stops without that ends the app.
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        lastStart = startId
        show(BackgroundWork.label() ?: R.string.work_channel_name)
        refresh()
        return START_NOT_STICKY
    }

    fun refresh() {
        val label = BackgroundWork.label()
        if (label != null) show(label) else finish()
    }

    // Android 15 limits this type of service to 6 hours a day in the background.
    override fun onTimeout(startId: Int, fgsType: Int) = finish()

    override fun onDestroy() {
        BackgroundWork.attach(null)
        super.onDestroy()
    }

    // With the start id, a request that is still on its way keeps the service.
    // Stopping it before it answers that request would end the app.
    private fun finish() {
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE)
        stopSelfResult(lastStart)
    }

    private fun show(@StringRes label: Int) {
        val open = PendingIntent.getActivity(
            this,
            0,
            Intent(this, MainActivity::class.java)
                .setAction(Intent.ACTION_MAIN)
                .addCategory(Intent.CATEGORY_LAUNCHER)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
            PendingIntent.FLAG_IMMUTABLE,
        )
        val notification = NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_download_notification)
            .setContentTitle(getString(label))
            .setContentIntent(open)
            .setOngoing(true)
            .setSilent(true)
            .setProgress(0, 0, true)
            .build()
        runCatching {
            ServiceCompat.startForeground(this, NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
        }
    }

    private companion object {
        const val CHANNEL_ID = "animecaos_work"
        const val NOTIFICATION_ID = 7312
    }
}
