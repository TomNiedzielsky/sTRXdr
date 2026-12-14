// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import org.json.JSONObject

/** Migawka stanu z sTRXdr (wiadomości WebSocket "hello", "status", "config", "ptt"). */
data class RadioState(
    val link: Boolean = false,       // połączenie WebSocket z sTRXdr
    val clientId: String = "",
    val version: String = "",
    val cat: Boolean = false,        // radio (CAT) podłączone na komputerze
    val fa: Long = 0,
    val md: String = "",
    val sm: Int = 0,
    val po: Int = 0,
    val radioTx: Boolean = false,
    val pttOn: Boolean = false,
    val pttOwner: String = "",
    val pttSince: Long = 0,
    val pttMaxSec: Int = 180,
    val pttReason: String = "",
    val txEnabled: Boolean = false,  // config.tx.enabled – nadawanie z programu
    val remoteTx: Boolean = false,   // config.remote.allowTx – nadawanie z telefonu
    val audioHost: Boolean = true,   // okno sTRXdr na komputerze (źródło dźwięku)
    val hostTx: Boolean = true,      // wybrane wyjście do radia
) {
    val mine: Boolean get() = pttOn && clientId.isNotEmpty() && pttOwner == clientId
    val onAir: Boolean get() = pttOn || radioTx

    /** Powód blokady nadawania z telefonu (null = można nadawać). Kolejność jak txReason() w m/. */
    fun txBlock(): TxBlock? = when {
        !link -> TxBlock.NO_LINK
        !txEnabled -> TxBlock.TX_OFF
        !remoteTx -> TxBlock.REMOTE_OFF
        !cat -> TxBlock.NO_CAT
        !audioHost -> TxBlock.NO_HOST
        !hostTx -> TxBlock.NO_HOST_TX
        else -> null
    }

    fun apply(m: JSONObject): RadioState = when (m.optString("type")) {
        "hello" -> copy(clientId = m.optString("id", clientId), version = m.optString("version", version))
        "status" -> {
            var s = this
            m.optJSONObject("rig")?.let { r ->
                s = s.copy(cat = r.optBoolean("connected"), fa = r.optLong("fa", s.fa), md = r.optString("md", s.md),
                    sm = r.optInt("sm", 0), po = r.optInt("po", 0), radioTx = r.optInt("tx", 0) > 0 || r.optBoolean("radioTx"))
            }
            m.optJSONObject("ptt")?.let { s = s.withPtt(it) }
            m.optJSONObject("audio")?.let { a ->
                s = s.copy(audioHost = a.opt("host").let { it == null || (it != false && it != JSONObject.NULL) },
                    hostTx = a.opt("hostTx") != false)
            }
            if (m.has("version")) s = s.copy(version = m.optString("version"))
            s
        }
        "config" -> {
            val c = m.optJSONObject("config")
            if (c == null) this else copy(txEnabled = c.optJSONObject("tx")?.optBoolean("enabled") ?: false,
                remoteTx = c.optJSONObject("remote")?.optBoolean("allowTx") ?: false)
        }
        "ptt" -> m.optJSONObject("ptt")?.let { withPtt(it) } ?: this
        else -> this
    }

    private fun withPtt(p: JSONObject) = copy(pttOn = p.optBoolean("on"), pttOwner = p.optString("owner"),
        pttSince = p.optLong("since"), pttMaxSec = p.optInt("maxSec", 180).takeIf { it > 0 } ?: 180, pttReason = p.optString("reason"))
}

enum class TxBlock { NO_LINK, TX_OFF, REMOTE_OFF, NO_CAT, NO_HOST, NO_HOST_TX }
