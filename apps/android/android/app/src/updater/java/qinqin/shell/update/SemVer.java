package qinqin.shell.update;

import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * A semantic version 2.0 without its build metadata, compared exactly as the server's release check does
 * (server/internal/update/semver.go, #154): "1.2.3", "v1.2.3", "1.2.3-rc.1" and "1.2.3+build" are read, numbers have no
 * leading zeros, a release is above its pre-releases. Plain Java (#731): the unit tests run on the JVM.
 */
final class SemVer implements Comparable<SemVer> {
    private final BigInteger[] core;
    private final List<String> pre;

    private SemVer(BigInteger[] core, List<String> pre) {
        this.core = core;
        this.pre = pre;
    }

    /** The version, or null when `s` is not one. */
    static SemVer parse(String s) {
        if (s == null) return null;
        if (s.startsWith("v")) s = s.substring(1);
        int plus = s.indexOf('+');
        if (plus >= 0) {
            if (!validIdentifiers(s.substring(plus + 1), false)) return null;
            s = s.substring(0, plus);
        }
        String coreText = s;
        String preText = null;
        int dash = s.indexOf('-');
        if (dash >= 0) {
            coreText = s.substring(0, dash);
            preText = s.substring(dash + 1);
        }
        String[] parts = coreText.split("\\.", -1);
        if (parts.length != 3) return null;
        BigInteger[] n = new BigInteger[3];
        for (int i = 0; i < 3; i++) {
            n[i] = number(parts[i]);
            if (n[i] == null) return null;
        }
        List<String> pre = Collections.emptyList();
        if (preText != null) {
            if (!validIdentifiers(preText, true)) return null;
            pre = new ArrayList<>();
            Collections.addAll(pre, preText.split("\\.", -1));
        }
        return new SemVer(n, pre);
    }

    /** How `installed` stands against `latest`: "available", "current", "ahead" or "unknown" (update-check.json). */
    static String relation(String installed, String latest) {
        SemVer a = parse(installed);
        SemVer b = parse(latest);
        if (a == null || b == null) return "unknown";
        int c = a.compareTo(b);
        return c < 0 ? "available" : c > 0 ? "ahead" : "current";
    }

    boolean prerelease() {
        return !pre.isEmpty();
    }

    @Override
    public String toString() {
        StringBuilder s = new StringBuilder().append(core[0]).append('.').append(core[1]).append('.').append(core[2]);
        if (!pre.isEmpty()) {
            s.append('-');
            for (int i = 0; i < pre.size(); i++) {
                if (i > 0) s.append('.');
                s.append(pre.get(i));
            }
        }
        return s.toString();
    }

    @Override
    public int compareTo(SemVer o) {
        for (int i = 0; i < 3; i++) {
            int c = core[i].compareTo(o.core[i]);
            if (c != 0) return c;
        }
        if (pre.isEmpty() && o.pre.isEmpty()) return 0;
        if (pre.isEmpty()) return 1;
        if (o.pre.isEmpty()) return -1;
        for (int i = 0; i < pre.size() && i < o.pre.size(); i++) {
            int c = comparePre(pre.get(i), o.pre.get(i));
            if (c != 0) return c;
        }
        return Integer.compare(pre.size(), o.pre.size());
    }

    @Override
    public boolean equals(Object o) {
        return o instanceof SemVer && compareTo((SemVer) o) == 0;
    }

    @Override
    public int hashCode() {
        return toString().hashCode();
    }

    /** A numeric identifier without leading zeros that fits a uint64, or null. */
    private static BigInteger number(String s) {
        if (s.isEmpty() || (s.length() > 1 && s.charAt(0) == '0')) return null;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') return null;
        }
        BigInteger n = new BigInteger(s);
        // The server reads a uint64: a larger number is no number there either.
        return n.bitLength() > 64 ? null : n;
    }

    /** A dot-separated list of [0-9A-Za-z-] identifiers; in a pre-release a numeric one has no leading zero. */
    private static boolean validIdentifiers(String s, boolean pre) {
        if (s.isEmpty()) return false;
        for (String id : s.split("\\.", -1)) {
            if (id.isEmpty()) return false;
            boolean numeric = true;
            for (int i = 0; i < id.length(); i++) {
                char c = id.charAt(i);
                if (c >= '0' && c <= '9') continue;
                if ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-') {
                    numeric = false;
                    continue;
                }
                return false;
            }
            if (pre && numeric && id.length() > 1 && id.charAt(0) == '0') return false;
        }
        return true;
    }

    /** Numbers numerically and below text, text in ASCII order. */
    private static int comparePre(String a, String b) {
        BigInteger an = number(a);
        BigInteger bn = number(b);
        if (an != null && bn != null) return an.compareTo(bn);
        if (an != null) return -1;
        if (bn != null) return 1;
        return a.compareTo(b);
    }
}
