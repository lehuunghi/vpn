plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
val localDebugKeystore = layout.projectDirectory.file(".debug-signing/debug.keystore")
val testApp = providers.gradleProperty("vpn20TestApp").orNull == "true"
android {
    namespace = "vn.com.tn20.vpn20"
    compileSdk = 35
    defaultConfig {
        applicationId = if (testApp) "vn.com.tn20.vpn20.test" else "vn.com.tn20.vpn20"
        resValue("string", "app_name", if (testApp) "VPN20 Client TEST" else "VPN20 Client")
        minSdk = 26
        targetSdk = 35
        versionCode = 12
        versionName = if (testApp) "1.8.0-test" else "1.8.0"
        ndk { abiFilters += (providers.gradleProperty("vpn20Abis").orNull ?: "arm64-v8a").split(',') }
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
        isCoreLibraryDesugaringEnabled = true
    }
    kotlinOptions { jvmTarget = "17" }
    // Keep the official Config/crypto Java API. Its separate Go runtime and
    // command-line JNI libraries are unused: WireGuard lives in tailcat.aar.
    packaging.jniLibs.excludes += setOf("**/libwg-go.so", "**/libwg.so", "**/libwg-quick.so")
    signingConfigs.getByName("debug").storeFile = localDebugKeystore.asFile
    val keystorePath = System.getenv("VPN20_KEYSTORE")
    if (!keystorePath.isNullOrEmpty()) {
        signingConfigs.create("release") {
            storeFile = file(keystorePath)
            storePassword = System.getenv("VPN20_STORE_PASSWORD")
            keyAlias = System.getenv("VPN20_KEY_ALIAS")
            keyPassword = System.getenv("VPN20_KEY_PASSWORD")
        }
        buildTypes.getByName("release").signingConfig = signingConfigs.getByName("release")
    }
}
val createDebugKeystore by tasks.registering(Exec::class) {
    onlyIf { !localDebugKeystore.asFile.exists() }
    outputs.file(localDebugKeystore)
    doFirst { localDebugKeystore.asFile.parentFile.mkdirs() }
    val keytool = if (System.getProperty("os.name").startsWith("Windows")) "keytool.exe" else "keytool"
    commandLine("${System.getProperty("java.home")}/bin/$keytool", "-genkeypair",
        "-keystore", localDebugKeystore.asFile.absolutePath, "-storepass", "android", "-keypass", "android",
        "-alias", "androiddebugkey", "-dname", "CN=Android Debug,O=Android,C=US",
        "-keyalg", "RSA", "-keysize", "2048", "-validity", "10000", "-noprompt")
}
tasks.matching { it.name == "validateSigningDebug" || it.name == "validateSigningDebugAndroidTest" }.configureEach { dependsOn(createDebugKeystore) }
dependencies {
    testImplementation("junit:junit:4.13.2")
    implementation(files("libs/tailcat.aar"))
    implementation("com.wireguard.android:tunnel:1.0.20260102")
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    // CaptureManager needs ContextCompat/ActivityCompat at runtime before
    // requesting CAMERA; ZXing's published dependency metadata omits them.
    implementation("androidx.core:core:1.15.0")
    coreLibraryDesugaring("com.android.tools:desugar_jdk_libs:2.1.5")
    androidTestImplementation("androidx.test:runner:1.6.2")
    androidTestImplementation("androidx.test.ext:junit:1.2.1")
    androidTestImplementation("androidx.test:core:1.6.1")
    androidTestImplementation("androidx.test.uiautomator:uiautomator:2.3.0")
}
