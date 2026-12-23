package qinqin.shell;

import android.content.Context;
import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * What the APK knows about the web app built into it (#456): www/bundle.json, written by scripts/build-first-run.mjs
 * next to the web app's build, `{"contract": N}` (the contract version the web app was built against,
 * server/internal/api/version.go). Without the file (a build without the web app) there is no bundled web app: every
 * server gets its own.
 */
final class BundleInfo {
    private static final Pattern CONTRACT = Pattern.compile("\"contract\"\\s*:\\s*(\\d{1,9})");
    private static volatile boolean read = false;
    private static volatile Integer contract = null;

    private BundleInfo() {}

    /** The bundled web app's contract, or null when the APK has none. */
    static Integer contract(Context c) {
        if (read) return contract;
        try (InputStream in = c.getAssets().open("public/bundle.json")) {
            contract = parse(readAll(in));
        } catch (Exception e) {
            contract = null;
        }
        read = true;
        return contract;
    }

    static Integer parse(String json) {
        if (json == null) return null;
        Matcher m = CONTRACT.matcher(json);
        return m.find() ? Integer.valueOf(m.group(1)) : null;
    }

    private static String readAll(InputStream in) throws java.io.IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] buf = new byte[1024];
        int n;
        while ((n = in.read(buf)) > 0 && out.size() < 4096) out.write(buf, 0, n);
        return out.toString(StandardCharsets.UTF_8.name());
    }
}
