package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.ArrayList;
import java.util.List;
import java.util.Set;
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

    @Test
    public void aShownNotificationNoLongerPlannedIsDismissed() {
        // 9 fired this morning and shows "3 due"; the plan has only the later slots now.
        ReminderDiff d = ReminderDiff.of(List.of(spec(2, 2000L, "5 due")), List.of(spec(2, 2000L, "5 due")), Set.of(9));
        assertEquals(List.of(9), d.dismissed);
        assertEquals(List.of(2), ids(d.kept));
        assertFalse(d.changesStore());
    }

    @Test
    public void everyShownIdThePlanDoesNotHaveIsDismissedInIdOrder() {
        ReminderDiff d = ReminderDiff.of(List.of(), List.of(spec(2, 2000L, "5 due")), Set.of(7, 4, 2));
        assertEquals(List.of(4, 7), d.dismissed);
    }

    @Test
    public void anEmptyPlanDismissesEverythingShown() {
        ReminderDiff d = ReminderDiff.of(List.of(), List.of(), Set.of(7, 4));
        assertEquals(List.of(4, 7), d.dismissed);
    }

    @Test
    public void nothingShownDismissesNothing() {
        assertEquals(List.of(), ReminderDiff.of(List.of(spec(1, 1000L, "a")), List.of()).dismissed);
    }
}
