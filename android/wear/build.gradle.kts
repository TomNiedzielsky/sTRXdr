// SPDX-License-Identifier: GPL-3.0-only
// Wear OS: osobny plik APK, ta sama nazwa pakietu i ten sam klucz co telefon (wymóg Wearable Data Layer).
plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}
val kp = rootProject.extra["strxKeyProps"] as java.util.Properties
val kd = rootProject.extra["strxKeyDir"] as File
android {
    namespace = "pl.sq9tn.strxdr.wear"
    compileSdk = 35
    defaultConfig {
        applicationId = "pl.sq9tn.strxdr"
        minSdk = 30
        targetSdk = 34
        versionCode = (project.property("strxVersionCode") as String).toInt()
        versionName = project.property("strxVersionName") as String
    }
    signingConfigs {
        create("release") {
            if (kp.isNotEmpty()) {
                storeFile = kd.resolve(kp.getProperty("storeFile"))
                storePassword = kp.getProperty("storePassword")
                keyAlias = kp.getProperty("keyAlias")
                keyPassword = kp.getProperty("keyPassword")
            }
        }
    }
    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            if (kp.isNotEmpty()) signingConfig = signingConfigs.getByName("release")
        }
    }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    kotlinOptions { jvmTarget = "17" }
    buildFeatures { compose = true }
    lint { abortOnError = false; checkReleaseBuilds = false }
}
dependencies {
    implementation(project(":core")) { exclude(group = "com.squareup.okhttp3"); exclude(group = "com.squareup.okio") }
    implementation("androidx.activity:activity-compose:1.9.3")
    implementation("androidx.wear.compose:compose-material:1.4.0")
    implementation("androidx.wear.compose:compose-foundation:1.4.0")
    implementation("androidx.wear.compose:compose-navigation:1.4.0")
    implementation("com.google.android.gms:play-services-wearable:19.0.0")
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20240303")
}
