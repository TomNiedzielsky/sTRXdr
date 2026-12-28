// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr

import android.os.Build
import android.view.View
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat

/**
 * Android 15+ rysuje aplikację także pod paskiem stanu i dolnym paskiem systemu (zgłoszenie 161OS222 28.12: zasłonięta połowa PTT
 * i nagłówek). Odsuwamy treść od pasków, wycięcia aparatu i klawiatury. Starsze Androidy robią to same – tam nic nie zmieniamy.
 */
fun View.fitBars() {
    if (Build.VERSION.SDK_INT < 35) return
    ViewCompat.setOnApplyWindowInsetsListener(this) { v, ins ->
        val b = ins.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout() or WindowInsetsCompat.Type.ime())
        v.setPadding(b.left, b.top, b.right, b.bottom)
        WindowInsetsCompat.CONSUMED // strona nie doda marginesu drugi raz (env(safe-area-inset-…))
    }
}
