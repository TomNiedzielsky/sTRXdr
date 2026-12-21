// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import org.json.JSONObject

/** Stacja z listy znaków pojawiła się w Clusterze (wiadomość "alert" z watch.go, 3.3.0). */
data class SpotAlert(val call: String, val hz: Long, val mode: String) {
    fun where() = Radio.fmtFreq(hz) + " MHz" + (if (mode.isEmpty()) "" else " · $mode")
    fun text() = call + " · " + where()

    companion object {
        fun parse(m: JSONObject): SpotAlert? {
            if (m.optString("type") != "alert") return null
            val c = m.optString("c"); val f = m.optLong("f")
            return if (c.isEmpty() || f <= 0) null else SpotAlert(c, f, m.optString("md"))
        }
    }
}
