package qinqin.shell.update;

import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.os.Build;
import java.io.File;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import qinqin.shell.BuildConfig;

/**
 * The app's updater (#731): one per process. It asks GitHub when Schedule says it may (the page asks on its start,
 * when it comes back to the front and when it goes online), keeps the answer, and on the person's Update downloads the
 * release's APK and .sha256 into the app's private cache, checks them (size, SHA-256, package, version, signing
 * certificates) and hands the APK to Android (Installer). Every failure ends in one error code the web app words;
 * the downloaded files are deleted on every way out, and at every start (sweep).
 *
 * Who is active: a build signed with the project's release key (BuildConfig.RELEASE_FINGERPRINT, from
 * apps/android/release-fingerprint.txt) asks GitHub; the emulator's debuggable test build asks its test feed
 * (BuildConfig.UPDATE_TEST_FEED, empty in every release build) and compares with its own certificate; every other
 * build (a debug build, one signed with another key) never asks.
 */
final class Updater {
    static final String USER_AGENT = "qinqin-android-update-check";

    /** idle, checking, downloading, installing (Android's prompt is open or about to be). */
    enum Phase { IDLE, CHECKING, DOWNLOADING, INSTALLING }

    private static Updater instance;

    private final Context app;
    private final Feed feed;
    /** The pinned certificate; null in the test build (the installed one is the reference). */
    private final String pin;
    private final boolean active;
    private Phase phase = Phase.IDLE;
    /** The committed PackageInstaller session while Android's prompt is open; -1 otherwise. */
    private int session = -1;
    private int progress;
    private String error;

    static synchronized Updater get(Context c) {
        if (instance == null) instance = new Updater(c.getApplicationContext());
        return instance;
    }

    private Updater(Context app) {
        this.app = app;
        boolean debuggable = (app.getApplicationInfo().flags & ApplicationInfo.FLAG_DEBUGGABLE) != 0;
        String testFeed = BuildConfig.UPDATE_TEST_FEED;
        Feed f = null;
        if (debuggable && testFeed != null && !testFeed.isEmpty()) {
            try {
                f = Feed.test(testFeed);
            } catch (IllegalArgumentException ignored) {
                f = null;
            }
        }
        if (f != null) {
            feed = f;
            pin = null;
            active = true;
        } else {
            feed = Feed.github();
            pin = Signers.normalize(BuildConfig.RELEASE_FINGERPRINT);
            ApkInspect.Facts me = ApkInspect.installed(app);
            active = !debuggable && pin != null && me != null && Signers.active(me.signers, pin);
        }
    }

    boolean active() {
        return active;
    }

    boolean testFeed() {
        return feed.isTest();
    }

    private File dir() {
        return new File(app.getCacheDir(), "updates");
    }

    /** Deletes every downloaded file (at every start, and before each download). */
    void sweep() {
        File[] files = dir().listFiles();
        if (files != null) for (File f : files) f.delete();
    }

    private static Map<String, String> headers(boolean json) {
        Map<String, String> h = new LinkedHashMap<>();
        h.put("User-Agent", USER_AGENT);
        if (json) {
            h.put("Accept", "application/vnd.github+json");
            h.put("X-GitHub-Api-Version", "2022-11-28");
        }
        return Collections.unmodifiableMap(h);
    }

    private boolean online() {
        ConnectivityManager cm = (ConnectivityManager) app.getSystemService(Context.CONNECTIVITY_SERVICE);
        if (cm == null) return false;
        Network n = cm.getActiveNetwork();
        NetworkCapabilities caps = n == null ? null : cm.getNetworkCapabilities(n);
        return caps != null && caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET);
    }

    String installedVersion() {
        ApkInspect.Facts me = ApkInspect.installed(app);
        return me == null ? null : me.versionName;
    }

    /**
     * Asks for the latest release when it is due (blocking: call off the main thread). `force` skips the day, only in
     * the test build (the emulator suite). The switch, the build and the connection are never skipped.
     */
    void check(boolean force) {
        boolean enabled = UpdateStore.enabled(app);
        long now = System.currentTimeMillis();
        boolean due = Schedule.due(enabled, active, online(), UpdateStore.lastRequestAt(app), now)
            || (force && feed.isTest() && Schedule.due(enabled, active, online(), 0, now));
        if (!due) return;
        synchronized (this) {
            if (phase != Phase.IDLE) return;
            phase = Phase.CHECKING;
        }
        try {
            UpdateStore.requested(app, now);
            String latest = feed.latestUrl();
            byte[] body = Fetch.text(latest, url -> url.toString().equals(latest), Release.MAX_BODY, headers(true));
            Release.Result r = Release.parse(new String(body, StandardCharsets.UTF_8), installedVersion(), feed);
            UpdateStore.answered(app, r.kind == Release.Kind.UPDATE ? r.update : null, System.currentTimeMillis());
        } catch (IOException | RuntimeException e) {
            // No answer: what the last answer said stays; the next request is due tomorrow.
        } finally {
            synchronized (this) {
                phase = Phase.IDLE;
            }
        }
    }

    /** The update to offer: the last answer's, while it is still newer than this app. */
    Release.Update available() {
        if (!active) return null;
        Release.Update u = UpdateStore.update(app);
        if (u == null) return null;
        SemVer mine = SemVer.parse(installedVersion());
        SemVer theirs = SemVer.parse(u.version);
        return mine != null && theirs != null && mine.compareTo(theirs) < 0 ? u : null;
    }

    synchronized Phase phase() {
        return phase;
    }

    synchronized int progress() {
        return progress;
    }

    synchronized String error() {
        return error;
    }

    synchronized void clearError() {
        error = null;
    }

    /**
     * The person's Update: download, check, install, on a thread of its own. It ends INSTALLING with Android's prompt
     * on its way, or IDLE with an error code: "network", "sha" (size or SHA-256 not the release's), "certificate",
     * "apk" (not this app at the release's version), "space", "install".
     */
    void startUpdate() {
        Release.Update u = available();
        synchronized (this) {
            if (phase != Phase.IDLE || u == null || !canInstall()) return;
            phase = Phase.DOWNLOADING;
            progress = 0;
            error = null;
        }
        new Thread(() -> update(u), "qinqin-update").start();
    }

    private void update(Release.Update u) {
        String failure = null;
        File apk = new File(dir(), u.apkName);
        File sha = new File(dir(), u.apkName + ".sha256");
        try {
            sweep();
            if (!dir().isDirectory() && !dir().mkdirs()) throw new IOException("no cache directory");
            if (!u.apkUrl.equals(feed.assetUrl(u.tag, u.apkName)) || !u.shaUrl.equals(feed.assetUrl(u.tag, u.apkName + ".sha256"))) {
                failure = "network";
                return;
            }
            if (app.getCacheDir().getUsableSpace() < u.apkSize * 2 + 16L * 1024 * 1024) {
                failure = "space";
                return;
            }
            Fetch.file(u.shaUrl, feed::downloadAllowed, u.shaSize, sha, headers(false));
            String expected = ShaFile.parse(new String(Files.readAllBytes(sha.toPath()), StandardCharsets.UTF_8), u.apkName);
            if (expected == null) {
                failure = "sha";
                return;
            }
            String actual = Fetch.file(u.apkUrl, feed::downloadAllowed, u.apkSize, apk, headers(false), (done, total) -> {
                synchronized (this) {
                    progress = (int) (done * 100 / Math.max(1, total));
                }
            });
            if (!ShaFile.matches(expected, actual)) {
                failure = "sha";
                return;
            }
            ApkInspect.Facts facts = ApkInspect.archive(app, apk);
            ApkInspect.Facts me = ApkInspect.installed(app);
            if (facts == null || me == null) {
                failure = "apk";
                return;
            }
            if (ApkRules.problem(app.getPackageName(), facts.packageName, u.version, facts.versionName, me.versionCode, facts.versionCode) != null) {
                failure = "apk";
                return;
            }
            if (Signers.verdict(me.signers, facts.signers, pin) != Signers.Verdict.OK) {
                failure = "certificate";
                return;
            }
            synchronized (this) {
                phase = Phase.INSTALLING;
            }
            int id = Installer.install(app, apk, u.apkSize, actual);
            synchronized (this) {
                session = id;
            }
        } catch (Fetch.Refused e) {
            failure = "size".equals(e.reason) ? "sha" : "network";
        } catch (IOException | RuntimeException e) {
            failure = phase() == Phase.INSTALLING ? "install" : "network";
        } finally {
            apk.delete();
            sha.delete();
            if (failure != null) {
                synchronized (this) {
                    phase = Phase.IDLE;
                    error = failure;
                }
            }
        }
    }

    /** Android's prompt is on screen (InstallReceiver). */
    void promptShown() {
        synchronized (this) {
            phase = Phase.INSTALLING;
        }
    }

    /** The session ended: null when Android installed it, else "cancelled" or "install" (InstallReceiver). */
    void installFinished(String failure) {
        sweep();
        synchronized (this) {
            phase = Phase.IDLE;
            session = -1;
            error = failure;
        }
    }

    /**
     * While Android's prompt was open: when the session is gone without an answer having reached InstallReceiver (the
     * prompt closed some other way), the update is over and was not installed.
     */
    void settle() {
        int id;
        synchronized (this) {
            if (phase != Phase.INSTALLING || session < 0) return;
            id = session;
        }
        if (app.getPackageManager().getPackageInstaller().getSessionInfo(id) == null) installFinished("cancelled");
    }

    /** Whether Android lets this app install packages ("Install unknown apps" for qinqin). */
    boolean canInstall() {
        return Build.VERSION.SDK_INT < Build.VERSION_CODES.O || app.getPackageManager().canRequestPackageInstalls();
    }
}
