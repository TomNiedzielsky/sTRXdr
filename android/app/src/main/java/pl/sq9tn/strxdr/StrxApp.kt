// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.os.Build
import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat

class StrxApp : Application() {
    override fun onCreate() {
        super.onCreate()
        Prefs.init(this)
        applyTheme(Prefs.theme)
        RadioCore.init(this)
        RadioCore.addListener(WearHub)
        if (Build.VERSION.SDK_INT >= 26) {
            val ch = NotificationChannel(CHANNEL, getString(R.string.notif_channel), NotificationManager.IMPORTANCE_LOW)
            ch.setShowBadge(false)
            getSystemService(NotificationManager::class.java).createNotificationChannel(ch)
            AlertNotif.channel(this)
        }
    }

    companion object {
        const val CHANNEL = "radio"
        val LANGS = listOf("pl" to "Polski", "en" to "English", "de" to "Deutsch", "ar" to "العربية", "ru" to "Русский",
            "it" to "Italiano", "fr" to "Français", "es" to "Español", "pt" to "Português")

        fun applyTheme(t: String) = AppCompatDelegate.setDefaultNightMode(
            if (t == "light") AppCompatDelegate.MODE_NIGHT_NO else AppCompatDelegate.MODE_NIGHT_YES)

        /** Język aplikacji (wspólny z panelem WebView): pusty = język telefonu, jeśli jest wśród 9, inaczej angielski. */
        fun effectiveLang(): String {
            val l = Prefs.lang
            if (l.isNotEmpty()) return l
            val sys = java.util.Locale.getDefault().language
            return if (LANGS.any { it.first == sys }) sys else "en"
        }

        fun applyLang(l: String) {
            Prefs.lang = l
            AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(l))
        }
    }
}
