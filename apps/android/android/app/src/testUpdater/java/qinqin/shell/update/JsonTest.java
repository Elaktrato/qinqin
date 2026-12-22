package qinqin.shell.update;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertSame;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.util.List;
import java.util.Map;
import org.junit.Test;

/** #731: the bounded JSON reader the release answer goes through (untrusted input; Android's org.json is not used). */
public class JsonTest {
    @Test
    @SuppressWarnings("unchecked")
    public void readsJson() throws Exception {
        Map<String, Object> m = (Map<String, Object>) Json.parse(
            " {\"a\": [1, -2.5e3, true, false, null], \"s\": \"q\\\"\\\\\\/\\b\\f\\n\\r\\t\\u00e9\\ud83d\\ude00\", \"o\": {}} ");
        List<Object> a = (List<Object>) m.get("a");
        assertEquals(1L, a.get(0));
        assertEquals(-2500.0, a.get(1));
        assertEquals(Boolean.TRUE, a.get(2));
        assertEquals(Boolean.FALSE, a.get(3));
        assertSame(Json.NULL, a.get(4));
        assertEquals("q\"\\/\b\f\n\r\té\ud83d\ude00", m.get("s"));
        assertTrue(((Map<String, Object>) m.get("o")).isEmpty());
        assertEquals("日本", Json.parse("\"日本\""));
        assertEquals(12345678901L, Json.parse("12345678901"));
    }

    @Test
    public void refusesWhatIsNotJson() {
        String deep = "[".repeat(40) + "]".repeat(40);
        for (String bad : new String[] {
            "", " ", "{", "}", "[1,]", "{\"a\":1,}", "{\"a\" 1}", "{a:1}", "'a'", "01", "1.", ".5", "-", "1e", "+1",
            "tru", "nul", "\"abc", "\"\\x\"", "\"\\u12\"", "\"a\nb\"", "\"\u0001\"", "[1] 2", "{\"a\":1}{",
            "{\"a\":1,\"a\":2}", deep, "NaN", "Infinity", "1e999"
        }) {
            try {
                Json.parse(bad);
                fail("parsed: " + bad);
            } catch (Json.Error expected) {
                // the reader refuses it
            }
        }
    }

    @Test
    public void allowsTheDepthItNamesAndNoMore() throws Exception {
        String ok = "[".repeat(Json.MAX_DEPTH) + "]".repeat(Json.MAX_DEPTH);
        Json.parse(ok);
        try {
            Json.parse("[" + ok + "]");
            fail("parsed one level deeper than MAX_DEPTH");
        } catch (Json.Error expected) {
            // deeper than allowed
        }
    }
}
