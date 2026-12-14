// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.annotation.SuppressLint
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import pl.sq9tn.strxdr.core.Codec
import kotlin.math.abs
import kotlin.math.log10

/**
 * Mikrofon telefonu do nadawania – natywny AudioRecord (działa po http w Tailscale/LAN, bez HTTPS).
 * 16 kHz mono, ramki 20 ms jako 'M' (PCM 16 kHz albo μ-law 8 kHz). Włączany tylko na czas PTT.
 */
class MicIn(private val sink: (ByteArray) -> Unit, private val level: (Float) -> Unit) {
    @Volatile private var run = false
    private var th: Thread? = null
    private var seq = 0

    @SuppressLint("MissingPermission")
    @Synchronized fun start(codec: Int): Boolean {
        if (run) return true
        val min = AudioRecord.getMinBufferSize(16000, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT)
        val rec = try {
            AudioRecord(MediaRecorder.AudioSource.VOICE_COMMUNICATION, 16000, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT, maxOf(min, 6400))
        } catch (_: Exception) { return false }
        if (rec.state != AudioRecord.STATE_INITIALIZED) { rec.release(); return false }
        run = true
        th = Thread({
            val buf = ShortArray(320)
            var lastLvl = 0L
            try {
                rec.startRecording()
                while (run) {
                    val n = rec.read(buf, 0, buf.size)
                    if (n <= 0) continue
                    sink(Codec.encodeMic(buf, n, codec, seq++))
                    val now = System.currentTimeMillis()
                    if (now - lastLvl > 100) {
                        lastLvl = now
                        var pk = 1; for (i in 0 until n) pk = maxOf(pk, abs(buf[i].toInt()))
                        level((20 * log10(pk / 32768.0)).toFloat())
                    }
                }
            } catch (_: Exception) {
            } finally {
                try { rec.stop() } catch (_: Exception) {}
                rec.release()
            }
        }, "strx-mic").apply { priority = Thread.MAX_PRIORITY; start() }
        return true
    }

    @Synchronized fun stop() { run = false; th = null }
}
