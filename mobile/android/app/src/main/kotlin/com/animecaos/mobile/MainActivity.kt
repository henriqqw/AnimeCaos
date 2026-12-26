package com.animecaos.mobile

import android.Manifest
import android.annotation.SuppressLint
import android.content.pm.PackageManager
import android.content.res.Configuration
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import android.webkit.WebView
import android.widget.Toast
import androidx.webkit.WebViewAssetLoader
import androidx.webkit.WebViewClientCompat
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import androidx.webkit.WebResourceErrorCompat
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import java.net.URI
import org.json.JSONObject
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

class MainActivity : ComponentActivity() {
    // The interface loads several screens at once, and each call can wait for the
    // network. A cancel has its own thread, or it would wait behind the call it
    // is meant to stop.
    private val io = bridgeExecutor("animecaos-bridge", 6)
    private val cancelIo = bridgeExecutor("animecaos-cancel", 1)
    private val main = Handler(Looper.getMainLooper())
    private val startupReadiness = StartupReadiness()
    private var webView: WebView? = null
    private var startupOverlay: StartupOverlay? = null
    private var frame: View? = null
    private lateinit var backups: BackupDocuments
    private val notificationPermission = registerForActivityResult(ActivityResultContracts.RequestPermission()) { }
    private var eventSubscription: AutoCloseable? = null

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen().setKeepOnScreenCondition { startupReadiness.shouldKeepSplashOnScreen() }
        super.onCreate(savedInstanceState)
        backups = BackupDocuments(this)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) window.isNavigationBarContrastEnforced = false

        val assets = WebViewAssetLoader.Builder()
            .addPathHandler("/assets/", WebViewAssetLoader.AssetsPathHandler(this))
            .addPathHandler("/manga/", MangaAssetHandler(application as AnimeCaosApplication))
            .addPathHandler("/mangacover/", MangaCoverHandler())
            .build()
        val view = WebView(this).apply {
            tag = MAIN_WEBVIEW_TAG
            layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
            settings.javaScriptEnabled = true
            // Only the interface's own choices, such as the reading mode, stay here.
            settings.domStorageEnabled = true
            // The mascot of the opening is a muted video.
            settings.mediaPlaybackRequiresUserGesture = false
            settings.allowFileAccess = false
            settings.allowContentAccess = false
            settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
            settings.javaScriptCanOpenWindowsAutomatically = false
            settings.setSupportMultipleWindows(false)
            webViewClient = object : WebViewClientCompat() {
                override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? =
                    assets.shouldInterceptRequest(request.url)

                override fun onPageFinished(view: WebView, url: String) {
                    super.onPageFinished(view, url)
                    if (url == LocalBridgePolicy.ENTRY) waitForInitialRender(view)
                }

                override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceErrorCompat) {
                    super.onReceivedError(view, request, error)
                    val failedPage = runCatching { URI(request.url.toString()) }.getOrNull()
                    if (request.isForMainFrame && failedPage != null && LocalBridgePolicy.acceptsFrame(failedPage, true)) {
                        showStartupError()
                    }
                }

                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean =
                    request.url.scheme != "https" || request.url.host != "appassets.androidplatform.net"
            }
        }
        webView = view
        view.setBackgroundColor(Color.BLACK)
        val loading = StartupOverlay(this) {
            startupOverlay?.showLoading()
            webView?.loadUrl(LocalBridgePolicy.ENTRY)
        }.also { startupOverlay = it }
        val content = FrameLayout(this).apply {
            setBackgroundColor(Color.BLACK)
            addView(view, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
            addView(loading, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        }
        ViewCompat.setOnApplyWindowInsetsListener(content) { container, insets ->
            val safeInsets = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val webParams = view.layoutParams as FrameLayout.LayoutParams
            if (webParams.topMargin != safeInsets.top || webParams.bottomMargin != safeInsets.bottom) {
                webParams.setMargins(0, safeInsets.top, 0, safeInsets.bottom)
                view.layoutParams = webParams
            }
            val loadingParams = loading.layoutParams as FrameLayout.LayoutParams
            if (loadingParams.topMargin != safeInsets.top || loadingParams.bottomMargin != safeInsets.bottom) {
                loadingParams.setMargins(0, safeInsets.top, 0, safeInsets.bottom)
                loading.layoutParams = loadingParams
            }
            container.setPadding(0, 0, 0, 0)
            insets
        }
        frame = content
        setContentView(content)
        ViewCompat.requestApplyInsets(content)
        ViewCompat.requestApplyInsets(view)
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                val current = webView
                if (current?.canGoBack() == true) {
                    current.goBack()
                } else {
                    isEnabled = false
                    onBackPressedDispatcher.onBackPressed()
                    isEnabled = true
                }
            }
        })
        eventSubscription = (application as AnimeCaosApplication).addEventListener { event ->
            val current = webView ?: return@addEventListener
            val envelope = runCatching { JSONObject(event) }.getOrNull() ?: return@addEventListener
            if (envelope.optString("name") == "player.open") {
                // The plan carries signed stream URLs. It goes straight to the
                // native player and is never forwarded to the WebView.
                val data = envelope.optJSONObject("data")?.toString() ?: return@addEventListener
                runCatching { (application as AnimeCaosApplication).launchPlayer(this, data) }
                    .onFailure { Toast.makeText(this, "Não foi possível abrir o player.", Toast.LENGTH_SHORT).show() }
                return@addEventListener
            }
            when (envelope.optString("name")) {
                "backup.save" -> {
                    backups.offerSave(envelope.optJSONObject("data"))
                    return@addEventListener
                }
                "backup.pick" -> {
                    backups.offerOpen()
                    return@addEventListener
                }
                "download.request" -> askToShowDownloads()
                "settings.updated", "backup.restored" -> syncTheme()
            }
            val source = runCatching { URI(current.url ?: "") }.getOrNull()
            if (source == null || !LocalBridgePolicy.acceptsFrame(source, true)) return@addEventListener
            val encoded = JSONObject.quote(event)
            current.evaluateJavascript(
                "window.dispatchEvent(new CustomEvent('animecaos-native-event',{detail:JSON.parse($encoded)}))",
                null,
            )
        }
        if (WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)) {
            WebViewCompat.addWebMessageListener(view, "AnimeCaosBridge", setOf(LocalBridgePolicy.ORIGIN)) { _, message, sourceOrigin, isMainFrame, reply ->
                // The page can still deliver a message after onDestroy ended the
                // executors, and execute() would then close the app.
                if (isDestroyed) return@addWebMessageListener
                val payload = message.data ?: return@addWebMessageListener
                val source = runCatching { URI(sourceOrigin.toString()) }.getOrNull()
                if (source == null || !LocalBridgePolicy.acceptsFrame(source, isMainFrame) || !LocalBridgePolicy.acceptsPayload(payload)) {
                    return@addWebMessageListener
                }
                val executor = if (isCancel(payload)) cancelIo else io
                executor.execute {
                    val app = application as AnimeCaosApplication
                    app.engine.whenCompleteAsync({ engine, startupError ->
                        val response = if (startupError != null || engine == null) {
                            errorResponse(payload, "engine_unavailable", "engine mobile não iniciado")
                        } else {
                            runCatching { engine.call(payload) }.getOrElse {
                                errorResponse(payload, "native_error", "falha na chamada Go")
                            }
                        }
                        main.post { reply.postMessage(response) }
                    }, executor)
                }
            }
        } else {
            throw IllegalStateException("WebView instalada não oferece WebMessageListener seguro.")
        }
        view.loadUrl(LocalBridgePolicy.ENTRY)
        if (BuildConfig.DEBUG) WebView.setWebContentsDebuggingEnabled(true)
    }

    override fun onStart() {
        super.onStart()
        (application as AnimeCaosApplication).onAppForeground()
    }

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        syncTheme()
    }

    // The web page draws below the status bar and above the navigation bar;
    // what shows behind them follows the theme of the interface.
    private fun syncTheme() {
        (application as AnimeCaosApplication).callEngineAsync("settings.get", JSONObject()) { outcome ->
            val theme = outcome.result?.optString("theme") ?: return@callEngineAsync
            val night = resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
            val light = theme == "light" || (theme == "system" && !night)
            frame?.setBackgroundColor(getColor(if (light) R.color.animecaos_background_light else R.color.animecaos_background))
            WindowCompat.getInsetsController(window, window.decorView).apply {
                isAppearanceLightStatusBars = light
                isAppearanceLightNavigationBars = light
            }
        }
    }

    override fun onDestroy() {
        eventSubscription?.close()
        eventSubscription = null
        webView?.apply {
            stopLoading()
            removeAllViews()
            destroy()
        }
        webView = null
        startupOverlay = null
        io.shutdownNow()
        cancelIo.shutdownNow()
        super.onDestroy()
    }

    private fun errorResponse(payload: String, code: String, message: String): String {
        val id = runCatching { JSONObject(payload).optString("id") }.getOrDefault("")
        val error = JSONObject().put("code", code).put("message", message)
        return JSONObject().put("version", 1).put("id", id).put("error", error).toString()
    }

    private fun isCancel(payload: String): Boolean =
        runCatching { JSONObject(payload).optString("method") == "system.cancel" }.getOrDefault(false)

    // The download runs without the permission; only its progress notification
    // needs it. Android asks once and remembers the answer.
    private fun askToShowDownloads() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        val permission = Manifest.permission.POST_NOTIFICATIONS
        if (checkSelfPermission(permission) != PackageManager.PERMISSION_GRANTED) notificationPermission.launch(permission)
    }

    private fun waitForInitialRender(view: WebView, attempt: Int = 0) {
        if (view !== webView || startupOverlay?.covering != true) return
        if (attempt >= MAX_RENDER_CHECKS) {
            showStartupError()
            return
        }
        view.evaluateJavascript("document.querySelector('.brand-mark') !== null") { rendered ->
            if (view !== webView || startupOverlay?.covering != true) return@evaluateJavascript
            if (rendered == "true") {
                startupReadiness.markInitialUiReady()
                view.postVisualStateCallback(System.nanoTime(), object : WebView.VisualStateCallback() {
                    override fun onComplete(requestId: Long) {
                        val overlay = startupOverlay ?: return
                        if (view !== webView) return
                        overlay.fadeOut()
                        syncTheme()
                    }
                })
            } else {
                main.postDelayed({ waitForInitialRender(view, attempt + 1) }, RENDER_CHECK_INTERVAL_MS)
            }
        }
    }

    private fun showStartupError() {
        startupReadiness.markInitialUiReady()
        startupOverlay?.showError()
    }

    companion object {
        private const val MAIN_WEBVIEW_TAG = "main-web-view"
        private const val RENDER_CHECK_INTERVAL_MS = 50L
        private const val MAX_RENDER_CHECKS = 300

        private fun bridgeExecutor(name: String, threads: Int): ExecutorService =
            Executors.newFixedThreadPool(threads) { task -> Thread(task, name).apply { isDaemon = true } }
    }
}
