pluginManagement { repositories { google(); mavenCentral(); gradlePluginPortal() } }
dependencyResolutionManagement { repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS); repositories { google(); mavenCentral() } }
rootProject.name = "VPN20 Client"
include(":app")
// Disposable CI app with a different UID; never included in the VPN20 APK.
include(":lan-probe")
