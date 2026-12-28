// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.Manifest
import android.annotation.SuppressLint
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.view.Gravity
import android.view.KeyEvent
import android.view.View
import android.view.WindowManager
import android.webkit.*
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.OnBackPressedCallback
import androidx.appcompat.app.AppCompatActivity
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import org.json.JSONArray
import org.json.JSONObject
import pl.sq9tn.strxdr.core.Radio

/**
 * Panel: natywna powłoka + WebView z widokiem telefonu sTRXdr (/m/) – to samo widmo, wodospad, DX, log co w przeglądarce (DRY).
 * Most JS „STRXApp” (web/m/mapp.js) przekazuje do natywnej części: odsłuch (usługa w tle), PTT (natywny mikrofon, bez HTTPS),
 * krok strojenia (wspólny z Android Auto i zegarkiem), język i motyw. PTT także przyciskiem głośności – tylko przytrzymanie.
 */
class PanelActivity : AppCompatActivity(), RadioCore.Listener {
    private lateinit var web: WebView
    private lateinit var overlay: LinearLayout
    private lateinit var overlayText: TextView
    private var base = ""
    private val volDown = HashSet<Int>()

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val p = RadioCore.profile
        if (p == null || p.base.isEmpty()) { startActivity(Intent(this, MainActivity::class.java)); finish(); return }
        base = p.base
        web = WebView(this)
        web.setBackgroundColor(ContextCompat.getColor(this, R.color.bg))
        overlay = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL; gravity = Gravity.CENTER; setPadding(48, 48, 48, 48)
            setBackgroundColor(ContextCompat.getColor(this@PanelActivity, R.color.bg)); visibility = View.GONE
        }
        overlayText = TextView(this).apply { setTextColor(ContextCompat.getColor(this@PanelActivity, R.color.txt)); textSize = 16f; gravity = Gravity.CENTER }
        overlay.addView(overlayText)
        overlay.addView(Button(this).apply { setText(R.string.retry); setOnClickListener { reconnect() } })
        overlay.addView(Button(this).apply { setText(R.string.profiles); setOnClickListener { toProfiles(false) } })
        setContentView(FrameLayout(this).apply { addView(web); addView(this@PanelActivity.overlay); fitBars() })

        with(web.settings) {
            javaScriptEnabled = true; domStorageEnabled = true; mediaPlaybackRequiresUserGesture = false
            cacheMode = WebSettings.LOAD_DEFAULT
            userAgentString = userAgentString + " sTRXdrApp/" + BuildConfig.VERSION_NAME
        }
        web.addJavascriptInterface(Bridge(), "STRXApp")
        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, req: WebResourceRequest): Boolean {
                val u = req.url.toString()
                if (u.startsWith(base)) {
                    if (req.url.path?.startsWith("/login.html") == true) { reconnect(); return true }
                    return false
                }
                try { startActivity(Intent(Intent.ACTION_VIEW, req.url)) } catch (_: Exception) {}
                return true
            }
            override fun onPageStarted(view: WebView, url: String, favicon: android.graphics.Bitmap?) {
                if (Uri.parse(url).path?.startsWith("/login.html") == true) { view.stopLoading(); reconnect() }
            }
            override fun onPageFinished(view: WebView, url: String) {
                if (Uri.parse(url).path?.startsWith("/m") == true) view.evaluateJavascript(APP_JS, null)
            }
            override fun onReceivedError(view: WebView, req: WebResourceRequest, err: WebResourceError) {
                if (req.isForMainFrame) showErr(getString(R.string.page_err) + "\n" + RadioCore.errText(this@PanelActivity, RadioCore.lastErr ?: pl.sq9tn.strxdr.core.NetErr.NO_CONN, base))
            }
        }
        // Mikrofon w aplikacji jest natywny: prośbę strony o mikrofon rozstrzygamy sami, bez okien i komunikatów.
        web.webChromeClient = object : WebChromeClient() {
            override fun onPermissionRequest(req: PermissionRequest) {
                val audio = req.resources.filter { it == PermissionRequest.RESOURCE_AUDIO_CAPTURE }
                if (audio.isNotEmpty() && RadioCore.micAllowed() && req.origin?.toString()?.trimEnd('/') == base.trimEnd('/')) req.grant(audio.toTypedArray()) else req.deny()
            }
        }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() { moveTaskToBack(true) }
        })
        RadioCore.addListener(this)
        RadioService.ensureForeground(this)
        askPermissions()
        applyKeepOn()
        load()
    }

    private fun askPermissions() {
        val need = mutableListOf<String>()
        if (!RadioCore.micAllowed()) need += Manifest.permission.RECORD_AUDIO
        if (Build.VERSION.SDK_INT >= 33 && ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED)
            need += Manifest.permission.POST_NOTIFICATIONS
        if (need.isNotEmpty()) ActivityCompat.requestPermissions(this, need.toTypedArray(), 1)
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        RadioService.ensureForeground(this) // ponownie: typ „mikrofon” usługi dopiero po zgodzie
    }

    private fun load() {
        val p = RadioCore.profile ?: return toProfiles(false)
        base = p.base
        overlay.visibility = View.GONE
        CookieManager.getInstance().apply {
            setAcceptCookie(true)
            setCookie(base, "${pl.sq9tn.strxdr.core.Net.COOKIE}=${p.token}; path=/")
            flush()
        }
        val q = "app=" + Uri.encode(BuildConfig.VERSION_NAME) + "&lang=" + StrxApp.effectiveLang() + "&theme=" + Prefs.theme
        web.loadUrl("$base/m/?$q")
    }

    private fun reconnect() {
        val p = RadioCore.profile ?: Prefs.current() ?: return toProfiles(false)
        overlayText.setText(R.string.connecting); overlay.visibility = View.VISIBLE
        RadioCore.connect(p.copy(token = "")) { e -> if (e == null) load() else showErr(RadioCore.errText(this, e, p.addr)) }
    }

    private fun showErr(t: String) { overlayText.text = t; overlay.visibility = View.VISIBLE }

    private fun toProfiles(disconnect: Boolean) {
        if (disconnect) RadioCore.disconnect()
        startActivity(Intent(this, MainActivity::class.java).putExtra("manual", true))
        finish()
    }

    private fun applyKeepOn() {
        if (Prefs.keepOn) window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON) else window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
    }

    // ---------- PTT przyciskiem głośności (tylko gdy panel jest na wierzchu; przytrzymanie, puszczenie = odbiór) ----------
    override fun dispatchKeyEvent(e: KeyEvent): Boolean {
        val k = e.keyCode
        if (Prefs.pttVol && (k == KeyEvent.KEYCODE_VOLUME_UP || k == KeyEvent.KEYCODE_VOLUME_DOWN)) {
            if (e.action == KeyEvent.ACTION_DOWN && e.repeatCount == 0) {
                volDown += k
                if (volDown.size == 1 && !RadioCore.pttPress("vol")) Unit
            } else if (e.action == KeyEvent.ACTION_UP) {
                volDown -= k
                if (volDown.isEmpty()) RadioCore.pttRelease("vol")
            }
            return true
        }
        return super.dispatchKeyEvent(e)
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (!hasFocus) releaseLocal()
    }

    private fun releaseLocal() { volDown.clear(); RadioCore.pttRelease("vol"); RadioCore.pttRelease("screen") }

    override fun onPause() {
        releaseLocal()
        if (::web.isInitialized) { js("window.__appVis&&__appVis(false)"); web.onPause() }
        super.onPause()
    }

    override fun onResume() {
        super.onResume()
        if (::web.isInitialized) { web.onResume(); js("window.__appVis&&__appVis(true)") }
    }

    override fun onDestroy() {
        RadioCore.removeListener(this)
        if (::web.isInitialized) { web.removeJavascriptInterface("STRXApp"); web.destroy() }
        super.onDestroy()
    }

    companion object {
        /**
         * Wstrzykiwane do /m/ po załadowaniu – działa też z backendem 2.2.5 (bez mapp.js):
         * 1) panel nie otwiera własnego mikrofonu (globalny pointerdown → micWarm → getUserMedia → „Mic: Permission denied”);
         *    PTT na ekranie idzie przez natywny kontroler, bez wymogu HTTPS;
         * 2) niższe widmo/wodospad w pionie, żeby zakładki DX/Audio/Mierniki/Log i ich treść były widoczne.
         */
        private const val APP_JS = """(function(){
var A=window.STRXApp;if(!A)return;
// 1) poprawka mikrofonu i PTT ekranowe przez natywny kontroler – zawsze pierwsze i niezależne od reszty
try{
if(!(window.__strxAppFix||document.documentElement.classList.contains("app"))){window.__strxAppFix=1;
micWarm=function(){return null};
var tr=txReason;txReason=function(){var r=tr();return r===t("https")?"":r};
press=function(){if(held)return;var r=txReason();if(r){toast(r,true);return}held=true;${'$'}("ptt").classList.add("on");if(!A.ptt(true)){held=false;${'$'}("ptt").classList.remove("on")}};
release=function(){if(!held)return;held=false;A.ptt(false);${'$'}("ptt").classList.remove("on")};
var op=onPTT;onPTT=function(p){if(p&&p.on&&p.owner&&p.owner===A.clientId())p=Object.assign({},p,{owner:myId});op(p)};
${'$'}("micPerm").onclick=function(){A.micPerm()};
renderTx();}
}catch(e){}
// 2) wygląd: niższy obszar wykresu, widmo i wodospad po połowie, duże suwaki w zakładce Poziom
try{
var s=document.getElementById("strxAppFix")||document.head.appendChild(document.createElement("style"));s.id="strxAppFix";
s.textContent="@media (orientation:portrait){.scope{height:22vh!important;min-height:105px!important}}#spec,#wf{flex:1 1 0!important;min-height:0!important}"+
".tabs button{padding:8px 2px;min-width:0}#p-level .lvrow{display:flex;justify-content:space-between;align-items:baseline;margin-top:4px}#p-level .lvrow .lbl{font-size:13px;color:var(--txt)}#p-level .lvrow b{color:var(--amber);font-size:14px}#p-level .lvsl{width:100%;height:44px;accent-color:var(--amber);margin:0}";
}catch(e){}
// 3) zakładka Poziom (backend 2.2.5)
try{
if(!$("p-level")&&$("lvl")&&$("rng")){var TB={pl:"POZIOM",en:"LEVEL",de:"PEGEL",ar:"المستوى",ru:"УРОВЕНЬ",it:"LIVELLO",fr:"NIVEAU",es:"NIVEL",pt:"NÍVEL"};
var bt=document.createElement("button");bt.dataset.v="level";bt.id="tabLevel";$("tabs").appendChild(bt);
var pn=document.createElement("section");pn.className="pane";pn.id="p-level";$("p-log").before(pn);
["lvl","rng"].forEach(function(k){var i=$(k),row=i.closest(".row"),lr=document.createElement("div");lr.className="lvrow";lr.innerHTML='<span class="lbl" id="'+k+'L"></span><b id="'+k+'V" class="mono"></b>';
pn.appendChild(lr);i.classList.add("lvsl");pn.appendChild(i);if(row)row.remove()});
if(S.tab==="level")$("p-level").classList.add("on");
var rl=function(){var c=(lo0+hi0)/2-(+S.lvl||0),h=(hi0-lo0)/2*100/(+S.rng||100);lo=c-h;hi=c+h;$("lvlV").textContent=S.lvl;$("rngV").textContent=S.rng;drawSpec()};
["lvl","rng"].forEach(function(k){$(k).addEventListener("input",rl)});$("specRst").addEventListener("click",function(){setTimeout(rl,0)});
var tx0=texts;texts=function(){tx0();$("tabLevel").textContent=TB[S.lang]||TB.en;$("lvlL").textContent=t("lvl");$("rngL").textContent=S.lang==="pl"?"zakres":t("rng").replace(/\s*\(.*\)/,"")};texts();rl()}
}catch(e){}
})();"""
    }

    private fun js(code: String) = runOnUiThread { try { web.evaluateJavascript(code, null) } catch (_: Exception) {} }

    // ---------- zdarzenia natywne → panel ----------
    override fun onEvent(code: String, detail: String) {
        val ev = JSONObject().put("t", code).put("d", detail)
        when (code) {
            "tx" -> ev.put("msg", RadioCore.txText(this, detail))
            "txCut" -> ev.put("msg", getString(R.string.tx_cut, if (detail == "link") getString(R.string.link_down) else detail))
            "connErr" -> ev.put("msg", RadioCore.errText(this, runCatching { pl.sq9tn.strxdr.core.NetErr.valueOf(detail) }.getOrNull(), base))
        }
        js("window.STRXAppEv&&STRXAppEv($ev)")
    }

    // ---------- most JS ----------
    inner class Bridge {
        @JavascriptInterface fun version(): String = BuildConfig.VERSION_NAME
        @JavascriptInterface fun clientId(): String = RadioCore.state.clientId
        @JavascriptInterface fun isAudio(): Boolean = RadioCore.audioOn
        @JavascriptInterface fun audio(on: Boolean) { if (on) RadioService.ensureForeground(this@PanelActivity); RadioCore.setAudio(on) }
        @JavascriptInterface fun getVol(): Int = Prefs.vol
        @JavascriptInterface fun vol(pct: Int) = RadioCore.setVol(pct)
        @JavascriptInterface fun getU8(): Boolean = Prefs.u8
        @JavascriptInterface fun codec(u8: Boolean) = RadioCore.setU8(u8)
        @JavascriptInterface fun ptt(on: Boolean): Boolean {
            if (!on) { RadioCore.pttRelease("screen"); return true }
            if (!RadioCore.micAllowed()) runOnUiThread { askPermissions() }
            return RadioCore.pttPress("screen")
        }
        @JavascriptInterface fun getStep(): Int = RadioCore.step
        @JavascriptInterface fun step(hz: Int) = RadioCore.setStep(hz)
        @JavascriptInterface fun steps(): String = JSONArray(Radio.STEPS.toList()).toString()
        @JavascriptInterface fun getKeepOn(): Boolean = Prefs.keepOn
        @JavascriptInterface fun keepOn(on: Boolean) { Prefs.keepOn = on; runOnUiThread { applyKeepOn() } }
        @JavascriptInterface fun getPttVol(): Boolean = Prefs.pttVol
        @JavascriptInterface fun pttVol(on: Boolean) { Prefs.pttVol = on }
        @JavascriptInterface fun lang(code: String) { if (StrxApp.LANGS.any { it.first == code } && code != Prefs.lang) runOnUiThread { StrxApp.applyLang(code) } }
        @JavascriptInterface fun theme(t: String) { if (t != Prefs.theme) { Prefs.theme = t; runOnUiThread { StrxApp.applyTheme(t) } } }
        @JavascriptInterface fun disconnect() = runOnUiThread { toProfiles(true) }
        @JavascriptInterface fun profiles() = runOnUiThread { toProfiles(false) }
        @JavascriptInterface fun micPerm() = runOnUiThread { askPermissions() }
    }
}
