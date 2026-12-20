package qinqin.shell.update;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.io.BufferedReader;
import java.io.File;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import org.junit.After;
import org.junit.Before;
import org.junit.Test;

/**
 * #731: the two requests of the updater against a local server: limits on what is read, redirects only to allowed
 * addresses and at most three, the size GitHub named, the SHA-256 computed while the file is written, and nothing left
 * behind when a download is refused.
 */
public class FetchTest {
    private ServerSocket server;
    private String base;
    private final List<String> seen = Collections.synchronizedList(new ArrayList<>());
    private final List<String> cookies = Collections.synchronizedList(new ArrayList<>());
    private final List<String> agents = Collections.synchronizedList(new ArrayList<>());
    private File dir;

    private static final byte[] APK = new byte[300_000];

    static {
        for (int i = 0; i < APK.length; i++) APK[i] = (byte) (i * 31);
    }

    @Before
    public void start() throws Exception {
        server = new ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"));
        base = "http://127.0.0.1:" + server.getLocalPort();
        Thread t = new Thread(() -> {
            while (!server.isClosed()) {
                try (Socket s = server.accept()) {
                    answer(s);
                } catch (IOException e) {
                    // closed
                }
            }
        }, "fetch-test-server");
        t.setDaemon(true);
        t.start();
        dir = Files.createTempDirectory("qinqin-fetch").toFile();
    }

    /** A plain HTTP/1.1 answer per connection (the Android unit tests have no com.sun.net.httpserver). */
    private void answer(Socket s) throws IOException {
        BufferedReader in = new BufferedReader(new InputStreamReader(s.getInputStream(), StandardCharsets.ISO_8859_1));
        String request = in.readLine();
        if (request == null) return;
        String path = request.split(" ")[1];
        String line;
        while ((line = in.readLine()) != null && !line.isEmpty()) {
            int colon = line.indexOf(':');
            String name = line.substring(0, colon).trim();
            String value = line.substring(colon + 1).trim();
            if (name.equalsIgnoreCase("Cookie")) cookies.add(value);
            if (name.equalsIgnoreCase("User-Agent")) agents.add(value);
        }
        seen.add(path);
        byte[] body = new byte[0];
        String status = "200 OK";
        String location = null;
        if (path.equals("/feed")) {
            body = "{\"tag_name\":\"v0.15.0\"}".getBytes(StandardCharsets.UTF_8);
        } else if (path.equals("/big")) {
            body = new byte[5000];
        } else if (path.equals("/missing")) {
            status = "404 Not Found";
        } else if (path.equals("/apk")) {
            body = APK;
        } else if (path.startsWith("/hop")) {
            int n = Integer.parseInt(path.substring(4));
            location = n == 0 ? "/apk" : "/hop" + (n - 1);
            status = "302 Found";
        } else if (path.equals("/away")) {
            location = "http://127.0.0.2:1/apk";
            status = "302 Found";
        } else if (path.equals("/relative")) {
            location = "apk";
            status = "307 Temporary Redirect";
        }
        StringBuilder head = new StringBuilder("HTTP/1.1 ").append(status).append("\r\n");
        if (location != null) head.append("Location: ").append(location).append("\r\n");
        head.append("Content-Length: ").append(body.length).append("\r\nConnection: close\r\n\r\n");
        OutputStream o = s.getOutputStream();
        o.write(head.toString().getBytes(StandardCharsets.ISO_8859_1));
        o.write(body);
        o.flush();
    }

    @After
    public void stop() throws IOException {
        server.close();
        File[] left = dir.listFiles();
        if (left != null) for (File f : left) f.delete();
        dir.delete();
    }

    private Fetch.Allow local() {
        return url -> url.toString().startsWith(base + "/");
    }

    private static String sha(byte[] b) throws Exception {
        StringBuilder s = new StringBuilder();
        for (byte x : MessageDigest.getInstance("SHA-256").digest(b)) s.append(String.format("%02x", x & 0xff));
        return s.toString();
    }

    private static Map<String, String> headers() {
        return Collections.singletonMap("User-Agent", "qinqin-android-update-check");
    }

    private static void refused(Fetch.Call call, String reason) throws Exception {
        try {
            call.run();
            fail("not refused, want " + reason);
        } catch (Fetch.Refused r) {
            assertEquals(reason, r.reason);
        }
    }

    @Test
    public void readsAText() throws Exception {
        byte[] b = Fetch.text(base + "/feed", local(), 1024, headers());
        assertEquals("{\"tag_name\":\"v0.15.0\"}", new String(b, StandardCharsets.UTF_8));
        assertEquals(Collections.singletonList("qinqin-android-update-check"), agents);
        assertTrue(cookies.isEmpty());
    }

    /**
     * The app's WebView cookies reach java.net through a default CookieHandler (Capacitor's): the emulator suite saw the
     * server's session cookie go to the release feed on the same host name. The updater sends and keeps no cookie, and
     * every other request of the process still gets them.
     */
    @Test
    public void sendsNoCookieAndKeepsNone() throws Exception {
        java.net.CookieHandler before = java.net.CookieHandler.getDefault();
        List<String> stored = Collections.synchronizedList(new ArrayList<>());
        java.net.CookieHandler.setDefault(new java.net.CookieHandler() {
            @Override
            public Map<String, List<String>> get(java.net.URI uri, Map<String, List<String>> headers) {
                return Collections.singletonMap("Cookie", Collections.singletonList("qinqin_session=secret"));
            }

            @Override
            public void put(java.net.URI uri, Map<String, List<String>> headers) {
                stored.add(uri.toString());
            }
        });
        try {
            Fetch.text(base + "/feed", local(), 1024, headers());
            Fetch.file(base + "/hop1", local(), APK.length, new File(dir, "a.apk"), headers());
            assertTrue("cookies sent: " + cookies, cookies.isEmpty());
            assertTrue("cookies kept: " + stored, stored.isEmpty());
            // Any other request of the app (the WebView's own server check) still has them.
            java.net.HttpURLConnection other = (java.net.HttpURLConnection) new java.net.URL(base + "/feed").openConnection();
            assertEquals(200, other.getResponseCode());
            other.disconnect();
            assertEquals(Collections.singletonList("qinqin_session=secret"), cookies);
        } finally {
            java.net.CookieHandler.setDefault(before);
        }
    }

    @Test
    public void refusesALongTextAndAnError() throws Exception {
        refused(() -> Fetch.text(base + "/big", local(), 1024, headers()), "tooLarge");
        refused(() -> Fetch.text(base + "/missing", local(), 1024, headers()), "status");
    }

    @Test
    public void refusesAnAddressThatIsNotAllowedBeforeAskingIt() throws Exception {
        refused(() -> Fetch.text(base + "/feed", url -> false, 1024, headers()), "host");
        refused(() -> Fetch.file(base + "/apk", url -> false, APK.length, new File(dir, "a.apk"), headers()), "host");
        assertTrue(seen.isEmpty());
    }

    @Test
    public void downloadsAFileWithItsSha256() throws Exception {
        File out = new File(dir, "a.apk");
        String hash = Fetch.file(base + "/apk", local(), APK.length, out, headers());
        assertEquals(sha(APK), hash);
        assertArrayEquals(APK, Files.readAllBytes(out.toPath()));
    }

    @Test
    public void followsAtMostThreeAllowedRedirects() throws Exception {
        File out = new File(dir, "a.apk");
        assertEquals(sha(APK), Fetch.file(base + "/hop2", local(), APK.length, out, headers()));
        assertEquals(sha(APK), Fetch.file(base + "/relative", local(), APK.length, out, headers()));
        refused(() -> Fetch.file(base + "/hop3", local(), APK.length, out, headers()), "redirects");
        assertFalse(out.exists());
        refused(() -> Fetch.file(base + "/away", local(), APK.length, out, headers()), "host");
        assertFalse(out.exists());
        // A redirect is not followed for the release answer at all.
        refused(() -> Fetch.text(base + "/hop0", local(), 1024, headers()), "status");
    }

    @Test
    public void theSizeMustBeTheOneGitHubNamed() throws Exception {
        File out = new File(dir, "a.apk");
        refused(() -> Fetch.file(base + "/apk", local(), APK.length - 1, out, headers()), "size");
        assertFalse(out.exists());
        refused(() -> Fetch.file(base + "/apk", local(), APK.length + 1, out, headers()), "size");
        assertFalse(out.exists());
        assertNull(dir.listFiles((d, n) -> !n.equals("a.apk")).length == 0 ? null : "left a file behind");
    }
}
