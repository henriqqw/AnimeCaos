package com.animecaos.mobile

internal class StartupReadiness {
    private var initialUiReady = false

    fun shouldKeepSplashOnScreen(): Boolean = !initialUiReady

    fun markInitialUiReady() {
        initialUiReady = true
    }
}
