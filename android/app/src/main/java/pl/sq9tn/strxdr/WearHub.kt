// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.content.Context
import android.os.Handler
import android.os.Looper
import com.google.android.gms.wearable.MessageEvent
import com.google.android.gms.wearable.Wearable
import com.google.android.gms.wearable.WearableListenerService
import org.json.JSONObject
import pl.sq9tn.strxdr.core.RadioState
import java.util.concurrent.ConcurrentHashMap

/**
 * Most do zegarka Wear OS (Wearable Data Layer, przez telefon – zegarek nie ma Tailscale).
 * Zegarek → "/strxdr/cmd" (JSON), telefon → "/strxdr/state" do zegarków, które zgłosiły się w ostatnich 20 s.
 * PTT z zegarka: źródło "watch" z własnym beatem co 150 ms; brak beatu > 1 s = puszczenie (PttController).
 */
object WearHub : RadioCore.Listener {
    const val CMD = "/strxdr/cmd"
    const val STATE = "/strxdr/state"
    private val subs = ConcurrentHashMap<String, Long>()
    private val h = Handler(Looper.getMainLooper())
    private var pending = false
    private var why = ""
    private var alert = ""

    fun onCmd(c: Context, node: String, j: JSONObject) {
        subs[node] = System.currentTimeMillis()
        when (j.optString("c")) {
            "sub" -> RadioCore.connectLastIfIdle()
            "tune" -> RadioCore.tuneSteps(j.optInt("n"))
            "step" -> RadioCore.setStep(j.optInt("v"))
            "stepDir" -> RadioCore.stepDir(j.optInt("d"))
            "band" -> RadioCore.band(j.optString("v"))
            "bandStep" -> RadioCore.bandStep(j.optInt("d"))
            "mode" -> RadioCore.modeKey(j.optString("v"))
            "audio" -> { RadioCore.setAudio(j.optBoolean("on")) }
            "ptt" -> if (j.optBoolean("on")) RadioCore.pttPress("watch", remote = true) else RadioCore.pttRelease("watch")
            "beat" -> { RadioCore.pttBeat("watch"); return }
        }
        push(c)
    }

    override fun onState(s: RadioState) { schedule() }
    override fun onEvent(code: String, detail: String) {
        if (code == "tx") why = detail
        if (code == "txCut") why = "CUT"
        if (code == "alert") alert = detail
        if (code in setOf("tx", "txCut", "step", "audio", "ptt", "disconnected", "connErr", "alert")) schedule()
    }

    private fun schedule() {
        if (subs.isEmpty() || pending) return
        pending = true
        h.postDelayed({ pending = false; push(RadioCore.app) }, 200)
    }

    fun push(c: Context) {
        val now = System.currentTimeMillis()
        subs.entries.removeIf { now - it.value > 20_000 }
        if (subs.isEmpty()) return
        val s = RadioCore.state
        val j = JSONObject().put("link", s.link).put("conn", RadioCore.connecting).put("cat", s.cat).put("fa", s.fa).put("md", s.md)
            .put("sm", s.sm).put("po", s.po).put("tx", s.onAir).put("mine", s.mine).put("since", s.pttSince).put("max", s.pttMaxSec)
            .put("step", RadioCore.step).put("audio", RadioCore.audioOn).put("block", s.txBlock()?.name ?: "")
            .put("prof", RadioCore.profile?.title ?: (Prefs.current()?.title ?: "")).put("hasProf", Prefs.current() != null).put("why", why).put("alert", alert)
        why = ""; alert = ""
        val b = j.toString().toByteArray()
        val mc = Wearable.getMessageClient(c)
        for (n in subs.keys) try { mc.sendMessage(n, STATE, b) } catch (_: Exception) {}
    }
}

/** Odbiór poleceń z zegarka (GMS budzi tę usługę także, gdy aplikacja jest w tle). */
class WearListener : WearableListenerService() {
    override fun onMessageReceived(ev: MessageEvent) {
        if (ev.path != WearHub.CMD) return
        val j = try { JSONObject(String(ev.data)) } catch (_: Exception) { return }
        WearHub.onCmd(applicationContext, ev.sourceNodeId, j)
    }
}
