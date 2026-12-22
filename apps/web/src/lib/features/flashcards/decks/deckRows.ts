// The rows of a deck's detail view: one per entry (grouped from all the
// deck's cards, so a stray sibling without a vocab card is still listed
// and manageable), with the state of the word, a folded search string
// built once, filters and sorts. Pure; the component only renders.

import { isSuspended } from '#lib/studycore/suspend.ts';
import { shownWritten } from '#lib/entry/displayForm.ts';
import { t } from '#lib/i18n/index.ts';
import type { EntryBase } from '#lib/api/types.ts';
import { cleanSkipKinds } from '#lib/studycore/canonical.ts';
import { foldSearch } from '#lib/studycore/charGroups.ts';
import { cardScore } from '#lib/studycore/mastery.ts';
import type { StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { WORD_STATES, type WordState } from '#lib/stats/wordStates.ts';
import { wordStage } from '#lib/stages/stages.ts';
import type { ScheduleIndex } from '#lib/studycore/scheduler.ts';

export interface DeckRow {
	entryId: number;
	written: string;
	vocab: StudyCard | null;
	/** The deck's non-vocab cards of this entry. */
	siblings: StudyCard[];
	/** Kinds the learner switched off for this word. */
	skipped: StudyCardKind[];
	state: WordState;
	/** The vocab card's 0-100 memory score. */
	score: number;
	/** The earliest due instant among the entry's reviewed cards that are not suspended. */
	nextDue: string | null;
	/** How many of the row's cards are suspended (#302). */
	suspended: number;
	addedAt: string;
	/** Folded written form, readings and entry id. */
	search: string;
}

const SEP = '\u0000';

function instant(ts: string): number {
	const ms = Date.parse(ts);
	return Number.isNaN(ms) ? 0 : ms;
}

/** deckRows: one row per entry that has a card in `deckId`, in entry-id order. */
export function deckRows(
	cards: readonly StudyCard[],
	deckId: string,
	index: ScheduleIndex,
	bases?: ReadonlyMap<number, EntryBase>
): DeckRow[] {
	const byEntry = new Map<number, StudyCard[]>();
	for (const card of cards) {
		if (!card.deckIds.includes(deckId)) continue;
		const list = byEntry.get(card.entryId);
		if (list === undefined) byEntry.set(card.entryId, [card]);
		else list.push(card);
	}
	const rows: DeckRow[] = [];
	for (const [entryId, group] of byEntry) {
		const vocab = group.find((card) => card.kind === 'vocab') ?? null;
		const siblings = group.filter((card) => card.kind !== 'vocab');
		const base = bases?.get(entryId);
		const snapshot = vocab?.written ?? group.find((card) => card.written)?.written;
		// The live display form, unless the snapshot is a kana reading of the
		// entry (a starter deck's kana row): shownWritten, as on the card front.
		const written =
			base === undefined
				? (snapshot ?? t('flashcards.deck.entryN', { id: entryId }))
				: shownWritten(base, snapshot);
		const schedule = vocab === null ? null : (index.get(vocab.id) ?? null);
		let nextDue: string | null = null;
		for (const card of group) {
			// A suspended card is never due (#302).
			if (isSuspended(card)) continue;
			const due = index.get(card.id)?.due;
			if (due !== undefined && (nextDue === null || instant(due) < instant(nextDue))) nextDue = due;
		}
		const readings = (base?.readings ?? []).flatMap((r) => [r.value, r.plain]);
		rows.push({
			entryId,
			written,
			vocab,
			siblings,
			skipped: cleanSkipKinds(vocab?.skipKinds ?? []),
			state: wordStage(schedule),
			score: schedule === null ? 0 : cardScore(schedule.stability),
			nextDue,
			suspended: group.filter(isSuspended).length,
			addedAt: (vocab ?? group[0]).createdAt,
			search: foldSearch([written, ...readings, String(entryId)].join(SEP))
		});
	}
	return rows.sort((a, b) => a.entryId - b.entryId);
}

/**
 * wordSuspended: every card of the word is suspended (#302), its Read the
 * sentence cards aside (they are the learner's own and a word's suspend
 * leaves them). The deck page's "Suspended" chip shows only then.
 */
export function wordSuspended(row: Pick<DeckRow, 'vocab' | 'siblings'>): boolean {
	const cards = [row.vocab, ...row.siblings].filter(
		(card): card is StudyCard => card !== null && card.kind !== 'read'
	);
	return cards.length > 0 && cards.every(isSuspended);
}

/** rowDue: what a word row says at its end (#360, DeckMine): suspended, not started yet, due now, or when. */
export type RowDue = { kind: 'suspended' } | { kind: 'notStarted' } | { kind: 'now' } | { kind: 'later'; at: string };

/** When a deck row is due: suspended, not started, now, or later at its next due time. */
export function rowDue(row: DeckRow, now: Date): RowDue {
	if (wordSuspended(row)) return { kind: 'suspended' };
	if (row.nextDue === null) return { kind: 'notStarted' };
	return instant(row.nextDue) <= now.getTime() ? { kind: 'now' } : { kind: 'later', at: row.nextDue };
}

export interface RowQuery {
	text: string;
	state: WordState | 'all';
	kind: StudyCardKind | 'all';
	dueNow: boolean;
	sort: 'added' | 'due' | 'state';
	/** Only words with a suspended card (the deck page's Suspended tab, #360). */
	suspended?: boolean;
}

const STATE_ORDER = new Map(WORD_STATES.map(({ state }, i) => [state, i]));

function hasKind(row: DeckRow, kind: StudyCardKind): boolean {
	return kind === 'vocab' ? row.vocab !== null : row.siblings.some((card) => card.kind === kind);
}

/** filterRows applies a query and sorts; ties always break by entry id. */
export function filterRows(rows: readonly DeckRow[], q: RowQuery, now: Date): DeckRow[] {
	const needle = foldSearch(q.text.trim()).replaceAll(SEP, '');
	const nowMs = now.getTime();
	const kept = rows.filter(
		(row) =>
			(needle === '' || row.search.includes(needle)) &&
			(q.state === 'all' || row.state === q.state) &&
			(q.kind === 'all' || hasKind(row, q.kind)) &&
			(!q.dueNow || (row.nextDue !== null && instant(row.nextDue) <= nowMs)) &&
			(!q.suspended || row.suspended > 0)
	);
	const byId = (a: DeckRow, b: DeckRow) => a.entryId - b.entryId;
	switch (q.sort) {
		case 'due':
			return kept.sort((a, b) => {
				if (a.nextDue === null || b.nextDue === null) {
					return a.nextDue === b.nextDue ? byId(a, b) : a.nextDue === null ? 1 : -1;
				}
				return instant(a.nextDue) - instant(b.nextDue) || byId(a, b);
			});
		case 'state':
			return kept.sort((a, b) => (STATE_ORDER.get(a.state) ?? 0) - (STATE_ORDER.get(b.state) ?? 0) || byId(a, b));
		default:
			return kept.sort((a, b) => instant(a.addedAt) - instant(b.addedAt) || byId(a, b));
	}
}

/** Rows rendered per "page"; the rest waits behind "Show 100 more". */
export const PAGE_SIZE = 100;

/** How many of `total` rows the first `pages` pages show (at least one page). */
export function visibleCount(total: number, pages: number): number {
	return Math.min(total, PAGE_SIZE * Math.max(1, pages));
}
