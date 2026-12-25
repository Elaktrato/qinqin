import { describe, expect, it } from 'vitest';
import type { Course } from '#lib/api/courses.ts';
import type { StarterSetEntry } from '#lib/api/starter.ts';
import { courseNewWords, starterNewWords } from './newWords';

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
	const entry = (id: number, reading = ''): StarterSetEntry =>
		({ id, written: `s${id}`, reading, gloss: '', pictureConcept: '' }) as unknown as StarterSetEntry;

	it('takes the set in its order into the Starter deck, without carded or known words', () => {
		const set = { language: 'de', name: 'Starter', entries: [entry(1), entry(2, 'r2'), entry(3), entry(4)] };
		const got = starterNewWords(set, { carded: new Set([1]), known: new Set([3]) }, 2);
		expect(got.map((x) => x.entryId)).toEqual([2, 4]);
		expect(got[0].pin).toBe('r2');
		expect(got[0].deck).toEqual({ id: 'd-starter-de', name: 'Starter', source: 'starter' });
	});
});
