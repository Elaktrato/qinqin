package qinqin.shell.update;

import android.content.Context;
import android.content.SharedPreferences;

/**
 * What the updater keeps on the phone (#731), in private preferences of its own (not in backups: the manifest's backup
 * rules exclude every domain): the switch (on unless the person turned it off), when the last request to GitHub was
 * sent, the update the last answer offered, and the version whose notice the person put off with "Later".
 */
final class UpdateStore {
    private static final String FILE = "qinqin_update";
    private static final String ENABLED = "enabled";
    private static final String LAST_REQUEST = "last_request_at";
    private static final String CHECKED = "checked_at";
    private static final String DISMISSED = "dismissed";
    private static final String U = "update.";
    private static final String[] FIELDS = {"version", "tag", "notes", "page", "apkName", "apkUrl", "apkSize", "shaUrl", "shaSize"};

    private UpdateStore() {}

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(FILE, Context.MODE_PRIVATE);
    }

    static boolean enabled(Context c) {
        return prefs(c).getBoolean(ENABLED, true);
    }

    static void setEnabled(Context c, boolean on) {
        prefs(c).edit().putBoolean(ENABLED, on).apply();
    }

    static long lastRequestAt(Context c) {
        return prefs(c).getLong(LAST_REQUEST, 0);
    }

    /** Written before the request is sent: a request that never comes back still counts for the day. */
    static void requested(Context c, long at) {
        prefs(c).edit().putLong(LAST_REQUEST, at).commit();
    }

    /** When an answer was last read (0: never). */
    static long checkedAt(Context c) {
        return prefs(c).getLong(CHECKED, 0);
    }

    static String dismissed(Context c) {
        return prefs(c).getString(DISMISSED, null);
    }

    static void dismiss(Context c, String version) {
        prefs(c).edit().putString(DISMISSED, version).apply();
    }

    /** The answer of a check: the update it offers, or null for none. */
    static void answered(Context c, Release.Update u, long at) {
        SharedPreferences.Editor e = prefs(c).edit().putLong(CHECKED, at);
        for (String f : FIELDS) e.remove(U + f);
        if (u != null) {
            e.putString(U + "version", u.version)
                .putString(U + "tag", u.tag)
                .putString(U + "notes", u.notes)
                .putString(U + "page", u.page)
                .putString(U + "apkName", u.apkName)
                .putString(U + "apkUrl", u.apkUrl)
                .putLong(U + "apkSize", u.apkSize)
                .putString(U + "shaUrl", u.shaUrl)
                .putLong(U + "shaSize", u.shaSize);
        }
        e.apply();
    }

    /** The update the last answer offered, or null. */
    static Release.Update update(Context c) {
        SharedPreferences p = prefs(c);
        String version = p.getString(U + "version", null);
        if (version == null) return null;
        return new Release.Update(version, p.getString(U + "tag", ""), p.getString(U + "notes", ""), p.getString(U + "page", ""),
            p.getString(U + "apkName", ""), p.getString(U + "apkUrl", ""), p.getLong(U + "apkSize", 0),
            p.getString(U + "shaUrl", ""), p.getLong(U + "shaSize", 0));
    }
}
