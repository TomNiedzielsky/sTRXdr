// SPDX-License-Identifier: GPL-3.0-only
plugins {
    id("com.android.application") version "8.7.3" apply false
    id("org.jetbrains.kotlin.android") version "2.0.21" apply false
    id("org.jetbrains.kotlin.jvm") version "2.0.21" apply false
    id("org.jetbrains.kotlin.plugin.compose") version "2.0.21" apply false
}
// Wspólny podpis wydania (telefon + zegarek: ten sam klucz i ta sama nazwa pakietu – wymóg Wearable Data Layer).
// Klucz leży POZA repozytorium: ../android-keys/keystore.properties (storeFile, storePassword, keyAlias, keyPassword).
val keyProps = java.util.Properties().apply {
    val f = rootDir.resolve("../android-keys/keystore.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}
extra["strxKeyProps"] = keyProps
extra["strxKeyDir"] = rootDir.resolve("../android-keys")
