// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.IOException
import java.io.InterruptedIOException
import java.net.ConnectException
import java.net.NoRouteToHostException
import java.net.UnknownHostException
import java.util.concurrent.TimeUnit

enum class NetErr { DNS, NO_CONN, TIMEOUT, NOT_STRX, REMOTE_OFF, BAD_PIN, LOCKED, AUTH, OTHER }

class NetException(val kind: NetErr, msg: String = kind.name) : IOException(msg)

/** HTTP do sTRXdr: wykrycie adresu (/api/ping), logowanie PIN-em (/api/login → ciasteczko s710sid). */
object Net {
    const val COOKIE = "s710sid"
    val http: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(5, TimeUnit.SECONDS).readTimeout(8, TimeUnit.SECONDS).writeTimeout(8, TimeUnit.SECONDS)
        .pingInterval(10, TimeUnit.SECONDS).build()

    /** Adresy do sprawdzenia: pełny URL bez zmian; nazwa *.ts.net → https (tailscale serve) i porty 8713/8712; IP/nazwa → 8713 (LAN), 8712. */
    fun candidates(input: String): List<String> {
        var s = input.trim().trimEnd('/')
        if (s.isEmpty()) return emptyList()
        if (s.startsWith("http://", true) || s.startsWith("https://", true)) {
            val i = s.indexOf('/', s.indexOf("//") + 2)
            return listOf(if (i > 0) s.substring(0, i) else s)
        }
        s = s.substringBefore('/')
        val hasPort = Regex(":\\d+$").containsMatchIn(s) && s.count { it == ':' } == 1
        if (hasPort) return listOf(if (s.endsWith(":443")) "https://" + s.removeSuffix(":443") else "http://$s")
        val ts = s.endsWith(".ts.net", true)
        return (if (ts) listOf("https://$s") else emptyList()) + listOf("http://$s:8713", "http://$s:8712")
    }

    /** Czy adres wygląda na Tailscale (100.64.0.0/10 albo MagicDNS *.ts.net). */
    fun isTailscaleHost(input: String): Boolean {
        val h = input.trim().substringAfter("://").substringBefore('/').substringBefore(':')
        if (h.endsWith(".ts.net", true)) return true
        val p = h.split('.').mapNotNull { it.toIntOrNull() }
        return p.size == 4 && p[0] == 100 && p[1] in 64..127
    }

    fun classify(e: Throwable): NetErr = when (e) {
        is NetException -> e.kind
        is UnknownHostException -> NetErr.DNS
        is InterruptedIOException -> NetErr.TIMEOUT
        is ConnectException, is NoRouteToHostException -> NetErr.NO_CONN
        else -> if (e.cause != null && e.cause !== e) classify(e.cause!!) else NetErr.NO_CONN
    }

    /** Zwraca bazowy URL działającego sTRXdr albo rzuca NetException z najważniejszym błędem. */
    fun probe(input: String): String {
        var err: NetErr? = null
        for (base in candidates(input)) {
            try {
                http.newCall(Request.Builder().url("$base/api/ping").build()).execute().use { r ->
                    if (r.isSuccessful && r.body?.string()?.trim() == "sTRXdr") return base
                    if (err == null || err == NetErr.NO_CONN) err = NetErr.NOT_STRX
                }
            } catch (e: Exception) {
                val k = classify(e)
                if (err == null || (err == NetErr.NO_CONN && k != NetErr.NO_CONN)) err = k
            }
        }
        throw NetException(err ?: NetErr.NO_CONN)
    }

    /** Logowanie PIN-em: zwraca token sesji (wartość ciasteczka). */
    fun login(base: String, pin: String, name: String): String {
        val body = JSONObject().put("pin", pin).put("name", name).toString().toRequestBody("application/json".toMediaType())
        val r = try { http.newCall(Request.Builder().url("$base/api/login").post(body).build()).execute() }
                catch (e: Exception) { throw NetException(classify(e)) }
        r.use {
            if (r.isSuccessful) {
                val ck = r.headers("Set-Cookie").firstOrNull { it.startsWith("$COOKIE=") } ?: throw NetException(NetErr.OTHER, "no cookie")
                return ck.substringAfter('=').substringBefore(';')
            }
            val code = try { JSONObject(r.body?.string() ?: "{}").optString("error") } catch (_: Exception) { "" }
            throw NetException(when {
                code == "remote_off" || r.code == 403 -> NetErr.REMOTE_OFF
                code == "bad_pin" || r.code == 401 -> NetErr.BAD_PIN
                code == "locked" || r.code == 429 -> NetErr.LOCKED
                else -> NetErr.OTHER
            }, "HTTP ${r.code} $code")
        }
    }

    /** Czy token sesji jest nadal ważny. */
    fun authOk(base: String, token: String): Boolean = try {
        http.newCall(Request.Builder().url("$base/api/whoami").header("Cookie", "$COOKIE=$token").build()).execute().use { r ->
            r.isSuccessful && JSONObject(r.body?.string() ?: "{}").optBoolean("auth")
        }
    } catch (e: Exception) { throw NetException(classify(e)) }
}
