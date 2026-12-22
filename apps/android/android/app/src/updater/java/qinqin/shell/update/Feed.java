package qinqin.shell.update;

import java.net.URL;
import java.util.Locale;
import java.util.regex.Pattern;

/**
 * Where the updater asks and downloads from (#731). In the app: GitHub's API for the latest release of the project, the
 * project's release downloads on github.com, and GitHub's release-asset hosts those redirect to. In the emulator's test
 * build only (a debuggable build made with -PqinqinUpdateTestFeed): one origin of the suite's fake release server for
 * all three, and nothing else.
 */
final class Feed {
    static final String REPO = "Elaktrato/qinqin";
    private static final String GITHUB = "https://github.com";
    private static final String DOWNLOADS = "/" + REPO + "/releases/download/";
    private static final String PAGES = GITHUB + "/" + REPO + "/releases/";
    /** GitHub's hosts for release assets: github.com's download address redirects to one of them. */
    private static final String[] ASSET_HOSTS = {"objects.githubusercontent.com", "release-assets.githubusercontent.com"};
    private static final Pattern ORIGIN = Pattern.compile("^(https?)://([a-z0-9.-]+)(:[0-9]{1,5})?$");

    private final String api;
    private final String downloads;
    /** The test feed's origin; null for GitHub. */
    private final URL test;

    private Feed(String api, String downloads, URL test) {
        this.api = api;
        this.downloads = downloads;
        this.test = test;
    }

    static Feed github() {
        return new Feed("https://api.github.com", GITHUB, null);
    }

    /** The emulator suite's fake release server at `origin` (scheme, host and port, nothing else). */
    static Feed test(String origin) {
        if (origin == null || !ORIGIN.matcher(origin).matches()) throw new IllegalArgumentException("not an origin");
        try {
            return new Feed(origin, origin, new URL(origin + "/"));
        } catch (java.net.MalformedURLException e) {
            throw new IllegalArgumentException("not an origin", e);
        }
    }

    boolean isTest() {
        return test != null;
    }

    /** The one request of the check: the latest release, which GitHub never names a pre-release or a draft. */
    String latestUrl() {
        return api + "/repos/" + REPO + "/releases/latest";
    }

    /** The only address an asset of the release `tag` may have. */
    String assetUrl(String tag, String name) {
        return downloads + DOWNLOADS + tag + "/" + name;
    }

    /** The release's page on GitHub. */
    String pageFor(String tag) {
        return PAGES + "tag/" + tag;
    }

    /** A release page link from the answer, used only when it is on the project's releases. */
    boolean pageAllowed(String url) {
        if (url == null || !url.startsWith(PAGES)) return false;
        for (int i = 0; i < url.length(); i++) {
            char c = url.charAt(i);
            if (c <= ' ' || c == '"' || c == '<' || c == '>' || c == '\\' || c >= 127) return false;
        }
        return true;
    }

    /** Whether a download (the asset's address, or a redirect on the way) may go to `url`. */
    boolean downloadAllowed(URL url) {
        if (url.getUserInfo() != null) return false;
        String host = url.getHost().toLowerCase(Locale.ROOT);
        if (test != null) {
            return url.getProtocol().equals(test.getProtocol()) && host.equals(test.getHost()) && port(url) == port(test);
        }
        if (!"https".equals(url.getProtocol()) || port(url) != 443) return false;
        if (host.equals("github.com")) return url.getPath().startsWith(DOWNLOADS);
        for (String h : ASSET_HOSTS) {
            if (host.equals(h)) return true;
        }
        return false;
    }

    private static int port(URL u) {
        return u.getPort() == -1 ? u.getDefaultPort() : u.getPort();
    }
}
