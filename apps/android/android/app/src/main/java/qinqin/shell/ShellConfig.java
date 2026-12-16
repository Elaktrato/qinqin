package qinqin.shell;

import android.content.Context;
import com.getcapacitor.CapConfig;
import java.util.Locale;

/**
 * The Capacitor options of the shell. MainActivity builds its CapConfig itself (the server is chosen at run time),
 * so Capacitor never reads capacitor.config.json: every option the shell relies on is set here.
 * - Bridge logging (each plugin call and its result written to logcat and the WebView console) only in a debuggable
 *   build. CapConfig.Builder turns it on for every build, where the JSON config would have meant debug builds only;
 *   a release build then stringified large plugin payloads (backup chunks, synthesized audio) just to log them.
 *   The switch is Capacitor's Logger as a whole, so a release build also leaves out its error lines and the WebView
 *   console messages it forwards to logcat (intended); the shell's own android.util.Log calls are not affected.
 * - WebView remote debugging: the Builder's own default (debuggable builds), stated here.
 * - No mixed content.
 * - The bundled pages are served over http (#456, BundleMode): the first-run screen at http://localhost, the web
 *   app at a name of its own under localhost per server (MainActivity sets the hostname).
 * - The WebView's background is qinqin's Day / Night chrome (R.color.qq_chrome, the colour of the window behind it),
 *   so the frames before the page paints match the splash screen and the window instead of being white.
 */
final class ShellConfig {
    private ShellConfig() {}

    /** A builder with the shell's options; MainActivity adds the server URL or the first-run start path. */
    static CapConfig.Builder builder(Context context, boolean debuggable, int chromeColor) {
        return new CapConfig.Builder(context)
            .setLoggingEnabled(debuggable)
            .setWebContentsDebuggingEnabled(debuggable)
            .setAllowMixedContent(false)
            // The bundled pages (the first-run screen and, on a plain-http server, the web app, #456) under localhost:
            // a secure context for the service worker, from which a request to an http server is not mixed content.
            .setAndroidScheme("http")
            .setBackgroundColor(webColor(chromeColor));
    }

    /** A color int as Capacitor's `#rrggbb` (WebColor.parseColor); the alpha is dropped, the chrome is opaque. */
    static String webColor(int color) {
        return String.format(Locale.ROOT, "#%06x", color & 0xffffff);
    }
}
