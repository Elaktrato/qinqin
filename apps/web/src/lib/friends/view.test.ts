import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/friends/api.json';
import { decodeFriends } from '#lib/api/friends.ts';
import { goalBar, sharedLines, titleIn, validMinutes } from './view';

describe('friends view', () => {
	const view = decodeFriends(fx.friends.answer);
	it('words every shared item of the contract, in switch order', () => {
		expect(sharedLines(view.friends[0].shared)).toEqual([
			'12 days in a row, studied today',
			'Chinese: 9 of 15 minutes',
			'This week: 3 days active, 140 reviews, 52 minutes studied',
			'Chinese from zero · First steps (level 1)'
		]);
	});
	it('a friend who shares only the course, without a step yet', () => {
		expect(sharedLines(view.friends[1].shared)).toEqual(['No course yet.']);
	});
	it('a met goal and an empty goal list', () => {
		const s = {
			streak: null,
			week: null,
			course: null,
			goal: {
				workspaces: [
					{
						language: 'ja',
						metric: 'activity:review',
						target: 50,
						amount: 61,
						unit: 'count' as const,
						met: true
					}
				]
			}
		};
		expect(sharedLines(s)).toEqual(['Japanese: 61 of 50, reached']);
		expect(sharedLines({ ...s, goal: { workspaces: [] } })).toEqual(['No goal today.']);
	});
	it('titles fall back to English', () => {
		expect(titleIn({ en: 'Hello', de: 'Hallo' }, 'de')).toBe('Hallo');
		expect(titleIn({ en: 'Hello' }, 'ja')).toBe('Hello');
		expect(titleIn(null)).toBe('');
	});
	it('the goal bar counts both people out of 14 days', () => {
		expect(goalBar(view.friends[0].goal!)).toEqual({ done: 5, of: 14 });
		expect(goalBar(view.friends[1].goal!)).toEqual({ done: 0, of: 14 });
	});
	it('goal minutes are whole numbers from 5 to 240', () => {
		expect(validMinutes(' 20 ')).toBe(20);
		expect(validMinutes('4')).toBeNull();
		expect(validMinutes('241')).toBeNull();
		expect(validMinutes('7.5')).toBeNull();
		expect(validMinutes('')).toBeNull();
	});
});
