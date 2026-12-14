// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

/**
 * PTT po stronie telefonu – TYLKO przytrzymanie. Kilka źródeł naraz (ekran, przycisk głośności, zegarek):
 * nadawanie trwa, dopóki choć jedno trzyma. Beat do sTRXdr co 150 ms (watchdog serwera 0,7–1,5 s i limit czasu TX).
 * Źródła zdalne (zegarek) muszą same przysyłać beat – brak przez [remoteTimeoutMs] = puszczenie.
 * Lokalny bezpiecznik: po maxSec + 2 s puszcza niezależnie od serwera.
 * Wątki: wszystkie metody synchronizowane; [tick] wołany co ~150 ms przez właściciela.
 */
class PttController(private val out: Out, private val clock: () -> Long = System::currentTimeMillis, private val remoteTimeoutMs: Long = 1000) {
    interface Out {
        fun sendPtt(on: Boolean)
        fun sendBeat()
        fun onTx(on: Boolean, reason: String)
    }

    private val holders = HashMap<String, Long>() // źródło → ostatni beat (Long.MAX_VALUE = lokalne, bez beatów)
    private var since = 0L
    var maxSec = 180
    val active: Boolean @Synchronized get() = holders.isNotEmpty()

    @Synchronized fun press(src: String, remote: Boolean = false): Boolean {
        val first = holders.isEmpty()
        holders[src] = if (remote) clock() else Long.MAX_VALUE
        if (first) { since = clock(); out.sendPtt(true); out.onTx(true, src) }
        return first
    }

    @Synchronized fun beat(src: String) { if (holders.containsKey(src) && holders[src] != Long.MAX_VALUE) holders[src] = clock() }

    @Synchronized fun release(src: String, reason: String = "release") {
        if (holders.remove(src) != null && holders.isEmpty()) { out.sendPtt(false); out.onTx(false, reason) }
    }

    @Synchronized fun releaseAll(reason: String) {
        if (holders.isEmpty()) return
        holders.clear(); out.sendPtt(false); out.onTx(false, reason)
    }

    /** Krok watchdoga (co ~150 ms): beat do serwera, wygasłe źródła zdalne, lokalny limit czasu. */
    @Synchronized fun tick() {
        if (holders.isEmpty()) return
        val now = clock()
        val dead = holders.filter { it.value != Long.MAX_VALUE && now - it.value > remoteTimeoutMs }.keys
        for (k in dead) holders.remove(k)
        if (holders.isEmpty()) { out.sendPtt(false); out.onTx(false, "watchdog"); return }
        if (now - since > (maxSec + 2) * 1000L) { holders.clear(); out.sendPtt(false); out.onTx(false, "limit"); return }
        out.sendBeat()
    }
}
