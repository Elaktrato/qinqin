package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import org.junit.Test;

/** One replan against the stored reminders (#594): only what changed is cancelled or armed. */
public class ReminderDiffTest {
    private static ReminderSpec spec(int id, long at, String body) {
        return ReminderSpec.of(id, "Time to study", body, at, "reminders", "Study reminders", "/study");
    }

    private static List<Integer> ids(List<ReminderSpec> list) {
        List<Integer> out = new ArrayList<>();
        for (ReminderSpec s : list) out.add(s.id);
        return out;
    }

    @Test
    public void theSamePlanAgainChangesNothing() {
        List<ReminderSpec> stored = List.of(spec(1, 1000L, "3 due"), spec(2, 2000L, "5 due"));
        ReminderDiff d = ReminderDiff.of(stored, List.of(spec(1, 1000L, "3 due"), spec(2, 2000L, "5 due")));
        assertEquals(List.of(), d.removed);
        assertEquals(List.of(), d.armed);
        assertEquals(List.of(1, 2), ids(d.kept));
        assertFalse(d.changesStore());
        assertEquals(List.of(), d.dismissed);
    }

    @Test
    public void removesWhatIsNoLongerWantedAndArmsWhatIsNew() {
        List<ReminderSpec> stored = List.of(spec(1, 1000L, "3 due"), spec(2, 2000L, "5 due"));
        ReminderDiff d = ReminderDiff.of(stored, List.of(spec(2, 2000L, "5 due"), spec(3, 3000L, "1 due")));
        assertEquals(List.of(1), d.removed);
        assertEquals(List.of(3), ids(d.armed));
        assertEquals(List.of(2), ids(d.kept));
        assertEquals(List.of(2, 3), ids(d.next));
        assertTrue(d.changesStore());
    }

    @Test
    public void aChangedTimeOrTextIsArmedAgain() {
        List<ReminderSpec> stored = List.of(spec(1, 1000L, "3 due"), spec(2, 2000L, "5 due"), spec(3, 3000L, "1 due"));
        List<ReminderSpec> wanted = List.of(
            spec(1, 1500L, "3 due"),
            spec(2, 2000L, "4 due"),
            ReminderSpec.of(3, "Time to study", "1 due", 3000L, "reminders", "Lernerinnerungen", "/study"));
        ReminderDiff d = ReminderDiff.of(stored, wanted);
        assertEquals(List.of(), d.removed);
        assertEquals(List.of(1, 2, 3), ids(d.armed));
        assertEquals(List.of(), d.kept);
        assertTrue(d.changesStore());
    }

    @Test
    public void anEmptyPlanRemovesEverythingStored() {
        ReminderDiff d = ReminderDiff.of(List.of(spec(1, 1000L, "a"), spec(2, 2000L, "b")), List.of());
        assertEquals(List.of(1, 2), d.removed);
        assertEquals(List.of(), d.next);
        assertTrue(d.changesStore());
        assertFalse(ReminderDiff.of(List.of(), List.of()).changesStore());
    }

    @Test
    public void nothingStoredArmsEverything() {
        ReminderDiff d = ReminderDiff.of(List.of(), List.of(spec(4, 1000L, "a"), spec(5, 2000L, "b")));
        assertEquals(List.of(4, 5), ids(d.armed));
        assertEquals(List.of(), d.removed);
    }

    @Test
    public void theLaterOfTwoEntriesWithOneIdWins() {
        ReminderDiff d = ReminderDiff.of(
            List.of(spec(1, 1000L, "a")), List.of(spec(1, 1000L, "a"), spec(2, 2000L, "b"), spec(1, 5000L, "c")));
        assertEquals(List.of(2, 1), ids(d.next));
        assertEquals(5000L, d.next.get(1).at);
        assertEquals(List.of(2, 1), ids(d.armed));
        assertEquals(List.of(), d.kept);
    }

    private static String shown(String body) {
        return ReminderDiff.text("Time to study", body);
    }

    @Test
    public void aShownNotificationNoLongerPlannedIsDismissed() {
        // 9 fired this morning and shows "3 due"; the plan has only the later ones now.
        ReminderDiff d = ReminderDiff.of(
            List.of(spec(2, 2000L, "5 due")), List.of(spec(2, 2000L, "5 due")), Map.of(9, shown("3 due")));
        assertEquals(List.of(9), d.dismissed);
        assertEquals(List.of(2), ids(d.kept));
        assertFalse(d.changesStore());
    }

    @Test
    public void aShownNotificationWhoseTextChangedIsDismissed() {
        ReminderDiff d = ReminderDiff.of(
            List.of(),
            List.of(
                spec(1, 1000L, "2 due"),
                spec(2, 2000L, "5 due"),
                ReminderSpec.of(3, "Keep it up", "x", 3000L, "reminders", "n", null)),
            Map.of(1, shown("3 due"), 2, shown("5 due"), 3, shown("x")));
        assertEquals(List.of(1, 3), d.dismissed);
    }

    @Test
    public void anUnchangedShownNotificationStays() {
        ReminderDiff d = ReminderDiff.of(
            List.of(spec(1, 1000L, "3 due")), List.of(spec(1, 5000L, "3 due")), Map.of(1, shown("3 due")));
        assertEquals(List.of(), d.dismissed);
        assertEquals(List.of(1), ids(d.armed));
    }

    @Test
    public void anEmptyPlanDismissesEverythingShown() {
        ReminderDiff d = ReminderDiff.of(List.of(), List.of(), Map.of(7, shown("a"), 4, shown("b")));
        assertEquals(List.of(4, 7), d.dismissed);
    }

    @Test
    public void theComparedTextTreatsNullAsEmpty() {
        assertEquals(ReminderDiff.text("t", ""), ReminderDiff.text("t", null));
        assertFalse(ReminderDiff.text("a", "bc").equals(ReminderDiff.text("ab", "c")));
    }
}
