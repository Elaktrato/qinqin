package qinqin.shell.update;

/**
 * What the downloaded APK must be before Android is asked (#731): this app (its package name), the release's version
 * (versionName) and a higher versionCode than the installed app (apps/android/scripts/version-code.mjs orders them).
 */
final class ApkRules {
    private ApkRules() {}

    /** null when the APK passes, else "package", "version" or "versionCode". */
    static String problem(String ourPackage, String apkPackage, String releaseVersion, String apkVersionName, long installedCode, long apkCode) {
        if (apkPackage == null || !apkPackage.equals(ourPackage)) return "package";
        if (apkVersionName == null || !apkVersionName.equals(releaseVersion)) return "version";
        if (apkCode <= installedCode) return "versionCode";
        return null;
    }
}
