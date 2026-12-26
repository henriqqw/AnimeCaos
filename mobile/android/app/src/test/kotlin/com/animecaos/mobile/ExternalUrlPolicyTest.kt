package com.animecaos.mobile

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ExternalUrlPolicyTest {
    @Test
    fun acceptsOnlyProviderAuthorizationRoutesOverHttps() {
        listOf(
            "https://anilist.co/api/v2/oauth/authorize?state=fixture",
            "https://myanimelist.net/v1/oauth2/authorize?state=fixture",
            "https://discord.com/oauth2/authorize?state=fixture",
        ).forEach { assertTrue(it, ExternalUrlPolicy.accepts(it)) }

        listOf(
            "http://anilist.co/api/v2/oauth/authorize",
            "https://sub.anilist.co/api/v2/oauth/authorize",
            "https://discord.com:9443/oauth2/authorize",
            "https://discord.com/unrelated/path",
            "https://user@discord.com/oauth2/authorize",
            "https://discord.com/oauth2/authorize#fragment",
        ).forEach { assertFalse(it, ExternalUrlPolicy.accepts(it)) }
    }

    @Test
    fun acceptsTheProjectPagesOnly() {
        listOf(
            "https://github.com/henriqqw/animecaos",
            "https://github.com/henriqqw/AnimeCaos/releases/download/v3.4.0/AnimeCaos-3.4.0-android.apk",
            "https://www.animecaos.xyz/",
            "https://x.com/getanimecaos",
            "https://mangadex.org",
        ).forEach { assertTrue(it, ExternalUrlPolicy.accepts(it)) }

        listOf(
            "https://github.com/henriqqw/AnimeCaosOutro",
            "https://github.com/outro/AnimeCaos",
            "https://x.com/outro",
            "intent://mangadex.org",
        ).forEach { assertFalse(it, ExternalUrlPolicy.accepts(it)) }
    }
}
