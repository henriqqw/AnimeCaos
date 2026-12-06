package com.animecaos.mobile

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class StartupReadinessTest {
    @Test
    fun splashRemainsUntilTheInitialUiIsUsable() {
        val readiness = StartupReadiness()

        assertTrue(readiness.shouldKeepSplashOnScreen())
        readiness.markInitialUiReady()
        assertFalse(readiness.shouldKeepSplashOnScreen())
    }

    @Test
    fun markingUiReadyMoreThanOnceRemainsComplete() {
        val readiness = StartupReadiness()
        readiness.markInitialUiReady()
        readiness.markInitialUiReady()

        assertFalse(readiness.shouldKeepSplashOnScreen())
    }
}
