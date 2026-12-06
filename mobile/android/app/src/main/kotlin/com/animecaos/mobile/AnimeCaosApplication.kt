package com.animecaos.mobile

import android.app.Application
import android.content.Intent
import android.os.Handler
import android.os.Looper
import android.net.Uri
import androidx.browser.customtabs.CustomTabsIntent
import com.animecaos.mobile.bindings.mobile.Engine
import com.animecaos.mobile.bindings.mobile.Mobile
import java.io.File
import java.util.concurrent.CompletableFuture
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean
import org.json.JSONObject

class AnimeCaosApplication : Application() {
    private val engineExecutor = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-go-engine").apply { isDaemon = true }
    }
    private val eventExecutor = Executors.newSingleThreadExecutor { task ->
        Thread(task, "animecaos-go-events").apply { isDaemon = true }
    }
    private val main = Handler(Looper.getMainLooper())
    private val credentialVault by lazy { AndroidCredentialVault(this) }
    private val eventListeners = CopyOnWriteArrayList<(String) -> Unit>()
    private val running = AtomicBoolean(true)

    val engine: CompletableFuture<Engine> = CompletableFuture()

    override fun onCreate() {
        super.onCreate()
        engineExecutor.execute {
            try {
                val instance = Mobile.newEngine()
                instance.start(File(filesDir, "mobile").absolutePath)
                engine.complete(instance)
                eventExecutor.execute {
                    while (running.get()) {
                        val event = runCatching { instance.nextEvent(30_000) }.getOrDefault("")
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

    override fun onTerminate() {
        running.set(false)
        engine.thenAccept { it.close() }
        eventExecutor.shutdownNow()
        engineExecutor.shutdown()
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
        val valid = uri != null && OAuthUrlPolicy.accepts(rawUrl)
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
}
