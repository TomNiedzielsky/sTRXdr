package pl.sq9tn.strxdr.core

import org.junit.Assert.*
import org.junit.Test
import kotlin.math.*

class CodecTest {
    // koder IMA jak adpcm.go (serwer) – do sprawdzenia dekodera
    private fun imaEncode(pcm: ShortArray): ByteArray {
        val idxT = intArrayOf(-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8)
        val stepT = Codec::class.java.getDeclaredField("IMA_STEP").apply { isAccessible = true }.get(Codec) as IntArray
        val out = ByteArray(8 + (pcm.size + 1) / 2); out[0] = 'A'.code.toByte(); out[1] = 3
        var pred = 0; var idx = 0
        for ((i, s) in pcm.withIndex()) {
            var step = stepT[idx]; var diff = s - pred; var code = 0
            if (diff < 0) { code = 8; diff = -diff }
            var vd = step shr 3
            if (diff >= step) { code = code or 4; diff -= step; vd += step }
            step = step shr 1; if (diff >= step) { code = code or 2; diff -= step; vd += step }
            step = step shr 1; if (diff >= step) { code = code or 1; vd += step }
            pred = (if (code and 8 != 0) pred - vd else pred + vd).coerceIn(-32768, 32767)
            idx = (idx + idxT[code]).coerceIn(0, 88)
            if (i % 2 == 0) out[8 + i / 2] = code.toByte() else out[8 + i / 2] = (out[8 + i / 2].toInt() or (code shl 4)).toByte()
        }
        return out
    }

    private fun sine(n: Int, rate: Int, f: Double, a: Double) = ShortArray(n) { (a * sin(2 * PI * f * it / rate)).toInt().toShort() }

    private fun snr(a: ShortArray, b: ShortArray): Double {
        var s = 0.0; var e = 0.0
        for (i in a.indices) { s += a[i].toDouble().pow(2); e += (a[i] - b[i]).toDouble().pow(2) }
        return 10 * log10(s / max(e, 1.0))
    }

    @Test fun adpcmRoundTrip() {
        val x = sine(800, 8000, 700.0, 12000.0)
        val d = Codec.decode(imaEncode(x))!!
        assertEquals(8000, d.rate); assertEquals(800, d.pcm.size)
        assertTrue("SNR " + snr(x.copyOfRange(100, 800), d.pcm.copyOfRange(100, 800)), snr(x.copyOfRange(100, 800), d.pcm.copyOfRange(100, 800)) > 15)
    }

    @Test fun ulawRoundTrip() {
        for (v in listOf(0, 100, -100, 1000, -5000, 12000, -32000)) {
            val back = Codec.ulawToLin(Codec.linToUlaw(v)).toInt()
            assertTrue("$v -> $back", abs(back - v) <= max(16, abs(v) / 16))
        }
    }

    @Test fun pcmFrameAndMic() {
        val x = sine(320, 16000, 1000.0, 8000.0)
        val m = Codec.encodeMic(x, x.size, Codec.PCM16K, 258)
        assertEquals('M'.code.toByte(), m[0]); assertEquals(1.toByte(), m[1]); assertEquals(2.toByte(), m[2]); assertEquals(1.toByte(), m[3])
        val d = Codec.decode(m)!!
        assertEquals(16000, d.rate); assertArrayEquals(x, d.pcm)
        val u = Codec.encodeMic(x, x.size, Codec.ULAW8K, 0)
        assertEquals(4 + 160, u.size); assertEquals(8000, Codec.decode(u)!!.rate)
    }

    @Test fun softLimit() {
        assertEquals(0.5f, Codec.softLimit(0.5f), 0f)
        assertTrue(Codec.softLimit(5f) <= 1.0f); assertTrue(Codec.softLimit(-5f) >= -1.0f)
    }
}
