// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString
import org.json.JSONObject
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * Połączenie WebSocket z sTRXdr (/ws) jako klient „phone”: stan, dźwięk odbioru, mikrofon, PTT.
 * Widmo nie jest potrzebne (pokazuje je panel WebView), więc maxFps = 0,2.
 * Po zerwaniu łączy się ponownie (1…5 s); PTT przy zerwaniu wyłącza serwer (< 1 s) i kontroler PTT po stronie telefonu.
 */
class Session(val base: String, private val token: String, private val name: String, private val l: Listener) {
    interface Listener {
        fun onLink(up: Boolean, err: NetErr?)
        fun onMessage(m: JSONObject)
        fun onAudio(frame: ByteArray)
        fun onAuthLost()
    }

    @Volatile var audio = false; private set
    @Volatile var codec = Codec.ADPCM8K; private set
    @Volatile private var ws: WebSocket? = null
    @Volatile private var closed = false
    @Volatile var up = false; private set
    private var backoff = 1000L
    private val sched = Executors.newSingleThreadScheduledExecutor { r -> Thread(r, "strx-ws").apply { isDaemon = true } }

    fun start() { closed = false; open() }

    fun close() {
        closed = true
        ws?.close(1000, "bye"); ws = null
        sched.shutdownNow()
    }

    fun setAudio(on: Boolean, codec: Int) { audio = on; this.codec = codec; hello() }

    fun send(o: JSONObject): Boolean = ws?.send(o.toString()) ?: false

    fun cmd(name: String, vararg kv: Pair<String, Any>): Boolean {
        val o = JSONObject().put("cmd", name)
        for ((k, v) in kv) o.put(k, v)
        return send(o)
    }

    /** Ramka binarna (mikrofon) – pomijana przy zatorze, żeby nie rosło opóźnienie. */
    fun sendBin(b: ByteArray): Boolean {
        val w = ws ?: return false
        if (w.queueSize() > 64 * 1024) return false
        return w.send(b.toByteString())
    }

    private fun hello() = cmd("hello", "role" to "phone", "audio" to audio, "codec" to codec, "lite" to true, "maxFps" to 0.2, "name" to name)

    private fun open() {
        if (closed) return
        val url = base.replaceFirst("http", "ws") + "/ws"
        val req = Request.Builder().url(url).header("Cookie", "${Net.COOKIE}=$token").build()
        ws = Net.http.newWebSocket(req, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                if (webSocket !== ws) return
                up = true; backoff = 1000L
                hello()
                l.onLink(true, null)
            }
            override fun onMessage(webSocket: WebSocket, text: String) {
                if (webSocket !== ws) return
                try { l.onMessage(JSONObject(text)) } catch (_: Exception) {}
            }
            override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
                if (webSocket !== ws || bytes.size < 5) return
                if (bytes[0] == 0x41.toByte()) l.onAudio(bytes.toByteArray())
            }
            override fun onClosing(webSocket: WebSocket, code: Int, reason: String) { webSocket.close(1000, null) }
            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) { lost(webSocket, null, null) }
            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) { lost(webSocket, t, response) }
        })
    }

    private fun lost(w: WebSocket, t: Throwable?, r: Response?) {
        if (w !== ws) return
        ws = null
        val wasUp = up; up = false
        if (r?.code == 401) { l.onLink(false, NetErr.AUTH); l.onAuthLost(); return }
        if (closed) return
        l.onLink(false, if (t != null) Net.classify(t) else if (wasUp) NetErr.NO_CONN else null)
        try { sched.schedule({ open() }, backoff, TimeUnit.MILLISECONDS) } catch (_: Exception) {}
        backoff = minOf(5000L, backoff * 2)
    }
}
