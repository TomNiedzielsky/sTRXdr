package pl.sq9tn.strxdr.core

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Assume.assumeTrue
import org.junit.Test
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/** Test na żywym sTRXdr (atrapa radia): -Dstrx.url=… -Dstrx.pin=… ; bez parametrów pomijany. */
class LiveBackendTest {
    private val url = System.getProperty("strx.url") ?: ""
    private val pin = System.getProperty("strx.pin") ?: ""
    private val local = System.getProperty("strx.local") ?: "" // np. http://127.0.0.1:8712 – atrapa okna PC (host audio)

    /** Atrapa okna PC: host audio (ramki 'A' PCM 16 kHz, sinus 1 kHz co 20 ms), tor TX gotowy; liczy ramki mikrofonu 'M'. */
    private class FakeHost(base: String) : okhttp3.WebSocketListener() {
        val mic = java.util.concurrent.atomic.AtomicInteger()
        @Volatile var run = true
        val ws: okhttp3.WebSocket = Net.http.newWebSocket(okhttp3.Request.Builder().url(base.replaceFirst("http", "ws") + "/ws").build(), this)
        override fun onOpen(webSocket: okhttp3.WebSocket, response: okhttp3.Response) {
            webSocket.send("""{"cmd":"hello","role":"pc","host":true,"audio":false}""")
            webSocket.send("""{"cmd":"hostTx","on":true}""")
            Thread {
                var seq = 0; var ph = 0.0
                while (run) {
                    val pcm = ShortArray(320) { ph += 2 * Math.PI * 1000 / 16000; (8000 * Math.sin(ph)).toInt().toShort() }
                    val b = Codec.encodeMic(pcm, 320, Codec.PCM16K, seq++); b[0] = 'A'.code.toByte()
                    webSocket.send(okio.ByteString.of(*b)); Thread.sleep(20)
                }
            }.start()
        }
        override fun onMessage(webSocket: okhttp3.WebSocket, bytes: okio.ByteString) { if (bytes.size > 0 && bytes[0] == 'M'.code.toByte()) mic.incrementAndGet() }
        fun close() { run = false; ws.close(1000, null) }
    }

    @Test fun audioAndMicRelay() {
        assumeTrue(url.isNotEmpty() && pin.isNotEmpty() && local.isNotEmpty())
        val host = FakeHost(local)
        Thread.sleep(800)
        val base = Net.probe(url); val tok = Net.login(base, pin, "core-audio")
        val st = AtomicReference(RadioState()); val frames = java.util.concurrent.atomic.AtomicInteger(); var decoded = 0; var rate = 0
        val s = Session(base, tok, "core-audio", object : Session.Listener {
            override fun onLink(up: Boolean, err: NetErr?) { st.set(st.get().copy(link = up)) }
            override fun onMessage(m: JSONObject) { st.set(st.get().apply(m)) }
            override fun onAudio(frame: ByteArray) { frames.incrementAndGet(); Codec.decode(frame)?.let { decoded += it.pcm.size; rate = it.rate } }
            override fun onAuthLost() {}
        })
        s.start(); Thread.sleep(800)
        s.setAudio(true, Codec.ADPCM8K); Thread.sleep(2000)
        println("LIVE audio: ramek=${frames.get()} próbek=$decoded rate=$rate (ADPCM)")
        assertTrue("dźwięk odbioru", frames.get() > 20); assertEquals(8000, rate)
        val s1 = st.get()
        println("LIVE audio: host=${s1.audioHost} hostTx=${s1.hostTx} blok=${s1.txBlock()}")
        if (s1.txBlock() == null) {
            val ptt = PttController(object : PttController.Out {
                override fun sendPtt(on: Boolean) { s.cmd("ptt", "on" to on) }
                override fun sendBeat() { s.cmd("beat") }
                override fun onTx(on: Boolean, reason: String) {}
            })
            ptt.press("test"); Thread.sleep(300)
            val pcm = ShortArray(320)
            repeat(25) { i -> s.sendBin(Codec.encodeMic(pcm, 320, Codec.PCM16K, i)); if (i % 7 == 0) ptt.tick(); Thread.sleep(20) }
            ptt.release("test"); Thread.sleep(300)
            println("LIVE mikrofon: host dostał ${host.mic.get()} ramek 'M'")
            assertTrue("mikrofon do hosta", host.mic.get() >= 15)
        }
        s.close(); host.close()
    }

    @Test fun badPinRejected() {
        assumeTrue(url.isNotEmpty())
        val base = Net.probe(url)
        try { Net.login(base, "zly-pin-0000", "test"); fail("powinno odrzucić") } catch (e: NetException) { assertEquals(NetErr.BAD_PIN, e.kind) }
    }

    @Test fun noServer() {
        try { Net.probe("127.0.0.1:1"); fail() } catch (e: NetException) { assertEquals(NetErr.NO_CONN, e.kind) }
    }

    @Test fun loginStatusTunePtt() {
        assumeTrue(url.isNotEmpty() && pin.isNotEmpty())
        val host = if (local.isNotEmpty()) FakeHost(local) else null
        Thread.sleep(500)
        val base = Net.probe(url)
        val tok = Net.login(base, pin, "core-test")
        assertTrue(Net.authOk(base, tok))
        val st = AtomicReference(RadioState())
        val gotStatus = CountDownLatch(1); val gotConfig = CountDownLatch(1); val tuned = CountDownLatch(1)
        var target = 0L
        val s = Session(base, tok, "core-test", object : Session.Listener {
            override fun onLink(up: Boolean, err: NetErr?) { st.set(st.get().copy(link = up)) }
            override fun onMessage(m: JSONObject) {
                val n = st.get().apply(m); st.set(n)
                if (m.optString("type") == "status") gotStatus.countDown()
                if (m.optString("type") == "config") gotConfig.countDown()
                if (target != 0L && n.fa == target) tuned.countDown()
            }
            override fun onAudio(frame: ByteArray) {}
            override fun onAuthLost() {}
        })
        s.start()
        assertTrue("status", gotStatus.await(10, TimeUnit.SECONDS))
        gotConfig.await(3, TimeUnit.SECONDS)
        val s0 = st.get()
        println("LIVE: wersja=${s0.version} id=${s0.clientId} cat=${s0.cat} fa=${s0.fa} md=${s0.md} tx=${s0.txEnabled} remoteTx=${s0.remoteTx}")
        assertTrue(s0.clientId.isNotEmpty())
        if (s0.cat && s0.fa > 0) {
            target = if (s0.fa in Radio.MIN_HZ until Radio.MAX_HZ) Radio.stepTune(s0.fa, 1000, 1) else 14_250_000L
            s.cmd("tune", "hz" to target)
            assertTrue("strojenie", tuned.await(10, TimeUnit.SECONDS))
            println("LIVE: strojenie OK -> ${st.get().fa}")
        }
        // PTT: przytrzymanie z beatem, potem puszczenie; brak beatu => serwer wyłącza
        val ptt = PttController(object : PttController.Out {
            override fun sendPtt(on: Boolean) { s.cmd("ptt", "on" to on) }
            override fun sendBeat() { s.cmd("beat") }
            override fun onTx(on: Boolean, reason: String) {}
        })
        ptt.press("test")
        repeat(8) { Thread.sleep(150); ptt.tick() }
        val during = st.get()
        println("LIVE: PTT w trakcie: on=${during.pttOn} mine=${during.mine} blok=${during.txBlock()} powód=${during.pttReason}")
        if (during.txBlock() == null) assertTrue("PTT powinno nadawać", during.mine)
        ptt.release("test"); Thread.sleep(600)
        assertFalse("PTT po puszczeniu", st.get().pttOn)
        if (during.txBlock() == null) {
            s.cmd("ptt", "on" to true); Thread.sleep(2500) // bez beatu
            println("LIVE: watchdog bez beatu: on=${st.get().pttOn} powód=${st.get().pttReason}")
            assertFalse("watchdog serwera", st.get().pttOn)
        }
        s.close(); host?.close()
    }
}
