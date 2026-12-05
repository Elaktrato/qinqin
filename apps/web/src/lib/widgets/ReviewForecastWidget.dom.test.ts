import { EventLog } from '#lib/events/index.ts';
import type { MockInstance } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import ja from '#lib/i18n/messages/ja.json';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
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
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { reviewForecast, type Forecast, type ForecastDay } from '#lib/stats/forecast.ts';
import ReviewForecastWidget from './ReviewForecastWidget.svelte';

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
	ctx.session.workspaces.set({ list: [], current: id === null ? null : ({ id, language: 'zh', name: `w${id}` } as never) });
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
	ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }, { id: 'stats', enabled: true }], status: 'ready' });
	vi.mocked(loadStudyHistory).mockResolvedValue(DATA);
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

describe('ReviewForecastWidget (#304)', () => {
	it('30 days by default: the summary, the overdue line, decorative bars and a legend with the totals', async () => {
		const { container } = render(ReviewForecastWidget, { context: ctx.context });
		await screen.findByText(/in the next 30 days/);
		// Two sentences, each with its full stop, one space between them.
		expect(screen.getByTestId('forecast-summary').textContent?.trim()).toBe(
			'7 reviews in the next 30 days, 3 of them today. Plus 3 new cards at your daily limits.'
		);
		expect(screen.getByText('Includes 1 overdue card, counted on today.')).toBeTruthy();
		expect(container.querySelectorAll('.chart [data-day]')).toHaveLength(30);
		expect(container.querySelector('.chart')?.getAttribute('aria-hidden')).toBe('true');
		expect(container.querySelector('[data-day="2026-11-30"]')?.getAttribute('title')).toBe('30 Nov: 6 cards');
		expect(container.querySelector('[data-day="2026-12-05"]')?.getAttribute('title')).toBe('5 Dec: vacation');
		const legend = [...container.querySelectorAll('.legend li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(legend).toEqual(['New 3', 'Learning 2', 'Young 1', 'Mature 4', 'Vacation']);
		expect(vi.mocked(reviewForecast).mock.lastCall?.[0]).toMatchObject({ days: 30, deckIds: ['general', 'd1'] });
	});

	it('the table carries every number, vacation days named', async () => {
		const { container } = render(ReviewForecastWidget, { context: ctx.context });
		await screen.findByText('Show as table');
		const rows = [...container.querySelectorAll('tbody tr')];
		expect(rows).toHaveLength(30);
		const cells = (row: Element) => [...row.children].map((c) => c.textContent?.trim());
		expect(cells(rows[0])).toEqual(['Today', '3', '2', '1', '0', '6']);
		expect(cells(rows[2])).toEqual(['Wed 2 Dec', '0', '0', '0', '4', '4']);
		expect(cells(rows[5])).toEqual(['Sat 5 Dec', 'Vacation']);
	});

	it('the range and the deck filter recompute the forecast', async () => {
		const { container } = render(ReviewForecastWidget, { context: ctx.context });
		await screen.findByText(/in the next 30 days/);
		await fireEvent.click(screen.getByLabelText('7 days'));
		await waitFor(() => expect(container.querySelectorAll('.chart [data-day]')).toHaveLength(7));
		expect(screen.getByText(/in the next 7 days/)).toBeTruthy();
		await fireEvent.change(screen.getByLabelText('Deck'), { target: { value: 'd1' } });
		await waitFor(() => expect(vi.mocked(reviewForecast).mock.lastCall?.[0]).toMatchObject({ days: 7, deckIds: ['d1'] }));
		await fireEvent.click(screen.getByLabelText('90 days'));
		await waitFor(() => expect(container.querySelectorAll('.chart [data-day]')).toHaveLength(90));
	});

	it('Home: this week as a strip with each day’s total and no controls', async () => {
		const { container } = render(ReviewForecastWidget, { context: ctx.context, props: { compact: true } });
		expect(await screen.findByText(/in the next 7 days/)).toBeTruthy();
		const days = [...container.querySelectorAll('.strip li')];
		expect(days).toHaveLength(7);
		expect(days[0].getAttribute('aria-label')).toBe('Today: 6 cards');
		// Spoken: the long weekday; seen: the short one.
		expect(days[5].getAttribute('aria-label')).toBe('Saturday: vacation');
		expect(days[5].querySelector('.strip-label')?.textContent).toBe('Sat');
		expect(container.querySelector('.range')).toBeNull();
		expect(container.querySelector('table')).toBeNull();
	});

	it('a workspace without cards shows the empty note', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		render(ReviewForecastWidget, { context: ctx.context });
		expect(await screen.findByText(/No cards to forecast yet/)).toBeTruthy();
	});

	it('today on vacation: the overdue cards count on the first day after it', async () => {
		vi.mocked(reviewForecast).mockImplementation((input) =>
			forecast(input.days, { 0: { vacation: true }, 1: { vacation: true }, 2: { young: 2 } }, 2)
		);
		render(ReviewForecastWidget, { context: ctx.context });
		expect(await screen.findByText('Includes 2 overdue cards, counted on 2 Dec, after your vacation.')).toBeTruthy();
	});

	it('Japanese: the two summary sentences join without a space after 。', async () => {
		installCatalogue('ja', ja);
		try {
			render(ReviewForecastWidget, { context: ctx.context });
			await waitFor(() => expect(screen.getByTestId('forecast-summary').textContent).toContain('今後30日間'));
			expect(screen.getByTestId('forecast-summary').textContent?.trim()).toBe(
				'今後30日間の復習は7回、うち今日は3回です。ほかに、1日の上限どおりに進めると新規カードが3枚出題されます。'
			);
		} finally {
			resetCatalogue();
		}
	});
});
