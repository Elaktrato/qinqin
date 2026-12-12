// The plan's two offers (#226, contract studyplan/ "Adjusting"): use the words a day as the daily goal, raise the
// workspace's new-card limit. Each is only a suggestion; the page asks before it writes.

import { describe, expect, it } from 'vitest';

import { goalOffer, limitOffer } from './offers';
import type { PlanPace } from './pace';

function pace(perDay: number | null, status: PlanPace['status'] = 'on-track'): Pick<PlanPace, 'status' | 'words'> {
	return { status, words: { left: 100, perDay, perWeek: perDay === null ? null : perDay * 7 } };
}

describe('goalOffer', () => {
	it('offers the words a day as a flashcards:new goal', () => {
		expect(goalOffer(pace(12), null, true)).toEqual({ metric: 'flashcards:new', target: 12 });
		expect(goalOffer(pace(12), { metric: 'activity:review', target: 50 }, true)).toEqual({
			metric: 'flashcards:new',
			target: 12
		});
		expect(goalOffer(pace(12), { metric: 'flashcards:new', target: 10 }, true)).toEqual({
			metric: 'flashcards:new',
			target: 12
		});
	});

	it('offers nothing when the goal is already that, without flashcards, a newer goal row, or no pace', () => {
		expect(goalOffer(pace(12), { metric: 'flashcards:new', target: 12 }, true)).toBeNull();
		expect(goalOffer(pace(12), null, false)).toBeNull();
		expect(goalOffer(pace(12), 'newer', true)).toBeNull();
		expect(goalOffer(pace(0), null, true)).toBeNull();
		expect(goalOffer(pace(null, 'passed'), null, true)).toBeNull();
		expect(goalOffer(pace(3, 'reached'), null, true)).toBeNull();
	});

	it('caps the target at the goal maximum', () => {
		expect(goalOffer(pace(12000, 'behind'), null, true)).toEqual({ metric: 'flashcards:new', target: 9999 });
	});
});

describe('limitOffer', () => {
	it('offers to raise a limit below the words a day', () => {
		expect(limitOffer(pace(30), 20)).toBe(30);
	});

	it('offers nothing for an unlimited or high enough limit, or no pace', () => {
		expect(limitOffer(pace(30), null)).toBeNull();
		expect(limitOffer(pace(20), 20)).toBeNull();
		expect(limitOffer(pace(12), 20)).toBeNull();
		expect(limitOffer(pace(null, 'passed'), 5)).toBeNull();
		expect(limitOffer(pace(30, 'reached'), 5)).toBeNull();
	});

	it('caps the limit at the limits maximum', () => {
		expect(limitOffer(pace(12000, 'behind'), 20)).toBe(9999);
	});
});
