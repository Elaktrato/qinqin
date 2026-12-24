// What a "read next" row says and where it leads (#183). Pure, over translated messages.
import { getLanguage, t } from '#lib/i18n/index.ts';
import { formatPercent } from '#lib/i18n/format.ts';
import { titleText } from '#lib/features/courses/roadmap.ts';
import { courseHref } from '#lib/features/courses/route.ts';
import { bookHref } from '../route';
import type { ReadNextCandidate } from './api';
import { READING_LESSON } from './load';
import { oneNewWordIn } from './target';
import type { Band } from './suggest';

const percent = (p: number): string => formatPercent(p / 100);

/** figuresText: "94 % known · 23 new words". */
export function figuresText(c: Pick<ReadNextCandidate, 'percent' | 'newWords'>): string {
	return t('reader.readNext.figures', { percent: percent(c.percent), count: c.newWords });
}

/** whereText: where the text is from — the book's chapter, the graded reader's level, the course unit. */
export function whereText(c: ReadNextCandidate): string {
	switch (c.kind) {
		case 'book': {
			const at = { n: c.book.chapter + 1, total: c.book.chapters };
			const name = c.book.chapterTitle.trim();
			return name && c.book.chapters > 1
				? t('reader.readNext.chapterNamed', { ...at, name })
				: t('reader.readNext.chapter', at);
		}
		case 'graded':
			return t('reader.readNext.graded', { level: c.graded.levelName });
		case 'course':
			return t('reader.readNext.course', { unit: titleText(c.course.unitTitle, getLanguage()) });
	}
}

/** bandText: the label of a row outside the target's band (a fallback list); '' when it is at the target. */
export function bandText(band: Band): string {
	return band === 'hard' ? t('reader.readNext.band.hard') : band === 'easy' ? t('reader.readNext.band.easy') : '';
}

/** reasonText: the one-line reasoning of a target. */
export function reasonText(target: number): string {
	return t('reader.readNext.reason', { percent: percent(target), n: oneNewWordIn(target) });
}

/** fallbackText: the line above a list where nothing is at the target. */
export function fallbackText(target: number): string {
	return t('reader.readNext.fallback', { percent: percent(target) });
}

/** targetLabel: one option of the target select. */
export function targetLabel(target: number): string {
	return t('reader.readNext.targetOption', { percent: percent(target) });
}

/** candidateHref: where a row opens; null for a graded reader not in the library yet (it is added first);
 * a graded book opens at the chapter it is at. */
export function candidateHref(c: ReadNextCandidate): string | null {
	switch (c.kind) {
		case 'book':
			return bookHref(c.book.id, c.book.chapter);
		case 'graded':
			return c.graded.bookId === null ? null : bookHref(c.graded.bookId, c.graded.chapter);
		case 'course':
			return courseHref({ view: 'lesson', course: c.course.id, unit: c.course.unit, lesson: READING_LESSON });
	}
}
