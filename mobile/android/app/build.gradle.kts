import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

// Release signing stays outside the repository. Point
// ANIMECAOS_KEYSTORE_PROPERTIES at a properties file with storeFile,
// storePassword, keyAlias and keyPassword, or place keystore.properties in
// mobile/android (ignored locally). Without it, assembleRelease stays unsigned.
val releaseKeystorePropertiesFile = System.getenv("ANIMECAOS_KEYSTORE_PROPERTIES")
    ?.takeIf { it.isNotBlank() }
    ?.let { path -> file(path) }
    ?: rootProject.file("keystore.properties").takeIf { it.isFile }
val releaseKeystoreProperties = Properties().apply {
    releaseKeystorePropertiesFile?.takeIf { it.isFile }?.inputStream()?.use { load(it) }
}

android {
    namespace = "com.animecaos.mobile"
    compileSdk = 36
    ndkVersion = "29.0.14206865"

    defaultConfig {
        applicationId = "com.animecaos.mobile"
        minSdk = 26
        targetSdk = 36
        versionCode = 7
        versionName = "3.4.3"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    signingConfigs {
        if (releaseKeystorePropertiesFile?.isFile == true) {
            create("release") {
                storeFile = releaseKeystoreProperties.getProperty("storeFile")?.let { path -> file(path) }
                storePassword = releaseKeystoreProperties.getProperty("storePassword")
                keyAlias = releaseKeystoreProperties.getProperty("keyAlias")
                keyPassword = releaseKeystoreProperties.getProperty("keyPassword")
            }
        }
    }

    buildFeatures {
        buildConfig = true
    }

    buildTypes {
        debug {
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
        }
        release {
            signingConfig = signingConfigs.findByName("release")
            // The Go AAR is reached through JNI and reflection from gomobile's
            // generated Java stubs. Keeping the release unshrunk avoids
            // stripping those entry points; the APK is already small enough.
            isMinifyEnabled = false
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_21
        targetCompatibility = JavaVersion.VERSION_21
    }

    kotlin {
        compilerOptions {
            jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_21
        }
    }

    sourceSets["main"].assets.srcDir(layout.buildDirectory.dir("generated/webAssets"))
}

dependencies {
    implementation(files("libs/animecaos.aar"))
    implementation("androidx.activity:activity-ktx:1.12.4")
    implementation("androidx.core:core-splashscreen:1.2.0")
    implementation("androidx.webkit:webkit:1.15.0")
    implementation("androidx.core:core-ktx:1.17.0")
    implementation("androidx.browser:browser:1.10.0")
    implementation("androidx.media3:media3-exoplayer:1.11.2")
    implementation("androidx.media3:media3-exoplayer-hls:1.11.2")
    implementation("androidx.media3:media3-session:1.11.2")
    implementation("androidx.media3:media3-ui:1.11.2")
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20250517")
    androidTestImplementation("androidx.test.ext:junit:1.2.1")
    androidTestImplementation("androidx.test:runner:1.6.2")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.6.1")
}

val npmCommand = if (System.getProperty("os.name").startsWith("Windows")) "npm.cmd" else "npm"
val bundleReact by tasks.registering(Exec::class) {
    workingDir = rootProject.projectDir.resolve("../frontend")
    commandLine(npmCommand, "run", "build")
    inputs.files(fileTree(rootProject.file("../frontend/src")), fileTree(rootProject.file("../../frontend/public")), rootProject.file("../frontend/index.html"), rootProject.file("../frontend/vite.config.ts"), rootProject.file("../frontend/tsconfig.json"), rootProject.file("../frontend/package.json"), rootProject.file("../frontend/package-lock.json"))
    outputs.dir(layout.buildDirectory.dir("generated/webAssets"))
}

tasks.named("preBuild").configure { dependsOn(bundleReact) }
