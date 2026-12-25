package qinqin.shell;

import android.app.Activity;
import android.appwidget.AppWidgetManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.view.WindowManager;
import android.view.Window;
import android.view.inputmethod.InputMethodManager;
import android.webkit.WebView;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsControllerCompat;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;

/**
 * qinqin's own tiny Capacitor plugin ("QinqinShell"): the saved server address, "Change server", Android 17's local
 * network permission for a server on the home network (#459, LocalNetwork), the colour behind the system bars, the
 * home-screen widget's counts (#468, StudyWidget) and the keyboard for a focused field, plus keep-awake and vibration,
 * and the bundled web app's server and outbox reports (#456, BundleMode). The other pieces of the shell are their own plugins
 * (SpeechPlugin, FilesPlugin, SharePlugin, PrintPlugin, NotificationsPlugin), registered in MainActivity; the rest is stock
 * Capacitor (App, ...).
 */
@CapacitorPlugin(
    name = "QinqinShell",
    permissions = {@Permission(strings = {LocalNetwork.PERMISSION}, alias = ShellPlugin.LOCAL_NETWORK)}
)
public class ShellPlugin extends Plugin {
    static final String LOCAL_NETWORK = "localNetwork";

    @PluginMethod
    public void getServer(PluginCall call) {
        JSObject r = new JSObject();
        r.put("url", ServerStore.get(getContext()));
        r.put("lastUrl", ServerStore.last(getContext()));
        call.resolve(r);
    }

    /**
     * Saves the address and starts the web app from it. Only the bundled first-run screen may do this: a
     * server's own page (the one remote origin that has the bridge) must not be able to repoint the app.
     */
    @PluginMethod
    public void setServer(PluginCall call) {
        if (!onFirstRunScreen()) {
            call.reject("only from the first-run screen");
            return;
        }
        String url = call.getString("url", "");
        if (!ServerStore.isAllowedOrigin(url)) {
            call.reject("not an allowed origin");
            return;
        }
        ServerStore.set(getContext(), url);
        call.resolve();
        reload();
    }

    /** Forgets the address (and the old account's reminders) and shows the first-run screen. */
    @PluginMethod
    public void clearServer(PluginCall call) {
        ServerStore.forget(getContext());
        call.resolve();
        reload();
    }

    /** Tries the saved server again (the first-run screen's Retry). */
    @PluginMethod
    public void retry(PluginCall call) {
        if (!onFirstRunScreen()) {
            call.reject("only from the first-run screen");
            return;
        }
        call.resolve();
        reload();
    }

    /**
     * `{server, newerServer}` for the web app bundled in the APK (#456): the saved server it reaches, and whether the
     * server's contract (at the last check) is newer than the one the bundled web app was built against, so a newer app
     * may exist. `{server: null}` on any other page: the first-run screen and a server's own page have none.
     */
    @PluginMethod
    public void bundledServer(PluginCall call) {
        JSObject r = new JSObject();
        String server = getActivity() instanceof MainActivity ? ((MainActivity) getActivity()).bundledServer() : null;
        if (server == null) {
            r.put("server", org.json.JSONObject.NULL);
            call.resolve(r);
            return;
        }
        Integer bundled = BundleInfo.contract(getContext());
        Integer serverContract = ServerStore.contract(getContext(), server);
        r.put("server", server);
        r.put("newerServer", bundled != null && serverContract != null && serverContract > bundled);
        call.resolve(r);
    }

    /**
     * `{count?, files?}`: how many items wait in the outbox of the running web app, and how many files it keeps only on
     * the phone (lib/native/handover.ts). The shell moves a server between its own web app and the bundled one only
     * once the one in use has neither (BundleMode). A missing part keeps its last value.
     */
    @PluginMethod
    public void reportOutbox(PluginCall call) {
        Integer count = call.getInt("count");
        Integer files = call.getInt("files");
        if ((count == null && files == null) || (count != null && count < 0) || (files != null && files < 0)) {
            call.reject("count and files must be 0 or more");
            return;
        }
        if (getActivity() instanceof MainActivity) ((MainActivity) getActivity()).reportOutbox(count, files);
        call.resolve();
    }

    /** `{state}`: "granted" (always, below Android 17), "prompt" or "denied" (LocalNetwork.state). */
    @PluginMethod
    public void localNetwork(PluginCall call) {
        call.resolve(localNetworkAnswer());
    }

    /**
     * Shows Android's dialog for the local network permission when it can still be shown; resolves `{state}` after.
     * Only the first-run screen asks: a server's page has no reason to.
     */
    @PluginMethod
    public void requestLocalNetwork(PluginCall call) {
        if (!onFirstRunScreen()) {
            call.reject("only from the first-run screen");
            return;
        }
        if (!LocalNetwork.enforced(Build.VERSION.SDK_INT) || !"prompt".equals(localNetworkState())) {
            call.resolve(localNetworkAnswer());
            return;
        }
        requestPermissionForAlias(LOCAL_NETWORK, call, "afterLocalNetwork");
    }

    @PermissionCallback
    private void afterLocalNetwork(PluginCall call) {
        LocalNetwork.markAsked(getContext());
        call.resolve(localNetworkAnswer());
    }

    /** Opens the app's page in the system settings (Permissions, Nearby devices), from the first-run screen. */
    @PluginMethod
    public void openAppSettings(PluginCall call) {
        if (!onFirstRunScreen()) {
            call.reject("only from the first-run screen");
            return;
        }
        Intent i = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", getContext().getPackageName(), null));
        i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        getActivity().startActivity(i);
        call.resolve();
    }

    private String localNetworkState() {
        Context c = getContext();
        boolean rationale = LocalNetwork.enforced(Build.VERSION.SDK_INT)
            && getActivity().shouldShowRequestPermissionRationale(LocalNetwork.PERMISSION);
        return LocalNetwork.state(Build.VERSION.SDK_INT, LocalNetwork.granted(c), LocalNetwork.asked(c), rationale);
    }

    private JSObject localNetworkAnswer() {
        JSObject r = new JSObject();
        r.put("state", localNetworkState());
        return r;
    }

    /** The system bars: the colour behind them and whether their icons are dark (on a light colour). */
    @PluginMethod
    public void setBars(PluginCall call) {
        String color = call.getString("background", "");
        boolean darkIcons = Boolean.TRUE.equals(call.getBoolean("darkIcons", false));
        if (!isBarColor(color)) {
            call.reject("background must be #rrggbb");
            return;
        }
        final int background = Color.parseColor(color);
        final Activity activity = getActivity();
        activity.runOnUiThread(() -> {
            Window window = activity.getWindow();
            window.getDecorView().setBackgroundColor(background);
            WindowInsetsControllerCompat c = WindowCompat.getInsetsController(window, window.getDecorView());
            c.setAppearanceLightStatusBars(darkIcons);
            c.setAppearanceLightNavigationBars(darkIcons);
            call.resolve();
        });
    }

    /** `{on}`: keeps the screen on while the page asks (a study session); the flag dies with the activity. */
    @PluginMethod
    public void keepAwake(PluginCall call) {
        final boolean on = Boolean.TRUE.equals(call.getBoolean("on", false));
        final Activity activity = getActivity();
        activity.runOnUiThread(() -> {
            Window window = activity.getWindow();
            if (on) window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
            else window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
            call.resolve();
        });
    }

    /** `{ms}`: one short vibration (grading feedback). Bounded to 10-200 ms; resolves `{vibrated}` (false: no vibrator). */
    @PluginMethod
    @SuppressWarnings("deprecation")
    public void vibrate(PluginCall call) {
        Integer asked = call.getInt("ms", 20);
        long ms = Math.max(10, Math.min(200, asked == null ? 20 : asked));
        Vibrator v = (Vibrator) getContext().getSystemService(Context.VIBRATOR_SERVICE);
        JSObject r = new JSObject();
        boolean ok = v != null && v.hasVibrator();
        if (ok) {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) v.vibrate(VibrationEffect.createOneShot(ms, VibrationEffect.DEFAULT_AMPLITUDE));
            else v.vibrate(ms);
        }
        r.put("vibrated", ok);
        call.resolve(r);
    }

    /**
     * `{due, fresh, streak, workspace, takenAt, staleAt}`: the home-screen widget's counts (#468), computed by the web
     * app (lib/home/phoneWidget.ts); stored on the device and drawn. Refused when a value is out of range
     * (WidgetCounts.of).
     */
    @PluginMethod
    public void setWidget(PluginCall call) {
        JSObject d = call.getData();
        Long due = ReminderSpec.asLong(d.opt("due"));
        Long fresh = ReminderSpec.asLong(d.opt("fresh"));
        Long streak = ReminderSpec.asLong(d.opt("streak"));
        Long takenAt = ReminderSpec.asLong(d.opt("takenAt"));
        Long staleAt = ReminderSpec.asLong(d.opt("staleAt"));
        WidgetCounts counts = due == null || fresh == null || streak == null || takenAt == null || staleAt == null
            ? null
            : WidgetCounts.of(due, fresh, streak, call.getString("workspace", ""), takenAt, staleAt);
        if (counts == null) {
            call.reject("not valid widget counts");
            return;
        }
        WidgetStore.put(getContext(), counts);
        WidgetRender.refresh(getContext());
        call.resolve();
    }

    /** Forgets the widget's counts (signing out): it says "Open to update". */
    @PluginMethod
    public void clearWidget(PluginCall call) {
        WidgetRender.clear(getContext());
        call.resolve();
    }

    /**
     * `{counts, state, placed}`: what the widget draws (counts null when none; state "empty", "stale" or "fresh") and
     * how many are on the home screen. For the emulator suite (apps/android/e2e), which cannot read a launcher's widget.
     */
    @PluginMethod
    public void widgetState(PluginCall call) {
        Context c = getContext();
        WidgetCounts counts = WidgetStore.get(c);
        JSObject r = new JSObject();
        if (counts == null) {
            r.put("counts", org.json.JSONObject.NULL);
        } else {
            JSObject o = new JSObject();
            o.put("due", counts.due);
            o.put("fresh", counts.fresh);
            o.put("streak", counts.streak);
            o.put("workspace", counts.workspace);
            o.put("takenAt", counts.takenAt);
            o.put("staleAt", counts.staleAt);
            r.put("counts", o);
        }
        r.put("state", WidgetCounts.state(counts, System.currentTimeMillis()).name().toLowerCase(java.util.Locale.ROOT));
        r.put("placed", WidgetRender.placed(c));
        call.resolve(r);
    }

    /** Asks the launcher to place the widget (Android's own dialog); resolves `{asked}` (false: the launcher cannot). */
    @PluginMethod
    public void pinWidget(PluginCall call) {
        AppWidgetManager m = AppWidgetManager.getInstance(getContext());
        boolean can = m != null && m.isRequestPinAppWidgetSupported();
        if (can) m.requestPinAppWidget(new ComponentName(getContext(), StudyWidget.class), null, null);
        JSObject r = new JSObject();
        r.put("asked", can);
        call.resolve(r);
    }

    /**
     * Raises the keyboard for the page's focused field: the widget's Look up and Add a word open Search with it up
     * (lib/search/start). A page can focus a field but cannot raise Android's keyboard without a tap.
     */
    @PluginMethod
    public void showKeyboard(PluginCall call) {
        final Activity activity = getActivity();
        activity.runOnUiThread(() -> {
            WebView web = getBridge().getWebView();
            web.requestFocus();
            InputMethodManager imm = (InputMethodManager) activity.getSystemService(Context.INPUT_METHOD_SERVICE);
            if (imm != null) imm.showSoftInput(web, 0);
            call.resolve();
        });
    }

    /** The one colour form the web app sends (bars.ts): `#rrggbb`. Named colours and `#aarrggbb` are refused. */
    static boolean isBarColor(String color) {
        return color != null && color.matches("#[0-9a-fA-F]{6}");
    }

    /** True while the bundled first-run screen is the page (no server is open: only then the bridge is its). */
    private boolean onFirstRunScreen() {
        return getActivity() instanceof MainActivity && ((MainActivity) getActivity()).isFirstRunScreen();
    }

    private void reload() {
        getActivity().runOnUiThread(() -> getActivity().recreate());
    }
}
