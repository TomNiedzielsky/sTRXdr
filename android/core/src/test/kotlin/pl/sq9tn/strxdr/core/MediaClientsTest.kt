// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.core

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class MediaClientsTest {
    private val me = 10123

    @Test fun androidAutoSystemAndOwnAppAllowed() {
        assertTrue(MediaClients.allowed("com.google.android.projection.gearhead", 10050, me))
        assertTrue(MediaClients.allowed("com.android.systemui", 10020, me))
        assertTrue(MediaClients.allowed("pl.sq9tn.strxdr", me, me))
        assertTrue(MediaClients.allowed("android", MediaClients.SYSTEM_UID, me))
    }

    @Test fun otherAppsRefused() {
        assertFalse(MediaClients.allowed("com.evil.app", 10077, me))
        assertFalse(MediaClients.allowed("pl.sq9tn.strxdr", 10077, me)) // obca aplikacja podająca naszą nazwę
    }
}
