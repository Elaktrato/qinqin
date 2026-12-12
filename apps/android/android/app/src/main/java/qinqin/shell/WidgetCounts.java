package qinqin.shell;

import java.text.NumberFormat;
import java.util.Locale;

/**
 * What the home-screen widget shows (#468): the cards due now and the new cards left today of the current workspace,
 * the streak, the workspace's name, when the web app counted them and when the learner's next day starts. The web app
 * computes them (apps/web lib/home/phoneWidget.ts) and hands them over through ShellPlugin.setWidget; nothing here
 * asks the server. Pure (WidgetCountsTest): the checks on what arrives over the bridge, and the widget's state.
 */
final class WidgetCounts {
    /** The web app clamps to the same bound (phoneWidget.ts MAX_COUNT). */
    static final int MAX_COUNT = 999_999;
    /** The tile shows at most three digits. */
    static final int SHOWN_MAX = 999;
    static final int MAX_NAME = 60;
    /** A learner day is at most 25 hours long, so the next one starts within two days of any count. */
    static final long MAX_VALID_MS = 48L * 3_600_000L;
    /** A clock a little behind the one that took the counts (another clock source, a correction) is fine. */
    static final long CLOCK_SKEW_MS = 10L * 60_000L;
    /** Counts from before 2020 are a wrong clock, not a count. */
    private static final long EARLIEST = 1_577_836_800_000L;

    enum State {
        /** Nothing stored: never handed over, or cleared by signing out or Change server. */
        EMPTY,
        /** The learner's day the counts were taken on is over (or the clock went back): "Open to update". */
        STALE,
        FRESH
    }

    final int due;
    final int fresh;
    final int streak;
    final String workspace;
    final long takenAt;
    final long staleAt;

    private WidgetCounts(int due, int fresh, int streak, String workspace, long takenAt, long staleAt) {
        this.due = due;
        this.fresh = fresh;
        this.streak = streak;
        this.workspace = workspace;
        this.takenAt = takenAt;
        this.staleAt = staleAt;
    }

    /** The counts, or null when any value is out of range (the bridge is reachable from the server's page). */
    static WidgetCounts of(long due, long fresh, long streak, String workspace, long takenAt, long staleAt) {
        if (!inRange(due) || !inRange(fresh) || !inRange(streak)) return null;
        if (takenAt < EARLIEST || staleAt <= takenAt || staleAt - takenAt > MAX_VALID_MS) return null;
        return new WidgetCounts((int) due, (int) fresh, (int) streak, cleanName(workspace), takenAt, staleAt);
    }

    private static boolean inRange(long n) {
        return n >= 0 && n <= MAX_COUNT;
    }

    /** One line: control characters dropped (line breaks become spaces), trimmed, at most 60 characters. */
    static String cleanName(String raw) {
        String s = IncomingText.clean(raw);
        if (s == null) return "";
        if (s.codePointCount(0, s.length()) > MAX_NAME) s = s.substring(0, s.offsetByCodePoints(0, MAX_NAME)).trim();
        return s;
    }

    static State state(WidgetCounts c, long now) {
        if (c == null) return State.EMPTY;
        if (now >= c.staleAt || now < c.takenAt - CLOCK_SKEW_MS) return State.STALE;
        return State.FRESH;
    }

    /** A count as the tile shows it, in the locale's digits; more than 999 is "999+". */
    static String number(int n, Locale locale) {
        NumberFormat f = NumberFormat.getIntegerInstance(locale);
        return n > SHOWN_MAX ? f.format(SHOWN_MAX) + "+" : f.format(n);
    }
}
