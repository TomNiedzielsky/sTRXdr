// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

/** Ramki audio sTRXdr (jak web/audio.js): [typ 'A'|'M', kodek, seq lo, seq hi, dane…]. */
object Codec {
    const val PCM16K = 1
    const val ULAW8K = 2
    const val ADPCM8K = 3

    class Decoded(val rate: Int, val pcm: ShortArray)

    private val ULAW = ShortArray(256).also { t ->
        for (i in 0 until 256) {
            val u = i.inv() and 0xff
            val sign = u and 0x80; val exp = (u shr 4) and 7; val mant = u and 15
            var v = ((mant shl 3) + 0x84) shl exp; v -= 0x84
            t[i] = (if (sign != 0) -v else v).coerceIn(-32768, 32767).toShort()
        }
    }

    fun ulawToLin(u: Int): Short = ULAW[u and 0xff]

    fun linToUlaw(s0: Int): Int {
        val bias = 0x84; val clip = 32635
        var sign = 0; var v = s0
        if (v < 0) { v = -v; sign = 0x80 }
        if (v > clip) v = clip
        v += bias
        var exp = 7; var m = 0x4000
        while ((v and m) == 0 && exp > 0) { m = m shr 1; exp-- }
        val mant = (v shr (exp + 3)) and 15
        return (sign or (exp shl 4) or mant).inv() and 0xff
    }

    private val IMA_IDX = intArrayOf(-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8)
    private val IMA_STEP = intArrayOf(7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
        130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
        1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
        12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767)

    /** IMA ADPCM 8 kHz: bajty 4–5 predyktor (LE), 6 indeks, od 8 nible (młodszy pierwszy). */
    fun adpcmDecode(b: ByteArray): ShortArray {
        if (b.size < 8) return ShortArray(0)
        var pred = ((b[4].toInt() and 0xff) or ((b[5].toInt() and 0xff) shl 8)).toShort().toInt()
        var idx = minOf(88, b[6].toInt() and 0xff)
        val n = (b.size - 8) * 2
        val out = ShortArray(n)
        for (i in 0 until n) {
            val nib = ((b[8 + (i shr 1)].toInt() and 0xff) shr ((i and 1) * 4)) and 15
            val step = IMA_STEP[idx]
            var d = step shr 3
            if (nib and 4 != 0) d += step
            if (nib and 2 != 0) d += step shr 1
            if (nib and 1 != 0) d += step shr 2
            pred += if (nib and 8 != 0) -d else d
            pred = pred.coerceIn(-32768, 32767)
            idx = (idx + IMA_IDX[nib]).coerceIn(0, 88)
            out[i] = pred.toShort()
        }
        return out
    }

    fun decode(b: ByteArray): Decoded? {
        if (b.size < 5) return null
        return when (b[1].toInt()) {
            ADPCM8K -> Decoded(8000, adpcmDecode(b))
            ULAW8K -> Decoded(8000, ShortArray(b.size - 4) { ulawToLin(b[4 + it].toInt()) })
            else -> {
                val n = (b.size - 4) / 2
                Decoded(16000, ShortArray(n) { ((b[4 + 2 * it].toInt() and 0xff) or (b[5 + 2 * it].toInt() shl 8)).toShort() })
            }
        }
    }

    /** Ramka mikrofonu 'M' z PCM 16 kHz; kodek 2 = μ-law 8 kHz (uśrednianie par próbek jak w przeglądarce). */
    fun encodeMic(pcm: ShortArray, n: Int, codec: Int, seq: Int): ByteArray {
        if (codec == ULAW8K) {
            val m = n / 2
            val b = ByteArray(4 + m)
            b[0] = 'M'.code.toByte(); b[1] = ULAW8K.toByte(); b[2] = seq.toByte(); b[3] = (seq shr 8).toByte()
            for (i in 0 until m) b[4 + i] = linToUlaw((pcm[2 * i] + pcm[2 * i + 1]) shr 1).toByte()
            return b
        }
        val b = ByteArray(4 + n * 2)
        b[0] = 'M'.code.toByte(); b[1] = PCM16K.toByte(); b[2] = seq.toByte(); b[3] = (seq shr 8).toByte()
        for (i in 0 until n) { val s = pcm[i].toInt(); b[4 + 2 * i] = s.toByte(); b[5 + 2 * i] = (s shr 8).toByte() }
        return b
    }

    /** Miękki ogranicznik jak softLim w web/dsp-worklet.js (powyżej 0,85 łagodne nasycenie). */
    fun softLimit(v: Float): Float = when {
        v > 0.85f -> 0.85f + kotlin.math.tanh((v - 0.85f) / 0.15f) * 0.15f
        v < -0.85f -> -0.85f + kotlin.math.tanh((v + 0.85f) / 0.15f) * 0.15f
        else -> v
    }
}
