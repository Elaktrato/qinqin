// The popup's word state line in the add-on (#58): the reader's known index (cards scored by their replayed
// schedules, and the known marks) of the lookup workspace, read the way the reader reads it. With no page overlay
// the popup is the only place a word's state shows, so the line is always on.

import type { Session } from '#lib/context/session.svelte.ts';
import { loadKnownIndex } from '#lib/studycore/knownHistory.ts';
import { parseDisplay } from '../displaySettings';
import { stateLineText } from '../wordsPanel';

/** loadStateLine: the state line of an entry in workspace `ws`, from its study history now. */
export async function loadStateLine(session: Session, ws: number): Promise<(entryId: number) => string> {
	const { index } = await loadKnownIndex(session, ws);
	const settings = session.workspaces.list.find((w) => w.id === ws)?.settings ?? null;
	const threshold = parseDisplay(settings as Record<string, unknown> | null, null).smartThreshold;
	return (entryId) => stateLineText(entryId, index, threshold);
}
