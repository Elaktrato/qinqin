package qinqin.shell;

import android.content.Intent;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.speech.tts.TextToSpeech;
import android.util.Base64;
import android.speech.tts.UtteranceProgressListener;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.io.File;
import java.io.IOException;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.RejectedExecutionException;

/**
 * The "device voice": Android's own TextToSpeech engine (the WebView's speechSynthesis is unreliable). No
 * dependency; whichever engine the person installed answers. The web app asks per language whether a voice
 * exists (zh-CN, zh-TW, ja-JP ...) and speaks with that language's voice at a rate. It can also speak a word into a
 * WAV file in the app's cache directory and hand it back as base64 (#519: the model's sound wave in Say it); the file
 * is deleted as soon as it is read, nothing leaves the device.
 *
 * Threads (#594): the engine is started on the main thread (its callback lands there), and everything that talks to
 * it afterwards (the language check, speak, synthesize, stop) runs in order on the plugin's own worker thread, so the
 * up to three isLanguageAvailable calls of a check never block the UI. The check's answer is remembered per language
 * (VoiceCache) and forgotten when the engine starts and whenever the app comes back to the foreground (a voice may have
 * been installed in the system's voice settings meanwhile).
 */
@CapacitorPlugin(name = "QinqinSpeech")
public class SpeechPlugin extends Plugin {
    private TextToSpeech tts;
    private boolean ready;
    private boolean failed;
    private final List<Runnable> waiting = new ArrayList<>();
    /** The speak() calls still talking, by utterance id; resolved when the speech ends or is interrupted. */
    private final Map<String, PluginCall> speaking = new ConcurrentHashMap<>();
    /** The synthesize() calls waiting for their file, by utterance id. */
    private final Map<String, Synthesis> synthesizing = new ConcurrentHashMap<>();
    private final Handler main = new Handler(Looper.getMainLooper());
    /** The one thread that talks to the engine once it is up. */
    private final ExecutorService worker = Executors.newSingleThreadExecutor(r -> new Thread(r, "qinqin-speech"));
    /** Which voice the engine has per language (#594). */
    private final VoiceCache voices = new VoiceCache();
    private boolean swept;
    private int counter;

    /** A synthesize() call and the file its speech goes into. */
    private static final class Synthesis {
        final PluginCall call;
        final File file;

        Synthesis(PluginCall call, File file) {
            this.call = call;
            this.file = file;
        }
    }

    @Override
    public void load() {
        // Lazily: starting an engine costs time and memory that most sessions never need.
    }

    /**
     * Runs `then` once the engine is up (or failed: the callback gets null), on the worker thread. The calls reach the
     * worker in the order they were made.
     */
    private void withEngine(java.util.function.Consumer<TextToSpeech> then) {
        getActivity().runOnUiThread(() -> {
            if (ready) {
                onWorker(then, tts);
                return;
            }
            if (failed) {
                onWorker(then, null);
                return;
            }
            waiting.add(() -> onWorker(then, ready ? tts : null));
            if (tts != null) return;
            voices.clear();
            tts = new TextToSpeech(getContext().getApplicationContext(), status -> getActivity().runOnUiThread(() -> {
                ready = status == TextToSpeech.SUCCESS;
                failed = !ready;
                if (ready) tts.setOnUtteranceProgressListener(listener);
                List<Runnable> run = new ArrayList<>(waiting);
                waiting.clear();
                for (Runnable r : run) r.run();
            }));
        });
    }

    /** Hands the engine to `then` on the worker; after handleOnDestroy (worker shut down) it runs right here. */
    private void onWorker(java.util.function.Consumer<TextToSpeech> then, TextToSpeech engine) {
        try {
            worker.execute(() -> then.accept(engine));
        } catch (RejectedExecutionException closed) {
            then.accept(engine);
        }
    }

    /** The first candidate locale the engine can speak, or null; the engine is asked once per language. Worker thread. */
    private Locale pick(TextToSpeech engine, String lang) {
        String tag = voices.pick(lang, t -> {
            int r = engine.isLanguageAvailable(Locale.forLanguageTag(t));
            boolean country = r == TextToSpeech.LANG_COUNTRY_AVAILABLE || r == TextToSpeech.LANG_COUNTRY_VAR_AVAILABLE;
            return country || (r == TextToSpeech.LANG_AVAILABLE && !SpeechLangs.needsCountry(t));
        });
        return tag == null ? null : Locale.forLanguageTag(tag);
    }

    /** `{lang}` -> `{available, tag, engine}`: whether a voice for the language is installed. */
    @PluginMethod
    public void isAvailable(PluginCall call) {
        String lang = call.getString("lang", "");
        withEngine(engine -> {
            JSObject r = new JSObject();
            if (engine == null) {
                r.put("available", false);
                r.put("engine", false);
            } else {
                Locale l = pick(engine, lang);
                r.put("available", l != null);
                r.put("engine", true);
                if (l != null) r.put("tag", l.toLanguageTag());
            }
            call.resolve(r);
        });
    }

    /** `{text, lang, rate?}`: speaks; resolves `{spoken}` when the speech ends (false: no voice, or interrupted). */
    @PluginMethod
    public void speak(PluginCall call) {
        String text = SpeechLangs.text(call.getString("text", ""));
        String lang = call.getString("lang", "");
        Object wanted = call.getData().opt("rate");
        float rate = SpeechLangs.rate(wanted instanceof Number ? ((Number) wanted).doubleValue() : null);
        if (text.isEmpty()) {
            call.reject("nothing to say");
            return;
        }
        withEngine(engine -> {
            Locale l = engine == null ? null : pick(engine, lang);
            if (l == null) {
                call.reject("no voice");
                return;
            }
            // A newer speech replaces the older one: stop() makes the old call resolve through onStop.
            engine.stop();
            engine.setLanguage(l);
            engine.setSpeechRate(rate);
            String id = "q" + (++counter);
            speaking.put(id, call);
            if (engine.speak(text, TextToSpeech.QUEUE_FLUSH, null, id) != TextToSpeech.SUCCESS) {
                speaking.remove(id);
                call.reject("speak failed");
            }
        });
    }

    /**
     * `{text, lang, rate?}` -> `{audio, mime}`: speaks the text into a WAV file in the cache directory and resolves
     * with its bytes as base64 once the engine is done; the file is deleted right after. Rejects when there is no
     * voice, the text is empty or too long, the engine fails, the speech is stopped (a newer speak()), the file is
     * empty or too large, or the engine takes longer than SYNTH_TIMEOUT_MS.
     */
    @PluginMethod
    public void synthesize(PluginCall call) {
        String text = SpeechLangs.synthText(call.getString("text", ""));
        String lang = call.getString("lang", "");
        Object wanted = call.getData().opt("rate");
        float rate = SpeechLangs.rate(wanted instanceof Number ? ((Number) wanted).doubleValue() : null);
        if (text == null) {
            call.reject("nothing to synthesize");
            return;
        }
        withEngine(engine -> {
            Locale l = engine == null ? null : pick(engine, lang);
            if (l == null) {
                call.reject("no voice");
                return;
            }
            File dir = new File(getContext().getCacheDir(), SpeechLangs.SYNTH_DIR);
            if (!dir.isDirectory() && !dir.mkdirs()) {
                call.reject("no cache directory");
                return;
            }
            sweep(dir);
            String id = "s" + (++counter);
            File file = new File(dir, SpeechLangs.synthFileName(id));
            engine.setLanguage(l);
            engine.setSpeechRate(rate);
            synthesizing.put(id, new Synthesis(call, file));
            if (engine.synthesizeToFile(text, new Bundle(), file, id) != TextToSpeech.SUCCESS) {
                if (synthesizing.remove(id) != null) call.reject("synthesize failed");
                delete(file);
                return;
            }
            main.postDelayed(() -> finishSynthesis(id, false, "synthesize timed out"), SpeechLangs.SYNTH_TIMEOUT_MS);
        });
    }

    /** Deletes files a stopped app left behind in the folder (once per run; the calls in flight keep theirs). */
    private void sweep(File dir) {
        if (swept) return;
        swept = true;
        File[] left = dir.listFiles();
        if (left == null) return;
        for (File f : left) {
            if (SpeechLangs.isSynthFile(f.getName())) delete(f);
        }
    }

    private static void delete(File f) {
        if (f != null && f.exists() && !f.delete()) f.deleteOnExit();
    }

    /** Resolves (done) or rejects a synthesize() call once; its file is deleted either way. Any thread. */
    private void finishSynthesis(String id, boolean done, String why) {
        Synthesis s = synthesizing.remove(id);
        if (s == null) return;
        try {
            if (!done) {
                s.call.reject(why);
                return;
            }
            long size = s.file.length();
            if (!SpeechLangs.audioFits(size)) {
                s.call.reject(size <= SpeechLangs.WAV_HEADER_BYTES ? "no audio" : "audio too long");
                return;
            }
            byte[] bytes = Files.readAllBytes(s.file.toPath());
            JSObject r = new JSObject();
            r.put("audio", Base64.encodeToString(bytes, Base64.NO_WRAP));
            r.put("mime", SpeechLangs.SYNTH_MIME);
            s.call.resolve(r);
        } catch (IOException | RuntimeException e) {
            s.call.reject("could not read the audio");
        } finally {
            delete(s.file);
        }
    }

    @PluginMethod
    public void stop(PluginCall call) {
        // Never starts an engine; through the worker when there is one, so a stop never overtakes an earlier speak().
        getActivity().runOnUiThread(() -> {
            if (tts == null || !ready) {
                call.resolve();
                return;
            }
            onWorker(engine -> {
                engine.stop();
                call.resolve();
            }, tts);
        });
    }

    /** Opens the system's text-to-speech settings, where voices are installed. */
    @PluginMethod
    public void openVoiceSettings(PluginCall call) {
        Intent[] tries = {
            new Intent("com.android.settings.TTS_SETTINGS"),
            new Intent(TextToSpeech.Engine.ACTION_INSTALL_TTS_DATA),
            new Intent(android.provider.Settings.ACTION_SETTINGS)
        };
        for (Intent i : tries) {
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            try {
                getContext().startActivity(i);
                call.resolve();
                return;
            } catch (Exception e) {
                // try the next
            }
        }
        call.reject("no settings screen");
    }

    private final UtteranceProgressListener listener = new UtteranceProgressListener() {
        @Override
        public void onStart(String utteranceId) {}

        @Override
        public void onDone(String utteranceId) {
            if (synthesizing.containsKey(utteranceId)) finishSynthesis(utteranceId, true, null);
            else finish(utteranceId, true);
        }

        @Override
        public void onError(String utteranceId) {
            if (synthesizing.containsKey(utteranceId)) finishSynthesis(utteranceId, false, "synthesize failed");
            else finish(utteranceId, false);
        }

        @Override
        public void onStop(String utteranceId, boolean interrupted) {
            if (synthesizing.containsKey(utteranceId)) finishSynthesis(utteranceId, false, "synthesize stopped");
            else finish(utteranceId, false);
        }
    };

    private void finish(String id, boolean spoken) {
        PluginCall call = speaking.remove(id);
        if (call == null) return;
        JSObject r = new JSObject();
        r.put("spoken", spoken);
        call.resolve(r);
    }

    /** Back in the foreground: a voice may have been installed or removed meanwhile (the system's voice settings). */
    @Override
    protected void handleOnResume() {
        voices.clear();
    }

    @Override
    protected void handleOnDestroy() {
        worker.shutdown();
        voices.clear();
        main.removeCallbacksAndMessages(null);
        for (String id : new ArrayList<>(synthesizing.keySet())) finishSynthesis(id, false, "closed");
        if (tts != null) {
            tts.stop();
            tts.shutdown();
            tts = null;
        }
        ready = false;
    }
}
