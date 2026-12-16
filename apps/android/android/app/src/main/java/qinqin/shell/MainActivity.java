package qinqin.shell;

import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.os.Build;
import android.os.Bundle;
import android.webkit.CookieManager;
import androidx.activity.EdgeToEdge;
import androidx.core.content.ContextCompat;
import androidx.core.splashscreen.SplashScreen;
import com.getcapacitor.BridgeActivity;
import androidx.webkit.WebViewFeature;
import com.getcapacitor.CapConfig;

/**
 * Capacitor's `server.url` is a build-time setting, but the server is whatever the person typed. So the
 * activity builds the config itself, on every start:
 * - a saved server: serverUrl is that origin, and only that origin gets the bridge (the document-start script
 *   and the message listener are limited to the server URL's origin; links to other hosts open in the system
 *   browser, Bridge.launchIntent);
 * - a saved plain-http server on the home network (#456, BundleMode): the web app built into the APK at
 *   http://s<hash>.localhost (a name of its own per server, BundleMode.hostFor), which reaches the server
 *   cross-origin; the bridge stays with that bundled origin, never the server;
 * - none (first run, after Change server, or the saved server failed): the bundled first-run screen at
 *   http://localhost/first-run/, with the failure kind in its query;
 * - a saved server on the home network while Android 17's local network permission is missing (#459): the
 *   first-run screen with error=localNetwork, which says why and asks (the WebView would only time out).
 * Capacitor never reads capacitor.config.json here: the options the shell relies on are in ShellConfig.
 */
public class MainActivity extends BridgeActivity {
    /** Where the first-run screen lives in the bundle (www/first-run/, scripts/build-first-run.mjs). */
    static final String FIRST_RUN_PATH = "/first-run/index.html";

    private String server;
    /** The saved server this start runs the bundled web app for (#456, BundleMode); null in every other case. */
    private String bundledServer;
    private boolean failing;
    /** Set once this start has asked to start again in the other mode (switchIfDue). */
    private boolean switching;
    /** Into the bundled web app: start again once the app goes to the background (main thread only). */
    private boolean switchOnStop;
    /** Between onStop and onStart (main thread only). */
    private boolean stopped;

    /** True while the bundled first-run screen is the page: no server is open (set in load()). */
    boolean isFirstRunScreen() {
        return server == null && bundledServer == null;
    }

    /** The saved server while the page is the bundled web app, else null (ShellPlugin.bundledServer). */
    String bundledServer() {
        return bundledServer;
    }

    @Override
    public void onCreate(Bundle savedInstanceState) {
        // The activity starts on the splash theme (AppTheme.NoActionBarLaunch). installSplashScreen switches it to
        // postSplashScreenTheme (AppTheme.NoActionBar: no title, no action bar) before EdgeToEdge.enable builds the
        // window's decor; a decor built under the launch theme kept a window title with the activity label (#283).
        SplashScreen.installSplashScreen(this);
        EdgeToEdge.enable(this);
        registerPlugin(ShellPlugin.class);
        registerPlugin(SpeechPlugin.class);
        registerPlugin(FilesPlugin.class);
        registerPlugin(SharePlugin.class);
        registerPlugin(NotificationsPlugin.class);
        super.onCreate(savedInstanceState);
        // A share, a selected text or a notification tap that started the app: queued for the web app.
        IncomingStore.take(getIntent());
    }

    @Override
    protected void load() {
        // The launcher shortcut "Change server" (ChangeServerActivity): forget the saved server, show the form.
        if (ServerChange.consume()) ServerStore.forget(this);
        server = ServerStore.get(this);
        String failure = server == null ? null : ServerStore.takeError();
        // Old WebViews lack the message listener and the document-start script: Capacitor then exposes its
        // bridge to every page and frame it loads. Never open a remote server like that.
        if (server != null && failure == null && !webViewIsCurrent()) failure = "webview";
        if (server != null && failure == null && LocalNetwork.mustAsk(Build.VERSION.SDK_INT, LocalNetwork.granted(this), server)) {
            failure = "localNetwork";
        }
        boolean debuggable = (getApplicationInfo().flags & ApplicationInfo.FLAG_DEBUGGABLE) != 0;
        // The WebView background is the chrome colour of the theme in force now. The activity handles uiMode itself
        // (configChanges), so a Day / Night switch keeps this colour until the next recreate; it only shows before the
        // page's first paint.
        CapConfig.Builder b = ShellConfig.builder(this, debuggable, ContextCompat.getColor(this, R.color.qq_chrome));
        bundledServer = null;
        BundleMode.Mode mode = BundleMode.Mode.SERVER;
        if (server != null && failure == null) {
            Integer bundle = BundleInfo.contract(this);
            if (bundle != null) {
                BundleMode.Mode last = ServerStore.lastMode(this, server);
                Integer outbox = last == null ? null : ServerStore.outbox(this, server, last);
                mode = BundleMode.decide(server, ServerStore.compat(this, server, bundle), last, outbox);
            }
            ServerStore.ranIn(this, server, mode);
        }
        if (server != null && failure == null && mode == BundleMode.Mode.BUNDLED) {
            // The web app built into the APK, at this server's own name under localhost; it asks for the server
            // through the plugin.
            bundledServer = server;
            b.setHostname(BundleMode.hostFor(server)).setStartPath("/");
        } else if (server != null && failure == null) {
            b.setServerUrl(server);
        } else {
            String shown = server != null ? server : ServerStore.last(this);
            StringBuilder start = new StringBuilder(FIRST_RUN_PATH);
            String sep = "?";
            if (failure != null) {
                start.append(sep).append("error=").append(failure);
                sep = "&";
            }
            if (shown != null) start.append(sep).append("server=").append(android.net.Uri.encode(shown));
            b.setStartPath(start.toString());
            // The saved server stays saved: Retry loads it again, Change server forgets it.
            server = null;
        }
        config = b.create();
        super.load();
        if (bundledServer != null) {
            recheckServer(bundledServer, true);
        } else if (server != null) {
            getBridge().setWebViewClient(new ShellWebViewClient(getBridge(), this, server));
            recheckServer(server, false);
        }
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        IncomingStore.take(intent);
        if (ServerChange.consume()) {
            ServerStore.forget(this);
            recreate();
        }
    }

    private static boolean webViewIsCurrent() {
        return WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)
            && WebViewFeature.isFeatureSupported(WebViewFeature.DOCUMENT_START_SCRIPT);
    }

    /**
     * On an online start, ask the saved server who it is, off the main thread. A real answer that is not
     * qinqin's (error page, parked domain, captive portal) offers the first-run screen; no answer at all is
     * left alone, so the service worker still opens the app offline. A qinqin answer also says whether the server
     * takes the bundled web app (#456): its verdict is kept, and when it changes the mode this start should have,
     * the activity starts again in that mode (BundleMode's outbox rule still applies).
     */
    private void recheckServer(String origin, boolean bundled) {
        new Thread(() -> {
            ServerCheck.Answer a = ServerCheck.check(origin, BundleMode.appOrigin(origin));
            if (a.result == ServerCheck.Result.NOT_QINQIN) {
                showFirstRunError("notQinqin");
                return;
            }
            Integer contract = BundleInfo.contract(this);
            if (a.result != ServerCheck.Result.QINQIN || contract == null) return;
            BundleMode.Compat compat = BundleMode.compat(a.contract, contract, a.corsAllowed);
            ServerStore.checked(this, origin, compat, a.contract);
            switchIfDue(origin, bundled);
        }, "qinqin-server-check").start();
    }

    /**
     * Starts again in the other mode when BundleMode says so now: after a check changed the verdict, or once the
     * running web app reported an empty outbox. Any thread; at most once per start. Out of the bundled web app at
     * once (it cannot reach the server any more); into it only once the app is in the background (onStop), so a page
     * in use is never torn down under the person, who signs in again there.
     */
    private void switchIfDue(String origin, boolean bundled) {
        if (!due(origin, bundled)) return;
        synchronized (this) {
            if (switching) return;
            switching = true;
        }
        runOnUiThread(() -> {
            if (bundled || stopped) recreate();
            else switchOnStop = true;
        });
    }

    /** Whether BundleMode wants the other mode for `origin` now, from what is stored (any thread). */
    private boolean due(String origin, boolean bundled) {
        Integer bundle = BundleInfo.contract(this);
        if (bundle == null) return false;
        BundleMode.Mode now = bundled ? BundleMode.Mode.BUNDLED : BundleMode.Mode.SERVER;
        BundleMode.Compat compat = ServerStore.compat(this, origin, bundle);
        return BundleMode.decide(origin, compat, now, ServerStore.outbox(this, origin, now)) != now;
    }

    @Override
    public void onStart() {
        super.onStart();
        stopped = false;
    }

    @Override
    public void onStop() {
        super.onStop();
        stopped = true;
        if (switchOnStop) {
            switchOnStop = false;
            // Asked again: a review written since (the page reports every outbox change) keeps this mode.
            if (server != null && due(server, false)) {
                recreate();
            } else {
                synchronized (this) {
                    switching = false;
                }
            }
        }
    }

    /**
     * The web app of the running mode says how many items wait in its outbox (lib/native/handover.ts): the mode may
     * change only once it is 0 (BundleMode).
     */
    void reportOutbox(int count) {
        String origin = bundledServer != null ? bundledServer : server;
        if (origin == null || !origin.equals(ServerStore.get(this))) return;
        ServerStore.reportOutbox(this, origin, bundledServer != null ? BundleMode.Mode.BUNDLED : BundleMode.Mode.SERVER, count);
        if (BundleInfo.contract(this) != null) switchIfDue(origin, bundledServer != null);
    }

    /**
     * On an https server the session is an HttpOnly cookie (#377): write the WebView's cookies to disk whenever the app leaves the
     * front, so a sign-in survives the app being killed right after it.
     */
    @Override
    public void onPause() {
        super.onPause();
        CookieManager.getInstance().flush();
    }

    /** The saved server's page failed to load: show the first-run screen with the failure. */
    void showFirstRunError(String kind) {
        if (failing) return;
        failing = true;
        ServerStore.failed(kind);
        runOnUiThread(this::recreate);
    }
}
