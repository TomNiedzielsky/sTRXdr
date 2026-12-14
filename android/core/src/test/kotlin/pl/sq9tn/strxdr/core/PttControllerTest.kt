package pl.sq9tn.strxdr.core

import org.junit.Assert.*
import org.junit.Test

class PttControllerTest {
    private var now = 0L
    private val log = mutableListOf<String>()
    private val p = PttController(object : PttController.Out {
        override fun sendPtt(on: Boolean) { log += "ptt:$on" }
        override fun sendBeat() { log += "beat" }
        override fun onTx(on: Boolean, reason: String) { log += "tx:$on:$reason" }
    }, { now })

    @Test fun holdOnlyMultipleSources() {
        p.press("screen"); p.press("vol")
        p.release("screen"); assertTrue(p.active)
        p.release("vol"); assertFalse(p.active)
        assertEquals(listOf("ptt:true", "tx:true:screen", "ptt:false", "tx:false:release"), log)
    }

    @Test fun remoteWatchdog() {
        p.press("watch", remote = true)
        now = 500; p.beat("watch"); p.tick(); assertTrue(p.active)
        now = 1600; p.tick(); assertFalse(p.active)
        assertTrue(log.contains("tx:false:watchdog"))
    }

    @Test fun localLimit() {
        p.maxSec = 10; p.press("vol")
        now = 11_000; p.tick(); assertTrue(p.active)
        now = 12_500; p.tick(); assertFalse(p.active); assertTrue(log.contains("tx:false:limit"))
    }

    @Test fun lostLink() { p.press("vol"); p.releaseAll("link"); assertFalse(p.active); assertEquals("tx:false:link", log.last()) }
}
