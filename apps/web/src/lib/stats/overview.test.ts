import { describe, expect, it } from 'vitest';
import type { GoalDay } from '#lib/goals/progress.ts';
import { dayMark, monthDays, monthLine, reviewAverage, weekTime } from '#lib/stats/overview.ts';

describe('reviewAverage', () => {
	it('the mean over every day of the window, rounded; none is 0', () => {
		expect(reviewAverage([{ count: 10 }, { count: 0 }, { count: 21 }])).toBe(10);
		expect(reviewAverage([{ count: 1 }, { count: 2 }])).toBe(2);
		expect(reviewAverage([])).toBe(0);
	});
});

describe('weekTime', () => {
	const seconds = (table: Record<string, number>) => (day: string) => table[day] ?? 0;

	it('Monday through today, flashcards then reading, an area with no time left out', () => {
		const time = weekTime({
			monday: '2026-11-30',
			today: '2026-12-02',
			flashSeconds: seconds({ '2026-11-29': 999, '2026-11-30': 600, '2026-12-02': 300, '2026-12-03': 999 }),
			readSeconds: seconds({ '2026-12-01': 1200 })
		});
		expect(time.areas).toEqual([
			{ area: 'flashcards', seconds: 900 },
			{ area: 'reading', seconds: 1200 }
		]);
		expect(time.total).toBe(2100);

		const flashOnly = weekTime({
			monday: '2026-11-30',
			today: '2026-11-30',
			flashSeconds: () => 60,
			readSeconds: () => 0
		});
		expect(flashOnly.areas).toEqual([{ area: 'flashcards', seconds: 60 }]);
	});
});

const goal = (status: GoalDay['status'], fraction: number): GoalDay => ({
	day: '2026-12-01',
	status,
	metric: 'flashcards:new',
	target: 10,
	amount: 0,
	fraction,
	unavailable: false
});

describe('dayMark', () => {
	it('a goal day: its share of the goal; met only when met', () => {
		expect(dayMark({ goal: goal('met', 1), points: 0, vacation: false })).toEqual({
			vacation: false,
			share: 1,
			done: true
		});
		expect(dayMark({ goal: goal('missed', 0.4), points: 9, vacation: false })).toEqual({
			vacation: false,
			share: 0.4,
			done: false
		});
		expect(dayMark({ goal: goal('open', 0.25), points: 9, vacation: false })).toEqual({
			vacation: false,
			share: 0.25,
			done: false
		});
	});

	it('no goal that day: the activity level of its points, studied when it has any', () => {
		expect(dayMark({ goal: goal('none', 0), points: 0, vacation: false })).toEqual({
			vacation: false,
			share: 0,
			done: false
		});
		expect(dayMark({ goal: null, points: 1, vacation: false })).toEqual({
			vacation: false,
			share: 0.25,
			done: true
		});
		expect(dayMark({ goal: null, points: 7, vacation: false })).toEqual({ vacation: false, share: 1, done: true });
	});

	it('a vacation day is neither studied nor missed', () => {
		expect(dayMark({ goal: goal('vacation', 0), points: 0, vacation: true })).toEqual({
			vacation: true,
			share: 0,
			done: false
		});
		expect(dayMark({ goal: null, points: 3, vacation: true })).toEqual({ vacation: true, share: 0, done: false });
	});
});

describe('monthDays and monthLine', () => {
	// December 2026 starts on a Tuesday.
	const marks: Record<string, { vacation: boolean; share: number; done: boolean }> = {
		'2026-12-01': { vacation: false, share: 1, done: true },
		'2026-12-02': { vacation: true, share: 0, done: false },
		'2026-12-03': { vacation: false, share: 0.5, done: false }
	};
	const cells = monthDays({
		month: '2026-12',
		today: '2026-12-04',
		markOf: (day) => marks[day] ?? { vacation: false, share: 0, done: false }
	});

	it('Monday first, blank cells before the first and after the last, whole weeks', () => {
		expect(cells.length % 7).toBe(0);
		expect(cells[0]).toEqual({ day: null, future: false, today: false, vacation: false, share: 0, done: false });
		expect(cells[1].day).toBe('2026-12-01');
		expect(cells[1]).toMatchObject({ share: 1, done: true, today: false });
		expect(cells[4]).toMatchObject({ day: '2026-12-04', today: true, future: false });
		expect(cells[5]).toMatchObject({ day: '2026-12-05', future: true, share: 0, done: false });
		expect(cells.filter((c) => c.day !== null)).toHaveLength(31);
	});

	it('the line counts the days so far that are not vacation, and the done ones', () => {
		expect(monthLine(cells)).toEqual({ done: 1, of: 3 });
	});
});
