package qinqin.shell.update;

import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;

/**
 * GitHub's answer to GET /repos/Elaktrato/qinqin/releases/latest, read as untrusted input (#731). A release is an
 * update when it is no draft and no pre-release, its tag is exactly `v<version>` (a semantic version without a
 * pre-release part) newer than the installed version, and it has exactly one `qinqin-<version>.apk` and one
 * `qinqin-<version>.apk.sha256`, uploaded, at the project's release download address for that tag, within the sizes
 * below (docs/contracts/version/README.md, "Android release assets").
 */
final class Release {
    /** The most of the answer that is read (GitHub's notes may be long; one release is far below this). */
    static final int MAX_BODY = 1024 * 1024;
    /** Release notes are kept up to this many UTF-8 bytes, as the server's release check keeps them. */
    static final int MAX_NOTES = 16 * 1024;
    static final long MAX_APK = 100L * 1024 * 1024;
    static final long MAX_SHA = 1024;
    static final int MAX_ASSETS = 100;

    enum Kind { UPDATE, NONE, INVALID }

    /** A release this app can update to. */
    static final class Update {
        final String version;
        final String tag;
        final String notes;
        final String page;
        final String apkName;
        final String apkUrl;
        final long apkSize;
        final String shaUrl;
        final long shaSize;

        Update(String version, String tag, String notes, String page, String apkName, String apkUrl, long apkSize, String shaUrl, long shaSize) {
            this.version = version;
            this.tag = tag;
            this.notes = notes;
            this.page = page;
            this.apkName = apkName;
            this.apkUrl = apkUrl;
            this.apkSize = apkSize;
            this.shaUrl = shaUrl;
            this.shaSize = shaSize;
        }
    }

    /** UPDATE with its update, NONE (not newer, or the installed version cannot be compared), or INVALID with why. */
    static final class Result {
        final Kind kind;
        final Update update;
        final String problem;

        private Result(Kind kind, Update update, String problem) {
            this.kind = kind;
            this.update = update;
            this.problem = problem;
        }
    }

    private Release() {}

    private static Result invalid(String problem) {
        return new Result(Kind.INVALID, null, problem);
    }

    @SuppressWarnings("unchecked")
    static Result parse(String body, String installed, Feed feed) {
        if (body == null) return invalid("notJson");
        if (body.length() > MAX_BODY) return invalid("tooLarge");
        Object root;
        try {
            root = Json.parse(body);
        } catch (Json.Error e) {
            return invalid("notJson");
        }
        if (!(root instanceof Map)) return invalid("shape");
        Map<String, Object> r = (Map<String, Object>) root;
        if (Boolean.TRUE.equals(r.get("draft"))) return invalid("draft");
        if (Boolean.TRUE.equals(r.get("prerelease"))) return invalid("prerelease");
        Object tagValue = r.get("tag_name");
        String tag = tagValue instanceof String ? (String) tagValue : null;
        SemVer v = SemVer.parse(tag);
        if (v == null) return invalid("tag");
        if (v.prerelease()) return invalid("prerelease");
        String version = v.toString();
        if (!tag.equals("v" + version)) return invalid("tag");

        SemVer mine = SemVer.parse(installed);
        if (mine == null || mine.compareTo(v) >= 0) return new Result(Kind.NONE, null, null);

        Object assetsValue = r.get("assets");
        if (!(assetsValue instanceof List)) return invalid("shape");
        List<Object> assets = (List<Object>) assetsValue;
        if (assets.size() > MAX_ASSETS) return invalid("tooManyAssets");
        String apkName = "qinqin-" + version + ".apk";
        String shaName = apkName + ".sha256";
        Map<String, Object> apk = null;
        Map<String, Object> sha = null;
        for (Object a : assets) {
            if (!(a instanceof Map)) return invalid("shape");
            Map<String, Object> m = (Map<String, Object>) a;
            Object name = m.get("name");
            boolean isApk = apkName.equals(name);
            boolean isSha = shaName.equals(name);
            if (!isApk && !isSha) continue;
            if ((isApk && apk != null) || (isSha && sha != null)) return invalid("duplicateAsset");
            if (!"uploaded".equals(m.get("state"))) continue;
            if (isApk) apk = m;
            else sha = m;
        }
        if (apk == null) return invalid("noApk");
        if (sha == null) return invalid("noSha");
        String apkUrl = feed.assetUrl(tag, apkName);
        String shaUrl = feed.assetUrl(tag, shaName);
        if (!apkUrl.equals(apk.get("browser_download_url")) || !shaUrl.equals(sha.get("browser_download_url"))) {
            return invalid("assetUrl");
        }
        long apkSize = size(apk.get("size"), MAX_APK);
        if (apkSize < 0) return invalid("apkSize");
        long shaSize = size(sha.get("size"), MAX_SHA);
        if (shaSize < 0) return invalid("shaSize");

        Object notesValue = r.get("body");
        String notes = capNotes(notesValue instanceof String ? (String) notesValue : "");
        Object pageValue = r.get("html_url");
        String page = pageValue instanceof String && feed.pageAllowed((String) pageValue) ? (String) pageValue : feed.pageFor(tag);
        return new Result(Kind.UPDATE, new Update(version, tag, notes, page, apkName, apkUrl, apkSize, shaUrl, shaSize), null);
    }

    /** A whole number of bytes from 1 to max, else -1. */
    private static long size(Object value, long max) {
        if (!(value instanceof Long)) return -1;
        long n = (Long) value;
        return n >= 1 && n <= max ? n : -1;
    }

    /** The notes cut to MAX_NOTES UTF-8 bytes at a character boundary, ending in an ellipsis (the server's capNotes). */
    static String capNotes(String s) {
        byte[] b = s.getBytes(StandardCharsets.UTF_8);
        if (b.length <= MAX_NOTES) return s;
        String ell = "…";
        int budget = MAX_NOTES - ell.getBytes(StandardCharsets.UTF_8).length;
        StringBuilder out = new StringBuilder();
        int used = 0;
        for (int i = 0; i < s.length(); ) {
            int cp = s.codePointAt(i);
            int n = new String(Character.toChars(cp)).getBytes(StandardCharsets.UTF_8).length;
            if (used + n > budget) break;
            out.appendCodePoint(cp);
            used += n;
            i += Character.charCount(cp);
        }
        return out.append(ell).toString();
    }
}
