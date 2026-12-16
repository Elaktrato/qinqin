// What one deck's page (DeckDetail, #360) shows of the loaded workspace: the deck, its words' entry ids, the tabs and
// the query they make, a word row's due text and kind count, and the deck's cards as the export's rows.
import type { EntryBase } from '#lib/api/types.ts';
import { formatRelativeFrom } from '#lib/i18n/format.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import { t } from '#lib/i18n/index.ts';
import { GENERAL_DECK_ID, type Deck, type StudyCard, type StudyCardKind } from '#lib/studycore/types.ts';
import { buildRows, cardFacts, rowBaseOf, type BrowseRow } from '../browse/browseRows';
import { buriedNow } from '../session/siblings';
import type { DecksSnapshot } from './decksData.svelte';
import { rowDue, type DeckRow, type RowQuery } from './deckRows';

export type DeckTab = 'all' | 'due' | 'new' | 'suspended';

/** The deck of the page: General by its fixed id, else the workspace's deck, or null when it is gone. */
export function deckOf(data: DecksSnapshot, deckId: string): Deck | null {
	return deckId === GENERAL_DECK_ID
		? ({ id: GENERAL_DECK_ID, name: t('flashcards.deck.general') } as Deck)
		: (data.decks.find((d) => d.id === deckId) ?? null);
}

/** The entries with a card in the deck, in id order. */
export function deckEntryIds(cards: readonly StudyCard[], deckId: string): number[] {
	const ids = new Set<number>();
	for (const card of cards) if (card.deckIds.includes(deckId)) ids.add(card.entryId);
	return [...ids].sort((a, b) => a - b);
}

/** The deck detail's tabs with their labels. */
export function deckTabs(): { id: DeckTab; label: string }[] {
	return [
		{ id: 'all', label: t('flashcards.deck.tab.all') },
		{ id: 'due', label: t('flashcards.deck.tab.due') },
		{ id: 'new', label: t('flashcards.deck.tab.new') },
		{ id: 'suspended', label: t('flashcards.deck.tab.suspended') }
	];
}

/** The rows' query of a tab, the searched text, the kind and the order. */
export function tabQuery(text: string, tab: DeckTab, kind: StudyCardKind | 'all', sort: RowQuery['sort']): RowQuery {
	return {
		text,
		state: tab === 'new' ? 'new' : 'all',
		kind,
		dueNow: tab === 'due',
		sort,
		suspended: tab === 'suspended'
	};
}

/** When a deck row is due, as the row shows it (a relative time when it is later). */
export function dueText(row: DeckRow, now: Date): string {
	const due = rowDue(row, now);
	if (due.kind === 'suspended') return t('flashcards.deck.due.suspended');
	if (due.kind === 'notStarted') return t('flashcards.deck.due.notStarted');
	if (due.kind === 'now') return t('flashcards.deck.due.now');
	return formatRelativeFrom(due.at, now);
}

/** How many kinds of card the word has in this deck ("4 kinds"). */
export function kindCount(row: DeckRow): number {
	return new Set([...(row.vocab ? ['vocab'] : []), ...row.siblings.map((c) => c.kind)]).size;
}

/** Whether the word has a card a suspend would act on: its vocab and companion cards, not its Read the sentence cards
 * (#184), which are its own. */
export function hasActiveCard(row: DeckRow): boolean {
	return [row.vocab, ...row.siblings].some((card) => card !== null && card.kind !== 'read' && !isSuspended(card));
}

/** The list with the id added, or removed when it was there. */
export function toggleNum(list: readonly number[], id: number): number[] {
	return list.includes(id) ? list.filter((item) => item !== id) : [...list, id];
}

/** The deck's cards as the card browser's rows (DeckExport board). */
export function deckExportRows(
	data: DecksSnapshot,
	deckId: string,
	bases: ReadonlyMap<number, EntryBase>
): BrowseRow[] {
	const cards = data.cards.filter((card) => card.deckIds.includes(deckId));
	const rowBases = new Map([...bases].map(([id, b]) => [id, rowBaseOf(b)]));
	const buried = buriedNow({
		cards: data.cards,
		reviews: data.reviews,
		now: data.now,
		studyDay: data.ctx.day
	}).cardIds;
	return buildRows({ cards, facts: cardFacts(data.reviews), index: data.index, bases: rowBases, buried });
}
