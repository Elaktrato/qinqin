import { describe, expect, it } from 'vitest';
import {
	courseStartDismissKey,
	isCourseStartDismissed,
	nextLevelDeck,
	setCourseStartDismissed,
	startWays,
	type StartFacts
} from './startOffer';
import { memoryStorage } from '#lib/testing/context.ts';
import type { Scheme } from '#lib/api/types.ts';

describe('the course start card on Home (#225)', () => {
	it('remembers Not now per workspace on this device; denied storage forgets quietly', () => {
		const storage = memoryStorage();
		expect(isCourseStartDismissed(storage, 4)).toBe(false);
		setCourseStartDismissed(storage, 4);
		expect(isCourseStartDismissed(storage, 4)).toBe(true);
		expect(isCourseStartDismissed(storage, 5)).toBe(false);
		expect(courseStartDismissKey(4)).toBe('qinqin.courseStart.dismissed.4');
		const denied = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			}
		} as unknown as Storage;
		expect(isCourseStartDismissed(denied, 4)).toBe(false);
		expect(() => setCourseStartDismissed(denied, 4)).not.toThrow();
	});
});

describe('the ways to start (#358, StartOffer board)', () => {
	const base: StartFacts = {
		fresh: true,
		course: null,
		courseDismissed: false,
		starterSet: true,
		starterDismissed: false,
		schemes: 1,
		placementDismissed: false
	};

	it('with a course: follow it, the Starter words, find my place, I know some', () => {
		expect(startWays({ ...base, course: { start: '/courses/x', placement: '/courses/x/placement' } })).toEqual([
			'course',
			'starter',
			'check',
			'known'
		]);
		expect(startWays({ ...base, starterSet: false, course: { start: '/courses/x', placement: null } })).toEqual([
			'course',
			'known'
		]);
	});

	it('a course stands for the start: once Not now was said for it, nothing (the older offers stay away too)', () => {
		expect(startWays({ ...base, course: { start: '/c', placement: null }, courseDismissed: true })).toEqual([]);
	});

	it('without a course: the Starter words and the levels, each until its own Not now', () => {
		expect(startWays(base)).toEqual(['starter', 'known']);
		expect(startWays({ ...base, starterDismissed: true })).toEqual(['known']);
		expect(startWays({ ...base, schemes: 0 })).toEqual(['starter']);
		expect(startWays({ ...base, starterSet: false, schemes: 0 })).toEqual([]);
	});

	it('after Setup asked where the workspace starts, only how to start is left (no second "where" question)', () => {
		const asked = { ...base, askedInSetup: true };
		expect(startWays({ ...asked, course: { start: '/c', placement: '/c/placement' } })).toEqual([
			'course',
			'starter'
		]);
		expect(startWays(asked)).toEqual(['starter']);
		expect(startWays({ ...asked, starterSet: false })).toEqual([]);
	});

	it('nothing once the workspace has anything', () => {
		expect(startWays({ ...base, fresh: false, course: { start: '/c', placement: null } })).toEqual([]);
		expect(startWays({ ...base, fresh: false })).toEqual([]);
	});
});

describe('after levels were declared known (usability run 2: "I know up to N4")', () => {
	const jlpt = {
		id: 3,
		name: 'JLPT',
		unit: 'word',
		language: 'ja',
		packId: 'jlpt-words',
		levels: [
			{ id: 15, name: 'N1', ord: 5 },
			{ id: 11, name: 'N5', ord: 1 },
			{ id: 12, name: 'N4', ord: 2 },
			{ id: 13, name: 'N3', ord: 3 },
			{ id: 14, name: 'N2', ord: 4 }
		]
	} as unknown as Scheme;
	const mark = (scope: string, createdAt: string, source: 'range' | 'placement' = 'range') => ({
		createdAt,
		batch: { id: createdAt, source, scope }
	});

	it('names the deck of the level after the latest declared one', () => {
		expect(nextLevelDeck([mark('JLPT · N5', 'a'), mark('JLPT · N4', 'b')], [jlpt], 'ja')).toEqual({
			scheme: 'JLPT',
			level: 'N3',
			href: '/flashcards/system/level/jlpt-words/N3'
		});
	});

	it('none after the last level, for another language, an unknown list or nothing declared', () => {
		expect(nextLevelDeck([mark('JLPT · N1', 'a')], [jlpt], 'ja')).toBeNull();
		expect(nextLevelDeck([mark('JLPT · N4', 'a')], [jlpt], 'zh')).toBeNull();
		expect(nextLevelDeck([mark('HSK · 2', 'a')], [jlpt], 'ja')).toBeNull();
		expect(nextLevelDeck(undefined, [jlpt], 'ja')).toBeNull();
	});

	const facts: StartFacts = {
		fresh: false,
		course: { start: '/c', placement: '/c/placement' },
		courseDismissed: false,
		starterSet: true,
		starterDismissed: false,
		schemes: 1,
		placementDismissed: false,
		askedInSetup: true,
		declared: { next: { scheme: 'JLPT', level: 'N3', href: '/n3' } }
	};

	it('offers the next level and the place in the course, never the course from its first sounds', () => {
		expect(startWays(facts)).toEqual(['next', 'check']);
		expect(startWays({ ...facts, course: { start: '/c', placement: null } })).toEqual(['next']);
		expect(startWays({ ...facts, declared: { next: null } })).toEqual(['check']);
		expect(startWays({ ...facts, course: null, declared: { next: null } })).toEqual([]);
	});

	it('nothing after Not now', () => {
		expect(startWays({ ...facts, placementDismissed: true })).toEqual([]);
		expect(startWays({ ...facts, courseDismissed: true })).toEqual([]);
	});
});
