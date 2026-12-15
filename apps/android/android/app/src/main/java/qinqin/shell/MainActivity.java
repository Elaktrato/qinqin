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
 * - none (first run, after Change server, or the saved server failed): the bundled first-run screen at
 *   https://localhost, with the failure kind in its query;
 * - a saved server on the home network while Android 17's local network permission is missing (#459): the
 *   first-run screen with error=localNetwork, which says why and asks (the WebView would only time out).
 * Capacitor never reads capacitor.config.json here: the options the shell relies on are in ShellConfig.
 */
public class MainActivity extends BridgeActivity {
    private String server;
    private boolean failing;

    /** True while the bundled first-run screen is the page: no server is open (set in load()). */
    boolean isFirstRunScreen() {
        return server == null;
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
        if (server != null && failure == null) {
            b.setServerUrl(server);
        } else {
            String shown = server != null ? server : ServerStore.last(this);
            StringBuilder start = new StringBuilder("/index.html");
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
        if (server != null) {
            getBridge().setWebViewClient(new ShellWebViewClient(getBridge(), this, server));
            recheckServer(server);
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
     * left alone, so the service worker still opens the app offline.
     */
    private void recheckServer(String origin) {
        new Thread(() -> {
            if (ServerCheck.check(origin) == ServerCheck.Result.NOT_QINQIN) showFirstRunError("notQinqin");
        }, "qinqin-server-check").start();
    }

    /**
     * The session is an HttpOnly cookie (#377): write the WebView's cookies to disk whenever the app leaves the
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
