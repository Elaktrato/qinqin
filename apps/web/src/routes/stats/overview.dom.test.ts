// Progress → Overview (#363, Progress board): the donut on the map's set with three numbers, reviews as a line, time
// this week by area and the month as dots; each chart is named in words.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/stats/loadOverview.ts', () => ({ loadOverview: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));

import { loadOverview, type OverviewView } from '#lib/stats/loadOverview.ts';
import { monthDays } from '#lib/stats/overview.ts';
import Page from './+page.svelte';

let ctx: TestContext = testContext();

function view(over: Partial<OverviewView> = {}): OverviewView {
	const series = Array.from({ length: 30 }, (_, i) => ({
		day: `2026-11-${String(i + 1).padStart(2, '0')}`,
		count: i === 29 ? 0 : i % 5,
		today: i === 29
	}));
	return {
		workspaceId: 1,
		today: '2026-12-03',
		numbers: { streak: 12, wordsKnown: 1284, recall: { share: 0.91, base: 400 }, studiedSeconds: 0 },
		reviews: { series, average: 2 },
		recallByKind: [
			{ kind: 'vocab', share: 0.92, base: 140 },
			{ kind: 'listening', share: null, base: 4 }
		],
		known: {
			start: 1150,
			points: [
				{ monday: '2026-11-24', count: 1200, current: false },
				{ monday: '2026-12-01', count: 1284, current: true }
			]
		},
		donut: {
			label: 'HSK 1–3',
			stats: {
				total: 900,
				learned: 238,
				byStage: { none: 230, new: 41, learning: 96, young: 121, mature: 174, mastered: 238 }
			}
		},
		week: {
			areas: [
				{ area: 'flashcards', seconds: 7080 },
				{ area: 'reading', seconds: 3840 }
			],
			total: 10_920
		},
		month: {
			month: '2026-12',
			cells: monthDays({
				month: '2026-12',
				today: '2026-12-03',
				markOf: (d) => ({ vacation: false, share: d === '2026-12-02' ? 0 : 1, done: d !== '2026-12-02' })
			}),
			line: { done: 2, of: 3 },
			goal: true
		},
		activityFailed: false,
		...over
	};
}

beforeEach(() => {
	ctx = testContext();
	ctx.session.features.set({
		list: [
			{ id: 'stats', enabled: true },
			{ id: 'flashcards', enabled: true }
		],
		status: 'ready'
	});
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1', settings: {} } as never });
	vi.mocked(loadOverview).mockResolvedValue(view());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	localStorage.clear();
});

describe('Progress → Overview', () => {
	it('the donut opens the map and says its numbers in words; beside it streak, words known and recall', async () => {
		render(Page, { context: ctx.context });
		const donut = await screen.findByRole('link', {
			name: 'Characters: 412 of 900 in HSK 1–3 at Mature or better. Open the map'
		});
		expect(donut.getAttribute('href')).toBe('/stats/characters');
		expect(screen.getByText('Characters · HSK 1–3')).toBeTruthy();
		const terms = [...document.querySelectorAll('dl div')].map((d) => [
			d.querySelector('dt')?.textContent,
			d.querySelector('dd')?.textContent
		]);
		expect(terms).toEqual([
			['Day streak', '12 days'],
			['Words known', '1,284'],
			['Recall, last 30 days', '91%']
		]);
	});

	it('reviews as a named line with its average; time this week by area with its legend; the month as dots', async () => {
		render(Page, { context: ctx.context });
		expect(
			await screen.findByRole('img', { name: 'Reviews a day over the last 30 days, from 0 to 4, 2 on average' })
		).toBeTruthy();
		expect(screen.getByText('Last 30 days · 2 a day on average')).toBeTruthy();
		expect(screen.getByRole('link', { name: '3 h 02 min · your week' }).getAttribute('href')).toBe('/stats/week');
		const legend = screen.getByRole('list', { name: 'Time this week by area' });
		expect([...legend.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'Flashcards 1 h 58 min',
			'Reading 1 h 04 min'
		]);
		expect(screen.getByRole('img', { name: 'December: Goal met on 2 of 3 days' })).toBeTruthy();
	});

	it('time this week switches between a bar and a pie, keeps its legend and remembers the choice', async () => {
		const { container } = render(Page, { context: ctx.context });
		const choice = await screen.findByRole('radiogroup', { name: 'Show time as' });
		expect(choice).toBeTruthy();
		expect(container.querySelector('.share .bar')).toBeTruthy();
		expect(container.querySelector('.share .disc')).toBeNull();
		await fireEvent.click(screen.getByRole('radio', { name: 'Pie' }));
		expect(container.querySelector('.share .bar')).toBeNull();
		const disc = container.querySelector('.share .disc')!;
		expect(disc.getAttribute('aria-hidden')).toBe('true');
		expect(disc.querySelectorAll('.slice')).toHaveLength(2);
		expect(screen.getByRole('list', { name: 'Time this week by area' }).querySelectorAll('li')).toHaveLength(2);
		cleanup();
		const again = render(Page, { context: ctx.context });
		expect((await screen.findByRole('radio', { name: 'Pie' })).getAttribute('aria-checked')).toBe('true');
		expect(again.container.querySelector('.share .disc')).toBeTruthy();
	});

	it('flashcards off: no reviews line and no numbers; not Han: no donut', async () => {
		vi.mocked(loadOverview).mockResolvedValue(
			view({ numbers: null, reviews: null, recallByKind: null, known: null, donut: null })
		);
		render(Page, { context: ctx.context });
		await screen.findByRole('img', { name: /December/ });
		expect(screen.queryByRole('heading', { name: 'Reviews' })).toBeNull();
		expect(screen.queryByRole('heading', { name: 'Recall by card type' })).toBeNull();
		expect(screen.queryByRole('heading', { name: 'Words known over time' })).toBeNull();
		expect(screen.queryByRole('link', { name: /Open the map/ })).toBeNull();
	});

	it('recall by card type as bars with their reviews; too few reviews say so instead of a share', async () => {
		render(Page, { context: ctx.context });
		const heading = await screen.findByRole('heading', { name: 'Recall by card type' });
		const rows = [...heading.closest('section')!.querySelectorAll('.bar-row')].map((r) =>
			r.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(rows).toEqual(['Vocab 92% · 140 reviews', 'Listening 4 reviews, too few for a figure']);
	});

	it('no repeat reviews: recall by card type says so', async () => {
		vi.mocked(loadOverview).mockResolvedValue(view({ recallByKind: [] }));
		render(Page, { context: ctx.context });
		expect(await screen.findByText('No repeat reviews in the last 30 days')).toBeTruthy();
	});

	it('words known over time as a named line with the gain over the weeks', async () => {
		render(Page, { context: ctx.context });
		expect(
			await screen.findByRole('img', {
				name: 'Words known at the end of each of the last 2 weeks, from 1,200 to 1,284'
			})
		).toBeTruthy();
		expect(screen.getByText('Last 2 weeks · +134 words')).toBeTruthy();
	});

	it('no word known at any point says so instead of a flat line', async () => {
		const points = view().known!.points.map((p) => ({ ...p, count: 0 }));
		vi.mocked(loadOverview).mockResolvedValue(view({ known: { start: 0, points } }));
		render(Page, { context: ctx.context });
		expect(await screen.findByText('No words known yet')).toBeTruthy();
		expect(screen.queryByRole('img', { name: /Words known at the end/ })).toBeNull();
	});

	it('no reviews in 30 days says so instead of a flat line; a failed activity read is said quietly', async () => {
		const empty = view().reviews!.series.map((d) => ({ ...d, count: 0 }));
		vi.mocked(loadOverview).mockResolvedValue(
			view({ reviews: { series: empty, average: 0 }, activityFailed: true })
		);
		render(Page, { context: ctx.context });
		expect(await screen.findByText('No reviews in the last 30 days')).toBeTruthy();
		expect(screen.getByText('Reading time and the month’s activity could not be loaded.')).toBeTruthy();
	});

	it('with no workspace it says how to choose one', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		render(Page, { context: ctx.context });
		expect(await screen.findByText('Choose a workspace in the header to see your progress.')).toBeTruthy();
		expect(loadOverview).not.toHaveBeenCalled();
	});
});
