package qinqin.shell.update;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.CookieHandler;
import java.net.HttpURLConnection;
import java.net.URI;
import java.net.URL;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.Collections;
import java.util.List;
import java.util.Map;

/**
 * The updater's requests (#731), plain java.net. Every address is checked before it is asked (`Allow`), redirects are
 * followed by hand (at most three, each checked; none for the release answer), no cache, only the headers given (the
 * fixed user agent), no token, and no cookie: java.net hands the WebView's cookies to every request through the
 * process's default CookieHandler (Capacitor's), so the updater's threads go through NoCookies, which neither sends nor
 * keeps any while every other request of the app keeps its cookies (the emulator suite saw the server's session cookie
 * go to a release feed on the same host name). What is read is limited: a text to its maximum, a file to exactly the size
 * GitHub named, hashed with SHA-256 while it is written and deleted when anything is refused.
 */
final class Fetch {
    static final int MAX_REDIRECTS = 3;
    private static final int CONNECT_MS = 15_000;
    private static final int READ_MS = 30_000;

    interface Allow {
        boolean allowed(URL url);
    }

    /** Download progress: bytes so far of the total. */
    interface Progress {
        void at(long done, long total);
    }

    /** For tests: a call that may be refused. */
    interface Call {
        void run() throws Exception;
    }

    /** A request refused by a rule: "host", "redirects", "status", "tooLarge" or "size". */
    static final class Refused extends IOException {
        final String reason;
        final int status;

        Refused(String reason, int status) {
            super(reason + (status > 0 ? " " + status : ""));
            this.reason = reason;
            this.status = status;
        }
    }

    private Fetch() {}

    /** The default CookieHandler, wrapped: nothing in or out on a thread inside Fetch, the wrapped one elsewhere. */
    static final class NoCookies extends CookieHandler {
        private static final ThreadLocal<Boolean> INSIDE = new ThreadLocal<>();
        private final CookieHandler inner;

        NoCookies(CookieHandler inner) {
            this.inner = inner;
        }

        @Override
        public Map<String, List<String>> get(URI uri, Map<String, List<String>> headers) throws IOException {
            if (Boolean.TRUE.equals(INSIDE.get()) || inner == null) return Collections.emptyMap();
            return inner.get(uri, headers);
        }

        @Override
        public void put(URI uri, Map<String, List<String>> headers) throws IOException {
            if (!Boolean.TRUE.equals(INSIDE.get()) && inner != null) inner.put(uri, headers);
        }

        /** Runs `call` on this thread with no cookie, putting the wrapper in place first when it is not. */
        static <T> T without(IoCall<T> call) throws IOException {
            synchronized (NoCookies.class) {
                CookieHandler current = CookieHandler.getDefault();
                if (!(current instanceof NoCookies)) CookieHandler.setDefault(new NoCookies(current));
            }
            INSIDE.set(Boolean.TRUE);
            try {
                return call.run();
            } finally {
                INSIDE.remove();
            }
        }
    }

    interface IoCall<T> {
        T run() throws IOException;
    }

    /** GET `url` (no redirect) and read at most `max` bytes of a 200 answer. */
    static byte[] text(String url, Allow allow, int max, Map<String, String> headers) throws IOException {
        return NoCookies.without(() -> readText(url, allow, max, headers));
    }

    private static byte[] readText(String url, Allow allow, int max, Map<String, String> headers) throws IOException {
        HttpURLConnection c = open(new URL(url), allow, headers);
        try {
            int status = c.getResponseCode();
            if (status != 200) throw new Refused("status", status);
            long length = c.getContentLengthLong();
            if (length > max) throw new Refused("tooLarge", 0);
            try (InputStream in = c.getInputStream()) {
                ByteArrayOutputStream out = new ByteArrayOutputStream();
                byte[] buf = new byte[8192];
                int n;
                while ((n = in.read(buf)) > 0) {
                    if (out.size() + n > max) throw new Refused("tooLarge", 0);
                    out.write(buf, 0, n);
                }
                return out.toByteArray();
            }
        } finally {
            c.disconnect();
        }
    }

    /** GET `url` into `out`, following allowed redirects; exactly `size` bytes. Returns the SHA-256 in hex. */
    static String file(String url, Allow allow, long size, File out, Map<String, String> headers) throws IOException {
        return file(url, allow, size, out, headers, null);
    }

    static String file(String url, Allow allow, long size, File out, Map<String, String> headers, Progress progress) throws IOException {
        boolean ok = false;
        try {
            String hash = NoCookies.without(() -> download(new URL(url), allow, size, out, headers, progress));
            ok = true;
            return hash;
        } finally {
            if (!ok) out.delete();
        }
    }

    private static String download(URL url, Allow allow, long size, File out, Map<String, String> headers, Progress progress) throws IOException {
        for (int hop = 0; ; hop++) {
            HttpURLConnection c = open(url, allow, headers);
            try {
                int status = c.getResponseCode();
                if (status == 301 || status == 302 || status == 303 || status == 307 || status == 308) {
                    if (hop >= MAX_REDIRECTS) throw new Refused("redirects", status);
                    String location = c.getHeaderField("Location");
                    if (location == null) throw new Refused("status", status);
                    url = new URL(url, location);
                    continue;
                }
                if (status != 200) throw new Refused("status", status);
                long length = c.getContentLengthLong();
                if (length >= 0 && length != size) throw new Refused("size", 0);
                MessageDigest digest = sha256();
                long done = 0;
                try (InputStream in = c.getInputStream(); OutputStream o = new FileOutputStream(out)) {
                    byte[] buf = new byte[64 * 1024];
                    int n;
                    while ((n = in.read(buf)) > 0) {
                        if (done + n > size) throw new Refused("size", 0);
                        o.write(buf, 0, n);
                        digest.update(buf, 0, n);
                        done += n;
                        if (progress != null) progress.at(done, size);
                    }
                }
                if (done != size) throw new Refused("size", 0);
                return hex(digest.digest());
            } finally {
                c.disconnect();
            }
        }
    }

    private static HttpURLConnection open(URL url, Allow allow, Map<String, String> headers) throws IOException {
        if (!allow.allowed(url)) throw new Refused("host", 0);
        HttpURLConnection c = (HttpURLConnection) url.openConnection();
        c.setInstanceFollowRedirects(false);
        c.setUseCaches(false);
        c.setConnectTimeout(CONNECT_MS);
        c.setReadTimeout(READ_MS);
        for (Map.Entry<String, String> h : headers.entrySet()) c.setRequestProperty(h.getKey(), h.getValue());
        return c;
    }

    static MessageDigest sha256() {
        try {
            return MessageDigest.getInstance("SHA-256");
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    static String hex(byte[] b) {
        StringBuilder s = new StringBuilder(b.length * 2);
        for (byte x : b) {
            s.append(Character.forDigit((x >> 4) & 0xf, 16)).append(Character.forDigit(x & 0xf, 16));
        }
        return s.toString();
    }
}
