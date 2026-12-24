// Companion cards are planned lazily. A vocab card has no sentence,
// writing or tone card until the user studies one: the session plans a
// virtual item, and the real card is created on its first grade (see
// gradeItem). Planning is pure; it never writes.

import { studyDay as utcDay, type StudyDay } from '#lib/time/studyDay.ts';
import { enabledKinds, type DeckSettings } from '#lib/studycore/deckSettings.ts';
import { isValidReview, sortedReviews } from '#lib/studycore/scheduler.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import {
	OPT_IN_KINDS,
	type OptInKind,
	type ReviewEvent,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';

export const COMPANION_PREFIX = 'companion:';

export type CompanionKind = 'sentence' | 'writing' | 'tone' | OptInKind;

/** Kind order; the opt-in kinds come last (reverse is preferred over cloze, cloze over listening, listening over dictation, dictation over speaking). */
const COMPANION_KINDS: readonly CompanionKind[] = [
	'sentence',
	'writing',
	'tone',
	'reverse',
	'cloze',
	'listening',
	'dictation',
	'speaking'
];

/**
 * The kinds a character card (a Chinese word written with one character, 是;
 * a course's script lesson) gets besides writing: its sentences
 * (zh-sentences-tatoeba-chars) make the word salad and the cloze, its pinyin
 * the tone card. A character's meanings are too many and too loose for
 * reverse, listening, dictation and speaking (the server's eligibility rules
 * agree), and its one writing card stays the only one.
 */
const CHARACTER_KINDS: readonly CompanionKind[] = ['sentence', 'tone', 'cloze'];

/** A not-yet-created card of `kind` for a vocab card's entry. */
export interface CompanionItem {
	cardId: string;
	kind: CompanionKind;
	entryId: number;
	/**
	 * The vocab card's written snapshot. Absent for cards added before
	 * snapshots existed (Round 1): the runner falls back to the entry, and
	 * gradeItem snapshots the entry's written form on creation.
	 */
	written?: string;
	deckIds: string[];
	virtual: true;
}

/** Whether a queue item id is a planned (not yet stored) companion card. */
export function isCompanionId(id: string): boolean {
	return id.startsWith(COMPANION_PREFIX);
}

function createdAtMs(card: StudyCard): number {
	const ms = Date.parse(card.createdAt);
	return Number.isNaN(ms) ? 0 : ms;
}

/**
 * planCompanions returns one virtual item per vocab card in `deckIds`
 * (with or without a `written` snapshot) that has no card of that kind yet,
 * oldest vocab card first. At most `newBudget` items are returned in
 * total, taking one kind at a time in round-robin order so no kind
 * starves the others.
 *
 * A suspended vocab card plans nothing, and a suspended card of a kind
 * still keeps a virtual one of that kind away (#302).
 *
 * Reverse and cloze are opt-in: they are planned only for vocab cards
 * with a deck in `deckIds` whose `deckSettings` enable the kind, never
 * when the word's `skipKinds` list it, never for words in `exclude`
 * (they have a real queued item), at most one of them per word (reverse
 * preferred; cloze when reverse cannot be planned), and never for kinds
 * ruled out in `skip` (`kind:entryId`, the eligibility index).
 */
export function planCompanions({
	cards,
	kinds,
	deckIds,
	newBudget,
	reviews = [],
	now = Date.now(),
	studyDay,
	deckSettings,
	exclude,
	skip,
	offline = false
}: {
	cards: readonly StudyCard[];
	kinds: readonly StudyCardKind[];
	deckIds: readonly string[];
	newBudget: number;
	/** Review history; character cards unlock writing from it. */
	reviews?: readonly ReviewEvent[];
	/** The clock in epoch ms, for the unlock. */
	now?: number;
	/** The learner's day; UTC when absent. */
	studyDay?: StudyDay;
	/** Per-deck card type switches; without them no opt-in item is planned. */
	deckSettings?: Record<string, DeckSettings>;
	/** Entry ids that get no opt-in item (a real item of the word is queued). */
	exclude?: ReadonlySet<number>;
	/** `kind:entryId` keys ruled out (EligibilityIndex.skip: the server's answer and drops when shown). */
	skip?: ReadonlySet<string>;
	/**
	 * Offline nothing is planned here. Since #455 the card write of a first
	 * grade waits in the outbox, so the session (cardFlow.ts) plans offline the
	 * companions of the words the eligibility index learned online, and passes
	 * false with them.
	 */
	offline?: boolean;
}): CompanionItem[] {
	if (offline) return [];
	const budget = Number.isFinite(newBudget) ? Math.max(0, Math.floor(newBudget)) : 0;
	const wantedKinds = COMPANION_KINDS.filter((kind) => kinds.includes(kind));
	if (budget === 0 || wantedKinds.length === 0) return [];

	const decks = new Set(deckIds);
	// A suspended card still counts as the word's card of its kind (#302).
	const have = new Set(cards.filter((c) => c.kind !== 'vocab').map((c) => `${c.kind}:${c.entryId}`));
	// A suspended vocab card is no companion source.
	const sources = cards
		.filter((card) => card.kind === 'vocab' && !isSuspended(card) && card.deckIds.some((id) => decks.has(id)))
		.sort((a, b) => createdAtMs(a) - createdAtMs(b) || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));

	const day = studyDay ?? utcDay([]);
	const today = day.today(now);
	// A character's writing card unlocks the learner day after its
	// recognition card was first reviewed.
	const firstReview = new Map<string, number>();
	if (sources.some((card) => card.entryKind === 'character')) {
		for (const review of sortedReviews(reviews.filter(isValidReview))) {
			const id = review.payload.cardId;
			if (!firstReview.has(id)) firstReview.set(id, Date.parse(review.ts));
		}
	}
	const isPlannable = (card: StudyCard, kind: CompanionKind): boolean => {
		if (card.skipKinds?.includes(kind)) return false;
		if (card.entryKind !== 'character') return true;
		if (kind === 'writing') {
			const first = firstReview.get(card.id);
			return first !== undefined && day.dayOf(first) < today;
		}
		return CHARACTER_KINDS.includes(kind);
	};

	// Opt-in kinds: which one a word gets (at most one, reverse first).
	const optInFor = (card: StudyCard): OptInKind | null => {
		if (deckSettings === undefined || exclude?.has(card.entryId)) return null;
		const enabled = enabledKinds(
			deckSettings,
			card.deckIds.filter((id) => decks.has(id))
		);
		for (const kind of OPT_IN_KINDS) {
			if (!wantedKinds.includes(kind) || !enabled.has(kind)) continue;
			if (have.has(`${kind}:${card.entryId}`) || skip?.has(`${kind}:${card.entryId}`)) continue;
			if (!isPlannable(card, kind)) continue;
			return kind;
		}
		return null;
	};
	const optIn = new Map<string, OptInKind | null>();

	const perKind = wantedKinds.map((kind) => {
		const seen = new Set<number>();
		const items: CompanionItem[] = [];
		for (const card of sources) {
			if (have.has(`${kind}:${card.entryId}`) || seen.has(card.entryId)) continue;
			if (!isPlannable(card, kind)) continue;
			if (OPT_IN_KINDS.includes(kind as OptInKind)) {
				if (!optIn.has(card.id)) optIn.set(card.id, optInFor(card));
				if (optIn.get(card.id) !== kind) continue;
			}
			seen.add(card.entryId);
			const item: CompanionItem = {
				cardId: `${COMPANION_PREFIX}${kind}:${card.entryId}`,
				kind,
				entryId: card.entryId,
				deckIds: [...card.deckIds],
				virtual: true
			};
			if (typeof card.written === 'string' && card.written !== '') item.written = card.written;
			items.push(item);
		}
		return items;
	});

	const planned: CompanionItem[] = [];
	for (let round = 0; planned.length < budget; round++) {
		let added = false;
		for (const items of perKind) {
			if (round < items.length && planned.length < budget) {
				planned.push(items[round]);
				added = true;
			}
		}
		if (!added) break;
	}
	return planned;
}
