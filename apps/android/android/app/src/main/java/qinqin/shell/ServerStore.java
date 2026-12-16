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
    // The bundled web app's state per server (#456, BundleMode), under "bundle|<origin>|": the mode the server last
    // ran in ("new" after its first save on an install from #456 on, nothing for any server of an older install: SERVER), what each mode's web app
    // last reported waiting in its outbox, and the verdict and contract of the last check. Each server's two web apps
    // keep their data in origins of their own (the server's, and BundleMode.hostFor's), so this state stays when
    // another server is saved and applies again when the person comes back to this one.
    private static final String BUNDLE = "bundle|";
    // Whether this install used a server before #456 ("before") or not ("fresh"): see noteInstall.
    private static final String KEY_INSTALL = "bundle_install";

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

    /**
     * Notes once whether this install already used a server before #456 (an address saved or last used then): its
     * servers' own origins may hold data a "new" first save would strand, so on such an install no server is "new".
     * Called at every start (MainActivity.load) and before every save, so it runs before the first one of either.
     */
    static void noteInstall(Context c) {
        SharedPreferences p = prefs(c);
        if (p.contains(KEY_INSTALL)) return;
        boolean before = p.contains(KEY_SERVER) || p.contains(KEY_LAST);
        p.edit().putString(KEY_INSTALL, before ? "before" : "fresh").apply();
    }

    static void set(Context c, String url) {
        noteInstall(c);
        SharedPreferences p = prefs(c);
        SharedPreferences.Editor e = p.edit().putString(KEY_SERVER, url).putString(KEY_LAST, url);
        // A server this install never opened: its first start may go straight to the bundled web app. On an install
        // from before #456 the server's own origin may already hold data: it starts as SERVER (no key) and moves
        // only once that web app reports nothing waiting (BundleMode.decide).
        boolean fresh = "fresh".equals(p.getString(KEY_INSTALL, null));
        if (fresh && !p.contains(key(url, "mode"))) e.putString(key(url, "mode"), "new");
        e.apply();
        pendingError = null;
    }

    static void clear(Context c) {
        prefs(c).edit().remove(KEY_SERVER).apply();
        pendingError = null;
    }

    private static String key(String origin, String what) {
        return BUNDLE + origin + "|" + what;
    }

    private static String outboxKey(String origin, BundleMode.Mode mode) {
        return key(origin, mode == BundleMode.Mode.BUNDLED ? "outbox_bundled" : "outbox_server");
    }

    private static String filesKey(String origin, BundleMode.Mode mode) {
        return key(origin, mode == BundleMode.Mode.BUNDLED ? "files_bundled" : "files_server");
    }

    /** The mode `origin` last ran in: null when nothing has run for it yet, SERVER for a server saved before #456. */
    static BundleMode.Mode lastMode(Context c, String origin) {
        return modeOf(prefs(c).getString(key(origin, "mode"), null));
    }

    static BundleMode.Mode modeOf(String stored) {
        if ("new".equals(stored)) return null;
        return "bundled".equals(stored) ? BundleMode.Mode.BUNDLED : BundleMode.Mode.SERVER;
    }

    /**
     * Records the mode this start runs `origin` in. On its very first start nothing has run in either of its origins,
     * so that mode's outbox starts empty (its web app's report replaces it); on a change of mode the new mode's old
     * report is dropped (it waits for a fresh one).
     */
    static void ranIn(Context c, String origin, BundleMode.Mode mode) {
        SharedPreferences p = prefs(c);
        String stored = p.getString(key(origin, "mode"), null);
        if (stored != null && modeOf(stored) == mode) return;
        SharedPreferences.Editor e = p.edit().putString(key(origin, "mode"), mode == BundleMode.Mode.BUNDLED ? "bundled" : "server");
        if ("new".equals(stored)) e.putInt(outboxKey(origin, mode), 0).putInt(filesKey(origin, mode), 0);
        else e.remove(outboxKey(origin, mode)).remove(filesKey(origin, mode));
        e.apply();
    }

    /**
     * What holds `origin` in `mode`: what its web app last reported waiting in its outbox plus the files it keeps only
     * on the phone; null until it reported both.
     */
    static Integer outbox(Context c, String origin, BundleMode.Mode mode) {
        SharedPreferences p = prefs(c);
        String k = outboxKey(origin, mode);
        String f = filesKey(origin, mode);
        return p.contains(k) && p.contains(f) ? p.getInt(k, -1) + p.getInt(f, -1) : null;
    }

    /** Keeps what the web app of `mode` reported; a null part keeps its last value. */
    static void reportOutbox(Context c, String origin, BundleMode.Mode mode, Integer count, Integer files) {
        SharedPreferences.Editor e = prefs(c).edit();
        if (count != null) e.putInt(outboxKey(origin, mode), count);
        if (files != null) e.putInt(filesKey(origin, mode), files);
        e.apply();
    }

    /** The last check's verdict for `origin` as stored (against the bundle of the app that ran it). */
    static BundleMode.Compat compat(Context c, String origin) {
        try {
            return BundleMode.Compat.valueOf(prefs(c).getString(key(origin, "compat"), "UNKNOWN"));
        } catch (IllegalArgumentException e) {
            return BundleMode.Compat.UNKNOWN;
        }
    }

    /**
     * The last check's verdict for `origin` against the bundle of THIS app, `bundled`: an app update may bring a web
     * app built against a newer contract, so the stored server contract is compared again (BundleMode.compat). A
     * refused origin stays refused; a verdict without a contract stays what it was.
     */
    static BundleMode.Compat compat(Context c, String origin, int bundled) {
        BundleMode.Compat stored = compat(c, origin);
        if (stored == BundleMode.Compat.UNKNOWN || stored == BundleMode.Compat.NO_CORS) return stored;
        Integer contract = contract(c, origin);
        return contract == null ? stored : BundleMode.compat(contract, bundled, true);
    }

    /** The server's contract at the last check, or null. */
    static Integer contract(Context c, String origin) {
        SharedPreferences p = prefs(c);
        String k = key(origin, "contract");
        return p.contains(k) ? p.getInt(k, 0) : null;
    }

    /** Keeps the last check's verdict (and the contract, when the answer had one) for `origin`. */
    static void checked(Context c, String origin, BundleMode.Compat compat, Integer contract) {
        SharedPreferences.Editor e = prefs(c).edit().putString(key(origin, "compat"), compat.name());
        // An answer without a contract (a server older than contracts, or downgraded) drops the one kept before.
        if (contract != null) e.putInt(key(origin, "contract"), contract);
        else e.remove(key(origin, "contract"));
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
