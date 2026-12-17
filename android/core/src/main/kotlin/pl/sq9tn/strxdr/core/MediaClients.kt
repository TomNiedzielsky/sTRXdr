// SPDX-License-Identifier: GPL-3.0-only
// Kto może przeglądać i sterować usługą multimediów (Android Auto). 3.0.5: tylko Android Auto, system
// i nasza aplikacja – inna aplikacja na telefonie nie zmieni częstotliwości ani trybu radia.
package pl.sq9tn.strxdr.core

object MediaClients {
    const val SYSTEM_UID = 1000 // android.os.Process.SYSTEM_UID

    val PACKAGES = setOf(
        "com.google.android.projection.gearhead", // Android Auto (też symulator DHU)
        "com.android.systemui",                   // sterowanie multimediami w pasku powiadomień
        "com.google.android.carassistant",        // Android Automotive (Asystent)
        "com.android.car.media",                  // Android Automotive (multimedia)
        "com.google.android.googlequicksearchbox", // Asystent Google
    )

    fun allowed(pkg: String, uid: Int, myUid: Int): Boolean =
        uid == myUid || uid == SYSTEM_UID || pkg in PACKAGES
}
