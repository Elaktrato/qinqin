package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;

import java.util.Locale;
import org.junit.Test;

/** The home-screen widget's numbers (#468): what the shell accepts from the web app and what the widget shows. */
public class WidgetCountsTest {
    private static final long TAKEN = 1_765_553_400_000L; // 2025-12-12T15:30:00Z
    private static final long HOUR = 3_600_000L;

    private static WidgetCounts valid() {
        return WidgetCounts.of(12, 5, 4, "Japanese", TAKEN, TAKEN + 8 * HOUR);
    }

    @Test
    public void acceptsTheWebAppsCounts() {
        WidgetCounts c = valid();
        assertNotNull(c);
        assertEquals(12, c.due);
        assertEquals(5, c.fresh);
        assertEquals(4, c.streak);
        assertEquals("Japanese", c.workspace);
        assertEquals(TAKEN, c.takenAt);
        assertEquals(TAKEN + 8 * HOUR, c.staleAt);
    }

    @Test
    public void refusesNumbersOutOfRange() {
        assertNull(WidgetCounts.of(-1, 0, 0, "", TAKEN, TAKEN + HOUR));
        assertNull(WidgetCounts.of(0, -1, 0, "", TAKEN, TAKEN + HOUR));
        assertNull(WidgetCounts.of(0, 0, -1, "", TAKEN, TAKEN + HOUR));
        assertNull(WidgetCounts.of(WidgetCounts.MAX_COUNT + 1, 0, 0, "", TAKEN, TAKEN + HOUR));
        assertNotNull(WidgetCounts.of(WidgetCounts.MAX_COUNT, 0, 0, "", TAKEN, TAKEN + HOUR));
    }

    @Test
    public void theDayEndMustFollowTheCountsWithinTwoDays() {
        assertNull(WidgetCounts.of(1, 1, 1, "", TAKEN, TAKEN));
        assertNull(WidgetCounts.of(1, 1, 1, "", TAKEN, TAKEN - 1));
        assertNull(WidgetCounts.of(1, 1, 1, "", 0, HOUR));
        assertNull(WidgetCounts.of(1, 1, 1, "", TAKEN, TAKEN + WidgetCounts.MAX_VALID_MS + 1));
        assertNotNull(WidgetCounts.of(1, 1, 1, "", TAKEN, TAKEN + WidgetCounts.MAX_VALID_MS));
    }

    @Test
    public void theWorkspaceNameIsOneCleanLineOfAtMost60Characters() {
        assertEquals("", WidgetCounts.of(1, 1, 1, null, TAKEN, TAKEN + HOUR).workspace);
        assertEquals("Kanji club", WidgetCounts.of(1, 1, 1, "  Kanji\nclub\u0000 ", TAKEN, TAKEN + HOUR).workspace);
        StringBuilder longName = new StringBuilder();
        for (int i = 0; i < 80; i++) longName.append("😀"); // a character outside the BMP
        String cut = WidgetCounts.of(1, 1, 1, longName.toString(), TAKEN, TAKEN + HOUR).workspace;
        assertEquals(60, cut.codePointCount(0, cut.length()));
    }

    @Test
    public void freshUntilTheLearnersNextDayThenOpenToUpdate() {
        WidgetCounts c = valid();
        assertEquals(WidgetCounts.State.FRESH, WidgetCounts.state(c, TAKEN));
        assertEquals(WidgetCounts.State.FRESH, WidgetCounts.state(c, TAKEN + 8 * HOUR - 1));
        assertEquals(WidgetCounts.State.STALE, WidgetCounts.state(c, TAKEN + 8 * HOUR));
        assertEquals(WidgetCounts.State.STALE, WidgetCounts.state(c, TAKEN + 30 * HOUR));
    }

    @Test
    public void aClockSetFarBackCannotTrustTheCounts() {
        WidgetCounts c = valid();
        assertEquals(WidgetCounts.State.FRESH, WidgetCounts.state(c, TAKEN - WidgetCounts.CLOCK_SKEW_MS));
        assertEquals(WidgetCounts.State.STALE, WidgetCounts.state(c, TAKEN - WidgetCounts.CLOCK_SKEW_MS - 1));
    }

    @Test
    public void nothingStoredIsEmpty() {
        assertEquals(WidgetCounts.State.EMPTY, WidgetCounts.state(null, TAKEN));
    }

    @Test
    public void bigNumbersAreCappedForTheTile() {
        assertEquals("0", WidgetCounts.number(0, Locale.ENGLISH));
        assertEquals("999", WidgetCounts.number(999, Locale.ENGLISH));
        assertEquals("999+", WidgetCounts.number(1000, Locale.ENGLISH));
        assertEquals("999+", WidgetCounts.number(WidgetCounts.MAX_COUNT, Locale.JAPANESE));
    }
}
