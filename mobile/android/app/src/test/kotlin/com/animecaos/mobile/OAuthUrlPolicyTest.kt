package com.animecaos.mobile

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class OAuthUrlPolicyTest {
    @Test
    fun acceptsOnlyProviderAuthorizationRoutesOverHttps() {
        listOf(
            "https://anilist.co/api/v2/oauth/authorize?state=fixture",
            "https://myanimelist.net/v1/oauth2/authorize?state=fixture",
            "https://discord.com/oauth2/authorize?state=fixture",
        ).forEach { assertTrue(it, OAuthUrlPolicy.accepts(it)) }

        listOf(
            "http://anilist.co/api/v2/oauth/authorize",
            "https://sub.anilist.co/api/v2/oauth/authorize",
            "https://discord.com:9443/oauth2/authorize",
            "https://discord.com/unrelated/path",
            "https://user@discord.com/oauth2/authorize",
            "https://discord.com/oauth2/authorize#fragment",
        ).forEach { assertFalse(it, OAuthUrlPolicy.accepts(it)) }
    }
}
