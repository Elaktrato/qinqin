package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;

import java.util.ArrayList;
import java.util.List;
import java.util.Set;
import org.junit.Test;

/** The device voice's answer per language (#594): the engine is asked once per language until the cache is cleared. */
public class VoiceCacheTest {
    /** An engine with the given voices that records every tag it is asked about. */
    private static class Engine implements VoiceCache.Probe {
        final Set<String> voices;
        final List<String> asked = new ArrayList<>();

        Engine(Set<String> voices) {
            this.voices = voices;
        }

        @Override
        public boolean available(String tag) {
            asked.add(tag);
            return voices.contains(tag);
        }
    }

    @Test
    public void picksTheFirstCandidateTheEngineHas() {
        Engine e = new Engine(Set.of("zh-TW", "zh-HK"));
        assertEquals("zh-TW", new VoiceCache().pick("zh", e));
        assertEquals(List.of("zh-CN", "zh-TW"), e.asked);
    }

    @Test
    public void asksTheEngineOncePerLanguage() {
        Engine e = new Engine(Set.of("zh-HK", "ja-JP"));
        VoiceCache c = new VoiceCache();
        assertEquals("zh-HK", c.pick("zh", e));
        assertEquals("zh-HK", c.pick("zh", e));
        assertEquals("zh-HK", c.pick(" ZH ", e));
        assertEquals(3, e.asked.size());
        assertEquals("ja-JP", c.pick("ja", e));
        assertEquals(4, e.asked.size());
    }

    @Test
    public void remembersThatALanguageHasNoVoice() {
        Engine e = new Engine(Set.of());
        VoiceCache c = new VoiceCache();
        assertNull(c.pick("zh", e));
        assertNull(c.pick("zh", e));
        assertEquals(3, e.asked.size());
    }

    @Test
    public void aRegionIsItsOwnLanguage() {
        Engine e = new Engine(Set.of("zh-CN", "zh-TW"));
        VoiceCache c = new VoiceCache();
        assertEquals("zh-CN", c.pick("zh", e));
        assertEquals("zh-TW", c.pick("zh-TW", e));
        assertEquals("zh-TW", c.pick("zh_tw", e));
        assertEquals(2, c.size());
    }

    @Test
    public void clearAsksTheEngineAgain() {
        Engine e = new Engine(Set.of());
        VoiceCache c = new VoiceCache();
        assertNull(c.pick("ja", e));
        e = new Engine(Set.of("ja-JP"));
        assertNull(c.pick("ja", e));
        c.clear();
        assertEquals(0, c.size());
        assertEquals("ja-JP", c.pick("ja", e));
        assertEquals(List.of("ja-JP"), e.asked);
    }

    @Test
    public void aClearDuringAProbeDropsTheStaleAnswer() {
        VoiceCache c = new VoiceCache();
        // The learner comes back from the voice settings (clear) while the engine is still being asked.
        Engine before = new Engine(Set.of()) {
            @Override
            public boolean available(String tag) {
                if (asked.isEmpty()) c.clear();
                return super.available(tag);
            }
        };
        assertNull(c.pick("ja", before));
        assertEquals(0, c.size());
        Engine after = new Engine(Set.of("ja-JP"));
        assertEquals("ja-JP", c.pick("ja", after));
        assertEquals(List.of("ja-JP"), after.asked);
        assertEquals(1, c.size());
    }

    @Test
    public void notALanguageHasNoVoiceAndAsksNothing() {
        Engine e = new Engine(Set.of("en"));
        VoiceCache c = new VoiceCache();
        assertNull(c.pick("../x", e));
        assertNull(c.pick(null, e));
        assertEquals(0, e.asked.size());
    }
}
