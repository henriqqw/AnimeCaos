package com.animecaos.mobile

import android.app.Activity
import android.app.Application
import android.content.Intent
import android.net.Uri
import android.os.Handler
import android.os.Looper
import androidx.browser.customtabs.CustomTabsIntent
import com.animecaos.mobile.bindings.mobile.Engine
import com.animecaos.mobile.bindings.mobile.Mobile
import java.io.File
import java.util.UUID
import java.util.concurrent.CompletableFuture
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import androidx.media3.common.util.UnstableApi
import org.json.JSONObject

@androidx.annotation.OptIn(UnstableApi::class)
class AnimeCaosApplication : Application() {
    private val engineExecutor = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-go-engine").apply { isDaemon = true }
    }
    private val eventExecutor = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-go-events").apply { isDaemon = true }
    }
    // Serializes native-player writes (history.save) and host events
    // (history.changed) so the WebView never observes an event before its data.
    private val engineIo = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-engine-io").apply { isDaemon = true }
    }
    // Calls that wait for the network (player.plan takes up to 50 s) run apart, so
    // that they do not hold the writes of engineIo.
    private val networkIo = Executors.newFixedThreadPool(3) { task ->
        Thread(task, "animecaos-engine-network").apply { isDaemon = true }
    }
    private val main = Handler(Looper.getMainLooper())
    private val credentialVault by lazy { AndroidCredentialVault(this) }
    private val eventListeners = CopyOnWriteArrayList<(String) -> Unit>()
    private val running = AtomicBoolean(true)
    private lateinit var downloads: DownloadCoordinator

    val engine: CompletableFuture<Engine> = CompletableFuture()

    // Plan handed from the Go player.open event to PlayerActivity. Kept in
    // memory instead of an Intent extra so signed stream URLs are not exposed
    // through the intent system or saved instance state.
    @Volatile
    var activePlayerPlan: String? = null

    data class EngineResult(val result: JSONObject?, val error: JSONObject?)

    override fun onCreate() {
        super.onCreate()
        DownloadStore.get(this)
        downloads = DownloadCoordinator(this)
        engineExecutor.execute {
            try {
                val instance = Mobile.newEngine()
                instance.setAppVersion(BuildConfig.VERSION_NAME)
                instance.start(File(filesDir, "mobile").absolutePath)
                engine.complete(instance)
                main.post { downloads.onEngineReady() }
                eventExecutor.execute {
                    while (running.get()) {
                        val event = runCatching { instance.nextEvent(30_000) }.getOrDefault("")
                        // Before the event: the service has to start while the app
                        // is still on the screen, and the next event may open the browser.
                        val work = runCatching { instance.backgroundWork() }.getOrDefault("")
                        BackgroundWork.setAll(this, ENGINE_WORK, work.split(',').filter { it.isNotEmpty() })
                        if (event.isNotEmpty()) {
                            if (handleCredentialRequest(instance, event)) continue
                            if (handleExternalOpen(instance, event)) continue
                            main.post {
                                eventListeners.forEach { listener -> runCatching { listener(event) } }
                            }
                        }
                    }
                }
            } catch (error: Throwable) {
                engine.completeExceptionally(error)
            }
        }
    }

    fun addEventListener(listener: (String) -> Unit): AutoCloseable {
        eventListeners.add(listener)
        return AutoCloseable { eventListeners.remove(listener) }
    }

    fun onAppForeground() {
        BackgroundWork.ensureRunning(this)
        downloads.onAppForeground()
    }

    fun launchPlayer(activity: Activity, planJson: String) {
        activePlayerPlan = planJson
        val intent = Intent(activity, PlayerActivity::class.java)
        activity.startActivity(intent)
    }

    // Executes one bridge request directly against the Go engine. Used only by
    // trusted Kotlin host code (player, manga page proxy); never exposed to JS.
    private fun callEngineRaw(method: String, args: JSONObject): EngineResult {
        val instance = runCatching { engine.get(20, TimeUnit.SECONDS) }.getOrNull()
            ?: return EngineResult(null, JSONObject().put("code", "engine_unavailable").put("message", "engine mobile não iniciado"))
        val payload = JSONObject()
            .put("version", 1)
            .put("id", UUID.randomUUID().toString())
            .put("method", method)
            .put("args", args)
            .toString()
        val response = runCatching { JSONObject(instance.callHost(payload)) }.getOrElse {
            return EngineResult(null, JSONObject().put("code", "native_error").put("message", "falha na chamada Go"))
        }
        val error = response.optJSONObject("error")
        if (error != null) return EngineResult(null, error)
        return EngineResult(response.optJSONObject("result"), null)
    }

    fun callEngineBlocking(method: String, args: JSONObject): EngineResult = callEngineRaw(method, args)

    fun callEngineAsync(method: String, args: JSONObject, callback: (EngineResult) -> Unit) {
        val executor = if (method in NETWORK_METHODS) networkIo else engineIo
        executor.execute {
            val result = callEngineRaw(method, args)
            main.post { runCatching { callback(result) } }
        }
    }

    fun <T> runInBackground(work: () -> T, done: (Result<T>) -> Unit) {
        networkIo.execute {
            val result = runCatching(work)
            main.post { done(result) }
        }
    }

    // Queues a host-owned event on the same Go event stream the WebView
    // already listens to, so sequence numbers stay monotonic.
    fun publishHostEvent(name: String, data: JSONObject = JSONObject()) {
        engineIo.execute {
            val instance = runCatching { engine.get(20, TimeUnit.SECONDS) }.getOrNull() ?: return@execute
            runCatching { instance.publishEvent(name, data.toString()) }
        }
    }

    override fun onTerminate() {
        running.set(false)
        engine.thenAccept { it.close() }
        eventExecutor.shutdownNow()
        engineExecutor.shutdown()
        engineIo.shutdown()
        networkIo.shutdownNow()
        super.onTerminate()
    }

    private fun handleCredentialRequest(engine: Engine, encoded: String): Boolean {
        val envelope = runCatching { JSONObject(encoded) }.getOrNull() ?: return false
        if (envelope.optString("name") != "credentials.request") return false

        val data = envelope.optJSONObject("data") ?: return true
        val id = data.optString("id")
        if (id.isBlank()) return true
        val operation = data.optString("operation")
        val key = data.optString("key")
        val value = data.optString("value")
        val result = try {
            val storedValue = when (operation) {
                "get" -> credentialVault.get(key)
                "set" -> { credentialVault.set(key, value); "" }
                "delete" -> { credentialVault.delete(key); "" }
                else -> throw IllegalArgumentException("Unsupported credential operation")
            }
            CredentialResult(storedValue, "")
        } catch (_: CredentialNotFoundException) {
            CredentialResult("", "not_found")
        } catch (_: Throwable) {
            CredentialResult("", "storage_error")
        }
        engine.completeCredentialRequest(id, result.value, result.code)
        return true
    }

    private fun handleExternalOpen(engine: Engine, encoded: String): Boolean {
        val envelope = runCatching { JSONObject(encoded) }.getOrNull() ?: return false
        if (envelope.optString("name") != "system.browser.open") return false

        val data = envelope.optJSONObject("data") ?: return true
        val id = data.optString("id")
        val rawUrl = data.optString("url")
        if (id.isBlank()) return true
        val uri = runCatching { Uri.parse(rawUrl) }.getOrNull()
        val valid = uri != null && ExternalUrlPolicy.accepts(rawUrl)
        val resultCode = if (!valid) {
            "open_failed"
        } else {
            runCatching {
                val customTab = CustomTabsIntent.Builder().build()
                customTab.intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                customTab.launchUrl(this, uri)
                ""
            }
                .getOrElse { "open_failed" }
        }
        engine.completeExternalOpen(id, resultCode)
        return true
    }

    private data class CredentialResult(val value: String, val code: String)

    private companion object {
        val ENGINE_WORK = setOf(BackgroundWork.LOGIN, BackgroundWork.MANGA, BackgroundWork.SYNC)
        val NETWORK_METHODS = setOf("player.plan", "player.skips", "download.plan")
    }
}
