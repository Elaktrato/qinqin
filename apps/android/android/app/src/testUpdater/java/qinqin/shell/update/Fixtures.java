package qinqin.shell.update;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;

/** The test fixtures of the updater: its own (test resources, update/) and the repository's contracts. */
final class Fixtures {
    private Fixtures() {}

    /** A fixture under src/testUpdater/resources/update/. */
    static String resource(String name) throws IOException {
        try (InputStream in = Fixtures.class.getResourceAsStream("/update/" + name)) {
            if (in == null) throw new IOException("no fixture update/" + name);
            ByteArrayOutputStream out = new ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
            return out.toString(StandardCharsets.UTF_8.name());
        }
    }

    /** A file of the repository, found from the test's working directory upwards (Gradle runs tests in app/). */
    static String repoFile(String path) throws IOException {
        for (File dir = new File(System.getProperty("user.dir")).getAbsoluteFile(); dir != null; dir = dir.getParentFile()) {
            File f = new File(dir, path);
            if (f.isFile()) return new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8);
        }
        throw new IOException("not found above the working directory: " + path);
    }
}
