package com.animecaos.mobile

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackPlanTest {
    private fun plan(extra: String): PlaybackPlan? = PlaybackPlan.parse(
        """{"session":"s","anime":{"title":"Frieren"},"episode":{"id":"e2","number":2,"title":"Magia"},"audio":"legendado",$extra}""",
    )

    @Test
    fun readsTheSourcesAndTheNeighbours() {
        val plan = plan(
            """"nextEpisode":{"id":"e3"},"startPosition":12.5,"skipMode":"auto","sources":[
              {"url":"https://a/x.m3u8","kind":"hls","source":"FHD","quality":"1080p","audio":"dublado","headers":{"Referer":"https://a/","Vazio":""}},
              {"url":"file:///etc/hosts","kind":"file"}]""",
        )!!
        assertEquals(1, plan.sources.size)
        assertEquals(mapOf("Referer" to "https://a/"), plan.sources[0].headers)
        assertEquals("FHD · 1080p · Dublado", plan.sources[0].label(0))
        assertEquals("Episódio 2 · Magia · Dublado", plan.subtitle(0))
        assertEquals(12_500L, plan.startPositionMs)
        assertEquals(SkipMode.AUTO, plan.skipMode)
        assertEquals("e3", plan.nextEpisode?.optString("id"))
        assertNull(plan.previousEpisode)
        assertFalse(plan.offline)
    }

    @Test
    fun aDownloadPlaysWithoutSources() {
        assertTrue(plan(""""offline":true,"downloadKey":"k"""")!!.playable)
        assertFalse(plan(""""offline":false,"downloadKey":"k"""")!!.playable)
        assertNull(PlaybackPlan.parse("""{"session":"s"}"""))
        assertNull(PlaybackPlan.parse("quebrado"))
    }

    @Test
    fun skipsOnlyInsideTheRange() {
        val range = SkipRange.parse(JSONObject("""{"skips":[{"kind":"op","start":10,"end":100},{"kind":"ed","start":5,"end":5}]}""")).single()
        assertEquals("Pular abertura", range.label)
        assertFalse(range.contains(9_999))
        assertTrue(range.contains(10_000))
        assertFalse(range.contains(99_500))
    }

    @Test
    fun savesEachPositionOnce() {
        val log = ProgressLog()
        assertFalse(log.accepts("s", 0, 0, false))
        assertTrue(log.accepts("s", 5_000, 10_000, false))
        assertFalse(log.accepts("s", 5_300, 10_000, false))
        assertTrue(log.accepts("s", 10_000, 10_000, true))
        assertFalse(log.accepts("s", 10_000, 10_000, true))
        assertTrue(log.accepts("s2", 5_300, 10_000, false))
    }

    @Test
    fun headersSurviveTheDownloadRequest() {
        val headers = mapOf("Referer" to "https://a/", "User-Agent" to "x")
        assertEquals(headers, DownloadHeaders.decode(DownloadHeaders.encode(headers)))
        assertTrue(DownloadHeaders.decode(null).isEmpty())
        assertTrue(DownloadHeaders.decode("não é json".toByteArray()).isEmpty())
    }
}
