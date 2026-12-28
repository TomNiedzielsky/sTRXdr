// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.text.Html
import android.view.View
import android.widget.*
import androidx.appcompat.app.AppCompatActivity
import pl.sq9tn.strxdr.core.Net
import pl.sq9tn.strxdr.core.NetErr

/** Pierwszy ekran: profile połączenia (adres Tailscale/LAN + PIN, zapamiętane), język, motyw, stopka. */
class MainActivity : AppCompatActivity() {
    private lateinit var profSel: Spinner
    private lateinit var name: EditText
    private lateinit var addr: EditText
    private lateinit var pin: EditText
    private lateinit var status: TextView
    private lateinit var connect: Button
    private lateinit var progress: ProgressBar
    private lateinit var openTs: Button
    private var list = listOf<Profile>()
    private var cur: Profile = Profile()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (!intent.getBooleanExtra("manual", false) && RadioCore.connected && RadioCore.profile != null) {
            startActivity(Intent(this, PanelActivity::class.java)); finish(); return
        }
        setContentView(R.layout.activity_main)
        findViewById<android.view.ViewGroup>(android.R.id.content).getChildAt(0).fitBars()
        profSel = findViewById(R.id.profSel); name = findViewById(R.id.name); addr = findViewById(R.id.addr); pin = findViewById(R.id.pin)
        status = findViewById(R.id.status); connect = findViewById(R.id.connect); progress = findViewById(R.id.progress); openTs = findViewById(R.id.openTs)

        val pw = findViewById<TextView>(R.id.powered)
        pw.text = Html.fromHtml(getString(R.string.powered), Html.FROM_HTML_MODE_LEGACY)
        pw.setOnClickListener { open("https://www.qrz.com/db/SQ9TN") }
        findViewById<TextView>(R.id.ver).text = "sTRXdr Android " + BuildConfig.VERSION_NAME

        // język
        val ls = findViewById<Spinner>(R.id.langSel)
        ls.adapter = ArrayAdapter(this, android.R.layout.simple_spinner_dropdown_item, StrxApp.LANGS.map { it.first.uppercase() })
        val li = StrxApp.LANGS.indexOfFirst { it.first == StrxApp.effectiveLang() }.coerceAtLeast(0)
        ls.setSelection(li, false)
        ls.onItemSelectedListener = sel { i -> val l = StrxApp.LANGS[i].first; if (l != StrxApp.effectiveLang() || Prefs.lang.isEmpty()) StrxApp.applyLang(l) }
        // motyw
        findViewById<Button>(R.id.themeBtn).setOnClickListener {
            Prefs.theme = if (Prefs.theme == "dark") "light" else "dark"; StrxApp.applyTheme(Prefs.theme)
        }
        // profile
        findViewById<Button>(R.id.profNew).setOnClickListener { cur = Profile(); fill(); status.text = "" }
        findViewById<Button>(R.id.profDel).setOnClickListener {
            if (list.any { it.id == cur.id }) Prefs.deleteProfile(cur.id)
            cur = Prefs.current() ?: Profile(); reload()
        }
        profSel.onItemSelectedListener = sel { i -> if (i < list.size && list[i].id != cur.id) { cur = list[i]; fill() } }
        connect.setOnClickListener { doConnect() }
        openTs.setOnClickListener {
            val i = packageManager.getLaunchIntentForPackage("com.tailscale.ipn")
            if (i != null) startActivity(i) else open("https://play.google.com/store/apps/details?id=com.tailscale.ipn")
        }
        cur = Prefs.current() ?: Profile()
        reload()
    }

    private fun sel(f: (Int) -> Unit) = object : AdapterView.OnItemSelectedListener {
        override fun onItemSelected(p: AdapterView<*>?, v: View?, pos: Int, id: Long) = f(pos)
        override fun onNothingSelected(p: AdapterView<*>?) {}
    }

    private fun open(u: String) { try { startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(u))) } catch (_: Exception) {} }

    private fun reload() {
        list = Prefs.profiles()
        profSel.adapter = ArrayAdapter(this, android.R.layout.simple_spinner_dropdown_item, list.map { it.title }.ifEmpty { listOf("—") })
        val i = list.indexOfFirst { it.id == cur.id }
        if (i >= 0) profSel.setSelection(i, false)
        fill()
    }

    private fun fill() { name.setText(cur.name); addr.setText(cur.addr); pin.setText(cur.pin) }

    private fun busy(b: Boolean) { connect.isEnabled = !b; progress.visibility = if (b) View.VISIBLE else View.GONE }

    private fun doConnect() {
        val a = addr.text.toString().trim(); val p = pin.text.toString().trim()
        openTs.visibility = View.GONE
        if (a.isEmpty() || p.isEmpty()) { status.setText(R.string.err_empty); return }
        val changed = a != cur.addr || p != cur.pin
        cur = cur.copy(name = name.text.toString().trim(), addr = a, pin = p, token = if (changed) "" else cur.token, base = if (changed) "" else cur.base)
        Prefs.saveProfile(cur); Prefs.currentId = cur.id
        status.setTextColor(getColor(R.color.dim)); status.setText(R.string.connecting); busy(true)
        RadioCore.connect(cur) { e ->
            busy(false)
            if (e == null) {
                status.text = ""
                startActivity(Intent(this, PanelActivity::class.java)); finish()
            } else {
                status.setTextColor(getColor(R.color.red))
                status.text = RadioCore.errText(this, e, a)
                if (Net.isTailscaleHost(a) && (e == NetErr.NO_CONN || e == NetErr.TIMEOUT || e == NetErr.DNS)) openTs.visibility = View.VISIBLE
                cur = Prefs.profiles().firstOrNull { it.id == cur.id } ?: cur
            }
        }
    }
}
