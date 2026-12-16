package qinqin.shell;

import android.content.Context;
import android.content.SharedPreferences;
import java.net.URI;

/**
 * The server address the person entered, kept in SharedPreferences (private to the app), and the one-shot
 * "show the first-run screen with this error" request that survives an Activity recreate in the same process.
 */
final class ServerStore {
    private static final String FILE = "qinqin_shell";
    private static final String KEY_SERVER = "server_url";
    private static final String KEY_LAST = "last_url";
    // The bundled web app's mode for the saved server (#456, BundleMode): the mode it last ran in ("new" after a save,
    // nothing for a server saved before #456: SERVER), what each mode's web app last reported waiting in its outbox,
    // and the verdict and contract of the last check. All of it belongs to the saved server: a save or a clear drops it.
    private static final String KEY_MODE = "bundle_mode";
    private static final String KEY_OUTBOX_SERVER = "outbox_server";
    private static final String KEY_OUTBOX_BUNDLED = "outbox_bundled";
    private static final String KEY_COMPAT = "bundle_compat";
    private static final String KEY_CONTRACT = "server_contract";

    /** Set when the saved server could not be reached: the next load shows the first-run screen with this kind. */
    private static volatile String pendingError = null;

    private ServerStore() {}

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(FILE, Context.MODE_PRIVATE);
    }

    /** The saved origin, or null (first run, or after "Change server"). */
    static String get(Context c) {
        String url = prefs(c).getString(KEY_SERVER, null);
        return url != null && isAllowedOrigin(url) ? url : null;
    }

    /** The server the person used last, to fill the form again. */
    static String last(Context c) {
        return prefs(c).getString(KEY_LAST, null);
    }

    static void set(Context c, String url) {
        dropMode(prefs(c).edit()).putString(KEY_SERVER, url).putString(KEY_LAST, url).putString(KEY_MODE, "new").apply();
        pendingError = null;
    }

    static void clear(Context c) {
        dropMode(prefs(c).edit()).remove(KEY_SERVER).apply();
        pendingError = null;
    }

    private static SharedPreferences.Editor dropMode(SharedPreferences.Editor e) {
        return e.remove(KEY_MODE).remove(KEY_OUTBOX_SERVER).remove(KEY_OUTBOX_BUNDLED).remove(KEY_COMPAT).remove(KEY_CONTRACT);
    }

    /** The mode the saved server last ran in: null after a fresh save, SERVER for a server saved before #456. */
    static BundleMode.Mode lastMode(Context c) {
        return modeOf(prefs(c).getString(KEY_MODE, null));
    }

    static BundleMode.Mode modeOf(String stored) {
        if ("new".equals(stored)) return null;
        return "bundled".equals(stored) ? BundleMode.Mode.BUNDLED : BundleMode.Mode.SERVER;
    }

    /** Records the mode this start runs in; an outbox report of the other mode no longer applies to it. */
    static void ranIn(Context c, BundleMode.Mode mode) {
        SharedPreferences p = prefs(c);
        if (modeOf(p.getString(KEY_MODE, null)) == mode && p.contains(KEY_MODE)) return;
        p.edit().putString(KEY_MODE, mode == BundleMode.Mode.BUNDLED ? "bundled" : "server")
            .remove(mode == BundleMode.Mode.BUNDLED ? KEY_OUTBOX_BUNDLED : KEY_OUTBOX_SERVER)
            .apply();
    }

    /** What the web app of `mode` last reported waiting in its outbox, or null. */
    static Integer outbox(Context c, BundleMode.Mode mode) {
        String key = mode == BundleMode.Mode.BUNDLED ? KEY_OUTBOX_BUNDLED : KEY_OUTBOX_SERVER;
        SharedPreferences p = prefs(c);
        return p.contains(key) ? p.getInt(key, -1) : null;
    }

    static void reportOutbox(Context c, BundleMode.Mode mode, int count) {
        prefs(c).edit().putInt(mode == BundleMode.Mode.BUNDLED ? KEY_OUTBOX_BUNDLED : KEY_OUTBOX_SERVER, count).apply();
    }

    static BundleMode.Compat compat(Context c) {
        try {
            return BundleMode.Compat.valueOf(prefs(c).getString(KEY_COMPAT, "UNKNOWN"));
        } catch (IllegalArgumentException e) {
            return BundleMode.Compat.UNKNOWN;
        }
    }

    /** The server's contract at the last check, or null. */
    static Integer contract(Context c) {
        SharedPreferences p = prefs(c);
        return p.contains(KEY_CONTRACT) ? p.getInt(KEY_CONTRACT, 0) : null;
    }

    /** Keeps the last check's verdict (and the contract, when the answer had one) for the saved server. */
    static void checked(Context c, BundleMode.Compat compat, Integer contract) {
        SharedPreferences.Editor e = prefs(c).edit().putString(KEY_COMPAT, compat.name());
        if (contract != null) e.putInt(KEY_CONTRACT, contract);
        e.apply();
    }

    /**
     * "Change server": forgets the address AND everything the old account armed (scheduled reminders, shown
     * notifications, the home-screen widget's counts). Otherwise they survive in SharedPreferences, are re-armed on boot, and a tap opens /study
     * on the NEW server. Every path that drops the server goes through here.
     */
    static void forget(Context c) {
        Reminders.clearEverything(c);
        // The home-screen widget's counts are the old account's too (#468).
        WidgetRender.clear(c);
        clear(c);
    }

    static void failed(String kind) {
        pendingError = kind;
    }

    /** Returns the pending failure once (null when none). */
    static String takeError() {
        String kind = pendingError;
        pendingError = null;
        return kind;
    }

    /**
     * Whether the shell may open `url`: a bare origin (isOrigin) that is https, or http on a private host
     * (isPrivateHost). Enforced here as well as on the first-run screen (address.ts) because the plugin can be
     * called by any page that has the bridge.
     */
    static boolean isAllowedOrigin(String url) {
        if (!isOrigin(url)) return false;
        try {
            URI u = new URI(url);
            return "https".equals(u.getScheme()) || isPrivateHost(u.getHost());
        } catch (Exception e) {
            return false;
        }
    }

    /** The same rule as isPrivateHost in src/firstrun/address.ts (host as URI.getHost writes it: IPv6 in brackets). */
    static boolean isPrivateHost(String host) {
        if (host == null) return false;
        String h = host.toLowerCase(java.util.Locale.ROOT);
        if (h.endsWith(".")) h = h.substring(0, h.length() - 1);
        if (h.startsWith("[") && h.endsWith("]")) {
            String v6 = h.substring(1, h.length() - 1);
            if (v6.equals("::1")) return true;
            String first = v6.split(":", -1)[0];
            if (first.isEmpty()) return false;
            try {
                int n = Integer.parseInt(first, 16);
                return (n >= 0xfc00 && n <= 0xfdff) || (n >= 0xfe80 && n <= 0xfebf);
            } catch (NumberFormatException e) {
                return false;
            }
        }
        java.util.regex.Matcher m = java.util.regex.Pattern.compile("^(\\d{1,3})\\.(\\d{1,3})\\.(\\d{1,3})\\.(\\d{1,3})$").matcher(h);
        if (m.matches()) {
            int[] p = new int[4];
            for (int i = 0; i < 4; i++) {
                p[i] = Integer.parseInt(m.group(i + 1));
                if (p[i] > 255) return false;
            }
            int a = p[0], b = p[1];
            return a == 127 || a == 10 || (a == 172 && b >= 16 && b <= 31) || (a == 192 && b == 168) || (a == 169 && b == 254);
        }
        if (h.equals("localhost") || h.endsWith(".localhost") || h.endsWith(".local")) return true;
        // A dotless number (decimal, octal or 0x hex) is an IPv4 address in another spelling, which
        // java.net.URI keeps as is: never a home network name (#330 review; address.ts sees the dotted
        // form WHATWG URL makes of it and refuses a public one).
        if (h.matches("^(0x[0-9a-f]*|[0-9]+)$")) return false;
        return !h.contains(".");
    }

    /**
     * Whether `url` is an origin the shell may open: http or https, a host, no credentials, no path. Guards
     * against a malformed value reaching the WebView; isAllowedOrigin adds the cleartext policy.
     */
    static boolean isOrigin(String url) {
        if (url == null) return false;
        try {
            URI u = new URI(url);
            String scheme = u.getScheme();
            String path = u.getRawPath();
            return ("https".equals(scheme) || "http".equals(scheme))
                && u.getHost() != null
                && !u.getHost().isEmpty()
                && u.getRawUserInfo() == null
                && (path == null || path.isEmpty())
                && u.getRawQuery() == null
                && u.getRawFragment() == null;
        } catch (Exception e) {
            return false;
        }
    }
}
