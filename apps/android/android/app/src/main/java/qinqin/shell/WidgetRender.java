package qinqin.shell;

import android.app.AlarmManager;
import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.res.Resources;
import android.os.Build;
import android.os.Bundle;
import android.text.format.DateFormat;
import android.util.SizeF;
import android.view.View;
import android.widget.RemoteViews;
import java.util.Date;
import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * Draws the home-screen widget (#468) from the stored counts and arms its one alarm. Every redraw reads the store and
 * the clock: before the learner's next day starts the widget shows the counts and when they were taken; from then on
 * (and with nothing stored) "Open to update". The alarm is inexact (AlarmManager.setWindow, RTC: no wake-up, no exact
 * alarm permission) at the day's end; the provider's update period, a reboot (BootReceiver), a clock or time zone
 * change and every hand-over redraw it as well. Only vector and shape drawables: no bitmap counts toward Android 17's
 * RemoteViews memory limit.
 */
final class WidgetRender {
    /** How late the day-end alarm may fire (an inexact window lets Android batch it). */
    private static final long ALARM_WINDOW_MS = 10L * 60_000L;
    private static final int REQUEST_STUDY = 1;
    private static final int REQUEST_LOOK_UP = 2;
    private static final int REQUEST_ADD_WORD = 3;
    private static final int REQUEST_ALARM = 4;

    private WidgetRender() {}

    /** Forgets the counts and redraws (signing out, Change server). */
    static void clear(Context c) {
        WidgetStore.clear(c);
        refresh(c);
    }

    /** Redraws every placed widget from the store and arms (or cancels) the day-end alarm. */
    static void refresh(Context c) {
        AppWidgetManager m = AppWidgetManager.getInstance(c);
        int[] ids = m == null ? new int[0] : m.getAppWidgetIds(new ComponentName(c, StudyWidget.class));
        WidgetCounts counts = WidgetStore.get(c);
        WidgetCounts.State state = WidgetCounts.state(counts, System.currentTimeMillis());
        for (int id : ids) m.updateAppWidget(id, views(c, m, id, counts, state));
        if (ids.length > 0 && state == WidgetCounts.State.FRESH) arm(c, counts.staleAt);
        else disarm(c);
    }

    /** The number of widgets on the home screen (the emulator suite reads it through ShellPlugin.widgetState). */
    static int placed(Context c) {
        AppWidgetManager m = AppWidgetManager.getInstance(c);
        return m == null ? 0 : m.getAppWidgetIds(new ComponentName(c, StudyWidget.class)).length;
    }

    private static RemoteViews views(Context c, AppWidgetManager m, int id, WidgetCounts counts, WidgetCounts.State state) {
        RemoteViews full = fill(c, R.layout.widget_study, counts, state, true);
        RemoteViews compact = fill(c, R.layout.widget_study_compact, counts, state, false);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            // Android 12+: the launcher picks the layout for each size the widget takes (portrait, landscape, resized).
            Map<SizeF, RemoteViews> bySize = new HashMap<>();
            bySize.put(new SizeF(40f, 40f), compact);
            bySize.put(new SizeF(WidgetSizes.FULL_MIN_WIDTH_DP, WidgetSizes.FULL_MIN_HEIGHT_DP), full);
            return new RemoteViews(bySize);
        }
        Bundle o = m.getAppWidgetOptions(id);
        int w = o.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, 0);
        int h = o.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT, 0);
        return WidgetSizes.compact(w, h) ? compact : full;
    }

    private static RemoteViews fill(Context c, int layout, WidgetCounts counts, WidgetCounts.State state, boolean actions) {
        Resources r = c.getResources();
        RemoteViews v = new RemoteViews(c.getPackageName(), layout);
        String title = counts != null && !counts.workspace.isEmpty() ? counts.workspace : c.getString(R.string.app_name);
        v.setTextViewText(R.id.widget_title, title);
        String description;
        if (state == WidgetCounts.State.FRESH) {
            Locale locale = r.getConfiguration().getLocales().get(0);
            v.setViewVisibility(R.id.widget_counts, View.VISIBLE);
            v.setViewVisibility(R.id.widget_stale, View.GONE);
            v.setTextViewText(R.id.widget_due, WidgetCounts.number(counts.due, locale));
            v.setTextViewText(R.id.widget_new, WidgetCounts.number(counts.fresh, locale));
            v.setTextViewText(R.id.widget_streak, WidgetCounts.number(counts.streak, locale));
            v.setTextViewText(R.id.widget_streak_label, r.getQuantityString(R.plurals.widget_streak, counts.streak));
            String updated = c.getString(R.string.widget_updated, DateFormat.getTimeFormat(c).format(new Date(counts.takenAt)));
            v.setTextViewText(R.id.widget_updated, updated);
            v.setViewVisibility(R.id.widget_updated, View.VISIBLE);
            description = c.getString(
                R.string.widget_a11y_counts,
                title,
                r.getQuantityString(R.plurals.widget_a11y_due, counts.due, counts.due),
                r.getQuantityString(R.plurals.widget_a11y_new, counts.fresh, counts.fresh),
                r.getQuantityString(R.plurals.widget_a11y_streak, counts.streak, counts.streak),
                updated
            );
        } else {
            v.setViewVisibility(R.id.widget_counts, View.GONE);
            v.setViewVisibility(R.id.widget_stale, View.VISIBLE);
            v.setViewVisibility(R.id.widget_updated, View.GONE);
            description = c.getString(R.string.widget_a11y_stale, title);
        }
        v.setContentDescription(android.R.id.background, description);
        v.setOnClickPendingIntent(android.R.id.background, open(c, ShellActions.STUDY, REQUEST_STUDY));
        if (actions) {
            v.setOnClickPendingIntent(R.id.widget_look_up, open(c, ShellActions.LOOK_UP, REQUEST_LOOK_UP));
            v.setOnClickPendingIntent(R.id.widget_add_word, open(c, ShellActions.ADD_WORD, REQUEST_ADD_WORD));
        }
        return v;
    }

    /** Opens MainActivity with one of the fixed actions (ShellActions): a direct activity start, no trampoline. */
    private static PendingIntent open(Context c, String action, int request) {
        Intent i = new Intent(c, MainActivity.class).setAction(action).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        return PendingIntent.getActivity(c, request, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    private static PendingIntent alarm(Context c) {
        Intent i = new Intent(c, StudyWidget.class).setAction(StudyWidget.ACTION_REFRESH);
        return PendingIntent.getBroadcast(c, REQUEST_ALARM, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    private static void arm(Context c, long at) {
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        if (am != null) am.setWindow(AlarmManager.RTC, at, ALARM_WINDOW_MS, alarm(c));
    }

    static void disarm(Context c) {
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        if (am != null) am.cancel(alarm(c));
    }
}
