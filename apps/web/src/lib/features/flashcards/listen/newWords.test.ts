import { describe, expect, it } from 'vitest';
import type { Course } from '#lib/api/courses.ts';
import type { StarterSetEntry } from '#lib/api/starter.ts';
import { courseNewWords, planNewWordCard, starterNewWords } from './newWords';
import type { NewWord } from './playlist';

const w = (key: string, entryId: number, pin?: string) => ({ key, form: key, entryId, ...(pin ? { pin } : {}) });

const course = {
	id: 'zh.HSK',
	title: { en: 'Chinese' },
	sections: [
		{ units: [{ words: [w('a', 1), w('b', 2)] }, { words: [w('c', 3, 'c|pin'), w('a2', 1)] }] },
		{ units: [{ words: [w('d', 4), w('e', 5), w('f', 6)] }] }
	]
} as unknown as Course;

const none = { carded: new Set<number>(), known: new Set<number>() };

describe('courseNewWords', () => {
	it('takes the next words in path order, each entry once, into the course deck', () => {
		const got = courseNewWords(course, { met: ['a'], known: [] }, none, 3);
		expect(got.map((x) => x.entryId)).toEqual([2, 3, 4]);
		expect(got[1].pin).toBe('c|pin');
		expect(got[0].deck).toEqual({ id: 'd-course-zh-hsk', name: 'Chinese', source: 'course' });
	});

	it('leaves out words met, skipped as known, carded or marked known', () => {
		const taken = { carded: new Set([4]), known: new Set([5]) };
		const got = courseNewWords(course, { met: ['b'], known: ['c'] }, taken, 5);
		expect(got.map((x) => x.entryId)).toEqual([1, 6]);
	});

	it('answers nothing when the course is done', () => {
		expect(courseNewWords(course, { met: ['a', 'b', 'c', 'a2', 'd', 'e', 'f'], known: [] }, none, 3)).toEqual([]);
	});
});

describe('starterNewWords', () => {
	const entry = (id: number, reading = '', kind = 'word'): StarterSetEntry =>
		({ id, kind, written: `s${id}`, reading, gloss: '', pictureConcept: '' }) as unknown as StarterSetEntry;

	it('takes the set in its order into the Starter deck, without carded or known words', () => {
		const set = { language: 'de', name: 'Starter', entries: [entry(1), entry(2, 'r2'), entry(3), entry(4)] };
		const got = starterNewWords(set, { carded: new Set([1]), known: new Set([3]) }, 2);
		expect(got.map((x) => x.entryId)).toEqual([2, 4]);
		expect(got[0].pin).toBe('r2');
		expect(got[0].deck).toEqual({ id: 'd-starter-de', name: 'Starter', source: 'starter' });
	});

	it('marks a character entry, whose card gets no companions', () => {
		const set = { language: 'zh', name: 'Starter', entries: [entry(1, '', 'character'), entry(2)] };
		const got = starterNewWords(set, none, 2);
		expect(got[0].entryKind).toBe('character');
		expect(got[1].entryKind).toBeUndefined();
	});
});

describe('planNewWordCard', () => {
	const now = new Date('2026-12-25T09:00:00Z');
	const starter: NewWord = {
		entryId: 1,
		written: '猫',
		pin: 'māo',
		deck: { id: 'd-starter-zh', name: 'Starter', source: 'starter' }
	};
	const lesson: NewWord = {
		entryId: 2,
		written: '狗',
		deck: { id: 'd-course-zh', name: 'Chinese', source: 'course' }
	};

	it('makes the Starter deck, studied in set order, and a new card pinned to its reading', () => {
		const plan = planNewWordCard({ decks: [], cards: [] }, [], starter, now);
		expect(plan.deck).toMatchObject({ id: 'd-starter-zh', name: 'Starter' });
		expect(plan.settings?.newOrder).toEqual({ by: 'added' });
		expect(plan.writes).toHaveLength(1);
		expect(plan.writes[0]).toMatchObject({ kind: 'vocab', entryId: 1, reading: 'māo', deckIds: ['d-starter-zh'] });
	});

	it('leaves a course deck with the default order', () => {
		const plan = planNewWordCard({ decks: [], cards: [] }, [], lesson, now);
		expect(plan.deck).toMatchObject({ id: 'd-course-zh' });
		expect(plan.settings).toBeUndefined();
	});

	it('writes nothing for a word marked known meanwhile', () => {
		const plan = planNewWordCard({ decks: [], cards: [] }, [2], lesson, now);
		expect(plan.writes).toEqual([]);
		expect(plan.known).toBe(1);
	});

	it('joins a card the word has by now to the deck instead of adding one', () => {
		const card = {
			id: 'c-vocab-2',
			kind: 'vocab' as const,
			entryId: 2,
			deckIds: ['general'],
			createdAt: '2026-12-01T00:00:00Z'
		};
		const deck = { id: 'd-course-zh', name: 'Chinese', createdAt: '2026-12-01T00:00:00Z' };
		const plan = planNewWordCard({ decks: [deck], cards: [card] }, [], lesson, now);
		expect(plan.deck).toBeNull();
		expect(plan.created).toBe(0);
		expect(plan.joined).toBe(1);
		expect(plan.writes[0]).toMatchObject({ id: 'c-vocab-2', deckIds: ['general', 'd-course-zh'] });
	});

	it('marks the card of a character entry, so no sentence or tone companions follow', () => {
		const plan = planNewWordCard({ decks: [], cards: [] }, [], { ...starter, entryKind: 'character' }, now);
		expect(plan.writes[0].entryKind).toBe('character');
		expect(planNewWordCard({ decks: [], cards: [] }, [], starter, now).writes[0].entryKind).toBeUndefined();
	});
});
