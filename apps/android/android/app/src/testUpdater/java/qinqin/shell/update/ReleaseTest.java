package qinqin.shell.update;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.nio.charset.StandardCharsets;
import org.junit.Test;

/**
 * #731: GitHub's answer to GET /repos/Elaktrato/qinqin/releases/latest, read as untrusted input. The fixtures
 * (src/testUpdater/resources/update/) are GitHub's shape with one thing wrong each.
 */
public class ReleaseTest {
    private static final String INSTALLED = "0.14.0";
    private static final Feed GITHUB = Feed.github();

    private static Release.Result read(String fixture) throws Exception {
        return Release.parse(Fixtures.resource(fixture), INSTALLED, GITHUB);
    }

    private static void refused(String fixture, String problem) throws Exception {
        Release.Result r = read(fixture);
        assertEquals(fixture, Release.Kind.INVALID, r.kind);
        assertEquals(fixture, problem, r.problem);
        assertNull(fixture, r.update);
    }

    @Test
    public void readsANewerRelease() throws Exception {
        Release.Result r = read("latest.json");
        assertEquals(Release.Kind.UPDATE, r.kind);
        Release.Update u = r.update;
        assertEquals("0.15.0", u.version);
        assertEquals("v0.15.0", u.tag);
        assertEquals("https://github.com/Elaktrato/qinqin/releases/download/v0.15.0/qinqin-0.15.0.apk", u.apkUrl);
        assertEquals("https://github.com/Elaktrato/qinqin/releases/download/v0.15.0/qinqin-0.15.0.apk.sha256", u.shaUrl);
        assertEquals(9123456L, u.apkSize);
        assertEquals(84L, u.shaSize);
        assertEquals("https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0", u.page);
        assertTrue(u.notes.startsWith("## Changed"));
    }

    @Test
    public void theSameOrAnOlderVersionIsNoUpdate() throws Exception {
        assertEquals(Release.Kind.NONE, read("same-version.json").kind);
        assertEquals(Release.Kind.NONE, read("older.json").kind);
        // An installed version that is no semantic version (a local build) never gets an offer.
        assertEquals(Release.Kind.NONE, Release.parse(Fixtures.resource("latest.json"), "dev", GITHUB).kind);
    }

    @Test
    public void refusesPreReleasesDraftsAndOddTags() throws Exception {
        refused("prerelease-flag.json", "prerelease");
        refused("prerelease-tag.json", "prerelease");
        refused("draft.json", "draft");
        refused("bad-tag.json", "tag");
        refused("tag-without-v.json", "tag");
    }

    @Test
    public void needsBothAssets() throws Exception {
        refused("no-apk.json", "noApk");
        refused("no-assets.json", "noApk");
        refused("apk-not-uploaded.json", "noApk");
        refused("no-sha.json", "noSha");
        refused("apk-twice.json", "duplicateAsset");
        refused("too-many-assets.json", "tooManyAssets");
    }

    @Test
    public void takesAssetsOnlyFromTheProjectsReleaseDownloads() throws Exception {
        for (String f : new String[] {"apk-wrong-host.json", "sha-wrong-host.json", "apk-wrong-repo.json", "apk-http.json",
            "apk-port.json", "apk-query.json", "apk-userinfo.json", "apk-other-tag.json"}) {
            refused(f, "assetUrl");
        }
    }

    @Test
    public void limitsTheSizes() throws Exception {
        refused("apk-too-large.json", "apkSize");
        refused("apk-empty.json", "apkSize");
        refused("apk-size-text.json", "apkSize");
        refused("sha-too-large.json", "shaSize");
        StringBuilder big = new StringBuilder("{\"body\":\"");
        while (big.length() <= Release.MAX_BODY) big.append("x");
        big.append("\"}");
        Release.Result r = Release.parse(big.toString(), INSTALLED, GITHUB);
        assertEquals(Release.Kind.INVALID, r.kind);
        assertEquals("tooLarge", r.problem);
    }

    @Test
    public void refusesWhatIsNotAReleaseObject() throws Exception {
        refused("not-json.json", "notJson");
        refused("array.json", "shape");
        refused("assets-not-a-list.json", "shape");
        Release.Result r = Release.parse(null, INSTALLED, GITHUB);
        assertEquals("notJson", r.problem);
    }

    @Test
    public void notesArePlainTextAndCapped() throws Exception {
        assertEquals("", read("no-notes.json").update.notes);
        String notes = read("long-notes.json").update.notes;
        assertTrue(notes.getBytes(StandardCharsets.UTF_8).length <= Release.MAX_NOTES);
        assertTrue(notes.endsWith("…"));
        assertTrue(notes.startsWith("üü"));
    }

    @Test
    public void theReleasePageIsAlwaysOnTheProjectsReleases() throws Exception {
        assertEquals("https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0", read("page-elsewhere.json").update.page);
    }

    @Test
    public void aTestFeedTakesItsOwnOriginOnly() throws Exception {
        Feed test = Feed.test("http://localhost:8790");
        assertEquals("http://localhost:8790/repos/Elaktrato/qinqin/releases/latest", test.latestUrl());
        String body = Fixtures.resource("latest.json").replace("https://github.com/", "http://localhost:8790/");
        Release.Result r = Release.parse(body, INSTALLED, test);
        assertEquals(Release.Kind.UPDATE, r.kind);
        assertEquals("http://localhost:8790/Elaktrato/qinqin/releases/download/v0.15.0/qinqin-0.15.0.apk", r.update.apkUrl);
        // GitHub's own addresses are not the test feed's.
        assertEquals("assetUrl", Release.parse(Fixtures.resource("latest.json"), INSTALLED, test).problem);
        for (String bad : new String[] {"", "localhost:8790", "http://localhost:8790/", "http://localhost:8790/x", "ftp://localhost", "http://a@b:1"}) {
            try {
                Feed.test(bad);
                fail("took the test feed " + bad);
            } catch (IllegalArgumentException expected) {
                // not an origin
            }
        }
    }

    @Test
    public void theProductionFeedIsGitHubs() {
        assertEquals("https://api.github.com/repos/Elaktrato/qinqin/releases/latest", GITHUB.latestUrl());
    }
}
