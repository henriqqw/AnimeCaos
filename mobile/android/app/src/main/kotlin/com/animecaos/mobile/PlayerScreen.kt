package com.animecaos.mobile

import android.annotation.SuppressLint
import android.content.Context
import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.text.TextUtils
import android.view.GestureDetector
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.widget.FrameLayout
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
import androidx.media3.common.util.UnstableApi
import androidx.media3.ui.AspectRatioFrameLayout
import androidx.media3.ui.DefaultTimeBar
import androidx.media3.ui.PlayerView

/** The views of the player. It only draws and reports touches; PlayerActivity decides. */
@UnstableApi
@SuppressLint("ViewConstructor")
internal class PlayerScreen(context: Context, private val actions: Actions) : FrameLayout(context) {
    interface Actions {
        fun onBack()
        fun onQuality()
        fun onSource()
        fun onPictureInPicture()
        fun onSkip()
        fun onRetry()
        fun onSeekBy(seconds: Int)
    }

    private val accent = context.getColor(R.color.animecaos_accent)

    val video = PlayerView(context).apply {
        setShowBuffering(PlayerView.SHOW_BUFFERING_ALWAYS)
        setShowNextButton(true)
        setShowPreviousButton(true)
        setControllerShowTimeoutMs(3500)
        resizeMode = AspectRatioFrameLayout.RESIZE_MODE_FIT
        setBackgroundColor(Color.BLACK)
        findViewById<DefaultTimeBar>(androidx.media3.ui.R.id.exo_progress)?.apply {
            setPlayedColor(accent)
            setScrubberColor(accent)
        }
        findViewById<ProgressBar>(androidx.media3.ui.R.id.exo_buffering)?.indeterminateTintList = ColorStateList.valueOf(accent)
        setControllerVisibilityListener(PlayerView.ControllerVisibilityListener { shown ->
            controlsShown = shown == View.VISIBLE
            updateTopBar()
        })
    }

    private var controlsShown = true
    private var compact = false

    private val title = text(16f, Color.WHITE, bold = true)
    private val subtitle = text(13f, context.getColor(R.color.animecaos_muted))
    private val quality = iconButton(R.drawable.player_quality, "Qualidade do vídeo") { actions.onQuality() }
    private val source = iconButton(R.drawable.player_source, "Trocar fonte") { actions.onSource() }
    private val pictureInPicture = iconButton(R.drawable.player_pip, "Janela flutuante") { actions.onPictureInPicture() }
    private val topBar = LinearLayout(context).apply {
        orientation = LinearLayout.HORIZONTAL
        gravity = Gravity.CENTER_VERTICAL
        setPadding(dp(16), dp(10), dp(16), dp(26))
        background = GradientDrawable(GradientDrawable.Orientation.TOP_BOTTOM, intArrayOf(Color.argb(210, 0, 0, 0), Color.TRANSPARENT))
        addView(iconButton(R.drawable.player_back, "Fechar o player") { actions.onBack() }, square(48))
        val names = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(8), 0, dp(12), 0)
            addView(title)
            addView(subtitle)
        }
        addView(names, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))
        addView(quality, square(48))
        addView(source, square(48))
        addView(pictureInPicture, square(48))
    }

    private val skip = pillButton("") { actions.onSkip() }
    private val seekHint = text(15f, Color.WHITE, bold = true).apply {
        background = rounded(Color.argb(170, 0, 0, 0), 22)
        setPadding(dp(18), dp(10), dp(18), dp(10))
        visibility = View.GONE
    }
    private val hideSeekHint = Runnable { seekHint.visibility = View.GONE }

    private val loadingText = text(14f, Color.WHITE)
    private val loading = overlay(Color.argb(190, 0, 0, 0)).apply {
        addView(ProgressBar(context).apply { indeterminateTintList = ColorStateList.valueOf(accent) }, LinearLayout.LayoutParams(dp(42), dp(42)))
        addView(loadingText, wrap(top = 14))
    }

    private val errorTitle = text(19f, Color.WHITE, bold = true).apply {
        gravity = Gravity.CENTER
        maxLines = 3
    }
    private val errorMessage = text(14f, context.getColor(R.color.animecaos_muted)).apply {
        gravity = Gravity.CENTER
        maxLines = 5
    }
    private val error = overlay(Color.argb(235, 0, 0, 0)).apply {
        addView(
            ImageView(context).apply { setImageResource(R.drawable.mascot_error) },
            LinearLayout.LayoutParams(dp(118), dp(118)),
        )
        addView(errorTitle, wrap(top = 8))
        addView(errorMessage, wrap(top = 8))
        val buttons = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            addView(pillButton("Tentar novamente") { actions.onRetry() }, wrap(end = 12))
            addView(pillButton("Fechar", primary = false) { actions.onBack() }, wrap())
        }
        addView(buttons, wrap(top = 18))
    }

    private val doubleTap = GestureDetector(
        context,
        object : GestureDetector.SimpleOnGestureListener() {
            override fun onDown(event: MotionEvent): Boolean = true

            // The middle has the play button and the bottom has the seek bar.
            override fun onDoubleTap(event: MotionEvent): Boolean {
                if (event.y > height * 0.75f || event.y < height * 0.2f) return false
                val seconds = when {
                    event.x < width * 0.28f -> -SEEK_SECONDS
                    event.x > width * 0.72f -> SEEK_SECONDS
                    else -> return false
                }
                actions.onSeekBy(seconds)
                showSeekHint(seconds)
                return true
            }
        },
    )

    init {
        setBackgroundColor(Color.BLACK)
        addView(video, LayoutParams(MATCH_PARENT, MATCH_PARENT))
        addView(seekHint, LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.CENTER_VERTICAL))
        addView(topBar, LayoutParams(MATCH_PARENT, WRAP_CONTENT, Gravity.TOP))
        addView(skip, LayoutParams(WRAP_CONTENT, dp(44), Gravity.BOTTOM or Gravity.END).apply { setMargins(0, 0, dp(28), dp(96)) })
        addView(loading, LayoutParams(MATCH_PARENT, MATCH_PARENT))
        addView(error, LayoutParams(MATCH_PARENT, MATCH_PARENT))
        listOf(quality, source, skip, loading, error).forEach { it.visibility = View.GONE }
    }

    override fun dispatchTouchEvent(event: MotionEvent): Boolean {
        if (loading.visibility != View.VISIBLE && error.visibility != View.VISIBLE) doubleTap.onTouchEvent(event)
        return super.dispatchTouchEvent(event)
    }

    fun showTitle(title: String, subtitle: String) {
        this.title.text = title
        this.subtitle.text = subtitle
    }

    fun offer(quality: Boolean, source: Boolean) {
        this.quality.visibility = if (quality) View.VISIBLE else View.GONE
        this.source.visibility = if (source) View.VISIBLE else View.GONE
    }

    fun allowPictureInPicture(allowed: Boolean) {
        pictureInPicture.visibility = if (allowed) View.VISIBLE else View.GONE
    }

    fun showSkip(label: String?) {
        if (label != null) skip.text = label
        skip.visibility = if (label != null && !compact) View.VISIBLE else View.GONE
    }

    fun showLoading(message: String?) {
        if (message != null) loadingText.text = message
        loading.visibility = if (message != null) View.VISIBLE else View.GONE
        updateTopBar()
    }

    fun showError(title: String, message: String) {
        errorTitle.text = title
        errorMessage.text = message
        showLoading(null)
        error.visibility = View.VISIBLE
        updateTopBar()
    }

    fun hideError() {
        error.visibility = View.GONE
        updateTopBar()
    }

    /** In the floating window Android draws its own controls. */
    fun setCompact(compact: Boolean) {
        this.compact = compact
        video.useController = !compact
        if (compact) showSkip(null)
        updateTopBar()
    }

    // While something covers the video, the bar stays as the way out.
    private fun updateTopBar() {
        val covered = loading.visibility == View.VISIBLE
        topBar.visibility = if (!compact && error.visibility != View.VISIBLE && (controlsShown || covered)) View.VISIBLE else View.GONE
        if (covered) topBar.bringToFront()
    }

    private fun showSeekHint(seconds: Int) {
        seekHint.text = if (seconds < 0) "− ${-seconds} s" else "+ $seconds s"
        (seekHint.layoutParams as LayoutParams).apply {
            gravity = Gravity.CENTER_VERTICAL or if (seconds < 0) Gravity.START else Gravity.END
            setMargins(dp(72), 0, dp(72), 0)
        }
        seekHint.requestLayout()
        seekHint.visibility = View.VISIBLE
        removeCallbacks(hideSeekHint)
        postDelayed(hideSeekHint, 600)
    }

    private fun overlay(color: Int) = LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL
        gravity = Gravity.CENTER
        setPadding(dp(32), dp(20), dp(32), dp(20))
        setBackgroundColor(color)
        isClickable = true
        isFocusable = true
    }

    private fun text(size: Float, color: Int, bold: Boolean = false) = TextView(context).apply {
        textSize = size
        setTextColor(color)
        if (bold) setTypeface(typeface, Typeface.BOLD)
        maxLines = 1
        ellipsize = TextUtils.TruncateAt.END
    }

    private fun iconButton(icon: Int, description: String, action: () -> Unit) = ImageButton(context).apply {
        setImageResource(icon)
        contentDescription = description
        tooltipText = description
        setBackgroundResource(rippleBackground(borderless = true))
        setOnClickListener { action() }
    }

    private fun pillButton(label: String, primary: Boolean = true, action: () -> Unit) = TextView(context).apply {
        text = label
        textSize = 14f
        gravity = Gravity.CENTER
        setTypeface(typeface, Typeface.BOLD)
        setTextColor(Color.WHITE)
        minHeight = dp(44)
        setPadding(dp(20), 0, dp(20), 0)
        background = rounded(if (primary) context.getColor(R.color.animecaos_accent) else Color.rgb(37, 37, 37), 10)
        foreground = context.getDrawable(rippleBackground(borderless = false))
        isClickable = true
        isFocusable = true
        setOnClickListener { action() }
    }

    private fun rippleBackground(borderless: Boolean): Int {
        val attribute = if (borderless) android.R.attr.selectableItemBackgroundBorderless else android.R.attr.selectableItemBackground
        val value = android.util.TypedValue()
        context.theme.resolveAttribute(attribute, value, true)
        return value.resourceId
    }

    private fun rounded(color: Int, radius: Int) = GradientDrawable().apply {
        setColor(color)
        cornerRadius = dp(radius).toFloat()
    }

    private fun square(size: Int) = LinearLayout.LayoutParams(dp(size), dp(size))

    private fun wrap(top: Int = 0, end: Int = 0) =
        LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT).apply { setMargins(0, dp(top), dp(end), 0) }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    companion object {
        const val SEEK_SECONDS = 10
    }
}
