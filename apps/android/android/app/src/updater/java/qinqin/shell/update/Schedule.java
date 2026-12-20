package qinqin.shell.update;

/**
 * When the app asks GitHub (#731): only while the switch is on, the updater is active (a release build signed with the
 * project's key, or the emulator's test build), the phone is online, and the last request is a day old. The page asks
 * on its start, when it comes back to the front and when it goes online; there is no background work. Every request
 * sent counts, answered or not. A last request "in the future" (the clock was set back) makes it due again.
 */
final class Schedule {
    static final long DAY_MS = 24L * 60 * 60 * 1000;

    private Schedule() {}

    static boolean due(boolean enabled, boolean active, boolean online, long lastRequestAt, long now) {
        if (!enabled || !active || !online) return false;
        if (lastRequestAt <= 0 || lastRequestAt > now) return true;
        return now - lastRequestAt >= DAY_MS;
    }

    /** "Later" hides the notice for that version: it shows again only for a newer one. */
    static boolean showNotice(String available, String dismissed) {
        SemVer a = SemVer.parse(available);
        if (a == null) return false;
        SemVer d = SemVer.parse(dismissed);
        return d == null || a.compareTo(d) > 0;
    }
}
