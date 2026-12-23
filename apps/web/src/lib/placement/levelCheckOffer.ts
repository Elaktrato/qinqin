// When Home offers the level check (#82, experimental): a quiet note to a learner who has started (some cards or
// known marks) in a language with a level list. It is the opposite of the placement and Starter offers, which are for
// a brand-new workspace. "Not now" snoozes it for every workspace of the language, on every device
// (lib/home/homePrompts.ts).

/** Cards a learner needs before the offer shows: ruling — fewer cards give a coverage figure of no use. */
export const LEVEL_CHECK_MIN_CARDS = 20;

export interface LevelCheckOfferFacts {
	cards: number;
	/** Live `known:` rows, declared or by hand. */
	marks: number;
	/** Installed level lists of the workspace language that can be checked. */
	schemes: number;
	dismissed: boolean;
}

/**
 * Whether Home offers the level check: a started learner in a language with a level list who did not snooze it
 * (#82).
 */
export function shouldOfferLevelCheck(facts: LevelCheckOfferFacts): boolean {
	return (facts.cards >= LEVEL_CHECK_MIN_CARDS || facts.marks > 0) && facts.schemes > 0 && !facts.dismissed;
}

/** The old "Not now" (this device only, per workspace); the synced snooze (lib/home/homePrompts.ts) replaces it. */
export function levelCheckDismissKey(workspaceId: number): string {
	return `qinqin.levelcheck.dismissed.${workspaceId}`;
}

/** takeLegacyLevelCheckDismissal: whether the old key says "Not now", removing it (it becomes a snooze in the row). */
export function takeLegacyLevelCheckDismissal(storage: Storage | null, workspaceId: number): boolean {
	try {
		if (storage?.getItem(levelCheckDismissKey(workspaceId)) !== '1') return false;
		storage.removeItem(levelCheckDismissKey(workspaceId));
		return true;
	} catch {
		return false;
	}
}
