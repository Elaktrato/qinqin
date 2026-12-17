// The session runner's pure decisions: which items a session holds, whether
// an item can be shown, and the small derived values the card components
// need. Kept out of the Svelte pages so they are covered by tests.

import { profileOf } from '#lib/languages/profiles.ts';
import type { StudyContext } from '#lib/studycore/studyContext.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import { planCompanions } from './companions';
import type { LevelQueueItem } from './levelQueue';
import { scheduleFor } from '#lib/studycore/scheduler.ts';
import { queueCandidates } from './queue';
import { dayCountsCached } from '#lib/studycore/limits.ts';
import { clozeCandidates, type ClozeMode } from '#lib/exercises/cloze.ts';
import { admitSession, buildSessionQueue, sessionBackfill, skipKindsByEntry, type QueueEntry } from './sessionQueue';

import { enabledKinds, type DeckSettings } from '#lib/studycore/deckSettings.ts';
import { buriedNow, buries, type Buried } from './siblings';
import { eligibleForTone, pinyinReadings } from '#lib/exercises/tones.ts';
import { tierFor, type SaladTier } from '#lib/exercises/wordSalad.ts';
import { writableChars } from '#lib/exercises/writing.ts';
import {
	GENERAL_DECK_ID,
	OPT_IN_KINDS,
	type OptInKind,
	type ReviewEvent,
	type ReviewGrade,
	type ReviewMeta,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';

/**
 * What a card component reports when the learner has finished it: the
 * grade it suggests (null for vocab, never Easy) and the review meta. The
 * runner preselects the suggestion; the learner confirms or overrides.
 */
export interface CardResult {
	suggested: ReviewGrade | null;
	meta: ReviewMeta;
}

/**
 * One queue item of a session. A `virtual` item has no card yet: it is
 * created by gradeItem on the first grade (with `kind`, `written`,
 * `sentenceId` and `deckIds`), so abandoning a session creates nothing.
 */
export interface FlowItem {
	cardId: string;
	kind: StudyCardKind;
	entryId: number;
	virtual: boolean;
	card: StudyCard | null;
	written?: string;
	/** A sentence card's sentence; set on a virtual item once it is resolved (the card stores it on its first grade). */
	sentenceId?: number;
	/** Word salad: the sentence of the first showing; a re-show keeps it (saladSentence). */
	saladSentenceId?: number;
	/** Decks a virtual item's card joins. */
	deckIds?: string[];
	/** Set on an in-session re-show of an Again card: how many so far. */
	reshow?: number;
	/** Word Salad tier the first showing used; a re-show keeps it. */
	tier?: SaladTier;
	/** Cloze: the sentence and answer mode of the first showing; a re-show keeps them. */
	clozeSentenceId?: number;
	clozeMode?: ClozeMode;
}

/** The entry fields eligibility needs. */
export interface EntryLike {
	language: string;
	written: string;
	readings: readonly { type: string; value: string }[];
	/** Entry kind and glosses; a character without glosses gets no writing card. */
	kind?: string;
	senses?: readonly unknown[];
}

export interface EligibilityContext {
	/** The workspace language. */
	language: string;
	/** Han characters of the word that have stroke data (writing only). */
	usableChars?: string[];
	/** Whether a sentence resolved for this item (sentence only). */
	hasSentence: boolean;
	/** Whether an eligible cloze sentence resolved (cloze only). */
	hasCloze?: boolean;
}

/** languageCardKinds keeps the kinds the language's profile has (tone only for a tonal language, #199). */
export function languageCardKinds(kinds: readonly StudyCardKind[], language: string): StudyCardKind[] {
	const own = profileOf(language).cardKinds;
	return kinds.filter((kind) => own.includes(kind));
}

/** A character entry with no senses: a pinyin-only prompt matches many homophones. */
function lacksGlosses(entry: { kind?: string; senses?: readonly unknown[] }): boolean {
	return entry.kind === 'character' && entry.senses !== undefined && entry.senses.length === 0;
}

/**
 * isEligible decides, when an item is about to be shown, whether its kind
 * can be studied for this word. Ineligible companions are dropped from the
 * session without ever being created.
 */
export function isEligible(kind: StudyCardKind, entry: EntryLike, ctx: EligibilityContext): boolean {
	switch (kind) {
		case 'vocab':
			return true;
		case 'sentence':
			return ctx.hasSentence;
		// Read the sentence (#184): the card's own sentence resolved (readSentenceOf).
		case 'read':
			return ctx.hasSentence;
		case 'writing':
			if (lacksGlosses(entry)) return false;
			return (ctx.usableChars?.length ?? 0) > 0;
		case 'tone':
			return eligibleForTone(ctx.language, pinyinReadings(entry.readings));
		case 'reverse':
			// Words only (a character's meaning does not name one word), with a gloss.
			return entry.kind === 'word' && (entry.senses?.length ?? 0) > 0;
		case 'cloze':
			return ctx.hasCloze === true;
		case 'listening':
			// Graded on the meaning (#135): a word with a gloss, as for reverse. The sound is checked when shown.
			return entry.kind === 'word' && (entry.senses?.length ?? 0) > 0;
		case 'dictation':
			// The front shows the meaning to tell homophones apart (#229): a word with a gloss. The sound is checked when shown.
			return entry.kind === 'word' && (entry.senses?.length ?? 0) > 0;
		case 'speaking':
			// The answer shows the meaning (#136): a word with a gloss. The model and the microphone are checked when shown.
			return entry.kind === 'word' && (entry.senses?.length ?? 0) > 0;
		default:
			return false;
	}
}

/** fromCard: the queue item of a stored card. */
export function fromCard(card: StudyCard): FlowItem {
	const item: FlowItem = {
		cardId: card.id,
		kind: card.kind,
		entryId: card.entryId,
		virtual: false,
		card
	};
	if (card.written !== undefined) item.written = card.written;
	if (card.sentenceId !== undefined) item.sentenceId = card.sentenceId;
	return item;
}

function reviewedIds(reviews: readonly ReviewEvent[]): Set<string> {
	const ids = new Set<string>();
	for (const review of reviews) {
		const cardId = review?.payload?.cardId;
		if (typeof cardId === 'string' && cardId !== '') ids.add(cardId);
	}
	return ids;
}

function sessionKinds(kinds: readonly StudyCardKind[], language: string): StudyCardKind[] {
	return languageCardKinds(kinds, language);
}

export interface DeckSessionOptions {
	cards: readonly StudyCard[];
	reviews: readonly ReviewEvent[];
	deckIds: readonly string[];
	kinds: readonly StudyCardKind[];
	newLimit: number;
	reviewLimit: number;
	now: Date;
	/** The workspace language; tone needs Chinese. */
	language: string;
	/** `kind:entryId` of companions ruled out (EligibilityIndex.skip); never planned. */
	skip?: ReadonlySet<string>;
	/** The workspace's active FSRS weights. */
	w: readonly number[];
	/** The learner's day (writing unlock, burying), the study clock and vacation state. */
	ctx: StudyContext;
	/** Per-deck card type switches; without them no reverse or cloze card is queued. */
	deckSettings?: Record<string, DeckSettings>;
	/** Offline: real cards only, no companions (see planCompanions), unless `offlineKnown` says which words may make one. */
	offline?: boolean;
	/**
	 * Offline (#455): the words whose companions the session may still plan, the ones the eligibility index learned
	 * online (EligibilityIndex.knows); their first grade writes the card, which waits in the outbox. Without it none.
	 */
	offlineKnown?: (entryId: number) => boolean;
	/** The new-card order (#75, BuildQueueOptions.newKey); absent: the order added. */
	newKey?: (card: StudyCard) => number | null;
	/** Ignore the session and deck daily limits (the owner's Study all). */
	studyAll?: boolean;
	/**
	 * Only these cards (the mistake notebook's, #227): other cards and every companion are left out; a listed card is
	 * still asked only when it is due or new. Absent: every card of the decks.
	 */
	onlyCards?: ReadonlySet<string>;
}

/** A deck session: the queue, plus new items held back beyond the budget. */
export interface DeckSessionPlan {
	queue: FlowItem[];
	/**
	 * New items (real cards, then companions) the daily limits allow beyond
	 * the session's new-card cap, in queue order, at most backfillLeft
	 * (sessionQueue.ts). The eligibility index (#288) keeps unusable
	 * companions out of the plan; one that still proves unusable when shown
	 * (an entry the index did not know, a pack removed since) is replaced by
	 * the next reserve item (see dropItem).
	 */
	reserve: FlowItem[];
	/** Replacements left this session (see backfillLimit). */
	backfillLeft: number;
}

/** The entries that have a stored vocab card. */
export function vocabEntryIds(cards: readonly StudyCard[]): Set<number> {
	return new Set(cards.filter((card) => card.kind === 'vocab').map((card) => card.entryId));
}

/**
 * allowedReal says whether a stored card may be queued: a reverse or
 * cloze card needs a deck of the session that switches its kind on, and
 * no kind the word's vocab row skips is queued. Turning a kind off only
 * stops queuing; the cards and their history stay.
 */
export function allowedReal(
	card: StudyCard,
	ctx: {
		sessionDecks: readonly string[];
		deckSettings?: Record<string, DeckSettings>;
		skipByEntry: Map<number, Set<StudyCardKind>>;
		/** Entries that have a live vocab row; an opt-in card without one is an orphan. */
		vocabEntries?: ReadonlySet<number>;
	}
): boolean {
	if (card.kind !== 'vocab' && ctx.skipByEntry.get(card.entryId)?.has(card.kind)) return false;
	if (OPT_IN_KINDS.includes(card.kind as OptInKind)) {
		if (ctx.vocabEntries !== undefined && !ctx.vocabEntries.has(card.entryId)) return false;
		const decks = new Set(ctx.sessionDecks);
		const enabled = enabledKinds(
			ctx.deckSettings,
			card.deckIds.filter((id) => decks.has(id))
		);
		return enabled.has(card.kind as OptInKind);
	}
	return true;
}

/**
 * deckSessionPlan builds a deck session: the existing cards of the
 * selected kinds (due reviews first, then new cards), followed by at most
 * `newLimit - new cards` virtual companion items for vocab words that
 * lack a card of a selected companion kind; further companions go to the
 * reserve. Companions that can never be eligible are left out entirely:
 * writing for words without Han characters, tone outside Chinese.
 */
export function deckSessionPlan(options: DeckSessionOptions): DeckSessionPlan {
	const backfillLeft = sessionBackfill(options.newLimit, options.studyAll === true);
	const planned = deckSessionEntries(options);
	if (planned === null) return { queue: [], reserve: [], backfillLeft };
	return buildSessionQueue({ ...planned.admission, entries: planned.entries });
}

/**
 * deckSessionEntries: the candidates of a deck session in queue order (the
 * real cards, then the companions) and the admission they go through; null
 * when nothing can be planned (no session kind, a vacation day). Shared by the
 * plan and by what the home widget counts as left today, so both agree.
 */
export function deckSessionEntries({
	cards,
	reviews,
	deckIds,
	kinds,
	newLimit,
	reviewLimit,
	now,
	language,
	skip,
	w,
	ctx,
	deckSettings,
	offline,
	offlineKnown,
	newKey,
	studyAll = false,
	onlyCards
}: DeckSessionOptions): {
	admission: Omit<Parameters<typeof admitSession>[0], 'candidates'>;
	entries: QueueEntry<FlowItem>[];
} | null {
	const wanted = sessionKinds(kinds, language);
	if (wanted.length === 0 || ctx.vacationToday) return null;

	// Cards that may not be shown (switch off, skipped, buried) leave before
	// the limits apply, so they never use up a slot.
	const buried = buriedNow({ cards, reviews, now, studyDay: ctx.day });
	const skipByEntry = skipKindsByEntry(cards);
	const vocabEntries = vocabEntryIds(cards);
	const allowed = cards.filter(
		(card) =>
			!buried.cardIds.has(card.id) &&
			(onlyCards === undefined || onlyCards.has(card.id)) &&
			allowedReal(card, { sessionDecks: deckIds, deckSettings, skipByEntry, vocabEntries })
	);
	// Reviews of cards that are not shown (buried, kind switched off) still
	// use the day's allowance: count over every card.
	const counts = dayCountsCached(cards, reviews, ctx, now);
	const admission = { ctx, counts, caps: { newLimit, reviewLimit }, studyAll };
	const { candidates, byId } = queueCandidates({
		cards: allowed,
		reviews,
		deckIds,
		newLimit,
		reviewLimit,
		now,
		kinds: wanted,
		w,
		ctx,
		counts,
		newKey
	});
	const real = candidates.map((candidate): QueueEntry<FlowItem> => ({
		...candidate,
		item: fromCard(byId.get(candidate.cardId) as StudyCard)
	}));
	// Words with a queued real card get no opt-in companion (planCompanions).
	const queuedReal = admitSession({ ...admission, candidates }).inSession;

	if (onlyCards !== undefined) return { admission, entries: real };

	const companions = planCompanions({
		cards,
		kinds: wanted,
		deckIds,
		// Plan everything, then split at the budget: the rest is the reserve.
		newBudget: cards.length * 5,
		reviews,
		now: now.getTime(),
		studyDay: ctx.day,
		deckSettings,
		exclude: new Set(real.filter((entry) => queuedReal.has(entry.cardId)).map((entry) => entry.item.entryId)),
		skip,
		offline: offline === true && offlineKnown === undefined
	})
		.filter((item) => offline !== true || offlineKnown === undefined || offlineKnown(item.entryId))
		.filter((item) => skip === undefined || !skip.has(`${item.kind}:${item.entryId}`))
		// A word answered today already buried these (see siblings.ts).
		.filter((item) => !buried.keys.has(`${item.kind}:${item.entryId}`))
		// Without a snapshot (Round 1 cards) writing is decided when shown.
		.filter(
			(item) => item.kind !== 'writing' || item.written === undefined || writableChars(item.written).length > 0
		)
		.map((item): QueueEntry<FlowItem> => ({
			cardId: item.cardId,
			deckIds: item.deckIds,
			// Companions are new cards: they share the new allowance (the
			// session limit and each deck's daily limit) with the real ones.
			bucket: 'new',
			item: {
				cardId: item.cardId,
				kind: item.kind,
				entryId: item.entryId,
				virtual: true,
				card: null,
				...(item.written === undefined ? {} : { written: item.written }),
				deckIds: [...item.deckIds]
			}
		}));

	return { admission, entries: [...real, ...companions] };
}

/** deckSessionItems is the queue of deckSessionPlan (no reserve). */
export function deckSessionItems(options: DeckSessionOptions): FlowItem[] {
	return deckSessionPlan(options).queue;
}

/**
 * dropItem removes an item that turned out to be ineligible. A dropped
 * companion frees its new-card slot, so the next reserve companion is
 * appended to the queue while the session's backfill bound lasts; a
 * dropped real card frees nothing.
 */
export function dropItem(plan: DeckSessionPlan, cardId: string): DeckSessionPlan {
	const dropped = plan.queue.find((item) => item.cardId === cardId);
	if (dropped === undefined) return plan;
	const queue = plan.queue.filter((item) => item.cardId !== cardId);
	if (!dropped.virtual || plan.reserve.length === 0 || plan.backfillLeft <= 0) {
		return { ...plan, queue };
	}
	const [next, ...reserve] = plan.reserve;
	return { queue: [...queue, next], reserve, backfillLeft: plan.backfillLeft - 1 };
}

/**
 * buryAfterAnswer removes the items after `index` that the just recorded
 * answer buries (same word, another card, not a re-show, see `buries`).
 * A removed virtual item frees its new-card slot like dropItem; a
 * removed real card frees nothing. Run it on the queue applyGrade
 * returned, `index` = the answered position.
 */
export function buryAfterAnswer(
	plan: DeckSessionPlan,
	index: number,
	answered: { kind: StudyCardKind; entryId: number; cardId: string }
): { plan: DeckSessionPlan; buried: number } {
	let current = plan;
	let buried = 0;
	for (;;) {
		const target = current.queue.find(
			(item, at) =>
				at > index &&
				item.entryId === answered.entryId &&
				item.cardId !== answered.cardId &&
				item.reshow === undefined &&
				buries(answered.kind, item.kind)
		);
		if (target === undefined) return { plan: current, buried };
		current = dropItem(current, target.cardId);
		buried += 1;
	}
}

/**
 * rememberDrop decides whether a dropped item's ineligibility is final
 * enough to remember for later sessions. Only companions are remembered.
 * A writing drop is remembered only when the word has no Han character at
 * all: missing stroke data may be a transient network failure.
 */
export function rememberDrop(
	item: FlowItem,
	written: string,
	entry?: { kind?: string; senses?: readonly unknown[] },
	opts: { transient?: boolean } = {}
): boolean {
	if (!item.virtual) return false;
	// A failed request says nothing about the word: check it again next session.
	if (opts.transient === true) return false;
	if (item.kind === 'writing' && entry !== undefined && lacksGlosses(entry)) return true;
	return item.kind !== 'writing' || writableChars(written).length === 0;
}

/**
 * saladSentence picks the sentence a word salad item shows (docs/contracts/cards/README.md, "Word salad"): the
 * candidates are the word's first 8 non-blank sentences in server order (the learner's own first), the cloze card's
 * candidates; the shown one is `candidates[n mod len]`, n = the card's recorded reviews (0 for a planned card), so a
 * sentence added or removed takes part from the next showing and a retired one never breaks the card. A re-show in
 * the session keeps the sentence of its first showing (`fixedId`) while it is still a candidate. Display only: the
 * card's stored `sentenceId` is the sentence of its first grade and is not used to pick.
 */
export function saladSentence<T extends { id: number; hanzi: string }>(
	sentences: readonly T[],
	recorded: number,
	fixedId?: number
): T | null {
	const candidates = clozeCandidates(sentences);
	if (candidates.length === 0) return null;
	if (fixedId !== undefined) {
		const fixed = candidates.find((sentence) => sentence.id === fixedId);
		if (fixed !== undefined) return fixed;
	}
	const n = Number.isFinite(recorded) && recorded > 0 ? Math.floor(recorded) : 0;
	return candidates[n % candidates.length];
}

/**
 * saladRotates says whether a stored word salad card rotates its sentence: the word's first sentence card (oldest
 * `createdAt`, then lowest id) does; a later one, made for one saved sentence before the cards rotated, keeps its own
 * sentence (`sentenceId`) while that sentence is still a candidate.
 */
export function saladRotates(card: StudyCard, cards: readonly StudyCard[]): boolean {
	const at = Date.parse(card.createdAt);
	return !cards.some((other) => {
		if (other.kind !== 'sentence' || other.entryId !== card.entryId || other.id === card.id) return false;
		const otherAt = Date.parse(other.createdAt);
		return otherAt < at || (otherAt === at && other.id < card.id);
	});
}

/**
 * levelSessionItems maps a level queue to flow items, each with its own
 * kind. Items whose kind is not selected are dropped, so a setup with no
 * applicable kind yields an empty session. A virtual recognition item
 * carries no deck (gradeItem defaults to General, as it always did); a
 * virtual writing item names General explicitly.
 */
export function levelSessionItems(
	items: readonly LevelQueueItem[],
	cards: readonly StudyCard[],
	kinds: readonly StudyCardKind[],
	buried?: Buried
): FlowItem[] {
	const byId = new Map(cards.map((card) => [card.id, card]));
	const out: FlowItem[] = [];
	for (const item of items) {
		if (!kinds.includes(item.kind)) continue;
		if (buried?.cardIds.has(item.cardId) || buried?.keys.has(`${item.kind}:${item.entryId}`)) continue;
		const card = item.virtual ? undefined : byId.get(item.cardId);
		if (card !== undefined) {
			out.push(fromCard(card));
			continue;
		}
		out.push({
			cardId: item.cardId,
			kind: item.kind,
			entryId: item.entryId,
			virtual: item.virtual,
			card: null,
			...(item.kind === 'vocab' ? {} : { deckIds: [GENERAL_DECK_ID] })
		});
	}
	return out;
}

/** Due reviews, new items, and items per kind of one planned session. */
export function sessionCounts(
	items: readonly FlowItem[],
	reviews: readonly ReviewEvent[]
): { due: number; fresh: number; byKind: Record<StudyCardKind, number> } {
	const reviewed = reviewedIds(reviews);
	const byKind: Record<StudyCardKind, number> = {
		vocab: 0,
		sentence: 0,
		writing: 0,
		tone: 0,
		reverse: 0,
		cloze: 0,
		read: 0,
		listening: 0,
		dictation: 0,
		speaking: 0
	};
	let due = 0;
	for (const item of items) {
		byKind[item.kind] += 1;
		if (!item.virtual && reviewed.has(item.cardId)) due += 1;
	}
	return { due, fresh: items.length - due, byKind };
}

/** How many valid reviews a card has; seeds the Word Salad shuffle. */
export function reviewCountFor(cardId: string | null, reviews: readonly ReviewEvent[]): number {
	if (cardId === null) return 0;
	let count = 0;
	for (const review of reviews) {
		const grade = review?.payload?.grade;
		if (review?.payload?.cardId === cardId && grade >= 1 && grade <= 4) count += 1;
	}
	return count;
}

/** The Word Salad tier from the card's derived FSRS stability. */
export function tierForCard(
	cardId: string | null,
	reviews: readonly ReviewEvent[],
	now: Date,
	w: readonly number[],
	clock: StudyClock
): SaladTier {
	if (cardId === null) return 0;
	return tierFor(scheduleFor(cardId, reviews, now, w, clock)?.stability ?? null);
}

/** Whether Space/Enter outside a field reveals the answer of this kind of card. */
export function revealsOnKey(kind: StudyCardKind): boolean {
	return kind === 'vocab' || kind === 'reverse' || kind === 'read' || kind === 'listening' || kind === 'dictation';
}

/**
 * The `written` snapshots of the session decks' other vocab cards: where a
 * cloze card's wrong choices come from.
 */
export function clozeDistractorPool(
	cards: readonly StudyCard[],
	deckIds: readonly string[],
	entryId: number
): string[] {
	const decks = new Set(deckIds);
	const out = new Set<string>();
	for (const card of cards) {
		if (card.kind !== 'vocab' || card.entryId === entryId) continue;
		if (!card.deckIds.some((id) => decks.has(id))) continue;
		if (typeof card.written === 'string' && card.written !== '') out.add(card.written);
	}
	return [...out];
}

/** How long after the suggestion gains focus a keyboard activation is suspect. */
export const SUGGESTION_SETTLE_MS = 300;

/**
 * shouldIgnoreGrade guards one case only: when a card finishes, the runner
 * focuses the suggested grade button, and a still-held Enter (key repeat)
 * or a Space released just afterwards activates that button natively.
 * Such a keyboard activation (`activation`, a click with detail 0) within
 * SUGGESTION_SETTLE_MS of the focus is ignored. Digit keys, pointer clicks
 * and cards without a suggestion (vocab) are never ignored.
 */
export function shouldIgnoreGrade({
	now,
	focusedAt,
	source,
	hadSuggestion
}: {
	now: number;
	focusedAt: number | null;
	source: 'key-digit' | 'click' | 'activation';
	hadSuggestion: boolean;
}): boolean {
	if (!hadSuggestion || source !== 'activation' || focusedAt === null) return false;
	return now - focusedAt < SUGGESTION_SETTLE_MS;
}
