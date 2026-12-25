package qinqin.shell;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Pure rules of the device voice: which locales to try for a study language, the limits on what is spoken, and on
 * what is spoken into a file (#519).
 */
final class SpeechLangs {
    /** Android's TextToSpeech refuses more than getMaxSpeechInputLength() (4000); stay well below. */
    static final int MAX_TEXT = 3000;

    private SpeechLangs() {}

    /**
     * The BCP 47 tags to try, best first. "zh" tries mainland, Taiwan, Hong Kong; a region the caller named
     * comes first. "ja" is ja-JP. "pt" tries Portugal, then Brazil, then any Portuguese voice (#735: European
     * Portuguese is taught; a Brazilian voice speaks only when there is no voice of Portugal, and the web app says
     * so from the tag the check answers). "es" tries Spain, then the United States and Mexico, then any Spanish voice
     * (#207: the Spanish of Spain is taught, the same way); "ms" tries Malaysia, then any Malay voice (#210); "en" tries the United Kingdom, then the United States, then any
     * English voice (British English is taught; an American voice is fine where there is no British one); "it" tries
     * Italy, then any Italian voice (Standard Italian is taught; a Swiss Italian voice speaks it too); "fr" tries
     * France, then any French voice (the French of France is taught; a Canadian voice is fine where there is none). Anything
     * that is not a language tag has no candidates.
     */
    static String[] candidates(String lang) {
        if (lang == null) return new String[0];
        String norm = lang.trim().replace('_', '-');
        if (!norm.matches("[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*")) return new String[0];
        String[] parts = norm.split("-");
        String code = parts[0].toLowerCase(Locale.ROOT);
        String region = null;
        for (int i = 1; i < parts.length; i++) {
            String p = parts[i];
            if (p.matches("[A-Za-z]{2}") || p.matches("[0-9]{3}")) {
                region = p.toUpperCase(Locale.ROOT);
                break;
            }
        }
        List<String> out = new ArrayList<>();
        if (code.equals("zh")) {
            if (region != null) out.add("zh-" + region);
            for (String r : new String[] {"CN", "TW", "HK"}) {
                if (!out.contains("zh-" + r)) out.add("zh-" + r);
            }
        } else if (code.equals("ja")) {
            out.add("ja-JP");
        } else if (code.equals("en")) {
            if (region != null) out.add("en-" + region);
            for (String r : new String[] {"GB", "US"}) {
                if (!out.contains("en-" + r)) out.add("en-" + r);
            }
            out.add("en");
        } else if (code.equals("it")) {
            if (region != null) out.add("it-" + region);
            if (!out.contains("it-IT")) out.add("it-IT");
            out.add("it");
        } else if (code.equals("fr")) {
            if (region != null) out.add("fr-" + region);
            if (!out.contains("fr-FR")) out.add("fr-FR");
            out.add("fr");
        } else if (code.equals("ms")) {
            if (region != null) out.add("ms-" + region);
            if (!out.contains("ms-MY")) out.add("ms-MY");
            out.add("ms");
        } else if (code.equals("pt")) {
            if (region != null) out.add("pt-" + region);
            for (String r : new String[] {"PT", "BR"}) {
                if (!out.contains("pt-" + r)) out.add("pt-" + r);
            }
            out.add("pt");
        } else if (code.equals("es")) {
            if (region != null) out.add("es-" + region);
            for (String r : new String[] {"ES", "US", "MX"}) {
                if (!out.contains("es-" + r)) out.add("es-" + r);
            }
            out.add("es");
        } else {
            out.add(region != null ? code + "-" + region : code);
        }
        return out.toArray(new String[0]);
    }

    /**
     * Whether a candidate tag counts only with a voice of its own country (#735): an engine answers LANG_AVAILABLE for
     * pt-PT when it has only a Brazilian voice, which would then speak as if it were Portugal's; the same for es-ES
     * with only a Latin American voice (#207).
     */
    static boolean needsCountry(String tag) {
        return "pt-PT".equals(tag) || "es-ES".equals(tag);
    }

    /** The speech rate: 1.0 when absent, otherwise kept within 0.5 to 2.0. */
    static float rate(Double wanted) {
        if (wanted == null || wanted.isNaN()) return 1.0f;
        return (float) Math.max(0.5, Math.min(2.0, wanted));
    }

    static String text(String text) {
        if (text == null) return "";
        return text.length() > MAX_TEXT ? text.substring(0, MAX_TEXT) : text;
    }

    // Speech into a file (#519): the model's sound wave in Say it. A word or a sentence, kept on the device.

    /** The longest text spoken into a file, in code points (a word or a sentence; the web layer's SYNTH_MAX_TEXT). */
    static final int MAX_SYNTH_TEXT = 300;
    /** The largest file read back (about 40 s of 16-bit mono at 24 kHz; Say it analyses 20 s at most). */
    static final long MAX_AUDIO_BYTES = 2L * 1024 * 1024;
    /** A WAV header alone is 44 bytes: a file no larger holds no sound. */
    static final long WAV_HEADER_BYTES = 44;
    /** How long an engine may take before the call gives up and the file is deleted. */
    static final long SYNTH_TIMEOUT_MS = 15_000;
    /** The folder in the app's cache directory where the files live until they are read. */
    static final String SYNTH_DIR = "speech";
    static final String SYNTH_MIME = "audio/wav";

    /**
     * The text to speak into a file, trimmed; null when there is nothing to say or it is longer than MAX_SYNTH_TEXT
     * (never cut: a cut model would not be the word's).
     */
    static String synthText(String text) {
        if (text == null) return null;
        String t = text.trim();
        if (t.isEmpty() || t.codePointCount(0, t.length()) > MAX_SYNTH_TEXT) return null;
        return t;
    }

    /** Whether a finished file is read back: some sound beyond the header, within MAX_AUDIO_BYTES. */
    static boolean audioFits(long bytes) {
        return bytes > WAV_HEADER_BYTES && bytes <= MAX_AUDIO_BYTES;
    }

    /** The file's name for an utterance id: letters and digits only, so it never leaves SYNTH_DIR. */
    static String synthFileName(String id) {
        String safe = id == null ? "" : id.replaceAll("[^A-Za-z0-9]", "");
        return "say-" + (safe.isEmpty() ? "x" : safe) + ".wav";
    }

    /** Whether a file in SYNTH_DIR is one of ours (left behind when the app was stopped mid-call: deleted). */
    static boolean isSynthFile(String name) {
        return name != null && name.matches("say-[A-Za-z0-9]+\\.wav");
    }
}
