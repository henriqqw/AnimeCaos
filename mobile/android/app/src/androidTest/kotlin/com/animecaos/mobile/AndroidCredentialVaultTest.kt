package com.animecaos.mobile

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import java.io.File
import java.util.UUID
import java.util.concurrent.TimeUnit
import java.util.concurrent.CopyOnWriteArrayList
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class AndroidCredentialVaultTest {
    private val context get() = InstrumentationRegistry.getInstrumentation().targetContext

    @Test
    fun encryptsRoundTripsReplacesAndDeletesCredential() {
        val vault = AndroidCredentialVault(context)
        val key = "fixture-${UUID.randomUUID()}"
        val secret = "simulated-oauth-token-${UUID.randomUUID()}"
        val directory = File(context.noBackupFilesDir, "animecaos/credentials")
        val priorRecords = directory.listFiles().orEmpty().map { it.name }.toSet()

        vault.set(key, secret)
        val storedRecord = directory.listFiles().orEmpty().single { it.name !in priorRecords }
        assertFalse(String(storedRecord.readBytes(), Charsets.UTF_8).contains(secret))
        assertEquals(secret, vault.get(key))

        vault.set(key, "replacement-token")
        assertEquals("replacement-token", vault.get(key))
        vault.delete(key)
        assertFalse(storedRecord.exists())
        assertNotFound(vault, key)
    }

    @Test
    fun rejectsInvalidKeysAndOversizedValues() {
        val vault = AndroidCredentialVault(context)
        var invalidKeyRejected = false
        try {
            vault.get("bad\nkey")
        } catch (_: IllegalArgumentException) {
            invalidKeyRejected = true
        }
        assertTrue("invalid credential key must fail", invalidKeyRejected)

        var oversizedValueRejected = false
        try {
            vault.set("large-fixture", "x".repeat(48 * 1024 + 1))
        } catch (_: IllegalArgumentException) {
            oversizedValueRejected = true
        }
        assertTrue("oversized credential value must fail", oversizedValueRejected)
    }

    @Test
    fun goAarCredentialCallsUseKeystoreWithoutForwardingPrivateEventsToWebListeners() {
        val app = context.applicationContext as AnimeCaosApplication
        val engine = app.engine.get(10, TimeUnit.SECONDS)
        val key = "instrumented-${UUID.randomUUID()}"
        val secret = "fixture-oauth-${UUID.randomUUID()}"
        val visibleEvents = CopyOnWriteArrayList<String>()
        val subscription = app.addEventListener(visibleEvents::add)
        try {
            engine.credentialSet(key, secret)
            assertEquals(secret, engine.credentialGet(key))
            engine.credentialDelete(key)
            InstrumentationRegistry.getInstrumentation().waitForIdleSync()
            assertTrue("native credential protocol leaked to WebView listeners", visibleEvents.none { it.contains("credentials.request") })
        } finally {
            subscription.close()
        }
    }

    private fun assertNotFound(vault: AndroidCredentialVault, key: String) {
        var missing = false
        try {
            vault.get(key)
        } catch (_: CredentialNotFoundException) {
            missing = true
        }
        assertTrue("deleted credential must be absent", missing)
    }
}
