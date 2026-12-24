// Home's head (v0.11.0 Main board, #358): the streak, the 28-day strip (a group of days to choose from), the chosen
// day's date (a link to its week in Stats) and minutes, Study all with the koi in its fill and the quick icons, the level and what you're studying.
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn(() => () => {})
}));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import * as build from '#lib/testing/study.ts';
import HomeHead from './HomeHead.svelte';

let ctx: TestContext;
beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'ja', name: 'ja' } as never });
	ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }], status: 'ready' });
	// The day the tests stamp their reviews with is the day the component counts as today, even when a run
	// crosses midnight: the clock starts at noon of the day the file loaded.
	vi.useFakeTimers({ toFake: ['Date'], shouldAdvanceTime: true });
	vi.setSystemTime(now);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

const now = new Date();
now.setHours(12, 0, 0, 0);
const iso = (daysAgo: number): string => new Date(now.getTime() - daysAgo * 86_400_000).toISOString();

describe('HomeHead', () => {
	it('shows the streak, the 28-day strip as a group of days, the level and the stages', async () => {
		const cards = [
			build.card({ id: 'c1', entryId: 1, createdAt: iso(3) }),
			build.card({ id: 'c2', entryId: 2, createdAt: iso(3) })
		];
		const reviews = [
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 30_000 } }),
			build.review({ cardId: 'c1', ts: iso(1), grade: 3, meta: { durationMs: 30_000 } }),
			build.review({ cardId: 'c2', ts: iso(0), grade: 3, meta: { durationMs: 30_000 } })
		];
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards, reviews }));
		render(HomeHead, { context: ctx.context });

		const streak = await screen.findByRole('region', { name: 'Your streak' });
		expect(within(streak).getByText('Current streak').nextElementSibling?.textContent).toBe('3days');
		expect(within(streak).getByText('Last studied').nextElementSibling?.textContent).toBe('Today');
		const strip = within(streak).getByRole('radiogroup', { name: 'The last 28 days, studied on 3 days' });
		expect(within(strip).getAllByRole('radio')).toHaveLength(28);
		expect(streak.textContent).toContain('1 min today');

		expect(screen.getByRole('region', { name: 'Your level' }).textContent).toContain('Level 1');
		expect(screen.getByRole('heading', { name: 'What you’re studying' })).toBeTruthy();
		expect(screen.getByRole('list', { name: 'All your items by stage' })).toBeTruthy();
	});

	it('a tapped day is chosen: the caption shows its date and minutes and links to its week; today is the default', async () => {
		const cards = [build.card({ id: 'c1', entryId: 1, createdAt: iso(3) })];
		const reviews = [
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 60_000 } }),
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 60_000 } }),
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 60_000 } })
		];
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards, reviews }));
		render(HomeHead, { context: ctx.context });

		const strip = await screen.findByRole('radiogroup');
		const days = within(strip).getAllByRole('radio');
		const today = days[27];
		const twoAgo = days[25];
		expect(today.getAttribute('aria-checked')).toBe('true');
		expect(today.tabIndex).toBe(0);
		expect(days.filter((d) => d.getAttribute('aria-checked') === 'true')).toHaveLength(1);
		const caption = document.querySelector('.date') as HTMLElement;
		expect(caption.getAttribute('aria-live')).toBe('polite');
		expect(caption.textContent).toContain('0 min today');
		expect(within(caption).getByRole('link').getAttribute('href')).toBe('/stats/week');

		await fireEvent.click(twoAgo);
		expect(twoAgo.getAttribute('aria-checked')).toBe('true');
		expect(twoAgo.tabIndex).toBe(0);
		expect(today.getAttribute('aria-checked')).toBe('false');
		expect(today.tabIndex).toBe(-1);
		expect(caption.textContent).toContain('3 min studied');
		expect(caption.textContent).not.toContain('today');
		const link = within(caption).getByRole('link');
		// The visible date starts the link's name (label in name).
		expect(link.getAttribute('aria-label')).toBe(`${link.textContent}: see that week in Progress`);
		// The week holding the day: the current week has no parameter, an earlier one names its Monday.
		const href = link.getAttribute('href') ?? '';
		expect(href === '/stats/week' || /^\/stats\/week\?week=\d{4}-\d{2}-\d{2}$/.test(href)).toBe(true);
	});

	it('the arrow keys, Home and End move the chosen day and the focus', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		render(HomeHead, { context: ctx.context });
		const strip = await screen.findByRole('radiogroup');
		const days = within(strip).getAllByRole('radio');
		const checked = (): number => days.findIndex((d) => d.getAttribute('aria-checked') === 'true');
		days[27].focus();

		await fireEvent.keyDown(days[27], { key: 'ArrowLeft' });
		expect(checked()).toBe(26);
		expect(document.activeElement).toBe(days[26]);
		await fireEvent.keyDown(days[26], { key: 'ArrowUp' });
		expect(checked()).toBe(19);
		await fireEvent.keyDown(days[19], { key: 'ArrowDown' });
		await fireEvent.keyDown(days[26], { key: 'ArrowDown' });
		expect(checked()).toBe(27); // stops at the last day
		await fireEvent.keyDown(days[27], { key: 'Home' });
		expect(checked()).toBe(0);
		expect(document.activeElement).toBe(days[0]);
		await fireEvent.keyDown(days[0], { key: 'ArrowLeft' });
		expect(checked()).toBe(0); // stops at the first day
		await fireEvent.keyDown(days[0], { key: 'End' });
		expect(checked()).toBe(27);
		expect(document.querySelector('.date')?.textContent).toContain('min today');
	});

	it('the minutes of each day come back from the copy kept on the device (#485), and an older copy draws no error', async () => {
		ctx = testContext({ deps: { local: () => localStorage } });
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'ja', name: 'ja' } as never });
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }], status: 'ready' });
		const cards = [build.card({ id: 'c1', entryId: 1, createdAt: iso(3) })];
		const reviews = [1, 2, 3].map(() =>
			build.review({ cardId: 'c1', ts: iso(2), grade: 3, meta: { durationMs: 60_000 } })
		);
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards, reviews }));
		render(HomeHead, { context: ctx.context });
		await screen.findByRole('radiogroup');
		cleanup();

		// The next start: only the device's copy (JSON), the load never answers.
		ctx.session.caches.held.values.clear();
		vi.mocked(loadStudyHistory).mockReturnValue(new Promise(() => {}));
		render(HomeHead, { context: ctx.context });
		const days = within(await screen.findByRole('radiogroup')).getAllByRole('radio');
		await fireEvent.click(days[25]);
		expect(document.querySelector('.date')?.textContent).toContain('3 min studied');
		cleanup();

		// A copy kept before the days could be chosen held today's minutes as a number.
		const { holdValue } = await import('#lib/widgets/widgetLoad.svelte.ts');
		const kept = JSON.parse(
			localStorage.getItem(
				[...Array(localStorage.length).keys()]
					.map((i) => localStorage.key(i) ?? '')
					.find((k) => k.startsWith('qinqin.home.')) ?? ''
			) ?? 'null'
		);
		expect(kept).not.toBeNull();
		ctx.session.caches.held.values.clear();
		const head = kept.held['home-head'][0].value;
		holdValue(ctx.session, 'home-head', 1, { ...head, minutes: 4 });
		render(HomeHead, { context: ctx.context });
		await screen.findByRole('radiogroup');
		expect(document.querySelector('.date')?.textContent).toContain('0 min today');
		localStorage.clear();
	});

	it("today's lotus follows the daily goal, without one how full the day is (#107)", async () => {
		const cards = [build.card({ id: 'c1', entryId: 1, createdAt: iso(3) })];
		const reviews = [build.review({ cardId: 'c1', ts: iso(0), grade: 3, meta: { durationMs: 60_000 } })];
		const stage = () => document.querySelector<HTMLElement>('.days .lotus-mark')?.dataset.stage;
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards, reviews }));
		render(HomeHead, { context: ctx.context });
		// One of the 20 items of a full day.
		await waitFor(() => expect(stage()).toBe('sprout'));
		cleanup();
		ctx.session.caches.held.values.clear();
		vi.mocked(loadStudyHistory).mockResolvedValue({
			...build.history({ cards, reviews }),
			goals: {
				version: 1,
				showStreak: false,
				history: [{ from: '2020-01-01', metric: 'flashcards:studyTime', target: 1 }]
			}
		});
		render(HomeHead, { context: ctx.context });
		await waitFor(() => expect(stage()).toBe('bloom'));
	});

	it('Study all opens the study sheet; the koi swim in its fill and the setting hides them', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		render(HomeHead, { context: ctx.context });
		const button = await screen.findByRole('button', { name: /^Study all/ });
		expect(button.querySelector('.koi-field')).not.toBeNull();
		await fireEvent.click(button);
		expect(ctx.session.studyModal.open).toBe(true);
		cleanup();
		ctx.app.theme.setPreview({ ...ctx.app.theme.appearance, koi: false });
		render(HomeHead, { context: ctx.context });
		expect((await screen.findByRole('button', { name: /^Study all/ })).querySelector('.koi-field')).toBeNull();
		ctx.app.theme.setPreview(null);
	});

	it('a failed load says so with a retry', async () => {
		vi.mocked(loadStudyHistory).mockRejectedValue(new Error('down'));
		render(HomeHead, { context: ctx.context });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy());
	});
});
