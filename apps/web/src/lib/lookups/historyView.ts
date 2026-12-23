// The lookup history page model (#72): pure, so the Svelte page stays thin.
// Words and titles are returned as plain strings for text interpolation.

import { readingBeside } from '#lib/entry/displayForm.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDay, formatList } from '#lib/i18n/format.ts';
import type { EntryBaseRow } from '#lib/api/types.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import type { Deck } from '#lib/studycore/types.ts';
import { weekOf } from '#lib/weekly/week.ts';
import type { LookupHistory, LookupItem, LookupState } from './lookups';

export const PAGE_SIZE = 50;

export type HistoryFilter = 'all' | 'nocard';

/** The page's "when" tabs (#361b, the Lookups board): the learner's today, this ISO week (Monday first), or all. */
export type HistoryWhen = 'today' | 'week' | 'all';

export interface HistoryRow {
	entryId: number;
	/** null: the dictionary no longer has the entry. */
	written: string | null;
	reading: string;
	/** The first gloss the entry base came with ('' without one). */
	gloss: string;
	count: number;
	/** The learner's day of the last lookup, YYYY-MM-DD. */
	lastDay: string;
	where: string;
	state: LookupState;
	missing: boolean;
}

/** whereText: 《A》, 《B》, lessons and search, as a list of the interface language; a book the library lacks is "a removed book". */
export function whereText(item: LookupItem, books: ReadonlyMap<number, string>): string {
	const parts: string[] = [];
	let removed = false;
	for (const id of item.books) {
		const title = books.get(id);
		if (title === undefined) {
			if (!removed) parts.push(t('lookups.where.removedBook'));
			removed = true;
		} else {
			parts.push(t('lookups.where.book', { title }));
		}
	}
	if (item.books.length === 0 && (item.sources.reader ?? 0) > 0) parts.push(t('lookups.where.reader'));
	if ((item.sources.lesson ?? 0) > 0) parts.push(t('lookups.where.lessons'));
	if ((item.sources.search ?? 0) > 0) parts.push(t('lookups.where.search'));
	return formatList(parts);
}

/** dayLabel: "3 Nov", with the year when it is not today's year (the format locale's short day). */
export function dayLabel(day: string, today: string): string {
	const sameYear = day.slice(0, 4) === today.slice(0, 4);
	return formatDay(
		day,
		sameYear ? { day: 'numeric', month: 'short' } : { day: 'numeric', month: 'short', year: 'numeric' }
	);
}

/** inWhen: whether a lookup's last day (YYYY-MM-DD) falls in the "when" tab, seen from the learner's today. */
export function inWhen(day: string, when: HistoryWhen, today: string): boolean {
	if (when === 'all') return true;
	if (when === 'today') return day === today;
	return weekOf(day) === weekOf(today);
}

/** The lookup history page's rows for the filter and time range, with words, books and states filled in. */
export function historyRows(
	h: LookupHistory,
	bases: ReadonlyMap<number, EntryBaseRow>,
	books: ReadonlyMap<number, string>,
	stateOf: (id: number) => LookupState,
	dayOf: (iso: string) => string,
	filter: HistoryFilter,
	when: HistoryWhen = 'all',
	today = ''
): HistoryRow[] {
	const rows: HistoryRow[] = [];
	for (const item of h.items) {
		const base = bases.get(item.entryId);
		const state = stateOf(item.entryId);
		if (filter === 'nocard' && (base === undefined || state !== 'new')) continue;
		const lastDay = dayOf(item.lastAt);
		if (!inWhen(lastDay, when, today)) continue;
		const glosses = base?.glosses;
		rows.push({
			entryId: item.entryId,
			written: base?.written ?? null,
			reading: base === undefined ? '' : readingBeside(base.written, base.readings),
			gloss: glosses?.[0] ?? '',
			count: item.count,
			lastDay,
			where: whereText(item, books),
			state,
			missing: base === undefined
		});
	}
	return rows;
}

/** rowSub: the row's muted line — where it was looked up, how often (from twice) and the last day. */
export function rowSub(row: Pick<HistoryRow, 'where' | 'count' | 'lastDay'>, today: string): string {
	const parts = [
		row.where,
		row.count > 1 ? `×${row.count}` : '',
		t('lookups.last', { day: dayLabel(row.lastDay, today) })
	];
	return parts.filter(Boolean).join(' · ');
}

/** The label of a looked-up word's state. */
export function stateLabel(state: LookupState): string {
	return state === 'new'
		? t('lookups.state.new')
		: state === 'learning'
			? t('lookups.state.learning')
			: t('lookups.state.known');
}

/** What adding words to a deck did, including words already in it and words not found. */
export function addResultText(
	r: { created: number; joined: number; skipped: number; missing: number },
	deck: string
): string {
	const parts: string[] = [];
	if (r.created > 0) parts.push(t('lookups.add.created', { count: r.created, deck }));
	if (r.joined > 0) parts.push(t('lookups.add.joined', { count: r.joined }));
	const result =
		parts.length > 0
			? t('lookups.add.done', { parts: formatList(parts) })
			: r.skipped > 0
				? t('lookups.add.alreadyIn', { deck })
				: t('lookups.add.nothing');
	if (r.missing === 0) return result;
	return t('lookups.add.withMissing', { result, missing: t('lookups.add.missing', { count: r.missing }) });
}

/** deckOptions: General first, then the decks by createdAt (ties: id). */
export function deckOptions(decks: readonly Pick<Deck, 'id' | 'name' | 'createdAt'>[]): { id: string; name: string }[] {
	const sorted = [...decks].sort((a, b) => a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id));
	return [
		{ id: GENERAL_DECK_ID, name: t('entry.study.general') },
		...sorted.map((d) => ({ id: d.id, name: d.name }))
	];
}

/**
 * historyCountText is the live count above the list (#12): how many words
 * the filter shows, against the whole history; '' with no history.
 */
export function historyCountText(shown: number, total: number, filter: HistoryFilter): string {
	if (total === 0) return '';
	if (filter === 'all') return t('lookups.count.all', { count: shown });
	return t('lookups.count.noCard', { count: total, shown });
}
