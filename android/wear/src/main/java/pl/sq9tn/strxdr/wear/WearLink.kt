// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.wear

import android.content.Context
import android.os.Handler
import android.os.Looper
import com.google.android.gms.wearable.CapabilityClient
import com.google.android.gms.wearable.MessageClient
import com.google.android.gms.wearable.MessageEvent
import com.google.android.gms.wearable.Wearable
import org.json.JSONObject

/**
 * Łącze zegarek ↔ telefon (Wearable Data Layer). Zegarek co 5 s zgłasza się ("sub"), telefon odsyła stan (≤ 5/s).
 * Brak stanu > 12 s = brak telefonu. PTT: "ptt" on/off + "beat" co 150 ms (telefon puszcza po 1 s bez beatu).
 */
class WearLink(private val ctx: Context, private val onState: (WState) -> Unit) : MessageClient.OnMessageReceivedListener {
    private val mc = Wearable.getMessageClient(ctx)
    private val h = Handler(Looper.getMainLooper())
    @Volatile private var node: String? = null
    private var running = false
    var last = WState(); private set

    private val subTask = object : Runnable {
        override fun run() {
            if (!running) return
            if (node == null) findPhone() else send(JSONObject().put("c", "sub"))
            if (System.currentTimeMillis() - last.at > 12_000 && last.phone) { last = last.copy(phone = false); onState(last) }
            h.postDelayed(this, 5000)
        }
    }

    fun start() { running = true; mc.addListener(this); findPhone(); h.post(subTask) }
    fun stop() { running = false; h.removeCallbacks(subTask); mc.removeListener(this) }

    private fun findPhone() {
        Wearable.getCapabilityClient(ctx).getCapability("strxdr_phone", CapabilityClient.FILTER_REACHABLE)
            .addOnSuccessListener { ci ->
                node = (ci.nodes.firstOrNull { it.isNearby } ?: ci.nodes.firstOrNull())?.id
                if (node != null) send(JSONObject().put("c", "sub")) else { last = last.copy(phone = false, at = 0); onState(last) }
            }
    }

    fun send(j: JSONObject) { val n = node ?: return; mc.sendMessage(n, "/strxdr/cmd", j.toString().toByteArray()) }
    fun cmd(c: String, vararg kv: Pair<String, Any>) { val j = JSONObject().put("c", c); for ((k, v) in kv) j.put(k, v); send(j) }

    override fun onMessageReceived(ev: MessageEvent) {
        if (ev.path != "/strxdr/state") return
        node = ev.sourceNodeId
        try { last = WState.parse(ev.data, System.currentTimeMillis()); h.post { onState(last) } } catch (_: Exception) {}
    }
}
