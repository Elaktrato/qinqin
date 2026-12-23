// What the card browser prints (#305): labels of states, kinds and columns,
// the due, interval and level texts, the toast after a bulk action. Every
// string comes from the catalogue; numbers and dates from lib/i18n/format.
// Pure apart from the catalogue.

import { formatDay, formatNumber, formatRelative } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import { addDays, daysBetweenDates } from '#lib/time/studyDay.ts';
import { GENERAL_DECK_ID, type StudyCardKind } from '#lib/studycore/types.ts';
import type { BulkChange } from '../commands/bulk';
import type { BrowseRow } from './browseRows';
import type { DecksSnapshot } from '../decks/decksData.svelte';
import { flashcardsHref } from '../route';
import { writeQuery, type BrowseQuery, type BrowseState, type QueryEnv, type SortKey } from './query';

/** The card browser's label of a card state. */
export function stateLabel(state: BrowseState): string {
	switch (state) {
		case 'new':
			return t('flashcards.browse.state.new');
		case 'learning':
			return t('flashcards.browse.state.learning');
		case 'review':
			return t('flashcards.browse.state.review');
		case 'due':
			return t('flashcards.browse.state.due');
		case 'suspended':
			return t('flashcards.browse.state.suspended');
		case 'buried':
			return t('flashcards.browse.state.buried');
	}
}

/** The label of a card kind. */
export function kindLabel(kind: StudyCardKind): string {
	switch (kind) {
		case 'vocab':
			return t('study.cardType.vocab');
		case 'sentence':
			return t('study.cardType.sentence');
		case 'writing':
			return t('study.cardType.writing');
		case 'tone':
			return t('study.cardType.tone');
		case 'reverse':
			return t('study.cardType.reverse');
		case 'cloze':
			return t('study.cardType.cloze');
		case 'read':
			return t('study.cardType.read');
		case 'listening':
			return t('study.cardType.listening');
		case 'dictation':
			return t('study.cardType.dictation');
		case 'speaking':
			return t('study.cardType.speaking');
	}
}

/** The card browser's column header for a sort key. */
export function columnLabel(key: SortKey): string {
	switch (key) {
		case 'added':
			return t('flashcards.browse.col.added');
		case 'written':
			return t('flashcards.browse.col.written');
		case 'reading':
			return t('flashcards.browse.col.reading');
		case 'kind':
			return t('flashcards.browse.col.kind');
		case 'deck':
			return t('flashcards.browse.col.deck');
		case 'due':
			return t('flashcards.browse.col.due');
		case 'interval':
			return t('flashcards.browse.col.interval');
		case 'lapses':
			return t('flashcards.browse.col.lapses');
		case 'last':
			return t('flashcards.browse.col.last');
		case 'level':
			return t('flashcards.browse.col.level');
		case 'tags':
			return t('flashcards.browse.col.tags');
	}
}

/** levelLabel: "HSK 3.0 · 2" from `HSK 3.0:2`. */
export function levelLabel(level: string): string {
	const at = level.lastIndexOf(':');
	return at < 0 ? level : t('flashcards.browse.level', { scheme: level.slice(0, at), level: level.slice(at + 1) });
}

export interface DayEnv {
	today: string;
	dayOf: (ms: number) => string;
}

/** dueText: "today", "in 3 days", "2 days ago"; "New" for a card without a schedule. */
export function dueText(row: BrowseRow, env: DayEnv): string {
	if (row.dueMs === null) return t('flashcards.browse.state.new');
	return formatRelative(daysBetweenDates(env.today, env.dayOf(row.dueMs)), 'day', 'auto');
}

/** intervalText: the gap from the last review to the due time, in the largest fitting unit. */
export function intervalText(days: number | null): string {
	if (days === null) return '';
	const unit = (n: number, u: string): string =>
		formatNumber(n, { style: 'unit', unit: u, unitDisplay: 'short', maximumFractionDigits: 0 });
	if (days < 1) return unit(Math.max(1, Math.round(days * 24)), 'hour');
	if (days < 31) return unit(Math.round(days), 'day');
	if (days < 365) return unit(Math.round(days / 30.4), 'month');
	return formatNumber(days / 365, { style: 'unit', unit: 'year', unitDisplay: 'short', maximumFractionDigits: 1 });
}

/** lastText: the learner day of the last review, or '' when never reviewed. */
export function lastText(row: BrowseRow, env: DayEnv): string {
	return row.lastMs === null ? '' : formatDay(env.dayOf(row.lastMs), { dateStyle: 'medium' });
}

/** doneText: the toast after a bulk action on `count` cards. */
export function doneText(change: BulkChange, count: number, deckName: string): string {
	switch (change.type) {
		case 'move':
			return t('flashcards.browse.done.moved', { count, deck: deckName });
		case 'suspend':
			return t('flashcards.browse.done.suspended', { count });
		case 'unsuspend':
			return t('flashcards.browse.done.unsuspended', { count });
		case 'reset':
			return t('flashcards.browse.done.reset', { count });
		case 'tag':
			return t('flashcards.browse.done.tagged', { count, tag: change.tag.trim() });
		case 'untag':
			return t('flashcards.browse.done.untagged', { count, tag: change.tag.trim() });
		case 'delete':
			return t('flashcards.browse.done.deleted', { count });
		case 'rest':
			return t('flashcards.rescue.done.rested', { count, day: formatDay(addDays(change.until, 1)) });
		case 'restart':
			return t('flashcards.rescue.done.restarted', { count });
	}
}

/** gradeLabel: the grade buttons' names. */
export function gradeLabel(grade: number): string {
	switch (grade) {
		case 1:
			return t('study.grade.again');
		case 2:
			return t('study.grade.hard');
		case 3:
			return t('study.grade.good');
		default:
			return t('study.grade.easy');
	}
}

/** The dialogs of the bulk bar (and saving a filter). */
export type DialogKind = 'move' | 'tag' | 'untag' | 'reset' | 'delete' | 'save';

/** The title of a bulk dialog for `count` cards. */
export function dialogTitle(kind: DialogKind, count: number): string {
	switch (kind) {
		case 'move':
			return t('flashcards.browse.move.title', { count });
		case 'tag':
			return t('flashcards.browse.tag.addTitle', { count });
		case 'untag':
			return t('flashcards.browse.tag.removeTitle', { count });
		case 'reset':
			return t('flashcards.browse.reset.title');
		case 'delete':
			return t('flashcards.browse.delete.title', { count });
		case 'save':
			return t('flashcards.browse.saved.saveTitle');
	}
}

/** The confirm button's label of a bulk dialog. */
export function dialogConfirm(kind: DialogKind, count: number): string {
	switch (kind) {
		case 'move':
			return t('flashcards.browse.move.confirm');
		case 'tag':
			return t('flashcards.browse.tag.add');
		case 'untag':
			return t('flashcards.browse.tag.remove');
		case 'reset':
			return t('flashcards.browse.reset.confirm', { count });
		case 'delete':
			return t('flashcards.browse.delete.confirm', { count });
		case 'save':
			return t('common.action.save');
	}
}

/** The distinct tags of the cards (one spelling per tag, ignoring case), sorted ignoring case. */
export function distinctTags(cards: readonly { tags?: readonly string[] }[]): string[] {
	const out = new Map<string, string>();
	for (const card of cards)
		for (const tag of card.tags ?? []) if (!out.has(tag.toLowerCase())) out.set(tag.toLowerCase(), tag);
	return [...out.values()].sort((a, b) => a.toLowerCase().localeCompare(b.toLowerCase()));
}

/** The distinct tags of the chosen cards among `rows` (one spelling per tag), sorted. */
export function chosenTagsOf(rows: readonly BrowseRow[], chosen: readonly string[]): string[] {
	const ids = new Set(chosen);
	const out = new Map<string, string>();
	for (const row of rows)
		if (ids.has(row.card.id)) for (const tag of row.card.tags ?? []) out.set(tag.toLowerCase(), tag);
	return [...out.values()].sort();
}

/** The browser's address for a query and an open card (`card=<id>`), or none. */
export function browseHref(q: BrowseQuery, card: string | null): string {
	const params = new URLSearchParams(writeQuery(q));
	if (card !== null) params.set('card', card);
	const s = params.toString();
	return `${flashcardsHref({ view: 'cards' })}${s === '' ? '' : `?${s}`}`;
}

/** The filters' view of a loaded workspace: its clock, its study day and the deck names. */
export function queryEnv(data: DecksSnapshot, deckName: (id: string) => string): QueryEnv {
	return {
		now: data.now.getTime(),
		today: data.ctx.day.dayOf(data.now.getTime()),
		dayOf: (ms: number) => data.ctx.day.dayOf(ms),
		vacationToday: data.ctx.vacationToday,
		deckName
	};
}

/** The day texts' view of the filters' env: before a load, every day is unknown. */
export function dayEnvOf(env: QueryEnv | null): { today: string; dayOf: (ms: number) => string } {
	return env === null ? { today: '', dayOf: (ms: number) => String(ms) } : { today: env.today, dayOf: env.dayOf };
}

/** The decks a card can be in or moved to: General first, then the workspace's decks. */
export function deckChoices(decks: readonly { id: string; name: string }[]): { id: string; name: string }[] {
	return [
		{ id: GENERAL_DECK_ID, name: t('flashcards.deck.general') },
		...decks.map((d) => ({ id: d.id, name: d.name }))
	];
}
