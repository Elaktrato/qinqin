package qinqin.shell;

import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * Which voice the engine has for a study language, remembered per language (#594): asking the engine walks up to three
 * candidate locales (SpeechLangs.candidates), and every isAvailable, speak and synthesize call needs the answer. A
 * language without a voice is remembered too. The plugin forgets everything when its engine starts and whenever the
 * app comes back to the foreground (a voice may have been installed or removed in the system settings meanwhile).
 * Thread-safe; pure Java, so it is tested without Android.
 */
final class VoiceCache {
    /** Whether the engine can speak one candidate tag (TextToSpeech.isLanguageAvailable, on the plugin's thread). */
    interface Probe {
        boolean available(String tag);
    }

    /** Remembered "no voice": a map value cannot be null. */
    private static final String NONE = "";

    private final Map<String, String> known = new HashMap<>();

    /** The key of a language: what SpeechLangs.candidates reads from it, case and '_' aside. */
    static String key(String lang) {
        return lang == null ? "" : lang.trim().replace('_', '-').toLowerCase(Locale.ROOT);
    }

    /** The first candidate tag the engine can speak for `lang`, or null; the engine is asked once per language. */
    synchronized String pick(String lang, Probe probe) {
        String k = key(lang);
        String have = known.get(k);
        if (have != null) return have.equals(NONE) ? null : have;
        String found = null;
        for (String tag : SpeechLangs.candidates(lang)) {
            if (probe.available(tag)) {
                found = tag;
                break;
            }
        }
        known.put(k, found == null ? NONE : found);
        return found;
    }

    /** Forgets every answer: the next pick asks the engine again. */
    synchronized void clear() {
        known.clear();
    }

    synchronized int size() {
        return known.size();
    }
}
