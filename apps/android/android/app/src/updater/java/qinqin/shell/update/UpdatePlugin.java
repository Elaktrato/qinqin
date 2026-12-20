package qinqin.shell.update;

import android.content.Intent;
import android.net.Uri;
import android.provider.Settings;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.util.Locale;

/**
 * "QinqinUpdate" (#731): the web app's door to the updater (apps/web/src/lib/native/appUpdate.ts). Only in a build
 * with the updater (Gradle's -PqinqinUpdater=off leaves this whole folder out, and MainActivity registers the plugin
 * only when its class exists). The page shows the notice and the About line; the shell decides everything else
 * (Updater): when GitHub is asked, what is downloaded, what is checked.
 *
 * `status()` → `{active: false}` in a build that never checks (debug, another key), else `{active: true, enabled,
 * installed, checkedAt, available: {version, notes, page} | null, notice, phase, progress, error, canInstall}`.
 */
@CapacitorPlugin(name = "QinqinUpdate")
public class UpdatePlugin extends Plugin {
    private Updater updater;

    @Override
    public void load() {
        updater = Updater.get(getContext());
        if (updater.phase() == Updater.Phase.IDLE) updater.sweep();
    }

    private JSObject status() {
        updater.settle();
        JSObject r = new JSObject();
        r.put("active", updater.active());
        if (!updater.active()) return r;
        r.put("enabled", UpdateStore.enabled(getContext()));
        r.put("installed", updater.installedVersion());
        long checked = UpdateStore.checkedAt(getContext());
        r.put("checkedAt", checked > 0 ? Long.valueOf(checked) : org.json.JSONObject.NULL);
        Release.Update u = updater.available();
        if (u == null) {
            r.put("available", org.json.JSONObject.NULL);
            r.put("notice", false);
        } else {
            JSObject a = new JSObject();
            a.put("version", u.version);
            a.put("notes", u.notes);
            a.put("page", u.page);
            r.put("available", a);
            r.put("notice", Schedule.showNotice(u.version, UpdateStore.dismissed(getContext())));
        }
        r.put("phase", updater.phase().name().toLowerCase(Locale.ROOT));
        r.put("progress", updater.progress());
        String error = updater.error();
        r.put("error", error == null ? org.json.JSONObject.NULL : error);
        r.put("canInstall", updater.canInstall());
        return r;
    }

    @PluginMethod
    public void status(PluginCall call) {
        call.resolve(status());
    }

    /** `{force?}`: asks GitHub if it is due; resolves the status afterwards. `force` counts only in the test build. */
    @PluginMethod
    public void check(PluginCall call) {
        boolean force = Boolean.TRUE.equals(call.getBoolean("force", false));
        new Thread(() -> {
            updater.check(force);
            call.resolve(status());
        }, "qinqin-update-check").start();
    }

    /** `{on}`: the switch "Check for app updates". Off, the updater sends nothing at all. */
    @PluginMethod
    public void setEnabled(PluginCall call) {
        Boolean on = call.getBoolean("on");
        if (on == null) {
            call.reject("on must be true or false");
            return;
        }
        UpdateStore.setEnabled(getContext(), on);
        call.resolve(status());
    }

    /** `{version}`: "Later": the notice stays hidden until a newer version than this. */
    @PluginMethod
    public void dismiss(PluginCall call) {
        String version = call.getString("version");
        if (SemVer.parse(version) == null) {
            call.reject("version must be a version");
            return;
        }
        UpdateStore.dismiss(getContext(), version);
        updater.clearError();
        call.resolve(status());
    }

    /** Starts the download, the checks and Android's install prompt; resolves at once (the page follows `status`). */
    @PluginMethod
    public void update(PluginCall call) {
        updater.startUpdate();
        call.resolve(status());
    }

    /** Opens Android's "Install unknown apps" setting for qinqin. */
    @PluginMethod
    public void allowInstalls(PluginCall call) {
        Intent i = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + getContext().getPackageName()));
        i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        getActivity().startActivity(i);
        call.resolve();
    }
}
