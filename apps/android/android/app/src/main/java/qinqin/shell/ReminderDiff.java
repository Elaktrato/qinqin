package qinqin.shell;

import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * What a replan changes (#594): the stored reminders against the ones the web app wants now. A stored one that is no
 * longer wanted is removed (its alarm cancelled), a new one or one whose time or text changed is armed, and an
 * unchanged one is kept: its alarm stays. A notification already shown is dismissed when the plan no longer has its id
 * or has other text for it (record 0011: show nothing rather than old counts), and left alone when its text is still
 * the planned one. Two wanted entries with the same id: the later wins. Pure, so it is tested without Android
 * (Reminders.replaceAll applies it).
 */
final class ReminderDiff {
    /** Ids stored but not wanted: their alarms are cancelled. */
    final List<Integer> removed;
    /** New or changed: armed (again). */
    final List<ReminderSpec> armed;
    /** Stored and wanted exactly as they are. */
    final List<ReminderSpec> kept;
    /** The set to store afterwards: every wanted one, in the order wanted. */
    final List<ReminderSpec> next;
    /** Ids of notifications in the shade that are no longer planned or whose text changed: dismissed, in id order. */
    final List<Integer> dismissed;

    private ReminderDiff(
        List<Integer> removed, List<ReminderSpec> armed, List<ReminderSpec> kept, List<ReminderSpec> next,
        List<Integer> dismissed) {
        this.removed = Collections.unmodifiableList(removed);
        this.armed = Collections.unmodifiableList(armed);
        this.kept = Collections.unmodifiableList(kept);
        this.next = Collections.unmodifiableList(next);
        this.dismissed = Collections.unmodifiableList(dismissed);
    }

    /** What a shown notification is compared by: its title and text (a null is empty). */
    static String text(CharSequence title, CharSequence body) {
        return (title == null ? "" : title.toString()) + "\0" + (body == null ? "" : body.toString());
    }

    /** Nothing shown. */
    static ReminderDiff of(List<ReminderSpec> stored, List<ReminderSpec> wanted) {
        return of(stored, wanted, Collections.emptyMap());
    }

    /** `shown`: the notifications in the shade, id -> text(title, body). */
    static ReminderDiff of(List<ReminderSpec> stored, List<ReminderSpec> wanted, Map<Integer, String> shown) {
        Map<Integer, ReminderSpec> want = new LinkedHashMap<>();
        for (ReminderSpec s : wanted) {
            want.remove(s.id);
            want.put(s.id, s);
        }
        Map<Integer, ReminderSpec> have = new HashMap<>();
        for (ReminderSpec s : stored) have.put(s.id, s);
        List<Integer> removed = new ArrayList<>();
        for (ReminderSpec s : stored) if (!want.containsKey(s.id)) removed.add(s.id);
        List<ReminderSpec> armed = new ArrayList<>();
        List<ReminderSpec> kept = new ArrayList<>();
        for (ReminderSpec s : want.values()) {
            ReminderSpec old = have.get(s.id);
            if (old != null && old.encode().equals(s.encode())) kept.add(s);
            else armed.add(s);
        }
        List<Integer> dismissed = new ArrayList<>();
        for (Map.Entry<Integer, String> e : new TreeMap<>(shown).entrySet()) {
            ReminderSpec now = want.get(e.getKey());
            if (now == null || !text(now.title, now.body).equals(e.getValue())) dismissed.add(e.getKey());
        }
        return new ReminderDiff(removed, armed, kept, new ArrayList<>(want.values()), dismissed);
    }

    /** Whether the stored set changes (else it is not written again). */
    boolean changesStore() {
        return !removed.isEmpty() || !armed.isEmpty();
    }
}
