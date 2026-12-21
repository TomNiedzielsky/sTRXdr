// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.wear

import org.json.JSONObject

/** Stan wysyłany przez telefon (WearHub) – "/strxdr/state". */
data class WState(
    val phone: Boolean = false, val link: Boolean = false, val conn: Boolean = false, val cat: Boolean = false,
    val fa: Long = 0, val md: String = "", val sm: Int = 0, val po: Int = 0, val tx: Boolean = false, val mine: Boolean = false,
    val since: Long = 0, val max: Int = 180, val step: Int = 100, val audio: Boolean = false, val block: String = "",
    val prof: String = "", val hasProf: Boolean = false, val why: String = "", val at: Long = 0,
    val alert: String = "", // stacja z listy znaków (3.3.0)
) {
    companion object {
        fun parse(b: ByteArray, now: Long): WState {
            val j = JSONObject(String(b))
            return WState(true, j.optBoolean("link"), j.optBoolean("conn"), j.optBoolean("cat"), j.optLong("fa"), j.optString("md"),
                j.optInt("sm"), j.optInt("po"), j.optBoolean("tx"), j.optBoolean("mine"), j.optLong("since"), j.optInt("max", 180),
                j.optInt("step", 100), j.optBoolean("audio"), j.optString("block"), j.optString("prof"), j.optBoolean("hasProf"), j.optString("why"), now, j.optString("alert"))
        }
    }
}
