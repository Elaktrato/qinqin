import { EventLog } from '#lib/events/index.ts';
import type { MockInstance } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn(() => () => {})
}));
vi.mock('#lib/stats/forecast.ts', async (importOriginal) => {
	const actual = await importOriginal<typeof import('#lib/stats/forecast.ts')>();
	return { ...actual, reviewForecast: vi.fn(actual.reviewForecast) };
});
vi.mock('#lib/studyplan/load.ts', () => ({ loadStudyPlan: vi.fn() }));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { reviewForecast, type Forecast, type ForecastDay } from '#lib/stats/forecast.ts';
import { loadStudyPlan } from '#lib/studyplan/load.ts';
import ForecastPage from './+page.svelte';

let onEventLogChange!: MockInstance<EventLog['onChange']>;
beforeEach(() => {
	onEventLogChange = vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});
void onEventLogChange;

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function select(id: number | null): void {
	ctx.session.workspaces.set({
		list: [],
		current: id === null ? null : ({ id, language: 'zh', name: `w${id}` } as never)
	});
}

/** A forecast of `n` days from 2026-11-30 with the given days filled in. */
function forecast(n: number, fill: Record<number, Partial<ForecastDay>> = {}, overdue = 0): Forecast {
	return {
		overdue,
		days: Array.from({ length: n }, (_, i) => ({
			day: addDays('2026-11-30', i),
			today: i === 0,
			vacation: false,
			learning: 0,
			young: 0,
			mature: 0,
			fresh: 0,
			...fill[i]
		}))
	};
}

const DATA = build.history({
	decks: [{ id: 'd1', name: 'HSK 1', createdAt: '2026-01-01T00:00:00Z' }],
	cards: [build.card({ id: 'c1' }), build.card({ id: 'c2', entryId: 2, deckIds: ['d1'] })]
});

beforeEach(() => {
	select(1);
	ctx.session.features.set({
		list: [
			{ id: 'flashcards', enabled: true },
			{ id: 'stats', enabled: true }
		],
		status: 'ready'
	});
	vi.mocked(loadStudyHistory).mockResolvedValue(DATA);
	vi.mocked(loadStudyPlan).mockResolvedValue({ kind: 'none' });
	vi.mocked(reviewForecast).mockImplementation((input) =>
		forecast(input.days, { 0: { learning: 2, young: 1, fresh: 3 }, 2: { mature: 4 }, 5: { vacation: true } }, 1)
	);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	select(null);
	ctx.session.features.set({ list: [], status: 'idle' });
});

async function ready(): Promise<HTMLElement> {
	const { container } = render(ForecastPage, { context: ctx.context });
	await screen.findByTestId('forecast-summary');
	return container;
}

describe('Progress → Forecast (#304, #363)', () => {
	it('30 days by default: the numbers, the summary, the overdue line, the chart and its key', async () => {
		const container = await ready();
		expect(screen.getByTestId('forecast-summary').textContent?.trim()).toBe(
			'7 reviews in the next 30 days, 3 of them today. Plus 3 new cards at your daily limits.'
		);
		const numbers = screen.getByLabelText('The coming days in numbers');
		expect([...numbers.querySelectorAll('div')].map((d) => d.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'Today 6',
			'Average 0 a day 30 days',
			'Busiest 6 Today'
		]);
		expect(screen.getByText('Includes 1 overdue card, counted on today.')).toBeTruthy();
		expect(container.querySelectorAll('.column')).toHaveLength(30);
		expect(screen.getByRole('img', { name: /7 reviews in the next 30 days/ })).toBeTruthy();
		const key = screen.getByRole('list', { name: 'Key' });
		expect([...key.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'Mature',
			'Young',
			'Learning',
			'New'
		]);
		expect(container.querySelector('.column.vacation .off')?.textContent).toBe('off');
		expect(vi.mocked(reviewForecast).mock.lastCall?.[0]).toMatchObject({ days: 30, deckIds: ['general', 'd1'] });
	});

	it('the table carries every number, vacation days named', async () => {
		const container = await ready();
		const rows = [...container.querySelectorAll('tbody tr')];
		expect(rows).toHaveLength(30);
		const cells = (row: Element) => [...row.children].map((c) => c.textContent?.trim());
		expect(cells(rows[0])).toEqual(['Today', '3', '2', '1', '0', '6']);
		expect(cells(rows[2])).toEqual(['Wed 2 Dec', '0', '0', '0', '4', '4']);
		expect(cells(rows[5])).toEqual(['Sat 5 Dec', 'Vacation']);
	});

	it('the range and the deck recompute the forecast', async () => {
		const container = await ready();
		const range = screen.getByRole('radiogroup', { name: 'Range' });
		await fireEvent.click(within(range).getByRole('radio', { name: '7 days' }));
		await waitFor(() => expect(container.querySelectorAll('.column')).toHaveLength(7));
		await fireEvent.change(screen.getByLabelText('Deck'), { target: { value: 'd1' } });
		await waitFor(() =>
			expect(vi.mocked(reviewForecast).mock.lastCall?.[0]).toMatchObject({ days: 7, deckIds: ['d1'] })
		);
		await fireEvent.click(within(range).getByRole('radio', { name: '90 days' }));
		await waitFor(() => expect(container.querySelectorAll('.column')).toHaveLength(90));
	});

	it('by area lists flashcards with what falls due in the range', async () => {
		await ready();
		const area = screen.getByRole('heading', { name: 'By area' }).closest('section')!;
		expect(area.textContent).toContain('Flashcards');
		expect(area.textContent).toContain('10');
		expect(area.textContent).not.toContain('Grammar');
	});

	it('new cards a day is a what-if: another number re-runs the forecast with it, nothing is saved', async () => {
		const save = vi.spyOn(ctx.session.workspaces, 'setSettings');
		await ready();
		const choice = screen.getByRole('radiogroup', { name: 'New cards a day' });
		expect(
			within(choice)
				.getAllByRole('radio')
				.map((r) => r.textContent)
		).toEqual(['5', '10', '20', '30']);
		expect(within(choice).getByRole('radio', { name: '20' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByText(/At 20 new a day, reviews settle around 100 a day\./)).toBeTruthy();
		await fireEvent.click(within(choice).getByRole('radio', { name: '5' }));
		await waitFor(() =>
			expect(vi.mocked(reviewForecast).mock.lastCall?.[0].ctx.limits.workspace).toMatchObject({ new: 5 })
		);
		expect(screen.getByText(/At 5 new a day, reviews settle around 25 a day\./)).toBeTruthy();
		expect(screen.getByText(/2 new cards are waiting\. At this pace they are all started in 1 day\./)).toBeTruthy();
		expect(save).not.toHaveBeenCalled();
	});

	it('the study plan’s exam is marked on its day and its row says whether the pace makes it', async () => {
		vi.mocked(loadStudyPlan).mockResolvedValue({
			kind: 'ready',
			target: {
				row: { scheme: 'hsk-words', level: 3, date: '2026-12-10' },
				scheme: {} as never,
				levelName: 'HSK 4'
			},
			pace: { daysLeft: 11, words: { left: 95, perDay: 9, perWeek: 61 } } as never,
			progress: {} as never,
			course: null,
			goal: null,
			limitNew: 20,
			flashcards: true
		} as never);
		const container = await ready();
		expect(container.querySelector('.marker-label')?.textContent).toBe('Exam');
		const row = screen.getByRole('link', { name: /HSK 4/ });
		expect(row.getAttribute('href')).toBe('/plan');
		expect(row.textContent).toContain('On track: at 20 new a day you finish 6 days early.');
	});

	it('with flashcards off it says so instead of a forecast', async () => {
		ctx.session.features.set({
			list: [
				{ id: 'flashcards', enabled: false },
				{ id: 'stats', enabled: true }
			],
			status: 'ready'
		});
		render(ForecastPage, { context: ctx.context });
		expect(await screen.findByText('Flashcards are switched off')).toBeTruthy();
		expect(loadStudyHistory).not.toHaveBeenCalled();
	});
});
