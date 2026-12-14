// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import pl.sq9tn.strxdr.core.Codec
import java.util.concurrent.LinkedBlockingDeque
import java.util.concurrent.TimeUnit

/**
 * Odtwarzacz odbioru: kolejka ramek z sTRXdr → AudioTrack (8 lub 16 kHz mono).
 * Bufor startowy ~140 ms (sieć komórkowa), górny limit ~500 ms (nadmiar odrzucany, żeby opóźnienie nie rosło).
 * Głośność 0–500 % z miękkim ogranicznikiem jak w przeglądarce (bez przesterowania).
 */
class AudioOut {
    private val q = LinkedBlockingDeque<Codec.Decoded>()
    private val queued = java.util.concurrent.atomic.AtomicInteger() // próbki w kolejce
    @Volatile private var rate = 16000
    @Volatile var gain = 2f
    @Volatile private var trk: AudioTrack? = null
    /** Odsłuch wyciszony na czas własnego nadawania: tylko wzmocnienie 0/1 na AudioTrack (także już zapisane próbki), bez zatrzymywania strumienia. */
    @Volatile var muted = false
        set(v) { field = v; applyMute() }
    private fun applyMute() { try { trk?.setVolume(if (muted) 0f else 1f) } catch (_: Exception) {} }
    @Volatile private var run = false
    @Volatile var underruns = 0; private set
    private var th: Thread? = null

    val bufferedMs: Int get() = queued.get() * 1000 / rate.coerceAtLeast(1)

    @Synchronized fun start() {
        if (run) return
        run = true
        th = Thread({ loop() }, "strx-audio").apply { priority = Thread.MAX_PRIORITY; start() }
    }

    @Synchronized fun stop() {
        run = false
        th?.interrupt(); th = null
        q.clear(); queued.set(0)
    }

    fun push(d: Codec.Decoded) {
        if (!run || d.pcm.isEmpty()) return
        rate = d.rate
        q.offer(d); queued.addAndGet(d.pcm.size)
        while (queued.get() > d.rate / 2) { val x = q.poll() ?: break; queued.addAndGet(-x.pcm.size) } // > 500 ms – odrzuć najstarsze
    }

    private fun mk(r: Int): AudioTrack {
        val min = AudioTrack.getMinBufferSize(r, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_16BIT)
        return AudioTrack.Builder()
            .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build())
            .setAudioFormat(AudioFormat.Builder().setSampleRate(r).setChannelMask(AudioFormat.CHANNEL_OUT_MONO).setEncoding(AudioFormat.ENCODING_PCM_16BIT).build())
            .setBufferSizeInBytes(maxOf(min, r / 5 * 2)).setTransferMode(AudioTrack.MODE_STREAM).build()
    }

    private fun loop() {
        var tr: AudioTrack? = null
        var trRate = 0
        var primed = false
        try {
            while (run) {
                if (!primed) { // bufor startowy
                    if (bufferedMs < 140) { Thread.sleep(10); continue }
                    primed = true
                }
                val d = q.poll(250, TimeUnit.MILLISECONDS)
                if (d == null) { primed = false; underruns++; continue }
                queued.addAndGet(-d.pcm.size)
                if (tr == null || trRate != d.rate) { trk = null; tr?.release(); tr = mk(d.rate); trRate = d.rate; tr.play(); trk = tr; applyMute() }
                val g = if (muted) 0f else gain
                val out = ShortArray(d.pcm.size)
                for (i in out.indices) out[i] = (Codec.softLimit(d.pcm[i] / 32768f * g) * 32767f).toInt().toShort()
                tr.write(out, 0, out.size)
            }
        } catch (_: InterruptedException) {
        } finally {
            try { tr?.stop() } catch (_: Exception) {}
            trk = null
            tr?.release()
        }
    }
}
