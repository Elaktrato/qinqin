import { describe, expect, it } from 'vitest';
import {
	courseStartDismissKey,
	isCourseStartDismissed,
	setCourseStartDismissed,
	startWays,
	type StartFacts
} from './startOffer';
import { memoryStorage } from '#lib/testing/context.ts';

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
