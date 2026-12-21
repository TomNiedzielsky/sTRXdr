// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.BitmapFactory
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.support.v4.media.MediaBrowserCompat
import android.support.v4.media.MediaDescriptionCompat
import android.support.v4.media.MediaMetadataCompat
import android.support.v4.media.session.MediaSessionCompat
import android.support.v4.media.session.PlaybackStateCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import androidx.media.MediaBrowserServiceCompat
import pl.sq9tn.strxdr.core.MediaClients
import pl.sq9tn.strxdr.core.Radio
import pl.sq9tn.strxdr.core.RadioState

/**
 * Usługa pierwszoplanowa: odsłuch przy wygaszonym ekranie, powiadomienie z przyciskami, MediaSession
 * (zwykłe smartwatche i ekran blokady: następny/poprzedni = VFO ± krok, play/pauza = odsłuch)
 * oraz Android Auto (MediaBrowserService: lista kroków, pasm i emisji; akcje Krok ±, Pasmo ±). Bez nadawania w aucie.
 */
class RadioService : MediaBrowserServiceCompat(), RadioCore.Listener {
    private lateinit var ms: MediaSessionCompat
    private val h = Handler(Looper.getMainLooper())
    private var pending = false
    private var lastNotif = 0L
    private var lastStep = 0
    private var fg = false

    override fun onCreate() {
        super.onCreate()
        instance = this
        ms = MediaSessionCompat(this, "sTRXdr").apply {
            setCallback(cb)
            setSessionActivity(PendingIntent.getActivity(this@RadioService, 0, Intent(this@RadioService, PanelActivity::class.java), PendingIntent.FLAG_IMMUTABLE))
            isActive = true
        }
        sessionToken = ms.sessionToken
        RadioCore.addListener(this)
        update(true)
    }

    override fun onDestroy() {
        RadioCore.removeListener(this)
        ms.isActive = false; ms.release()
        instance = null
        super.onDestroy()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        goForeground()
        when (intent?.action) {
            ACT_UP -> RadioCore.tuneSteps(1)
            ACT_DN -> RadioCore.tuneSteps(-1)
            ACT_AUDIO -> RadioCore.setAudio(!RadioCore.audioOn)
            ACT_STOP -> { RadioCore.disconnect(); stopFg(); stopSelf() }
            else -> androidx.media.session.MediaButtonReceiver.handleIntent(ms, intent)
        }
        return START_NOT_STICKY
    }

    private fun goForeground() {
        val mic = RadioCore.micAllowed()
        val types = if (Build.VERSION.SDK_INT >= 30) ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK or (if (mic) ServiceInfo.FOREGROUND_SERVICE_TYPE_MICROPHONE else 0) else 0
        try { ServiceCompat.startForeground(this, NID, notif(RadioCore.state), types); fg = true }
        catch (_: Exception) {
            try { ServiceCompat.startForeground(this, NID, notif(RadioCore.state), if (Build.VERSION.SDK_INT >= 29) ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK else 0); fg = true } catch (_: Exception) {}
        }
    }

    private fun stopFg() { ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE); fg = false }

    // ---------- stan → MediaSession / powiadomienie (dławione) ----------
    override fun onState(s: RadioState) { h.post { update(false) } }
    override fun onEvent(code: String, detail: String) {
        if (code == "disconnected") h.post { update(true); stopFg() }
        if (code == "step" || code == "audio") h.post { update(true) }
        if (code == "alert") { h.post { update(true) }; h.postDelayed({ update(true) }, RadioCore.ALERT_MS + 500) } // auto, ekran blokady
    }

    private fun update(now: Boolean) {
        if (!now) { if (pending) return; pending = true; h.postDelayed({ pending = false; update(true) }, 250); return }
        val s = RadioCore.state
        ms.setPlaybackState(playback(s))
        ms.setMetadata(meta(s))
        if (RadioCore.step != lastStep) { lastStep = RadioCore.step; notifyChildrenChanged(ID_STEPS); notifyChildrenChanged(ID_ROOT) }
        val t = System.currentTimeMillis()
        if (fg && t - lastNotif > 1000) {
            lastNotif = t
            try { ContextCompat.getSystemService(this, android.app.NotificationManager::class.java)?.notify(NID, notif(s)) } catch (_: Exception) {}
        }
    }

    private fun line1(s: RadioState) = Radio.fmtFreq(s.fa) + " MHz"
    private fun line2(s: RadioState): String = when {
        !s.link -> getString(R.string.link_down)
        s.onAir -> getString(R.string.on_air)
        RadioCore.freshAlert() != null -> "🔔 " + RadioCore.freshAlert()?.text().orEmpty()
        else -> Radio.modeName(s.md) + " · " + Radio.sText(s.sm) + " · " + getString(R.string.step) + " " + Radio.stepLabel(RadioCore.step)
    }

    private fun meta(s: RadioState): MediaMetadataCompat = MediaMetadataCompat.Builder()
        .putString(MediaMetadataCompat.METADATA_KEY_TITLE, line1(s))
        .putString(MediaMetadataCompat.METADATA_KEY_DISPLAY_TITLE, line1(s))
        .putString(MediaMetadataCompat.METADATA_KEY_ARTIST, line2(s))
        .putString(MediaMetadataCompat.METADATA_KEY_DISPLAY_SUBTITLE, line2(s))
        .putString(MediaMetadataCompat.METADATA_KEY_ALBUM, "sTRXdr · " + (RadioCore.profile?.title ?: ""))
        .putBitmap(MediaMetadataCompat.METADATA_KEY_ART, art)
        .putLong(MediaMetadataCompat.METADATA_KEY_DURATION, -1)
        .build()

    private val art by lazy { BitmapFactory.decodeResource(resources, R.drawable.art) }

    private fun playback(s: RadioState): PlaybackStateCompat {
        val b = PlaybackStateCompat.Builder()
            .setActions(PlaybackStateCompat.ACTION_PLAY or PlaybackStateCompat.ACTION_PAUSE or PlaybackStateCompat.ACTION_PLAY_PAUSE or
                PlaybackStateCompat.ACTION_STOP or PlaybackStateCompat.ACTION_SKIP_TO_NEXT or PlaybackStateCompat.ACTION_SKIP_TO_PREVIOUS or
                PlaybackStateCompat.ACTION_FAST_FORWARD or PlaybackStateCompat.ACTION_REWIND or PlaybackStateCompat.ACTION_PLAY_FROM_MEDIA_ID or PlaybackStateCompat.ACTION_PLAY_FROM_SEARCH)
            .addCustomAction(CA_STEP_DN, getString(R.string.step_dn), R.drawable.ic_step_dn)
            .addCustomAction(CA_STEP_UP, getString(R.string.step_up), R.drawable.ic_step_up)
            .addCustomAction(CA_BAND_DN, getString(R.string.band_dn), R.drawable.ic_band_dn)
            .addCustomAction(CA_BAND_UP, getString(R.string.band_up), R.drawable.ic_band_up)
        if (Prefs.current() == null || (!s.link && !RadioCore.connecting && RadioCore.lastErr != null)) {
            b.setState(PlaybackStateCompat.STATE_ERROR, 0, 0f).setErrorMessage(PlaybackStateCompat.ERROR_CODE_APP_ERROR,
                if (Prefs.current() == null) getString(R.string.no_profile) else RadioCore.errText(this@RadioService, RadioCore.lastErr, Prefs.current()?.addr ?: ""))
        } else b.setState(if (RadioCore.audioOn) PlaybackStateCompat.STATE_PLAYING else PlaybackStateCompat.STATE_PAUSED, PlaybackStateCompat.PLAYBACK_POSITION_UNKNOWN, 1f)
        return b.build()
    }

    private fun pi(act: String, rc: Int): PendingIntent =
        PendingIntent.getService(this, rc, Intent(this, RadioService::class.java).setAction(act), PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)

    private fun notif(s: RadioState): Notification {
        val open = PendingIntent.getActivity(this, 0, Intent(this, PanelActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        return NotificationCompat.Builder(this, StrxApp.CHANNEL)
            .setSmallIcon(R.drawable.ic_stat)
            .setContentTitle(line1(s)).setContentText(line2(s))
            .setContentIntent(open).setOngoing(true).setOnlyAlertOnce(true).setShowWhen(false)
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
            .setColor(0xffffb23f.toInt())
            .addAction(R.drawable.ic_prev, getString(R.string.step_dn), pi(ACT_DN, 1))
            .addAction(if (RadioCore.audioOn) R.drawable.ic_pause else R.drawable.ic_play, getString(R.string.rx_audio), pi(ACT_AUDIO, 2))
            .addAction(R.drawable.ic_next, getString(R.string.step_up), pi(ACT_UP, 3))
            .addAction(R.drawable.ic_close, getString(R.string.disconnect), pi(ACT_STOP, 4))
            .setStyle(androidx.media.app.NotificationCompat.MediaStyle().setMediaSession(ms.sessionToken).setShowActionsInCompactView(0, 1, 2))
            .build()
    }

    // ---------- sterowanie z zegarka / auta / ekranu blokady ----------
    private val cb = object : MediaSessionCompat.Callback() {
        override fun onPlay() { RadioCore.connectLastIfIdle(); RadioCore.setAudio(true); goForeground() }
        override fun onPause() = RadioCore.setAudio(false)
        override fun onStop() = RadioCore.setAudio(false)
        override fun onSkipToNext() = RadioCore.tuneSteps(1)
        override fun onSkipToPrevious() = RadioCore.tuneSteps(-1)
        override fun onFastForward() = RadioCore.tuneSteps(10)
        override fun onRewind() = RadioCore.tuneSteps(-10)
        override fun onCustomAction(action: String, extras: Bundle?) {
            when (action) {
                CA_STEP_DN -> RadioCore.stepDir(-1)
                CA_STEP_UP -> RadioCore.stepDir(1)
                CA_BAND_DN -> RadioCore.bandStep(-1)
                CA_BAND_UP -> RadioCore.bandStep(1)
            }
        }
        override fun onPlayFromSearch(query: String?, extras: Bundle?) {
            val q = Radio.parseSearch(query)
            onPlay()
            q.band?.let { RadioCore.band(it) }
            q.hz?.let { RadioCore.tuneTo(it) }
            q.mode?.let { RadioCore.modeKey(it) }
        }
        override fun onPlayFromMediaId(id: String, extras: Bundle?) {
            val v = id.substringAfter(':')
            when {
                id == ID_RX -> onPlay()
                id.startsWith("step:") -> RadioCore.setStep(v.toIntOrNull() ?: return)
                id.startsWith("band:") -> RadioCore.band(v)
                id.startsWith("mode:") -> RadioCore.modeKey(v)
            }
            if (!RadioCore.audioOn && id != ID_RX) onPlay()
        }
    }

    // ---------- Android Auto: drzewo przeglądania ----------
    // 3.0.5: tylko Android Auto, system i nasza aplikacja (MediaClients); inne aplikacje – odmowa (null).
    override fun onGetRoot(clientPackageName: String, clientUid: Int, rootHints: Bundle?): BrowserRoot? {
        if (!MediaClients.allowed(clientPackageName, clientUid, android.os.Process.myUid())) {
            Log.w("sTRXdr", "MediaBrowser: odmowa dla $clientPackageName")
            return null
        }
        RadioCore.connectLastIfIdle()
        return BrowserRoot(ID_ROOT, Bundle().apply { putBoolean("android.media.browse.CONTENT_STYLE_SUPPORTED", true); putInt("android.media.browse.CONTENT_STYLE_PLAYABLE_HINT", 1); putInt("android.media.browse.CONTENT_STYLE_BROWSABLE_HINT", 1) })
    }

    private fun item(id: String, title: String, sub: String?, playable: Boolean) = MediaBrowserCompat.MediaItem(
        MediaDescriptionCompat.Builder().setMediaId(id).setTitle(title).setSubtitle(sub).build(),
        if (playable) MediaBrowserCompat.MediaItem.FLAG_PLAYABLE else MediaBrowserCompat.MediaItem.FLAG_BROWSABLE)

    override fun onLoadChildren(parentId: String, result: Result<MutableList<MediaBrowserCompat.MediaItem>>) {
        val st = RadioCore.step
        val l: MutableList<MediaBrowserCompat.MediaItem> = when (parentId) {
            ID_ROOT -> mutableListOf(
                item(ID_RX, getString(R.string.rx_audio), Radio.fmtFreq(RadioCore.state.fa) + " MHz", true),
                item(ID_STEPS, getString(R.string.steps), Radio.stepLabel(st), false),
                item(ID_BANDS, getString(R.string.bands), null, false),
                item(ID_MODES, getString(R.string.modes), null, false))
            ID_STEPS -> Radio.STEPS.map { item("step:$it", Radio.stepLabel(it), if (it == st) "✓" else null, true) }.toMutableList()
            ID_BANDS -> Radio.BANDS.map { item("band:" + it.code, it.name + " m", Radio.fmtFreq(it.lo) + " – " + Radio.fmtFreq(it.hi), true) }.toMutableList()
            ID_MODES -> Radio.MODE_KEYS.map { item("mode:" + it.first, it.second, null, true) }.toMutableList()
            else -> mutableListOf()
        }
        result.sendResult(l)
    }

    companion object {
        @Volatile var instance: RadioService? = null
        const val NID = 7101
        const val ACT_UP = "up"; const val ACT_DN = "dn"; const val ACT_AUDIO = "audio"; const val ACT_STOP = "stop"; const val ACT_START = "start"
        const val CA_STEP_DN = "step_dn"; const val CA_STEP_UP = "step_up"; const val CA_BAND_DN = "band_dn"; const val CA_BAND_UP = "band_up"
        const val ID_ROOT = "root"; const val ID_RX = "rx"; const val ID_STEPS = "steps"; const val ID_BANDS = "bands"; const val ID_MODES = "modes"

        /** Start usługi pierwszoplanowej (z aktywności albo przy włączeniu odsłuchu). W tle Android może odmówić – wtedy cicho. */
        fun ensureForeground(c: Context) {
            try { ContextCompat.startForegroundService(c, Intent(c, RadioService::class.java).setAction(ACT_START)) } catch (_: Exception) {}
        }
    }
}
