package com.animecaos.mobile

import android.annotation.SuppressLint
import android.Manifest
import android.content.pm.PackageManager
import android.content.res.ColorStateList
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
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
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import java.net.URI
import org.json.JSONObject
import java.util.concurrent.Executors

class MainActivity : ComponentActivity() {
    private val io = Executors.newFixedThreadPool(2) { task -> Thread(task, "animecaos-bridge").apply { isDaemon = true } }
    private val main = Handler(Looper.getMainLooper())
    private val startupReadiness = StartupReadiness()
    private var webView: WebView? = null
    private var startupOverlay: FrameLayout? = null
    private var eventSubscription: AutoCloseable? = null

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen().setKeepOnScreenCondition { startupReadiness.shouldKeepSplashOnScreen() }
        super.onCreate(savedInstanceState)

        val assets = WebViewAssetLoader.Builder()
            .addPathHandler("/assets/", WebViewAssetLoader.AssetsPathHandler(this))
            .addPathHandler("/manga/", MangaAssetHandler(application as AnimeCaosApplication))
            .addPathHandler("/mangacover/", MangaCoverHandler())
            .build()
        val view = WebView(this).apply {
            tag = MAIN_WEBVIEW_TAG
            layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = false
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
        val loading = createStartupOverlay().also { startupOverlay = it }
        val content = FrameLayout(this).apply {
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
                val payload = message.data ?: return@addWebMessageListener
                val source = runCatching { URI(sourceOrigin.toString()) }.getOrNull()
                if (source == null || !LocalBridgePolicy.acceptsFrame(source, isMainFrame) || !LocalBridgePolicy.acceptsPayload(payload)) {
                    return@addWebMessageListener
                }
                io.execute {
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
                    }, io)
                }
            }
        } else {
            throw IllegalStateException("WebView instalada não oferece WebMessageListener seguro.")
        }
        view.loadUrl(LocalBridgePolicy.ENTRY)
        if (BuildConfig.DEBUG) WebView.setWebContentsDebuggingEnabled(true)
        requestNotificationPermissionIfNeeded(savedInstanceState)
    }

    private fun requestNotificationPermissionIfNeeded(savedInstanceState: Bundle?) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        if (savedInstanceState != null) return
        if (checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) return
        requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), NOTIFICATION_PERMISSION_REQUEST)
    }

    override fun onStart() {
        super.onStart()
        (application as AnimeCaosApplication).onAppForeground()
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
        super.onDestroy()
    }

    private fun errorResponse(payload: String, code: String, message: String): String {
        val id = runCatching { JSONObject(payload).optString("id") }.getOrDefault("")
        val error = JSONObject().put("code", code).put("message", message)
        return JSONObject().put("version", 1).put("id", id).put("error", error).toString()
    }

    private fun createStartupOverlay(): FrameLayout {
        val background = Color.rgb(21, 21, 21)
        val panel = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(28), dp(24), dp(28), dp(24))
        }
        val logo = TextView(this).apply {
            text = "A"
            textSize = 26f
            gravity = Gravity.CENTER
            setTextColor(background)
            setBackgroundColor(Color.rgb(229, 72, 77))
            contentDescription = "AnimeCaos"
            setPadding(dp(17), dp(4), dp(17), dp(4))
        }
        val title = TextView(this).apply {
            text = "AnimeCaos"
            textSize = 22f
            setTextColor(Color.rgb(242, 242, 240))
            setTypeface(typeface, android.graphics.Typeface.BOLD)
            gravity = Gravity.CENTER
            setPadding(0, dp(14), 0, dp(6))
        }
        val progress = ProgressBar(this).apply {
            tag = STARTUP_PROGRESS_TAG
            indeterminateTintList = ColorStateList.valueOf(Color.rgb(229, 72, 77))
            contentDescription = "Carregando interface"
            setPadding(0, dp(10), 0, 0)
        }
        val status = TextView(this).apply {
            tag = STARTUP_STATUS_TAG
            text = "Carregando interface…"
            textSize = 14f
            setTextColor(Color.rgb(180, 180, 180))
            gravity = Gravity.CENTER
            setPadding(0, dp(10), 0, 0)
        }
        val retry = Button(this).apply {
            tag = STARTUP_RETRY_TAG
            text = "Tentar novamente"
            visibility = View.GONE
            setOnClickListener {
                showStartupLoading()
                webView?.loadUrl(LocalBridgePolicy.ENTRY)
            }
        }
        panel.addView(logo, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        panel.addView(title, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        panel.addView(progress, LinearLayout.LayoutParams(dp(32), dp(32)))
        panel.addView(status, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        panel.addView(retry, LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT))
        return FrameLayout(this).apply {
            tag = STARTUP_OVERLAY_TAG
            setBackgroundColor(background)
            isClickable = true
            isFocusable = true
            elevation = dp(2).toFloat()
            addView(panel, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        }
    }

    private fun waitForInitialRender(view: WebView, attempt: Int = 0) {
        if (view !== webView || startupOverlay?.visibility != View.VISIBLE) return
        if (attempt >= MAX_RENDER_CHECKS) {
            showStartupError()
            return
        }
        view.evaluateJavascript("document.querySelector('.brand-mark') !== null") { rendered ->
            if (view !== webView || startupOverlay?.visibility != View.VISIBLE) return@evaluateJavascript
            if (rendered == "true") {
                startupReadiness.markInitialUiReady()
                view.postVisualStateCallback(System.nanoTime(), object : WebView.VisualStateCallback() {
                    override fun onComplete(requestId: Long) {
                        val overlay = startupOverlay ?: return
                        if (view !== webView) return
                        overlay.animate().cancel()
                        overlay.animate().alpha(0f).setDuration(120).withEndAction {
                            if (view === webView) overlay.visibility = View.GONE
                        }.start()
                    }
                })
            } else {
                main.postDelayed({ waitForInitialRender(view, attempt + 1) }, RENDER_CHECK_INTERVAL_MS)
            }
        }
    }

    private fun showStartupLoading() {
        val overlay = startupOverlay ?: return
        overlay.animate().cancel()
        overlay.alpha = 1f
        overlay.visibility = View.VISIBLE
        overlay.findViewWithTag<ProgressBar>(STARTUP_PROGRESS_TAG)?.visibility = View.VISIBLE
        overlay.findViewWithTag<TextView>(STARTUP_STATUS_TAG)?.text = "Carregando interface…"
        overlay.findViewWithTag<Button>(STARTUP_RETRY_TAG)?.visibility = View.GONE
    }

    private fun showStartupError() {
        startupReadiness.markInitialUiReady()
        val overlay = startupOverlay ?: return
        overlay.animate().cancel()
        overlay.alpha = 1f
        overlay.visibility = View.VISIBLE
        overlay.findViewWithTag<ProgressBar>(STARTUP_PROGRESS_TAG)?.visibility = View.GONE
        overlay.findViewWithTag<TextView>(STARTUP_STATUS_TAG)?.text = "Não foi possível iniciar a interface."
        overlay.findViewWithTag<Button>(STARTUP_RETRY_TAG)?.visibility = View.VISIBLE
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    companion object {
        private const val MAIN_WEBVIEW_TAG = "main-web-view"
        private const val STARTUP_OVERLAY_TAG = "startup-loading-overlay"
        private const val STARTUP_PROGRESS_TAG = "startup-loading-progress"
        private const val STARTUP_STATUS_TAG = "startup-loading-status"
        private const val STARTUP_RETRY_TAG = "startup-loading-retry"
        private const val RENDER_CHECK_INTERVAL_MS = 50L
        private const val MAX_RENDER_CHECKS = 300
        private const val NOTIFICATION_PERMISSION_REQUEST = 4101
    }
}
