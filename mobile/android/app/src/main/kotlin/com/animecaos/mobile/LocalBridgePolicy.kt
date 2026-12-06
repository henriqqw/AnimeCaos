package com.animecaos.mobile

import java.net.URI

internal object LocalBridgePolicy {
    const val ORIGIN = "https://appassets.androidplatform.net"
    const val ENTRY = "$ORIGIN/assets/index.html"
    const val MAX_MESSAGE_BYTES = 64 * 1024

    fun acceptsFrame(source: URI, isMainFrame: Boolean): Boolean =
        isMainFrame && source.scheme == "https" && source.host == "appassets.androidplatform.net" && source.port in listOf(-1, 443)

    fun acceptsPayload(payload: String): Boolean = payload.toByteArray(Charsets.UTF_8).size <= MAX_MESSAGE_BYTES
}
