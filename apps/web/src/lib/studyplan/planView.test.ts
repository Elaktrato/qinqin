import { describe, expect, it } from 'vitest';
import { shareStarted, weekCells } from './planView';

describe('shareStarted', () => {
	it('is the share of the target items started', () => {
		expect(shareStarted({ total: 1000, remaining: 360 })).toBeCloseTo(0.64);
		expect(shareStarted({ total: 0, remaining: 0 })).toBe(1);
	});
});

describe('weekCells', () => {
	it('draws Monday to Sunday: a studied day full, today ringed, days to come empty, vacation an outline', () => {
		const cells = weekCells({
			monday: '2026-11-16',
			today: '2026-11-19',
			studied: { '2026-11-16': 3, '2026-11-18': 1 },
			vacation: [{ start: '2026-11-17', end: '2026-11-17' }]
		});
		expect(cells.map((c) => [c.day, c.share, c.today, c.future, c.vacation])).toEqual([
			['2026-11-16', 1, false, false, false],
			['2026-11-17', 0, false, false, true],
			['2026-11-18', 1, false, false, false],
			['2026-11-19', 0, true, false, false],
			['2026-11-20', 0, false, true, false],
			['2026-11-21', 0, false, true, false],
			['2026-11-22', 0, false, true, false]
		]);
	});
});
