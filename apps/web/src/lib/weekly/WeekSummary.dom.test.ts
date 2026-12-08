import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ActivitySource } from '#lib/api/stats.ts';
import type { WeekView } from './loadWeek';
import type { WeekSummary as Summary } from './summary';
import WeekSummary from './WeekSummary.svelte';
import { weekRangeShort } from './weekText';
import weekStripSource from './WeekStrip.svelte?raw';
import weekSummarySource from './WeekSummary.svelte?raw';

function summary(over: Partial<Summary> = {}): Summary {
	return {
		monday: '2026-11-16',
		today: '2026-11-18',
		inProgress: true,
		compareThrough: '2026-11-11',
		rows: [
			{ key: 'reviews', value: 12, previous: 7, unit: 'count' },
			{ key: 'newCards', value: 1, previous: 1, unit: 'count' },
			{ key: 'studyTime', value: 600, previous: 60, unit: 'seconds' },
			{ key: 'reading', value: 0, previous: 0, unit: 'seconds' },
			{ key: 'journal', value: 2, previous: 1, unit: 'count' }
		],
		days: Array.from({ length: 7 }, (_, i) => ({
			date: `2026-11-${16 + i}`,
			state: i < 3 ? ('active' as const) : ('upcoming' as const),
			reviews: i < 3 ? 4 : null,
			points: i < 3 ? 4 : null
		})),
		previousDays: Array.from({ length: 7 }, (_, i) => ({
			date: `2026-11-${9 + i}`,
			state: 'inactive' as const,
			reviews: 0,
			points: 0
		})),
		daysActive: { active: 3, of: 3, localOnly: false },
		streak: 4,
		mature: { value: 2, previous: 0 },
		characters: null,
		goal: null,
		otherGoals: [],
		allVacation: false,
		nothingToCompare: false,
		...over
	};
}
const journal: ActivitySource = {
	type: 'journal',
	feature: 'journal',
	unit: 'count'
};
const view = (
	over: Partial<Summary> = {},
	activityError: string | null = null,
	sources: ActivitySource[] = [journal]
): WeekView => ({ summary: summary(over), sources, activityError });

const labels = (container: HTMLElement, selector = '.stats .stat .label'): string[] =>
	[...container.querySelectorAll(selector)].map((el) => el.textContent?.trim() ?? '');

afterEach(() => cleanup());

describe('WeekSummary on Home', () => {
	it('keeps the rows, the trend arrows and the strip', () => {
		const { container } = render(WeekSummary, { view: view() });
		expect(labels(container, 'dl dt')).toEqual(['Reviews', 'New cards', 'Study time', 'Days active', 'Streak']);
		expect(container.querySelectorAll('ol > li')).toHaveLength(7);
		expect(container.querySelector('.stats')).toBeNull();
		expect(container.querySelector('.week-bars')).toBeNull();
		expect(container.querySelector('.milestone-line')).toBeNull();
	});

	it('has no bordered pill and no weight above 600 (source check)', () => {
		// WeekStrip is part of the compact layout; every checked file must
		// really have a style block (an absent one would make the slice empty).
		for (const [name, source] of [
			['WeekSummary', weekSummarySource],
			['WeekStrip', weekStripSource]
		]) {
			expect(source, `${name} has a <style> block`).toContain('<style>');
			const css = source.slice(source.indexOf('<style>'));
			expect(css).not.toMatch(/border-radius:\s*999px/);
			expect(css).not.toMatch(/font-weight:\s*(bold|[7-9]00|6[1-9]\d)/);
		}
	});
});
