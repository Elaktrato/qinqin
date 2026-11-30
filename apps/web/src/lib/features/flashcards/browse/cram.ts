// "Cram these cards" (#305 with #303): a cram session over exactly the cards
// selected in the browser, through #303's entry point. The answers are
// practice: the schedule stays as it is (docs/contracts/study/practice.json).

import type { StudySessionConfig } from '../session/session';
import { practiceSessionConfig } from '../session/practiceSession';

/** cramSelection: the session config for the selected card ids (repeats once, order kept); `from` is where Done returns. */
export function cramSelection(cardIds: readonly string[], from: string, seed?: number): StudySessionConfig {
	return practiceSessionConfig([...new Set(cardIds)], from, seed);
}
