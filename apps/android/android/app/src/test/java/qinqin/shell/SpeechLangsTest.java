package qinqin.shell;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** Which locales the device voice tries for a study language, and the limits on what is spoken. */
public class SpeechLangsTest {
    @Test
    public void chineseTriesMainlandThenTaiwanThenHongKong() {
        assertArrayEquals(new String[] {"zh-CN", "zh-TW", "zh-HK"}, SpeechLangs.candidates("zh"));
        assertArrayEquals(new String[] {"zh-CN", "zh-TW", "zh-HK"}, SpeechLangs.candidates("zh_CN"));
    }

    @Test
    public void aRegionIsTriedFirst() {
        assertArrayEquals(new String[] {"zh-TW", "zh-CN", "zh-HK"}, SpeechLangs.candidates("zh-TW"));
        assertArrayEquals(new String[] {"zh-TW", "zh-CN", "zh-HK"}, SpeechLangs.candidates("zh-Hant-TW"));
    }

    @Test
    public void japaneseAndOthers() {
        assertArrayEquals(new String[] {"ja-JP"}, SpeechLangs.candidates("ja"));
        assertArrayEquals(new String[] {"ja-JP"}, SpeechLangs.candidates("JA-jp"));
        assertArrayEquals(new String[] {"ko"}, SpeechLangs.candidates("ko"));
    }

    @Test
    public void portugueseTriesPortugalThenBrazil() {
        // #735: European Portuguese is taught; a Brazilian voice speaks only when the engine has no voice of Portugal.
        assertArrayEquals(new String[] {"pt-PT", "pt-BR", "pt"}, SpeechLangs.candidates("pt"));
        assertArrayEquals(new String[] {"pt-PT", "pt-BR", "pt"}, SpeechLangs.candidates("pt-PT"));
        assertArrayEquals(new String[] {"pt-BR", "pt-PT", "pt"}, SpeechLangs.candidates("pt_BR"));
        assertArrayEquals(new String[] {"es-ES", "es-US", "es-MX", "es"}, SpeechLangs.candidates("es"));
        assertArrayEquals(new String[] {"es-AR", "es-ES", "es-US", "es-MX", "es"}, SpeechLangs.candidates("es-AR"));
        // Malay (#210): Malaysia first, then any Malay voice; a region asked for comes before both.
        assertArrayEquals(new String[] {"ms-MY", "ms"}, SpeechLangs.candidates("ms"));
        assertArrayEquals(new String[] {"ms-BN", "ms-MY", "ms"}, SpeechLangs.candidates("ms-BN"));
        // English: British first (it is taught), then American, then any English voice.
        assertArrayEquals(new String[] {"en-GB", "en-US", "en"}, SpeechLangs.candidates("en"));
        assertArrayEquals(new String[] {"en-AU", "en-GB", "en-US", "en"}, SpeechLangs.candidates("en-AU"));
        // Italian: Italy first, then any Italian voice; a region asked for comes before both.
        assertArrayEquals(new String[] {"it-IT", "it"}, SpeechLangs.candidates("it"));
        assertArrayEquals(new String[] {"it-CH", "it-IT", "it"}, SpeechLangs.candidates("it-CH"));
        // French: France first, then any French voice.
        assertArrayEquals(new String[] {"fr-FR", "fr"}, SpeechLangs.candidates("fr"));
        assertArrayEquals(new String[] {"fr-CA", "fr-FR", "fr"}, SpeechLangs.candidates("fr-CA"));
    }

    @Test
    public void portugalNeedsAVoiceOfItsOwnCountry() {
        // An engine answers LANG_AVAILABLE for pt-PT when it has only pt-BR: that voice would be Brazilian.
        assertTrue(SpeechLangs.needsCountry("pt-PT"));
        assertFalse(SpeechLangs.needsCountry("pt-BR"));
        assertFalse(SpeechLangs.needsCountry("pt"));
        assertTrue(SpeechLangs.needsCountry("es-ES"));
        assertFalse(SpeechLangs.needsCountry("es-MX"));
        assertFalse(SpeechLangs.needsCountry("zh-CN"));
        assertFalse(SpeechLangs.needsCountry(null));
    }

    @Test
    public void garbageHasNoCandidates() {
        assertArrayEquals(new String[0], SpeechLangs.candidates(null));
        assertArrayEquals(new String[0], SpeechLangs.candidates(""));
        assertArrayEquals(new String[0], SpeechLangs.candidates("../../x"));
        assertArrayEquals(new String[0], SpeechLangs.candidates("zh;rm"));
    }

    @Test
    public void rateIsClamped() {
        assertEquals(1.0f, SpeechLangs.rate(null), 0f);
        assertEquals(0.9f, SpeechLangs.rate(0.9), 0f);
        assertEquals(0.5f, SpeechLangs.rate(0.1), 0f);
        assertEquals(2.0f, SpeechLangs.rate(9.0), 0f);
        assertEquals(1.0f, SpeechLangs.rate(Double.NaN), 0f);
    }

    @Test
    public void textIsCapped() {
        assertEquals("", SpeechLangs.text(null));
        assertEquals("你好", SpeechLangs.text("你好"));
        assertEquals(3000, SpeechLangs.text("x".repeat(5000)).length());
    }

    @Test
    public void synthTextIsTrimmedAndNeverCut() {
        assertNull(SpeechLangs.synthText(null));
        assertNull(SpeechLangs.synthText("   "));
        assertEquals("故乡", SpeechLangs.synthText("  故乡 "));
        assertEquals(300, SpeechLangs.synthText("好".repeat(300)).length());
        assertNull(SpeechLangs.synthText("好".repeat(301)));
        // Counted in code points: 300 characters outside the BMP are 600 chars but still fit.
        assertEquals(600, SpeechLangs.synthText("𠀀".repeat(300)).length());
        assertNull(SpeechLangs.synthText("𠀀".repeat(301)));
    }

    @Test
    public void onlyAFileWithSoundWithinTheCapIsReadBack() {
        assertFalse(SpeechLangs.audioFits(0));
        assertFalse(SpeechLangs.audioFits(44));
        assertTrue(SpeechLangs.audioFits(45));
        assertTrue(SpeechLangs.audioFits(SpeechLangs.MAX_AUDIO_BYTES));
        assertFalse(SpeechLangs.audioFits(SpeechLangs.MAX_AUDIO_BYTES + 1));
    }

    @Test
    public void synthFilesStayInTheirFolder() {
        assertEquals("say-s12.wav", SpeechLangs.synthFileName("s12"));
        assertEquals("say-etcpasswd.wav", SpeechLangs.synthFileName("../../etc/passwd"));
        assertEquals("say-x.wav", SpeechLangs.synthFileName(null));
        assertEquals("say-x.wav", SpeechLangs.synthFileName("/.."));
        assertTrue(SpeechLangs.isSynthFile("say-s12.wav"));
        assertTrue(SpeechLangs.isSynthFile(SpeechLangs.synthFileName("../x")));
        assertFalse(SpeechLangs.isSynthFile("say-.wav"));
        assertFalse(SpeechLangs.isSynthFile("other.wav"));
        assertFalse(SpeechLangs.isSynthFile("say-s1.wav.tmp"));
        assertFalse(SpeechLangs.isSynthFile(null));
    }
}
