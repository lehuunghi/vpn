plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
android {
    namespace = "vn.com.tn20.lanprobe"
    compileSdk = 35
    defaultConfig { applicationId = "vn.com.tn20.lanprobe"; minSdk = 26; targetSdk = 35; versionCode = 1; versionName = "ci" }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    kotlinOptions { jvmTarget = "17" }
    signingConfigs.getByName("debug").storeFile = project(":app").file(".debug-signing/debug.keystore")
}
tasks.matching { it.name == "validateSigningDebug" }.configureEach { dependsOn(":app:createDebugKeystore") }
