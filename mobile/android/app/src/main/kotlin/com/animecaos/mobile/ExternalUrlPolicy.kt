package com.animecaos.mobile

import java.net.URI

// The addresses the app may hand to the browser. Go applies the same list in
// nativeactions before it asks; this check does not depend on it.
internal object ExternalUrlPolicy {
    fun accepts(rawUrl: String): Boolean {
        val uri = runCatching { URI(rawUrl) }.getOrNull() ?: return false
        if (uri.scheme != "https" || uri.userInfo != null || uri.fragment != null || (uri.port != -1 && uri.port != 443)) return false
        val path = uri.path.orEmpty().lowercase()
        return when (uri.host?.lowercase()) {
            "anilist.co" -> path == "/api/v2/oauth/authorize"
            "myanimelist.net" -> path == "/v1/oauth2/authorize"
            "discord.com" -> path == "/oauth2/authorize"
            "github.com" -> path == "/henriqqw/animecaos" || path.startsWith("/henriqqw/animecaos/")
            "www.instagram.com" -> path == "/getanimecaos/"
            "x.com" -> path == "/getanimecaos"
            "animecaos.xyz", "www.animecaos.xyz", "mangadex.org" -> true
            else -> false
        }
    }
}
