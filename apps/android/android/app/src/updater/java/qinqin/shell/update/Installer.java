package qinqin.shell.update;

import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInstaller;
import android.os.Build;
import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.security.MessageDigest;

/**
 * Hands a checked APK to Android through a PackageInstaller session (#731). The file is copied into the session and
 * hashed again on the way (a different hash abandons the session), then deleted from the app's cache before the
 * session is committed: from then on only Android holds it. The commit's answer arrives at InstallReceiver, which shows
 * Android's own install prompt; the person always confirms (USER_ACTION_REQUIRED from Android 12).
 */
final class Installer {
    private Installer() {}

    /** Earlier sessions of this app that never finished (a prompt the person left open, a killed app). */
    static void abandonOld(Context c) {
        PackageInstaller pi = c.getPackageManager().getPackageInstaller();
        for (PackageInstaller.SessionInfo s : pi.getMySessions()) {
            try {
                pi.abandonSession(s.getSessionId());
            } catch (SecurityException | IllegalStateException ignored) {
                // already finished
            }
        }
    }

    /** Commits the session and returns its id; the answer comes to InstallReceiver. */
    static int install(Context c, File apk, long size, String sha) throws IOException {
        PackageInstaller pi = c.getPackageManager().getPackageInstaller();
        abandonOld(c);
        PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        params.setAppPackageName(c.getPackageName());
        params.setSize(size);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_REQUIRED);
        }
        int id = pi.createSession(params);
        boolean committed = false;
        try (PackageInstaller.Session session = pi.openSession(id)) {
            MessageDigest digest = Fetch.sha256();
            try (InputStream in = new FileInputStream(apk); OutputStream out = session.openWrite("qinqin.apk", 0, size)) {
                byte[] buf = new byte[64 * 1024];
                int n;
                while ((n = in.read(buf)) > 0) {
                    out.write(buf, 0, n);
                    digest.update(buf, 0, n);
                }
                session.fsync(out);
            }
            if (!ShaFile.matches(sha, Fetch.hex(digest.digest()))) throw new IOException("the file changed after its check");
            apk.delete();
            Intent status = new Intent(c, InstallReceiver.class).setPackage(c.getPackageName());
            int flags = PendingIntent.FLAG_UPDATE_CURRENT | (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S ? PendingIntent.FLAG_MUTABLE : 0);
            PendingIntent sender = PendingIntent.getBroadcast(c, id, status, flags);
            session.commit(sender.getIntentSender());
            committed = true;
            return id;
        } finally {
            apk.delete();
            if (!committed) {
                try {
                    pi.abandonSession(id);
                } catch (SecurityException | IllegalStateException ignored) {
                    // already gone
                }
            }
        }
    }
}
