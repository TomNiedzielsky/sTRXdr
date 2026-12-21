// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.media.AudioManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.VibrationEffect
import android.os.Vibrator
import android.os.VibratorManager
import androidx.core.content.ContextCompat
import androidx.media.AudioAttributesCompat
import androidx.media.AudioFocusRequestCompat
import androidx.media.AudioManagerCompat
import org.json.JSONObject
import pl.sq9tn.strxdr.core.*
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * Serce aplikacji (jeden na proces): połączenie z sTRXdr, stan, odsłuch, mikrofon, PTT i wspólne sterowanie
 * dla panelu (WebView), powiadomienia/MediaSession, Android Auto i zegarka. Jedno miejsce = te same zasady bezpieczeństwa TX.
 */
object RadioCore : Session.Listener, PttController.Out {
    interface Listener {
        fun onState(s: RadioState) {}
        fun onEvent(code: String, detail: String) {}
    }

    lateinit var app: Context; private set
    @Volatile var state = RadioState(); private set
    @Volatile var profile: Profile? = null; private set
    @Volatile var connecting = false; private set
    @Volatile var lastErr: NetErr? = null; private set
    private var session: Session? = null
    private val listeners = CopyOnWriteArrayList<Listener>()
    private val io = Executors.newSingleThreadScheduledExecutor { r -> Thread(r, "strx-core").apply { isDaemon = true } }
    private val main = Handler(Looper.getMainLooper())
    private val tick = Executors.newSingleThreadScheduledExecutor { r -> Thread(r, "strx-ptt").apply { isDaemon = true; priority = Thread.MAX_PRIORITY } }
    val ptt = PttController(this)
    val audioOut = AudioOut()
    private var rxTail: java.util.concurrent.ScheduledFuture<*>? = null
    private val mic = MicIn({ b -> session?.sendBin(b) }, { db -> emit("mic", db.toString()) })

    var audioOn = false; private set
    val step: Int get() = Prefs.step
    /** Ostatnie powiadomienie z listy znaków; pokazywane w aucie i na zegarku przez ALERT_MS. */
    @Volatile var alert: SpotAlert? = null; private set
    @Volatile private var alertAt = 0L
    const val ALERT_MS = 20_000L
    fun freshAlert(): SpotAlert? = alert?.takeIf { System.currentTimeMillis() - alertAt < ALERT_MS }

    fun init(c: Context) {
        app = c.applicationContext
        audioOut.gain = Prefs.vol / 100f
        tick.scheduleWithFixedDelay({ try { ptt.tick() } catch (_: Exception) {} }, 150, 150, TimeUnit.MILLISECONDS)
        io.scheduleWithFixedDelay({ if (audioOn) emit("buf", audioOut.bufferedMs.toString()) }, 1, 1, TimeUnit.SECONDS)
    }

    fun addListener(l: Listener) { listeners.addIfAbsent(l) }
    fun removeListener(l: Listener) { listeners.remove(l) }
    private fun notifyState() { val s = state; listeners.forEach { try { it.onState(s) } catch (_: Exception) {} } }
    fun emit(code: String, detail: String = "") { listeners.forEach { try { it.onEvent(code, detail) } catch (_: Exception) {} } }

    private fun deviceName() = "sTRXdr Android (" + Build.MODEL.take(24) + ")"

    // ---------- połączenie ----------
    /** Łączy z profilem (wątek tła). done(null) = połączono, done(błąd) = nie. */
    fun connect(p: Profile, done: ((NetErr?) -> Unit)? = null) {
        io.execute {
            connecting = true; lastErr = null
            closeSession()
            var pr = p
            val err: NetErr? = try {
                val base = Net.probe(pr.addr)
                var tok = pr.token
                if (tok.isEmpty() || pr.base != base || !Net.authOk(base, tok)) tok = Net.login(base, pr.pin, deviceName())
                pr = pr.copy(base = base, token = tok)
                Prefs.saveProfile(pr); Prefs.currentId = pr.id
                profile = pr
                session = Session(base, tok, deviceName(), this).also { it.setAudioQuiet(audioOn); it.start() }
                null
            } catch (e: Exception) { Net.classify(e) }
            connecting = false; lastErr = err
            if (err != null) emit("connErr", err.name)
            main.post { done?.invoke(err) }
        }
    }

    /** Ostatni profil – dla Android Auto / zegarka, gdy aplikacja nie jest otwarta. */
    fun connectLastIfIdle() {
        if (session != null || connecting) return
        val p = Prefs.current() ?: return
        connect(p)
    }

    val connected: Boolean get() = session != null

    fun disconnect() {
        io.execute {
            ptt.releaseAll("disconnect")
            closeSession()
            setAudioInternal(false)
            profile = null
            state = RadioState(); notifyState()
            emit("disconnected")
        }
    }

    private fun closeSession() { session?.close(); session = null; state = state.copy(link = false) }

    private fun Session.setAudioQuiet(on: Boolean) { setAudio(on, if (Prefs.u8) Codec.ADPCM8K else Codec.PCM16K) }

    // ---------- Session.Listener ----------
    override fun onLink(up: Boolean, err: NetErr?) {
        state = state.copy(link = up)
        if (!up) {
            if (ptt.active) { ptt.releaseAll("link"); emit("txCut", "link") }
            lastErr = err
        }
        notifyState()
    }

    private var wasMine = false
    override fun onMessage(m: JSONObject) {
        val t = m.optString("type")
        val prev = state
        state = state.apply(m)
        ptt.maxSec = state.pttMaxSec
        SpotAlert.parse(m)?.let { alert = it; alertAt = System.currentTimeMillis(); AlertNotif.show(app, it); emit("alert", it.text()) }
        if (t == "toast") emit("toast", (m.optString("code") + " " + m.optString("detail")).trim())
        if (t == "toast" && m.optString("code") == "auth_lost") onAuthLost()
        // serwer wyłączył nasze PTT (watchdog, limit, SWR…) – puść lokalnie, mikrofon off
        val mine = state.mine
        if (wasMine && !mine && ptt.active) { ptt.releaseAll("server"); emit("txCut", state.pttReason) }
        wasMine = mine
        if (t == "status" || t == "config" || t == "ptt" || t == "hello" || prev != state) notifyState()
        syncRxMute()
    }

    override fun onAudio(frame: ByteArray) { if (audioOn) Codec.decode(frame)?.let { audioOut.push(it) } }

    override fun onAuthLost() {
        val p = profile ?: return
        connect(p.copy(token = ""))
    }

    // ---------- odsłuch ----------
    private var focusReq: AudioFocusRequestCompat? = null

    fun setAudio(on: Boolean) { io.execute { setAudioInternal(on) } }

    private fun setAudioInternal(on: Boolean) {
        if (on == audioOn) return
        audioOn = on
        val am = app.getSystemService(Context.AUDIO_SERVICE) as AudioManager
        if (on) {
            val fr = AudioFocusRequestCompat.Builder(AudioManagerCompat.AUDIOFOCUS_GAIN)
                .setAudioAttributes(AudioAttributesCompat.Builder().setUsage(AudioAttributesCompat.USAGE_MEDIA).setContentType(AudioAttributesCompat.CONTENT_TYPE_SPEECH).build())
                .setOnAudioFocusChangeListener { f -> if (f == AudioManager.AUDIOFOCUS_LOSS) setAudio(false) }.build()
            focusReq = fr
            AudioManagerCompat.requestAudioFocus(am, fr)
            audioOut.start()
            RadioService.ensureForeground(app)
        } else {
            audioOut.stop()
            focusReq?.let { AudioManagerCompat.abandonAudioFocusRequest(am, it) }; focusReq = null
        }
        session?.setAudioQuiet(on)
        emit("audio", on.toString())
        notifyState()
    }

    fun setVol(pct: Int) { Prefs.vol = pct.coerceIn(0, 500); audioOut.gain = Prefs.vol / 100f }
    fun setU8(on: Boolean) { Prefs.u8 = on; session?.setAudioQuiet(audioOn) }

    // ---------- strojenie (te same polecenia co m/: tune, mode, band) ----------
    private var tuneHz = 0L; private var tuneT = 0L; private var tunePend = 0L
    private fun curVfo(): Long = if (System.currentTimeMillis() - tuneT < 800 && tuneHz > 0) tuneHz else state.fa

    @Synchronized fun tuneTo(hz: Long) {
        if (!state.cat) { emit("tx", TxBlock.NO_CAT.name); return }
        tuneHz = hz.coerceIn(Radio.MIN_HZ, Radio.MAX_HZ); tuneT = System.currentTimeMillis()
        val first = tunePend == 0L
        tunePend = tuneHz
        state = state.copy(fa = tuneHz); notifyState()
        if (first) io.schedule({ synchronized(this) { if (tunePend > 0) { session?.cmd("tune", "hz" to tunePend, "src" to "android"); tunePend = 0 } } }, 60, TimeUnit.MILLISECONDS)
    }

    fun tuneSteps(n: Int) { if (n != 0) tuneTo(Radio.stepTune(curVfo(), step, n)) }

    fun setStep(hz: Int) { if (hz > 0 && hz != Prefs.step) { Prefs.step = hz; emit("step", hz.toString()); notifyState() } }
    fun stepDir(d: Int) = setStep(Radio.nextStep(step, d))

    fun band(code: String) { if (state.cat) session?.cmd("band", "value" to code) else emit("tx", TxBlock.NO_CAT.name) }
    fun bandStep(d: Int) = band(Radio.bandStep(curVfo(), d).code)

    /** Emisja jak przyciski m/: CW i DATA drugi raz przełączają stronę (CW-U↔CW-L, DATA-U↔DATA-L). */
    fun modeKey(v: String) {
        if (!state.cat) { emit("tx", TxBlock.NO_CAT.name); return }
        var c = v
        if (v == "3" && state.md == "3") c = "7" else if (v == "C" && state.md == "C") c = "8"
        session?.cmd("mode", "value" to c)
    }

    // ---------- PTT: tylko przytrzymanie ----------
    fun micAllowed() = ContextCompat.checkSelfPermission(app, Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED

    /** src: "screen" | "vol" | "watch". Zwraca false, gdy nadawanie zablokowane (powód w zdarzeniu "tx"). */
    fun pttPress(src: String, remote: Boolean = false): Boolean {
        state.txBlock()?.let { emit("tx", it.name); return false }
        if (!micAllowed()) { emit("tx", "MIC"); return false }
        ptt.press(src, remote)
        return true
    }
    fun pttBeat(src: String) = ptt.beat(src)
    fun pttRelease(src: String) = ptt.release(src)

    // odsłuch wyciszony przy własnym TX (onTx) oraz zawsze, gdy serwer zgłasza nadawanie (PTT lub radio TX) – także gdy PTT poszło inną drogą
    private var srvTx = false
    private fun syncRxMute() {
        val tx = state.onAir
        if (tx == srvTx) return
        srvTx = tx
        if (tx) { rxTail?.cancel(false); audioOut.muted = true }
        else if (!ptt.active && audioOut.muted) rxTail = tick.schedule({ audioOut.muted = false }, 100, TimeUnit.MILLISECONDS)
    }

    override fun sendPtt(on: Boolean) { session?.cmd("ptt", "on" to on) }
    override fun sendBeat() { session?.cmd("beat") }
    override fun onTx(on: Boolean, reason: String) {
        if (on) { rxTail?.cancel(false); audioOut.muted = true }
        else if (audioOut.muted) rxTail = tick.schedule({ audioOut.muted = false }, 100, TimeUnit.MILLISECONDS) // krótki ogon po puszczeniu PTT
        if (on) mic.start(if (Prefs.u8) Codec.ULAW8K else Codec.PCM16K) else mic.stop()
        vibrate(if (on) 35 else if (reason == "release") 15 else 400)
        emit("ptt", on.toString())
    }

    private fun vibrate(ms: Long) {
        try {
            val v = if (Build.VERSION.SDK_INT >= 31) (app.getSystemService(VibratorManager::class.java)).defaultVibrator
                    else @Suppress("DEPRECATION") app.getSystemService(Context.VIBRATOR_SERVICE) as Vibrator
            v.vibrate(VibrationEffect.createOneShot(ms, VibrationEffect.DEFAULT_AMPLITUDE))
        } catch (_: Exception) {}
    }

    // ---------- teksty wspólne ----------
    fun errText(c: Context, e: NetErr?, addr: String = ""): String = c.getString(when (e) {
        NetErr.DNS -> R.string.err_dns
        NetErr.NO_CONN -> if (Net.isTailscaleHost(addr) && !vpnOn(c)) R.string.err_ts_off else R.string.err_noconn
        NetErr.TIMEOUT -> if (Net.isTailscaleHost(addr) && !vpnOn(c)) R.string.err_ts_off else R.string.err_timeout
        NetErr.NOT_STRX -> R.string.err_not_strx
        NetErr.REMOTE_OFF -> R.string.err_remote_off
        NetErr.BAD_PIN -> R.string.err_bad_pin
        NetErr.LOCKED -> R.string.err_locked
        NetErr.AUTH -> R.string.err_auth
        else -> R.string.err_other
    })

    fun txText(c: Context, code: String): String = c.getString(when (code) {
        TxBlock.TX_OFF.name -> R.string.tx_off
        TxBlock.REMOTE_OFF.name -> R.string.tx_remote_off
        TxBlock.NO_CAT.name -> R.string.tx_no_cat
        TxBlock.NO_HOST.name -> R.string.tx_no_host
        TxBlock.NO_HOST_TX.name -> R.string.tx_no_host_tx
        "MIC" -> R.string.mic_needed
        else -> R.string.link_down
    })

    fun vpnOn(c: Context): Boolean = try {
        val cm = c.getSystemService(android.net.ConnectivityManager::class.java)
        cm.allNetworks.any { cm.getNetworkCapabilities(it)?.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN) == true }
    } catch (_: Exception) { true }
}
