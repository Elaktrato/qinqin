// What the study session's helper modules get from their StudySessionController besides its public fields: the
// contexts it was built with and its non-reactive bookkeeping (#477). The controller holds the one instance privately
// and passes it to sessionResolve, sessionLoad, sessionEntries, sessionGrading, sessionCardMenu and sessionKeys.
import type { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import type { Entry, SegmentMatch } from '#lib/api/types.ts';
import type { FlowItem } from '#lib/features/flashcards/session/cardFlow.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import type { AppContext } from '#lib/context/app.svelte.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { SessionHints } from './sessionHints.svelte';
import type { Resolved } from './sessionResolve.ts';

/** The controller's non-reactive state: read and written by its helpers, never rendered. */
export interface SessionBook {
	/** How many dropped companions the reserve may still replace (the plan's backfill bound). */
	backfillLeft: number;
	/** When the suggested grade button received focus; null when not focused. */
	suggestionFocusedAt: number | null;
	/** When the card on screen was shown: the answer's duration. */
	shownAt: number;
	/** Guards a slow load from an earlier workspace overwriting the session. */
	requestSeq: number;
	/** The entry being loaded, an in-flight marker: only the cache and the error are rendered, so an entry load must
	 * not re-trigger itself. */
	pendingEntryId: number | null;
	/** The entries being loaded ahead for the next card (#486). */
	prefetching: Set<number>;
	/** The next card, prepared while this one shows (#486): its entry loaded ahead and the item resolved, so a grade
	 * swaps the face at once instead of passing through "Loading card…". Used once. */
	prepared: { item: FlowItem; entry: Entry; cards: readonly StudyCard[]; result: Resolved | null } | null;
	prepareSeq: number;
	/** Segmenter results per sentence id for this session (cloze blanks). */
	segmentCache: Map<number, Promise<SegmentMatch[]>>;
	/** The latest take of the speaking card on screen (#136): kept on this device when the card is graded, if the
	 * person keeps recordings; otherwise it is only ever in memory. */
	spokenTake: { key: string; blob: Blob } | null;
}

export interface SessionDeps {
	readonly session: Session;
	readonly app: AppContext;
	/** The page's shortcut store, with the study scopes entered. */
	readonly shortcuts: ShortcutStore;
	/** The hints of the card on screen. */
	readonly hints: SessionHints;
	readonly book: SessionBook;
}

/** newBook: the bookkeeping of a controller before its first load. */
export function newBook(): SessionBook {
	return {
		backfillLeft: 0,
		suggestionFocusedAt: null,
		shownAt: 0,
		requestSeq: 0,
		pendingEntryId: null,
		prefetching: new Set(),
		prepared: null,
		prepareSeq: 0,
		segmentCache: new Map(),
		spokenTake: null
	};
}
