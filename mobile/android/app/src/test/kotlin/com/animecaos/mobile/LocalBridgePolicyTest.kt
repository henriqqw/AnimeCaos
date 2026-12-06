package com.animecaos.mobile

import java.net.URI
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LocalBridgePolicyTest {
    @Test
    fun acceptsOnlyTheLocalHttpsMainFrame() {
        assertTrue(LocalBridgePolicy.acceptsFrame(URI("https://appassets.androidplatform.net"), true))
        assertTrue(LocalBridgePolicy.acceptsFrame(URI("https://appassets.androidplatform.net:443"), true))
        assertFalse(LocalBridgePolicy.acceptsFrame(URI("https://provider.example"), true))
        assertFalse(LocalBridgePolicy.acceptsFrame(URI("http://appassets.androidplatform.net"), true))
        assertFalse(LocalBridgePolicy.acceptsFrame(URI("https://appassets.androidplatform.net:8443"), true))
        assertFalse(LocalBridgePolicy.acceptsFrame(URI("https://appassets.androidplatform.net"), false))
    }

    @Test
    fun limitsPayloadByUtf8Bytes() {
        assertTrue(LocalBridgePolicy.acceptsPayload("a".repeat(LocalBridgePolicy.MAX_MESSAGE_BYTES)))
        assertFalse(LocalBridgePolicy.acceptsPayload("á".repeat(LocalBridgePolicy.MAX_MESSAGE_BYTES / 2 + 1)))
    }
}
