package qinqin.shell.update;

import android.content.Context;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.content.pm.SigningInfo;
import android.os.Build;
import java.io.File;
import java.util.HashSet;
import java.util.Set;

/**
 * Reads what Android says about an APK file and about the installed app (#731): package name, versionName,
 * versionCode and the SHA-256 fingerprints of the current signing certificates (GET_SIGNING_CERTIFICATES from
 * Android 9, GET_SIGNATURES on Android 8.x). The decisions are ApkRules' and Signers'.
 */
final class ApkInspect {
    static final class Facts {
        final String packageName;
        final String versionName;
        final long versionCode;
        final Set<String> signers;

        Facts(String packageName, String versionName, long versionCode, Set<String> signers) {
            this.packageName = packageName;
            this.versionName = versionName;
            this.versionCode = versionCode;
            this.signers = signers;
        }
    }

    private ApkInspect() {}

    @SuppressWarnings("deprecation")
    private static int flags() {
        return Build.VERSION.SDK_INT >= Build.VERSION_CODES.P ? PackageManager.GET_SIGNING_CERTIFICATES : PackageManager.GET_SIGNATURES;
    }

    /** The APK at `apk`, or null when Android cannot read it. */
    static Facts archive(Context c, File apk) {
        PackageInfo pi = c.getPackageManager().getPackageArchiveInfo(apk.getPath(), flags());
        return pi == null ? null : facts(pi);
    }

    /** This app as installed. */
    static Facts installed(Context c) {
        try {
            return facts(c.getPackageManager().getPackageInfo(c.getPackageName(), flags()));
        } catch (PackageManager.NameNotFoundException e) {
            return null;
        }
    }

    @SuppressWarnings("deprecation")
    private static Facts facts(PackageInfo pi) {
        Set<String> signers = new HashSet<>();
        Signature[] sigs = null;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            SigningInfo si = pi.signingInfo;
            if (si != null) sigs = si.getApkContentsSigners();
        } else {
            sigs = pi.signatures;
        }
        if (sigs != null) {
            for (Signature s : sigs) signers.add(Fetch.hex(Fetch.sha256().digest(s.toByteArray())));
        }
        long code = Build.VERSION.SDK_INT >= Build.VERSION_CODES.P ? pi.getLongVersionCode() : pi.versionCode;
        return new Facts(pi.packageName, pi.versionName, code, signers);
    }
}
