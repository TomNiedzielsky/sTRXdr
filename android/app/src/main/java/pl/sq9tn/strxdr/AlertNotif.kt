// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import pl.sq9tn.strxdr.core.SpotAlert

/**
 * Powiadomienie „stacja z listy znaków jest na paśmie” (3.3.0). Osobny kanał z dźwiękiem – można go wyciszyć w telefonie
 * bez ruszania powiadomienia odsłuchu. Zegarek dostaje je sam (zwykłe przekazywanie powiadomień z telefonu).
 */
object AlertNotif {
    private const val CHANNEL = "alerts"
    private const val ID0 = 100

    fun channel(c: Context) {
        if (Build.VERSION.SDK_INT < 26) return
        c.getSystemService(NotificationManager::class.java)
            .createNotificationChannel(NotificationChannel(CHANNEL, c.getString(R.string.notif_alerts), NotificationManager.IMPORTANCE_HIGH))
    }

    fun show(c: Context, a: SpotAlert) {
        val open = PendingIntent.getActivity(c, 0, Intent(c, PanelActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        val n = NotificationCompat.Builder(c, CHANNEL)
            .setSmallIcon(R.drawable.ic_stat).setContentTitle(a.call).setContentText(a.where())
            .setContentIntent(open).setAutoCancel(true).setPriority(NotificationCompat.PRIORITY_HIGH)
            .setCategory(NotificationCompat.CATEGORY_EVENT).setColor(0xffffb23f.toInt()).build()
        try { c.getSystemService(NotificationManager::class.java).notify(ID0 + Math.floorMod(a.call.hashCode(), 50), n) } catch (_: Exception) {}
    }
}
