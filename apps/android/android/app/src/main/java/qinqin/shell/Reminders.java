package qinqin.shell;

import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;
import android.service.notification.StatusBarNotification;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * Local notifications without Google services: AlarmManager (inexact, allowed while idle) wakes ReminderReceiver,
 * which posts a NotificationCompat notification. The pending ones are kept in SharedPreferences so BootReceiver
 * can arm them again after a reboot or an app update (both clear alarms).
 */
final class Reminders {
    private static final String PREFS = "qinqin.reminders";
    private static final String KEY = "pending";
    static final String EXTRA_ID = "qinqin.shell.REMINDER_ID";

    private Reminders() {}

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    static synchronized List<ReminderSpec> all(Context c) {
        List<ReminderSpec> out = new ArrayList<>();
        for (String line : prefs(c).getStringSet(KEY, new HashSet<>())) {
            ReminderSpec s = ReminderSpec.decode(line);
            if (s != null) out.add(s);
        }
        return out;
    }

    private static void save(Context c, List<ReminderSpec> list) {
        Set<String> set = new HashSet<>();
        for (ReminderSpec s : list) set.add(s.encode());
        prefs(c).edit().putStringSet(KEY, set).apply();
    }

    static synchronized void put(Context c, ReminderSpec spec) {
        List<ReminderSpec> list = new ArrayList<>();
        for (ReminderSpec s : all(c)) if (s.id != spec.id) list.add(s);
        list.add(spec);
        save(c, list);
        arm(c, spec);
    }

    static synchronized ReminderSpec get(Context c, int id) {
        for (ReminderSpec s : all(c)) if (s.id == id) return s;
        return null;
    }

    static synchronized void remove(Context c, int id) {
        forget(c, id, null);
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        am.cancel(alarmIntent(c, id));
    }

    /**
     * Drops `id` from the stored set, under the lock that replaceAll and put take, so neither can lose a write to it.
     * With `only` given, only while the stored one is still that reminder (a replan may have replaced it meanwhile).
     */
    private static synchronized void forget(Context c, int id, ReminderSpec only) {
        List<ReminderSpec> list = new ArrayList<>();
        boolean changed = false;
        for (ReminderSpec s : all(c)) {
            if (s.id == id && (only == null || s.encode().equals(only.encode()))) changed = true;
            else list.add(s);
        }
        if (changed || only == null) save(c, list);
    }

    static synchronized void removeAll(Context c) {
        for (ReminderSpec s : all(c)) remove(c, s.id);
        save(c, new ArrayList<>());
    }

    /**
     * Replaces the stored reminders by `wanted` (one replan of the web app, #594) and touches only what changed:
     * removed ones lose their alarm, new and changed ones are armed, unchanged ones keep theirs. An unchanged one whose
     * alarm is gone (the app was force-stopped) is armed again. The stored set is written only when it changes. A
     * notification already shown is dismissed unless the plan still has its id (record 0011: nothing rather than old
     * counts); a shown one has fired and the plan has only future slots, so every replan in practice dismisses them
     * all. When the shown ones cannot be read, all are dismissed.
     *
     * The class lock is held across the binder calls (AlarmManager, NotificationManager, PendingIntent lookups) on
     * purpose: post and forget must not see the stored set half replaced. That is acceptable because a plan holds a
     * few slots (a week of them at most), so the whole call takes tens of milliseconds.
     */
    static synchronized ReminderDiff replaceAll(Context c, List<ReminderSpec> wanted) {
        Set<Integer> shown = shown(c);
        ReminderDiff d = ReminderDiff.of(all(c), wanted, shown == null ? new HashSet<>() : shown);
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        for (int id : d.removed) am.cancel(alarmIntent(c, id));
        for (ReminderSpec s : d.armed) {
            ensureChannel(c, s.channelId, s.channelName);
            arm(c, s);
        }
        for (ReminderSpec s : d.kept) if (!isArmed(c, s.id)) arm(c, s);
        if (d.changesStore()) save(c, d.next);
        try {
            NotificationManagerCompat nm = NotificationManagerCompat.from(c);
            if (shown == null) nm.cancelAll();
            else for (int id : d.dismissed) nm.cancel(id);
        } catch (RuntimeException ignored) {
            // the service is unavailable: nothing can be dismissed now, the next replan tries again
        }
        return d;
    }

    /**
     * The ids of the notifications in the shade; null when they cannot be read. Only reminders post notifications in
     * this app (untagged, by their id).
     */
    private static Set<Integer> shown(Context c) {
        try {
            NotificationManager nm = c.getSystemService(NotificationManager.class);
            Set<Integer> out = new HashSet<>();
            for (StatusBarNotification n : nm.getActiveNotifications()) {
                if (n.getTag() == null) out.add(n.getId());
            }
            return out;
        } catch (RuntimeException unavailable) {
            return null;
        }
    }

    /** Whether the alarm of a reminder still exists (a force stop removes the app's alarms and their intents). */
    private static boolean isArmed(Context c, int id) {
        Intent i = new Intent(c, ReminderReceiver.class).putExtra(EXTRA_ID, id);
        return PendingIntent.getBroadcast(c, id, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_NO_CREATE) != null;
    }

    /** Every scheduled reminder and every notification already shown (the server changed: they belong to the old account). */
    static synchronized void clearEverything(Context c) {
        removeAll(c);
        try {
            NotificationManagerCompat.from(c).cancelAll();
        } catch (RuntimeException ignored) {
            // nothing shown, or the service is unavailable: the alarms are gone, which is what matters
        }
    }

    /** After a reboot or an update: arm every stored reminder that is still in the future, forget the rest. */
    static synchronized void rearm(Context c, long now) {
        List<ReminderSpec> keep = ReminderSpec.upcoming(all(c), now);
        save(c, keep);
        for (ReminderSpec s : keep) arm(c, s);
    }

    private static PendingIntent alarmIntent(Context c, int id) {
        Intent i = new Intent(c, ReminderReceiver.class).putExtra(EXTRA_ID, id);
        return PendingIntent.getBroadcast(c, id, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    /** Inexact on purpose (no SCHEDULE_EXACT_ALARM special access): it may fire minutes late in Doze. */
    private static void arm(Context c, ReminderSpec spec) {
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, spec.at, alarmIntent(c, spec.id));
    }

    static void ensureChannel(Context c, String id, String name) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return;
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        if (nm.getNotificationChannel(id) == null) {
            nm.createNotificationChannel(new NotificationChannel(id, name, NotificationManager.IMPORTANCE_DEFAULT));
        }
    }

    /**
     * Posts the notification of a stored reminder (ReminderReceiver) and forgets it. ReminderReceiver read `spec`
     * before this call; a replan may have replaced or dropped it since. So the check, the notify and the forget happen
     * under the class lock that replaceAll takes: when the stored copy is gone or differs, nothing is shown (its old
     * text would be an old count).
     */
    static void post(Context c, ReminderSpec spec) {
        ensureChannel(c, spec.channelId, spec.channelName);
        Intent open = new Intent(c, NotificationTapActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        if (spec.route != null) open.putExtra(IncomingStore.EXTRA_ROUTE, spec.route);
        PendingIntent tap = PendingIntent.getActivity(c, spec.id, open, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        NotificationCompat.Builder b = new NotificationCompat.Builder(c, spec.channelId)
            .setSmallIcon(R.drawable.ic_stat_qinqin)
            .setContentTitle(spec.title)
            .setContentText(spec.body)
            .setStyle(new NotificationCompat.BigTextStyle().bigText(spec.body))
            .setContentIntent(tap)
            .setAutoCancel(true);
        Notification n = b.build();
        synchronized (Reminders.class) {
            ReminderSpec stored = get(c, spec.id);
            if (stored == null || !stored.encode().equals(spec.encode())) return;
            try {
                NotificationManagerCompat.from(c).notify(spec.id, n);
            } catch (SecurityException denied) {
                // POST_NOTIFICATIONS revoked since it was scheduled: nothing to show.
            }
            forget(c, spec.id, spec);
        }
    }
}
