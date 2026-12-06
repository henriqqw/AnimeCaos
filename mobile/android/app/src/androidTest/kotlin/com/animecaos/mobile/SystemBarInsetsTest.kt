package com.animecaos.mobile

import android.view.ViewGroup
import android.webkit.WebView
import android.widget.FrameLayout
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsCompat.Type.displayCutout
import androidx.core.view.WindowInsetsCompat.Type.systemBars
import androidx.core.view.ViewCompat
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class SystemBarInsetsTest {
    @Test
    fun webContentStartsBelowStatusBarAndAboveNavigationBar() {
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            InstrumentationRegistry.getInstrumentation().waitForIdleSync()
            var topInset = 0
            var bottomInset = 0
            var webViewTop = 0
            var webViewBottomGap = 0

            scenario.onActivity { activity ->
                val decor = activity.window.decorView
                val insets = ViewCompat.getRootWindowInsets(decor)
                    ?: error("system insets were not dispatched to the activity")
                val safeBars = insets.getInsets(systemBars() or displayCutout())
                topInset = safeBars.top
                bottomInset = safeBars.bottom

                val content = activity.findViewById<ViewGroup>(android.R.id.content)
                val insetsContainer = content.getChildAt(0) as FrameLayout
                val webView = insetsContainer.getChildAt(0) as WebView
                val location = IntArray(2)
                webView.getLocationOnScreen(location)
                webViewTop = location[1]
                webViewBottomGap = decor.height - (location[1] + webView.height)
            }

            assertTrue("test device must report a visible status bar", topInset > 0)
            assertTrue("WebView viewport starts behind the status bar", webViewTop >= topInset)
            assertTrue("test device must report a visible navigation bar", bottomInset > 0)
            assertTrue("WebView viewport extends behind the navigation bar", webViewBottomGap >= bottomInset)
        }
    }
}
