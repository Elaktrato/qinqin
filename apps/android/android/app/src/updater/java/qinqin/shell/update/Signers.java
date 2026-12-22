package qinqin.shell.update;

import java.util.HashSet;
import java.util.Locale;
import java.util.Set;

/**
 * The signing certificates (#731), as SHA-256 fingerprints in lower-case hex. A downloaded APK is offered only when its
 * certificates are exactly the installed app's, and those are the project's release certificate pinned in
 * apps/android/release-fingerprint.txt (built in). Android would refuse another key's update anyway; checking first
 * means a wrong file is never offered at all. The emulator's test build has no pin: the installed (debug) certificate
 * is the reference.
 */
final class Signers {
    enum Verdict { OK, NO_CERTIFICATES, DIFFERENT, NOT_PROJECT_KEY }

    private Signers() {}

    /** `ab:CD:…` or `abcd…` as 64 lower-case hex digits, or null. */
    static String normalize(String s) {
        if (s == null) return null;
        String h = s.replace(":", "").trim().toLowerCase(Locale.ROOT);
        if (h.length() != 64) return null;
        for (int i = 0; i < h.length(); i++) {
            char c = h.charAt(i);
            if (!((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'))) return null;
        }
        return h;
    }

    private static Set<String> normalized(Set<String> in) {
        Set<String> out = new HashSet<>();
        if (in == null) return out;
        for (String s : in) {
            String n = normalize(s);
            if (n == null) return new HashSet<>();
            out.add(n);
        }
        return out;
    }

    /** The one fingerprint of release-fingerprint.txt (`#` lines are comments), or null for none or more than one. */
    static String pinFromFile(String text) {
        if (text == null) return null;
        String pin = null;
        for (String line : text.split("\n")) {
            String t = line.trim();
            if (t.isEmpty() || t.startsWith("#")) continue;
            if (pin != null) return null;
            pin = normalize(t);
            if (pin == null) return null;
        }
        return pin;
    }

    /** Whether this installed app takes updates from the project's releases: signed with the pinned key alone. */
    static boolean active(Set<String> installed, String pin) {
        String p = normalize(pin);
        Set<String> mine = normalized(installed);
        return p != null && mine.size() == 1 && mine.contains(p);
    }

    /** May the APK signed with `candidate` be offered to the app signed with `installed`? `pin` null: the test build. */
    static Verdict verdict(Set<String> installed, Set<String> candidate, String pin) {
        Set<String> mine = normalized(installed);
        if (pin != null && !active(installed, pin)) return Verdict.NOT_PROJECT_KEY;
        Set<String> theirs = normalized(candidate);
        if (theirs.isEmpty()) return Verdict.NO_CERTIFICATES;
        return !mine.isEmpty() && mine.equals(theirs) ? Verdict.OK : Verdict.DIFFERENT;
    }
}
