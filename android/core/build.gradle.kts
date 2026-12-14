// SPDX-License-Identifier: GPL-3.0-only
// Czysty Kotlin/JVM: protokół sTRXdr (HTTP + WebSocket), kodeki audio, logika PTT i strojenia. Testowalny bez Androida.
import org.jetbrains.kotlin.gradle.dsl.JvmTarget
plugins { id("org.jetbrains.kotlin.jvm") }
java { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
kotlin { compilerOptions { jvmTarget.set(JvmTarget.JVM_17) } }
dependencies {
    api("com.squareup.okhttp3:okhttp:4.12.0")
    compileOnly("org.json:json:20240303") // na Androidzie org.json jest w systemie
    testImplementation("org.json:json:20240303")
    testImplementation("junit:junit:4.13.2")
}
tasks.test {
    useJUnit()
    // test połączenia z działającym sTRXdr: ./gradlew :core:test -Dstrx.url=http://127.0.0.1:8713 -Dstrx.pin=1234
    systemProperty("strx.url", System.getProperty("strx.url") ?: "")
    systemProperty("strx.pin", System.getProperty("strx.pin") ?: "")
    systemProperty("strx.local", System.getProperty("strx.local") ?: "")
    outputs.upToDateWhen { false }
    testLogging { events("passed", "failed", "skipped"); showStandardStreams = true }
}
