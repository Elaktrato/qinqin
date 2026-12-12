package qinqin.shell;

import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Build;
import java.net.URI;

/**
 * Android 17's local network permission (#459): the decisions (pure, LocalNetworkTest) and the two reads they take
 * (granted, asked). An app that targets Android 17 (API 37) reaches nothing on the local network, its WebView and its
 * HTTP included, until the person allows ACCESS_LOCAL_NETWORK (the "Nearby devices" permission group); a blocked
 * connection just times out. Below Android 17 the permission does not exist (an app keeps the local network through
 * INTERNET), so it counts as granted there and is never asked for.
 *
 * Which server needs it: a private host, by the same rule that allows plain http (ServerStore.isPrivateHost, the twin
 * of isPrivateHost in src/firstrun/address.ts). The first-run screen asks (src/firstrun/localNetwork.ts, through
 * ShellPlugin); MainActivity holds a saved server on the home network back while the permission is missing (mustAsk),
 * so the person sees why instead of a timeout. The permission and Android 17's version code are written out, so the
 * code reads the same whatever the platform's names for them.
 */
final class LocalNetwork {
    /** Manifest.permission.ACCESS_LOCAL_NETWORK. */
    static final String PERMISSION = "android.permission.ACCESS_LOCAL_NETWORK";
    /** Android 17 (Build.VERSION_CODES.CINNAMON_BUN): the first API level that enforces the permission. */
    static final int ANDROID_17 = 37;

    private static final String PREFS = "qinqin_shell";
    private static final String KEY_ASKED = "local_network_asked";

    private LocalNetwork() {}

    /** Whether the app holds the permission; always true below Android 17, where it does not exist. */
    static boolean granted(Context c) {
        return !enforced(Build.VERSION.SDK_INT)
            || c.checkSelfPermission(PERMISSION) == PackageManager.PERMISSION_GRANTED;
    }

    /** Whether the shell has shown Android's dialog for it before (Android does not say "never asked" by itself). */
    static boolean asked(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE).getBoolean(KEY_ASKED, false);
    }

    static void markAsked(Context c) {
        c.getSharedPreferences(PREFS, Context.MODE_PRIVATE).edit().putBoolean(KEY_ASKED, true).apply();
    }

    /** Whether this Android version blocks the local network without the permission (for an app targeting 37). */
    static boolean enforced(int sdk) {
        return sdk >= ANDROID_17;
    }

    /** Whether opening the saved `origin` must wait for the permission: Android 17+, not granted, a private host. */
    static boolean mustAsk(int sdk, boolean granted, String origin) {
        if (!enforced(sdk) || granted || origin == null) return false;
        try {
            return ServerStore.isPrivateHost(new URI(origin).getHost());
        } catch (Exception e) {
            return false;
        }
    }

    /**
     * What the first-run screen reads: "granted" (or not needed), "prompt" (Android will show its dialog: never asked,
     * or refused once and Android still offers it) or "denied" (refused for good, or revoked: only the system settings
     * can allow it).
     *
     * @param asked the shell has asked before
     * @param rationale Activity.shouldShowRequestPermissionRationale for the permission
     */
    static String state(int sdk, boolean granted, boolean asked, boolean rationale) {
        if (!enforced(sdk) || granted) return "granted";
        if (!asked || rationale) return "prompt";
        return "denied";
    }
}
