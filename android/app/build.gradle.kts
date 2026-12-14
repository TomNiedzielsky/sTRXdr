// SPDX-License-Identifier: GPL-3.0-only
plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}
val kp = rootProject.extra["strxKeyProps"] as java.util.Properties
val kd = rootProject.extra["strxKeyDir"] as File
android {
    namespace = "pl.sq9tn.strxdr"
    compileSdk = 35
    defaultConfig {
        applicationId = "pl.sq9tn.strxdr"
        minSdk = 26
        targetSdk = 35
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
            isMinifyEnabled = false
            if (kp.isNotEmpty()) signingConfig = signingConfigs.getByName("release")
        }
    }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    kotlinOptions { jvmTarget = "17" }
    buildFeatures { buildConfig = true }
    androidResources { generateLocaleConfig = true }
    lint { abortOnError = false; checkReleaseBuilds = false }
    packaging { resources { excludes += "/META-INF/{AL2.0,LGPL2.1}" } }
}
dependencies {
    implementation(project(":core"))
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.material:material:1.12.0")
    implementation("androidx.media:media:1.7.0")
    implementation("androidx.webkit:webkit:1.12.1")
    implementation("com.google.android.gms:play-services-wearable:19.0.0")
    testImplementation("junit:junit:4.13.2")
}
