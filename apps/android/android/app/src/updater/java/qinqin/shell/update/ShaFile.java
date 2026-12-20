package qinqin.shell.update;

import java.security.MessageDigest;
import java.util.Locale;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The release's `qinqin-<version>.apk.sha256` (#731): `sha256sum` format, one line of 64 hex digits, then optionally two
 * spaces (or a space and `*`) and the APK's file name, which must be the release's. Anything else is refused.
 */
final class ShaFile {
    private static final Pattern LINE = Pattern.compile("^([0-9a-fA-F]{64})(?:(?:  | \\*)(\\S+))?$");

    private ShaFile() {}

    /** The hash in lower case, or null. */
    static String parse(String text, String apkName) {
        if (text == null) return null;
        String found = null;
        for (String raw : text.split("\n", -1)) {
            String line = raw.endsWith("\r") ? raw.substring(0, raw.length() - 1) : raw;
            if (line.isEmpty()) continue;
            if (found != null) return null;
            Matcher m = LINE.matcher(line);
            if (!m.matches()) return null;
            if (m.group(2) != null && !m.group(2).equals(apkName)) return null;
            found = m.group(1).toLowerCase(Locale.ROOT);
        }
        return found;
    }

    /** Constant-time comparison of two hex hashes; false when either is missing. */
    static boolean matches(String expected, String actual) {
        if (expected == null || actual == null) return false;
        return MessageDigest.isEqual(expected.toLowerCase(Locale.ROOT).getBytes(), actual.toLowerCase(Locale.ROOT).getBytes());
    }
}
