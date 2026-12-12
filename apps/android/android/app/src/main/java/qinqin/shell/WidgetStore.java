package qinqin.shell;

import android.content.Context;
import android.content.SharedPreferences;

/**
 * The home-screen widget's counts on the device (#468): SharedPreferences, private to the app. Only numbers, the
 * workspace's name and two instants: no card, no word, no session. Read back through WidgetCounts.of, so a value that
 * does not pass the checks is never drawn.
 */
final class WidgetStore {
    private static final String PREFS = "qinqin.widget";
    private static final String DUE = "due";
    private static final String FRESH = "fresh";
    private static final String STREAK = "streak";
    private static final String WORKSPACE = "workspace";
    private static final String TAKEN_AT = "taken_at";
    private static final String STALE_AT = "stale_at";

    private WidgetStore() {}

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    /** The stored counts, or null (none, or cleared). */
    static WidgetCounts get(Context c) {
        SharedPreferences p = prefs(c);
        if (!p.contains(TAKEN_AT)) return null;
        return WidgetCounts.of(
            p.getInt(DUE, -1),
            p.getInt(FRESH, -1),
            p.getInt(STREAK, -1),
            p.getString(WORKSPACE, ""),
            p.getLong(TAKEN_AT, 0),
            p.getLong(STALE_AT, 0)
        );
    }

    static void put(Context c, WidgetCounts counts) {
        prefs(c).edit()
            .putInt(DUE, counts.due)
            .putInt(FRESH, counts.fresh)
            .putInt(STREAK, counts.streak)
            .putString(WORKSPACE, counts.workspace)
            .putLong(TAKEN_AT, counts.takenAt)
            .putLong(STALE_AT, counts.staleAt)
            .commit();
    }

    static void clear(Context c) {
        prefs(c).edit().clear().commit();
    }
}
