plugins {
    id("com.android.application") version "8.7.3"
    kotlin("android") version "2.0.21"
}
android {
    namespace = "net.clonet.gateway"
    compileSdk = 35
    defaultConfig {
        applicationId = "net.clonet.gateway"
        minSdk = 26
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
    buildFeatures { buildConfig = false }
}
dependencies { implementation(project(":")) }
