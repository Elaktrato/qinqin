package qinqin.shell;

import android.Manifest;
import android.content.Context;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.os.Build;
import androidx.core.app.NotificationManagerCompat;
import androidx.core.content.ContextCompat;
import com.getcapacitor.JSArray;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;
import java.util.ArrayList;
import java.util.List;
import org.json.JSONArray;
import org.json.JSONObject;

/**
 * Local notifications, groundwork for the reminders (#137-#139): permission (Android 13's POST_NOTIFICATIONS),
 * schedule and cancel by id, a channel the web app names, a route a tap opens. No Firebase, no Play Services:
 * AlarmManager and NotificationCompat only (Reminders).
 */
@CapacitorPlugin(
    name = "QinqinNotifications",
    permissions = {@Permission(strings = {Manifest.permission.POST_NOTIFICATIONS}, alias = "notifications")}
)
public class NotificationsPlugin extends Plugin {
    private static final String ASKED = "asked";

    private SharedPreferences prefs() {
        return getContext().getSharedPreferences("qinqin.notifications", Context.MODE_PRIVATE);
    }

    /** "granted", "denied" or "prompt" (never asked, so the system dialog can still be shown). */
    private String state() {
        Context c = getContext();
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            boolean granted = ContextCompat.checkSelfPermission(c, Manifest.permission.POST_NOTIFICATIONS)
                == PackageManager.PERMISSION_GRANTED;
            if (!granted) return prefs().getBoolean(ASKED, false) ? "denied" : "prompt";
        }
        return NotificationManagerCompat.from(c).areNotificationsEnabled() ? "granted" : "denied";
    }

    private JSObject answer() {
        JSObject r = new JSObject();
        r.put("state", state());
        return r;
    }

    @PluginMethod
    public void permission(PluginCall call) {
        call.resolve(answer());
    }

    @PluginMethod
    public void requestPermission(PluginCall call) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU || !state().equals("prompt")) {
            call.resolve(answer());
            return;
        }
        requestPermissionForAlias("notifications", call, "afterRequest");
    }

    @PermissionCallback
    private void afterRequest(PluginCall call) {
        prefs().edit().putBoolean(ASKED, true).apply();
        call.resolve(answer());
    }

    /** A notification as the web app sends it (`{id, title, body?, at, channel: {id, name}, route?}`), or null. */
    private static ReminderSpec specOf(JSONObject o) {
        JSONObject channel = o.optJSONObject("channel");
        if (channel == null) channel = new JSONObject();
        Long id = ReminderSpec.asLong(o.opt("id"));
        Long at = ReminderSpec.asLong(o.opt("at"));
        if (id == null || at == null) return null;
        return ReminderSpec.of(id, str(o, "title"), str(o, "body"), at, str(channel, "id"), str(channel, "name"), str(o, "route"));
    }

    /** A string field, or null when it is absent or not a string (as PluginCall.getString answers). */
    private static String str(JSONObject o, String key) {
        Object v = o.opt(key);
        return v instanceof String ? (String) v : null;
    }

    /** `{id, title, body?, at, channel: {id, name}, route?}`; `at` is epoch milliseconds in the future. */
    @PluginMethod
    public void schedule(PluginCall call) {
        ReminderSpec spec = specOf(call.getData());
        if (spec == null) {
            call.reject("not a valid notification");
            return;
        }
        if (spec.at <= System.currentTimeMillis()) {
            call.reject("in the past");
            return;
        }
        Reminders.ensureChannel(getContext(), spec.channelId, spec.channelName);
        Reminders.put(getContext(), spec);
        call.resolve();
    }

    /**
     * `{items}` -> `{armed, removed, kept, dismissed}` (#594): the whole planned set in one call. The stored reminders
     * become the valid future ones of `items` (an invalid or past entry is skipped, as schedule() refuses it); only the
     * alarms that changed are cancelled or armed. A notification already shown is dismissed unless `items` still has
     * its id; a shown one has fired and `items` holds only future slots, so in practice every one goes. Rejects when
     * `items` is not a list.
     */
    @PluginMethod
    public void replaceAll(PluginCall call) {
        JSONArray items = call.getData().optJSONArray("items");
        if (items == null) {
            call.reject("not a list");
            return;
        }
        long now = System.currentTimeMillis();
        List<ReminderSpec> wanted = new ArrayList<>();
        for (int i = 0; i < items.length(); i++) {
            JSONObject o = items.optJSONObject(i);
            ReminderSpec spec = o == null ? null : specOf(o);
            if (spec != null && spec.at > now) wanted.add(spec);
        }
        ReminderDiff d = Reminders.replaceAll(getContext(), wanted);
        JSObject r = new JSObject();
        r.put("armed", d.armed.size());
        r.put("removed", d.removed.size());
        r.put("kept", d.kept.size());
        r.put("dismissed", d.dismissed.size());
        call.resolve(r);
    }

    @PluginMethod
    public void cancel(PluginCall call) {
        Long id = ReminderSpec.asLong(call.getData().opt("id"));
        if (id == null || id < 0 || id > Integer.MAX_VALUE) {
            call.reject("bad id");
            return;
        }
        Reminders.remove(getContext(), (int) (long) id);
        NotificationManagerCompat.from(getContext()).cancel((int) (long) id);
        call.resolve();
    }

    @PluginMethod
    public void cancelAll(PluginCall call) {
        Reminders.removeAll(getContext());
        NotificationManagerCompat.from(getContext()).cancelAll();
        call.resolve();
    }

    /** `{ids}`: the scheduled ones that have not fired yet. */
    @PluginMethod
    public void pending(PluginCall call) {
        JSArray ids = new JSArray();
        for (ReminderSpec s : Reminders.all(getContext())) ids.put(s.id);
        JSObject r = new JSObject();
        r.put("ids", ids);
        call.resolve(r);
    }
}
