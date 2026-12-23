package qinqin.shell;

import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Locale;

/**
 * Which web app the shell runs for the saved server (#456, docs/contracts/app-origin/): the server's own (SERVER, the
 * page is the server's origin) or the one built into the APK (BUNDLED, the page is http://{hostFor(server)}, a name
 * of its own under localhost, and reaches the server cross-origin). The decisions are pure (BundleModeTest); MainActivity and ServerStore feed them.
 *
 * - Eligible: a plain-http server on a private, non-loopback host. Its origin is no secure context, so the server's
 *   own web app gets no service worker and no offline start; an https server and http://localhost (a secure context)
 *   keep the server's web app, its version and its cookie session.
 * - Compatible: the server's last answer to the shell's check (ServerCheck) said it allows the app origin (CORS) and
 *   its contract is at least the one the bundled web app was built against. Unknown (never checked) counts as
 *   compatible; a check that says otherwise switches to SERVER (with the outbox rule below).
 * - Into BUNDLED: the two web apps keep their data in different origins, so a server running its own web app moves to
 *   the bundled one only once a check said OK (not merely UNKNOWN) and that web app reported an empty outbox
 *   (reportOutbox). The person signs in again there (the session was the server's cookie). A server saved before #456
 *   ran in SERVER mode.
 * - Out of BUNDLED: at once when the server refuses the app origin or is too old for it, whatever waits in the
 *   outbox: the bundled page cannot reach the server then, so it could never send it. What waits stays in that
 *   page's own origin and goes once the server takes the app again.
 * - A server's very first start (a fresh save) takes the mode it wants.
 */
final class BundleMode {
    enum Mode { SERVER, BUNDLED }

    /**
     * The host the bundled web app runs at for `origin`: "s" and the first 8 bytes of the SHA-256 of the origin, in
     * hex, under localhost. A name under localhost is a secure context; one name per server keeps each server's
     * session, data and outbox apart in the WebView, as the server's own origin did.
     */
    static String hostFor(String origin) {
        try {
            byte[] d = MessageDigest.getInstance("SHA-256").digest(origin.getBytes(StandardCharsets.UTF_8));
            StringBuilder h = new StringBuilder("s");
            for (int i = 0; i < 8; i++) h.append(String.format(Locale.ROOT, "%02x", d[i] & 0xff));
            return h.append(".localhost").toString();
        } catch (java.security.NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    /** The bundled web app's origin for `origin` (what the server's CORS sees). */
    static String appOrigin(String origin) {
        return "http://" + hostFor(origin);
    }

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
        if (want == Mode.SERVER) return Mode.SERVER;
        return compat == Compat.OK && outbox != null && outbox == 0 ? Mode.BUNDLED : Mode.SERVER;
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
