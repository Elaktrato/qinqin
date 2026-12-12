// The reader popup's study facts (#362; design §12 "Reader popup": the mastery ring for known words; Reader board):
// how well the looked-up word or character is known, and in how many decks the word is. Pure: the popup loads the
// study history and passes a schedule lookup. Stages come from the shared stage module (lib/stages), never from here.
//
// A word: its vocab card (the card the popup's Deck action adds) — the ring is the card's own 0–100 score from its
// FSRS stability (cardScore, as the deck rows show it) at the stage of its schedule (wordStage); a card never
// reviewed is New at 0; no card, no ring. A character: the mastery score of the map (masteryFromSchedules over the
// reviewed cards whose written form contains it) at its character stage; no ring while nothing containing it was
// reviewed and it has no card of its own.

import { t } from '#lib/i18n/index.ts';
import type { LookupResult } from '#lib/api/types.ts';
import { wordStage, type Stage } from '#lib/stages/stages.ts';
import { cardScore, masteryFromSchedules } from '#lib/studycore/mastery.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import type { TagItem } from '#lib/ui/index.ts';
import { frequencyLabel, levelChips } from './entryDisplay';

export interface PopupMastery {
	/** 0–100. */
	value: number;
	stage: Stage;
}

export interface PopupStudy {
	/** The ring; null hides it (not studied). */
	mastery: PopupMastery | null;
	/** The decks the entry's vocab card is in (0 without a card). */
	decks: number;
}

type Looked = Pick<LookupResult, 'entryId' | 'kind' | 'term'>;

/** popupStudy: the ring and the deck count of one looked-up result. `scheduleOf` is asked only for cards that matter. */
export function popupStudy(
	result: Looked,
	cards: readonly StudyCard[],
	scheduleOf: (cardId: string) => Schedule | null
): PopupStudy {
	const vocab = cards.find((c) => c.kind === 'vocab' && c.entryId === result.entryId) ?? null;
	const decks = vocab === null ? 0 : new Set(vocab.deckIds).size;
	if (result.kind === 'character') {
		const char = result.term;
		const containing = char === '' ? [] : cards.filter((c) => c.written !== undefined && c.written.includes(char));
		const m = masteryFromSchedules([char], containing, scheduleOf).get(char);
		if (m === undefined || (m.reviewedCards === 0 && vocab === null)) return { mastery: null, decks };
		return { mastery: { value: m.score, stage: m.reviewedCards === 0 ? 'new' : m.stage }, decks };
	}
	if (vocab === null) return { mastery: null, decks };
	const schedule = scheduleOf(vocab.id);
	return {
		mastery: { value: schedule === null ? 0 : cardScore(schedule.stability), stage: wordStage(schedule) },
		decks
	};
}

/** reviewsOfCards: the reviews of `ids` only, so the popup replays a handful of cards, not the whole history. */
export function reviewsOfCards(reviews: readonly ReviewEvent[], ids: ReadonlySet<string>): ReviewEvent[] {
	return reviews.filter((r) => ids.has(r.payload?.cardId));
}

/**
 * popupTags: the popup's tags (design §5 order, drawn by TagList: at most three, then "+n"): the levels, the
 * frequencies, the inflection chain and the entry's tags as word kinds, and "In n decks" as the person's own.
 */
export function popupTags(
	result: Pick<LookupResult, 'levels' | 'frequencies' | 'reasons' | 'tags'>,
	decks: number
): TagItem[] {
	const tags: TagItem[] = [
		...levelChips(result as LookupResult).map((label) => ({ kind: 'level' as const, label })),
		...result.frequencies.map((f) => ({ kind: 'frequency' as const, label: `${f.packName} ${frequencyLabel(f)}` })),
		...(result.reasons.length > 0 ? [{ kind: 'wordKind' as const, label: result.reasons.join(' → ') }] : []),
		...result.tags.map((label) => ({ kind: 'wordKind' as const, label }))
	];
	if (decks > 0) tags.push({ kind: 'own', label: t('reader.entry.inDecks', { count: decks }) });
	return tags;
}
