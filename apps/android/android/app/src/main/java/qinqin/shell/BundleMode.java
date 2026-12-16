package qinqin.shell;

import java.net.URI;
import java.util.Locale;

/**
 * Which web app the shell runs for the saved server (#456, docs/contracts/app-origin/): the server's own (SERVER, the
 * page is the server's origin) or the one built into the APK (BUNDLED, the page is http://localhost and reaches the
 * server cross-origin). The decisions are pure (BundleModeTest); MainActivity and ServerStore feed them.
 *
 * - Eligible: a plain-http server on a private, non-loopback host. Its origin is no secure context, so the server's
 *   own web app gets no service worker and no offline start; an https server and http://localhost (a secure context)
 *   keep the server's web app, its version and its cookie session.
 * - Compatible: the server's last answer to the shell's check (ServerCheck) said it allows the app origin (CORS) and
 *   its contract is at least the one the bundled web app was built against. Unknown (never checked) counts as
 *   compatible; a check that says otherwise switches to SERVER (with the outbox rule below).
 * - The outbox rule: the two web apps keep their data in different origins, so the mode changes only when the web app
 *   of the mode in use reported an empty outbox (reportOutbox), or nothing has run yet in this mode for this server
 *   (a fresh save). A server saved before #456 ran in SERVER mode.
 */
final class BundleMode {
    enum Mode { SERVER, BUNDLED }

    /** The ServerCheck verdict kept for the saved server. */
    enum Compat { UNKNOWN, OK, NO_CORS, TOO_OLD }

    private BundleMode() {}

    /** Whether `origin` gets the bundled web app: http, a private host, and not this device (loopback). */
    static boolean eligible(String origin) {
        if (!ServerStore.isOrigin(origin)) return false;
        try {
            URI u = new URI(origin);
            if (!"http".equals(u.getScheme())) return false;
            String host = u.getHost().toLowerCase(Locale.ROOT);
            if (host.endsWith(".")) host = host.substring(0, host.length() - 1);
            if (isLoopback(host)) return false;
            return ServerStore.isPrivateHost(host);
        } catch (Exception e) {
            return false;
        }
    }

    /** localhost, *.localhost, 127.0.0.0/8, [::1]: a secure context already, the server's web app works offline. */
    static boolean isLoopback(String host) {
        return host.equals("localhost") || host.endsWith(".localhost") || host.equals("[::1]") || host.matches("^127\\.\\d{1,3}\\.\\d{1,3}\\.\\d{1,3}$");
    }

    /** The mode the server should get now, before the outbox rule. */
    static Mode wanted(String origin, Compat compat) {
        if (!eligible(origin)) return Mode.SERVER;
        return compat == Compat.NO_CORS || compat == Compat.TOO_OLD ? Mode.SERVER : Mode.BUNDLED;
    }

    /**
     * The mode to start in.
     *
     * @param last the mode the server last ran in; null for a fresh save (nothing has run for it yet)
     * @param outbox what the web app of `last` reported waiting in its outbox; null when it never reported
     */
    static Mode decide(String origin, Compat compat, Mode last, Integer outbox) {
        Mode want = wanted(origin, compat);
        if (last == null || last == want) return want;
        return outbox != null && outbox == 0 ? want : last;
    }

    /**
     * The verdict of a /api/version answer: `contract` (null: none in the answer) against `bundled`, the contract the
     * bundled web app was built against, and whether the answer allowed the app origin.
     */
    static Compat compat(Integer contract, int bundled, boolean corsAllowed) {
        if (!corsAllowed) return Compat.NO_CORS;
        if (contract == null || contract < bundled) return Compat.TOO_OLD;
        return Compat.OK;
    }
}
