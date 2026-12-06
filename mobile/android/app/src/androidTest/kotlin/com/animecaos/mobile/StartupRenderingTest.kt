package com.animecaos.mobile

import android.view.View
import android.widget.Button
import android.widget.ProgressBar
import android.widget.TextView
import android.webkit.WebView
import androidx.test.core.app.ActivityScenario
import androidx.test.platform.app.InstrumentationRegistry
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class StartupRenderingTest {
    @Test
    fun startupPlaceholderCoversWebViewUntilReactIsVisible() {
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            val instrumentation = InstrumentationRegistry.getInstrumentation()
            val initialStateLatch = CountDownLatch(1)
            val overlayCoveredOrPageRendered = AtomicReference(false)
            scenario.onActivity { activity ->
                val content = activity.findViewById<android.view.ViewGroup>(android.R.id.content)
                val overlay = checkNotNull(content.findViewWithTag<View>(STARTUP_OVERLAY_TAG)) {
                    "startup placeholder should cover the initial blank WebView"
                }
                mainWebView(activity).evaluateJavascript("document.querySelector('.brand-mark') !== null") { rendered ->
                    overlayCoveredOrPageRendered.set(overlay.visibility == View.VISIBLE || rendered == "true")
                    initialStateLatch.countDown()
                }
            }
            assertTrue("initial state should cover the WebView or already show its React page", initialStateLatch.await(2, TimeUnit.SECONDS))
            assertTrue("startup must not expose a blank WebView", overlayCoveredOrPageRendered.get())

            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(15)
            var ready = false
            while (!ready && System.nanoTime() < deadline) {
                instrumentation.waitForIdleSync()
                scenario.onActivity { activity ->
                    val content = activity.findViewById<android.view.ViewGroup>(android.R.id.content)
                    val overlay = content.findViewWithTag<View>(STARTUP_OVERLAY_TAG)
                    ready = overlay?.visibility == View.GONE
                }
                if (!ready) Thread.sleep(50)
            }
            assertTrue("placeholder should disappear after the page's first rendered frame", ready)

            val renderedBrand = AtomicReference<String?>()
            val resultLatch = CountDownLatch(1)
            scenario.onActivity { activity ->
                val content = activity.findViewById<android.view.ViewGroup>(android.R.id.content)
                val container = content.getChildAt(0) as android.view.ViewGroup
                val webView = checkNotNull(container.findViewWithTag<WebView>(MAIN_WEBVIEW_TAG)) {
                    "main WebView should keep its stable test tag"
                }
                webView.evaluateJavascript("document.querySelector('.brand-mark') !== null") {
                    renderedBrand.set(it)
                    resultLatch.countDown()
                }
            }
            assertTrue("WebView should answer the render check", resultLatch.await(2, TimeUnit.SECONDS))
            assertEquals("true", renderedBrand.get())
        }
    }

    @Test
    fun failedLocalDocumentShowsRetryAndRetryRestoresTheApp() {
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            val instrumentation = InstrumentationRegistry.getInstrumentation()
            assertTrue("startup should finish before the error scenario", waitForOverlay(scenario, View.GONE))

            scenario.onActivity { activity ->
                mainWebView(activity).loadUrl("https://appassets.androidplatform.net/assets/missing-test-page.html")
            }
            val errorDeadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            var retryVisible = false
            while (!retryVisible && System.nanoTime() < errorDeadline) {
                instrumentation.waitForIdleSync()
                scenario.onActivity { activity ->
                    val overlay = content(activity).findViewWithTag<View>(STARTUP_OVERLAY_TAG)
                    val retry = overlay?.findViewWithTag<Button>(STARTUP_RETRY_TAG)
                    retryVisible = overlay?.visibility == View.VISIBLE && retry?.visibility == View.VISIBLE
                }
                if (!retryVisible) Thread.sleep(50)
            }
            assertTrue("failed local page should expose the retry action", retryVisible)

            scenario.onActivity { activity ->
                val overlay = content(activity).findViewWithTag<View>(STARTUP_OVERLAY_TAG)
                assertEquals(View.GONE, overlay?.findViewWithTag<ProgressBar>(STARTUP_PROGRESS_TAG)?.visibility)
                assertEquals("Não foi possível iniciar a interface.", overlay?.findViewWithTag<TextView>(STARTUP_STATUS_TAG)?.text)
                overlay?.findViewWithTag<Button>(STARTUP_RETRY_TAG)?.performClick()
            }
            assertTrue("retry should restore the React app", waitForOverlay(scenario, View.GONE))
        }
    }

    private fun waitForOverlay(scenario: ActivityScenario<MainActivity>, visibility: Int): Boolean {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(15)
        var matched = false
        while (!matched && System.nanoTime() < deadline) {
            instrumentation.waitForIdleSync()
            scenario.onActivity { activity ->
                val overlay = content(activity).findViewWithTag<View>(STARTUP_OVERLAY_TAG)
                matched = overlay?.visibility == visibility
            }
            if (!matched) Thread.sleep(50)
        }
        return matched
    }

    private fun content(activity: MainActivity) = activity.findViewById<android.view.ViewGroup>(android.R.id.content)

    private fun mainWebView(activity: MainActivity): WebView {
        val container = content(activity).getChildAt(0) as android.view.ViewGroup
        return checkNotNull(container.findViewWithTag(MAIN_WEBVIEW_TAG))
    }

    companion object {
        private const val STARTUP_OVERLAY_TAG = "startup-loading-overlay"
        private const val STARTUP_PROGRESS_TAG = "startup-loading-progress"
        private const val STARTUP_STATUS_TAG = "startup-loading-status"
        private const val STARTUP_RETRY_TAG = "startup-loading-retry"
        private const val MAIN_WEBVIEW_TAG = "main-web-view"
    }
}
