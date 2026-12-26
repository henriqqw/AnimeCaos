package com.animecaos.mobile

import android.content.Context
import android.content.res.ColorStateList
import android.view.Gravity
import android.view.View
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.widget.Button
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView

// Covers the WebView from the system splash until React draws its own splash,
// with the same black background and wordmark, so that the three read as one.
// It is also where a failure to load the interface shows up.
internal class StartupOverlay(context: Context, onRetry: () -> Unit) : FrameLayout(context) {
    private val progress = ProgressBar(context, null, android.R.attr.progressBarStyleHorizontal).apply {
        tag = PROGRESS_TAG
        isIndeterminate = true
        indeterminateTintList = ColorStateList.valueOf(context.getColor(R.color.animecaos_accent))
        contentDescription = "Carregando interface"
    }
    private val status = TextView(context).apply {
        tag = STATUS_TAG
        textSize = 14f
        gravity = Gravity.CENTER
        setTextColor(context.getColor(R.color.animecaos_muted))
        setPadding(0, dp(14), 0, dp(14))
    }
    private val retry = Button(context).apply {
        tag = RETRY_TAG
        text = "Tentar novamente"
        setOnClickListener { onRetry() }
    }

    init {
        tag = TAG
        setBackgroundColor(context.getColor(R.color.animecaos_splash))
        isClickable = true
        isFocusable = true
        elevation = dp(2).toFloat()
        val panel = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(dp(28), dp(24), dp(28), dp(24))
            addView(
                ImageView(context).apply {
                    setImageResource(R.drawable.brand_wordmark)
                    contentDescription = "AnimeCaos"
                    adjustViewBounds = true
                },
                LinearLayout.LayoutParams(dp(190), WRAP_CONTENT),
            )
            addView(progress, LinearLayout.LayoutParams(dp(190), dp(20)).apply { topMargin = dp(18) })
            addView(status, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
            addView(retry, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
        }
        addView(panel, LayoutParams(MATCH_PARENT, MATCH_PARENT))
        showLoading()
    }

    val covering: Boolean get() = visibility == View.VISIBLE

    fun showLoading() = show(loading = true, text = "Carregando interface…")

    fun showError() = show(loading = false, text = "Não foi possível iniciar a interface.")

    fun fadeOut() {
        animate().cancel()
        animate().alpha(0f).setDuration(160).withEndAction { visibility = View.GONE }.start()
    }

    private fun show(loading: Boolean, text: String) {
        animate().cancel()
        alpha = 1f
        visibility = View.VISIBLE
        progress.visibility = if (loading) View.VISIBLE else View.GONE
        retry.visibility = if (loading) View.GONE else View.VISIBLE
        status.text = text
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    companion object {
        const val TAG = "startup-loading-overlay"
        const val PROGRESS_TAG = "startup-loading-progress"
        const val STATUS_TAG = "startup-loading-status"
        const val RETRY_TAG = "startup-loading-retry"
    }
}
