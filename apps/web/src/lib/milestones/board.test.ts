import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/milestones/board.json';
import { board, type BoardCourse, type BoardInputs } from './board';
import type { MilestoneFamily } from './catalogue';

interface Case {
	name: string;
	families: string[];
	reached: { id: string; day: string }[];
	totals: BoardInputs['totals'];
	levels: BoardInputs['levels'];
	course: BoardCourse | null;
	expect: unknown;
}

describe('milestones/board.json: the full list', () => {
	it.each(fixture.cases as unknown as Case[])('$name', (c) => {
		const got = board({
			families: new Set(c.families as MilestoneFamily[]),
			reached: c.reached,
			totals: c.totals,
			levels: c.levels,
			course: c.course
		});
		expect({
			reached: got.reached,
			total: got.total,
			areas: got.areas.map(({ area, rows }) => ({
				area,
				rows: rows.map((r) => ({
					key: r.key,
					family: r.family,
					tiers: r.tiers.length,
					reached: r.reached,
					next: r.next?.id ?? null,
					value: r.value,
					share: r.share
				}))
			}))
		}).toEqual(c.expect);
	});

	it('a tier keeps the day it was reached', () => {
		const got = board({
			families: new Set(['journal-entries']),
			reached: [{ id: 'journal-entries:1', day: '2026-12-14' }],
			totals: { 'journal-entries': 1 },
			levels: [],
			course: null
		});
		expect(got.areas[0].rows[0].tiers.slice(0, 2)).toEqual([
			{ id: 'journal-entries:1', threshold: 1, day: '2026-12-14' },
			{ id: 'journal-entries:10', threshold: 10, day: null }
		]);
	});
});
