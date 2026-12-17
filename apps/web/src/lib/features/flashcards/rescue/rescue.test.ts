// Leech rescue's pure rules: the rest, the fresh start, which cards it fits and which characters it adds.
import { describe, expect, it } from 'vitest';
import type { StudyCard } from '#lib/studycore/types.ts';
import { charactersToAdd, rescuedCard, restChange, wordCard } from './rescue';

const leech: StudyCard = {
	id: 'c1',
	kind: 'vocab',
	entryId: 10,
	deckIds: ['general'],
	createdAt: '2026-11-01T00:00:00Z',
	tags: ['hsk', 'Leech'],
	leech: { at: '2026-12-10T08:00:00Z', lapses: 8 }
};

describe('restChange', () => {
	it('rests from today through the last of the days', () => {
		expect(restChange('2026-12-17', 7)).toEqual({ type: 'rest', day: '2026-12-17', until: '2026-12-23' });
		expect(restChange('2026-12-17', 0)).toEqual({ type: 'rest', day: '2026-12-17', until: '2026-12-17' });
	});
});

describe('rescuedCard', () => {
	it('a rest buries the card through its last day and keeps it a leech', () => {
		const next = rescuedCard(leech, restChange('2026-12-17', 3));
		expect(next?.buried).toEqual({ day: '2026-12-17', until: '2026-12-19' });
		expect(next?.tags).toEqual(['hsk', 'Leech']);
		expect(next?.leech).toEqual(leech.leech);
	});

	it('a rest lifts a leech suspension, not one the learner chose', () => {
		const byRule = { ...leech, suspended: { at: '2026-12-10T08:00:00Z', reason: 'leech' } };
		expect(rescuedCard(byRule, restChange('2026-12-17', 3))?.suspended).toBeUndefined();
		const byHand = { ...leech, suspended: { at: '2026-12-10T08:00:00Z', reason: 'manual' } };
		expect(rescuedCard(byHand, restChange('2026-12-17', 3))?.suspended).toEqual(byHand.suspended);
	});

	it('the same rest again changes nothing', () => {
		const rested = rescuedCard(leech, restChange('2026-12-17', 3))!;
		expect(rescuedCard(rested, restChange('2026-12-17', 3))).toBeNull();
	});

	it('starting over resets the schedule, drops the leech tag (any case) and a leech suspension', () => {
		const card = { ...leech, suspended: { at: '2026-12-10T08:00:00Z', reason: 'leech' } };
		const next = rescuedCard(card, { type: 'restart', at: '2026-12-17T09:00:00Z' })!;
		expect(next.reset).toEqual({ at: '2026-12-17T09:00:00Z' });
		expect(next.tags).toEqual(['hsk']);
		expect(next.suspended).toBeUndefined();
		const only = rescuedCard({ ...leech, tags: ['leech'] }, { type: 'restart', at: '2026-12-17T09:00:00Z' })!;
		expect('tags' in only).toBe(false);
	});
});

describe('wordCard', () => {
	it('fits the cards of a dictionary word, not sentences or clozes', () => {
		expect(wordCard({ kind: 'vocab' })).toBe(true);
		expect(wordCard({ kind: 'writing' })).toBe(true);
		expect(wordCard({ kind: 'sentence' })).toBe(false);
		expect(wordCard({ kind: 'cloze' })).toBe(false);
		expect(wordCard({ kind: 'read' })).toBe(false);
	});
});

describe('charactersToAdd', () => {
	const chars = [
		{ id: 1, written: '学' },
		{ id: 2, written: '习' },
		{ id: 1, written: '学' }
	];
	it('lists each character without a card once', () => {
		expect(charactersToAdd(10, '学习', chars, [{ entryId: 2 }])).toEqual([{ id: 1, written: '学' }]);
		expect(charactersToAdd(10, '学习', chars, [])).toEqual([
			{ id: 1, written: '学' },
			{ id: 2, written: '习' }
		]);
	});
	it('a one-character word has none, and never the word itself', () => {
		expect(charactersToAdd(1, '学', [{ id: 1, written: '学' }], [])).toEqual([]);
		// The server lists a one-character word's character as another entry with the same form.
		expect(charactersToAdd(40, '学', [{ id: 1, written: '学' }], [])).toEqual([]);
		expect(charactersToAdd(1, '学习', chars, [])).toEqual([{ id: 2, written: '习' }]);
		// 食べる lists one kanji that is not the word itself.
		expect(charactersToAdd(30, '食べる', [{ id: 3, written: '食' }], [])).toEqual([{ id: 3, written: '食' }]);
	});
});
