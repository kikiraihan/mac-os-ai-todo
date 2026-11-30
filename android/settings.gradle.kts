pluginManagement {
    repositories {
        google()
        // Salinan resmi Maven Central milik Google: Maven Central sering membalas 429 (Too Many Requests) ke runner CI,
        // terutama untuk jar besar Robolectric (±158 MB). mavenCentral() tetap jadi cadangan.
        maven("https://maven-central.storage-download.googleapis.com/maven2")
        mavenCentral()
        gradlePluginPortal()
    }
}
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        // Salinan resmi Maven Central milik Google: Maven Central sering membalas 429 (Too Many Requests) ke runner CI,
        // terutama untuk jar besar Robolectric (±158 MB). mavenCentral() tetap jadi cadangan.
        maven("https://maven-central.storage-download.googleapis.com/maven2")
        mavenCentral()
    }
}
rootProject.name = "AITodo"
include(":app")
