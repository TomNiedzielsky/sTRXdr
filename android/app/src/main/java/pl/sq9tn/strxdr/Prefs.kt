// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.content.Context
import android.content.SharedPreferences
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

/** Profil połączenia: adres (Tailscale/LAN), PIN, wykryty adres bazowy i token sesji sTRXdr. */
data class Profile(val id: String = UUID.randomUUID().toString(), val name: String = "", val addr: String = "", val pin: String = "",
                   val base: String = "", val token: String = "") {
    fun json(): JSONObject = JSONObject().put("id", id).put("name", name).put("addr", addr).put("pin", pin).put("base", base).put("token", token)
    val title: String get() = name.ifBlank { addr }
    companion object {
        fun from(o: JSONObject) = Profile(o.optString("id"), o.optString("name"), o.optString("addr"), o.optString("pin"), o.optString("base"), o.optString("token"))
    }
}

/** Ustawienia aplikacji (prywatne SharedPreferences; kopia zapasowa wyłączona – PIN nie wychodzi z telefonu). */
object Prefs {
    private lateinit var sp: SharedPreferences
    fun init(c: Context) { sp = c.getSharedPreferences("strxdr", Context.MODE_PRIVATE) }

    fun profiles(): List<Profile> = try {
        val a = JSONArray(sp.getString("profiles", "[]")); (0 until a.length()).map { Profile.from(a.getJSONObject(it)) }
    } catch (_: Exception) { emptyList() }

    fun saveProfile(p: Profile) {
        val l = profiles().filter { it.id != p.id } + p
        sp.edit().putString("profiles", JSONArray(l.map { it.json() }).toString()).apply()
    }

    fun deleteProfile(id: String) {
        sp.edit().putString("profiles", JSONArray(profiles().filter { it.id != id }.map { it.json() }).toString()).apply()
        if (currentId == id) currentId = ""
    }

    var currentId: String
        get() = sp.getString("cur", "") ?: ""
        set(v) = sp.edit().putString("cur", v).apply()
    fun current(): Profile? = profiles().firstOrNull { it.id == currentId } ?: profiles().firstOrNull()

    private fun s(k: String, d: String) = sp.getString(k, d) ?: d
    private fun i(k: String, d: Int) = sp.getInt(k, d)
    private fun b(k: String, d: Boolean) = sp.getBoolean(k, d)

    var lang: String get() = s("lang", ""); set(v) = sp.edit().putString("lang", v).apply()
    var theme: String get() = s("theme", "dark"); set(v) = sp.edit().putString("theme", v).apply()
    var step: Int get() = i("step", 100); set(v) = sp.edit().putInt("step", v).apply()
    var vol: Int get() = i("vol", 200); set(v) = sp.edit().putInt("vol", v).apply()          // 0–500 %, jak suwak w m/
    var u8: Boolean get() = b("u8", true); set(v) = sp.edit().putBoolean("u8", v).apply()    // oszczędny dźwięk (ADPCM 8 kHz)
    var pttVol: Boolean get() = b("pttVol", true); set(v) = sp.edit().putBoolean("pttVol", v).apply()
    var keepOn: Boolean get() = b("keepOn", false); set(v) = sp.edit().putBoolean("keepOn", v).apply()
}
