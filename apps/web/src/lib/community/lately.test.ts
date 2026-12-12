import { describe, expect, it } from 'vitest';
import type { FeedItem } from '#lib/api/activityFeed.ts';
import type { Challenge } from '#lib/api/challenges.ts';
import { LATELY_MAX, liveChallenge, mergeFeeds } from './lately.ts';

const item = (userId: number, id: string, day: string, username = `u${userId}`): FeedItem => ({
	id,
	userId,
	username,
	kind: 'streak',
	day,
	language: 'zh',
	streak: 30,
	course: null,
	part: null,
	level: null,
	scheme: null,
	deck: null,
	reactions: 0,
	reacted: false
});

describe('Lately: the feeds of the person groups as one list (#364 part 2)', () => {
	it('keeps an item once (the first group it came from), leaves out the person own, newest day first', () => {
		const out = mergeFeeds(
			[
				{ groupId: 1, items: [item(2, 'm:1:a', '2026-12-04'), item(9, 'm:1:mine', '2026-12-05')] },
				{ groupId: 2, items: [item(2, 'm:1:a', '2026-12-04'), item(3, 'm:1:b', '2026-12-05')] }
			],
			9
		);
		expect(out.map((x) => `${x.groupId}:${x.item.userId}:${x.item.id}`)).toEqual(['2:3:m:1:b', '1:2:m:1:a']);
	});
	it('orders a day by name, then the item, and stops at the cap', () => {
		const many = Array.from({ length: LATELY_MAX + 4 }, (_, i) => item(10 + i, `m:${i}`, '2026-12-01'));
		const out = mergeFeeds(
			[{ groupId: 1, items: [item(5, 'x', '2026-12-01', 'Bo'), item(4, 'y', '2026-12-01', 'al'), ...many] }],
			99
		);
		expect(out).toHaveLength(LATELY_MAX);
		expect(out.slice(0, 2).map((x) => x.item.username)).toEqual(['al', 'Bo']);
	});
});

const ch = (over: Partial<Challenge>): Challenge => ({
	id: 1,
	groupId: 1,
	groupName: 'Book club',
	name: 'Reach your unit',
	start: '2026-12-01',
	end: '2026-12-10',
	total: null,
	ranking: false,
	mine: false,
	canDelete: false,
	participants: 3,
	me: null,
	notice: null,
	...over
});

describe('the live challenge card', () => {
	it('shows a running challenge the person takes part in, the one ending first', () => {
		const me = {
			kind: 'reviews' as const,
			workspaceId: 1,
			language: 'zh',
			target: 80,
			course: '',
			unit: '',
			amount: 10,
			met: false
		};
		const list = [
			ch({ id: 1, end: '2026-12-20', me }),
			ch({ id: 2, end: '2026-12-08', me }),
			ch({ id: 3, end: '2026-12-06' }),
			ch({ id: 4, start: '2026-12-01', end: '2026-12-02', me })
		];
		expect(liveChallenge(list, '2026-12-05')?.id).toBe(2);
	});
	it('else a running one of the person groups, else none', () => {
		expect(
			liveChallenge([ch({ id: 3, end: '2026-12-06' }), ch({ id: 5, start: '2026-12-09' })], '2026-12-05')?.id
		).toBe(3);
		expect(liveChallenge([ch({ id: 5, start: '2026-12-09' })], '2026-12-05')).toBeNull();
		expect(liveChallenge([], '2026-12-05')).toBeNull();
	});
});
