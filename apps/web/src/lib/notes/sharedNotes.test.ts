import { describe, expect, it } from 'vitest';
import api from '../../../../../docs/contracts/shared-notes/api.json';
import rules from '../../../../../docs/contracts/shared-notes/rules.json';
import { cleanSharedText, copyIntoNote, orderByLocale, SHARED_NOTE_LIMITS, validLanguage } from './sharedNotes';
import type { SharedNote } from '#lib/api/sharedNotes.ts';

// docs/contracts/shared-notes/ (replayed by Go too): the limits, the text and language rules, the interface
// language first and copy into my note; every answer has exactly the members the client's types read.
const keys = (o: object) => Object.keys(o).sort();

describe('shared-notes contract', () => {
	it('limits', () => {
		expect(SHARED_NOTE_LIMITS).toEqual({ maxChars: api.limits.maxChars, maxLanguage: api.limits.maxLanguage });
	});

	it('answers have the members SharedNote reads', () => {
		const members = [
			'id',
			'entryId',
			'text',
			'language',
			'group',
			'allGroups',
			'anonymous',
			'author',
			'mine',
			'votes',
			'voted',
			'hidden',
			'createdAt',
			'updatedAt'
		] satisfies (keyof SharedNote)[];
		for (const n of [...api.list.answer.notes, api.publish.answer, api.publishAllGroups.answer])
			expect(keys(n)).toEqual([...members].sort());
		expect(keys(api.vote.answer)).toEqual(['voted', 'votes']);
	});

	it.each(rules.text)('text %#', (c) => {
		expect(cleanSharedText(c.in)).toBe(c.want);
	});

	it.each(rules.language)('language $in', (c) => {
		expect(validLanguage(c.in)).toBe(c.ok);
	});

	it.each(rules.order)('order for $locale', (c) => {
		const notes = c.in.map((language, id) => ({ id, language }));
		expect(orderByLocale(notes, c.locale).map((n) => n.id)).toEqual(c.want);
	});

	it.each(rules.copy)('copy %#', (c) => {
		expect(copyIntoNote(c.note, c.shared)).toBe(c.want);
	});

	it('the text cap counts code points', () => {
		expect(cleanSharedText('😀'.repeat(1000))).toBe('😀'.repeat(1000));
		expect(cleanSharedText('a'.repeat(1001))).toBeNull();
	});
});
