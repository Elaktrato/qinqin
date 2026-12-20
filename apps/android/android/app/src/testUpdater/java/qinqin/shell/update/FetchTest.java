package qinqin.shell.update;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import com.sun.net.httpserver.HttpServer;
import java.io.File;
import java.io.OutputStream;
import java.net.InetSocketAddress;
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
    private HttpServer server;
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
        server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/", ex -> {
            String path = ex.getRequestURI().getPath();
            seen.add(path);
            String c = ex.getRequestHeaders().getFirst("Cookie");
            if (c != null) cookies.add(c);
            agents.add(String.valueOf(ex.getRequestHeaders().getFirst("User-Agent")));
            byte[] body = new byte[0];
            int status = 200;
            if (path.equals("/feed")) {
                body = "{\"tag_name\":\"v0.15.0\"}".getBytes(StandardCharsets.UTF_8);
            } else if (path.equals("/big")) {
                body = new byte[5000];
            } else if (path.equals("/missing")) {
                status = 404;
            } else if (path.equals("/apk")) {
                body = APK;
            } else if (path.startsWith("/hop")) {
                int n = Integer.parseInt(path.substring(4));
                ex.getResponseHeaders().add("Location", n == 0 ? "/apk" : "/hop" + (n - 1));
                status = 302;
            } else if (path.equals("/away")) {
                ex.getResponseHeaders().add("Location", "http://127.0.0.2:1/apk");
                status = 302;
            } else if (path.equals("/relative")) {
                ex.getResponseHeaders().add("Location", "apk");
                status = 307;
            }
            ex.sendResponseHeaders(status, body.length == 0 ? -1 : body.length);
            try (OutputStream o = ex.getResponseBody()) {
                o.write(body);
            }
        });
        server.start();
        base = "http://127.0.0.1:" + server.getAddress().getPort();
        dir = Files.createTempDirectory("qinqin-fetch").toFile();
    }

    @After
    public void stop() {
        server.stop(0);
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
