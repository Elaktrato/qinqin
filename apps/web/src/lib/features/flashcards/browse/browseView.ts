// What the card browser prints (#305): labels of states, kinds and columns,
// the due, interval and level texts, the toast after a bulk action. Every
// string comes from the catalogue; numbers and dates from lib/i18n/format.
// Pure apart from the catalogue.

import { formatDay, formatNumber, formatRelative } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import { daysBetweenDates } from '#lib/time/studyDay.ts';
import type { StudyCardKind } from '#lib/studycore/types.ts';
import type { BulkChange } from '../commands/bulk';
import type { BrowseRow } from './browseRows';
import type { BrowseState, SortKey } from './query';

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
	const unit = (n: number, u: string): string => formatNumber(n, { style: 'unit', unit: u, unitDisplay: 'short', maximumFractionDigits: 0 });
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
