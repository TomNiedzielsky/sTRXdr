// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import kotlin.math.roundToLong

/** Wspólne dane radia dla telefonu, Android Auto i zegarka (te same co w web/m/m.js). Aplikacja nie wysyła komend CAT – tylko polecenia sTRXdr. */
object Radio {
    val MODES = linkedMapOf("1" to "LSB", "2" to "USB", "3" to "CW-U", "4" to "FM", "5" to "AM", "6" to "RTTY-L", "7" to "CW-L",
        "8" to "DATA-L", "9" to "RTTY-U", "A" to "DATA-FM", "B" to "FM-N", "C" to "DATA-U", "D" to "AM-N", "E" to "PSK", "F" to "DATA-FM-N")
    /** Przyciski emisji jak na telefonie (m/): LSB, USB, CW, AM, FM, DATA. */
    val MODE_KEYS = listOf("1" to "LSB", "2" to "USB", "3" to "CW", "5" to "AM", "4" to "FM", "C" to "DATA")

    data class Band(val name: String, val code: String, val lo: Long, val hi: Long)
    val BANDS = listOf(
        Band("160", "00", 1_810_000, 2_000_000), Band("80", "01", 3_500_000, 3_800_000), Band("60", "02", 5_351_000, 5_367_000),
        Band("40", "03", 7_000_000, 7_200_000), Band("30", "04", 10_100_000, 10_150_000), Band("20", "05", 14_000_000, 14_350_000),
        Band("17", "06", 18_068_000, 18_168_000), Band("15", "07", 21_000_000, 21_450_000), Band("12", "08", 24_890_000, 24_990_000),
        Band("10", "09", 28_000_000, 29_700_000), Band("6", "10", 50_000_000, 52_000_000))

    val STEPS = intArrayOf(10, 50, 100, 500, 1000, 5000, 10000, 100000)
    const val MIN_HZ = 30_000L
    const val MAX_HZ = 75_000_000L

    fun stepLabel(hz: Int): String = if (hz >= 1000) "${hz / 1000} kHz" else "$hz Hz"

    fun fmtFreq(hz: Long): String {
        if (hz <= 0) return "—.———.———"
        val s = hz.toString().padStart(7, '0')
        return s.dropLast(6) + "." + s.takeLast(6).take(3) + "." + s.takeLast(3)
    }

    fun modeName(code: String?): String = MODES[code ?: ""] ?: "—"

    /** Krok VFO: zaokrąglenie do siatki kroku, potem ±n kroków (jak pokrętło w m/). */
    fun stepTune(cur: Long, step: Int, n: Int): Long {
        val st = step.coerceAtLeast(1).toLong()
        val base = (cur.toDouble() / st).roundToLong() * st
        return (base + n * st).coerceIn(MIN_HZ, MAX_HZ)
    }

    fun nextStep(step: Int, dir: Int): Int {
        val i = STEPS.indexOf(step).let { if (it < 0) STEPS.indexOfFirst { s -> s >= step }.coerceAtLeast(0) else it }
        return STEPS[(i + dir).coerceIn(0, STEPS.size - 1)]
    }

    fun bandOf(hz: Long): Band? = BANDS.firstOrNull { hz >= it.lo - 20_000 && hz <= it.hi + 20_000 }

    /** Następne/poprzednie pasmo względem bieżącej częstotliwości (poza pasmem: najbliższe w danym kierunku). */
    fun bandStep(hz: Long, dir: Int): Band {
        val cur = bandOf(hz)
        if (cur != null) return BANDS[(BANDS.indexOf(cur) + dir).coerceIn(0, BANDS.size - 1)]
        return if (dir > 0) BANDS.firstOrNull { it.lo > hz } ?: BANDS.last() else BANDS.lastOrNull { it.hi < hz } ?: BANDS.first()
    }

    /** S-metr 0–255 jak w m/: S9 ≈ 130, +60 dB ≈ 255. */
    fun sText(sm: Int): String {
        val v = sm.coerceAtLeast(0)
        return if (v <= 130) "S" + Math.round(v / 130.0 * 9) else "S9+" + Math.round((v - 130) / 125.0 * 60)
    }

    /** Wyszukiwanie głosowe (Android Auto): "20" → pasmo, "14.250"/"14250" → częstotliwość, "USB" → emisja. */
    data class Search(val hz: Long? = null, val band: String? = null, val mode: String? = null)
    fun parseSearch(q: String?): Search {
        val s = (q ?: "").uppercase()
        val mode = MODE_KEYS.firstOrNull { Regex("\\b" + it.second + "\\b").containsMatchIn(s) }?.first
        val num = Regex("(\\d+)(?:[.,](\\d+))?").find(s)
        if (num != null) {
            val (a, b) = num.destructured
            val v = (a + if (b.isNotEmpty()) ".$b" else "").toDoubleOrNull() ?: 0.0
            if (b.isEmpty()) BANDS.firstOrNull { it.name == a }?.let { return Search(band = it.code, mode = mode) }
            val hz = when { b.isNotEmpty() && v < 100 -> v * 1e6; v >= 1000 -> v * 1e3; else -> 0.0 }.toLong()
            if (hz in MIN_HZ..MAX_HZ) return Search(hz = hz, mode = mode)
        }
        return Search(mode = mode)
    }
}
