package com.animecaos.mobile

import java.net.URI

internal object OAuthUrlPolicy {
    fun accepts(rawUrl: String): Boolean {
        val uri = runCatching { URI(rawUrl) }.getOrNull() ?: return false
        if (uri.scheme != "https" || uri.userInfo != null || uri.fragment != null || (uri.port != -1 && uri.port != 443)) return false
        return when (uri.host?.lowercase()) {
            "anilist.co" -> uri.path == "/api/v2/oauth/authorize"
            "myanimelist.net" -> uri.path == "/v1/oauth2/authorize"
            "discord.com" -> uri.path == "/oauth2/authorize"
            else -> false
        }
    }
}
