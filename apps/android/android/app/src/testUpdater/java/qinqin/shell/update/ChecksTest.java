package qinqin.shell.update;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import java.net.URL;
import java.util.Arrays;
import java.util.Collections;
import java.util.HashSet;
import java.util.Set;
import org.junit.Test;

/**
 * #731: the checks between the download and Android's install prompt (the .sha256 file, the APK's package, version and
 * signing certificates), where a download may come from, and when the app asks GitHub at all.
 */
public class ChecksTest {
    private static final String HASH = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
    private static final String PIN = "dd404b098b56a59931fbad957df8b44d5f5cf650297ac986e5b745ac9d266bbd";
    private static final String OTHER = "aa404b098b56a59931fbad957df8b44d5f5cf650297ac986e5b745ac9d266bbd";

    private static Set<String> set(String... s) {
        return new HashSet<>(Arrays.asList(s));
    }

    @Test
    public void readsTheSha256File() {
        assertEquals(HASH, ShaFile.parse(HASH + "  qinqin-0.15.0.apk\n", "qinqin-0.15.0.apk"));
        assertEquals(HASH, ShaFile.parse(HASH + " *qinqin-0.15.0.apk", "qinqin-0.15.0.apk"));
        assertEquals(HASH, ShaFile.parse(HASH.toUpperCase(java.util.Locale.ROOT) + "\n", "qinqin-0.15.0.apk"));
        assertEquals(HASH, ShaFile.parse("\n" + HASH + "  qinqin-0.15.0.apk\r\n\n", "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse(HASH + "  qinqin-0.16.0.apk", "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse(HASH.substring(1) + "  qinqin-0.15.0.apk", "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse("g" + HASH.substring(1), "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse(HASH + "  qinqin-0.15.0.apk\n" + HASH + "  qinqin-0.15.0.apk", "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse("", "qinqin-0.15.0.apk"));
        assertNull(ShaFile.parse(null, "qinqin-0.15.0.apk"));
    }

    @Test
    public void aShaMismatchIsRefused() {
        assertTrue(ShaFile.matches(HASH, HASH));
        assertFalse(ShaFile.matches(HASH, HASH.replace('0', '1')));
        assertFalse(ShaFile.matches(HASH, null));
        assertFalse(ShaFile.matches(null, HASH));
    }

    @Test
    public void theCertificatesMustBeTheInstalledAppsAndThePinnedOne() {
        assertEquals(Signers.Verdict.OK, Signers.verdict(set(PIN), set(PIN), PIN));
        // Colons and capitals as apksigner and keytool print them.
        assertEquals(Signers.Verdict.OK, Signers.verdict(set(PIN), set(PIN.toUpperCase(java.util.Locale.ROOT)), "DD:40:" + PIN.substring(4)));
        assertEquals(Signers.Verdict.DIFFERENT, Signers.verdict(set(PIN), set(OTHER), PIN));
        assertEquals(Signers.Verdict.DIFFERENT, Signers.verdict(set(PIN), set(PIN, OTHER), PIN));
        assertEquals(Signers.Verdict.NO_CERTIFICATES, Signers.verdict(set(PIN), Collections.<String>emptySet(), PIN));
        assertEquals(Signers.Verdict.NO_CERTIFICATES, Signers.verdict(set(PIN), null, PIN));
        // An installed app that is not signed with the project's key: never (its own key cannot take the update).
        assertEquals(Signers.Verdict.NOT_PROJECT_KEY, Signers.verdict(set(OTHER), set(OTHER), PIN));
        // The emulator's test build: no pin, the installed (debug) certificate is the reference.
        assertEquals(Signers.Verdict.OK, Signers.verdict(set(OTHER), set(OTHER), null));
        assertEquals(Signers.Verdict.DIFFERENT, Signers.verdict(set(OTHER), set(PIN), null));
    }

    @Test
    public void onlyTheProjectsKeyTurnsTheUpdaterOn() {
        assertTrue(Signers.active(set(PIN), PIN));
        assertFalse(Signers.active(set(OTHER), PIN));
        assertFalse(Signers.active(set(PIN, OTHER), PIN));
        assertFalse(Signers.active(Collections.<String>emptySet(), PIN));
        assertFalse(Signers.active(set(PIN), ""));
        assertFalse(Signers.active(set(PIN), null));
    }

    @Test
    public void readsThePinnedFingerprintFile() {
        assertEquals(PIN, Signers.pinFromFile("# the release key\n" + PIN + "\n"));
        assertEquals(PIN, Signers.pinFromFile("DD:40:" + PIN.substring(4).toUpperCase(java.util.Locale.ROOT)));
        assertNull(Signers.pinFromFile("# nothing yet\n"));
        assertNull(Signers.pinFromFile("not a fingerprint"));
        assertNull(Signers.pinFromFile(PIN + "\n" + OTHER));
        assertEquals(PIN, Signers.normalize("dd:40:" + PIN.substring(4)));
        assertNull(Signers.normalize("12:34"));
    }

    @Test
    public void theApkMustBeThisAppAtTheReleasedVersion() {
        assertNull(ApkRules.problem("qinqin.app", "qinqin.app", "0.15.0", "0.15.0", 140099, 150099));
        assertEquals("package", ApkRules.problem("qinqin.app", "evil.app", "0.15.0", "0.15.0", 140099, 150099));
        assertEquals("package", ApkRules.problem("qinqin.app", null, "0.15.0", "0.15.0", 140099, 150099));
        assertEquals("version", ApkRules.problem("qinqin.app", "qinqin.app", "0.15.0", "0.16.0", 140099, 150099));
        assertEquals("version", ApkRules.problem("qinqin.app", "qinqin.app", "0.15.0", null, 140099, 150099));
        assertEquals("versionCode", ApkRules.problem("qinqin.app", "qinqin.app", "0.15.0", "0.15.0", 150099, 150099));
        assertEquals("versionCode", ApkRules.problem("qinqin.app", "qinqin.app", "0.15.0", "0.15.0", 150099, 140099));
    }

    @Test
    public void downloadsComeOnlyFromGitHubsReleaseAssetHosts() throws Exception {
        Feed gh = Feed.github();
        assertTrue(gh.downloadAllowed(new URL("https://github.com/Elaktrato/qinqin/releases/download/v0.15.0/qinqin-0.15.0.apk")));
        assertTrue(gh.downloadAllowed(new URL("https://objects.githubusercontent.com/github-production-release-asset/1?X-Amz=1")));
        assertTrue(gh.downloadAllowed(new URL("https://release-assets.githubusercontent.com/github-production-release-asset/1?sp=r")));
        assertFalse(gh.downloadAllowed(new URL("http://objects.githubusercontent.com/x")));
        assertFalse(gh.downloadAllowed(new URL("https://objects.githubusercontent.com:444/x")));
        assertFalse(gh.downloadAllowed(new URL("https://evil.githubusercontent.com/x")));
        assertFalse(gh.downloadAllowed(new URL("https://objects.githubusercontent.com.evil.example/x")));
        assertFalse(gh.downloadAllowed(new URL("https://api.github.com/x")));
        assertFalse(gh.downloadAllowed(new URL("https://u:p@objects.githubusercontent.com/x")));
        assertFalse(gh.downloadAllowed(new URL("https://localhost/x")));
        Feed test = Feed.test("http://localhost:8790");
        assertTrue(test.downloadAllowed(new URL("http://localhost:8790/anything")));
        assertFalse(test.downloadAllowed(new URL("http://localhost:8791/anything")));
        assertFalse(test.downloadAllowed(new URL("https://objects.githubusercontent.com/x")));
    }

    @Test
    public void asksGitHubAtMostOnceADayOnlyWhenOnAndOnline() {
        long now = 1_800_000_000_000L;
        long day = Schedule.DAY_MS;
        assertTrue(Schedule.due(true, true, true, 0, now));
        assertTrue(Schedule.due(true, true, true, now - day, now));
        assertFalse(Schedule.due(true, true, true, now - day + 1, now));
        assertFalse(Schedule.due(true, true, true, now - 60_000, now));
        // A clock set back: the last request "in the future" makes the check due again.
        assertTrue(Schedule.due(true, true, true, now + 3_600_000, now));
        // The switch off: never.
        assertFalse(Schedule.due(false, true, true, 0, now));
        assertFalse(Schedule.due(false, true, true, now - 10 * day, now));
        // Offline: never.
        assertFalse(Schedule.due(true, true, false, 0, now));
        // Not active (a debug build, a build signed with another key): never.
        assertFalse(Schedule.due(true, false, true, 0, now));
    }

    @Test
    public void laterHidesTheNoticeUntilANewerVersion() {
        assertTrue(Schedule.showNotice("0.15.0", null));
        assertTrue(Schedule.showNotice("0.15.0", ""));
        assertFalse(Schedule.showNotice("0.15.0", "0.15.0"));
        assertFalse(Schedule.showNotice("0.15.0", "0.16.0"));
        assertTrue(Schedule.showNotice("0.16.0", "0.15.0"));
        assertTrue(Schedule.showNotice("0.15.1", "0.15.0"));
        assertFalse(Schedule.showNotice(null, null));
        assertFalse(Schedule.showNotice("dev", null));
        assertTrue(Schedule.showNotice("0.15.0", "garbage"));
    }
}
